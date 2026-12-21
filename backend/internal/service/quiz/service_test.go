package quiz

import (
	"context"
	"errors"
	"fmt"
	"slices"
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

func ids(words []model.DictionaryEntry) []string {
	out := make([]string, len(words))
	for i, w := range words {
		out[i] = w.ID
	}
	return out
}

func TestSelectWords_Newest(t *testing.T) {
	repo := &repotest.DictionaryRepository{Entries: entries(30)}

	got, err := NewService(repo).SelectWords(context.Background(), ModeNewest, 5)

	if err != nil {
		t.Fatalf("SelectWords: %v", err)
	}
	if want := []string{"0", "1", "2", "3", "4"}; !slices.Equal(ids(got), want) {
		t.Errorf("got %v, want %v", ids(got), want)
	}
	want := repository.DictionaryListParams{Sort: repository.SortNewest, Limit: 5}
	if calls := repo.Calls(); len(calls) != 1 || calls[0] != want {
		t.Errorf("repository List calls = %+v, want one with %+v", calls, want)
	}
	if calls := repo.RandomCalls(); len(calls) != 0 {
		t.Errorf("Random was called: %v", calls)
	}
}

func TestSelectWords_Random(t *testing.T) {
	repo := &repotest.DictionaryRepository{Entries: entries(RandomSkipNewest + 30)}

	got, err := NewService(repo).SelectWords(context.Background(), ModeRandom, 7)

	if err != nil {
		t.Fatalf("SelectWords: %v", err)
	}
	if len(got) != 7 {
		t.Errorf("got %d words, want 7", len(got))
	}
	want := []repotest.RandomCall{{Limit: 7, SkipNewest: RandomSkipNewest}}
	if calls := repo.RandomCalls(); !slices.Equal(calls, want) {
		t.Errorf("repository Random calls = %+v, want %+v", calls, want)
	}
	if calls := repo.Calls(); len(calls) != 0 {
		t.Errorf("List was called: %v", calls)
	}
}

func TestSelectWords_FewerWordsThanCount(t *testing.T) {
	for _, mode := range []Mode{ModeNewest, ModeRandom} {
		t.Run(string(mode), func(t *testing.T) {
			n := 3
			if mode == ModeRandom {
				n += RandomSkipNewest // the newest are never picked
			}
			svc := NewService(&repotest.DictionaryRepository{Entries: entries(n)})

			got, err := svc.SelectWords(context.Background(), mode, 20)

			if err != nil {
				t.Fatalf("SelectWords: %v", err)
			}
			if len(got) != 3 {
				t.Errorf("got %d words, want all 3", len(got))
			}
		})
	}
}

func TestSelectWords_EmptyDictionaryIsAnEmptyList(t *testing.T) {
	for _, mode := range []Mode{ModeNewest, ModeRandom} {
		t.Run(string(mode), func(t *testing.T) {
			got, err := NewService(&repotest.DictionaryRepository{}).SelectWords(context.Background(), mode, 10)

			if err != nil {
				t.Fatalf("SelectWords: %v", err)
			}
			if got == nil || len(got) != 0 {
				t.Errorf("got %#v, want an empty, non-nil slice", got)
			}
		})
	}
}

func TestSelectWords_RejectsBadInput(t *testing.T) {
	tests := []struct {
		name  string
		mode  Mode
		count int
		want  error
	}{
		{"unknown mode", "weakest", 10, ErrInvalidMode},
		{"empty mode", "", 10, ErrInvalidMode},
		{"zero count", ModeNewest, 0, ErrInvalidCount},
		{"negative count", ModeRandom, -1, ErrInvalidCount},
		{"count over the max", ModeNewest, MaxCount + 1, ErrInvalidCount},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.DictionaryRepository{Entries: entries(5)}

			_, err := NewService(repo).SelectWords(context.Background(), tt.mode, tt.count)

			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if len(repo.Calls()) != 0 || len(repo.RandomCalls()) != 0 {
				t.Error("bad input reached the repository")
			}
		})
	}
}

