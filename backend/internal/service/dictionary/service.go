// Package dictionary holds the business logic for the vocabulary list: listing it a page at a
// time, sorted and filtered, adding to it, editing it and deleting from it.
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
	ErrInvalidCounts    = errors.New("attemptCount and successCount can't be negative, and successCount can't exceed attemptCount")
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
	if len(in.ExampleFurigana) > 0 {
		entry.ExampleFurigana = in.ExampleFurigana
	}
	if err := validate(&entry); err != nil {
		return nil, err
	}

	created, err := s.entries.Create(ctx, entry)
	if err != nil {
		return nil, fmt.Errorf("create dictionary entry: %w", err)
	}
	return created, nil
}

// EntryUpdate changes some fields of an entry. A field left out of the JSON (or sent as null)
// keeps its value. A blank optional text field, an empty exampleFurigana or an empty tags list
// clears it, as when creating.
//
// The quiz records results by sending attemptCount and successCount: they're the new totals,
// not increments.
type EntryUpdate struct {
	JapaneseText       *string                  `json:"japaneseText"`
	Hiragana           *string                  `json:"hiragana"`
	EnglishTranslation *string                  `json:"englishTranslation"`
	ExampleJapanese    *string                  `json:"exampleJapanese"`
	ExampleFurigana    *[]model.FuriganaSegment `json:"exampleFurigana"`
	ExampleEnglish     *string                  `json:"exampleEnglish"`
	SourceSong         *string                  `json:"sourceSong"`
	SourceArtist       *string                  `json:"sourceArtist"`
	SourceLyricsLine   *string                  `json:"sourceLyricsLine"`
	Tags               *[]string                `json:"tags"`
	AttemptCount       *int                     `json:"attemptCount"`
	SuccessCount       *int                     `json:"successCount"`
}

// Update applies in to the entry with this ID and returns it as stored. The result must pass
// the same checks as a new entry, and the counts must make sense together. When attemptCount
// goes up, lastAttemptedAt becomes now. It returns repository.ErrEntryNotFound for an unknown
// ID, and repository.ErrEntryExists if the new Japanese and reading belong to another entry.
func (s *Service) Update(ctx context.Context, id string, in EntryUpdate) (*model.DictionaryEntry, error) {
	entry, err := s.entries.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get dictionary entry: %w", err)
	}
	now := s.now().UTC()

	if in.JapaneseText != nil {
		entry.JapaneseText = strings.TrimSpace(*in.JapaneseText)
	}
	if in.Hiragana != nil {
		entry.Hiragana = strings.TrimSpace(*in.Hiragana)
	}
	if in.EnglishTranslation != nil {
		entry.EnglishTranslation = strings.TrimSpace(*in.EnglishTranslation)
	}
	setOptional(&entry.ExampleJapanese, in.ExampleJapanese)
	setOptional(&entry.ExampleEnglish, in.ExampleEnglish)
	setOptional(&entry.SourceSong, in.SourceSong)
	setOptional(&entry.SourceArtist, in.SourceArtist)
	setOptional(&entry.SourceLyricsLine, in.SourceLyricsLine)
	if in.ExampleFurigana != nil {
		entry.ExampleFurigana = *in.ExampleFurigana
		if len(entry.ExampleFurigana) == 0 {
			entry.ExampleFurigana = nil
		}
	}
	if in.Tags != nil {
		entry.Tags = cleanTags(*in.Tags)
	}
	if in.AttemptCount != nil {
		if *in.AttemptCount > entry.AttemptCount {
			entry.LastAttemptedAt = &now
		}
		entry.AttemptCount = *in.AttemptCount
	}
	if in.SuccessCount != nil {
		entry.SuccessCount = *in.SuccessCount
	}
	entry.UpdatedAt = now

	if err := validate(entry); err != nil {
		return nil, err
	}
	if entry.AttemptCount < 0 || entry.SuccessCount < 0 || entry.SuccessCount > entry.AttemptCount {
		return nil, ErrInvalidCounts
	}

	updated, err := s.entries.Update(ctx, *entry)
	if err != nil {
		return nil, fmt.Errorf("update dictionary entry: %w", err)
	}
	return updated, nil
}

// Delete removes the entry with this ID. It returns repository.ErrEntryNotFound for an unknown ID.
func (s *Service) Delete(ctx context.Context, id string) error {
	if err := s.entries.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete dictionary entry: %w", err)
	}
	return nil
}

// validate checks the rules every stored entry follows, new or edited.
func validate(e *model.DictionaryEntry) error {
	if e.JapaneseText == "" || e.Hiragana == "" || e.EnglishTranslation == "" {
		return ErrMissingText
	}
	// The frontend shows the furigana in place of the sentence, so if they differed it would
	// show the wrong sentence
	if len(e.ExampleFurigana) > 0 {
		sentence := ""
		if e.ExampleJapanese != nil {
			sentence = *e.ExampleJapanese
		}
		if spell(e.ExampleFurigana) != sentence {
			return ErrFuriganaMismatch
		}
	}
	return nil
}

// setOptional applies an optional text field of an update: nil keeps *field, and blank
// clears it.
func setOptional(field **string, in *string) {
	if in != nil {
		*field = optional(*in)
	}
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
