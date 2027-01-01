// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/handlerutil"
)

// statuslineRow is one per-provider or per-model line a statusline consumer
// renders. Counts are today's; cost is the ledger's running estimate.
type statuslineRow struct {
	Provider         string  `json:"provider"`
	Model            string  `json:"model,omitempty"`
	Requests         int     `json:"requests"`
	Errors           int     `json:"errors"`
	PromptTokens     int     `json:"promptTokens"`
	CompletionTokens int     `json:"completionTokens"`
	Cost             float64 `json:"cost"`
}

// statuslinePayload is the whole GET /api/statusline body: today's totals plus
// the per-provider and per-model breakdowns a statusline renders.
type statuslinePayload struct {
	GeneratedAt string          `json:"generatedAt"`
	Totals      statuslineRow   `json:"totals"`
	ByProvider  []statuslineRow `json:"byProvider"`
	ByModel     []statuslineRow `json:"byModel"`
}

// HandleGetStatusline serves GET /api/statusline (B5): a compact JSON of today's
// usage per provider/model/cost for statusline integrations such as Claude Code
// or OpenCode.
//
// Default OFF via the statuslineEnabled setting: an operator who never turned it
// on gets a 404, so the route is effectively absent. When on it sits inside the
// RequireDashboardSessionAuth group, so it is never publicly reachable — a
// statusline on the same host authenticates with the local CLI token or session
// the dashboard already uses. It reads only today's usageHistory; it never
// touches a live provider, so it is cheap enough to poll every few seconds.
func (h *DashboardHandler) HandleGetStatusline(w http.ResponseWriter, r *http.Request) {
	settings, err := h.Repo.GetSettings()
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if settings == nil || !settings.StatuslineEnabled {
		handlerutil.WriteJSONError(w, http.StatusNotFound, "not found")
		return
	}

	now := time.Now()
	// Local midnight, so "today" follows the operator's clock rather than UTC —
	// a statusline reading at 23:xx should show the day it is still in.
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UTC().Format(time.RFC3339)

	providerRows, err := h.Repo.GetUsageGroupByProviderSince(since)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	modelRows, err := h.Repo.GetUsageGroupByModelSince(since)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	toRow := func(row db.UsageGroupRow) statuslineRow {
		return statuslineRow{
			Provider:         row.Provider,
			Model:            row.Model,
			Requests:         row.Requests,
			Errors:           row.Errors,
			PromptTokens:     row.PromptTokens,
			CompletionTokens: row.CompletionTokens,
			Cost:             row.Cost,
		}
	}

	byProvider := make([]statuslineRow, 0, len(providerRows))
	var totals statuslineRow
	for _, row := range providerRows {
		byProvider = append(byProvider, toRow(row))
		totals.Requests += row.Requests
		totals.Errors += row.Errors
		totals.PromptTokens += row.PromptTokens
		totals.CompletionTokens += row.CompletionTokens
		totals.Cost += row.Cost
	}
	byModel := make([]statuslineRow, 0, len(modelRows))
	for _, row := range modelRows {
		byModel = append(byModel, toRow(row))
	}

	handlerutil.WriteJSON(w, http.StatusOK, statuslinePayload{
		GeneratedAt: now.UTC().Format(time.RFC3339),
		Totals:      totals,
		ByProvider:  byProvider,
		ByModel:     byModel,
	})
}
