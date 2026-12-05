// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"testing"
)

// TestUpdateComboIfVersion_CAS pins the B8/F-R2 fix: the optimistic lock must be
// a true compare-and-swap at the SQL layer, not an advisory read-then-write.
func TestUpdateComboIfVersion_CAS(t *testing.T) {
	conn, cleanup := setupTestDB(t)
	defer cleanup()
	repo := NewRepo(conn)

	if err := repo.CreateCombo("combo-cas", "orig", "chat", `["openai/gpt-4o"]`, "fallback"); err != nil {
		t.Fatalf("seed combo: %v", err)
	}
	existing, err := repo.GetComboById("combo-cas")
	if err != nil || existing == nil {
		t.Fatalf("GetComboById: %v (nil=%v)", err, existing == nil)
	}
	version := existing.UpdatedAt

	// First editor wins: version matches, the update applies.
	updated, err := repo.UpdateComboIfVersion(context.Background(), "combo-cas", version, "editor1", "chat", `["openai/gpt-4o"]`, "fallback")
	if err != nil {
		t.Fatalf("matching version update: %v", err)
	}
	if !updated {
		t.Fatal("matching version: RowsAffected = 0, want 1")
	}

	// Second editor arrives with the STALE version the first one already
	// consumed: must be refused (RowsAffected = 0), not silently overwrite.
	stale, err := repo.UpdateComboIfVersion(context.Background(), "combo-cas", version, "editor2", "chat", `["openai/gpt-4o"]`, "fallback")
	if err != nil {
		t.Fatalf("stale version update: %v", err)
	}
	if stale {
		t.Fatal("stale version: RowsAffected = 1, want 0 (lost update)")
	}

	// The row still carries editor1's name, proving editor2 did not overwrite.
	row, err := repo.GetComboById("combo-cas")
	if err != nil || row == nil {
		t.Fatalf("reload: %v", err)
	}
	if row.Name != "editor1" {
		t.Fatalf("row name = %q, want editor1 (stale editor2 must not overwrite)", row.Name)
	}
}

// TestUpdateComboIfVersion_AbsentVersionIsOff pins the A11 default-OFF contract:
// an absent expected version (empty string) means the caller did not opt into
// optimistic locking, so the edit saves directly — the historical behaviour.
func TestUpdateComboIfVersion_AbsentVersionIsOff(t *testing.T) {
	conn, cleanup := setupTestDB(t)
	defer cleanup()
	repo := NewRepo(conn)

	if err := repo.CreateCombo("combo-off", "orig", "chat", `["openai/gpt-4o"]`, "fallback"); err != nil {
		t.Fatalf("seed combo: %v", err)
	}

	updated, err := repo.UpdateComboIfVersion(context.Background(), "combo-off", "", "newname", "chat", `["openai/gpt-4o"]`, "fallback")
	if err != nil {
		t.Fatalf("absent version update: %v", err)
	}
	if !updated {
		t.Fatal("absent version: RowsAffected = 0, want 1 (optimistic lock off)")
	}
	row, err := repo.GetComboById("combo-off")
	if err != nil || row == nil {
		t.Fatalf("reload: %v", err)
	}
	if row.Name != "newname" {
		t.Fatalf("row name = %q, want newname", row.Name)
	}
}
