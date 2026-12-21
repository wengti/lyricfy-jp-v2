package repotest

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// DictionaryRepository is an in-memory repository.DictionaryRepository for testing the layers
// above it. It pages through Entries in the order given but doesn't sort, search or filter by
// tag: that's SQL, tested against a real database in the repository package. Random isn't
// random either: it skips the first skipNewest entries (Entries are taken to be newest first)
// and returns the next ones, so tests are repeatable. Calls records what each List was asked for
// and RandomCalls each Random call, so tests can check what reached the repository.
type DictionaryRepository struct {
	// Err, when set, is returned by every method, to test what happens when the database fails
	Err     error
	Entries []model.DictionaryEntry

	mu          sync.Mutex
	calls       []repository.DictionaryListParams
	randomCalls []RandomCall
}

// RandomCall is what one Random call was asked for.
type RandomCall struct {
	Limit, SkipNewest int
}

var _ repository.DictionaryRepository = (*DictionaryRepository)(nil)

func (r *DictionaryRepository) List(_ context.Context, p repository.DictionaryListParams) ([]model.DictionaryEntry, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, p)
	if r.Err != nil {
		return nil, 0, r.Err
	}
	start := min(p.Offset, len(r.Entries))
	end := min(start+p.Limit, len(r.Entries))
	return r.Entries[start:end], len(r.Entries), nil
}

// Create appends e to Entries with a made-up ID, unless the word is already there.
func (r *DictionaryRepository) Create(_ context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	for _, old := range r.Entries {
		if old.JapaneseText == e.JapaneseText && old.Hiragana == e.Hiragana {
			return nil, repository.ErrEntryExists
		}
	}
	e.ID = fmt.Sprintf("new-%d", len(r.Entries)+1)
	r.Entries = append(r.Entries, e)
	return &e, nil
}

// Random skips the first skipNewest entries and returns the next limit, in order.
func (r *DictionaryRepository) Random(_ context.Context, limit, skipNewest int) ([]model.DictionaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.randomCalls = append(r.randomCalls, RandomCall{Limit: limit, SkipNewest: skipNewest})
	if r.Err != nil {
		return nil, r.Err
	}
	start := min(skipNewest, len(r.Entries))
	end := min(start+limit, len(r.Entries))
	return r.Entries[start:end], nil
}

// Get returns a copy of the entry with this ID.
func (r *DictionaryRepository) Get(_ context.Context, id string) (*model.DictionaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	for _, e := range r.Entries {
		if e.ID == id {
			return &e, nil
		}
	}
	return nil, repository.ErrEntryNotFound
}

// Update replaces the entry with e's ID, keeping its CreatedAt, unless another entry already
// has e's Japanese and reading.
func (r *DictionaryRepository) Update(_ context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	for _, old := range r.Entries {
		if old.ID != e.ID && old.JapaneseText == e.JapaneseText && old.Hiragana == e.Hiragana {
			return nil, repository.ErrEntryExists
		}
	}
	for i, old := range r.Entries {
		if old.ID == e.ID {
			e.CreatedAt = old.CreatedAt
			r.Entries[i] = e
			return &e, nil
		}
	}
	return nil, repository.ErrEntryNotFound
}

// Delete removes the entry with this ID.
func (r *DictionaryRepository) Delete(_ context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return r.Err
	}
	for i, e := range r.Entries {
		if e.ID == id {
			r.Entries = append(r.Entries[:i:i], r.Entries[i+1:]...)
			return nil
		}
	}
	return repository.ErrEntryNotFound
}

// RecordResults updates the counts of the entries the results name, skipping unknown IDs, as
// the real one does. It doesn't check IDs are UUIDs.
func (r *DictionaryRepository) RecordResults(_ context.Context, results []repository.QuizResult, at time.Time) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return 0, r.Err
	}
	updated := 0
	for _, res := range results {
		for i := range r.Entries {
			if r.Entries[i].ID != res.ID {
				continue
			}
			r.Entries[i].AttemptCount++
			if res.Correct {
				r.Entries[i].SuccessCount++
			}
			r.Entries[i].LastAttemptedAt = &at
			updated++
		}
	}
	return updated, nil
}

// RandomCalls returns what every Random call so far was asked for.
func (r *DictionaryRepository) RandomCalls() []RandomCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]RandomCall(nil), r.randomCalls...)
}

// Calls returns the parameters of every List call so far.
func (r *DictionaryRepository) Calls() []repository.DictionaryListParams {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]repository.DictionaryListParams(nil), r.calls...)
}
