// Package quiz holds the business logic for the flashcard quiz: picking which dictionary words
// to practise.
package quiz

import (
	"context"
	"fmt"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// Mode is how the words for a quiz are picked.
type Mode string

const (
	// ModeNewest picks the most recently added words, newest first
	ModeNewest Mode = "newest"
	// ModeRandom picks words at random from the whole dictionary, in random order
	ModeRandom Mode = "random"
)

const (
	// DefaultCount is how many words a quiz has when the request doesn't say
	DefaultCount = 30
	// MaxCount bounds one quiz
	MaxCount = 100
)

var (
	ErrInvalidMode  = fmt.Errorf("mode must be %q or %q", ModeNewest, ModeRandom)
	ErrInvalidCount = fmt.Errorf("count must be between 1 and %d", MaxCount)
)

type Service struct {
	entries repository.DictionaryRepository
}

func NewService(entries repository.DictionaryRepository) *Service {
	return &Service{entries: entries}
}

// SelectWords picks up to count words for a quiz, the way mode says. A dictionary with fewer
// words than count is not an error: every word comes back. It never returns nil.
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
		words, err = s.entries.Random(ctx, count)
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
