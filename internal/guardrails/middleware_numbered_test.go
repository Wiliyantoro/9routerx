// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package guardrails

import (
	"net/http"
	"strings"
	"testing"
)

// A mask policy rewrites the body; numbers outside float64's exact range must
// survive the rewrite unchanged.
func TestInboundMaskPreservesLargeNumbers(t *testing.T) {
	const big = "12345678901234567890"
	store := jsonStore(`{"detectors":["pii"],"action":"mask"}`)
	body := `{"model":"claude-sonnet","max_tokens":` + big + `,"messages":[{"role":"user","content":"my email is bob@corp.io"}]}`

	status, seen, _ := runMiddleware(t, store, body)
	if status != http.StatusOK {
		t.Fatalf("status = %d, want 200", status)
	}
	if !strings.Contains(seen, big) {
		t.Fatalf("large number was rewritten: %s", seen)
	}
	if strings.Contains(seen, "bob@corp.io") {
		t.Fatalf("mask left the address in the dispatched body: %s", seen)
	}
}
