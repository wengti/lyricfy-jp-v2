package grammar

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

func topics(n int) []model.GrammarTopic {
	out := make([]model.GrammarTopic, n)
	for i := range out {
		out[i] = model.GrammarTopic{ID: fmt.Sprint(i), Entries: []model.GrammarEntry{}}
	}
	return out
}

func TestList_Pages(t *testing.T) {
	repo := &repotest.GrammarRepository{Topics: topics(25)}
	svc := NewService(repo)

	tests := []struct {
		name                string
		page, pageSize      int
		wantFirst           string
		wantLen, wantOffset int
	}{
		{"first page", 1, 10, "0", 10, 0},
		{"middle page", 2, 10, "10", 10, 10},
		{"last, partial page", 3, 10, "20", 5, 20},
		{"past the end", 4, 10, "", 0, 30},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.List(context.Background(), ListQuery{Page: tt.page, PageSize: tt.pageSize})
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			if len(got.Topics) != tt.wantLen {
				t.Errorf("got %d topics, want %d", len(got.Topics), tt.wantLen)
			}
			if tt.wantLen > 0 && got.Topics[0].ID != tt.wantFirst {
				t.Errorf("first topic = %s, want %s", got.Topics[0].ID, tt.wantFirst)
			}
			if got.Topics == nil {
				t.Error("Topics is nil; it must encode as []")
			}
			if got.Page != tt.page || got.PageSize != tt.pageSize || got.Total != 25 || got.TotalPages != 3 {
				t.Errorf("page %d, size %d, total %d, pages %d; want %d, %d, 25, 3",
					got.Page, got.PageSize, got.Total, got.TotalPages, tt.page, tt.pageSize)
			}
			calls := repo.Calls()
			want := repository.GrammarListParams{Limit: tt.pageSize, Offset: tt.wantOffset}
			if last := calls[len(calls)-1]; last != want {
				t.Errorf("asked the repository for %+v, want %+v", last, want)
			}
		})
	}
}

func TestList_TotalPages(t *testing.T) {
	tests := []struct{ total, pageSize, want int }{
		{0, 10, 0},
		{1, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
	}
	for _, tt := range tests {
		svc := NewService(&repotest.GrammarRepository{Topics: topics(tt.total)})
		got, err := svc.List(context.Background(), ListQuery{Page: 1, PageSize: tt.pageSize})
		if err != nil {
			t.Fatal(err)
		}
		if got.TotalPages != tt.want {
			t.Errorf("%d topics at %d a page: TotalPages = %d, want %d", tt.total, tt.pageSize, got.TotalPages, tt.want)
		}
	}
}

func TestList_RejectsInvalidQueries(t *testing.T) {
	tests := []struct {
		name string
		q    ListQuery
		want error
	}{
		{"page 0", ListQuery{Page: 0, PageSize: 10}, ErrInvalidPage},
		{"negative page", ListQuery{Page: -1, PageSize: 10}, ErrInvalidPage},
		{"page size 0", ListQuery{Page: 1, PageSize: 0}, ErrInvalidPageSize},
		{"page size over the max", ListQuery{Page: 1, PageSize: MaxPageSize + 1}, ErrInvalidPageSize},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.GrammarRepository{}
			_, err := NewService(repo).List(context.Background(), tt.q)
			if !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if len(repo.Calls()) != 0 {
				t.Error("an invalid query reached the repository")
			}
		})
	}
}

func TestList_RepositoryError(t *testing.T) {
	boom := errors.New("boom")
	_, err := NewService(&repotest.GrammarRepository{Err: boom}).List(context.Background(), ListQuery{Page: 1, PageSize: 10})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want it to wrap %v", err, boom)
	}
}

var createdAt = time.Date(2026, 4, 1, 9, 0, 0, 0, time.UTC)

func newTestService(repo *repotest.GrammarRepository) *Service {
	svc := NewService(repo)
	svc.now = func() time.Time { return createdAt }
	return svc
}

