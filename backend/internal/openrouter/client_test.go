package openrouter

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const okReply = `{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"{\"a\":1}"}}]}`

var testRequest = Request{
	System: "instructions", User: "雨", SchemaName: "thing",
	Schema: json.RawMessage(`{"type":"object"}`), MaxTokens: 100,
}

// reply is one canned response from the fake OpenRouter.
type reply struct {
	status int
	body   string
}

// newTestClient returns a client for a fake OpenRouter that gives replies in order, then repeats
// the last. The count is how many requests it got.
func newTestClient(t *testing.T, replies ...reply) (*Client, *int) {
	t.Helper()
	count := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		r := replies[min(count, len(replies)-1)]
		count++
		w.WriteHeader(r.status)
		fmt.Fprint(w, r.body)
	}))
	t.Cleanup(srv.Close)

	c := NewClient("test-key", "some/model")
	c.baseURL = srv.URL
	c.retryDelays = []time.Duration{0, 0}
	return c, &count
}

func TestComplete_SendsTheRequest(t *testing.T) {
	var got map[string]any
	var path, auth string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, auth = r.Method+" "+r.URL.Path, r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("request is not JSON: %v", err)
		}
		fmt.Fprint(w, okReply)
	}))
	defer srv.Close()
	c := NewClient("test-key", "some/model")
	c.baseURL = srv.URL

	out, err := c.Complete(t.Context(), testRequest)
	if err != nil {
		t.Fatalf("Complete: %v", err)
	}
	if string(out) != `{"a":1}` {
		t.Errorf("reply = %s", out)
	}
	if path != "POST /chat/completions" || auth != "Bearer test-key" {
		t.Errorf("got %q with Authorization %q", path, auth)
	}
	if got["model"] != "some/model" || got["max_tokens"] != float64(100) {
		t.Errorf("model %v, max_tokens %v", got["model"], got["max_tokens"])
	}
	messages := got["messages"].([]any)
	if len(messages) != 2 || messages[0].(map[string]any)["content"] != "instructions" || messages[1].(map[string]any)["content"] != "雨" {
		t.Errorf("messages = %v", messages)
	}
	format := got["response_format"].(map[string]any)
	schema := format["json_schema"].(map[string]any)
	if format["type"] != "json_schema" || schema["name"] != "thing" || schema["strict"] != true || schema["schema"] == nil {
		t.Errorf("response_format = %v", format)
	}
}

func TestComplete_WithoutAKey(t *testing.T) {
	if _, err := NewClient("", "some/model").Complete(t.Context(), testRequest); !errors.Is(err, ErrNotConfigured) {
		t.Fatalf("err = %v, want %v", err, ErrNotConfigured)
	}
}

func TestComplete_RetriesTemporaryFailures(t *testing.T) {
	tests := []struct {
		name  string
		first reply
	}{
		{"rate limited", reply{429, "slow down"}},
		{"unavailable", reply{503, "busy"}},
		{"error inside a 200", reply{200, `{"error":{"code":502,"message":"provider down"}}`}},
		{"error inside a choice", reply{200, `{"choices":[{"finish_reason":"error","error":{"code":502,"message":"provider down"}}]}`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, count := newTestClient(t, tt.first, reply{200, okReply})
			if _, err := c.Complete(t.Context(), testRequest); err != nil {
				t.Fatalf("Complete: %v", err)
			}
			if *count != 2 {
				t.Errorf("made %d requests, want 2", *count)
			}
		})
	}
}

func TestComplete_Failures(t *testing.T) {
	tests := []struct {
		name         string
		reply        reply
		wantErr      string
		wantRequests int
	}{
		{"keeps being rate limited", reply{429, "slow down"}, "429", 3},
		{"bad key", reply{401, "no such key"}, "no such key", 1},
		{"out of credit", reply{402, "insufficient credits"}, "insufficient credits", 1},
		{"not JSON", reply{200, "<html>"}, "decode", 1},
		{"no choices", reply{200, `{"choices":[]}`}, "no reply", 1},
		{"cut short", reply{200, strings.Replace(okReply, "stop", "length", 1)}, "length", 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, count := newTestClient(t, tt.reply)
			_, err := c.Complete(t.Context(), testRequest)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("err = %v, want one mentioning %q", err, tt.wantErr)
			}
			if *count != tt.wantRequests {
				t.Errorf("made %d requests, want %d", *count, tt.wantRequests)
			}
		})
	}
}
