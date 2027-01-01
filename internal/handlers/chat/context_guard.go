// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	json "encoding/json/v2"
	"fmt"
	"sync/atomic"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/translator"
)

// Context-aware rotation guard: a fallback candidate whose context window
// cannot hold the prompt is skipped instead of producing an upstream error
// mid-turn. The prompt size is ESTIMATED (characters/4 with a 10% margin via
// the 90% threshold) — no tokenizer, per the A3 constraint.
//
// fallback.context_guard = "skip" (default) | "truncate" | "off":
//
//	skip     — the provider is refused and the fallback chain moves on.
//	truncate — when the provider holds a single candidate, the middle of the
//	           message list is dropped (system head + recent tail kept) and
//	           the turn proceeds against it.
//	off      — the old behavior, byte-identical.
const (
	contextGuardCharsPerToken = 4
	// The prompt must fit inside 90% of the window: the estimate is coarse,
	// and the answer needs room too.
	contextGuardHeadroomPct   = 90
	contextGuardTruncateKeep  = 6 // recent messages kept from the tail
	contextGuardTruncateHeadN = 2 // non-system messages kept from the head
)

var contextGuardMode atomic.Value // string

func init() {
	contextGuardMode.Store("skip")
}

// SetContextGuardMode applies the stored setting; unknown values read as the
// default "skip".
func SetContextGuardMode(mode string) {
	switch mode {
	case "skip", "truncate", "off":
		contextGuardMode.Store(mode)
	default:
		contextGuardMode.Store("skip")
	}
}

func currentContextGuardMode() string {
	if v, ok := contextGuardMode.Load().(string); ok {
		return v
	}
	return "skip"
}

// estimatePromptTokens walks the OpenAI-shaped body and estimates the prompt
// size in tokens at four characters each. Zero for bodies without text.
func estimatePromptTokens(body []byte) int {
	var parsed struct {
		Messages []translator.OpenAIMessage `json:"messages"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return 0
	}
	chars := 0
	for _, m := range parsed.Messages {
		chars += len(m.Role) + len(m.ReasoningContent)
		switch content := m.Content.(type) {
		case string:
			chars += len(content)
		case []any:
			for _, block := range content {
				if text, ok := block.(map[string]any); ok {
					if t, ok := text["text"].(string); ok {
						chars += len(t)
					}
				}
			}
		}
	}
	if chars == 0 {
		return 0
	}
	return chars / contextGuardCharsPerToken
}

// providerContextFits reports whether the estimated prompt fits inside 90%
// of the model's context window. Providers without a known window are always
// allowed (the guard refuses to act on guesses).
func providerContextFits(provider, model string, estimatedTokens int) (window int, fits bool) {
	window = providers.ProviderContextWindow(provider, model)
	if window <= 0 {
		return window, true
	}
	return window, estimatedTokens <= (window*contextGuardHeadroomPct)/100
}

// messageRole reads the role of one OpenAI-shaped message, "" when absent.
func messageRole(m any) string {
	msg, _ := m.(map[string]any)
	role, _ := msg["role"].(string)
	return role
}

// hasToolCalls reports whether the message is an assistant turn carrying
// tool_calls, i.e. one that must stay glued to the tool replies after it.
func hasToolCalls(m any) bool {
	msg, _ := m.(map[string]any)
	calls, _ := msg["tool_calls"].([]any)
	return len(calls) > 0
}

// truncateMiddleBody rebuilds the request body with the middle of the
// message list dropped while preserving every other field. It keeps every
// leading system message, then at most contextGuardTruncateHeadN non-system
// head messages, and a recent tail that starts on a turn boundary: never on
// a tool reply, and never right after an assistant tool_calls message.
// ok is false when nothing was dropped, so the caller can skip instead of
// forwarding the oversized prompt untruncated.
func truncateMiddleBody(body []byte) (out []byte, ok bool) {
	var raw map[string]any
	if err := json.Unmarshal(body, &raw); err != nil {
		return body, false
	}
	messages, _ := raw["messages"].([]any)
	if len(messages) <= contextGuardTruncateHeadN+contextGuardTruncateKeep {
		return body, false
	}
	head := 0
	for head < len(messages) && messageRole(messages[head]) == "system" {
		head++
	}
	head += min(contextGuardTruncateHeadN, len(messages)-head)
	// A head landing inside a tool reply run would keep the owning assistant
	// message with only some of its replies: pull the cut back over them.
	for head > 0 && head < len(messages) && messageRole(messages[head]) == "tool" {
		head--
	}
	// A head ending on an assistant tool_calls message would orphan its
	// replies: pull the cut back so the whole turn falls in the middle.
	for head > 0 && hasToolCalls(messages[head-1]) {
		head--
	}
	tail := max(len(messages)-contextGuardTruncateKeep, head)
	// A tail starting on a tool reply would orphan it from its assistant
	// tool_calls message: move forward to the next turn boundary.
	for tail < len(messages) && messageRole(messages[tail]) == "tool" {
		tail++
	}
	if tail >= len(messages) {
		// The scan ran off the end: everything from the keep window on is
		// tool replies. Keeping only the head would drop the latest user
		// request and every tool result, so rewind the tail to the latest
		// user message before the final tool turn (at worst its owning
		// assistant), never below the head.
		tail = len(messages)
		for tail > 0 && messageRole(messages[tail-1]) == "tool" {
			tail--
		}
		if tail > 0 && hasToolCalls(messages[tail-1]) {
			tail--
		}
		for tail > 0 && messageRole(messages[tail-1]) != "user" {
			tail--
		}
		if tail > 0 && messageRole(messages[tail-1]) == "user" {
			tail--
		}
		tail = max(tail, head)
	}
	kept := make([]any, 0, head+len(messages)-tail)
	kept = append(kept, messages[:head]...)
	kept = append(kept, messages[tail:]...)
	if len(kept) >= len(messages) {
		return body, false
	}
	raw["messages"] = kept
	out, err := json.Marshal(raw, json.Deterministic(true))
	if err != nil {
		return body, false
	}
	return out, true
}

// contextGuardDecision applies the mode for one provider candidate:
// pass (body unchanged), truncate (body replaced), or skip (provider
// refused with the reason). A zero window always passes.
func contextGuardDecision(mode, provider, model string, allConns int, body []byte) (newBody []byte, action, reason string) {
	if mode == "off" || allConns <= 0 {
		return body, "pass", ""
	}
	est := estimatePromptTokens(body)
	if est <= 0 {
		return body, "pass", ""
	}
	window, fits := providerContextFits(provider, model, est)
	if fits || window <= 0 {
		return body, "pass", ""
	}
	limit := (window * contextGuardHeadroomPct) / 100
	reason = fmt.Sprintf("estimated prompt %d tokens exceeds %d-token window for %s", est, limit, model)
	if mode == "truncate" && allConns == 1 {
		cur, dropped := body, false
		for {
			next, ok := truncateMiddleBody(cur)
			if !ok {
				break
			}
			cur, dropped = next, true
			// The retained prompt must fit too: the middle cut alone may
			// not bring an oversized prompt under the window.
			if _, fits := providerContextFits(provider, model, estimatePromptTokens(cur)); fits {
				return cur, "truncate", reason + "; truncated for the only candidate"
			}
		}
		if dropped {
			return body, "skip", reason + "; truncated prompt still exceeds the window"
		}
		return body, "skip", reason + "; nothing to truncate"
	}
	return body, "skip", reason
}
