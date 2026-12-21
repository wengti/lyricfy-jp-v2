package repository_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/database/testdb"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// These tests run against a real Postgres (TEST_DATABASE_URL); see the testdb package.

// word is the part of an entry these tests vary. Entries are created a minute apart in the
// order given, so the first is the oldest.
type word struct {
	japanese, hiragana, english string
	attempts, successes         int
	tags                        []string
}

// seed inserts the words and returns a repository over them. The rows go in with
// SQL because Create can't set quiz results.
func seed(t *testing.T, words ...word) (*repository.PostgresDictionaryRepository, *pgxpool.Pool) {
	t.Helper()
	db := testdb.New(t)
	for i, w := range words {
		created := testNow.Add(time.Duration(i) * time.Minute)
		tags := w.tags
		if tags == nil {
			tags = []string{}
		}
		_, err := db.Exec(context.Background(), `
			INSERT INTO dictionary_entries
				(japanese_text, hiragana, english_translation, tags, attempt_count, success_count, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $7)`,
			w.japanese, w.hiragana, w.english, tags, w.attempts, w.successes, created)
		if err != nil {
			t.Fatalf("insert %q: %v", w.japanese, err)
		}
	}
	return repository.NewPostgresDictionaryRepository(db), db
}

// list calls List and returns the Japanese of each entry, in order, and the total.
func list(t *testing.T, repo repository.DictionaryRepository, p repository.DictionaryListParams) ([]string, int) {
	t.Helper()
	if p.Sort == "" {
		p.Sort = repository.DefaultDictionarySort
	}
	if p.Limit == 0 {
		p.Limit = 100
	}
	entries, total, err := repo.List(context.Background(), p)
	if err != nil {
		t.Fatalf("List(%+v): %v", p, err)
	}
	got := make([]string, len(entries))
	for i, e := range entries {
		got[i] = e.JapaneseText
	}
	return got, total
}

func TestPostgresDictionaryRepository_List_Sorts(t *testing.T) {
	repo, _ := seed(t,
		word{japanese: "季節", hiragana: "きせつ", english: "season", attempts: 10, successes: 9},    // 90%
		word{japanese: "狂う", hiragana: "くるう", english: "to go mad", attempts: 10, successes: 2}, // 20%
		word{japanese: "中", hiragana: "なか", english: "Inside", attempts: 0, successes: 0},       // never quizzed
		word{japanese: "雨", hiragana: "あめ", english: "rain", attempts: 4, successes: 4},         // 100%, fewer attempts
		word{japanese: "空", hiragana: "そら", english: "sky", attempts: 8, successes: 8},          // 100%
	)

	tests := []struct {
		sort repository.DictionarySort
		want []string
	}{
		{repository.SortNewest, []string{"空", "雨", "中", "狂う", "季節"}},
		{repository.SortOldest, []string{"季節", "狂う", "中", "雨", "空"}},
		// By reading (あめ, きせつ, くるう, そら, なか), not by kanji code point
		{repository.SortJapanese, []string{"雨", "季節", "狂う", "空", "中"}},
		// Case-insensitive: "Inside" sorts among the lowercase words
		{repository.SortEnglish, []string{"中", "雨", "季節", "空", "狂う"}},
		// Never-quizzed words last in both directions; at equal rates, more attempts first
		{repository.SortLowestSuccess, []string{"狂う", "季節", "空", "雨", "中"}},
		{repository.SortHighestSuccess, []string{"空", "雨", "季節", "狂う", "中"}},
	}
	for _, tt := range tests {
		t.Run(string(tt.sort), func(t *testing.T) {
			got, total := list(t, repo, repository.DictionaryListParams{Sort: tt.sort})
			if !slices.Equal(got, tt.want) {
				t.Errorf("order = %v, want %v", got, tt.want)
			}
			if total != 5 {
				t.Errorf("total = %d, want 5", total)
			}
		})
	}
}

