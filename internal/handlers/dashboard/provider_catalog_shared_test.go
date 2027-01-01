// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// TestProviderCatalogDoesNotMutateSharedRegistry pins that the per-response
// claude-web opt-in flag is applied to a copy. GetCatalogByCategory hands out
// the cached slices by reference and documents them as read-only; writing
// OptInDisabled in place corrupts the cache for every later request and races
// concurrent ones.
func TestProviderCatalogDoesNotMutateSharedRegistry(t *testing.T) {
	h := &DashboardHandler{}
	claudeWebOptInDisabled := func() bool {
		req := httptest.NewRequest(http.MethodGet, "/api/providers/catalog", nil)
		rec := httptest.NewRecorder()
		h.HandleGetProviderCatalog(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("catalog status = %d", rec.Code)
		}
		var out struct {
			Sections []struct {
				Providers []struct {
					ID            string `json:"id"`
					OptInDisabled bool   `json:"optInDisabled"`
				} `json:"providers"`
			} `json:"sections"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode catalog: %v", err)
		}
		for _, section := range out.Sections {
			for _, p := range section.Providers {
				if p.ID == "claude-web" {
					return p.OptInDisabled
				}
			}
		}
		t.Fatal("claude-web missing from catalog")
		return false
	}
	type sharedEntry struct {
		cat providers.Category
		idx int
		ptr *providers.ProviderMeta
		val bool
	}
	snapshot := func() []sharedEntry {
		var out []sharedEntry
		for cat, metas := range providers.GetCatalogByCategory() {
			for i := range metas {
				if metas[i].ID == "claude-web" {
					out = append(out, sharedEntry{cat: cat, idx: i, ptr: &metas[i], val: metas[i].OptInDisabled})
				}
			}
		}
		if len(out) == 0 {
			t.Fatal("claude-web missing from shared catalog")
		}
		return out
	}
	assertUnchanged := func(entries []sharedEntry, when string) {
		t.Helper()
		for _, e := range entries {
			metas := providers.GetCatalogByCategory()[e.cat]
			if &metas[e.idx] != e.ptr {
				t.Errorf("%s: shared catalog slice reallocated", when)
			}
			if metas[e.idx].OptInDisabled != e.val {
				t.Errorf("%s: shared catalog mutated: OptInDisabled = %v, want %v",
					when, metas[e.idx].OptInDisabled, e.val)
			}
		}
	}

	// Normalise the shared entry to the enabled state first: an earlier test
	// (or the bug itself) may have left it disabled. With the gate on the
	// handler must report optInDisabled=false.
	t.Setenv("CLAUDE_WEB_ENABLED", "true")
	if got := claudeWebOptInDisabled(); got {
		t.Fatalf("with claude-web enabled: optInDisabled = true, want false")
	}

	entries := snapshot()
	t.Setenv("CLAUDE_WEB_ENABLED", "false")
	if got := claudeWebOptInDisabled(); !got {
		t.Fatalf("with claude-web disabled: optInDisabled = false, want true")
	}
	assertUnchanged(entries, "after disabled response")

	t.Setenv("CLAUDE_WEB_ENABLED", "true")
	if got := claudeWebOptInDisabled(); got {
		t.Fatalf("with claude-web enabled again: optInDisabled = true, want false")
	}
	assertUnchanged(entries, "after enabled response")
}
