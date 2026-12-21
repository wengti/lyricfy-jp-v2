package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
)

// ErrEntryExists means the dictionary already has a word with that spelling and reading.
var ErrEntryExists = errors.New("this word is already in the dictionary")

// ErrEntryNotFound means no entry has that ID.
var ErrEntryNotFound = errors.New("dictionary entry not found")

// Postgres error codes, from https://www.postgresql.org/docs/current/errcodes-appendix.html
const (
	pgUniqueViolation = "23505"
	pgInvalidText     = "22P02" // e.g. an ID that isn't a UUID
)

// DictionarySort is an order the dictionary can be listed in. The values are the ones v1 used,
// plus success_rate_desc.
type DictionarySort string

const (
	SortNewest            DictionarySort = "created_at_desc"
	SortOldest            DictionarySort = "created_at_asc"
	SortJapanese          DictionarySort = "japanese_asc"
	SortEnglish           DictionarySort = "english_asc"
	SortLowestSuccess     DictionarySort = "success_rate_asc"
	SortHighestSuccess    DictionarySort = "success_rate_desc"
	DefaultDictionarySort                = SortNewest
)

// successRate is NULL for words never quizzed, so they go last in both directions: with no
// results they're neither strong nor weak
const successRate = `success_count::float8 / NULLIF(attempt_count, 0)`

// orderBy is the ORDER BY for each sort. Every one ends in a unique column, so pages never
// overlap or skip rows when values tie. Text sorts use the C collation (code-point order), which
// puts hiragana in gojūon order and behaves the same on every Postgres. Japanese sorts by the
// reading, since code-point order of kanji means nothing to a reader.
var orderBy = map[DictionarySort]string{
	SortNewest:         `created_at DESC, id`,
	SortOldest:         `created_at, id`,
	SortJapanese:       `hiragana COLLATE "C", japanese_text COLLATE "C", id`,
	SortEnglish:        `lower(english_translation) COLLATE "C", id`,
	SortLowestSuccess:  successRate + ` ASC NULLS LAST, attempt_count DESC, created_at DESC, id`,
	SortHighestSuccess: successRate + ` DESC NULLS LAST, attempt_count DESC, created_at DESC, id`,
}

// Valid reports whether s is one of the sorts above.
func (s DictionarySort) Valid() bool {
	_, ok := orderBy[s]
	return ok
}

// DictionaryListParams selects one page of the dictionary.
type DictionaryListParams struct {
	Sort DictionarySort
	// Search, if set, keeps entries whose Japanese, reading or English contains it, ignoring case
	Search string
	// Tag, if set, keeps entries that have this tag
	Tag    string
	Limit  int
	Offset int
}

type DictionaryRepository interface {
	// List returns the entries on the page p selects, and how many entries match its filters
	// across all pages. An unknown sort is an error.
	List(ctx context.Context, p DictionaryListParams) ([]model.DictionaryEntry, int, error)
	// Create stores e as a new entry and returns it as stored. The database assigns the ID and
	// quiz results start at zero, so those fields of e are ignored. If an entry already has
	// the same Japanese and reading, it stores nothing and returns ErrEntryExists.
	Create(ctx context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error)
	// Random returns up to limit entries picked at random, in random order, leaving out the
	// skipNewest most recently added. Each entry appears at most once, so when fewer than limit
	// entries are left they all come back.
	Random(ctx context.Context, limit, skipNewest int) ([]model.DictionaryEntry, error)
	// Get returns the entry with this ID, or ErrEntryNotFound.
	Get(ctx context.Context, id string) (*model.DictionaryEntry, error)
	// Update overwrites every field of the entry with e's ID, except CreatedAt, and returns it
	// as stored. It returns ErrEntryNotFound if there's no such entry, and ErrEntryExists if
	// another entry already has e's Japanese and reading.
	Update(ctx context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error)
	// Delete removes the entry with this ID, quiz results and all. It returns ErrEntryNotFound
	// if there's no such entry.
	Delete(ctx context.Context, id string) error
	// RecordResults adds one quiz attempt to each result's entry, and a success if it was
	// correct, and sets its last attempt to at. Every result is recorded or none is. An ID
	// that isn't a UUID fails the whole call with ErrEntryNotFound; a well-formed ID with no
	// entry (deleted during the quiz) is skipped. It returns how many entries it updated.
	// Each ID must appear at most once.
	RecordResults(ctx context.Context, results []QuizResult, at time.Time) (int, error)
}

