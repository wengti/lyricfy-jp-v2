package dictionary

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/openrouter"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository/repotest"
	dictservice "github.com/wengti/lyricfy-jp-v2/backend/internal/service/dictionary"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

// These tests cover the handler on its own. Which URL it's mounted on and which middleware
// guards it is tested in the route package.

func newHandler(entries ...model.DictionaryEntry) (*Handler, *repotest.DictionaryRepository) {
	repo := &repotest.DictionaryRepository{Entries: entries}
	return NewHandler(dictservice.NewService(repo), dictservice.NewAutofiller(&fakeAI{})), repo
}

// fakeAI gives a canned reply.
type fakeAI struct {
	reply string
	err   error
}

func (f *fakeAI) Complete(context.Context, openrouter.Request) ([]byte, error) {
	return []byte(f.reply), f.err
}

// get sends GET /?query to h and returns the status and decoded JSON body.
func get(t *testing.T, h *Handler, query string) (int, map[string]any) {
	t.Helper()
	return send(t, h, httptest.NewRequest(http.MethodGet, "/?"+query, nil))
}

// autofill sends POST /autofill with a JSON body to a handler using ai.
func autofill(t *testing.T, ai *fakeAI, body string) (int, map[string]any) {
	t.Helper()
	h := NewHandler(dictservice.NewService(&repotest.DictionaryRepository{}), dictservice.NewAutofiller(ai))
	req := httptest.NewRequest(http.MethodPost, "/autofill", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return send(t, h, req)
}

// post sends POST / with a JSON body to h and returns the status and decoded JSON body.
func post(t *testing.T, h *Handler, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return send(t, h, req)
}

// patch sends PATCH /id with a JSON body to h and returns the status and decoded JSON body.
func patch(t *testing.T, h *Handler, id, body string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch, "/"+id, strings.NewReader(body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return send(t, h, req)
}

// del sends DELETE /id to h and returns the status and decoded JSON body (nil if there's none).
func del(t *testing.T, h *Handler, id string) (int, map[string]any) {
	t.Helper()
	return send(t, h, httptest.NewRequest(http.MethodDelete, "/"+id, nil))
}

func send(t *testing.T, h *Handler, req *http.Request) (int, map[string]any) {
	t.Helper()
	e := echo.New()
	e.HTTPErrorHandler = response.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	e.GET("/", h.List)
	e.POST("/", h.Create)
	e.POST("/autofill", h.Autofill)
	e.PATCH("/:id", h.Update)
	e.DELETE("/:id", h.Delete)

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var decoded map[string]any
	if rec.Body.Len() == 0 {
		return rec.Code, nil
	}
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
	want := repository.DictionaryListParams{Sort: repository.SortNewest, Limit: 20, Offset: 0}
	if got := repo.Calls()[0]; got != want {
		t.Errorf("repository got %+v, want %+v", got, want)
	}
}

func TestList_ReadsQueryParameters(t *testing.T) {
	h, repo := newHandler()

	status, body := get(t, h, "page=3&pageSize=30&sort=success_rate_desc&search=+rain+&tag=song")

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	want := repository.DictionaryListParams{
		Sort: repository.SortHighestSuccess, Search: "rain", Tag: "song", Limit: 30, Offset: 60,
	}
	if got := repo.Calls()[0]; got != want {
		t.Errorf("repository got %+v, want %+v", got, want)
	}
}

func TestList_ResponseShape(t *testing.T) {
	example := "雨が降る。"
	h, _ := newHandler(model.DictionaryEntry{
		ID: "1", JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain",
		ExampleJapanese: &example, Tags: []string{}, AttemptCount: 4, SuccessCount: 3,
		CreatedAt: time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC),
	})

	_, body := get(t, h, "")

	data := body["data"].(map[string]any)
	for key, want := range map[string]float64{"page": 1, "pageSize": 20, "total": 1, "totalPages": 1} {
		if data[key] != want {
			t.Errorf("%s = %v, want %v", key, data[key], want)
		}
	}
	entries := data["entries"].([]any)
	if len(entries) != 1 {
		t.Fatalf("got %d entries, want 1", len(entries))
	}
	entry := entries[0].(map[string]any)
	wantFields := map[string]any{
		"id": "1", "japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rain",
		"exampleJapanese": example, "exampleFurigana": nil, "lastAttemptedAt": nil,
		"attemptCount": float64(4), "successCount": float64(3), "createdAt": "2026-04-01T00:00:00Z",
	}
	for key, want := range wantFields {
		if got, ok := entry[key]; !ok || got != want {
			t.Errorf("%s = %v (present: %v), want %v", key, got, ok, want)
		}
	}
}

func TestList_EmptyResultIsAnEmptyList(t *testing.T) {
	h, _ := newHandler()

	_, body := get(t, h, "")

	entries, ok := body["data"].(map[string]any)["entries"].([]any)
	if !ok || len(entries) != 0 {
		t.Errorf("entries = %v, want []", body["data"].(map[string]any)["entries"])
	}
}

func TestList_BadRequests(t *testing.T) {
	h, _ := newHandler()

	tests := []struct {
		query     string
		wantError string
	}{
		{"page=abc", "page must be a whole number"},
		{"page=1.5", "page must be a whole number"},
		{"pageSize=x", "pageSize must be a whole number"},
		{"page=0", "page must be at least 1"},
		{"pageSize=0", "pageSize must be between 1 and 100"},
		{"pageSize=101", "pageSize must be between 1 and 100"},
		{"sort=random", `unknown sort "random"`},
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

func TestList_DatabaseErrorIsHidden(t *testing.T) {
	h, repo := newHandler()
	repo.Err = errors.New("connection refused to db.internal")

	status, body := get(t, h, "")

	if status != http.StatusInternalServerError || body["error"] != "Internal Server Error" {
		t.Fatalf("got %d %v, want a generic 500", status, body)
	}
}

func TestCreate(t *testing.T) {
	h, repo := newHandler()

	// Server-controlled fields in the body (id, attemptCount) are ignored
	status, body := post(t, h, `{
		"japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rain",
		"exampleJapanese": "雨だ。",
		"exampleFurigana": [{"original": "雨", "reading": "あめ"}, {"original": "だ。", "reading": null}],
		"exampleEnglish": "It's rain.", "sourceSong": "Song", "sourceArtist": "Artist",
		"sourceLyricsLine": null, "tags": ["nature"],
		"id": "mine", "attemptCount": 9
	}`)

	if status != http.StatusCreated {
		t.Fatalf("status = %d, want 201 (body %v)", status, body)
	}
	entry := body["data"].(map[string]any)
	wantFields := map[string]any{
		"id": "new-1", "japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rain",
		"exampleJapanese": "雨だ。", "exampleEnglish": "It's rain.", "sourceSong": "Song",
		"sourceArtist": "Artist", "sourceLyricsLine": nil, "lastAttemptedAt": nil,
		"attemptCount": float64(0), "successCount": float64(0),
	}
	for key, want := range wantFields {
		if got, ok := entry[key]; !ok || got != want {
			t.Errorf("%s = %v (present: %v), want %v", key, got, ok, want)
		}
	}
	if tags, ok := entry["tags"].([]any); !ok || len(tags) != 1 || tags[0] != "nature" {
		t.Errorf("tags = %v, want [nature]", entry["tags"])
	}
	if furigana, ok := entry["exampleFurigana"].([]any); !ok || len(furigana) != 2 {
		t.Errorf("exampleFurigana = %v, want 2 segments", entry["exampleFurigana"])
	}
	if len(repo.Entries) != 1 {
		t.Errorf("repository holds %d entries, want 1", len(repo.Entries))
	}
}

func TestCreate_BadRequests(t *testing.T) {
	const missing = "japaneseText, hiragana and englishTranslation are required"
	tests := []struct {
		name, body, wantError string
	}{
		{"no body", ``, missing},
		{"malformed JSON", `{"japaneseText":`, "invalid request body"},
		{"wrong type", `{"japaneseText": 5}`, "invalid request body"},
		{"missing field", `{"japaneseText": "雨", "hiragana": "あめ"}`, missing},
		{
			"furigana doesn't match the example",
			`{"japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rain",
			  "exampleJapanese": "雨だ。", "exampleFurigana": [{"original": "空", "reading": "そら"}]}`,
			"exampleFurigana must spell out exampleJapanese",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, repo := newHandler()
			status, body := post(t, h, tt.body)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", status, body)
			}
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
			if len(repo.Entries) != 0 {
				t.Error("a rejected entry was stored")
			}
		})
	}
}

func TestCreate_DatabaseErrorIsHidden(t *testing.T) {
	h, repo := newHandler()
	repo.Err = errors.New("connection refused to db.internal")

	status, body := post(t, h, `{"japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rain"}`)

	if status != http.StatusInternalServerError || body["error"] != "Internal Server Error" {
		t.Fatalf("got %d %v, want a generic 500", status, body)
	}
}

func TestCreate_Duplicate(t *testing.T) {
	h, repo := newHandler(model.DictionaryEntry{ID: "1", JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain"})

	status, body := post(t, h, `{"japaneseText": "雨", "hiragana": "あめ", "englishTranslation": "rainfall"}`)

	if status != http.StatusConflict || body["error"] != "this word is already in the dictionary" {
		t.Fatalf("got %d %v, want a 409", status, body)
	}
	if len(repo.Entries) != 1 {
		t.Errorf("repository holds %d entries, want 1", len(repo.Entries))
	}
}

func TestAutofill(t *testing.T) {
	ai := &fakeAI{reply: `{
		"hiragana": "あめ", "english_translation": "rain",
		"example_segments": [{"original": "雨", "reading": "あめ"}, {"original": "だ。", "reading": ""}],
		"example_english": "It's rain."
	}`}

	status, body := autofill(t, ai, `{"japaneseText": "雨"}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	want := map[string]any{
		"hiragana": "あめ", "englishTranslation": "rain", "exampleJapanese": "雨だ。", "exampleEnglish": "It's rain.",
		"exampleFurigana": []any{
			map[string]any{"original": "雨", "reading": "あめ"},
			map[string]any{"original": "だ。", "reading": nil},
		},
	}
	if !reflect.DeepEqual(body["data"], want) {
		t.Errorf("data = %v, want %v", body["data"], want)
	}
}

func TestAutofill_Errors(t *testing.T) {
	const (
		invalidWord = "japaneseText must be a Japanese word or phrase of up to 200 characters"
		ok          = `{"japaneseText": "雨"}`
	)
	tests := []struct {
		name, body string
		ai         fakeAI
		wantStatus int
		wantError  string
	}{
		{"malformed JSON", `{"japaneseText":`, fakeAI{}, http.StatusBadRequest, "invalid request body"},
		{"no word", `{}`, fakeAI{}, http.StatusBadRequest, invalidWord},
		{"not Japanese", `{"japaneseText": "rain"}`, fakeAI{}, http.StatusBadRequest, invalidWord},
		{
			"unknown word", ok,
			fakeAI{reply: `{"hiragana": "", "english_translation": "", "example_segments": [], "example_english": ""}`},
			http.StatusUnprocessableEntity, "no such Japanese word or phrase was found",
		},
		{"no AI key", ok, fakeAI{err: openrouter.ErrNotConfigured}, http.StatusServiceUnavailable, "Service Unavailable"},
		// The cause is logged, not shown
		{"AI down", ok, fakeAI{err: errors.New("openrouter error 402: no credit")}, http.StatusBadGateway, "Bad Gateway"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := autofill(t, &tt.ai, tt.body)
			if status != tt.wantStatus || body["error"] != tt.wantError {
				t.Errorf("got %d %v, want %d %q", status, body["error"], tt.wantStatus, tt.wantError)
			}
		})
	}
}

func rain() model.DictionaryEntry {
	return model.DictionaryEntry{ID: "1", JapaneseText: "雨", Hiragana: "あめ", EnglishTranslation: "rain", Tags: []string{}}
}

func TestUpdate_QuizResults(t *testing.T) {
	h, repo := newHandler(rain())

	status, body := patch(t, h, "1", `{"attemptCount": 1, "successCount": 1}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %v)", status, body)
	}
	entry := body["data"].(map[string]any)
	if entry["id"] != "1" || entry["japaneseText"] != "雨" || entry["attemptCount"] != float64(1) ||
		entry["successCount"] != float64(1) || entry["lastAttemptedAt"] == nil {
		t.Errorf("entry = %v", entry)
	}
	if repo.Entries[0].AttemptCount != 1 {
		t.Errorf("repository holds %+v", repo.Entries[0])
	}
}

func TestUpdate_Details(t *testing.T) {
	h, repo := newHandler(rain())

	// Fields left out keep their values; server-controlled ones (id, createdAt) are ignored
	status, body := patch(t, h, "1", `{
		"englishTranslation": "rainfall", "exampleJapanese": "雨だ。",
		"exampleFurigana": [{"original": "雨", "reading": "あめ"}, {"original": "だ。", "reading": null}],
		"tags": ["nature"], "sourceSong": null, "id": "mine", "createdAt": "2020-01-01T00:00:00Z"
	}`)

	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body %v)", status, body)
	}
	got := repo.Entries[0]
	if got.ID != "1" || got.JapaneseText != "雨" || got.EnglishTranslation != "rainfall" ||
		got.ExampleJapanese == nil || *got.ExampleJapanese != "雨だ。" || len(got.ExampleFurigana) != 2 ||
		!reflect.DeepEqual(got.Tags, []string{"nature"}) || !got.CreatedAt.IsZero() || got.LastAttemptedAt != nil {
		t.Errorf("repository holds %+v", got)
	}
}

func TestUpdate_BadRequests(t *testing.T) {
	tests := []struct {
		name, body, wantError string
	}{
		{"malformed JSON", `{"englishTranslation":`, "invalid request body"},
		{"wrong type", `{"attemptCount": "5"}`, "invalid request body"},
		{"fractional count", `{"attemptCount": 1.5}`, "invalid request body"},
		{"blank required field", `{"hiragana": " "}`, "japaneseText, hiragana and englishTranslation are required"},
		{"furigana doesn't match", `{"exampleFurigana": [{"original": "空", "reading": "そら"}]}`, "exampleFurigana must spell out exampleJapanese"},
		{"successes exceed attempts", `{"attemptCount": 1, "successCount": 2}`, dictservice.ErrInvalidCounts.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, repo := newHandler(rain())
			status, body := patch(t, h, "1", tt.body)
			if status != http.StatusBadRequest {
				t.Fatalf("status = %d, want 400 (body %v)", status, body)
			}
			if body["error"] != tt.wantError {
				t.Errorf("error = %v, want %q", body["error"], tt.wantError)
			}
			if !reflect.DeepEqual(repo.Entries[0], rain()) {
				t.Error("a rejected update was stored")
			}
		})
	}
}

