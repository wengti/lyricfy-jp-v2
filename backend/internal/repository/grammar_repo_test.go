package repository_test

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/database/testdb"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
)

// These tests run against a real Postgres (TEST_DATABASE_URL); see the testdb package.

// grammarTopic is a topic to seed. Topics are created a minute apart in the order given, so the
// first is the oldest. Entries are question/answer pairs, given their positions in the order
// listed but inserted in reverse, so tests show the order comes from position.
type grammarTopic struct {
	name    string
	entries [][2]string
}

func seedGrammar(t *testing.T, topics ...grammarTopic) (*repository.PostgresGrammarRepository, *pgxpool.Pool) {
	t.Helper()
	db := testdb.New(t)
	ctx := context.Background()
	for i, topic := range topics {
		created := testNow.Add(time.Duration(i) * time.Minute)
		var id string
		err := db.QueryRow(ctx, `
			INSERT INTO grammar_topics (name, created_at, updated_at) VALUES ($1, $2, $2)
			RETURNING id`, topic.name, created).Scan(&id)
		if err != nil {
			t.Fatalf("seed topic %q: %v", topic.name, err)
		}
		for j := len(topic.entries) - 1; j >= 0; j-- {
			_, err := db.Exec(ctx, `
				INSERT INTO grammar_entries (topic_id, position, question, answer, created_at, updated_at)
				VALUES ($1, $2, $3, $4, $5, $5)`, id, j+1, topic.entries[j][0], topic.entries[j][1], created)
			if err != nil {
				t.Fatalf("seed entry %v: %v", topic.entries[j], err)
			}
		}
	}
	return repository.NewPostgresGrammarRepository(db), db
}

// listGrammar calls List and returns the topics' names, and each topic's questions, in the
// order it returned them.
func listGrammar(t *testing.T, repo *repository.PostgresGrammarRepository, limit, offset int) (names []string, questions [][]string, total int) {
	t.Helper()
	topics, total, err := repo.List(context.Background(), repository.GrammarListParams{Limit: limit, Offset: offset})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, topic := range topics {
		names = append(names, topic.Name)
		qs := []string{}
		for _, e := range topic.Entries {
			qs = append(qs, e.Question)
		}
		questions = append(questions, qs)
	}
	return names, questions, total
}

func TestGrammarList_TopicsOldestFirstWithEntriesInOrder(t *testing.T) {
	repo, _ := seedGrammar(t,
		grammarTopic{"Past tense", [][2]string{{"るverb (ichidan)", "た"}, {"るverb (godan)", "った"}}},
		grammarTopic{"Te form", [][2]string{{"るverb (ichidan)", "て"}}},
		grammarTopic{"Empty", nil},
	)

	names, questions, total := listGrammar(t, repo, 10, 0)

	if want := []string{"Past tense", "Te form", "Empty"}; !reflect.DeepEqual(names, want) {
		t.Errorf("topics = %v, want %v", names, want)
	}
	wantQuestions := [][]string{{"るverb (ichidan)", "るverb (godan)"}, {"るverb (ichidan)"}, {}}
	if !reflect.DeepEqual(questions, wantQuestions) {
		t.Errorf("entries = %v, want %v", questions, wantQuestions)
	}
	if total != 3 {
		t.Errorf("total = %d, want 3", total)
	}
}

func TestGrammarList_EntryFields(t *testing.T) {
	repo, _ := seedGrammar(t, grammarTopic{"Past tense", [][2]string{{"るverb (ichidan)", "た"}, {"るverb (godan)", "った"}}})

	topics, _, err := repo.List(context.Background(), repository.GrammarListParams{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	topic := topics[0]
	if topic.ID == "" || !topic.CreatedAt.Equal(testNow) || !topic.UpdatedAt.Equal(testNow) {
		t.Errorf("topic = %+v", topic)
	}
	e := topic.Entries[1]
	if e.ID == "" || e.Position != 2 || e.Question != "るverb (godan)" || e.Answer != "った" || !e.CreatedAt.Equal(testNow) {
		t.Errorf("second entry = %+v", e)
	}
}

func TestGrammarList_PagesByTopic(t *testing.T) {
	// Entries don't count towards the page size: a page of 2 is 2 topics, however many
	// entries they hold
	repo, _ := seedGrammar(t,
		grammarTopic{"A", [][2]string{{"a1", "x"}, {"a2", "x"}, {"a3", "x"}}},
		grammarTopic{"B", [][2]string{{"b1", "x"}}},
		grammarTopic{"C", [][2]string{{"c1", "x"}, {"c2", "x"}}},
	)

	tests := []struct {
		name          string
		limit, offset int
		wantNames     []string
		wantQuestions [][]string
	}{
		{"first page", 2, 0, []string{"A", "B"}, [][]string{{"a1", "a2", "a3"}, {"b1"}}},
		{"last, partial page", 2, 2, []string{"C"}, [][]string{{"c1", "c2"}}},
		{"past the end", 2, 4, nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			names, questions, total := listGrammar(t, repo, tt.limit, tt.offset)
			if !reflect.DeepEqual(names, tt.wantNames) || !reflect.DeepEqual(questions, tt.wantQuestions) {
				t.Errorf("got %v %v, want %v %v", names, questions, tt.wantNames, tt.wantQuestions)
			}
			if total != 3 {
				t.Errorf("total = %d, want 3 on every page", total)
			}
		})
	}
}

func TestGrammarList_Empty(t *testing.T) {
	repo, _ := seedGrammar(t)

	topics, total, err := repo.List(context.Background(), repository.GrammarListParams{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(topics) != 0 || total != 0 {
		t.Errorf("got %d topics, total %d; want none", len(topics), total)
	}
}

func TestGrammarList_DeletingATopicDeletesItsEntries(t *testing.T) {
	_, db := seedGrammar(t,
		grammarTopic{"Past tense", [][2]string{{"るverb (ichidan)", "た"}}},
		grammarTopic{"Te form", [][2]string{{"るverb (ichidan)", "て"}}},
	)
	ctx := context.Background()

	if _, err := db.Exec(ctx, `DELETE FROM grammar_topics WHERE name = 'Past tense'`); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM grammar_entries`).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 1 {
		t.Errorf("%d entries left, want 1 (the other topic's)", left)
	}
}
