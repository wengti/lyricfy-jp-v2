package grammar

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository/repotest"
	grammarservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/grammar"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

// These tests cover the handler on its own. Which URL it's mounted on and which middleware
// guards it is tested in the route package.

func newHandler(topics ...model.GrammarTopic) (*Handler, *repotest.GrammarRepository) {
	repo := &repotest.GrammarRepository{Topics: topics}
	return NewHandler(grammarservice.NewService(repo)), repo
}

// get sends GET /?query to h and returns the status and decoded JSON body.
func get(t *testing.T, h *Handler, query string) (int, map[string]any) {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = response.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.GET("/", h.List)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/?"+query, nil))

	var decoded map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, decoded
}

func TestList_Defaults(t *testing.T) {
	h, repo := newHandler()

	status, body := get(t, h, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	want := repository.GrammarListParams{Limit: 10, Offset: 0}
	if got := repo.Calls()[0]; got != want {
		t.Errorf("repository got %+v, want %+v", got, want)
	}
}

func TestList_ReadsQueryParameters(t *testing.T) {
	h, repo := newHandler()

	status, body := get(t, h, "page=3&pageSize=5")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	want := repository.GrammarListParams{Limit: 5, Offset: 10}
	if got := repo.Calls()[0]; got != want {
		t.Errorf("repository got %+v, want %+v", got, want)
	}
}

func TestList_ResponseShape(t *testing.T) {
	at := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	h, _ := newHandler(model.GrammarTopic{
		ID: "t1", Name: "Past tense", CreatedAt: at, UpdatedAt: at,
		Entries: []model.GrammarEntry{
			{ID: "e1", Position: 1, Question: "るverb (ichidan)", Answer: "た", CreatedAt: at, UpdatedAt: at},
		},
	})

	_, body := get(t, h, "")

	data := body["data"].(map[string]any)
	for key, want := range map[string]float64{"page": 1, "pageSize": 10, "total": 1, "totalPages": 1} {
		if data[key] != want {
			t.Errorf("%s = %v, want %v", key, data[key], want)
		}
	}
	topics := data["topics"].([]any)
	if len(topics) != 1 {
		t.Fatalf("got %d topics, want 1", len(topics))
	}
	topic := topics[0].(map[string]any)
	for key, want := range map[string]any{"id": "t1", "name": "Past tense", "createdAt": "2026-04-01T00:00:00Z"} {
		if topic[key] != want {
			t.Errorf("topic %s = %v, want %v", key, topic[key], want)
		}
	}
	entry := topic["entries"].([]any)[0].(map[string]any)
	wantEntry := map[string]any{
		"id": "e1", "position": float64(1), "question": "るverb (ichidan)", "answer": "た",
		"createdAt": "2026-04-01T00:00:00Z",
	}
	for key, want := range wantEntry {
		if entry[key] != want {
			t.Errorf("entry %s = %v, want %v", key, entry[key], want)
		}
	}
}

func TestList_EmptyResultIsAnEmptyList(t *testing.T) {
	h, _ := newHandler()

	_, body := get(t, h, "")

	topics, ok := body["data"].(map[string]any)["topics"].([]any)
	if !ok || len(topics) != 0 {
		t.Errorf("topics = %v, want []", body["data"].(map[string]any)["topics"])
	}
}

func TestList_BadRequests(t *testing.T) {
	h, _ := newHandler()

	tests := []struct {
		query     string
		wantError string
	}{
		{"page=abc", "page must be a whole number"},
		{"pageSize=x", "pageSize must be a whole number"},
		{"page=0", "page must be at least 1"},
		{"pageSize=0", "pageSize must be between 1 and 50"},
		{"pageSize=51", "pageSize must be between 1 and 50"},
	}
	for _, tt := range tests {
		t.Run(tt.query, func(t *testing.T) {
			status, body := get(t, h, tt.query)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", status, body)
			}
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
		})
	}
}

func TestList_RepositoryErrorIsA500(t *testing.T) {
	h := NewHandler(grammarservice.NewService(&repotest.GrammarRepository{Err: errors.New("db down")}))

	status, body := get(t, h, "")

	if status != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", status)
	}
	if body["error"] != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %v; internals must not leak", body["error"])
	}
}

// post sends POST / with a JSON body to h and returns the status and decoded JSON body.
func post(t *testing.T, h *Handler, body string) (int, map[string]any) {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = response.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.POST("/", h.Create)

	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var decoded map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, decoded
}

func TestCreate_Created(t *testing.T) {
	h, repo := newHandler()

	status, body := post(t, h, `{"name": "Past tense", "entries": [
		{"question": "るverb (ichidan)", "answer": "た"},
		{"question": "るverb (godan)", "answer": "った"}]}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	topic := body["data"].(map[string]any)
	if topic["id"] != "topic-1" || topic["name"] != "Past tense" {
		t.Errorf("topic = %v", topic)
	}
	entries := topic["entries"].([]any)
	if len(entries) != 2 {
		t.Fatalf("got %d entries, want 2", len(entries))
	}
	second := entries[1].(map[string]any)
	if second["position"] != float64(2) || second["question"] != "るverb (godan)" || second["answer"] != "った" {
		t.Errorf("second entry = %v", second)
	}
	if len(repo.Topics) != 1 {
		t.Errorf("stored %d topics, want 1", len(repo.Topics))
	}
}

func TestCreate_BadRequests(t *testing.T) {
	h, _ := newHandler()

	tests := []struct {
		name, body, wantError string
	}{
		{"not JSON", `{`, "invalid request body"},
		{"entries not a list", `{"name": "Past tense", "entries": "た"}`, "invalid request body"},
		{"no name", `{"entries": [{"question": "する", "answer": "した"}]}`, "name is required"},
		{"no entries", `{"name": "Past tense"}`, "a topic needs at least one entry"},
		{"empty entries", `{"name": "Past tense", "entries": []}`, "a topic needs at least one entry"},
		{"entry without answer", `{"name": "Past tense", "entries": [{"question": "する"}]}`, "entry 1: every entry needs a question and an answer"},
		{"too many entries", `{"name": "Big", "entries": [` + strings.Repeat(`{"question": "q", "answer": "a"},`, 100) + `{"question": "q", "answer": "a"}]}`,
			"a topic can be added with at most 100 entries"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := post(t, h, tt.body)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", status, body)
			}
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
		})
	}
}

func TestCreate_NameTakenIsA409(t *testing.T) {
	h, _ := newHandler(model.GrammarTopic{ID: "1", Name: "Past tense"})

	status, body := post(t, h, `{"name": "PAST TENSE", "entries": [{"question": "する", "answer": "した"}]}`)

	if status != http.StatusConflict {
		t.Fatalf("status = %d, want 409 (body %v)", status, body)
	}
	if body["error"] != "a grammar topic with this name already exists" {
		t.Errorf("error = %v", body["error"])
	}
}
