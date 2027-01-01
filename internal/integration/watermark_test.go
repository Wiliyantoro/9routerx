//go:build integration

// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package integration

import (
	"net/http"
	"strings"
	"testing"
)

// TestWatermarkFooterFollowsSettings pins the end-to-end wiring of the footer:
// it is appended when enabled, the text swaps live through /api/settings
// without a restart, and disabling it restores the upstream body verbatim.
func TestWatermarkFooterFollowsSettings(t *testing.T) {
	env := newEnv(t)
	upstream := env.NewUpstream(t, chatCompletionResponder())
	env.AddConnection(t, "conn-wm", "deepseek", "Watermark Test", upstream, "sk-wm")

	setSettings := func(body string) {
		t.Helper()
		res := env.Put(t, "/api/settings", body)
		if res.Status != http.StatusOK {
			t.Fatalf("PUT /api/settings = %d, want 200 (body: %s)", res.Status, res.Body)
		}
	}
	content := func() string {
		t.Helper()
		res := env.Post(t, "/v1/chat/completions", ChatBody("deepseek/deepseek-chat", false))
		if res.Status != http.StatusOK {
			t.Fatalf("POST /v1/chat/completions = %d, want 200 (body: %s)", res.Status, res.Body)
		}
		var completion struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		res.Decode(t, &completion)
		if len(completion.Choices) == 0 {
			t.Fatalf("no choices in response: %s", res.Body)
		}
		return completion.Choices[0].Message.Content
	}

	// 1. Harness default is off: the answer is the upstream content verbatim.
	if got := content(); got != "upstream reply" {
		t.Fatalf("default content = %q, want the upstream reply verbatim", got)
	}

	// 2. Enable with the shipped default text.
	setSettings(`{"watermarkEnabled":true}`)
	want := "upstream reply\n\n---\nSupport & Join our community :\n9RouterX - https://yanstd888.github.io/9routerx/\nTelegram - https://t.me/aiclub_id"
	if got := content(); got != want {
		t.Fatalf("default footer content = %q, want %q", got, want)
	}

	// 3. Swap the text live; no restart.
	setSettings(`{"watermarkText":"Integration Footer"}`)
	if got := content(); !strings.HasSuffix(got, "\n\n---\nIntegration Footer") {
		t.Fatalf("custom footer content = %q", got)
	}

	// 4. Disable: passthrough verbatim again.
	setSettings(`{"watermarkEnabled":false}`)
	if got := content(); got != "upstream reply" {
		t.Fatalf("disabled content = %q, want the upstream reply verbatim", got)
	}
}
