// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/schedule"
)

// A settings read failure must refuse the write: merging against an empty map
// would keep only the payload half and silently delete the stored halves the
// payload did not mention.
func TestMergeAutoPingSchedulesReadErrorRefusesWrite(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()

	key := schedule.SettingsKey("claude")
	if err := repo.UpdateSettingsRaw(map[string]any{
		key: map[string]any{
			"connections": map[string]any{"conn-a": true},
			"schedules": map[string]any{
				"conn-a": map[string]any{
					"enabled": true, "anchor": "09:30", "timezone": "UTC",
					"windowHours": 5.0, "slotsPerDay": 3.0,
				},
			},
		},
	}); err != nil {
		t.Fatalf("seed settings: %v", err)
	}

	var seq int
	var name, path string
	if err := repo.RawDB().QueryRow(`PRAGMA database_list`).Scan(&seq, &name, &path); err != nil {
		t.Fatalf("read database path: %v", err)
	}

	h := &DashboardHandler{Repo: repo}
	payload := map[string]any{"connections": map[string]any{"conn-b": true}}
	updates := map[string]any{key: payload}

	if err := repo.RawDB().Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	err := h.mergeAutoPingSchedules(updates)
	if err == nil {
		t.Fatal("mergeAutoPingSchedules returned nil on a settings read failure")
	}
	if !strings.Contains(err.Error(), "read settings") {
		t.Errorf("error = %q, want it to mention the read failure", err)
	}
	if !reflect.DeepEqual(updates[key], payload) {
		t.Errorf("updates[%q] = %v, want the untouched payload %v", key, updates[key], payload)
	}

	// The stored configuration must still be the seeded one.
	reopened, err := db.OpenDatabase(path)
	if err != nil {
		t.Fatalf("reopen db: %v", err)
	}
	defer reopened.Close()
	stored, err := db.NewRepo(reopened).GetSettingsRaw()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	cfg := schedule.ParseConfig(stored[key])
	if !cfg.Connections["conn-a"] {
		t.Error("stored connections[conn-a] was lost")
	}
	if sched := cfg.Schedules["conn-a"]; sched == nil || sched.Anchor != "09:30" {
		t.Errorf("stored schedule for conn-a = %+v, want it untouched", sched)
	}
	if _, present := cfg.Connections["conn-b"]; present {
		t.Error("stored configuration contains the refused payload")
	}
}

// The route must fail the request before writing when the stored auto-ping
// configuration cannot be read.
func TestUpdateSettingsAutoPingReadErrorIsRefused(t *testing.T) {
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	router := setupTestRouter(repo)

	if err := repo.UpdateSettingsRaw(map[string]any{
		schedule.SettingsKey("claude"): map[string]any{
			"connections": map[string]any{"conn-a": true},
			"schedules": map[string]any{
				"conn-a": map[string]any{
					"enabled": true, "anchor": "09:30", "timezone": "UTC",
					"windowHours": 5.0, "slotsPerDay": 3.0,
				},
			},
		},
	}); err != nil {
		t.Fatalf("seed settings: %v", err)
	}
	if err := repo.RawDB().Close(); err != nil {
		t.Fatalf("close db: %v", err)
	}

	req := httptest.NewRequest(http.MethodPut, "/api/settings",
		strings.NewReader(`{"claudeAutoPing":{"connections":{"conn-b":true}}}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code == http.StatusOK {
		t.Fatalf("PUT /api/settings succeeded despite the settings read failure: %s", rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "read settings") {
		t.Errorf("body = %q, want it to report the read failure", rec.Body.String())
	}
}
