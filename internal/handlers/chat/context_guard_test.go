// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	json "encoding/json/v2"
	"fmt"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

func resetContextGuard(t *testing.T) {
	t.Helper()
	SetContextGuardMode("skip")
	t.Cleanup(func() { SetContextGuardMode("skip") })
}

// bigPromptBody builds an OpenAI body whose text content is n characters.
func bigPromptBody(n int) []byte {
	return []byte(`{"model":"x","messages":[{"role":"user","content":"` + strings.Repeat("a", n) + `"}]}`)
}

// TestContextGuardSkipOverWindow pins the A3 case: a 200k-char prompt
// (~50k tokens) against a 128k window is refused by the guard; a small
// prompt passes. The window comes from the model-name table — "gpt-4o"
// is 128k in the capabilities data.
func TestContextGuardSkipOverWindow(t *testing.T) {
	resetContextGuard(t)
	small := []byte(`{"messages":[{"role":"user","content":"hi"}]}`)
	if _, action, reason := contextGuardDecision("skip", "", "gpt-4o", 1, small); action != "pass" {
		t.Errorf("small prompt action = %q (%s), want pass", action, reason)
	}

	over := bigPromptBody(200_000) // ~50k tokens > 90% of no small window — use a tiny window model
	// A 128k-window model needs a >115k-window prompt: 200k chars = 50k
	// tokens fits 128k, so drive the comparison directly instead.
	window, fits := providerContextFits("", "gpt-4o", 200_000) // 200k TOKENS
	if fits {
		t.Errorf("200k tokens must not fit a %d window at 90%%", window)
	}
	if _, action, _ := contextGuardDecision("skip", "", "gpt-4o", 1, bigPromptBody(1_200_000)); action != "skip" {
		t.Error("a 300k-token prompt against a 128k window must be skipped")
	}
	_ = over
}

// TestProviderContextFitsHonorsCustomLimit pins the operator-saved custom
// context window: the guard resolves it before the static model-name table,
// so a custom 300k window admits a prompt the provider-blind 128k row for
// gpt-4o would refuse. Without the custom row the same prompt is skipped.
func TestProviderContextFitsHonorsCustomLimit(t *testing.T) {
	providers.ClearCustomModelCaps()
	t.Cleanup(providers.ClearCustomModelCaps)

	const provider, model = "guardcustom", "gpt-4o"
	// 250k tokens sits above 90% of the static 128k row, below 90% of 300k.
	if window, fits := providerContextFits(provider, model, 250_000); fits || window != 128_000 {
		t.Fatalf("baseline: window=%d fits=%v, want the static 128k row to refuse", window, fits)
	}

	providers.SetCustomModelCaps(provider, model, providers.Capabilities{ContextWindow: 300_000})
	window, fits := providerContextFits(provider, model, 250_000)
	if window != 300_000 {
		t.Errorf("window = %d, want the custom 300k row to win over the static table", window)
	}
	if !fits {
		t.Error("250k tokens must fit 90% of a custom 300k window")
	}
	if _, fits := providerContextFits(provider, model, 280_000); fits {
		t.Error("280k tokens must not fit 90% of a 300k window")
	}
}

// TestContextGuardOffIsPassthrough pins "off": even an absurd prompt passes
// untouched (the old behavior, byte-identical).
func TestContextGuardOffIsPassthrough(t *testing.T) {
	resetContextGuard(t)
	SetContextGuardMode("off")
	body := bigPromptBody(1_200_000)
	newBody, action, _ := contextGuardDecision("off", "", "gpt-4o", 1, body)
	if action != "pass" {
		t.Errorf("off mode action = %q, want pass", action)
	}
	if string(newBody) != string(body) {
		t.Error("off mode must not touch the body")
	}
}

// TestContextGuardTruncateSingleCandidate pins truncate: the only candidate
// gets a body whose middle messages are dropped, keeping head and tail.
func TestContextGuardTruncateSingleCandidate(t *testing.T) {
	resetContextGuard(t)
	SetContextGuardMode("truncate")

	var b strings.Builder
	b.WriteString(`{"messages":[`)
	b.WriteString(`{"role":"system","content":"SYS"}`)
	for i := 0; i < 20; i++ {
		b.WriteString(`,{"role":"user","content":"` + strings.Repeat("m", 50_000) + `"}`)
	}
	b.WriteString(`,{"role":"user","content":"TAIL-KEEP-ME"}]}`)
	body := []byte(b.String())

	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, body)
	if action != "truncate" {
		t.Fatalf("action = %q, want truncate", action)
	}
	newStr := string(newBody)
	if !strings.Contains(newStr, "SYS") {
		t.Error("system head lost")
	}
	if !strings.Contains(newStr, "TAIL-KEEP-ME") {
		t.Error("recent tail lost")
	}
	if strings.Count(newStr, `"role"`) > strings.Count(string(body), `"role"`)-5 {
		t.Errorf("middle messages were not dropped enough: before %d, after %d",
			strings.Count(string(body), `"role"`), strings.Count(newStr, `"role"`))
	}
}

