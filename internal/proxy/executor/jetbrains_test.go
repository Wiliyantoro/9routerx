// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"context"
	json "encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy"
)

func TestForwardJetBrainsShapesBodyAndUsesGrazieJWT(t *testing.T) {
	var gotHeader http.Header
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Clone()
		raw, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(raw, &gotBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"chatcmpl-1","object":"chat.completion","choices":[{"index":0,"message":{"role":"assistant","content":"ok"},"finish_reason":"stop"}],"usage":{"prompt_tokens":1,"completion_tokens":1,"total_tokens":2}}`))
	}))
	defer server.Close()

	req := &Request{
		Ctx:    context.Background(),
		Client: server.Client(),
		Config: &providers.ProviderConfig{
			BaseURL:    server.URL,
			AuthHeader: "Grazie-Authenticate-JWT",
			AuthScheme: "raw",
			StaticHeaders: map[string]string{
				"Grazie-Agent": `{"name":"Pulse","version":"1"}`,
			},
		},
		Provider: "jetbrains",
		APIKey:   "oauth-access-token",
		ConnData: map[string]any{"grazieJwt": "grazie-license-jwt"},
		Body: []byte(`{"model":"someone-else","messages":[{"role":"user","content":"hi"}],` +
			`"max_tokens":100,"temperature":0.2,"top_p":0.9,"parallel_tool_calls":true,` +
			`"tools":[{"type":"function","function":{"name":"f"}}]}`),
	}
	rec := httptest.NewRecorder()
	if err := ForwardJetBrains(rec, req); err != nil {
		t.Fatalf("ForwardJetBrains: %v", err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := gotHeader.Get("Grazie-Authenticate-JWT"); got != "grazie-license-jwt" {
		t.Errorf("auth header = %q, want grazie-license-jwt", got)
	}
	if got := gotHeader.Get("Grazie-Agent"); got != `{"name":"Pulse","version":"1"}` {
		t.Errorf("agent header = %q", got)
	}
	if gotBody["model"] != "gpt-6-luna" {
		t.Errorf("model = %v, want gpt-6-luna", gotBody["model"])
	}
	if gotBody["max_completion_tokens"] != float64(4096) {
		t.Errorf("max_completion_tokens = %v, want 4096 (max_tokens 100 is below the 500 floor)", gotBody["max_completion_tokens"])
	}
	if gotBody["reasoning_effort"] != "none" {
		t.Errorf("reasoning_effort = %v, want none when tools are present", gotBody["reasoning_effort"])
	}
	for _, dropped := range []string{"max_tokens", "temperature", "top_p"} {
		if _, exists := gotBody[dropped]; exists {
			t.Errorf("%s was not dropped: %v", dropped, gotBody[dropped])
		}
	}
	// With tools present the reference keeps parallel_tool_calls and sets
	// reasoning_effort; the reverse holds without tools.
	if gotBody["parallel_tool_calls"] != true {
		t.Errorf("parallel_tool_calls = %v, want it kept when tools are present", gotBody["parallel_tool_calls"])
	}
}

func TestTransformJetBrainsBodyStreaming(t *testing.T) {
	out, fits := transformJetBrainsBody([]byte(`{"messages":[{"role":"user","content":"hi"}],"stream":true,"parallel_tool_calls":true}`), false)
	if !fits {
		t.Fatal("small body rejected")
	}
	var payload map[string]any
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if payload["stream"] != true {
		t.Errorf("stream = %v, want true", payload["stream"])
	}
	options, _ := payload["stream_options"].(map[string]any)
	if options["include_usage"] != true {
		t.Errorf("stream_options = %v, want include_usage true", payload["stream_options"])
	}
	if _, exists := payload["parallel_tool_calls"]; exists {
		t.Error("parallel_tool_calls kept without tools")
	}
}

func TestTransformJetBrainsBodyCoercesJSValues(t *testing.T) {
	out, fits := transformJetBrainsBody([]byte(`{"messages":[],"max_tokens":"100","stream":"false"}`), false)
	if !fits {
		t.Fatal("small body rejected")
	}
	var payload map[string]any
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if payload["max_completion_tokens"] != float64(4096) {
		t.Errorf("max_completion_tokens = %v, want 4096 for the numeric string below 500", payload["max_completion_tokens"])
	}
	if payload["stream"] != true {
		t.Errorf("stream = %v, want true: a non-empty string is truthy in the reference", payload["stream"])
	}
	if options, _ := payload["stream_options"].(map[string]any); options["include_usage"] != true {
		t.Errorf("stream_options = %v", payload["stream_options"])
	}
}

func TestTransformJetBrainsBodyInputCap(t *testing.T) {
	huge := `{"messages":[{"role":"user","content":"` + strings.Repeat("a", 5_200_001) + `"}]}`
	if _, fits := transformJetBrainsBody([]byte(huge), false); fits {
		t.Fatal("body above the 922K-token character cap was accepted")
	}

	// Null content is coerced to "" and non-text parts do not count.
	out, fits := transformJetBrainsBody([]byte(`{"messages":[{"role":"user","content":null},{"role":"user","content":[{"type":"image_url","image_url":{"url":"x"}}]}]}`), false)
	if !fits {
		t.Fatal("small body rejected")
	}
	var payload map[string]any
	if err := json.Unmarshal(out, &payload); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	messages := payload["messages"].([]any)
	if content := messages[0].(map[string]any)["content"]; content != "" {
		t.Errorf("null content = %#v, want \"\"", content)
	}
}

func TestForwardJetBrainsRejectsOverCapWithoutTransport(t *testing.T) {
	req := &Request{
		Ctx:  context.Background(),
		Body: []byte(`{"messages":[{"role":"user","content":"` + strings.Repeat("a", 5_200_001) + `"}]}`),
	}
	rec := httptest.NewRecorder()
	err := ForwardJetBrains(rec, req)
	var upstreamErr *proxy.UpstreamError
	if !errors.As(err, &upstreamErr) {
		t.Fatalf("ForwardJetBrains error = %T %v, want *proxy.UpstreamError", err, err)
	}
	if upstreamErr.StatusCode != http.StatusBadRequest || !strings.Contains(string(upstreamErr.Body), `"code":"context_length_exceeded"`) {
		t.Fatalf("status/body = %d %s", upstreamErr.StatusCode, upstreamErr.Body)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("executor wrote %q; the handler owns the error response", rec.Body.String())
	}
}
