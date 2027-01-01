// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

func TestListJailbreakModelConfigsReturnsPresetQueryError(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := repo.SaveJailbreakPreset(&JailbreakDoc{ID: "p1", Prompt: "keep"}); err != nil {
		t.Fatalf("seed preset: %v", err)
	}
	if err := repo.SetJailbreakModelPreset("model-x", "p1", true); err != nil {
		t.Fatalf("seed model binding: %v", err)
	}

	if _, err := repo.RawDB().Exec(`ALTER TABLE kv RENAME TO kv_backup`); err != nil {
		t.Fatalf("rename kv: %v", err)
	}
	if _, err := repo.RawDB().Exec(`CREATE VIEW kv AS SELECT key, value FROM missing_table`); err != nil {
		t.Fatalf("create failing kv view: %v", err)
	}

	got, err := repo.ListJailbreakModelConfigs()
	if err == nil {
		t.Fatal("preset query error was swallowed")
	}
	if got != nil {
		t.Fatalf("partial result returned on error: %v", got)
	}

	var count int
	if err := repo.RawDB().QueryRow(
		`SELECT COUNT(*) FROM kv_backup WHERE scope = ? AND key = ?`,
		jailbreakScope, jailbreakModelPrefix+"model-x",
	).Scan(&count); err != nil {
		t.Fatalf("check preserved binding: %v", err)
	}
	if count != 1 {
		t.Fatalf("model binding rows = %d, want 1 (a failed preset read must not delete bindings)", count)
	}
}
