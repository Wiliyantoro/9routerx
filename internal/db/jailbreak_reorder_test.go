// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"encoding/json"
	"testing"
)

func TestReorderJailbreakPresetsSkipsMissingID(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := repo.SaveJailbreakPreset(&JailbreakDoc{ID: "default", Name: "Default", Prompt: "keep me"}); err != nil {
		t.Fatalf("save default: %v", err)
	}

	if err := repo.ReorderJailbreakPresets([]string{"ghost"}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	doc, err := repo.GetJailbreakDoc()
	if err != nil {
		t.Fatalf("get default: %v", err)
	}
	if doc.Prompt != "keep me" {
		t.Fatalf("default prompt = %q, want keep me", doc.Prompt)
	}
}

func TestReorderJailbreakPresetsKeepsUpdatedAt(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := repo.SaveJailbreakPreset(&JailbreakDoc{ID: "p1", Name: "Preset", Prompt: "hello"}); err != nil {
		t.Fatalf("save preset: %v", err)
	}
	doc, err := repo.GetJailbreakPreset("p1")
	if err != nil || doc == nil {
		t.Fatalf("read preset: %v", err)
	}
	const oldStamp = "2020-01-01T00:00:00Z"
	doc.UpdatedAt = oldStamp
	raw, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`UPDATE kv SET value = ? WHERE scope = ? AND key = ?`,
		string(raw), jailbreakScope, jailbreakDocPrefix+"p1",
	); err != nil {
		t.Fatalf("backdate updatedAt: %v", err)
	}

	if err := repo.ReorderJailbreakPresets([]string{"p1"}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	doc, err = repo.GetJailbreakPreset("p1")
	if err != nil {
		t.Fatalf("read preset after reorder: %v", err)
	}
	if doc.Order != 1 {
		t.Fatalf("order = %d, want 1", doc.Order)
	}
	if doc.UpdatedAt != oldStamp {
		t.Fatalf("reorder bumped updatedAt to %q", doc.UpdatedAt)
	}
}
