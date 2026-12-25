// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"strconv"
	"strings"
	"testing"

	json "github.com/yanstd888/9routerx/internal/fastjson"
)

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return b
}

// historyMessages decodes the conversation array of a trimmed body.
func historyMessages(t *testing.T, body []byte, key string) []any {
	t.Helper()
	var req map[string]any
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("decode trimmed body: %v", err)
	}
	arr, _ := req[key].([]any)
	return arr
}

func messageTexts(t *testing.T, items []any) []string {
	t.Helper()
	out := make([]string, 0, len(items))
	for _, it := range items {
		m, _ := it.(map[string]any)
		s, _ := m["content"].(string)
		out = append(out, s)
	}
	return out
}

// TestStripHistoryForContextLeavesFittingBodyAlone pins that a conversation
// that already fits the budget is returned byte-for-byte: trimming to a fixed
// head count would discard recent turns the model can still hold.
func TestStripHistoryForContextLeavesFittingBodyAlone(t *testing.T) {
	msgs := []any{map[string]any{"role": "system", "content": "sys"}}
	for i := 0; i < 8; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		msgs = append(msgs, map[string]any{"role": role, "content": "m" + strings.Repeat("x", 1)})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": "latest"})
	body := mustMarshal(t, map[string]any{"model": "m", "messages": msgs})

	got := stripHistoryForContext(body, 200000)
	if string(got) != string(body) {
		t.Fatalf("fitting body was rewritten:\n got %s\nwant %s", got, body)
	}
}

// TestStripHistoryForContextKeepsNewestMessages pins that trimming drops the
// OLDEST turns, not the first six: the newest history is what the model needs.
func TestStripHistoryForContextKeepsNewestMessages(t *testing.T) {
	msgs := []any{map[string]any{"role": "system", "content": "sys"}}
	for i := 0; i < 10; i++ {
		role := "user"
		if i%2 == 1 {
			role = "assistant"
		}
		msgs = append(msgs, map[string]any{"role": role, "content": "m" + strconv.Itoa(i) + strings.Repeat("x", 98)})
	}
	msgs = append(msgs, map[string]any{"role": "user", "content": "latest"})
	body := mustMarshal(t, map[string]any{"model": "m", "messages": msgs})

	// contextWindow 100 => 320 chars of budget. system (3) + tail (6) leave room
	// for exactly three 100-char older turns.
	got := messageTexts(t, historyMessages(t, stripHistoryForContext(body, 100), "messages"))
	want := []string{"sys", "m7" + strings.Repeat("x", 98), "m8" + strings.Repeat("x", 98), "m9" + strings.Repeat("x", 98), "latest"}
	if len(got) != len(want) {
		t.Fatalf("kept %d messages %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("message %d = %q, want %q (all: %v)", i, got[i], want[i], got)
		}
	}
}

// TestStripHistoryForContextResponsesInputItems pins the Responses input[]
// shape: a function_call is a model turn boundary even without a role, and a
// tool result's payload lives in output, so it counts against the budget.
func TestStripHistoryForContextResponsesInputItems(t *testing.T) {
	input := []any{
		map[string]any{"role": "user", "content": "old" + strings.Repeat("o", 97)},
		map[string]any{"type": "function_call", "call_id": "c1", "name": "f", "arguments": "{}"},
		map[string]any{"type": "function_call_output", "call_id": "c1", "output": strings.Repeat("r", 300)},
		map[string]any{"role": "user", "content": "new"},
	}
	body := mustMarshal(t, map[string]any{"model": "m", "input": input})

	// Budget 320: old (100) must go; call (2) + output (300) + new (3) fit.
	items := historyMessages(t, stripHistoryForContext(body, 100), "input")
	var types, texts []string
	for _, it := range items {
		m, _ := it.(map[string]any)
		typ, _ := m["type"].(string)
		if typ == "" {
			typ, _ = m["role"].(string)
		}
		types = append(types, typ)
		if s, ok := m["content"].(string); ok {
			texts = append(texts, s)
		}
	}
	for _, s := range texts {
		if strings.HasPrefix(s, "old") {
			t.Errorf("oldest turn was kept: %v", texts)
		}
	}
	joined := strings.Join(types, ",")
	for _, want := range []string{"function_call", "function_call_output", "user"} {
		if !strings.Contains(joined, want) {
			t.Errorf("kept items %v missing %q", types, want)
		}
	}
}
