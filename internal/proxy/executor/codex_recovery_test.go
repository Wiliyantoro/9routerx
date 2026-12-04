// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// TestClassifySignatureError pins the A3 classifier: only the three known
// corruption signals match; an unrelated upstream error must NOT match, so the
// recovery never retries an error it cannot fix.
func TestClassifySignatureError(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"thinking signature invalid", `{"error":{"message":"thinking signature is invalid","type":"invalid_request_error"}}`, true},
		{"invalid encrypted content", `{"error":{"message":"invalid_encrypted_content","type":"invalid_request_error"}}`, true},
		{"encrypted content decryption failed", `{"error":{"message":"encrypted content decryption failed"}}`, true},
		{"rate limit", `{"error":{"message":"rate limit exceeded","type":"rate_limit_error"}}`, false},
		{"generic bad request", `{"error":{"message":"bad request"}}`, false},
		{"empty body", ``, false},
		{"non-json", `upstream unavailable`, false},
	}
	for _, tc := range cases {
		if got := classifyResponsesContinuationError([]byte(tc.body)); got != tc.want {
			t.Errorf("%s: classifyResponsesContinuationError = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestStripCorruptedReasoning pins the history clean-up: reasoning items and any
// encrypted_content fields are removed from the input array while every other
// item (messages, tool calls) survives in order.
func TestStripCorruptedReasoning(t *testing.T) {
	body := []byte(`{"model":"gpt-6-sol","input":[
		{"type":"message","role":"user","content":"hi"},
		{"type":"reasoning","encrypted_content":"abc","summary":[]},
		{"type":"message","role":"assistant","content":"yo","encrypted_content":"xyz"},
		{"type":"function_call","call_id":"c1","name":"f"}
	]}`)
	out, changed := stripCorruptedReasoning(body)
	if !changed {
		t.Fatal("stripCorruptedReasoning reported no change on a body with a reasoning item")
	}
	var m map[string]any
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatalf("result not valid JSON: %v", err)
	}
	items := m["input"].([]any)
	if len(items) != 3 {
		t.Fatalf("input length = %d, want 3 (reasoning dropped, message/function_call kept)", len(items))
	}
	types := []string{}
	for _, it := range items {
		im := it.(map[string]any)
		types = append(types, im["type"].(string))
		if _, has := im["encrypted_content"]; has {
			t.Errorf("item %v still carries encrypted_content", im["type"])
		}
	}
	want := []string{"message", "message", "function_call"}
	for i := range want {
		if types[i] != want[i] {
			t.Errorf("item %d type = %q, want %q (order preserved)", i, types[i], want[i])
		}
	}
}

// TestStripCorruptedReasoningNoChange pins the no-op: a clean body is returned
// unchanged (changed=false) so the caller does not retry identical bytes.
func TestStripCorruptedReasoningNoChange(t *testing.T) {
	body := []byte(`{"input":[{"type":"message","role":"user","content":"hi"}]}`)
	_, changed := stripCorruptedReasoning(body)
	if changed {
		t.Error("stripCorruptedReasoning reported change on a clean body")
	}
}

// fakeResp builds an *http.Response with the given status and JSON body.
func fakeResp(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}

// TestForwardCodexRecoveryPolicy pins the three-way retry contract:
// signature error + enabled -> exactly 2 upstream calls; other error -> 1;
// flag off -> 1 (byte-identical old path).
func TestForwardCodexRecoveryPolicy(t *testing.T) {
	body := []byte(`{"model":"gpt-6-sol","input":[{"type":"message","role":"user","content":"hi"},{"type":"reasoning","encrypted_content":"abc"}]}`)

	t.Run("signature error retries once", func(t *testing.T) {
		calls := 0
		var bodies [][]byte
		forward := func(b []byte) (*http.Response, error) {
			calls++
			bodies = append(bodies, b)
			if calls == 1 {
				return fakeResp(400, `{"error":{"message":"thinking signature is invalid"}}`), nil
			}
			return fakeResp(200, `{"id":"ok"}`), nil
		}
		resp, err := forwardCodexWithRecovery(context.Background(), forward, body, true)
		if err != nil {
			t.Fatalf("err = %v, want nil", err)
		}
		if resp.StatusCode != 200 {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		if calls != 2 {
			t.Fatalf("upstream calls = %d, want exactly 2 (one recovery retry)", calls)
		}
		// Second body must be the stripped one (no reasoning item).
		if bytes.Contains(bodies[1], []byte(`"type":"reasoning"`)) {
			t.Errorf("retry body still carries the reasoning item")
		}
	})

	t.Run("other error does not retry", func(t *testing.T) {
		calls := 0
		forward := func(b []byte) (*http.Response, error) {
			calls++
			return fakeResp(429, `{"error":{"message":"rate limit exceeded"}}`), nil
		}
		_, err := forwardCodexWithRecovery(context.Background(), forward, body, true)
		if err == nil {
			t.Fatal("err = nil, want an upstream error")
		}
		if calls != 1 {
			t.Fatalf("upstream calls = %d, want 1 (classifier must not over-match)", calls)
		}
	})

	t.Run("flag off is byte-identical single attempt", func(t *testing.T) {
		calls := 0
		forward := func(b []byte) (*http.Response, error) {
			calls++
			return fakeResp(200, `{"id":"ok"}`), nil
		}
		resp, err := forwardCodexWithRecovery(context.Background(), forward, body, false)
		if err != nil {
			t.Fatalf("err = %v", err)
		}
		if resp.StatusCode != 200 || calls != 1 {
			t.Fatalf("off: status=%d calls=%d, want 200/1", resp.StatusCode, calls)
		}
	})

	t.Run("failed retry surfaces its own error", func(t *testing.T) {
		calls := 0
		forward := func(b []byte) (*http.Response, error) {
			calls++
			if calls == 1 {
				return fakeResp(400, `{"error":{"message":"invalid_encrypted_content"}}`), nil
			}
			return fakeResp(500, `{"error":{"message":"still broken"}}`), nil
		}
		_, err := forwardCodexWithRecovery(context.Background(), forward, body, true)
		if err == nil {
			t.Fatal("err = nil, want the retry's failure surfaced")
		}
		if calls != 2 {
			t.Fatalf("calls = %d, want 2 (exactly one retry, no loop)", calls)
		}
	})
}
