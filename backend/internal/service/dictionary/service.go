// Package dictionary holds the business logic for the vocabulary list: listing it a page at a
// time, sorted and filtered, and adding to it.
package dictionary

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

const (
	// DefaultPageSize is what the dictionary page shows at a time
	DefaultPageSize = 20
	// MaxPageSize bounds one request. It leaves room for selections like "best 30".
	MaxPageSize = 100
)

var (
	ErrInvalidPage     = errors.New("page must be at least 1")
	ErrInvalidPageSize = fmt.Errorf("pageSize must be between 1 and %d", MaxPageSize)
	ErrInvalidSort     = errors.New("unknown sort")

	ErrMissingText      = errors.New("japaneseText, hiragana and englishTranslation are required")
	ErrFuriganaMismatch = errors.New("exampleFurigana must spell out exampleJapanese")
)

// ListQuery asks for one page of the dictionary. Page counts from 1.
type ListQuery struct {
	Page     int
	PageSize int
	Sort     repository.DictionarySort
	Search   string
	Tag      string
}

// Page is one page of entries, with what the frontend needs to draw the pager.
type Page struct {
	Entries    []model.DictionaryEntry `json:"entries"`
	Page       int                     `json:"page"`
	PageSize   int                     `json:"pageSize"`
	Total      int                     `json:"total"`      // entries matching the filters, on all pages
	TotalPages int                     `json:"totalPages"` // 0 when nothing matches
}

type Service struct {
	entries repository.DictionaryRepository
	now     func() time.Time // replaceable in tests
}

func NewService(entries repository.DictionaryRepository) *Service {
	return &Service{entries: entries, now: time.Now}
}

// List returns one page of the dictionary. A page past the last one is not an error: it comes
// back empty, with the real total, so the frontend can step back.
func (s *Service) List(ctx context.Context, q ListQuery) (*Page, error) {
	if q.Page < 1 {
		return nil, ErrInvalidPage
	}
	if q.PageSize < 1 || q.PageSize > MaxPageSize {
		return nil, ErrInvalidPageSize
	}
	if !q.Sort.Valid() {
		return nil, ErrInvalidSort
	}

	entries, total, err := s.entries.List(ctx, repository.DictionaryListParams{
		Sort:   q.Sort,
		Search: q.Search,
		Tag:    q.Tag,
		Limit:  q.PageSize,
		Offset: (q.Page - 1) * q.PageSize,
	})
	if err != nil {
		return nil, fmt.Errorf("list dictionary entries: %w", err)
	}
	if entries == nil {
		entries = []model.DictionaryEntry{} // [] in the JSON, not null
	}
	return &Page{
		Entries:    entries,
		Page:       q.Page,
		PageSize:   q.PageSize,
		Total:      total,
		TotalPages: (total + q.PageSize - 1) / q.PageSize,
	}, nil
}

// NewEntry is what the user fills in to add a word. Everything after EnglishTranslation is
// optional.
type NewEntry struct {
	JapaneseText       string                  `json:"japaneseText"`
	Hiragana           string                  `json:"hiragana"`
	EnglishTranslation string                  `json:"englishTranslation"`
	ExampleJapanese    string                  `json:"exampleJapanese"`
	ExampleFurigana    []model.FuriganaSegment `json:"exampleFurigana"`
	ExampleEnglish     string                  `json:"exampleEnglish"`
	SourceSong         string                  `json:"sourceSong"`
	SourceArtist       string                  `json:"sourceArtist"`
	SourceLyricsLine   string                  `json:"sourceLyricsLine"`
	Tags               []string                `json:"tags"`
}

// Create adds a word to the dictionary and returns the stored entry. Surrounding whitespace is
// trimmed, and blank optional fields count as absent. If the dictionary
// already has a word with the same Japanese and reading, it returns repository.ErrEntryExists.
func (s *Service) Create(ctx context.Context, in NewEntry) (*model.DictionaryEntry, error) {
	now := s.now().UTC()
	entry := model.DictionaryEntry{
		JapaneseText:       strings.TrimSpace(in.JapaneseText),
		Hiragana:           strings.TrimSpace(in.Hiragana),
		EnglishTranslation: strings.TrimSpace(in.EnglishTranslation),
		ExampleJapanese:    optional(in.ExampleJapanese),
		ExampleEnglish:     optional(in.ExampleEnglish),
		SourceSong:         optional(in.SourceSong),
		SourceArtist:       optional(in.SourceArtist),
		SourceLyricsLine:   optional(in.SourceLyricsLine),
		Tags:               cleanTags(in.Tags),
		CreatedAt:          now,
		UpdatedAt:          now,
	}
	if entry.JapaneseText == "" || entry.Hiragana == "" || entry.EnglishTranslation == "" {
		return nil, ErrMissingText
	}
	if len(in.ExampleFurigana) > 0 {
		// The frontend shows the furigana in place of the sentence, so if they differed it would
		// show the wrong sentence
		if spell(in.ExampleFurigana) != strings.TrimSpace(in.ExampleJapanese) {
			return nil, ErrFuriganaMismatch
		}
		entry.ExampleFurigana = in.ExampleFurigana
	}

	created, err := s.entries.Create(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("create dictionary entry: %w", err)
	}
	return created, nil
}

// optional trims s and returns nil if nothing is left.
func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

// cleanTags trims tags and drops blanks and repeats, keeping the order. It never returns nil.
func cleanTags(tags []string) []string {
	out := []string{}
	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" && !slices.Contains(out, tag) {
			out = append(out, tag)
		}
	}
	return out
}

// spell joins furigana segments back into the sentence they annotate.
func spell(segments []model.FuriganaSegment) string {
	var b strings.Builder
	for _, seg := range segments {
		b.WriteString(seg.Original)
	}
	return strings.TrimSpace(b.String())
}