func TestPostgresDictionaryRepository_List_Pages(t *testing.T) {
	var words []word
	for i := range 45 {
		words = append(words, word{japanese: string(rune('A' + i)), hiragana: "あ", english: "x"})
	}
	repo, _ := seed(t, words...)

	// Walking the pages oldest first visits every entry exactly once, in order
	var all []string
	for offset := 0; ; offset += 20 {
		page, total := list(t, repo, repository.DictionaryListParams{Sort: repository.SortOldest, Limit: 20, Offset: offset})
		if total != 45 {
			t.Fatalf("total = %d, want 45", total)
		}
		if len(page) == 0 {
			break
		}
		all = append(all, page...)
	}
	want := make([]string, 45)
	for i := range want {
		want[i] = string(rune('A' + i))
	}
	if !slices.Equal(all, want) {
		t.Errorf("pages = %v, want %v", all, want)
	}

	// Every English is "x", so only id orders this sort; pages still neither overlap nor skip
	seen := map[string]bool{}
	for offset := 0; offset < 45; offset += 20 {
		page, _ := list(t, repo, repository.DictionaryListParams{Sort: repository.SortEnglish, Limit: 20, Offset: offset})
		for _, j := range page {
			if seen[j] {
				t.Fatalf("%q appears on two pages", j)
			}
			seen[j] = true
		}
	}
	if len(seen) != 45 {
		t.Errorf("saw %d entries across pages, want 45", len(seen))
	}
}

func TestPostgresDictionaryRepository_List_Filters(t *testing.T) {
	repo, _ := seed(t,
		word{japanese: "季節", hiragana: "きせつ", english: "season", tags: []string{"nature"}},
		word{japanese: "狂う", hiragana: "くるう", english: "to go MAD", tags: []string{"verb", "song"}},
		word{japanese: "百パーセント", hiragana: "ひゃくぱーせんと", english: "100% sure"},
		word{japanese: "雨", hiragana: "あめ", english: "rain", tags: []string{"nature", "song"}},
	)

	tests := []struct {
		name   string
		search string
		tag    string
		want   []string
	}{
		{"no filter", "", "", []string{"雨", "百パーセント", "狂う", "季節"}},
		{"search in Japanese", "節", "", []string{"季節"}},
		{"search in the reading", "くる", "", []string{"狂う"}},
		{"search in English ignores case", "mad", "", []string{"狂う"}},
		{"% is literal, not a wildcard", "0%", "", []string{"百パーセント"}},
		{"_ is literal, not a wildcard", "_", "", []string{}},
		{"tag", "", "nature", []string{"雨", "季節"}},
		{"tag must match exactly", "", "natur", []string{}},
		{"search and tag together", "rain", "song", []string{"雨"}},
		{"no match", "nothing", "", []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, total := list(t, repo, repository.DictionaryListParams{Search: tt.search, Tag: tt.tag})
			if !slices.Equal(got, tt.want) {
				t.Errorf("entries = %v, want %v", got, tt.want)
			}
			if total != len(tt.want) {
				t.Errorf("total = %d, want %d", total, len(tt.want))
			}
		})
	}

	t.Run("total counts every match, not just the page", func(t *testing.T) {
		got, total := list(t, repo, repository.DictionaryListParams{Tag: "song", Limit: 1})
		if len(got) != 1 || total != 2 {
			t.Errorf("got %v with total %d, want 1 entry with total 2", got, total)
		}
	})
}

