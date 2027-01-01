// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import "testing"

func TestGetJailbreakDocReturnsCorruptValueError(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if _, err := repo.RawDB().Exec(
		`INSERT INTO kv (scope, key, value) VALUES (?, ?, ?)`,
		jailbreakScope, jailbreakDocKey, `{not json`,
	); err != nil {
		t.Fatalf("seed corrupt doc: %v", err)
	}

	if _, err := repo.GetJailbreakDoc(); err == nil {
		t.Fatal("corrupt jailbreak doc returned nil error")
	}
}
