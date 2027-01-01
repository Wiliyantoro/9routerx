// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/vault"
)

// Rotating a nested secret must win over the value already sealed in the slot.
func TestVaultNestedRotationOverwritesSealedValue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "data.sqlite")
	database, cleanup := setupTestDBAt(t, path)
	defer cleanup()

	v, err := vault.New([]byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatalf("build vault: %v", err)
	}
	repo := NewRepo(database)
	repo.SetVault(v)

	const connID = "conn-nested-rotation"
	now := time.Now().UTC().Format(time.RFC3339)
	if _, err := repo.RawDB().Exec(
		`INSERT INTO providerConnections
		 (id, provider, authType, name, priority, isActive, data, createdAt, updatedAt)
		 VALUES (?, 'openai', 'apikey', 'test', 1, 1, ?, ?, ?)`,
		connID, `{"providerSpecificData":{"usageCookie":"cookie-old","otherConfig":"visible"}}`, now, now,
	); err != nil {
		t.Fatalf("insert connection: %v", err)
	}
	if _, err := repo.MigratePlaintextCredentials(context.Background(), path); err != nil {
		t.Fatalf("initial migration: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`UPDATE providerConnections SET data = ? WHERE id = ?`,
		`{"providerSpecificData":{"usageCookie":"cookie-new","otherConfig":"visible"}}`, connID,
	); err != nil {
		t.Fatalf("rotate nested secret: %v", err)
	}
	if _, err := repo.MigratePlaintextCredentials(context.Background(), ""); err != nil {
		t.Fatalf("rotation migration: %v", err)
	}

	conn, err := repo.GetProviderConnectionByID(connID)
	if err != nil {
		t.Fatalf("get connection: %v", err)
	}
	fields, ok := decodeObject(conn.Data)
	if !ok {
		t.Fatalf("hydrated data is not a JSON object: %s", conn.Data)
	}
	psd, ok := fields["providerSpecificData"].(map[string]any)
	if !ok {
		t.Fatalf("missing providerSpecificData: %s", conn.Data)
	}
	if got, _ := psd["usageCookie"].(string); got != "cookie-new" {
		t.Fatalf("usageCookie = %q, want cookie-new", got)
	}
}