func TestPostgresDictionaryRepository_List_ReadsEveryColumn(t *testing.T) {
	repo, db := seed(t)
	lastAttempt := testNow.Add(-time.Hour)
	_, err := db.Exec(context.Background(), `
		INSERT INTO dictionary_entries VALUES (
			'f2add063-2eb7-4062-b5ba-7f07b57f140c', '観光', 'かんこう', 'sightseeing',
			'京都は観光地です。', '[{"original": "京都", "reading": "きょうと"}, {"original": "は", "reading": null}]',
			'Kyoto is a tourist spot.', 'ヒッチコック', 'ヨルシカ', 'a line', '{travel}',
			5, 3, $1, $2, $3)`,
		lastAttempt, testNow, testNow.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	// A bare entry: every optional column NULL
	if _, err := db.Exec(context.Background(), `
		INSERT INTO dictionary_entries (japanese_text, hiragana, english_translation, created_at, updated_at)
		VALUES ('雨', 'あめ', 'rain', $1, $1)`, testNow.Add(-time.Minute)); err != nil {
		t.Fatal(err)
	}

	entries, _, err := repo.List(context.Background(), repository.DictionaryListParams{Sort: repository.SortNewest, Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}

	full := entries[0]
	str := func(p *string) string {
		if p == nil {
			return "<nil>"
		}
		return *p
	}
	checks := []struct{ field, got, want string }{
		{"ID", full.ID, "f2add063-2eb7-4062-b5ba-7f07b57f140c"},
		{"JapaneseText", full.JapaneseText, "観光"},
		{"Hiragana", full.Hiragana, "かんこう"},
		{"EnglishTranslation", full.EnglishTranslation, "sightseeing"},
		{"ExampleJapanese", str(full.ExampleJapanese), "京都は観光地です。"},
		{"ExampleEnglish", str(full.ExampleEnglish), "Kyoto is a tourist spot."},
		{"SourceSong", str(full.SourceSong), "ヒッチコック"},
		{"SourceArtist", str(full.SourceArtist), "ヨルシカ"},
		{"SourceLyricsLine", str(full.SourceLyricsLine), "a line"},
		{"Tags", strings.Join(full.Tags, ","), "travel"},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.field, c.got, c.want)
		}
	}
	reading := "きょうと"
	wantFurigana := []model.FuriganaSegment{{Original: "京都", Reading: &reading}, {Original: "は"}}
	if len(full.ExampleFurigana) != 2 || full.ExampleFurigana[0].Original != "京都" ||
		str(full.ExampleFurigana[0].Reading) != "きょうと" || full.ExampleFurigana[1].Reading != nil {
		t.Errorf("ExampleFurigana = %+v, want %+v", full.ExampleFurigana, wantFurigana)
	}
	if full.AttemptCount != 5 || full.SuccessCount != 3 {
		t.Errorf("counts = %d/%d, want 3/5", full.SuccessCount, full.AttemptCount)
	}
	if full.LastAttemptedAt == nil || !full.LastAttemptedAt.Equal(lastAttempt) {
		t.Errorf("LastAttemptedAt = %v, want %v", full.LastAttemptedAt, lastAttempt)
	}
	if !full.CreatedAt.Equal(testNow) || !full.UpdatedAt.Equal(testNow.Add(time.Minute)) {
		t.Errorf("timestamps = %v / %v", full.CreatedAt, full.UpdatedAt)
	}

	bare := entries[1]
	if bare.ExampleJapanese != nil || bare.ExampleFurigana != nil || bare.ExampleEnglish != nil ||
		bare.SourceSong != nil || bare.SourceArtist != nil || bare.SourceLyricsLine != nil || bare.LastAttemptedAt != nil {
		t.Errorf("optional fields should be nil: %+v", bare)
	}
	if bare.Tags == nil || len(bare.Tags) != 0 {
		t.Errorf("Tags = %#v, want an empty, non-nil slice", bare.Tags)
	}
}

