// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"errors"
	"net/http"
	"time"

	"github.com/yanstd888/9routerx/internal/log"
	"github.com/yanstd888/9routerx/internal/providers"
)

// parkRejectedOAuthAccount cools a connection down after the provider rejected
// its OAuth grant in a way only a re-login can fix (401, or a 400 naming a dead
// grant such as invalid_grant), so the next request skips the account instead
// of spending another refresh call on a grant no retry can revive. It reports
// whether the account was parked; a refresh that failed any other way is left
// to the caller, because a 5xx or a transport error is no evidence the
// credential is gone.
func (h *ChatHandler) parkRejectedOAuthAccount(connectionID string, refreshErr error) bool {
	if connectionID == "" || h.Repo == nil || !providers.IsRefreshGrantDead(refreshErr) {
		return false
	}
	status := http.StatusUnauthorized
	var oauthErr *providers.OAuthRefreshError
	if errors.As(refreshErr, &oauthErr) {
		status = oauthErr.Status
	}
	until, failures, err := h.Repo.RecordConnectionOAuthFailure(connectionID, status, refreshErr.Error())
	if err != nil {
		log.Warn("oauth", "park rejected account failed", "conn", connectionID, "error", err)
		return false
	}
	log.Warn("oauth", "oauth grant rejected, account parked",
		"conn", connectionID, "until", until.Format(time.RFC3339), "failures", failures)
	return true
}

// clearOAuthAccountPark releases the cooldown once the account refreshed
// again, so one rejection does not keep the next one out of rotation at the
// longer backoff.
func (h *ChatHandler) clearOAuthAccountPark(connectionID string) {
	if connectionID == "" || h.Repo == nil {
		return
	}
	if err := h.Repo.ClearConnectionOAuthLock(connectionID); err != nil {
		log.Warn("oauth", "clear account park failed", "conn", connectionID, "error", err)
	}
}
