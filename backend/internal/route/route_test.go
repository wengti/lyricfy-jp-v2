package route

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/config"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/database/testdb"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/middleware"
	"github.com/wengti/lyricfy-jp-v2/backend/pkg/response"
)

// These tests cover the wiring: which URLs exist and which middleware guards them.
// What each handler does with a request is tested in its own handler package.
// They run against a real Postgres (TEST_DATABASE_URL); see the testdb package.

const (
	testFrontendKey = "frontend-key-that-is-at-least-32-chars"
	testEmail       = "me@example.com"
	testPassword    = "correct-password"
	validEntry      = `{"japaneseText":"雨","hiragana":"あめ","englishTranslation":"rain"}`
	validLogin      = `{"email":"me@example.com","password":"correct-password"}`
	validGrammar    = `{"name":"Past tense","entries":[{"question":"るverb (ichidan)","answer":"た"}]}`
)

// newTestServer registers every route through Register, exactly as main does.
func newTestServer(t *testing.T) *echo.Echo {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(testPassword), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		Frontend: config.FrontendConfig{APIKey: testFrontendKey},
		Session:  config.SessionConfig{TTL: time.Hour},
		User:     config.UserConfig{Email: testEmail, PasswordHash: string(hash)},
	}

	e := echo.New()
	e.HTTPErrorHandler = response.ErrorHandler(slog.New(slog.NewTextHandler(io.Discard, nil)))
	Register(e, cfg, testdb.New(t))
	return e
}

type requestOpts struct {
	body        string
	frontendKey string
	token       string
}

func do(t *testing.T, e *echo.Echo, method, path string, opts requestOpts) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(opts.body))
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	if opts.frontendKey != "" {
		req.Header.Set(middleware.FrontendKeyHeader, opts.frontendKey)
	}
	if opts.token != "" {
		req.Header.Set(echo.HeaderAuthorization, "Bearer "+opts.token)
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, body
}

// loginToken logs in through the real route and returns the session token.
func loginToken(t *testing.T, e *echo.Echo) string {
	t.Helper()
	status, body := do(t, e, http.MethodPost, "/api/auth/login", requestOpts{body: validLogin, frontendKey: testFrontendKey})
	if status != http.StatusOK {
		t.Fatalf("login failed: %d %v", status, body)
	}
	return body["data"].(map[string]any)["token"].(string)
}

// quizResults names a well-formed ID with no entry: it's skipped, so the request succeeds
const quizResults = `{"results": [{"id": "f2add063-2eb7-4062-b5ba-7f07b57f140c", "correct": true}]}`