func TestUpdate_NotFound(t *testing.T) {
	h, _ := newHandler(rain())

	status, body := patch(t, h, "2", `{"attemptCount": 1}`)

	if status != http.StatusNotFound || body["error"] != "dictionary entry not found" {
		t.Fatalf("got %d %v, want a 404", status, body)
	}
}

func TestUpdate_Duplicate(t *testing.T) {
	h, repo := newHandler(rain(), model.DictionaryEntry{ID: "2", JapaneseText: "空", Hiragana: "そら", EnglishTranslation: "sky"})

	status, body := patch(t, h, "1", `{"japaneseText": "空", "hiragana": "そら"}`)

	if status != http.StatusConflict || body["error"] != "this word is already in the dictionary" {
		t.Fatalf("got %d %v, want a 409", status, body)
	}
	if repo.Entries[0].JapaneseText != "雨" {
		t.Errorf("entry changed: %+v", repo.Entries[0])
	}
}

func TestUpdate_DatabaseErrorIsHidden(t *testing.T) {
	h, repo := newHandler(rain())
	repo.Err = errors.New("connection refused to db.internal")

	status, body := patch(t, h, "1", `{"attemptCount": 1}`)

	if status != http.StatusInternalServerError || body["error"] != "Internal Server Error" {
		t.Fatalf("got %d %v, want a generic 500", status, body)
	}
}