func TestPostgresDictionaryRepository_List_RejectsUnknownSort(t *testing.T) {
	repo, _ := seed(t)
	_, _, err := repo.List(context.Background(), repository.DictionaryListParams{Sort: "id; DROP TABLE x", Limit: 10})
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestPostgresDictionaryRepository_Create(t *testing.T) {
	repo, db := seed(t)
	ctx := context.Background()
	ptr := func(s string) *string { return &s }

	full := model.DictionaryEntry{
		JapaneseText: "観光", Hiragana: "かんこう", EnglishTranslation: "sightseeing",
		ExampleJapanese: ptr("京都は"),
		ExampleFurigana: []model.FuriganaSegment{{Original: "京都", Reading: ptr("きょうと")}, {Original: "は"}},
		ExampleEnglish:  ptr("Kyoto is"),
		SourceSong:      ptr("ヒッチコック"), SourceArtist: ptr("ヨルシカ"), SourceLyricsLine: ptr("a line"),
		Tags: []string{"travel", "noun"}, CreatedAt: testNow, UpdatedAt: testNow,
	}
	bare := model.DictionaryEntry{
		JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain",
		Tags: []string{}, CreatedAt: testNow.Add(time.Minute), UpdatedAt: testNow.Add(time.Minute),
	}

	var created []model.DictionaryEntry
	for _, e := range []model.DictionaryEntry{full, bare} {
		got, err := repo.Create(ctx, e)
		if err != nil {
			t.Fatalf("Create %s: %v", e.JapaneseText, err)
		}
		if got.ID == "" {
			t.Error("the entry came back without an ID")
		}
		if !got.CreatedAt.Equal(e.CreatedAt) || !got.UpdatedAt.Equal(e.UpdatedAt) {
			t.Errorf("timestamps = %v / %v, want %v", got.CreatedAt, got.UpdatedAt, e.CreatedAt)
		}
		// Apart from the ID, and the time zone the timestamps are read in, it's what went in
		want := e
		want.ID, want.CreatedAt, want.UpdatedAt = got.ID, got.CreatedAt, got.UpdatedAt
		if !reflect.DeepEqual(*got, want) {
			t.Errorf("Create returned %+v, want %+v", *got, want)
		}
		created = append(created, *got)
	}
	if created[0].ID == created[1].ID {
		t.Error("both entries got the same ID")
	}

	listed, _, err := repo.List(ctx, repository.DictionaryListParams{Sort: repository.SortOldest, Limit: 10})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if !reflect.DeepEqual(listed, created) {
		t.Errorf("List returned %+v, want the created entries %+v", listed, created)
	}

	// With no furigana the column is SQL NULL, not a JSON null
	var nulls int
	err = db.QueryRow(ctx, `SELECT count(*) FROM dictionary_entries WHERE example_furigana IS NULL`).Scan(&nulls)
	if err != nil || nulls != 1 {
		t.Errorf("%d rows with NULL example_furigana (err %v), want 1", nulls, err)
	}
}

func TestPostgresDictionaryRepository_Create_RejectsDuplicates(t *testing.T) {
	repo, _ := seed(t, word{japanese: "上手", hiragana: "じょうず", english: "skilled"})

	tests := []struct {
		name               string
		japanese, hiragana string
		want               error
	}{
		{"same Japanese and reading", "上手", "じょうず", repository.ErrEntryExists},
		{"same Japanese, another reading", "上手", "うわて", nil},
		{"same reading, other Japanese", "じょうず", "じょうず", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, before := list(t, repo, repository.DictionaryListParams{})
			_, err := repo.Create(context.Background(), model.DictionaryEntry{
				JapaneseText: tt.japanese, Hiragana: tt.hiragana, EnglishTranslation: "another meaning",
				Tags: []string{}, CreatedAt: testNow, UpdatedAt: testNow,
			})
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			wantTotal := before
			if tt.want == nil {
				wantTotal++
			}
			if _, after := list(t, repo, repository.DictionaryListParams{}); after != wantTotal {
				t.Errorf("dictionary has %d entries, want %d", after, wantTotal)
			}
		})
	}

	// The original is untouched by the rejected duplicate
	entries, _, err := repo.List(context.Background(), repository.DictionaryListParams{
		Sort: repository.SortNewest, Search: "skilled", Limit: 10,
	})
	if err != nil || len(entries) != 1 {
		t.Errorf("original entry: got %d entries (err %v), want 1", len(entries), err)
	}
}

func TestPostgresDictionaryRepository_Random(t *testing.T) {
	var words []word
	for i := range 10 {
		words = append(words, word{japanese: string(rune('A' + i)), hiragana: "あ", english: "x"})
	}
	repo, _ := seed(t, words...)

	t.Run("returns limit distinct entries", func(t *testing.T) {
		entries, err := repo.Random(context.Background(), 4, 0)
		if err != nil {
			t.Fatalf("Random: %v", err)
		}
		if len(entries) != 4 {
			t.Fatalf("got %d entries, want 4", len(entries))
		}
		seen := map[string]bool{}
		for _, e := range entries {
			if seen[e.ID] {
				t.Errorf("entry %s returned twice", e.JapaneseText)
			}
			seen[e.ID] = true
		}
	})

	t.Run("a limit past the dictionary's size returns every entry", func(t *testing.T) {
		entries, err := repo.Random(context.Background(), 50, 0)
		if err != nil {
			t.Fatalf("Random: %v", err)
		}
		if len(entries) != 10 {
			t.Errorf("got %d entries, want 10", len(entries))
		}
	})

	t.Run("the order varies", func(t *testing.T) {
		// Ten entries in the same order twenty times running is a 1 in 10!^19 chance
		first, _ := repo.Random(context.Background(), 10, 0)
		for range 20 {
			next, err := repo.Random(context.Background(), 10, 0)
			if err != nil {
				t.Fatalf("Random: %v", err)
			}
			if !slices.EqualFunc(first, next, func(a, b model.DictionaryEntry) bool { return a.ID == b.ID }) {
				return
			}
		}
		t.Error("Random returned the same order every time")
	})
}

