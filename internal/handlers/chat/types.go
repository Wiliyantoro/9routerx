// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"net/http"
	"sync"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/freeresilience"
	"github.com/yanstd888/9routerx/internal/handlers/shared"
	"github.com/yanstd888/9routerx/internal/middleware"
	"github.com/yanstd888/9routerx/internal/models"
	"github.com/yanstd888/9routerx/internal/promptcache"
	"github.com/yanstd888/9routerx/internal/proxy"
	"github.com/yanstd888/9routerx/internal/resilience"
	"github.com/yanstd888/9routerx/internal/semanticcache"
)

type comboStickyState struct {
	Index               int
	ConsecutiveUseCount int
	// ServingIndex is the model index currently owning the turn. Mid-turn
	// requests reuse it so a tool-use sequence stays on the same provider,
	// even after Index has advanced for the next turn.
	ServingIndex int
	// LastUsed is when the sticky pin last served a turn. It backs the TTL
	// mode: an expired pin is rotated instead of being held by count.
	LastUsed time.Time
}

// smartStickyEntry is one session's pinned model in the smart strategy.
type smartStickyEntry struct {
	Model    string
	LastUsed time.Time
}

// ChatHandler handles /v1/chat/completions (OpenAI) and /v1/messages (Claude) endpoints.
type ChatHandler struct {
	Repo       *db.Repo
	Client     *http.Client
	TokenSaver *shared.TokenSaverConfig
	// RateLimiter is the process-wide limiter the request path charges against.
	// The handler holds it so the metering path can reconcile a TPM
	// reservation once the real usage is known: the estimate is taken
	// pre-dispatch, but only the response knows what the turn actually cost.
	RateLimiter   *middleware.RateLimiter
	SemanticCache *semanticcache.Cache
	// PromptCache is the byte-bounded exact-prompt cache. Distinct from
	// SemanticCache: this one keys on an identical request body and stores the
	// response verbatim, which is what makes its footprint predictable enough
	// to bound in bytes.
	PromptCache *promptcache.Cache
	// Resilience is the provider-level admission control: one breaker per
	// provider plus one semaphore per provider:account:proxy. In-memory and
	// process-local — the persisted per-connection model locks stay the
	// per-account layer, this one is per-provider and fast.
	Resilience *resilience.Controller
	// FreeResilience is the free-tier resilience suite: the free-provider
	// fallback chain (B.1), the regime-aware cooldown state (B.2) and the
	// health score the chain's default ordering reads (B.3). Nil-safe: every
	// access goes through a nil check, so a handler built without a repo
	// (the version endpoint) simply never runs the suite.
	FreeResilience *freeresilience.Tracker
	stickyMu       sync.Mutex
	stickyState    map[string]*comboStickyState

	// deprecationCache throttles kv writes when a provider retires a model:
	// every request at a dead combo entry arrives as a fresh 410, and each
	// one would otherwise upsert the same row.
	deprecationMu    sync.Mutex
	deprecationCache map[string]time.Time
	// smartSticky pins the model a session's smart-routed combo settles on,
	// so later turns reuse the provider holding the warm prompt cache.
	smartStickyMu sync.Mutex
	smartSticky   map[string]smartStickyEntry
	// timeoutBench holds, per combo member, when its response-timeout grace
	// period ends. See benchTimedOutModel.
	timeoutBenchMu sync.Mutex
	timeoutBench   map[string]time.Time
	// SessionAffinity pins client sessions to upstream connection accounts.
	sessionAffinityMu sync.Mutex
	SessionAffinity   *SessionAffinityStore
}

// Type aliases for shared types
type ModelInfo = shared.ModelInfo

// ProviderConnection is the stored connection row.
type ProviderConnection = models.ProviderConnection
type ConnectionData = shared.ConnectionData
type UsageLogInfo = shared.UsageLogInfo
type streamMetrics = shared.StreamMetrics
type upstreamError = proxy.UpstreamError
