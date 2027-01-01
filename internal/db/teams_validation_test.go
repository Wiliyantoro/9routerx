// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"database/sql"
	"errors"
	"testing"
)

func TestSetApiKeyBillingTeamValidatesTeamAndKey(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	createTeamRow(t, repo, "alpha", "Alpha", 0, "")
	createTeamRow(t, repo, "beta", "Beta", 0, "")
	if err := repo.ArchiveTeam("beta"); err != nil {
		t.Fatalf("ArchiveTeam: %v", err)
	}
	if _, err := repo.RawDB().Exec(
		`INSERT INTO apiKeys (id, key, createdAt) VALUES ('key-1', 'sk-key-1', '2026-11-01T00:00:00Z')`,
	); err != nil {
		t.Fatalf("seed api key: %v", err)
	}

	if err := repo.SetApiKeyBillingTeam("key-1", "missing"); err == nil {
		t.Fatal("unknown team accepted")
	}
	if err := repo.SetApiKeyBillingTeam("key-1", "beta"); err == nil {
		t.Fatal("archived team accepted")
	}
	if err := repo.SetApiKeyBillingTeam("missing-key", "alpha"); !errors.Is(err, sql.ErrNoRows) {
		t.Fatalf("unknown key err = %v, want sql.ErrNoRows", err)
	}
	if got := repo.BillingTeamIDForKey("key-1"); got != "" {
		t.Fatalf("failed assignments changed the key: %q", got)
	}
	if n := teamCount(t, repo); n != 0 {
		t.Fatalf("failed assignments wrote %d history rows", n)
	}
}
