package dashboard

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

// A failed probe parks the pool and marks it auto-deactivated; a later passing
// probe brings it back automatically, so a recovered proxy rejoins rotation.
// A pool disabled by hand is never re-enabled by a probe.
func TestProbeRecoveryReactivatesAutoDeactivatedPool(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS proxyPools (
		id TEXT PRIMARY KEY, isActive INTEGER DEFAULT 1, testStatus TEXT,
		data TEXT NOT NULL, createdAt TEXT NOT NULL, updatedAt TEXT NOT NULL
	);`); err != nil {
		t.Fatalf("create proxyPools: %v", err)
	}
	pool, err := repo.InsertProxyPool(db.ProxyPoolData{Name: "flaky", ProxyURL: "http://127.0.0.1:7890", Type: "http"})
	if err != nil {
		t.Fatalf("insert pool: %v", err)
	}
	id := pool["id"].(string)
	h := &DashboardHandler{Repo: repo}

	h.persistProbeOutcome(id, false, 0, "dial tcp: connection refused")
	got, err := repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("GetProxyPool: %v", err)
	}
	if got.IsActive || !got.AutoDeactivated || got.TestStatus != "failed" {
		t.Fatalf("after failed probe: active=%v auto=%v status=%q, want inactive+auto+failed", got.IsActive, got.AutoDeactivated, got.TestStatus)
	}

	h.persistProbeOutcome(id, true, 42, "")
	got, err = repo.GetProxyPool(id)
	if err != nil {
		t.Fatalf("GetProxyPool: %v", err)
	}
	if !got.IsActive || got.AutoDeactivated || got.TestStatus != "passed" {
		t.Fatalf("after passing probe: active=%v auto=%v status=%q, want reactivated+cleared+passed", got.IsActive, got.AutoDeactivated, got.TestStatus)
	}

	// Manual disable: no autoDeactivated marker, so a passing probe must not
	// re-enable it.
	if err := repo.UpdateProxyPool(id, map[string]any{"isActive": false}); err != nil {
		t.Fatalf("manual disable: %v", err)
	}
	h.persistProbeOutcome(id, true, 10, "")
	got, _ = repo.GetProxyPool(id)
	if got.IsActive {
		t.Fatal("a manually disabled pool was re-enabled by a passing probe")
	}

	// Manual re-enable clears a leftover auto marker.
	h.persistProbeOutcome(id, false, 0, "down")
	if err := repo.UpdateProxyPool(id, map[string]any{"isActive": true}); err != nil {
		t.Fatalf("manual enable: %v", err)
	}
	got, _ = repo.GetProxyPool(id)
	if !got.IsActive || got.AutoDeactivated {
		t.Fatalf("manual enable: active=%v auto=%v, want active without auto marker", got.IsActive, got.AutoDeactivated)
	}
}
