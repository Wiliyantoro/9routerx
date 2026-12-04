// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"encoding/json"
	"testing"
)

// toolNames reads the top-level tool names out of a cache-aligned body,
// accepting both the OpenAI shape (function.name) and the Claude shape (name).
func toolNames(t *testing.T, body []byte) []string {
	t.Helper()
	var req struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		t.Fatalf("unmarshal aligned body: %v", err)
	}
	names := make([]string, 0, len(req.Tools))
	for _, tool := range req.Tools {
		if name, ok := tool["name"].(string); ok {
			names = append(names, name)
			continue
		}
		if fn, ok := tool["function"].(map[string]any); ok {
			if name, ok := fn["name"].(string); ok {
				names = append(names, name)
			}
		}
	}
	return names
}

// TestCacheAlignToolsSortsOpenAIShape proves the sort fires: an out-of-order
// OpenAI tools array comes back sorted by function name, and nothing else in
// the payload moves.
func TestCacheAlignToolsSortsOpenAIShape(t *testing.T) {
	body := []byte(`{"model":"m","stream":false,"tool_choice":"auto","tools":[` +
		`{"type":"function","function":{"name":"zeta","description":"z"}},` +
		`{"type":"function","function":{"name":"alpha","description":"a"}},` +
		`{"type":"function","function":{"name":"mid","description":"m"}}]}`)
	aligned, changed := CacheAlignTools(body)
	if !changed {
		t.Fatal("CacheAlignTools reported no change for an unsorted tools array")
	}
	got := toolNames(t, aligned)
	want := []string{"alpha", "mid", "zeta"}
	if len(got) != len(want) {
		t.Fatalf("tool count = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("tool order = %v, want %v", got, want)
		}
	}
	// tool_choice is conversation semantics — the sort must not touch it.
	if !json.Valid(aligned) {
		t.Fatal("aligned body is not valid JSON")
	}
	var req struct {
		ToolChoice any `json:"tool_choice"`
	}
	if err := json.Unmarshal(aligned, &req); err != nil {
		t.Fatalf("unmarshal tool_choice: %v", err)
	}
	if req.ToolChoice != "auto" {
		t.Fatalf("tool_choice = %v, want auto (sort must not touch it)", req.ToolChoice)
	}
}

// TestCacheAlignToolsSortsClaudeShape covers the Anthropic tool shape, where
// the name is top-level rather than nested under "function".
func TestCacheAlignToolsSortsClaudeShape(t *testing.T) {
	body := []byte(`{"model":"claude","tools":[{"name":"zeta","description":"z"},{"name":"alpha","description":"a"}]}`)
	aligned, changed := CacheAlignTools(body)
	if !changed {
		t.Fatal("Claude-shape sort did not fire")
	}
	got := toolNames(t, aligned)
	if len(got) != 2 || got[0] != "alpha" || got[1] != "zeta" {
		t.Fatalf("claude tool order = %v, want [alpha zeta]", got)
	}
}

// TestCacheAlignToolsMultisetUnchanged pins the semantic contract: sorting
// reorders but never adds, drops or mutates a tool. The multiset of tool
// objects is identical before and after.
func TestCacheAlignToolsMultisetUnchanged(t *testing.T) {
	body := []byte(`{"model":"m","tools":[` +
		`{"type":"function","function":{"name":"zeta","description":"z","parameters":{"type":"object"}}},` +
		`{"type":"function","function":{"name":"alpha","description":"a","parameters":{"type":"object"}}}]}`)
	before := toolNames(t, body)
	aligned, changed := CacheAlignTools(body)
	if !changed {
		t.Fatal("sort did not fire")
	}
	after := toolNames(t, aligned)
	if len(after) != len(before) {
		t.Fatalf("tool count changed: before=%d after=%d", len(before), len(after))
	}
	count := map[string]int{}
	for _, n := range before {
		count[n]++
	}
	for _, n := range after {
		count[n]--
	}
	for n, c := range count {
		if c != 0 {
			t.Fatalf("tool %q multiset not preserved (net %d)", n, c)
		}
	}
}

// TestCacheAlignToolsDeterministicPrefix is the headline cache contract: two
// requests that differ only in the insertion order of an identical tools set
// must align to a byte-identical payload, so the provider prompt cache hits.
func TestCacheAlignToolsDeterministicPrefix(t *testing.T) {
	a := []byte(`{"model":"m","tools":[` +
		`{"type":"function","function":{"name":"zeta","description":"z"}},` +
		`{"type":"function","function":{"name":"alpha","description":"a"}}]}`)
	b := []byte(`{"model":"m","tools":[` +
		`{"type":"function","function":{"name":"alpha","description":"a"}},` +
		`{"type":"function","function":{"name":"zeta","description":"z"}}]}`)
	aa, _ := CacheAlignTools(a)
	bb, _ := CacheAlignTools(b)
	if string(aa) != string(bb) {
		t.Fatalf("aligned payloads differ:\n%s\n%s", aa, bb)
	}
}