func TestDelete(t *testing.T) {
	sky := model.DictionaryEntry{ID: "2", JapaneseText: "空", Hiragana: "そら", EnglishTranslation: "sky"}
	h, repo := newHandler(rain(), sky)

	status, body := del(t, h, "1")

	if status != http.StatusNoContent || body != nil {
		t.Fatalf("got %d %v, want a 204 with no body", status, body)
	}
	if len(repo.Entries) != 1 || repo.Entries[0].ID != "2" {
		t.Errorf("repository holds %+v, want only the other entry", repo.Entries)
	}
}

func TestDelete_NotFound(t *testing.T) {
	h, repo := newHandler(rain())

	status, body := del(t, h, "2")

	if status != http.StatusNotFound || body["error"] != "dictionary entry not found" {
		t.Fatalf("got %d %v, want a 404", status, body)
	}
	if len(repo.Entries) != 1 {
		t.Errorf("repository holds %+v", repo.Entries)
	}
}

func TestDelete_DatabaseErrorIsHidden(t *testing.T) {
	h, repo := newHandler(rain())
	repo.Err = errors.New("connection refused to db.internal")

	status, body := del(t, h, "1")

	if status != http.StatusInternalServerError || body["error"] != "Internal Server Error" {
		t.Fatalf("got %d %v, want a generic 500", status, body)
	}
}
