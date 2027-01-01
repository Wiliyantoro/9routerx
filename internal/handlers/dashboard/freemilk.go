// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"io"
	"net/http"

	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/providers/freemilk"
)

// HandleToggleFreeMilk handles PUT /api/settings/freemilk-toggle.
//
// The settings row is the source of truth; FREEMILK_ENABLED only seeds it on
// first start. Writing the row and refreshing the static fallback in the same
// request makes the new value effective immediately, without a restart.
func (h *DashboardHandler) HandleToggleFreeMilk(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()

	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.Enabled == nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "enabled must be a boolean")
		return
	}
	if err := h.Repo.UpdateSettingsRaw(map[string]any{"freemilkEnabled": *req.Enabled}); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	freemilk.SetEnabled(*req.Enabled)
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{"enabled": freemilk.Enabled()})
}