func TestSelectWords_MaxCountIsAllowed(t *testing.T) {
	_, err := NewService(&repotest.DictionaryRepository{}).SelectWords(context.Background(), ModeNewest, MaxCount)
	if err != nil {
		t.Errorf("SelectWords(%d): %v", MaxCount, err)
	}
}

func TestSelectWords_RepositoryError(t *testing.T) {
	boom := errors.New("connection lost")
	for _, mode := range []Mode{ModeNewest, ModeRandom} {
		t.Run(string(mode), func(t *testing.T) {
			svc := NewService(&repotest.DictionaryRepository{Err: boom})

			_, err := svc.SelectWords(context.Background(), mode, 10)

			if !errors.Is(err, boom) {
				t.Errorf("err = %v, want it to wrap %v", err, boom)
			}
		})
	}
}

func TestRecordResults(t *testing.T) {
	repo := &repotest.DictionaryRepository{Entries: entries(3)}
	repo.Entries[1].AttemptCount, repo.Entries[1].SuccessCount = 4, 2
	svc := NewService(repo)
	at := time.Date(2026, 12, 12, 9, 0, 0, 0, time.FixedZone("JST", 9*60*60))
	svc.now = func() time.Time { return at }

	n, err := svc.RecordResults(context.Background(), []repository.QuizResult{
		{ID: "0", Correct: true},
		{ID: "1", Correct: false},
		{ID: "gone", Correct: true}, // deleted during the quiz
	})

	if err != nil {
		t.Fatalf("RecordResults: %v", err)
	}
	if n != 2 {
		t.Errorf("recorded %d, want 2", n)
	}
	type counts struct{ attempts, successes int }
	want := []counts{{1, 1}, {5, 2}, {0, 0}}
	for i, e := range repo.Entries {
		if got := (counts{e.AttemptCount, e.SuccessCount}); got != want[i] {
			t.Errorf("entry %s: got %+v, want %+v", e.ID, got, want[i])
		}
	}
	if last := repo.Entries[0].LastAttemptedAt; last == nil || !last.Equal(at) || last.Location() != time.UTC {
		t.Errorf("lastAttemptedAt = %v, want %v in UTC", last, at)
	}
	if repo.Entries[2].LastAttemptedAt != nil {
		t.Error("an entry that wasn't quizzed got a last attempt")
	}
}

func TestRecordResults_RejectsBadInput(t *testing.T) {
	tooMany := make([]repository.QuizResult, MaxCount+1)
	for i := range tooMany {
		tooMany[i].ID = fmt.Sprint(i)
	}
	tests := []struct {
		name    string
		results []repository.QuizResult
	}{
		{"nil", nil},
		{"empty", []repository.QuizResult{}},
		{"over the max", tooMany},
		{"empty id", []repository.QuizResult{{ID: ""}}},
		{"repeated id", []repository.QuizResult{{ID: "0", Correct: true}, {ID: "0"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.DictionaryRepository{Entries: entries(3)}

			_, err := NewService(repo).RecordResults(context.Background(), tt.results)

			if !errors.Is(err, ErrInvalidResults) {
				t.Errorf("err = %v, want %v", err, ErrInvalidResults)
			}
			for _, e := range repo.Entries {
				if e.AttemptCount != 0 {
					t.Fatalf("bad input changed entry %s", e.ID)
				}
			}
		})
	}
}

func TestRecordResults_MalformedIDIsUnknownWord(t *testing.T) {
	repo := &repotest.DictionaryRepository{Err: repository.ErrEntryNotFound}

	_, err := NewService(repo).RecordResults(context.Background(), []repository.QuizResult{{ID: "x"}})

	if !errors.Is(err, ErrUnknownWord) {
		t.Errorf("err = %v, want %v", err, ErrUnknownWord)
	}
}

func TestRecordResults_RepositoryError(t *testing.T) {
	boom := errors.New("connection lost")

	_, err := NewService(&repotest.DictionaryRepository{Err: boom}).RecordResults(context.Background(), []repository.QuizResult{{ID: "0"}})

	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want it to wrap %v", err, boom)
	}
}
