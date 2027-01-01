// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	json "encoding/json/v2"
	"errors"
	"slices"
	"testing"
)

func TestRenameProviderNodeRejectsSettingsCollision(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if _, err := repo.CreateProviderNode("old", "openai-compatible", "Test old",
		`{"prefix":"old","apiType":"openai-compatible","baseUrl":"https://example.test"}`); err != nil {
		t.Fatalf("setup node: %v", err)
	}
	const settingsData = `{"providerStrategies":{"old":{"mode":"a"},"new":{"mode":"b"}}}`
	if _, err := repo.RawDB().Exec(
		`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`, settingsData,
	); err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	_, err := repo.RenameProviderNode("old", "new")
	if err == nil {
		t.Fatal("RenameProviderNode(old, new) succeeded despite settings collision")
	}
	if !errors.Is(err, ErrProviderNodeRenameConflict) {
		t.Fatalf("RenameProviderNode(old, new) error = %v, want ErrProviderNodeRenameConflict", err)
	}

	var got string
	if err := repo.RawDB().QueryRow(`SELECT data FROM settings WHERE id = 1`).Scan(&got); err != nil {
		t.Fatalf("read settings: %v", err)
	}
	if got != settingsData {
		t.Errorf("settings changed after rejected rename: got %s, want %s", got, settingsData)
	}
}

// A combo member spells out "<nodeID>/<model>" for any model the node serves,
// including models that only came from upstream discovery and were never
// registered as custom models. Renaming the node must rewrite every such
// member, not just the ones backed by a customModels row, and must leave
// members whose provider segment merely contains the old id untouched.
func TestRenameProviderNodeRewritesComboMembers(t *testing.T) {
	tests := []struct {
		name       string
		customKV   map[string]string
		models     []string
		wantModels []string
	}{
		{
			name:       "node without custom models still rewrites discovered members",
			models:     []string{"old/model-a", "other/model-x"},
			wantModels: []string{"new/model-a", "other/model-x"},
		},
		{
			name: "non-custom member rewrites alongside a custom one",
			customKV: map[string]string{
				"old|custom-1|chat": `{"providerAlias":"old","modelId":"custom-1"}`,
			},
			models:     []string{"old/custom-1", "old/discovered-1"},
			wantModels: []string{"new/custom-1", "new/discovered-1"},
		},
		{
			name: "old id inside another segment is not rewritten",
			customKV: map[string]string{
				"old|model-a|chat": `{"providerAlias":"old","modelId":"model-a"}`,
			},
			models:     []string{"other/old/model-a", "oldish/model-a", "prefix-old/model-a"},
			wantModels: []string{"other/old/model-a", "oldish/model-a", "prefix-old/model-a"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := openEphemeralSchemaDB(t)

			if _, err := repo.CreateProviderNode("old", "openai-compatible", "Test old",
				`{"prefix":"old","apiType":"openai-compatible","baseUrl":"https://example.test"}`); err != nil {
				t.Fatalf("setup node: %v", err)
			}
			for k, v := range tc.customKV {
				if _, err := repo.RawDB().Exec(
					`INSERT INTO kv (scope, key, value) VALUES ('customModels', ?, ?)`, k, v,
				); err != nil {
					t.Fatalf("setup kv %s: %v", k, err)
				}
			}
			modelsJSON, err := json.Marshal(tc.models)
			if err != nil {
				t.Fatalf("marshal models: %v", err)
			}
			if err := repo.CreateCombo("combo-1", "combo-1", "chat", string(modelsJSON), "fallback"); err != nil {
				t.Fatalf("setup combo: %v", err)
			}

			if _, err := repo.RenameProviderNode("old", "new"); err != nil {
				t.Fatalf("RenameProviderNode(old, new): %v", err)
			}

			combo, err := repo.GetComboById("combo-1")
			if err != nil {
				t.Fatalf("GetComboById: %v", err)
			}
			if combo == nil {
				t.Fatal("combo-1 missing after rename")
			}
			var got []string
			if err := json.Unmarshal([]byte(combo.Models), &got); err != nil {
				t.Fatalf("unmarshal combo models %q: %v", combo.Models, err)
			}
			if !slices.Equal(got, tc.wantModels) {
				t.Errorf("combo models after rename = %v, want %v", got, tc.wantModels)
			}
		})
	}
}
