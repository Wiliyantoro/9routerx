// 9RouterX — source port and modifications by https://github.com/yanstd888/
package dashboard

import (
	"net/http"
	"strconv"
	"time"

	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/tune"
)

// tuneDays bounds the history the advisor replays: it reads prompt growth per
// stream, so a longer window is a bigger scan for diminishing returns.
const (
	tuneDefaultDays = 30
	tuneMaxDays     = 90
)

// HandleTuneAdvice serves GET /api/tune: the compaction window advised per
// model from this router's own usage history. Read-only by construction — it
// reads usageHistory and returns advice; it never writes config or settings.
func (h *DashboardHandler) HandleTuneAdvice(w http.ResponseWriter, r *http.Request) {
	days := tuneDefaultDays
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > tuneMaxDays {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "days must be an integer from 1 to 90")
			return
		}
		days = n
	}
	now := time.Now().UTC()
	rows, err := h.Repo.GetUsageHistoryBetween(now.AddDate(0, 0, -days).Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "usage history: read failed")
		return
	}
	models := tune.Advise(rows, tune.DefaultOpts())
	if models == nil {
		models = []tune.Compaction{}
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"days":   days,
		"models": models,
	})
}
