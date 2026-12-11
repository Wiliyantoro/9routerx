// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	json "encoding/json/v2"

	"9routerx/proxy/internal/translator"
)

func TestResolveGptmeModel(t *testing.T) {
	cases := map[string]string{
		"":            gptmeDefaultModel,
		"auto":        gptmeDefaultModel,
		"luna":        "gpt-6-luna",
		"gptme/terra": "gpt-6-1-terra",
	}
	for in, want := range cases {
		got, err := resolveGptmeModel(in)
		if err != nil {
			t.Errorf("resolveGptmeModel(%q) error: %v", in, err)
			continue
		}
		if got != want {
			t.Errorf("resolveGptmeModel(%q) = %q, want %q", in, got, want)
		}
	}
	// The locked model must error, not silently swap.
	if _, err := resolveGptmeModel("gpt-6-sol"); err == nil {
		t.Error("gpt-6-sol must be refused with an error, not silently swapped")
	}
}

func TestBuildGptmePayload(t *testing.T) {
	msgs := []translator.OpenAIMessage{
		{Role: "system", Content: "be brief"},
		{Role: "user", Content: "hello"},
		{Role: "user", Content: "again"}, // same role as previous -> merged
	}
	p := buildGptmePayload("gpt-6-luna", msgs)
	if p["model"] != "gpt-6-luna" {
		t.Errorf("model = %v", p["model"])
	}
	turns, _ := p["messages"].([]gptmeMessage)
	// system, then one merged user turn = 2.
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2 (system + merged user)", len(turns))
	}
	if turns[1].Role != "user" {
		t.Errorf("second turn role = %q", turns[1].Role)
	}
	if s, _ := turns[1].Content.(string); !strings.Contains(s, "hello") || !strings.Contains(s, "again") {
		t.Errorf("merged content = %q, want both messages", turns[1].Content)
	}
}

func TestMergeGptmeContentKeepsImageParts(t *testing.T) {
	img := []any{map[string]any{"type": "image_url", "image_url": map[string]any{"url": "data:x"}}}
	merged := mergeGptmeContent("see this", img)
	parts, ok := merged.([]any)
	if !ok {
		t.Fatalf("merged = %T, want parts array", merged)
	}
	var hasImage, hasText bool
	for _, p := range parts {
		if m, ok := p.(map[string]any); ok {
			switch m["type"] {
			case "image_url":
				hasImage = true
			case "text":
				hasText = true
			}
		}
	}
	if !hasImage || !hasText {
		t.Errorf("merged parts lost content: image=%v text=%v (%v)", hasImage, hasText, parts)
	}
}

func TestGptmeDelta(t *testing.T) {
	cases := map[string]string{
		`{"choices":[{"delta":{"content":"hi"}}]}`:     "hi",
		`{"choices":[{"message":{"content":"full"}}]}`: "full",
		`{"content":"flat"}`:                           "flat",
		`{"choices":[{"delta":{"role":"assistant"}}]}`: "",
		`not json`: "",
	}
	for in, want := range cases {
		if got := gptmeDelta(in); got != want {
			t.Errorf("gptmeDelta(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestForwardGptmeLockedModelAnswers403 pins the refusal shape: the locked
// model is a 403 model_locked (what xrouter's executor returns), not a generic
// 400, and it never reaches the network.
func TestForwardGptmeLockedModelAnswers403(t *testing.T) {
	rec := httptest.NewRecorder()
	req := &Request{Body: []byte(`{"model":"gpt-6-sol","messages":[{"role":"user","content":"hi"}]}`)}
	_ = ForwardGptme(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403: %s", rec.Code, rec.Body.String())
	}
	var parsed struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &parsed); err != nil || parsed.Error.Code != "model_locked" {
		t.Fatalf("body = %s, want error.code model_locked (err %v)", rec.Body.String(), err)
	}
}
