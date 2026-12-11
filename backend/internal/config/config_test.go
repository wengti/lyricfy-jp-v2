package config

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	validKey  = strings.Repeat("k", 32)
	validHash = mustHash("secret")
)

func mustHash(password string) string {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		panic(err)
	}
	return string(h)
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func validYAML() string {
	return `
server:
  port: "9000"
frontend:
  api_key: "` + validKey + `"
database:
  url: "postgres://file@localhost/lyricfy"
session:
  ttl: 24h
user:
  email: "me@example.com"
  password_hash: "` + validHash + `"
openrouter:
  api_key: "openrouter-key"
  model: "some/model"
`
}

func TestPath(t *testing.T) {
	t.Run("defaults to config.local.yml", func(t *testing.T) {
		t.Setenv("CONFIG_PATH", "")
		if got := Path(); got != "config.local.yml" {
			t.Errorf("Path() = %q, want config.local.yml", got)
		}
	})
	t.Run("uses CONFIG_PATH when set", func(t *testing.T) {
		t.Setenv("CONFIG_PATH", "/etc/lyricfy/config.yml")
		if got := Path(); got != "/etc/lyricfy/config.yml" {
			t.Errorf("Path() = %q, want the CONFIG_PATH value", got)
		}
	})
}

// stubRender replaces the Parameter Manager call for one test.
func stubRender(t *testing.T, fn func(ctx context.Context, parameter string) ([]byte, error)) {
	t.Helper()
	orig := renderLatest
	renderLatest = fn
	t.Cleanup(func() { renderLatest = orig })
}

func TestLoadFromEnv(t *testing.T) {
	t.Run("reads the file when CONFIG_PARAMETER is unset", func(t *testing.T) {
		t.Setenv("PORT", "")
		t.Setenv("CONFIG_PARAMETER", "")
		t.Setenv("CONFIG_PATH", writeConfig(t, validYAML()))
		cfg, err := LoadFromEnv(t.Context())
		if err != nil {
			t.Fatalf("LoadFromEnv: %v", err)
		}
		if cfg.User.Email != "me@example.com" {
			t.Errorf("email = %q, want the file's value", cfg.User.Email)
		}
	})

	t.Run("reads the parameter when CONFIG_PARAMETER is set", func(t *testing.T) {
		const parameter = "projects/p/locations/global/parameters/backend-config"
		t.Setenv("PORT", "")
		t.Setenv("CONFIG_PARAMETER", parameter)
		t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "nope.yml")) // must not be read
		var got string
		stubRender(t, func(_ context.Context, p string) ([]byte, error) {
			got = p
			return []byte(validYAML()), nil
		})

		cfg, err := LoadFromEnv(t.Context())
		if err != nil {
			t.Fatalf("LoadFromEnv: %v", err)
		}
		if got != parameter {
			t.Errorf("rendered %q, want %q", got, parameter)
		}
		if cfg.User.Email != "me@example.com" {
			t.Errorf("email = %q, want the parameter's value", cfg.User.Email)
		}
	})
}

func TestLoadParameter_RenderError(t *testing.T) {
	stubRender(t, func(context.Context, string) ([]byte, error) {
		return nil, errors.New("permission denied")
	})
	_, err := LoadParameter(t.Context(), "projects/p/locations/global/parameters/backend-config")
	if err == nil || !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("expected the render error, got %v", err)
	}
}

func TestLoadParameter_Validates(t *testing.T) {
	stubRender(t, func(context.Context, string) ([]byte, error) {
		return []byte(strings.Replace(validYAML(), `email: "me@example.com"`, `email: ""`, 1)), nil
	})
	_, err := LoadParameter(t.Context(), "projects/p/locations/global/parameters/backend-config")
	if err == nil || !strings.Contains(err.Error(), "user.email") {
		t.Fatalf("expected a validation error naming user.email, got %v", err)
	}
}

