package dashboard

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/vault"
)

func rotateBody(fill byte) string {
	key := base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{fill}, vault.KeySize))
	return `{"masterKey":"` + key + `"}`
}

func setupVaultRotateRouter(t *testing.T, fill byte) (*DashboardHandler, http.Handler) {
	t.Helper()
	repo, cleanup := setupTestDB(t)
	t.Cleanup(cleanup)
	if _, err := repo.RawDB().Exec(`CREATE TABLE IF NOT EXISTS webexecSessions (
		provider TEXT NOT NULL,
		accountID TEXT NOT NULL,
		sessionData TEXT NOT NULL,
		createdAt TEXT NOT NULL,
		lastValidated TEXT,
		PRIMARY KEY (provider, accountID)
	)`); err != nil {
		t.Fatalf("create webexecSessions: %v", err)
	}
	v := newTestVault(t, fill)
	repo.SetVault(v)
	h := NewDashboardHandler(repo)
	return h, setupTestRouterWith(repo, h)
}

func postRotate(t *testing.T, router http.Handler, fill byte) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/vault/rotate", strings.NewReader(rotateBody(fill)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// A partial rewrap must keep the previous key loaded (or a second rotation
// would discard rows still under it), report the partial status, and refuse a
// distinct rotation until the remaining rows are migrated.
func TestRotateVault_PartialRewrapKeepsPreviousKey(t *testing.T) {
	h, router := setupVaultRotateRouter(t, 1)
	seedVaultConnection(t, h.Repo, "conn-bad", `{}`)
	if _, err := h.Repo.RawDB().Exec(
		`UPDATE providerConnections SET secretWrappedDEK='not-base64!', secretCiphertext='x' WHERE id='conn-bad'`,
	); err != nil {
		t.Fatalf("seed malformed slot: %v", err)
	}

	code, out := postRotate(t, router, 2)
	if code != http.StatusOK {
		t.Fatalf("first rotate = %d %v", code, out)
	}
	if out["status"] != "partial" || out["keyActive"] != true || out["previousRetired"] != false {
		t.Fatalf("first rotate body = %v, want partial with the key active and previous retained", out)
	}
	if !h.Repo.Vault().HasPrevious() {
		t.Fatal("a partial rewrap retired the previous key")
	}

	code, out = postRotate(t, router, 3)
	if code != http.StatusConflict {
		t.Fatalf("second rotate = %d %v, want 409 while the previous key is needed", code, out)
	}

	// Once the bad row is gone, retrying the current key finishes the migration
	// and retires the previous key; a new rotation is then allowed.
	if _, err := h.Repo.RawDB().Exec(`DELETE FROM providerConnections WHERE id='conn-bad'`); err != nil {
		t.Fatalf("delete bad row: %v", err)
	}
	code, out = postRotate(t, router, 2)
	if code != http.StatusOK || out["previousRetired"] != true {
		t.Fatalf("cleanup rotate = %d %v, want the previous key retired", code, out)
	}
	code, out = postRotate(t, router, 3)
	if code != http.StatusOK {
		t.Fatalf("rotate after retirement = %d %v", code, out)
	}
}

// If the rewrap cannot even start, the response must say the new key is
// already active so the operator persists it instead of restarting with the
// old one.
func TestRotateVault_RewrapErrorReportsActiveKey(t *testing.T) {
	h, router := setupVaultRotateRouter(t, 1)
	if err := h.Repo.RawDB().Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/vault/rotate", strings.NewReader(rotateBody(2)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("rotate = %d %s, want 500", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "the new master key is active") {
		t.Fatalf("rotate error = %s, want it to state the new key is active", rec.Body.String())
	}
	if !h.Repo.Vault().HasPrevious() {
		t.Fatal("the rotated key was not installed before the rewrap error")
	}
}
