package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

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

func TestFreeMilkGate_SeedDoesNotOverwriteConcurrentWrite(t *testing.T) {
	resetFreeMilkGate(t)
	path := filepath.Join(t.TempDir(), "freemilk.sqlite")
	database, err := db.OpenDatabase(path)
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.EnsureCoreSchema(database); err != nil {
		t.Fatalf("ensure core schema: %v", err)
	}
	repo := db.NewRepo(database)

	// A second handle stands in for a concurrent dashboard save.
	other, err := db.OpenDatabase(path)
	if err != nil {
		t.Fatalf("open other handle: %v", err)
	}
	t.Cleanup(func() { _ = other.Close() })
	ctx := context.Background()
	conn, err := other.Conn(ctx)
	if err != nil {
		t.Fatalf("Conn: %v", err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		t.Fatalf("BEGIN IMMEDIATE: %v", err)
	}
	if _, err := conn.ExecContext(ctx, `INSERT INTO settings (id, data) VALUES (1, '{"freemilkEnabled":true}') ON CONFLICT(id) DO UPDATE SET data = excluded.data`); err != nil {
		t.Fatalf("concurrent dashboard write: %v", err)
	}

	read := make(chan struct{})
	release := make(chan struct{})
	freemilkSeedRead = func() {
		close(read)
		<-release
	}
	t.Cleanup(func() { freemilkSeedRead = func() {} })

	done := make(chan struct{})
	go func() {
		seedFreeMilkEnabled(repo, false)
		close(done)
	}()

	// Wait until the seed has read the pre-commit settings, then commit the
	// concurrent write. No fixed sleep: the overlap is explicit.
	<-read
	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		t.Fatalf("commit dashboard write: %v", err)
	}
	close(release)
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("seedFreeMilkEnabled did not finish")
	}

	v, ok := storedFreeMilk(t, repo)
	if !ok || !v {
		t.Fatalf("stored freemilkEnabled = %v (present %v), want true", v, ok)
	}
}
