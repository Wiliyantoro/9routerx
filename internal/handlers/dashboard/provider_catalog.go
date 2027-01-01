// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package dashboard

import (
	"net/http"

	"github.com/yanstd888/9routerx/internal/browserlogin"
	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy/executor"
)

// HandleGetProviderCatalog serves the provider registry the dashboard renders
// its catalog from, grouped by the section each provider belongs to.
//
// This is the single source of truth for provider display metadata. The
// dashboard used to ship a second copy of it in TypeScript, which meant a
// provider added to one and not the other either vanished from the UI or
// rendered as a bare id. Keeping it in Go also means the same metadata is
// available to any other consumer (the changelog, tooling) without a re-sync.
//
// The payload is the whole registry rather than the providers an operator has
// connected: the catalog is what the pickers and the "add provider" flow
// browse, and those need providers that have no connection yet.
func (h *DashboardHandler) HandleGetProviderCatalog(w http.ResponseWriter, r *http.Request) {
	byCategory := providers.GetCatalogByCategory()

	// Emit in the order the dashboard renders the sections, and include the
	// label and the member count per section so the client does not have to
	// derive either.
	//
	// catalogProvider carries the capabilities the dashboard would otherwise
	// hand-copy in TypeScript: modelsList is whether the backend can enumerate
	// this provider's models (canListConnectionModels), webLogin whether a
	// browser sign-in recipe exists (browserlogin.ConfigFor). Both are computed
	// per response, like OptInDisabled, so the registry literal stays
	// untouched.
	type catalogProvider struct {
		providers.ProviderMeta
		ModelsList bool `json:"modelsList"`
		WebLogin   bool `json:"webLogin"`
	}
	type section struct {
		Key       string            `json:"key"`
		Label     string            `json:"label"`
		Count     int               `json:"count"`
		Providers []catalogProvider `json:"providers"`
	}
	// claude-web is opt-in and unofficial: it stays in the catalog so the
	// operator can see the lane exists, flagged optInDisabled while the gate
	// is off — the dashboard badge and the executor's 403 gate carry the
	// refusal.
	claudeWebLive := executor.ClaudeWebEnabled()
	sections := make([]section, 0, len(providers.CategoryOrder))
	for _, cat := range providers.CategoryOrder {
		metas := byCategory[cat]
		catalog := make([]catalogProvider, len(metas))
		for i, meta := range metas {
			// meta is a copy: the cached slice is shared and read-only, so the
			// per-response flag is written to the copy, never to byCategory.
			if meta.ID == "claude-web" {
				meta.OptInDisabled = !claudeWebLive
			}
			catalog[i] = catalogProvider{
				ProviderMeta: meta,
				ModelsList:   canListConnectionModels(meta.ID),
				WebLogin:     browserlogin.HasWebLoginConfig(meta.ID),
			}
		}
		sections = append(sections, section{
			Key:       string(cat),
			Label:     providers.GetCategoryLabel(cat),
			Count:     len(catalog),
			Providers: catalog,
		})
	}

	// The no-auth set is served alongside the sections rather than folded into
	// one, because it answers a different question: "which providers work
	// without me creating a connection?" — not "what section does this belong
	// to?" A provider appears in both, deliberately.
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"sections":   sections,
		"noAuth":     providers.NoAuthProviders(),
		"kinds":      providers.ServiceKindLabels(),
		"categories": providers.CategoryOrder,
	})
}