func TestPostgresDictionaryRepository_Random_SkipsNewest(t *testing.T) {
	var words []word
	for i := range 10 {
		words = append(words, word{japanese: string(rune('A' + i)), hiragana: "あ", english: "x"})
	}
	repo, _ := seed(t, words...) // A is the oldest, J the newest

	t.Run("never returns the newest", func(t *testing.T) {
		for range 20 {
			entries, err := repo.Random(context.Background(), 10, 4)
			if err != nil {
				t.Fatalf("Random: %v", err)
			}
			got := make([]string, len(entries))
			for i, e := range entries {
				got[i] = e.JapaneseText
			}
			slices.Sort(got)
			if want := []string{"A", "B", "C", "D", "E", "F"}; !slices.Equal(got, want) {
				t.Fatalf("got %v, want %v", got, want)
			}
		}
	})

	t.Run("skipping the whole dictionary returns nothing", func(t *testing.T) {
		entries, err := repo.Random(context.Background(), 5, 10)
		if err != nil {
			t.Fatalf("Random: %v", err)
		}
		if len(entries) != 0 {
			t.Errorf("got %d entries, want none", len(entries))
		}
	})
}

func TestPostgresDictionaryRepository_Random_EmptyDictionary(t *testing.T) {
	repo, _ := seed(t)

	entries, err := repo.Random(context.Background(), 5, 0)
	if err != nil {
		t.Fatalf("Random: %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("got %d entries, want none", len(entries))
	}
}

// idOf returns the ID of the seeded entry with this Japanese.
func idOf(t *testing.T, db *pgxpool.Pool, japanese string) string {
	t.Helper()
	var id string
	if err := db.QueryRow(context.Background(), `SELECT id FROM dictionary_entries WHERE japanese_text = $1`, japanese).Scan(&id); err != nil {
		t.Fatalf("find %q: %v", japanese, err)
	}
	return id
}

func TestPostgresDictionaryRepository_Get(t *testing.T) {
	repo, db := seed(t, word{japanese: "雨", hiragana: "あめ", english: "rain", attempts: 4, successes: 3})
	id := idOf(t, db, "雨")

	got, err := repo.Get(context.Background(), id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != id || got.JapaneseText != "雨" || got.AttemptCount != 4 || got.SuccessCount != 3 {
		t.Errorf("got %+v", got)
	}

	for _, missing := range []string{"f2add063-2eb7-4062-b5ba-7f07b57f140c", "not-a-uuid", ""} {
		if _, err := repo.Get(context.Background(), missing); !errors.Is(err, repository.ErrEntryNotFound) {
			t.Errorf("Get(%q): err = %v, want %v", missing, err, repository.ErrEntryNotFound)
		}
	}
}

func TestPostgresDictionaryRepository_Update(t *testing.T) {
	repo, db := seed(t,
		word{japanese: "雨", hiragana: "あめ", english: "rain"},
		word{japanese: "空", hiragana: "そら", english: "sky"},
	)
	ctx := context.Background()
	ptr := func(s string) *string { return &s }
	id := idOf(t, db, "雨")
	attempted := testNow.Add(time.Hour)

	want := model.DictionaryEntry{
		ID: id, JapaneseText: "大雨", Hiragana: "おおあめ", EnglishTranslation: "heavy rain",
		ExampleJapanese: ptr("大雨だ"),
		ExampleFurigana: []model.FuriganaSegment{{Original: "大雨", Reading: ptr("おおあめ")}, {Original: "だ"}},
		ExampleEnglish:  ptr("It's pouring"),
		SourceSong:      ptr("Song"), SourceArtist: ptr("Artist"), SourceLyricsLine: ptr("a line"),
		Tags:         []string{"weather"},
		AttemptCount: 5, SuccessCount: 2, LastAttemptedAt: &attempted,
		// CreatedAt is ignored: it keeps the stored value
		CreatedAt: testNow.Add(-24 * time.Hour), UpdatedAt: testNow.Add(2 * time.Hour),
	}
	got, err := repo.Update(ctx, want)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	stored, err := repo.Get(ctx, id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if !reflect.DeepEqual(got, stored) {
		t.Errorf("Update returned %+v, but stored %+v", got, stored)
	}
	want.CreatedAt = testNow // seeded first
	if !stored.CreatedAt.Equal(want.CreatedAt) || !stored.UpdatedAt.Equal(want.UpdatedAt) || !stored.LastAttemptedAt.Equal(attempted) {
		t.Errorf("times = %v / %v / %v", stored.CreatedAt, stored.UpdatedAt, stored.LastAttemptedAt)
	}
	// Compare the rest with times normalised away
	stored.CreatedAt, stored.UpdatedAt, stored.LastAttemptedAt = want.CreatedAt, want.UpdatedAt, want.LastAttemptedAt
	if !reflect.DeepEqual(*stored, want) {
		t.Errorf("stored %+v, want %+v", *stored, want)
	}

	// The other entry is untouched
	if other, _ := repo.Get(ctx, idOf(t, db, "空")); other.EnglishTranslation != "sky" {
		t.Errorf("other entry changed: %+v", other)
	}

	// Clearing the optional fields stores NULLs
	bare := model.DictionaryEntry{ID: id, JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain", Tags: []string{}, UpdatedAt: testNow}
	got, err = repo.Update(ctx, bare)
	if err != nil {
		t.Fatalf("Update to bare: %v", err)
	}
	if got.ExampleJapanese != nil || got.ExampleFurigana != nil || got.LastAttemptedAt != nil || got.SourceSong != nil {
		t.Errorf("optional fields should be nil: %+v", got)
	}
}

func TestPostgresDictionaryRepository_Update_Errors(t *testing.T) {
	repo, db := seed(t,
		word{japanese: "雨", hiragana: "あめ", english: "rain"},
		word{japanese: "空", hiragana: "そら", english: "sky"},
	)
	ctx := context.Background()
	entry := func(id, japanese, hiragana string) model.DictionaryEntry {
		return model.DictionaryEntry{ID: id, JapaneseText: japanese, Hiragana: hiragana, EnglishTranslation: "x", Tags: []string{}, UpdatedAt: testNow}
	}

	// Taking another entry's spelling and reading
	if _, err := repo.Update(ctx, entry(idOf(t, db, "雨"), "空", "そら")); !errors.Is(err, repository.ErrEntryExists) {
		t.Errorf("duplicate: err = %v, want %v", err, repository.ErrEntryExists)
	}
	// Keeping its own spelling and reading is fine
	if _, err := repo.Update(ctx, entry(idOf(t, db, "雨"), "雨", "あめ")); err != nil {
		t.Errorf("same word: %v", err)
	}
	for _, missing := range []string{"f2add063-2eb7-4062-b5ba-7f07b57f140c", "not-a-uuid"} {
		if _, err := repo.Update(ctx, entry(missing, "風", "かぜ")); !errors.Is(err, repository.ErrEntryNotFound) {
			t.Errorf("Update(%q): err = %v, want %v", missing, err, repository.ErrEntryNotFound)
		}
	}
	// The database enforces the counts too
	bad := entry(idOf(t, db, "雨"), "雨", "あめ")
	bad.AttemptCount, bad.SuccessCount = 1, 2
	if _, err := repo.Update(ctx, bad); err == nil {
		t.Error("successCount > attemptCount was stored")
	}
}

func TestPostgresDictionaryRepository_RecordResults(t *testing.T) {
	repo, db := seed(t,
		word{japanese: "雨", hiragana: "あめ", english: "rain", attempts: 4, successes: 3},
		word{japanese: "空", hiragana: "そら", english: "sky"},
		word{japanese: "海", hiragana: "うみ", english: "sea", attempts: 2, successes: 1},
	)
	rain, sky, sea := idOf(t, db, "雨"), idOf(t, db, "空"), idOf(t, db, "海")
	before, err := repo.Get(context.Background(), rain)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	at := testNow.Add(time.Hour)

	n, err := repo.RecordResults(context.Background(), []repository.QuizResult{
		{ID: rain, Correct: false},
		{ID: sky, Correct: true},
		{ID: "f2add063-2eb7-4062-b5ba-7f07b57f140c", Correct: true}, // no such entry: skipped
	}, at)

	if err != nil {
		t.Fatalf("RecordResults: %v", err)
	}
	if n != 2 {
		t.Errorf("updated %d entries, want 2", n)
	}
	tests := []struct {
		id                  string
		attempts, successes int
		quizzed             bool
	}{
		{rain, 5, 3, true},
		{sky, 1, 1, true},
		{sea, 2, 1, false}, // not in the quiz
	}
	for _, tt := range tests {
		got, err := repo.Get(context.Background(), tt.id)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if got.AttemptCount != tt.attempts || got.SuccessCount != tt.successes {
			t.Errorf("%s: %d/%d, want %d/%d", got.JapaneseText, got.SuccessCount, got.AttemptCount, tt.successes, tt.attempts)
		}
		if quizzed := got.LastAttemptedAt != nil && got.LastAttemptedAt.Equal(at); quizzed != tt.quizzed {
			t.Errorf("%s: lastAttemptedAt = %v, quizzed = %v, want %v", got.JapaneseText, got.LastAttemptedAt, quizzed, tt.quizzed)
		}
	}
	if after, _ := repo.Get(context.Background(), rain); !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Errorf("updatedAt changed from %v to %v; a quiz result isn't an edit", before.UpdatedAt, after.UpdatedAt)
	}
}

func TestPostgresDictionaryRepository_RecordResults_MalformedIDSavesNothing(t *testing.T) {
	repo, db := seed(t, word{japanese: "雨", hiragana: "あめ", english: "rain"})
	rain := idOf(t, db, "雨")

	_, err := repo.RecordResults(context.Background(), []repository.QuizResult{
		{ID: rain, Correct: true},
		{ID: "not-a-uuid", Correct: true},
	}, testNow)

	if !errors.Is(err, repository.ErrEntryNotFound) {
		t.Errorf("err = %v, want %v", err, repository.ErrEntryNotFound)
	}
	if got, _ := repo.Get(context.Background(), rain); got.AttemptCount != 0 {
		t.Errorf("attempts = %d; a failed call must save nothing", got.AttemptCount)
	}
}

func TestPostgresDictionaryRepository_Delete(t *testing.T) {
	repo, db := seed(t,
		word{japanese: "雨", hiragana: "あめ", english: "rain"},
		word{japanese: "空", hiragana: "そら", english: "sky"},
	)
	ctx := context.Background()
	id := idOf(t, db, "雨")

	if err := repo.Delete(ctx, id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.Get(ctx, id); !errors.Is(err, repository.ErrEntryNotFound) {
		t.Errorf("after Delete, Get: err = %v, want %v", err, repository.ErrEntryNotFound)
	}
	// The other entry is still there
	if got, _ := list(t, repo, repository.DictionaryListParams{Sort: repository.DefaultDictionarySort, Limit: 10}); !reflect.DeepEqual(got, []string{"空"}) {
		t.Errorf("left %v, want [空]", got)
	}

	for _, missing := range []string{id, "f2add063-2eb7-4062-b5ba-7f07b57f140c", "not-a-uuid", ""} {
		if err := repo.Delete(ctx, missing); !errors.Is(err, repository.ErrEntryNotFound) {
			t.Errorf("Delete(%q): err = %v, want %v", missing, err, repository.ErrEntryNotFound)
		}
	}
}
