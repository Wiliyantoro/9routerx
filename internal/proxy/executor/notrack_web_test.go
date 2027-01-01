package executor

import (
	"context"
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy"
)

func TestNotrackCookieAndModel(t *testing.T) {
	cookie := notrackCookie("Cookie: uid=1; si_usr_id=2; si_ses_id=3; nt_session=ntk-x; other=drop")
	if cookie != "uid=1; si_usr_id=2; si_ses_id=3; nt_session=ntk-x" {
		t.Fatalf("cookie = %q", cookie)
	}
	if got := notrackCookie("raw-cookie"); got != "raw-cookie" {
		t.Fatalf("raw cookie = %q", got)
	}
	if got := notrackModel("ntw/notrack-c"); got != "notrack-c" {
		t.Fatalf("model = %q", got)
	}
}

func TestForwardNotrackWeb(t *testing.T) {
	SetWebExecutorsEnabled(true)
	t.Cleanup(func() { SetWebExecutorsEnabled(false) })

	var path, cookie, userAgent string
	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path, cookie, userAgent = r.URL.Path, r.Header.Get("cookie"), r.Header.Get("user-agent")
		body := make([]byte, 1<<15)
		n, _ := r.Body.Read(body)
		if err := json.Unmarshal(body[:n], &payload); err != nil {
			t.Errorf("decode payload: %v", err)
		}
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = w.Write([]byte("data: {\"type\":\"chat_meta\",\"chat_id\":\"chat-1\"}\n" +
			"data: {\"type\":\"delta\",\"chunk\":\"not\"}\n" +
			"data: {\"type\":\"delta\",\"chunk\":\"rack-ok\"}\n" +
			"data: {\"type\":\"message\",\"content\":\"ignored\"}\n"))
	}))
	defer server.Close()

	req := &Request{
		Ctx:      proxy.WithAllowLoopback(context.Background()),
		APIKey:   "uid=1; si_usr_id=2; si_ses_id=3",
		Client:   server.Client(),
		IsStream: true,
		Body:     []byte(`{"model":"ntw/notrack-c","messages":[{"role":"user","content":"hi"}]}`),
		ConnData: map[string]any{"baseUrl": server.URL},
		Config:   &providers.ProviderConfig{BaseURL: server.URL, AuthHeader: "Cookie", AuthScheme: "raw"},
	}
	rec := httptest.NewRecorder()
	if err := ForwardNotrackWeb(rec, req); err != nil {
		t.Fatalf("execute: %v", err)
	}
	if path != "/api/dispatch" || !strings.Contains(cookie, "uid=1") || !strings.Contains(userAgent, "Edg/150") {
		t.Fatalf("path=%q cookie=%q ua=%q", path, cookie, userAgent)
	}
	if payload["user_input"] != "hi" || payload["model"] != "C" || payload["max_turns"] != float64(6) {
		t.Fatalf("payload = %+v", payload)
	}
	body := rec.Body.String()
	if !strings.Contains(body, `"content":"not"`) || !strings.Contains(body, `"content":"rack-ok"`) || strings.Contains(body, "ignored") {
		t.Fatalf("body = %s", body)
	}
}

// TestNotrackCompletionDoesNotDerivePromptTokensFromID pins that the reported
// prompt usage never comes from the response id. The id is generated locally
// (chatcmpl-notrack-...), not the prompt, and a non-zero value there suppresses
// logUsage's request-body fallback, so a large prompt would be recorded as the
// few tokens of the id.
func TestNotrackCompletionDoesNotDerivePromptTokensFromID(t *testing.T) {
	raw := []byte(`data: {"type":"delta","chunk":"hello"}`)

	promptTokens := func(id string) int {
		encoded, err := notrackCompletion(raw, id, "m", 1)
		if err != nil {
			t.Fatalf("notrackCompletion: %v", err)
		}
		var completion struct {
			Usage struct {
				PromptTokens int `json:"prompt_tokens"`
			} `json:"usage"`
		}
		if err := json.Unmarshal(encoded, &completion); err != nil {
			t.Fatalf("unmarshal completion: %v", err)
		}
		return completion.Usage.PromptTokens
	}

	short, long := promptTokens("chatcmpl-notrack-1"), promptTokens("chatcmpl-notrack-"+strings.Repeat("f", 400))
	if short != long {
		t.Fatalf("prompt_tokens depends on the response id: short id = %d, long id = %d", short, long)
	}
}

// With web executors disabled the lane must refuse before it uses the stored
// NoTrack cookie.
func TestForwardNotrackWebHonorsWebExecutorGate(t *testing.T) {
	SetWebExecutorsEnabled(false)
	t.Setenv("ENABLE_WEB_EXECUTORS", "")
	t.Cleanup(func() { SetWebExecutorsEnabled(false) })

	var hits int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
	}))
	defer server.Close()

	req := &Request{
		Ctx:    proxy.WithAllowLoopback(context.Background()),
		APIKey: "uid=1; si_usr_id=2; si_ses_id=3",
		Client: server.Client(),
		Body:   []byte(`{"model":"ntw/notrack-c","messages":[{"role":"user","content":"hi"}]}`),
		Config: &providers.ProviderConfig{BaseURL: server.URL},
	}
	rec := httptest.NewRecorder()
	if err := ForwardNotrackWeb(rec, req); err == nil {
		t.Fatal("notrack-web ran while web executors were disabled")
	}
	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want 403", rec.Code)
	}
	if hits != 0 {
		t.Fatalf("upstream touched %d times while disabled", hits)
	}
}

// A tool-enabled request with fewer messages than the tool prompt's assumption
// used to index messages[0] / messages[1] out of range.
func TestNotrackPayloadShortMessagesWithTools(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"no messages", `{"messages":[],"tools":[{"function":{"name":"lookup"}}]}`},
		{"system only", `{"messages":[{"role":"system","content":"be brief"}],"tools":[{"function":{"name":"lookup"}}]}`},
		{"user only", `{"messages":[{"role":"user","content":"hi"}],"tools":[{"function":{"name":"lookup"}}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			out, err := notrackPayload([]byte(tc.body))
			if err != nil {
				t.Fatalf("notrackPayload: %v", err)
			}
			if !strings.Contains(string(out), "lookup") {
				t.Errorf("tool prompt missing from payload: %s", out)
			}
		})
	}
}

// Without tools the plain single-message and system+user shorthands still apply.
func TestNotrackPayloadShortMessagesWithoutTools(t *testing.T) {
	user, err := notrackPayload([]byte(`{"messages":[{"role":"user","content":"hi"}]}`))
	if err != nil || !strings.Contains(string(user), `"user_input":"hi"`) {
		t.Fatalf("user only: %s, %v", user, err)
	}
	pair, err := notrackPayload([]byte(`{"messages":[{"role":"system","content":"be brief"},{"role":"user","content":"hi"}]}`))
	if err != nil || !strings.Contains(string(pair), "be brief") || !strings.Contains(string(pair), "hi") {
		t.Fatalf("system+user: %s, %v", pair, err)
	}
}