func TestCreate_StoresTheTopic(t *testing.T) {
	repo := &repotest.GrammarRepository{}

	got, err := newTestService(repo).Create(context.Background(), NewTopic{
		Name: "  Past tense ",
		Entries: []NewEntry{
			{Question: " るverb (ichidan) ", Answer: " た "},
			{Question: "るverb (godan)", Answer: "った"},
		},
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	want := model.GrammarTopic{
		ID: "topic-1", Name: "Past tense", CreatedAt: createdAt, UpdatedAt: createdAt,
		Entries: []model.GrammarEntry{
			{ID: "topic-1-entry-1", Position: 1, Question: "るverb (ichidan)", Answer: "た", CreatedAt: createdAt, UpdatedAt: createdAt},
			{ID: "topic-1-entry-2", Position: 2, Question: "るverb (godan)", Answer: "った", CreatedAt: createdAt, UpdatedAt: createdAt},
		},
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got  %+v\nwant %+v", *got, want)
	}
	if !reflect.DeepEqual(repo.Topics, []model.GrammarTopic{want}) {
		t.Errorf("stored %+v", repo.Topics)
	}
}

func TestCreate_RejectsInvalidTopics(t *testing.T) {
	one := []NewEntry{{Question: "する", Answer: "した"}}
	tooMany := make([]NewEntry, MaxEntries+1)
	for i := range tooMany {
		tooMany[i] = NewEntry{Question: "q", Answer: "a"}
	}

	tests := []struct {
		name    string
		in      NewTopic
		want    error
		wantMsg string
	}{
		{"no name", NewTopic{Entries: one}, ErrMissingName, "name is required"},
		{"blank name", NewTopic{Name: "   ", Entries: one}, ErrMissingName, "name is required"},
		{"no entries", NewTopic{Name: "Past tense"}, ErrNoEntries, "a topic needs at least one entry"},
		{"too many entries", NewTopic{Name: "Past tense", Entries: tooMany}, ErrTooManyEntries, "a topic can be added with at most 100 entries"},
		{"blank question", NewTopic{Name: "Past tense", Entries: []NewEntry{one[0], {Question: " ", Answer: "た"}}},
			ErrMissingEntryText, "entry 2: every entry needs a question and an answer"},
		{"missing answer", NewTopic{Name: "Past tense", Entries: []NewEntry{{Question: "する"}}},
			ErrMissingEntryText, "entry 1: every entry needs a question and an answer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &repotest.GrammarRepository{}
			_, err := newTestService(repo).Create(context.Background(), tt.in)
			if !errors.Is(err, tt.want) || err.Error() != tt.wantMsg {
				t.Errorf("err = %v, want %q", err, tt.wantMsg)
			}
			if len(repo.Topics) != 0 {
				t.Error("an invalid topic was stored")
			}
		})
	}
}

func TestCreate_AtTheEntryLimit(t *testing.T) {
	entries := make([]NewEntry, MaxEntries)
	for i := range entries {
		entries[i] = NewEntry{Question: "q", Answer: "a"}
	}
	got, err := newTestService(&repotest.GrammarRepository{}).Create(context.Background(), NewTopic{Name: "Big", Entries: entries})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if last := got.Entries[len(got.Entries)-1]; last.Position != MaxEntries {
		t.Errorf("last position = %d, want %d", last.Position, MaxEntries)
	}
}

func TestCreate_NameTaken(t *testing.T) {
	repo := &repotest.GrammarRepository{Topics: []model.GrammarTopic{{ID: "1", Name: "Past tense"}}}

	_, err := newTestService(repo).Create(context.Background(), NewTopic{Name: " past TENSE ", Entries: []NewEntry{{Question: "する", Answer: "した"}}})

	if !errors.Is(err, repository.ErrTopicExists) {
		t.Errorf("err = %v, want ErrTopicExists", err)
	}
}

func TestCreate_RepositoryError(t *testing.T) {
	boom := errors.New("boom")
	_, err := newTestService(&repotest.GrammarRepository{Err: boom}).Create(context.Background(),
		NewTopic{Name: "Past tense", Entries: []NewEntry{{Question: "する", Answer: "した"}}})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want it to wrap %v", err, boom)
	}
}