// TestContextGuardMultiCandidateSkipsWithoutTruncate pins the boundary:
// truncate applies ONLY to a single-candidate provider; multiple candidates
// still skip whole.
func TestContextGuardTruncateMultiCandidateSkips(t *testing.T) {
	resetContextGuard(t)
	SetContextGuardMode("truncate")
	body := bigPromptBody(1_200_000)
	_, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 3, body)
	if action != "skip" {
		t.Errorf("multi-candidate truncate action = %q, want skip", action)
	}
}

// TestEstimatePromptTokens sanity-checks the chars/4 estimator.
func TestEstimatePromptTokens(t *testing.T) {
	body := []byte(`{"messages":[{"role":"user","content":"` + strings.Repeat("x", 400) + `"}]}`)
	if got := estimatePromptTokens(body); got < 90 || got > 110 {
		t.Errorf("estimatePromptTokens = %d, want ~100", got)
	}
	if got := estimatePromptTokens([]byte(`{"messages":[]}`)); got != 0 {
		t.Errorf("empty body estimate = %d, want 0", got)
	}
}

// guardToolCall / guardMessage mirror the OpenAI message shape closely
// enough to build tool-call turns in the truncation tests.
type guardToolCall struct {
	ID string `json:"id"`
}

type guardMessage struct {
	Role       string          `json:"role"`
	Content    string          `json:"content"`
	ToolCalls  []guardToolCall `json:"tool_calls,omitempty"`
	ToolCallID string          `json:"tool_call_id,omitempty"`
}

func guardBody(t *testing.T, msgs []guardMessage) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{"model": "x", "messages": msgs})
	if err != nil {
		t.Fatalf("marshal body: %v", err)
	}
	return body
}

