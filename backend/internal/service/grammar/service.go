// Package grammar holds the business logic for the grammar collection: topics such as
// "Past tense", each with an ordered list of question and answer entries. It lists them a page
// of topics at a time and adds new topics.
package grammar

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

const (
	// DefaultPageSize is how many topics the grammar page shows at a time. A topic carries all
	// of its entries, so a page holds fewer topics than the dictionary holds words.
	DefaultPageSize = 10
	// MaxPageSize bounds one request
	MaxPageSize = 50
	// MaxEntries bounds how many entries one new topic can bring, so one request can't be huge
	MaxEntries = 100
)

var (
	ErrInvalidPage     = errors.New("page must be at least 1")
	ErrInvalidPageSize = fmt.Errorf("pageSize must be between 1 and %d", MaxPageSize)

	ErrMissingName      = errors.New("name is required")
	ErrNoEntries        = errors.New("a topic needs at least one entry")
	ErrTooManyEntries   = fmt.Errorf("a topic can be added with at most %d entries", MaxEntries)
	ErrMissingEntryText = errors.New("every entry needs a question and an answer")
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
	now    func() time.Time // replaceable in tests
}

func NewService(topics repository.GrammarRepository) *Service {
	return &Service{topics: topics, now: time.Now}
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

// NewTopic is what the user fills in to add a topic: its name and its entries, in order.
type NewTopic struct {
	Name    string     `json:"name"`
	Entries []NewEntry `json:"entries"`
}

// NewEntry is one entry of a NewTopic.
type NewEntry struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// Create adds a topic with its entries and returns it as stored. Surrounding whitespace is
// trimmed, and the entries get positions 1, 2, 3... in the order given. A blank entry is
// rejected (the error says which, counting from 1) rather than dropped, so nothing the user
// typed is lost without a word. If a topic with the same name ignoring case exists, it returns
// repository.ErrTopicExists.
func (s *Service) Create(ctx context.Context, in NewTopic) (*model.GrammarTopic, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, ErrMissingName
	}
	if len(in.Entries) == 0 {
		return nil, ErrNoEntries
	}
	if len(in.Entries) > MaxEntries {
		return nil, ErrTooManyEntries
	}

	now := s.now().UTC()
	topic := model.GrammarTopic{Name: name, CreatedAt: now, UpdatedAt: now}
	for i, e := range in.Entries {
		entry := model.GrammarEntry{
			Position:  i + 1,
			Question:  strings.TrimSpace(e.Question),
			Answer:    strings.TrimSpace(e.Answer),
			CreatedAt: now,
			UpdatedAt: now,
		}
		if entry.Question == "" || entry.Answer == "" {
			return nil, fmt.Errorf("entry %d: %w", i+1, ErrMissingEntryText)
		}
		topic.Entries = append(topic.Entries, entry)
	}

	created, err := s.topics.Create(ctx, topic)
	if err != nil {
		return nil, fmt.Errorf("create grammar topic: %w", err)
	}
	return created, nil
}