func TestLoad_ValidFile(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("DATABASE_URL", "")
	cfg, err := Load(writeConfig(t, validYAML()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Server.Port != "9000" {
		t.Errorf("port = %q, want 9000", cfg.Server.Port)
	}
	if cfg.Database.URL != "postgres://file@localhost/lyricfy" {
		t.Errorf("database url = %q, want the file's value", cfg.Database.URL)
	}
	if cfg.Session.TTL != 24*time.Hour {
		t.Errorf("ttl = %v, want 24h", cfg.Session.TTL)
	}
	if cfg.User.Email != "me@example.com" {
		t.Errorf("email = %q", cfg.User.Email)
	}
	if cfg.OpenRouter.APIKey != "openrouter-key" {
		t.Errorf("openrouter key = %q, want the file's value", cfg.OpenRouter.APIKey)
	}
	if cfg.OpenRouter.Model != "some/model" {
		t.Errorf("openrouter model = %q, want the file's value", cfg.OpenRouter.Model)
	}
}

func TestLoad_AppliesDefaults(t *testing.T) {
	t.Setenv("PORT", "")
	yaml := strings.NewReplacer(`  port: "9000"`, "", "  ttl: 24h", "").Replace(validYAML())

	cfg, err := Load(writeConfig(t, yaml))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Server.Port != defaultPort {
		t.Errorf("port = %q, want default %q", cfg.Server.Port, defaultPort)
	}
	if cfg.Session.TTL != defaultSessionTTL {
		t.Errorf("ttl = %v, want default %v", cfg.Session.TTL, defaultSessionTTL)
	}
}

func TestLoad_PortEnvOverridesFile(t *testing.T) {
	t.Setenv("PORT", "1234")
	cfg, err := Load(writeConfig(t, validYAML()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Server.Port != "1234" {
		t.Errorf("port = %q, want 1234 from PORT env", cfg.Server.Port)
	}
}

func TestLoad_DatabaseURLEnvOverridesFile(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://env@neon.example/lyricfy")
	cfg, err := Load(writeConfig(t, validYAML()))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Database.URL != "postgres://env@neon.example/lyricfy" {
		t.Errorf("database url = %q, want the DATABASE_URL value", cfg.Database.URL)
	}
}

func TestLoad_DatabaseURLFromEnvAlone(t *testing.T) {
	// On Cloud Run, backend-config has no database section: the URL comes only from the env
	t.Setenv("DATABASE_URL", "postgres://env@neon.example/lyricfy")
	yaml := strings.Replace(validYAML(), `  url: "postgres://file@localhost/lyricfy"`, "", 1)
	if _, err := Load(writeConfig(t, yaml)); err != nil {
		t.Fatalf("Load: %v", err)
	}
}

func TestLoad_OpenRouterIsOptional(t *testing.T) {
	// The backend must start with a backend-config from before the AI features
	yaml := strings.Replace(validYAML(), "openrouter:\n  api_key: \"openrouter-key\"\n  model: \"some/model\"\n", "", 1)
	cfg, err := Load(writeConfig(t, yaml))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.OpenRouter.APIKey != "" {
		t.Errorf("openrouter key = %q, want none", cfg.OpenRouter.APIKey)
	}
	if cfg.OpenRouter.Model != defaultModel {
		t.Errorf("openrouter model = %q, want default %q", cfg.OpenRouter.Model, defaultModel)
	}
}

func TestLoad_MissingFile(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "nope.yml")); err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

func TestLoad_RejectsUnknownFields(t *testing.T) {
	yaml := strings.Replace(validYAML(), "password_hash:", "pasword_hash:", 1)
	_, err := Load(writeConfig(t, yaml))
	if err == nil || !strings.Contains(err.Error(), "pasword_hash") {
		t.Fatalf("expected an error naming the misspelt field, got %v", err)
	}
}

func TestLoad_Validation(t *testing.T) {
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr string
	}{
		{"short frontend key", `api_key: "` + validKey + `"`, `api_key: "short"`, "frontend.api_key"},
		{"missing database url", `url: "postgres://file@localhost/lyricfy"`, `url: ""`, "database.url"},
		{"missing email", `email: "me@example.com"`, `email: ""`, "user.email"},
		{"plaintext password", `password_hash: "` + validHash + `"`, `password_hash: "secret"`, "user.password_hash"},
		{"negative ttl", "ttl: 24h", "ttl: -1h", "session.ttl"},
	}
	t.Setenv("DATABASE_URL", "")
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			yaml := strings.Replace(validYAML(), tt.from, tt.to, 1)
			_, err := Load(writeConfig(t, yaml))
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected an error mentioning %q, got %v", tt.wantErr, err)
			}
		})
	}
}