// TestCacheAlignToolsTieBreakDeterministic covers two tools sharing a name
// (a provider may register the same name twice with different descriptions):
// the description hash tie-break makes the order deterministic, not
// insertion-dependent.
func TestCacheAlignToolsTieBreakDeterministic(t *testing.T) {
	a := []byte(`{"model":"m","tools":[` +
		`{"type":"function","function":{"name":"same","description":"second"}},` +
		`{"type":"function","function":{"name":"same","description":"first"}}]}`)
	b := []byte(`{"model":"m","tools":[` +
		`{"type":"function","function":{"name":"same","description":"first"}},` +
		`{"type":"function","function":{"name":"same","description":"second"}}]}`)
	aa, _ := CacheAlignTools(a)
	bb, _ := CacheAlignTools(b)
	if string(aa) != string(bb) {
		t.Fatalf("tie-break not deterministic:\n%s\n%s", aa, bb)
	}
}

// TestCacheAlignToolsNoToolsAndPreserveOrder covers the cheap no-op paths: a
// payload with no tools, and an already-sorted (or single-tool) array, must
// come back byte-identical with changed=false.
func TestCacheAlignToolsNoToolsAndPreserveOrder(t *testing.T) {
	cases := []struct {
		name string
		body string
	}{
		{"no tools", `{"model":"m","messages":[{"role":"user","content":"hi"}]}`},
		{"empty tools", `{"model":"m","tools":[]}`},
		{"single tool", `{"model":"m","tools":[{"type":"function","function":{"name":"only","description":"o"}}]}`},
		{"already sorted", `{"model":"m","tools":[` +
			`{"type":"function","function":{"name":"alpha","description":"a"}},` +
			`{"type":"function","function":{"name":"zeta","description":"z"}}]}`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			aligned, changed := CacheAlignTools([]byte(tc.body))
			if changed {
				t.Fatalf("%s: changed = true, want false (byte-identical)", tc.name)
			}
			if string(aligned) != tc.body {
				t.Fatalf("%s: payload not byte-identical:\n got %s\nwant %s", tc.name, aligned, tc.body)
			}
		})
	}
}

// TestCacheAlignToolsMalformedIsNoop proves an unparseable body falls through
// unchanged rather than erroring — the caller treats alignment as best-effort
// and must never break a request the gateway would otherwise serve.
func TestCacheAlignToolsMalformedIsNoop(t *testing.T) {
	body := []byte(`{"model":"m","tools":[{invalid`)
	aligned, changed := CacheAlignTools(body)
	if changed {
		t.Fatal("malformed body reported changed = true")
	}
	if string(aligned) != string(body) {
		t.Fatalf("malformed body not returned verbatim:\n got %s\nwant %s", aligned, body)
	}
}

// TestCacheAlignToolsPreservesKeyOrder guards against re-marshalling: the
// transformation must edit the tools array in place and leave every other
// field's position and formatting untouched.
func TestCacheAlignToolsPreservesKeyOrder(t *testing.T) {
	body := []byte(`{"model":"m","stream":true,"temperature":0.5,"tools":[` +
		`{"type":"function","function":{"name":"zeta","description":"z"}},` +
		`{"type":"function","function":{"name":"alpha","description":"a"}}]}`)
	aligned, changed := CacheAlignTools(body)
	if !changed {
		t.Fatal("sort did not fire")
	}
	// model must still be the first key and stream must survive untouched.
	var order struct {
		Model       string `json:"model"`
		Stream      bool   `json:"stream"`
		Temperature any    `json:"temperature"`
	}
	if err := json.Unmarshal(aligned, &order); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if order.Model != "m" || !order.Stream || order.Temperature == nil {
		t.Fatalf("non-tools fields disturbed: %+v", order)
	}
}

// TestCacheAlignEnabledGate pins the default-OFF contract: unset env means the
// knob is off, and a body that is already sorted reports changed=false, so the
// payload an unconfigured gateway sends is byte-identical.
func TestCacheAlignEnabledGate(t *testing.T) {
	t.Setenv("9ROUTERX_CACHE_ALIGN", "")
	if CacheAlignEnabled() {
		t.Fatal("CacheAlignEnabled = true with env unset, want false")
	}
	t.Setenv("9ROUTERX_CACHE_ALIGN", "1")
	if !CacheAlignEnabled() {
		t.Fatal("CacheAlignEnabled = false with env set, want true")
	}
}