// QuizResult is the answer to one word of a finished quiz.
type QuizResult struct {
	ID      string `json:"id"`
	Correct bool   `json:"correct"`
}

// PostgresDictionaryRepository stores entries in the dictionary_entries table.
type PostgresDictionaryRepository struct {
	db *pgxpool.Pool
}

func NewPostgresDictionaryRepository(db *pgxpool.Pool) *PostgresDictionaryRepository {
	return &PostgresDictionaryRepository{db: db}
}

// dictionaryColumns are the columns scanDictionaryEntry reads, in its order.
const dictionaryColumns = `
	id, japanese_text, hiragana, english_translation,
	example_japanese, example_furigana, example_english,
	source_song, source_artist, source_lyrics_line, tags,
	attempt_count, success_count, last_attempted_at, created_at, updated_at`

// scanDictionaryEntry reads one row of dictionaryColumns.
func scanDictionaryEntry(row pgx.CollectableRow) (model.DictionaryEntry, error) {
	var e model.DictionaryEntry
	err := row.Scan(&e.ID, &e.JapaneseText, &e.Hiragana, &e.EnglishTranslation,
		&e.ExampleJapanese, &e.ExampleFurigana, &e.ExampleEnglish,
		&e.SourceSong, &e.SourceArtist, &e.SourceLyricsLine, &e.Tags,
		&e.AttemptCount, &e.SuccessCount, &e.LastAttemptedAt, &e.CreatedAt, &e.UpdatedAt)
	return e, err
}

// dictionaryFilter is shared by the count and the page. $1 is the escaped search pattern
// (” for none), $2 the tag (” for none).
const dictionaryFilter = `
	WHERE ($1 = '' OR japanese_text ILIKE '%' || $1 || '%' ESCAPE '\'
	               OR hiragana ILIKE '%' || $1 || '%' ESCAPE '\'
	               OR english_translation ILIKE '%' || $1 || '%' ESCAPE '\')
	  AND ($2 = '' OR $2 = ANY (tags))`

func (r *PostgresDictionaryRepository) List(ctx context.Context, p DictionaryListParams) ([]model.DictionaryEntry, int, error) {
	order, ok := orderBy[p.Sort]
	if !ok {
		return nil, 0, fmt.Errorf("unknown dictionary sort %q", p.Sort)
	}
	search := escapeLike(p.Search)

	var total int
	err := r.db.QueryRow(ctx, `SELECT count(*) FROM dictionary_entries`+dictionaryFilter, search, p.Tag).Scan(&total)
	if err != nil {
		return nil, 0, fmt.Errorf("count dictionary entries: %w", err)
	}

	// order comes from the map above, never from the request
	rows, err := r.db.Query(ctx, `
		SELECT `+dictionaryColumns+`
		FROM dictionary_entries`+dictionaryFilter+`
		ORDER BY `+order+`
		LIMIT $3 OFFSET $4`,
		search, p.Tag, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("select dictionary entries: %w", err)
	}
	entries, err := pgx.CollectRows(rows, scanDictionaryEntry)
	if err != nil {
		return nil, 0, fmt.Errorf("read dictionary entries: %w", err)
	}
	return entries, total, nil
}

func (r *PostgresDictionaryRepository) Create(ctx context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error) {
	rows, err := r.db.Query(ctx, `
		INSERT INTO dictionary_entries
			(japanese_text, hiragana, english_translation,
			 example_japanese, example_furigana, example_english,
			 source_song, source_artist, source_lyrics_line, tags, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (japanese_text, hiragana) DO NOTHING
		RETURNING `+dictionaryColumns,
		e.JapaneseText, e.Hiragana, e.EnglishTranslation,
		e.ExampleJapanese, e.ExampleFurigana, e.ExampleEnglish,
		e.SourceSong, e.SourceArtist, e.SourceLyricsLine, e.Tags, e.CreatedAt, e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert dictionary entry: %w", err)
	}
	created, err := pgx.CollectExactlyOneRow(rows, scanDictionaryEntry)
	if errors.Is(err, pgx.ErrNoRows) { // the conflict above: nothing was inserted
		return nil, ErrEntryExists
	}
	if err != nil {
		return nil, fmt.Errorf("insert dictionary entry: %w", err)
	}
	return &created, nil
}

