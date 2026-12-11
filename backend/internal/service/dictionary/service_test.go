package dictionary

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository/repotest"
)

func entries(n int) []model.DictionaryEntry {
	out := make([]model.DictionaryEntry, n)
	for i := range out {
		out[i] = model.DictionaryEntry{ID: fmt.Sprint(i)}
	}
	return out
}

func query(page, pageSize int) ListQuery {
	return ListQuery{Page: page, PageSize: pageSize, Sort: repository.DefaultDictionarySort}
}

func TestList_Pages(t *testing.T) {
	repo := &repotest.DictionaryRepository{Entries: entries(45)}
	svc := NewService(repo)

	tests := []struct {
		name                string
		page, pageSize      int
		wantFirst           string
		wantLen, wantOffset int
	}{
		{"first page", 1, 20, "0", 20, 0},
		{"middle page", 2, 20, "20", 20, 20},
		{"last, partial page", 3, 20, "40", 5, 40},
		{"past the end", 4, 20, "", 0, 60},
		{"a selection of 30", 1, 30, "0", 30, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.List(context.Background(), query(tt.page, tt.pageSize))
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(got.Entries) != tt.wantLen {
				t.Errorf("got %d entries, want %d", len(got.Entries), tt.wantLen)
			}
			if tt.wantLen > 0 && got.Entries[0].ID != tt.wantFirst {
				t.Errorf("first entry = %s, want %s", got.Entries[0].ID, tt.wantFirst)
			}
			if got.Entries == nil {
				t.Error("Entries is nil; it must encode as []")
			}
			if got.Page != tt.page || got.PageSize != tt.pageSize || got.Total != 45 {
				t.Errorf("page %d, size %d, total %d; want %d, %d, 45", got.Page, got.PageSize, got.Total, tt.page, tt.pageSize)
			}
			calls := repo.Calls()
			if last := calls[len(calls)-1]; last.Offset != tt.wantOffset || last.Limit != tt.pageSize {
				t.Errorf("asked the repository for offset %d limit %d, want %d and %d", last.Offset, last.Limit, tt.wantOffset, tt.pageSize)
			}
		})
	}
}

func TestList_TotalPages(t *testing.T) {
	tests := []struct{ total, pageSize, want int }{
		{0, 20, 0},
		{1, 20, 1},
		{20, 20, 1},
		{21, 20, 2},
		{100, 20, 5},
	}
	for _, tt := range tests {
		svc := NewService(&repotest.DictionaryRepository{Entries: entries(tt.total)})
		got, err := svc.List(context.Background(), query(1, tt.pageSize))
		if err != nil {
			t.Fatal(err)
		}
		if got.TotalPages != tt.want {
			t.Errorf("%d entries at %d a page: TotalPages = %d, want %d", tt.total, tt.pageSize, got.TotalPages, tt.want)
		}
	}
}

func TestList_PassesFiltersThrough(t *testing.T) {
	repo := &repotest.DictionaryRepository{}
	svc := NewService(repo)

	_, err := svc.List(context.Background(), ListQuery{
		Page: 1, PageSize: 20, Sort: repository.SortLowestSuccess, Search: "rain", Tag: "song",
	})
	if err != nil {
		t.Fatal(err)
	}
	got := repo.Calls()[0]
	if got.Sort != repository.SortLowestSuccess || got.Search != "rain" || got.Tag != "song" {
		t.Errorf("repository got %+v", got)
	}
}

func TestList_RejectsInvalidQueries(t *testing.T) {
	tests := []struct {
		name string
		q    ListQuery
		want error
	}{
		{"page 0", ListQuery{Page: 0, PageSize: 20, Sort: repository.SortNewest}, ErrInvalidPage},
		{"negative page", ListQuery{Page: -1, PageSize: 20, Sort: repository.SortNewest}, ErrInvalidPage},
		{"page size 0", ListQuery{Page: 1, PageSize: 0, Sort: repository.SortNewest}, ErrInvalidPageSize},
		{"page size over the max", ListQuery{Page: 1, PageSize: MaxPageSize + 1, Sort: repository.SortNewest}, ErrInvalidPageSize},
		{"unknown sort", ListQuery{Page: 1, PageSize: 20, Sort: "random"}, ErrInvalidSort},
		{"empty sort", ListQuery{Page: 1, PageSize: 20}, ErrInvalidSort},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.DictionaryRepository{}
			_, err := NewService(repo).List(context.Background(), tt.q)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(repo.Calls()) != 0 {
				t.Error("an invalid query reached the repository")
			}
		})
	}
}

