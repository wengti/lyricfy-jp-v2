package repotest

import (
	"context"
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

// Calls returns the parameters of every List call so far.
func (r *GrammarRepository) Calls() []repository.GrammarListParams {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]repository.GrammarListParams(nil), r.calls...)
}
