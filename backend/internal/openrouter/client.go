// Package openrouter is a small client for OpenRouter's chat completions API, which the app's
// AI features use to reach an LLM.
package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const (
	defaultBaseURL = "https://openrouter.ai/api/v1"

	// requestTimeout bounds one Complete call, retries included: the user is waiting for it
	requestTimeout = 60 * time.Second
	// maxResponseBytes is far above any real reply
	maxResponseBytes = 1 << 20
	// maxErrorBytes is how much of an error reply goes in the error, and so in the logs
	maxErrorBytes = 500
)

// ErrNotConfigured means there's no API key in the config.
var ErrNotConfigured = errors.New("openrouter.api_key is not set in the config")

// Request asks the model for JSON matching a schema.
type Request struct {
	System string // instructions
	User   string // what to apply them to
	// SchemaName labels the schema: letters, digits, _ and - only
	SchemaName string
	// Schema is the JSON Schema of the reply. Every object in it must list all its properties as
	// required and set additionalProperties to false.
	Schema json.RawMessage
	// MaxTokens caps the reply, including the model's thinking. A reply that hits it is an error.
	MaxTokens int
}

// Client calls OpenRouter. It's safe for concurrent use.
type Client struct {
	apiKey      string
	model       string
	baseURL     string          // replaceable in tests
	retryDelays []time.Duration // waits between attempts; replaceable in tests
	http        *http.Client
}

// NewClient returns a client that authenticates with apiKey and uses model, an OpenRouter model
// ID. If apiKey is empty, every call returns ErrNotConfigured.
func NewClient(apiKey, model string) *Client {
	return &Client{
		apiKey:      apiKey,
		model:       model,
		baseURL:     defaultBaseURL,
		retryDelays: []time.Duration{time.Second, 3 * time.Second},
		http:        &http.Client{},
	}
}

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type jsonSchema struct {
	Name   string          `json:"name"`
	Strict bool            `json:"strict"`
	Schema json.RawMessage `json:"schema"`
}

type chatRequest struct {
	Model     string    `json:"model"`
	Messages  []message `json:"messages"`
	MaxTokens int       `json:"max_tokens"`
	Reasoning struct {
		Effort string `json:"effort"`
	} `json:"reasoning"`
	ResponseFormat struct {
		Type       string     `json:"type"`
		JSONSchema jsonSchema `json:"json_schema"`
	} `json:"response_format"`
	Provider struct {
		RequireParameters bool `json:"require_parameters"`
	} `json:"provider"`
}

type chatError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type chatResponse struct {
	Choices []struct {
		Message      message    `json:"message"`
		FinishReason string     `json:"finish_reason"`
		Error        *chatError `json:"error"`
	} `json:"choices"`
	Error *chatError `json:"error"`
}

// statusError is a failure OpenRouter reported.
type statusError struct {
	status int
	detail string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("openrouter error %d: %s", e.status, e.detail)
}

// temporary reports whether trying again may help: rate limits and gateway trouble.
func (e *statusError) temporary() bool {
	switch e.status {
	case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

// Complete sends req to the model and returns its reply: JSON matching req.Schema. Temporary
// failures are retried.
func (c *Client) Complete(ctx context.Context, req Request) ([]byte, error) {
	if c.apiKey == "" {
		return nil, ErrNotConfigured
	}

	body := chatRequest{
		Model: c.model,
		Messages: []message{
			{Role: "system", Content: req.System},
			{Role: "user", Content: req.User},
		},
		MaxTokens: req.MaxTokens,
	}
	// The model may think by default. Little is enough for these short tasks, and keeps them quick.
	body.Reasoning.Effort = "low"
	body.ResponseFormat.Type = "json_schema"
	body.ResponseFormat.JSONSchema = jsonSchema{Name: req.SchemaName, Strict: true, Schema: req.Schema}
	// Only use providers that enforce the schema; the others would ignore it
	body.Provider.RequireParameters = true
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("encode openrouter request: %w", err)
	}

	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	for attempt := 0; ; attempt++ {
		reply, err := c.send(ctx, payload)
		if err == nil {
			return reply, nil
		}
		var statusErr *statusError
		if !errors.As(err, &statusErr) || !statusErr.temporary() || attempt >= len(c.retryDelays) {
			return nil, err
		}
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(c.retryDelays[attempt]):
		}
	}
}

// send makes one attempt.
func (c *Client) send(ctx context.Context, payload []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("create openrouter request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("call openrouter: %w", err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read openrouter response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		return nil, &statusError{res.StatusCode, string(data[:min(len(data), maxErrorBytes)])}
	}
	var decoded chatResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("decode openrouter response: %w", err)
	}

	// Once OpenRouter has started on a reply, it reports failures inside a 200
	if e := decoded.Error; e != nil {
		return nil, &statusError{e.Code, e.Message}
	}
	if len(decoded.Choices) == 0 {
		return nil, errors.New("openrouter returned no reply")
	}
	choice := decoded.Choices[0]
	if e := choice.Error; e != nil {
		return nil, &statusError{e.Code, e.Message}
	}
	// Anything else, such as "length", means the reply is cut short or withheld
	if choice.FinishReason != "stop" {
		return nil, fmt.Errorf("openrouter reply ended early: finish_reason %q", choice.FinishReason)
	}
	return []byte(choice.Message.Content), nil
}
