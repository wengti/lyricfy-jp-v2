package repotest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// GrammarRepository is an in-memory repository.GrammarRepository for testing the layers above
// it. It pages through Topics in the order given; ordering topics and their entries is SQL,
// tested against a real database in the repository package. Calls records what each List was
// asked for.
type GrammarRepository struct {
	// Err, when set, is returned by every method, to test what happens when the database fails
	Err    error
	Topics []model.GrammarTopic

	mu    sync.Mutex
	calls []repository.GrammarListParams
}

var _ repository.GrammarRepository = (*GrammarRepository)(nil)

func (r *GrammarRepository) List(_ context.Context, p repository.GrammarListParams) ([]model.GrammarTopic, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, p)
	if r.Err != nil {
		return nil, 0, r.Err
	}
	start := min(p.Offset, len(r.Topics))
	end := min(start+p.Limit, len(r.Topics))
	return r.Topics[start:end], len(r.Topics), nil
}

// Create appends t to Topics with made-up IDs, unless a topic's name already matches ignoring
// case.
func (r *GrammarRepository) Create(_ context.Context, t model.GrammarTopic) (*model.GrammarTopic, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Err != nil {
		return nil, r.Err
	}
	for _, old := range r.Topics {
		if strings.EqualFold(old.Name, t.Name) {
			return nil, repository.ErrTopicExists
		}
	}
	t.ID = fmt.Sprintf("topic-%d", len(r.Topics)+1)
	t.Entries = slices.Clone(t.Entries)
	for i := range t.Entries {
		t.Entries[i].ID = fmt.Sprintf("%s-entry-%d", t.ID, i+1)
	}
	r.Topics = append(r.Topics, t)
	return &t, nil
}

// Calls returns the parameters of every List call so far.
func (r *GrammarRepository) Calls() []repository.GrammarListParams {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]repository.GrammarListParams(nil), r.calls...)
}
