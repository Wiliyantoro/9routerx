// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package handlers

import (
	"testing"
)

// AZ-08: the generic CLI-tool loop registered /api/cli-tools/hermes-settings a
// second time (same method+path as the explicit per-profile HermesHandler) and
// chi keeps the later registration, shadowing it. The loop must skip the
// adapters that have explicit handlers above it.
func TestCLIToolLoopSkipsExplicitHandlers(t *testing.T) {
	ids := cliToolLoopIDs()
	seen := map[string]bool{}
	for _, id := range ids {
		if seen[id] {
			t.Errorf("cliToolLoopIDs returned %q twice", id)
		}
		seen[id] = true
		if id == "pi" || id == "hermes" {
			t.Errorf("cliToolLoopIDs must skip %q: it has an explicit handler", id)
		}
	}
	if len(ids) == 0 {
		t.Fatal("cliToolLoopIDs returned no adapters")
	}
}
