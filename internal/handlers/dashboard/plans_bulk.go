// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"database/sql"
	json "encoding/json/v2"
	"errors"
	"net/http"

	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/keikey"
)

// HandleApplyPlanToKeys applies one plan to many API keys in a single
// transaction: every key changes or none does. The response reports the
// applied count; a failure names the key that rolled the batch back.
func (h *DashboardHandler) HandleApplyPlanToKeys(w http.ResponseWriter, r *http.Request) {
	planID := r.PathValue("id")
	if planID == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing plan id")
		return
	}
	var body struct {
		KeyIDs []string `json:"keyIds"`
	}
	if err := json.UnmarshalRead(r.Body, &body); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	defer func() { _ = r.Body.Close() }()
	applied, err := h.Repo.SetApiKeyPlanBulk(r.Context(), body.KeyIDs, planID)
	if errors.Is(err, sql.ErrNoRows) {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "plan not found")
		return
	}
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// A reassignment is an authorization change, not a latency trade-off: the
	// cached row still carries the old planId, and RequireApiKey re-arms the
	// TTL on every request, so it would never age out under traffic. Drop each
	// applied key now, as the single-key policy update does.
	for _, keyID := range body.KeyIDs {
		keikey.DefaultAuthCache().InvalidateByID(keyID)
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"applied": applied,
		"planId":  planID,
	})
}
