// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"path/filepath"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/guardrails"
)

// newGuardrailCacheRepo builds a repo on the core schema: guardrail_policies
// lives there, and the shared chat fixture (dbtest.CreateTables) predates it.
func newGuardrailCacheRepo(t *testing.T) *db.Repo {
	t.Helper()
	path := filepath.Join(t.TempDir(), "data.sqlite")
	conn, err := db.OpenDatabase(path)
	if err != nil {
		t.Fatalf("OpenDatabase(%s): %v", path, err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := db.EnsureCoreSchema(conn); err != nil {
		t.Fatalf("EnsureCoreSchema: %v", err)
	}
	return db.NewRepo(conn)
}

// TestGuardrailEngineCacheDropsAnswerAfterPolicyWrite pins the invalidation
// contract: a policy created or deleted through the repo is seen by the very
// next request, without waiting out the cache TTL.
func TestGuardrailEngineCacheDropsAnswerAfterPolicyWrite(t *testing.T) {
	InvalidateGuardrailEngineCache()
	t.Cleanup(InvalidateGuardrailEngineCache)

	repo := newGuardrailCacheRepo(t)
	h := &ChatHandler{Repo: repo}

	if engine := h.resolveGuardrailEngine("key-1", "gpt-4o"); engine != nil {
		t.Fatalf("engine = %+v, want nil with no policy configured", engine)
	}

	p := &db.GuardrailPolicy{
		Scope:   string(guardrails.ScopeGlobal),
		Name:    "block-pii",
		Enabled: true,
		Config:  `{"detectors":["pii"],"action":"block"}`,
	}
	if err := repo.CreateGuardrailPolicy(p); err != nil {
		t.Fatalf("CreateGuardrailPolicy: %v", err)
	}
	if engine := h.resolveGuardrailEngine("key-1", "gpt-4o"); engine == nil {
		t.Fatal("engine = nil after a policy was created, want the cached answer dropped")
	}

	if err := repo.DeleteGuardrailPolicy(p.ID); err != nil {
		t.Fatalf("DeleteGuardrailPolicy: %v", err)
	}
	if engine := h.resolveGuardrailEngine("key-1", "gpt-4o"); engine != nil {
		t.Fatalf("engine = %+v after the policy was deleted, want nil", engine)
	}
}

// TestGuardrailEngineCacheServesWithoutRequeries pins that a resolved answer
// is reused: a row written around the repo (no generation bump) is not seen
// until the cache is dropped, which is what makes the common no-policy path
// free of the per-scope SELECTs.
func TestGuardrailEngineCacheServesWithoutRequeries(t *testing.T) {
	InvalidateGuardrailEngineCache()
	t.Cleanup(InvalidateGuardrailEngineCache)

	repo := newGuardrailCacheRepo(t)
	h := &ChatHandler{Repo: repo}

	if engine := h.resolveGuardrailEngine("key-2", "gpt-4o"); engine != nil {
		t.Fatalf("engine = %+v, want nil", engine)
	}
	// Bypass the repo write path: the generation stays put, so the cached nil
	// answer must keep being served.
	if _, err := repo.RawDB().Exec(`INSERT INTO guardrail_policies (id, tenant_id, scope, scope_id, name, enabled, config, created_at, updated_at)
		VALUES ('raw-policy', ?, 'global', '', 'raw', 1, '{"detectors":["pii"],"action":"block"}', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		db.DefaultGuardrailTenant); err != nil {
		t.Fatalf("insert raw policy: %v", err)
	}
	if engine := h.resolveGuardrailEngine("key-2", "gpt-4o"); engine != nil {
		t.Fatal("cached answer was not served: a raw insert must not be seen before invalidation")
	}
	InvalidateGuardrailEngineCache()
	if engine := h.resolveGuardrailEngine("key-2", "gpt-4o"); engine == nil {
		t.Fatal("engine = nil after invalidation, want the raw policy resolved")
	}
}

// A nil repo or handler must keep returning nil without touching the cache.
func TestGuardrailEngineCacheNilSafe(t *testing.T) {
	if engine := (*ChatHandler)(nil).resolveGuardrailEngine("k", "m"); engine != nil {
		t.Fatalf("nil handler engine = %+v, want nil", engine)
	}
	if engine := (&ChatHandler{}).resolveGuardrailEngine("k", "m"); engine != nil {
		t.Fatalf("nil repo engine = %+v, want nil", engine)
	}
}
