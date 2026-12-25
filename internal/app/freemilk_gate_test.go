package app

import (
	"path/filepath"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/providers/freemilk"
)

func openFreeMilkRepo(t *testing.T) *db.Repo {
	t.Helper()
	conn, err := db.OpenDatabase(filepath.Join(t.TempDir(), "freemilk.sqlite"))
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.EnsureCoreSchema(conn); err != nil {
		t.Fatalf("ensure core schema: %v", err)
	}
	return db.NewRepo(conn)
}

func resetFreeMilkGate(t *testing.T) {
	t.Helper()
	t.Cleanup(func() {
		freemilk.SetEnabledProvider(nil)
		freemilk.SetEnabled(false)
	})
}

func storedFreeMilk(t *testing.T, repo interface {
	GetSettingsRaw() (map[string]any, error)
}) (bool, bool) {
	t.Helper()
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		t.Fatalf("GetSettingsRaw: %v", err)
	}
	v, ok := raw["freemilkEnabled"].(bool)
	return v, ok
}

func TestFreeMilkGate_EnvSeedsOnlyOnceAndSettingsWin(t *testing.T) {
	resetFreeMilkGate(t)
	repo := openFreeMilkRepo(t)

	// Fresh install: no stored row, so the env value is the effective seed.
	if !resolveFreeMilkEnabled(repo, true) {
		t.Fatal("fresh install with FREEMILK_ENABLED=true must be enabled")
	}
	seedFreeMilkEnabled(repo, true)
	if v, ok := storedFreeMilk(t, repo); !ok || !v {
		t.Fatalf("seed = %v (present %v), want stored true", v, ok)
	}

	// The dashboard turns it off. Env must not win over the stored row.
	if err := repo.UpdateSettingsRaw(map[string]any{"freemilkEnabled": false}); err != nil {
		t.Fatalf("store false: %v", err)
	}
	if resolveFreeMilkEnabled(repo, true) {
		t.Fatal("stored false must beat FREEMILK_ENABLED=true")
	}

	// Simulate a restart: restore already ran, then the env seed runs again.
	// The #286 regression was a seed that overwrote the restored toggle.
	seedFreeMilkEnabled(repo, true)
	if resolveFreeMilkEnabled(repo, true) {
		t.Fatal("restart seed overwrote the dashboard toggle")
	}

	// Turning it back on persists and is visible without a restart.
	if err := repo.UpdateSettingsRaw(map[string]any{"freemilkEnabled": true}); err != nil {
		t.Fatalf("store true: %v", err)
	}
	if !resolveFreeMilkEnabled(repo, false) {
		t.Fatal("stored true must win even when env is false")
	}
}

func TestFreeMilkGate_WiresLazyProvider(t *testing.T) {
	resetFreeMilkGate(t)
	repo := openFreeMilkRepo(t)

	wireFreeMilkGate(repo, false)
	if freemilk.Enabled() {
		t.Fatal("gate must start disabled")
	}
	if err := repo.UpdateSettingsRaw(map[string]any{"freemilkEnabled": true}); err != nil {
		t.Fatalf("store true: %v", err)
	}
	if !freemilk.Enabled() {
		t.Fatal("gate must read the settings row on every check")
	}
}

func TestFreeMilkGate_NilRepoFallsBackToEnv(t *testing.T) {
	resetFreeMilkGate(t)
	if !resolveFreeMilkEnabled(nil, true) {
		t.Fatal("nil repo must fall back to env")
	}
	seedFreeMilkEnabled(nil, true) // must not panic
}
