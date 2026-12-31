// Package grammar holds the business logic for the grammar collection: topics such as
// "Past tense", each with an ordered list of question and answer entries.
package grammar

import (
	"context"
	"errors"
	"fmt"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

const (
	// DefaultPageSize is how many topics the grammar page shows at a time. A topic carries all
	// of its entries, so a page holds fewer topics than the dictionary holds words.
	DefaultPageSize = 10
	// MaxPageSize bounds one request
	MaxPageSize = 50
)

var (
	ErrInvalidPage     = errors.New("page must be at least 1")
	ErrInvalidPageSize = fmt.Errorf("pageSize must be between 1 and %d", MaxPageSize)
)

// ListQuery asks for one page of topics. Page counts from 1.
type ListQuery struct {
	Page     int
	PageSize int
}

// Page is one page of topics, with what the frontend needs to draw the pager.
type Page struct {
	Topics     []model.GrammarTopic `json:"topics"`
	Page       int                  `json:"page"`
	PageSize   int                  `json:"pageSize"`
	Total      int                  `json:"total"`      // topics on all pages
	TotalPages int                  `json:"totalPages"` // 0 when there are none
}

type Service struct {
	topics repository.GrammarRepository
}

func NewService(topics repository.GrammarRepository) *Service {
	return &Service{topics: topics}
}

// List returns one page of topics, each with all of its entries. A page past the last one is
// not an error: it comes back empty, with the real total, so the frontend can step back.
func (s *Service) List(ctx context.Context, q ListQuery) (*Page, error) {
	if q.Page < 1 {
		return nil, ErrInvalidPage
	}
	if q.PageSize < 1 || q.PageSize > MaxPageSize {
		return nil, ErrInvalidPageSize
	}

	topics, total, err := s.topics.List(ctx, repository.GrammarListParams{
		Limit:  q.PageSize,
		Offset: (q.Page - 1) * q.PageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("list grammar topics: %w", err)
	}
	if topics == nil {
		topics = []model.GrammarTopic{} // [] in the JSON, not null
	}
	return &Page{
		Topics:     topics,
		Page:       q.Page,
		PageSize:   q.PageSize,
		Total:      total,
		TotalPages: (total + q.PageSize - 1) / q.PageSize,
	}, nil
}
