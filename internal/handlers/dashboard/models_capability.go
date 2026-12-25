// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"strings"

	"github.com/yanstd888/9routerx/internal/providers"
)

// canListConnectionModels reports whether writeConnectionModels has a
// catalogue path for provider: a live models URL, one of its bespoke branches,
// or an OpenAI/Anthropic-compatible node.
//
// It exists so the dashboard's "Check Latest Models" / "Sync Models" buttons
// and the sync handler read ONE answer, derived on the backend, instead of a
// hand-copied list in TypeScript that drifts from the branches below. Keep it
// in step with writeConnectionModels: a provider it calls listable must not
// answer 400 there, and one it calls unlistable must not have a catalogue.
func canListConnectionModels(provider string) bool {
	if providers.ModelsListURL(provider) != "" {
		return true
	}
	switch provider {
	case "devin-desktop", "antigravity", "gemini-cli", "qoder", "qoder-cn", "qoder-team", "zed", "ghe-copilot":
		return true
	}
	if isClineFamily(provider) || isGitHubProvider(provider) || isCodebuddyFamily(provider) || isWorkbuddyFamily(provider) {
		return true
	}
	return strings.HasPrefix(provider, providers.CustomOpenAIPrefix) ||
		strings.HasPrefix(provider, providers.CustomAnthropicPrefix)
}
