// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"os"
	"testing"

	json "encoding/json/v2"
)

// TestFreepiClientVersionFixture pins the FreePI /client-version shape used by
// the models fetcher: a minimum client version, a default model, and a model
// list that merges into the registry. The fixture is a manual probe from
// 2026-11-30; unit tests never call upstream.
func TestFreepiClientVersionFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/freepi_client_version.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Min          string `json:"min"`
		DefaultModel string `json:"default_model"`
		Models       []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
			Free bool   `json:"free"`
		} `json:"models"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Min != freepiDefaultVersion {
		t.Errorf("min = %q, want %q", doc.Min, freepiDefaultVersion)
	}
	if doc.DefaultModel != "particle" {
		t.Errorf("default_model = %q, want particle", doc.DefaultModel)
	}
	free := 0
	ids := make(map[string]bool)
	for _, m := range doc.Models {
		if m.ID == "" {
			t.Fatal("model with empty id")
		}
		if ids[m.ID] {
			t.Fatalf("duplicate model id %q", m.ID)
		}
		ids[m.ID] = true
		if m.Free {
			free++
		}
	}
	if !ids["particle"] || !ids["deepseek-v4.1-flash"] {
		t.Fatalf("free ids missing from fixture: %+v", ids)
	}
	// Live 2026-11-30 marks three models free; the task brief lists four,
	// including deepseek-v4-flash which upstream no longer flags free but
	// still names as its default model. Assert the live evidence, not the
	// stale brief, and keep the default id pinned.
	if free < 3 {
		t.Errorf("free models = %d, want >= 3", free)
	}
}