func (r *PostgresDictionaryRepository) Random(ctx context.Context, limit, skipNewest int) ([]model.DictionaryEntry, error) {
	// Sorting the whole table is fine at a personal vocabulary's size. The newest are skipped
	// in the same order the newest sort lists them.
	rows, err := r.db.Query(ctx, `
		SELECT * FROM (
			SELECT `+dictionaryColumns+`
			FROM dictionary_entries
			ORDER BY `+orderBy[SortNewest]+`
			OFFSET $2
		) AS older
		ORDER BY random()
		LIMIT $1`, limit, skipNewest)
	if err != nil {
		return nil, fmt.Errorf("select random dictionary entries: %w", err)
	}
	entries, err := pgx.CollectRows(rows, scanDictionaryEntry)
	if err != nil {
		return nil, fmt.Errorf("read random dictionary entries: %w", err)
	}
	return entries, nil
}

func (r *PostgresDictionaryRepository) Get(ctx context.Context, id string) (*model.DictionaryEntry, error) {
	rows, err := r.db.Query(ctx, `SELECT `+dictionaryColumns+` FROM dictionary_entries WHERE id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("select dictionary entry: %w", err)
	}
	entry, err := pgx.CollectExactlyOneRow(rows, scanDictionaryEntry)
	if errors.Is(err, pgx.ErrNoRows) || isPgError(err, pgInvalidText) {
		return nil, ErrEntryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("read dictionary entry: %w", err)
	}
	return &entry, nil
}

func (r *PostgresDictionaryRepository) Update(ctx context.Context, e model.DictionaryEntry) (*model.DictionaryEntry, error) {
	rows, err := r.db.Query(ctx, `
		UPDATE dictionary_entries SET
			japanese_text = $2, hiragana = $3, english_translation = $4,
			example_japanese = $5, example_furigana = $6, example_english = $7,
			source_song = $8, source_artist = $9, source_lyrics_line = $10, tags = $11,
			attempt_count = $12, success_count = $13, last_attempted_at = $14, updated_at = $15
		WHERE id = $1
		RETURNING `+dictionaryColumns,
		e.ID, e.JapaneseText, e.Hiragana, e.EnglishTranslation,
		e.ExampleJapanese, e.ExampleFurigana, e.ExampleEnglish,
		e.SourceSong, e.SourceArtist, e.SourceLyricsLine, e.Tags,
		e.AttemptCount, e.SuccessCount, e.LastAttemptedAt, e.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("update dictionary entry: %w", err)
	}
	updated, err := pgx.CollectExactlyOneRow(rows, scanDictionaryEntry)
	switch {
	case errors.Is(err, pgx.ErrNoRows), isPgError(err, pgInvalidText):
		return nil, ErrEntryNotFound
	case isPgError(err, pgUniqueViolation):
		return nil, ErrEntryExists
	case err != nil:
		return nil, fmt.Errorf("update dictionary entry: %w", err)
	}
	return &updated, nil
}

func (r *PostgresDictionaryRepository) Delete(ctx context.Context, id string) error {
	tag, err := r.db.Exec(ctx, `DELETE FROM dictionary_entries WHERE id = $1`, id)
	if isPgError(err, pgInvalidText) {
		return ErrEntryNotFound
	}
	if err != nil {
		return fmt.Errorf("delete dictionary entry: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrEntryNotFound
	}
	return nil
}

func (r *PostgresDictionaryRepository) RecordResults(ctx context.Context, results []QuizResult, at time.Time) (int, error) {
	ids := make([]string, len(results))
	correct := make([]bool, len(results))
	for i, res := range results {
		ids[i], correct[i] = res.ID, res.Correct
	}
	// One statement, so it's atomic on its own. The IDs go in as text and are cast here, so a
	// malformed one is a Postgres error rather than a client-side encoding error. updated_at is
	// left alone: a quiz result isn't an edit of the word.
	tag, err := r.db.Exec(ctx, `
		UPDATE dictionary_entries AS d SET
			attempt_count = d.attempt_count + 1,
			success_count = d.success_count + CASE WHEN r.correct THEN 1 ELSE 0 END,
			last_attempted_at = $3
		FROM unnest($1::text[], $2::boolean[]) AS r(id, correct)
		WHERE d.id = r.id::uuid`,
		ids, correct, at)
	if isPgError(err, pgInvalidText) {
		return 0, ErrEntryNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("record quiz results: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

// isPgError reports whether err is a Postgres error with this code.
func isPgError(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}

// escapeLike makes s match literally inside an ILIKE pattern, so a search for "100%" or "a_b"
// doesn't act as a wildcard.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