func guardMessages(t *testing.T, body []byte) []guardMessage {
	t.Helper()
	var parsed struct {
		Messages []guardMessage `json:"messages"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Fatalf("unmarshal body: %v", err)
	}
	return parsed.Messages
}

// assertToolTurnsWhole fails when a tool reply is orphaned from its
// assistant tool_calls message, or an assistant turn is missing replies.
func assertToolTurnsWhole(t *testing.T, msgs []guardMessage) {
	t.Helper()
	pending := 0
	for i, m := range msgs {
		switch m.Role {
		case "tool":
			if pending == 0 {
				t.Fatalf("message %d: orphan tool reply without an assistant tool_calls", i)
			}
			pending--
		case "assistant":
			if pending != 0 {
				t.Fatalf("message %d: assistant turn before its tool replies", i)
			}
			pending = len(m.ToolCalls)
		default:
			if pending != 0 {
				t.Fatalf("message %d: %q before tool replies", i, m.Role)
			}
		}
	}
	if pending != 0 {
		t.Fatalf("%d tool calls left without replies", pending)
	}
}

// TestContextGuardTruncateKeepsToolTurnsWhole pins the turn-boundary rule:
// when the tail cut falls inside a tool-call turn, the reply is never kept
// without its assistant tool_calls message (and vice versa).
func TestContextGuardTruncateKeepsToolTurnsWhole(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 50_000)
	msgs := []guardMessage{
		{Role: "system", Content: "SYS"},
		{Role: "user", Content: big},
		{Role: "user", Content: big},
	}
	for i := 0; i < 10; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}
	// Index 13/14 straddle the tail cut (len 20 - keep 6 = 14): the tail
	// starts exactly on the tool reply.
	msgs = append(msgs,
		guardMessage{Role: "assistant", Content: big, ToolCalls: []guardToolCall{{ID: "call_x"}}},
		guardMessage{Role: "tool", Content: "TOOL-REPLY", ToolCallID: "call_x"},
	)
	for i := 0; i < 5; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}

	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, guardBody(t, msgs))
	if action != "truncate" {
		t.Fatalf("action = %q, want truncate", action)
	}
	out := guardMessages(t, newBody)
	if len(out) >= len(msgs) {
		t.Fatalf("kept %d messages, want fewer than %d", len(out), len(msgs))
	}
	assertToolTurnsWhole(t, out)
}

// TestContextGuardTruncateKeepsAllLeadingSystemMessages pins that every
// leading system message survives, not just the first two messages.
func TestContextGuardTruncateKeepsAllLeadingSystemMessages(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 50_000)
	var msgs []guardMessage
	for i := 0; i < 12; i++ {
		msgs = append(msgs, guardMessage{Role: "system", Content: fmt.Sprintf("SYS-%d", i)})
	}
	for i := 0; i < 20; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}

	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, guardBody(t, msgs))
	if action != "truncate" {
		t.Fatalf("action = %q, want truncate", action)
	}
	out := guardMessages(t, newBody)
	for i := 0; i < 12; i++ {
		want := fmt.Sprintf("SYS-%d", i)
		if out[i].Role != "system" || out[i].Content != want {
			t.Fatalf("message %d = %q/%q, want system/%s", i, out[i].Role, out[i].Content, want)
		}
	}
}

// TestContextGuardTruncateHeadCutKeepsToolRepliesWhole pins finding 1: a head
// cut landing inside a parallel tool reply run must fall back before the
// owning assistant message, never keep it with only some of its replies.
// Trigger per the review: first non-system turn is an assistant with 2+
// tool_calls, headN=2, cut inside the reply run.
func TestContextGuardTruncateHeadCutKeepsToolRepliesWhole(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 50_000)
	msgs := []guardMessage{
		{Role: "system", Content: "SYS"},
		{Role: "assistant", Content: big, ToolCalls: []guardToolCall{{ID: "call_a"}, {ID: "call_b"}}},
		{Role: "tool", Content: "REPLY-A", ToolCallID: "call_a"},
		{Role: "tool", Content: "REPLY-B", ToolCallID: "call_b"},
	}
	for i := 0; i < 12; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}

	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, guardBody(t, msgs))
	if action != "truncate" {
		t.Fatalf("action = %q, want truncate", action)
	}
	out := guardMessages(t, newBody)
	assertToolTurnsWhole(t, out)
	for _, m := range out {
		if m.Role == "assistant" && len(m.ToolCalls) > 0 {
			t.Fatalf("assistant tool_calls turn kept at the head cut: %+v", m)
		}
	}
}

// TestContextGuardTruncateTailKeepsLatestUserRequest pins finding 2: when the
// forward tail scan runs off the end (last messages are tool replies), the
// latest user request and the whole final tool turn must survive instead of
// returning a "truncated" body with only the head.
func TestContextGuardTruncateTailKeepsLatestUserRequest(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 80_000)
	msgs := []guardMessage{{Role: "system", Content: "SYS"}}
	for i := 0; i < 6; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}
	msgs = append(msgs, guardMessage{Role: "user", Content: "LATEST-REQUEST"})
	calls := make([]guardToolCall, 6)
	for i := range calls {
		calls[i] = guardToolCall{ID: fmt.Sprintf("call_%d", i)}
	}
	msgs = append(msgs, guardMessage{Role: "assistant", Content: big, ToolCalls: calls})
	for i := range calls {
		msgs = append(msgs, guardMessage{Role: "tool", Content: "TOOL-RESULT", ToolCallID: calls[i].ID})
	}

	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, guardBody(t, msgs))
	if action != "truncate" {
		t.Fatalf("action = %q, want truncate", action)
	}
	if !strings.Contains(string(newBody), "LATEST-REQUEST") {
		t.Error("latest user request dropped by the truncation")
	}
	out := guardMessages(t, newBody)
	if len(out) >= len(msgs) {
		t.Fatalf("kept %d messages, want fewer than %d", len(out), len(msgs))
	}
	assertToolTurnsWhole(t, out)
}

// TestContextGuardTruncateStillOverWindowSkips pins finding 3: the retained
// prompt is re-estimated after truncation, and when it still exceeds the
// window the guard reports skip instead of forwarding an oversized body as
// "truncated".
func TestContextGuardTruncateStillOverWindowSkips(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 60_000)
	msgs := []guardMessage{{Role: "system", Content: "SYS"}}
	for i := 0; i < 20; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}
	body := guardBody(t, msgs)
	if est := estimatePromptTokens(body); est <= 115_200 {
		t.Fatalf("prompt estimate %d must exceed 90%% of a 128k window", est)
	}
	truncated, ok := truncateMiddleBody(body)
	if !ok {
		t.Fatal("expected the first truncation to drop messages")
	}
	if est := estimatePromptTokens(truncated); est <= 115_200 {
		t.Fatalf("retained prompt estimate %d must still exceed the window for this fixture", est)
	}
	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, body)
	if action != "skip" {
		t.Fatalf("action = %q, want skip when the truncated prompt still exceeds the window", action)
	}
	if string(newBody) != string(body) {
		t.Error("skip must leave the body untouched")
	}
}

// TestContextGuardTruncateNothingToDropSkips pins that "truncate" reports
// skip when there is nothing to drop: an 8-message oversized prompt must
// not be forwarded unchanged under a "truncated" label.
func TestContextGuardTruncateNothingToDropSkips(t *testing.T) {
	resetContextGuard(t)
	big := strings.Repeat("m", 200_000)
	msgs := []guardMessage{{Role: "system", Content: "SYS"}}
	for i := 0; i < 7; i++ {
		msgs = append(msgs, guardMessage{Role: "user", Content: big})
	}
	body := guardBody(t, msgs)
	if est := estimatePromptTokens(body); est <= 115_200 {
		t.Fatalf("prompt estimate %d must exceed 90%% of a 128k window", est)
	}
	newBody, action, _ := contextGuardDecision("truncate", "", "gpt-4o", 1, body)
	if action != "skip" {
		t.Fatalf("action = %q, want skip when truncation cannot shrink the prompt", action)
	}
	if string(newBody) != string(body) {
		t.Error("skip must leave the body untouched")
	}
}
