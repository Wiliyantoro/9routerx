// 9RouterX — source port and modifications by https://github.com/yanstd888/
package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/yanstd888/9routerx/internal/models"
	"github.com/yanstd888/9routerx/internal/providers"
)

// ConnectionReader lists provider connections for the vendor-window anchor.
// *db.Repo satisfies it.
type ConnectionReader interface {
	GetProviderConnections(provider string, enabledOnly bool) ([]*models.ProviderConnection, error)
}

// providerWindowReset returns the nearest provider-reported quota reset for the
// model the request names, or the zero time when nothing usable is reported.
// Zero is the calendar fallback, so every failure path (no provider, read
// error, no quotas, malformed data, window already past) returns zero on
// purpose: a subscription window is an optimization, never a reason to lose
// the ceiling the operator configured.
func providerWindowReset(r *http.Request, conns ConnectionReader, now time.Time) time.Time {
	if conns == nil || r == nil {
		return time.Time{}
	}
	prefix, _, ok := strings.Cut(requestModelName(r), "/")
	if !ok || prefix == "" {
		return time.Time{}
	}
	provider := providers.ResolveAlias(prefix)
	list, err := conns.GetProviderConnections(provider, true)
	if err != nil {
		return time.Time{}
	}
	if len(list) == 0 {
		// A connection may still be stored under an alias spelling.
		all, err := conns.GetProviderConnections("", true)
		if err != nil {
			return time.Time{}
		}
		for _, c := range all {
			if c != nil && strings.EqualFold(providers.ResolveAlias(c.Provider), provider) {
				list = append(list, c)
			}
		}
	}
	var nearest time.Time
	for _, c := range list {
		if c == nil {
			continue
		}
		for _, reset := range connectionResets(c.Data) {
			if reset.After(now) && (nearest.IsZero() || reset.Before(nearest)) {
				nearest = reset
			}
		}
	}
	return nearest
}

// requestModelName reads the model from the body and hands the body back
// untouched for the handler.
func requestModelName(r *http.Request) string {
	body := readBodyForCost(r)
	if len(body) == 0 {
		return ""
	}
	var req struct {
		Model string `json:"model"`
	}
	if json.Unmarshal(body, &req) != nil {
		return ""
	}
	return req.Model
}

// connectionResets pulls every resetAt a connection's stored quota snapshot
// carries. The snapshot is written from QuotaWindow, whose ResetAt is RFC3339.
func connectionResets(data string) []time.Time {
	if data == "" {
		return nil
	}
	var payload struct {
		Quotas map[string]struct {
			ResetAt string `json:"resetAt"`
		} `json:"quotas"`
	}
	if json.Unmarshal([]byte(data), &payload) != nil {
		return nil
	}
	out := make([]time.Time, 0, len(payload.Quotas))
	for _, q := range payload.Quotas {
		if t, err := time.Parse(time.RFC3339, q.ResetAt); err == nil {
			out = append(out, t)
		}
	}
	return out
}
