// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/providers"
)

// HandleGetProviderOverrides handles GET /api/providers/{id}/overrides.
//
// The response carries the operator's own headers plus what the registry
// already sends, so the UI can pre-fill exactly what goes on the wire instead
// of asking the operator to guess. Upstream builds the same pair from
// PROVIDERS[canonical].headers (v0.5.95,
// src/app/api/providers/[id]/overrides/route.js).
func (h *DashboardHandler) HandleGetProviderOverrides(w http.ResponseWriter, r *http.Request) {
	provider := overrideProviderParam(r)
	if provider == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing provider id")
		return
	}
	canonical := providers.ResolveAlias(provider)

	override, err := h.Repo.GetProviderOverride(canonical)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	headers := map[string]string{}
	seatBudgetMs := 0
	if override != nil {
		headers = override.Headers
		seatBudgetMs = override.SeatBudgetMs
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":       canonical,
		"headers":        headers,
		"seatBudgetMs":   seatBudgetMs,
		"builtinHeaders": builtinProviderHeaders(canonical),
		"blockedHeaders": blockedOverrideHeaderNames(),
	})
}

// HandleSaveProviderOverrides handles PUT /api/providers/{id}/overrides with
// body { headers: {name: value}, seatBudgetMs?: number }. Each field is optional
// and patched on its own: omitting one keeps the stored value, sending headers
// {} clears the headers only, sending seatBudgetMs 0 clears the budget only, and
// an empty body {} clears the whole override (the documented clear, which is why
// there is no DELETE route: the payload already says "nothing").
func (h *DashboardHandler) HandleSaveProviderOverrides(w http.ResponseWriter, r *http.Request) {
	provider := overrideProviderParam(r)
	if provider == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "missing provider id")
		return
	}
	canonical := providers.ResolveAlias(provider)

	body, err := io.ReadAll(io.LimitReader(r.Body, 64*1024))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()

	var payload struct {
		Headers      map[string]string `json:"headers"`
		SeatBudgetMs *int              `json:"seatBudgetMs"`
	}
	// A malformed body is a clear error, not a silent clear: an operator who
	// typed a payload and got back "saved" with nothing applied would not find
	// out until a request went out wrong.
	if err := json.Unmarshal(body, &payload); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
		return
	}

	if payload.Headers == nil && payload.SeatBudgetMs == nil {
		// Empty payload: the documented clear.
		if err := h.Repo.SetProviderOverride(canonical, nil); err != nil {
			handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
			return
		}
		handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
			"provider":     canonical,
			"headers":      map[string]string{},
			"seatBudgetMs": 0,
		})
		return
	}

	// Start from what is stored so an omitted field keeps its value: saving the
	// headers form must not wipe a seat budget the operator set elsewhere.
	existing, err := h.Repo.GetProviderOverride(canonical)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	headers := map[string]string{}
	seatBudgetMs := 0
	if existing != nil {
		headers = existing.Headers
		seatBudgetMs = existing.SeatBudgetMs
	}
	if payload.Headers != nil {
		normalized, nerr := db.NormalizeProviderOverrides(payload.Headers)
		if nerr != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, nerr.Error())
			return
		}
		headers = map[string]string{}
		if normalized != nil && normalized.Headers != nil {
			headers = normalized.Headers
		}
	}
	if payload.SeatBudgetMs != nil {
		if *payload.SeatBudgetMs < 0 {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "seatBudgetMs must be zero or greater")
			return
		}
		seatBudgetMs = *payload.SeatBudgetMs
	}
	var override *db.ProviderOverrides
	if len(headers) > 0 || seatBudgetMs > 0 {
		override = &db.ProviderOverrides{Headers: headers, SeatBudgetMs: seatBudgetMs}
	}
	if err := h.Repo.SetProviderOverride(canonical, override); err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	saved := map[string]string{}
	if override != nil {
		saved = override.Headers
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"provider":     canonical,
		"headers":      saved,
		"seatBudgetMs": seatBudgetMs,
	})
}

// overrideProviderParam reads and unescapes the {id} path segment. An
// OpenAI-compatible node id contains slashes and colons, so the raw segment
// arrives percent-encoded from the dashboard.
func overrideProviderParam(r *http.Request) string {
	raw := getURLParam(r, "id")
	if unescaped, err := url.PathUnescape(raw); err == nil && unescaped != "" {
		return strings.TrimSpace(unescaped)
	}
	return strings.TrimSpace(raw)
}

// builtinProviderHeaders returns the registry headers one provider sends, so
// the UI's baseline is the registry rather than a second copy of it.
func builtinProviderHeaders(canonical string) map[string]string {
	cfg, ok := providers.KnownProviders[providers.ResolveAlias(canonical)]
	if !ok {
		return map[string]string{}
	}
	out := make(map[string]string, len(cfg.StaticHeaders))
	for k, v := range cfg.StaticHeaders {
		out[k] = v
	}
	return out
}

// blockedOverrideHeaderNames lists the headers an override may never carry, so
// the UI can disable those fields and say why instead of answering 400.
func blockedOverrideHeaderNames() []string {
	return []string{
		"authorization", "connection", "content-length", "content-type",
		"cookie", "host", "transfer-encoding",
	}
}
