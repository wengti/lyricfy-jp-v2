package repository

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
)

// GrammarListParams selects one page of grammar topics.
type GrammarListParams struct {
	Limit  int
	Offset int
}

type GrammarRepository interface {
	// List returns the topics on the page p selects, oldest first, each with all of its entries
	// in position order, and how many topics there are across all pages.
	List(ctx context.Context, p GrammarListParams) ([]model.GrammarTopic, int, error)
	// Create stores t as a new topic with its entries, all or nothing, and returns it as stored.
	// The database assigns the IDs, so those fields are ignored; each entry keeps the Position
	// it's given. If a topic with the same name ignoring case exists, it stores nothing and
	// returns ErrTopicExists.
	Create(ctx context.Context, t model.GrammarTopic) (*model.GrammarTopic, error)
}

// ErrTopicExists means the collection already has a topic with that name, ignoring case.
var ErrTopicExists = errors.New("a grammar topic with this name already exists")

// grammarTopicNameIndex is the unique index on topic names, from the migrations
const grammarTopicNameIndex = "grammar_topics_name_idx"

// PostgresGrammarRepository stores the collection in the grammar_topics and grammar_entries
// tables.
type PostgresGrammarRepository struct {
	db *pgxpool.Pool
}

func NewPostgresGrammarRepository(db *pgxpool.Pool) *PostgresGrammarRepository {
	return &PostgresGrammarRepository{db: db}
}

func (r *PostgresGrammarRepository) List(ctx context.Context, p GrammarListParams) ([]model.GrammarTopic, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT count(*) FROM grammar_topics`).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count grammar topics: %w", err)
	}

	// Oldest first, so topics read in the order they were added, like a textbook. id breaks
	// ties so pages never overlap or skip topics.
	rows, err := r.db.Query(ctx, `
		SELECT id, name, created_at, updated_at
		FROM grammar_topics
		ORDER BY created_at, id
		LIMIT $1 OFFSET $2`, p.Limit, p.Offset)
	if err != nil {
		return nil, 0, fmt.Errorf("select grammar topics: %w", err)
	}
	topics, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.GrammarTopic, error) {
		t := model.GrammarTopic{Entries: []model.GrammarEntry{}}
		err := row.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.UpdatedAt)
		return t, err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read grammar topics: %w", err)
	}
	if len(topics) == 0 {
		return topics, total, nil
	}

	// Every entry of the page's topics in one query, rather than one query per topic
	byID := make(map[string]*model.GrammarTopic, len(topics))
	ids := make([]string, len(topics))
	for i := range topics {
		byID[topics[i].ID] = &topics[i]
		ids[i] = topics[i].ID
	}
	rows, err = r.db.Query(ctx, `
		SELECT topic_id, id, position, question, answer, created_at, updated_at
		FROM grammar_entries
		WHERE topic_id = ANY ($1::text[]::uuid[])
		ORDER BY topic_id, position`, ids)
	if err != nil {
		return nil, 0, fmt.Errorf("select grammar entries: %w", err)
	}
	var topicID string
	var e model.GrammarEntry
	_, err = pgx.ForEachRow(rows, []any{&topicID, &e.ID, &e.Position, &e.Question, &e.Answer, &e.CreatedAt, &e.UpdatedAt}, func() error {
		t := byID[topicID]
		t.Entries = append(t.Entries, e)
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("read grammar entries: %w", err)
	}
	return topics, total, nil
}

func (r *PostgresGrammarRepository) Create(ctx context.Context, t model.GrammarTopic) (*model.GrammarTopic, error) {
	var created *model.GrammarTopic
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		var topic model.GrammarTopic
		err := tx.QueryRow(ctx, `
			INSERT INTO grammar_topics (name, created_at, updated_at) VALUES ($1, $2, $3)
			RETURNING id, name, created_at, updated_at`, t.Name, t.CreatedAt, t.UpdatedAt).
			Scan(&topic.ID, &topic.Name, &topic.CreatedAt, &topic.UpdatedAt)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation && pgErr.ConstraintName == grammarTopicNameIndex {
			return ErrTopicExists
		}
		if err != nil {
			return fmt.Errorf("insert grammar topic: %w", err)
		}

		// Every entry in one statement: the columns go in as parallel arrays, a row per entry
		positions := make([]int, len(t.Entries))
		questions := make([]string, len(t.Entries))
		answers := make([]string, len(t.Entries))
		for i, e := range t.Entries {
			positions[i], questions[i], answers[i] = e.Position, e.Question, e.Answer
		}
		rows, err := tx.Query(ctx, `
			INSERT INTO grammar_entries (topic_id, position, question, answer, created_at, updated_at)
			SELECT $1, e.position, e.question, e.answer, $5, $6
			FROM unnest($2::int[], $3::text[], $4::text[]) AS e(position, question, answer)
			RETURNING id, position, question, answer, created_at, updated_at`,
			topic.ID, positions, questions, answers, t.CreatedAt, t.UpdatedAt)
		if err != nil {
			return fmt.Errorf("insert grammar entries: %w", err)
		}
		topic.Entries, err = pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.GrammarEntry, error) {
			var e model.GrammarEntry
			err := row.Scan(&e.ID, &e.Position, &e.Question, &e.Answer, &e.CreatedAt, &e.UpdatedAt)
			return e, err
		})
		if err != nil {
			return fmt.Errorf("insert grammar entries: %w", err)
		}
		// RETURNING doesn't promise any order
		slices.SortFunc(topic.Entries, func(a, b model.GrammarEntry) int { return cmp.Compare(a.Position, b.Position) })
		if topic.Entries == nil {
			topic.Entries = []model.GrammarEntry{}
		}
		created = &topic
		return nil
	})
	if err != nil {
		return nil, err
	}
	return created, nil
}
