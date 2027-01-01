// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package guardrails

import (
	"reflect"
	"strings"
	"testing"
)

// encodePayload used to hand the whole masked frame text to the first judged
// slot: a delta carrying two slots (content plus tool-call arguments, or an
// Anthropic text plus partial_json) panicked on values[1], and the slots after
// the first were never masked.
func TestEncodePayloadWritesEveryJudgedSlot(t *testing.T) {
	cases := []struct {
		name   string
		slots  []string // judged strings in payloadText order
		masked string
		want   []string
	}{
		{
			name:   "change inside the first slot",
			slots:  []string{"ab", "cd"},
			masked: "aXcd",
			want:   []string{"aX", "cd"},
		},
		{
			name:   "change inside the second slot",
			slots:  []string{"abc", "def"},
			masked: "abcXef",
			// The change starts at offset 3, the second slot's first byte, so
			// the first slot is untouched.
			want: []string{"abc", "Xef"},
		},
		{
			name:   "replacement covers both slots",
			slots:  []string{"ab", "cd"},
			masked: "X",
			want:   []string{"X", ""},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := map[string]any{
				"choices": []any{
					map[string]any{
						"delta": map[string]any{
							"content": tc.slots[0],
							"tool_calls": []any{
								map[string]any{
									"function": map[string]any{"arguments": tc.slots[1]},
								},
							},
						},
					},
				},
			}
			decoded, ok := decodePayload(encodePayload(payload, tc.masked))
			if !ok {
				t.Fatalf("encodePayload did not produce a JSON object")
			}
			if got := payloadText(decoded); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("judged slots = %#v, want %#v", got, tc.want)
			}
			if got := joinText(payloadText(decoded)); got != tc.masked {
				t.Errorf("joined masked text = %q, want %q", got, tc.masked)
			}
		})
	}
}

// Anthropic deltas carry several judged keys in one object: masking only the
// first would stream partial_json (or thinking) unredacted.
func TestEncodePayloadWritesEveryAnthropicDeltaSlot(t *testing.T) {
	payload := map[string]any{
		"type": "content_block_delta",
		"delta": map[string]any{
			"type":         "input_json_delta",
			"text":         "hello ",
			"partial_json": `{"cmd":"ls"}`,
		},
	}
	original := joinText(payloadText(payload))
	masked := strings.Replace(original, "ls", "[REDACTED]", 1)
	decoded, ok := decodePayload(encodePayload(payload, masked))
	if !ok {
		t.Fatalf("encodePayload did not produce a JSON object")
	}
	if got := joinText(payloadText(decoded)); got != masked {
		t.Fatalf("joined masked text = %q, want %q", got, masked)
	}
	delta := decoded["delta"].(map[string]any)
	if delta["text"] != "hello " {
		t.Errorf("text = %v, want %q", delta["text"], "hello ")
	}
	if got := delta["partial_json"].(string); strings.Contains(got, "ls") || !strings.Contains(got, "[REDACTED]") {
		t.Errorf("partial_json = %q, want the redacted form", got)
	}
}

// A caller that passes fewer values than the payload has judged slots must not
// panic, and must never leave a slot with its original text (it may be exactly
// what a policy just redacted).
func TestSetPayloadTextToleratesMissingValues(t *testing.T) {
	payload := map[string]any{
		"choices": []any{
			map[string]any{
				"delta": map[string]any{
					"content": "first",
					"tool_calls": []any{
						map[string]any{
							"function": map[string]any{"arguments": "second"},
						},
					},
				},
			},
		},
	}
	setPayloadText(payload, []string{"X"})
	if got := payloadText(payload); !reflect.DeepEqual(got, []string{"X", ""}) {
		t.Fatalf("judged slots = %#v, want [X \"\"]", got)
	}
}