func TestRoutes_AccessRules(t *testing.T) {
	e := newTestServer(t)
	token := loginToken(t, e)

	tests := []struct {
		name       string
		method     string
		path       string
		opts       requestOpts
		wantStatus int
	}{
		// Login is public apart from the frontend key
		{"login with frontend key", http.MethodPost, "/api/auth/login", requestOpts{body: validLogin, frontendKey: testFrontendKey}, http.StatusOK},
		{"login without frontend key", http.MethodPost, "/api/auth/login", requestOpts{body: validLogin}, http.StatusUnauthorized},
		{"login with wrong frontend key", http.MethodPost, "/api/auth/login", requestOpts{body: validLogin, frontendKey: "wrong"}, http.StatusUnauthorized},

		// /me needs the frontend key and a session
		{"me with key and session", http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey, token: token}, http.StatusOK},
		{"me without session", http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"me with invalid session", http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey, token: "garbage"}, http.StatusUnauthorized},
		{"me with session but no frontend key", http.MethodGet, "/api/auth/me", requestOpts{token: token}, http.StatusUnauthorized},

		// Logout needs the frontend key, but not a valid session, so an expired one can log out.
		// (The route that logs out the real token is in TestRoutes_LogoutEndsTheSession.)
		{"logout with frontend key and invalid session", http.MethodPost, "/api/auth/logout", requestOpts{frontendKey: testFrontendKey, token: "garbage"}, http.StatusOK},
		{"logout without frontend key", http.MethodPost, "/api/auth/logout", requestOpts{token: "garbage"}, http.StatusUnauthorized},

		// The dictionary needs the frontend key and a session
		{"dictionary with key and session", http.MethodGet, "/api/dictionary", requestOpts{frontendKey: testFrontendKey, token: token}, http.StatusOK},
		{"dictionary without session", http.MethodGet, "/api/dictionary", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"dictionary with session but no frontend key", http.MethodGet, "/api/dictionary", requestOpts{token: token}, http.StatusUnauthorized},
		{"add entry with key and session", http.MethodPost, "/api/dictionary", requestOpts{body: validEntry, frontendKey: testFrontendKey, token: token}, http.StatusCreated},
		{"add entry without session", http.MethodPost, "/api/dictionary", requestOpts{body: validEntry, frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"add entry with session but no frontend key", http.MethodPost, "/api/dictionary", requestOpts{body: validEntry, token: token}, http.StatusUnauthorized},
		// The test config has no AI key, so a request that's let through gets a 503
		{"autofill with key and session", http.MethodPost, "/api/dictionary/autofill", requestOpts{body: validEntry, frontendKey: testFrontendKey, token: token}, http.StatusServiceUnavailable},
		{"autofill without session", http.MethodPost, "/api/dictionary/autofill", requestOpts{body: validEntry, frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"autofill with session but no frontend key", http.MethodPost, "/api/dictionary/autofill", requestOpts{body: validEntry, token: token}, http.StatusUnauthorized},

		// Editing and deleting need them too. The entry doesn't exist, so a request that's let through gets a 404
		{"edit entry with key and session", http.MethodPatch, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{body: validEntry, frontendKey: testFrontendKey, token: token}, http.StatusNotFound},
		{"edit entry without session", http.MethodPatch, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{body: validEntry, frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"edit entry with session but no frontend key", http.MethodPatch, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{body: validEntry, token: token}, http.StatusUnauthorized},
		{"delete entry with key and session", http.MethodDelete, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{frontendKey: testFrontendKey, token: token}, http.StatusNotFound},
		{"delete entry without session", http.MethodDelete, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"delete entry with session but no frontend key", http.MethodDelete, "/api/dictionary/f2add063-2eb7-4062-b5ba-7f07b57f140c", requestOpts{token: token}, http.StatusUnauthorized},

		// The quiz needs the frontend key and a session
		{"quiz words with key and session", http.MethodGet, "/api/quiz/words?mode=random&count=5", requestOpts{frontendKey: testFrontendKey, token: token}, http.StatusOK},
		{"quiz words without session", http.MethodGet, "/api/quiz/words", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"quiz words with session but no frontend key", http.MethodGet, "/api/quiz/words", requestOpts{token: token}, http.StatusUnauthorized},
		{"quiz results with key and session", http.MethodPost, "/api/quiz/results", requestOpts{body: quizResults, frontendKey: testFrontendKey, token: token}, http.StatusOK},
		{"quiz results without session", http.MethodPost, "/api/quiz/results", requestOpts{body: quizResults, frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"quiz results with session but no frontend key", http.MethodPost, "/api/quiz/results", requestOpts{body: quizResults, token: token}, http.StatusUnauthorized},

		// The grammar collection needs the frontend key and a session
		{"grammar with key and session", http.MethodGet, "/api/grammar", requestOpts{frontendKey: testFrontendKey, token: token}, http.StatusOK},
		{"grammar without session", http.MethodGet, "/api/grammar", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"grammar with session but no frontend key", http.MethodGet, "/api/grammar", requestOpts{token: token}, http.StatusUnauthorized},
		{"add grammar with key and session", http.MethodPost, "/api/grammar", requestOpts{body: validGrammar, frontendKey: testFrontendKey, token: token}, http.StatusCreated},
		{"add grammar without session", http.MethodPost, "/api/grammar", requestOpts{body: validGrammar, frontendKey: testFrontendKey}, http.StatusUnauthorized},
		{"add grammar with session but no frontend key", http.MethodPost, "/api/grammar", requestOpts{body: validGrammar, token: token}, http.StatusUnauthorized},

		// Unknown API paths don't reveal whether they exist to logged-out callers
		{"unknown path without session", http.MethodGet, "/api/nope", requestOpts{frontendKey: testFrontendKey}, http.StatusUnauthorized},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body := do(t, e, tt.method, tt.path, tt.opts)
			if status != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body %v)", status, tt.wantStatus, body)
			}
		})
	}
}

func TestRoutes_LoginThenMe(t *testing.T) {
	e := newTestServer(t)
	token := loginToken(t, e)

	status, body := do(t, e, http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey, token: token})

	if status != http.StatusOK {
		t.Fatalf("status = %d, body = %v", status, body)
	}
	if email := body["data"].(map[string]any)["email"]; email != testEmail {
		t.Errorf("email = %v, want %q", email, testEmail)
	}
}

func TestRoutes_LogoutEndsTheSession(t *testing.T) {
	e := newTestServer(t)
	token := loginToken(t, e)
	other := loginToken(t, e)

	status, body := do(t, e, http.MethodPost, "/api/auth/logout", requestOpts{frontendKey: testFrontendKey, token: token})
	if status != http.StatusOK {
		t.Fatalf("logout: status = %d, body = %v", status, body)
	}

	// The token is rejected at once, long before its hour is up
	status, _ = do(t, e, http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey, token: token})
	if status != http.StatusUnauthorized {
		t.Errorf("me after logout: status = %d, want 401", status)
	}
	// Another session (another device) is unaffected
	status, _ = do(t, e, http.MethodGet, "/api/auth/me", requestOpts{frontendKey: testFrontendKey, token: other})
	if status != http.StatusOK {
		t.Errorf("me with another session: status = %d, want 200", status)
	}
}
