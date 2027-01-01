// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/handlers/shared"
)

// TestHandleRollbackSettingsKey_RefreshesTokenSaver pins that a history
// rollback republishes the restored token-saver policy, not just the DB value:
// a rollback from extreme back to standard must leave the live config at
// standard so chat stops dispatching under extreme.
func TestHandleRollbackSettingsKey_RefreshesTokenSaver(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	ts := shared.NewTokenSaverConfig(true, false, false)
	h := NewDashboardHandler(repo, ts)
	router := setupTestRouterWith(repo, h)

	set := func(v string) {
		t.Helper()
		if err := repo.UpdateSettingsRaw(map[string]any{"rtkIntensity": v}); err != nil {
			t.Fatalf("set rtkIntensity=%s: %v", v, err)
		}
		h.refreshTokenSaver()
		if got := ts.RTKIntensity(); got != v {
			t.Fatalf("live intensity after setting %s = %q", v, got)
		}
	}
	set("standard")
	set("extreme")

	entries, err := repo.GetSettingsHistory("rtkIntensity", 10)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("no history entries for rtkIntensity")
	}
	// The newest entry recorded the write to extreme; rolling it back restores
	// standard.
	entryID := entries[0].ID

	req := httptest.NewRequest(http.MethodPost, "/api/settings/history/"+strconv.FormatInt(entryID, 10)+"/rollback", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("rollback status = %d: %s", rec.Code, rec.Body.String())
	}
	if got := ts.RTKIntensity(); got != "standard" {
		t.Fatalf("live intensity after rollback = %q, want standard", got)
	}
}

// TestHandleRollbackSettingsKey_ErrorBranches pins the handler's status
// mapping: a malformed id, a missing row, a row whose stored value is not
// JSON, and a credential row each get their own client-facing error, and a
// credential's value never appears in the reply.
func TestHandleRollbackSettingsKey_ErrorBranches(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouterWith(repo, NewDashboardHandler(repo))

	insert := func(t *testing.T, key, oldValue, oldValueFull string) int64 {
		t.Helper()
		res, err := repo.RawDB().Exec(
			`INSERT INTO settingsHistory (key, oldValue, oldValueFull, newValue, source, at)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			key, oldValue, oldValueFull, "", "test", "2026-01-01T00:00:00Z",
		)
		if err != nil {
			t.Fatalf("insert history: %v", err)
		}
		id, err := res.LastInsertId()
		if err != nil {
			t.Fatalf("history id: %v", err)
		}
		return id
	}

	notRestorable := insert(t, "rtkIntensity", "not-json", "")
	credential := insert(t, "totp", `"123456"`, `"123456"`)

	cases := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
		secret     string
	}{
		{name: "invalid id", path: "/api/settings/history/not-a-number/rollback", wantStatus: http.StatusBadRequest, wantBody: "invalid history id"},
		{name: "missing row", path: "/api/settings/history/999999/rollback", wantStatus: http.StatusNotFound, wantBody: "history entry not found"},
		{name: "not restorable", path: "/api/settings/history/" + strconv.FormatInt(notRestorable, 10) + "/rollback", wantStatus: http.StatusBadRequest, wantBody: "history entry is not restorable"},
		{name: "credential", path: "/api/settings/history/" + strconv.FormatInt(credential, 10) + "/rollback", wantStatus: http.StatusBadRequest, wantBody: "must be rotated in the panel", secret: "123456"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if !strings.Contains(rec.Body.String(), tc.wantBody) {
				t.Errorf("body = %q, want it to contain %q", rec.Body.String(), tc.wantBody)
			}
			if tc.secret != "" && strings.Contains(rec.Body.String(), tc.secret) {
				t.Errorf("body leaked the credential: %q", rec.Body.String())
			}
		})
	}
}

// TestSettingsHistoryErrorsAreRedacted pins that a storage failure is logged
// with its detail but returned to the client as a generic 500.
func TestSettingsHistoryErrorsAreRedacted(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	router := setupTestRouterWith(repo, NewDashboardHandler(repo))
	if err := repo.RawDB().Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	cases := []struct {
		name   string
		method string
		path   string
	}{
		{name: "list", method: http.MethodGet, path: "/api/settings/history"},
		{name: "rollback", method: http.MethodPost, path: "/api/settings/history/1/rollback"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "database is closed") {
				t.Errorf("body leaked the storage error: %q", rec.Body.String())
			}
		})
	}
}
