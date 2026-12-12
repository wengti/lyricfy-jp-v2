package quiz

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/labstack/echo/v5"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository/repotest"
	quizservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/quiz"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

// These tests cover the handler on its own. Which URL it's mounted on and which middleware
// guards it is tested in the route package.

func newRepo(n int) *repotest.DictionaryRepository {
	repo := &repotest.DictionaryRepository{}
	for i := range n {
		repo.Entries = append(repo.Entries, model.DictionaryEntry{ID: string(rune('a' + i)), Tags: []string{}})
	}
	return repo
}

// get sends GET /words?query to a handler over repo and returns the status and decoded body.
func get(t *testing.T, repo *repotest.DictionaryRepository, query string) (int, map[string]any) {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = response.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.GET("/words", NewHandler(quizservice.NewService(repo)).Words)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/words?"+query, nil))

	var decoded map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &decoded); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, decoded
}

func TestWords_Defaults(t *testing.T) {
	repo := newRepo(30)

	status, body := get(t, repo, "")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	want := repository.DictionaryListParams{Sort: repository.SortNewest, Limit: quizservice.DefaultCount}
	if calls := repo.Calls(); len(calls) != 1 || calls[0] != want {
		t.Errorf("repository List calls = %+v, want one with %+v", calls, want)
	}
	if words := body["data"].([]any); len(words) != quizservice.DefaultCount {
		t.Errorf("got %d words, want %d", len(words), quizservice.DefaultCount)
	}
}

func TestWords_Newest(t *testing.T) {
	repo := newRepo(30)

	status, body := get(t, repo, "mode=newest&count=3")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	var got []string
	for _, w := range body["data"].([]any) {
		got = append(got, w.(map[string]any)["id"].(string))
	}
	if want := []string{"a", "b", "c"}; !slices.Equal(got, want) {
		t.Errorf("ids = %v, want %v", got, want)
	}
}

func TestWords_Random(t *testing.T) {
	repo := newRepo(30)

	status, body := get(t, repo, "mode=random&count=12")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	if calls := repo.RandomCalls(); !slices.Equal(calls, []int{12}) {
		t.Errorf("repository Random calls = %v, want [12]", calls)
	}
	if words := body["data"].([]any); len(words) != 12 {
		t.Errorf("got %d words, want 12", len(words))
	}
}

func TestWords_EmptyDictionaryIsAnEmptyList(t *testing.T) {
	status, body := get(t, newRepo(0), "mode=random")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	if words, ok := body["data"].([]any); !ok || len(words) != 0 {
		t.Errorf("data = %#v, want []", body["data"])
	}
}

func TestWords_BadRequests(t *testing.T) {
	tests := []struct {
		name, query, wantError string
	}{
		{"unknown mode", "mode=weakest", quizservice.ErrInvalidMode.Error()},
		{"count not a number", "count=ten", "count must be a whole number"},
		{"zero count", "count=0", quizservice.ErrInvalidCount.Error()},
		{"count over the max", "count=101", quizservice.ErrInvalidCount.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := get(t, newRepo(5), tt.query)

			if status != http.StatusBadRequest {
				t.Errorf("status = %d, want 400", status)
			}
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
		})
	}
}

func TestWords_RepositoryErrorIsA500(t *testing.T) {
	repo := &repotest.DictionaryRepository{Err: errors.New("connection lost")}

	status, body := get(t, repo, "mode=random")

	if status != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", status)
	}
	if body["error"] != http.StatusText(http.StatusInternalServerError) {
		t.Errorf("error = %v; internals must not leak", body["error"])
	}
}