func TestList_RepositoryError(t *testing.T) {
	dbErr := errors.New("connection refused")
	svc := NewService(&repotest.DictionaryRepository{Err: dbErr})

	if _, err := svc.List(context.Background(), query(1, 20)); !errors.Is(err, dbErr) {
		t.Fatalf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestCreate_StoresTheEntry(t *testing.T) {
	repo := &repotest.DictionaryRepository{}
	reading := "あめ"
	furigana := []model.FuriganaSegment{{Original: "雨", Reading: &reading}, {Original: "だ。"}}

	svc := NewService(repo)
	now := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	svc.now = func() time.Time { return now }
	got, err := svc.Create(context.Background(), NewEntry{
		JapaneseText: " 雨　", Hiragana: "あめ\n", EnglishTranslation: " rain ", // includes a full-width space
		ExampleJapanese: " 雨だ。 ", ExampleFurigana: furigana, ExampleEnglish: "It's rain.",
		SourceSong: "Song", SourceArtist: "   ",
		Tags: []string{" nature ", "", "noun", "nature"},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	example, english, song := "雨だ。", "It's rain.", "Song"
	want := model.DictionaryEntry{
		ID: got.ID, JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain",
		ExampleJapanese: &example, ExampleFurigana: furigana, ExampleEnglish: &english,
		SourceSong: &song, // the blank artist and absent lyrics line are nil
		Tags:       []string{"nature", "noun"},
		CreatedAt:  now, UpdatedAt: now,
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("created %+v, want %+v", *got, want)
	}
	if len(repo.Entries) != 1 || !reflect.DeepEqual(repo.Entries[0], want) {
		t.Errorf("repository holds %+v, want %+v", repo.Entries, want)
	}
}

func TestCreate_OnlyRequiredFields(t *testing.T) {
	got, err := NewService(&repotest.DictionaryRepository{}).Create(context.Background(), NewEntry{
		JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain",
		ExampleFurigana: []model.FuriganaSegment{},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if got.Tags == nil {
		t.Error("Tags is nil; it must encode as [], and the column is NOT NULL")
	}
	if got.ExampleFurigana != nil {
		t.Errorf("ExampleFurigana = %#v, want nil", got.ExampleFurigana)
	}
}

func TestCreate_RejectsInvalidEntries(t *testing.T) {
	valid := NewEntry{JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain"}
	tests := []struct {
		name   string
		change func(*NewEntry)
		want   error
	}{
		{"no Japanese", func(e *NewEntry) { e.JapaneseText = "" }, ErrMissingText},
		{"blank reading", func(e *NewEntry) { e.Hiragana = "　" }, ErrMissingText},
		{"blank English", func(e *NewEntry) { e.EnglishTranslation = " " }, ErrMissingText},
		{"furigana for another sentence", func(e *NewEntry) {
			e.ExampleJapanese = "雨だ。"
			e.ExampleFurigana = []model.FuriganaSegment{{Original: "空だ。"}}
		}, ErrFuriganaMismatch},
		{"furigana without a sentence", func(e *NewEntry) {
			e.ExampleFurigana = []model.FuriganaSegment{{Original: "雨だ。"}}
		}, ErrFuriganaMismatch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.DictionaryRepository{}
			in := valid
			tt.change(&in)
			if _, err := NewService(repo).Create(context.Background(), in); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
			if len(repo.Entries) != 0 {
				t.Error("an invalid entry reached the repository")
			}
		})
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	dbErr := errors.New("connection refused")
	svc := NewService(&repotest.DictionaryRepository{Err: dbErr})

	_, err := svc.Create(context.Background(), NewEntry{JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain"})
	if !errors.Is(err, dbErr) {
		t.Fatalf("err = %v, want it to wrap %v", err, dbErr)
	}
}

func TestCreate_RejectsDuplicatesAfterTrimming(t *testing.T) {
	repo := &repotest.DictionaryRepository{}
	svc := NewService(repo)
	in := NewEntry{JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain"}
	if _, err := svc.Create(context.Background(), in); err != nil {
		t.Fatalf("Create: %v", err)
	}

	in.JapaneseText, in.Hiragana = " 雨　", "あめ "
	if _, err := svc.Create(context.Background(), in); !errors.Is(err, repository.ErrEntryExists) {
		t.Fatalf("err = %v, want %v", err, repository.ErrEntryExists)
	}
}
