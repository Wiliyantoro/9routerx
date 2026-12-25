// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/resilience"
)

// TestHandleUpdateSettingsPushesAdmissionBounds pins the live update: a
// providerMaxConcurrency/providerMaxQueue write reaches the shared controller
// on the next request, without a restart.
func TestHandleUpdateSettingsPushesAdmissionBounds(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	ctrl := resilience.DefaultController()
	h := &DashboardHandler{Repo: repo, Resilience: ctrl}

	put := func(body string) int {
		req := httptest.NewRequest(http.MethodPatch, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.HandleUpdateSettings(rec, req)
		return rec.Code
	}

	if code := put(`{"providerMaxConcurrency": 9}`); code != http.StatusOK {
		t.Fatalf("PUT providerMaxConcurrency = %d, want 200", code)
	}
	if got := ctrl.SemaphoreOptions(); got.MaxConcurrency != 9 {
		t.Fatalf("MaxConcurrency = %d, want 9", got.MaxConcurrency)
	}
	if got := ctrl.SemaphoreOptions(); got.MaxQueueSize != resilience.DefaultMaxQueueSize {
		t.Fatalf("MaxQueueSize = %d, want the stored default %d", got.MaxQueueSize, resilience.DefaultMaxQueueSize)
	}

	if code := put(`{"providerMaxQueue": 44}`); code != http.StatusOK {
		t.Fatalf("PUT providerMaxQueue = %d, want 200", code)
	}
	if got := ctrl.SemaphoreOptions(); got.MaxConcurrency != 9 || got.MaxQueueSize != 44 {
		t.Fatalf("options = %+v, want MaxConcurrency 9 and MaxQueueSize 44", got)
	}
}
