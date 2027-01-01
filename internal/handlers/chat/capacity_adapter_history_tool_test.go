// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"strings"
	"testing"
)

// TestStripHistoryForContextAlignsCutToUserTurn proves trimming never leaves a
// tool result orphaned at the start of the kept history.
func TestStripHistoryForContextAlignsCutToUserTurn(t *testing.T) {
	msgs := []any{
		map[string]any{"role": "system", "content": "sys"},
		map[string]any{"role": "user", "content": strings.Repeat("o", 250)},
		map[string]any{"role": "assistant", "content": strings.Repeat("a", 50)},
		map[string]any{"role": "tool", "tool_call_id": "c1", "content": strings.Repeat("r", 100)},
		map[string]any{"role": "user", "content": strings.Repeat("u", 100)},
		map[string]any{"role": "assistant", "content": strings.Repeat("a", 10)},
		map[string]any{"role": "user", "content": "latest"},
	}
	body := mustMarshal(t, map[string]any{"model": "m", "messages": msgs})

	got := historyMessages(t, stripHistoryForContext(body, 70), "messages")
	if len(got) == 0 {
		t.Fatal("trimmed history is empty")
	}
	first := map[string]any(nil)
	for _, it := range got {
		m, _ := it.(map[string]any)
		if m["role"] == "system" {
			continue
		}
		first = m
		break
	}
	if first == nil {
		t.Fatal("trimmed history has no non-system message")
	}
	if first["role"] == "tool" {
		t.Fatalf("trimmed history starts with an orphaned tool result: %v", got)
	}
	if first["role"] != "user" {
		t.Fatalf("first kept message role = %v, want user (%v)", first["role"], got)
	}
	foundUser := false
	for _, it := range got {
		m, _ := it.(map[string]any)
		if m["role"] == "user" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Fatalf("trimmed history lost every user turn: %v", got)
	}
}

// TestStripHistoryForContextKeepsLastUserWhenTailEmpty covers conversations
// ending on an assistant message: the last user turn must survive.
func TestStripHistoryForContextKeepsLastUserWhenTailEmpty(t *testing.T) {
	msgs := []any{
		map[string]any{"role": "system", "content": "sys"},
		map[string]any{"role": "user", "content": strings.Repeat("o", 400)},
		map[string]any{"role": "assistant", "content": strings.Repeat("a", 400)},
	}
	body := mustMarshal(t, map[string]any{"model": "m", "messages": msgs})

	got := historyMessages(t, stripHistoryForContext(body, 100), "messages")
	foundUser := false
	for _, it := range got {
		m, _ := it.(map[string]any)
		if m["role"] == "user" {
			foundUser = true
		}
	}
	if !foundUser {
		t.Fatalf("trimmed history has no user turn: %v", got)
	}
}
