// Package quiz holds the business logic for the flashcard quiz: picking which dictionary words
// to practise, and recording how a finished quiz went.
package quiz

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// Mode is how the words for a quiz are picked.
type Mode string

const (
	// ModeNewest picks the most recently added words, newest first
	ModeNewest Mode = "newest"
	// ModeRandom picks words at random, in random order, from all but the RandomSkipNewest
	// most recently added words
	ModeRandom Mode = "random"
)

const (
	// DefaultCount is how many words a quiz has when the request doesn't say
	DefaultCount = 30
	// MaxCount bounds one quiz
	MaxCount = 100
	// RandomSkipNewest is how many of the most recently added words a random quiz leaves out,
	// so it practises older words rather than the ones a newest quiz already covers
	RandomSkipNewest = 30
)

var (
	ErrInvalidMode    = fmt.Errorf("mode must be %q or %q", ModeNewest, ModeRandom)
	ErrInvalidCount   = fmt.Errorf("count must be between 1 and %d", MaxCount)
	ErrInvalidResults = fmt.Errorf("results must name between 1 and %d words, each once", MaxCount)
	ErrUnknownWord    = errors.New("a result names a word ID that isn't valid")
)

type Service struct {
	entries repository.DictionaryRepository
	now     func() time.Time // replaceable in tests
}

func NewService(entries repository.DictionaryRepository) *Service {
	return &Service{entries: entries, now: time.Now}
}

// SelectWords picks up to count words for a quiz, the way mode says. Fewer words to pick from
// than count is not an error: every one comes back. It never returns nil.
func (s *Service) SelectWords(ctx context.Context, mode Mode, count int) ([]model.DictionaryEntry, error) {
	if count < 1 || count > MaxCount {
		return nil, ErrInvalidCount
	}

	var (
		words []model.DictionaryEntry
		err   error
	)
	switch mode {
	case ModeNewest:
		words, _, err = s.entries.List(ctx, repository.DictionaryListParams{
			Sort:  repository.SortNewest,
			Limit: count,
		})
	case ModeRandom:
		words, err = s.entries.Random(ctx, count, RandomSkipNewest)
	default:
		return nil, ErrInvalidMode
	}
	if err != nil {
		return nil, fmt.Errorf("select %s quiz words: %w", mode, err)
	}
	if words == nil {
		words = []model.DictionaryEntry{} // [] in the JSON, not null
	}
	return words, nil
}

// RecordResults saves the answers of a finished quiz: each word gets one more attempt, and one
// more success if it was answered correctly. A quiz left unfinished is never sent, so its words
// keep their counts. All results are saved or none are. Words deleted during the quiz are
// skipped; it returns how many words were updated.
func (s *Service) RecordResults(ctx context.Context, results []repository.QuizResult) (int, error) {
	if len(results) < 1 || len(results) > MaxCount {
		return 0, ErrInvalidResults
	}
	seen := make(map[string]bool, len(results))
	for _, r := range results {
		if r.ID == "" || seen[r.ID] {
			return 0, ErrInvalidResults
		}
		seen[r.ID] = true
	}

	n, err := s.entries.RecordResults(ctx, results, s.now().UTC())
	if errors.Is(err, repository.ErrEntryNotFound) {
		return 0, ErrUnknownWord
	}
	if err != nil {
		return 0, fmt.Errorf("record quiz results: %w", err)
	}
	return n, nil
}
