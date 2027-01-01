package db

import "testing"

// A pool whose last probe failed is not a rotation candidate: the healthy
// pools take over instead of rotating traffic onto a dead member.
func TestActivePoolIDsSkipsFailedPools(t *testing.T) {
	r := openEphemeralSchemaDB(t)
	if _, err := r.db.Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	)`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	insert := func(id, status string) {
		t.Helper()
		data := `{"name":"` + id + `","proxyUrl":"http://127.0.0.1:7999","type":"http"}`
		if _, err := r.db.Exec(`INSERT INTO proxyPools (id, isActive, testStatus, data, createdAt, updatedAt) VALUES (?, 1, ?, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
			id, status, data); err != nil {
			t.Fatalf("insert %s: %v", id, err)
		}
	}
	insert("pool-good", "passed")
	insert("pool-bad", "failed")
	insert("pool-unknown", "")

	ids := r.ActivePoolIDs()
	seen := map[string]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if seen["pool-bad"] {
		t.Fatalf("ActivePoolIDs returned the failed pool: %v", ids)
	}
	if !seen["pool-good"] || !seen["pool-unknown"] {
		t.Fatalf("ActivePoolIDs = %v, want pool-good and pool-unknown", ids)
	}
	// A single pinned look-up still reports the status so callers can tell.
	pool, err := r.GetProxyPool("pool-bad")
	if err != nil {
		t.Fatalf("GetProxyPool: %v", err)
	}
	if pool.TestStatus != "failed" {
		t.Fatalf("TestStatus = %q, want failed", pool.TestStatus)
	}
}
