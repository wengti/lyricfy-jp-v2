package dictionary

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/wengti/lyricfy-jp-v2/backend/internal/model"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/openrouter"
	"github.com/wengti/lyricfy-jp-v2/backend/internal/repository/repotest"
)

// fakeAI gives a canned reply and records what it was asked.
type fakeAI struct {
	reply    string
	err      error
	requests []openrouter.Request
}

func (f *fakeAI) Complete(_ context.Context, req openrouter.Request) ([]byte, error) {
	f.requests = append(f.requests, req)
	return []byte(f.reply), f.err
}

const rainReply = `{
	"hiragana": "あめ", "english_translation": "rain",
	"example_segments": [
		{"original": "雨", "reading": "あめ"},
		{"original": "", "reading": ""},
		{"original": "が", "reading": "が"},
		{"original": "降", "reading": "ふ"},
		{"original": "る。", "reading": ""}
	],
	"example_english": " It rains. "
}`

func TestSuggest(t *testing.T) {
	ai := &fakeAI{reply: rainReply}

	got, err := NewAutofiller(ai).Suggest(t.Context(), " 雨　")
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	ame, fu := "あめ", "ふ"
	want := Suggestion{
		Hiragana: "あめ", EnglishTranslation: "rain",
		ExampleJapanese: "雨が降る。",
		// The empty segment is gone, and so is the reading given for kana
		ExampleFurigana: []model.FuriganaSegment{
			{Original: "雨", Reading: &ame}, {Original: "が"}, {Original: "降", Reading: &fu}, {Original: "る。"},
		},
		ExampleEnglish: "It rains.",
	}
	if !reflect.DeepEqual(*got, want) {
		t.Errorf("got %+v, want %+v", *got, want)
	}
	if len(ai.requests) != 1 || ai.requests[0].User != "雨" {
		t.Errorf("the AI was asked %+v, want one request for 雨", ai.requests)
	}
}

func TestSuggest_CanBeSaved(t *testing.T) {
	s, err := NewAutofiller(&fakeAI{reply: rainReply}).Suggest(t.Context(), "雨")
	if err != nil {
		t.Fatalf("Suggest: %v", err)
	}
	_, err = NewService(&repotest.DictionaryRepository{}).Create(t.Context(), NewEntry{
		JapaneseText: "雨", Hiragana: s.Hiragana, EnglishTranslation: s.EnglishTranslation,
		ExampleJapanese: s.ExampleJapanese, ExampleFurigana: s.ExampleFurigana, ExampleEnglish: s.ExampleEnglish,
	})
	if err != nil {
		t.Fatalf("Create rejected a suggestion: %v", err)
	}
}

func TestSuggest_RejectsInvalidWords(t *testing.T) {
	for name, word := range map[string]string{
		"empty":       "",
		"blank":       " 　",
		"no Japanese": "rain",
		"too long":    strings.Repeat("雨", MaxAutofillLength+1),
	} {
		t.Run(name, func(t *testing.T) {
			ai := &fakeAI{reply: rainReply}
			if _, err := NewAutofiller(ai).Suggest(t.Context(), word); !errors.Is(err, ErrInvalidWord) {
				t.Errorf("err = %v, want %v", err, ErrInvalidWord)
			}
			if len(ai.requests) != 0 {
				t.Error("an invalid word was sent to the AI")
			}
		})
	}
}

func TestSuggest_AcceptsEveryScript(t *testing.T) {
	for _, word := range []string{"雨", "あめ", "アメリカ", "Tシャツ", strings.Repeat("雨", MaxAutofillLength)} {
		if _, err := NewAutofiller(&fakeAI{reply: rainReply}).Suggest(t.Context(), word); err != nil {
			t.Errorf("%s: %v", word, err)
		}
	}
}

func TestSuggest_AIFailures(t *testing.T) {
	outage := errors.New("connection refused")
	tests := []struct {
		name string
		ai   fakeAI
		want error
	}{
		{"not configured", fakeAI{err: openrouter.ErrNotConfigured}, ErrAutofillUnavailable},
		{"unreachable", fakeAI{err: outage}, ErrAutofillFailed},
		{"keeps the cause for the logs", fakeAI{err: outage}, outage},
		{"not JSON", fakeAI{reply: "Sure! Here"}, ErrAutofillFailed},
		{"unknown word", fakeAI{reply: `{"hiragana":"","english_translation":"","example_segments":[],"example_english":""}`}, ErrUnknownWord},
		{"no example", fakeAI{reply: `{"hiragana":"あめ","english_translation":"rain","example_segments":[],"example_english":"It rains."}`}, ErrAutofillFailed},
		{"kanji in the reading", fakeAI{reply: strings.Replace(rainReply, `"hiragana": "あめ"`, `"hiragana": "雨"`, 1)}, ErrAutofillFailed},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewAutofiller(&tt.ai).Suggest(t.Context(), "雨"); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

// A malformed schema would otherwise only fail at run time.
func TestAutofillSchemaIsValidJSON(t *testing.T) {
	if !json.Valid([]byte(autofillSchema)) {
		t.Error("autofillSchema is not valid JSON")
	}
}
