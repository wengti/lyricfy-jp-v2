package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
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
}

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
