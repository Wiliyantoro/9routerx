package providers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/yanstd888/9routerx/internal/log"
)

// CodexCLIVersionDefault is the static pin: the codex CLI build OpenAI's
// backend last accepted. Upstream decolua carries 0.177.1 and OmniRoute
// defaults to 0.177.4; the pin sits at the higher of the two so a network
// failure can never leave the identity below what already worked.
const CodexCLIVersionDefault = "0.177.4"

const codexVersionRefreshDefault = 6 * time.Hour

var codexVersion = &codexVersionCache{}
var codexVersionClient = &http.Client{Timeout: 10 * time.Second}

type codexVersionCache struct {
	lifecycle sync.Mutex
	mu        sync.RWMutex
	version   string
	cancel    context.CancelFunc
	done      chan struct{}
}

// CodexCLIVersion resolves the codex CLI identity live on every call:
// CODEX_CLIENT_VERSION wins, then the background npm cache, then the static
// pin. CODEX_CLIENT_VERSION_AUTO defaults to true; false/0/no/off skips the
// npm layer. The caller never waits for the network.
func CodexCLIVersion() string { return codexCLIVersion(true) }

// codexRegistryVersion is the same lookup without starting a worker: the
// provider registry is built during package variable initialization, and a
// request path refreshes the header through CodexCLIVersion instead.
func codexRegistryVersion() string { return codexCLIVersion(false) }

func codexRegistryUserAgent() string { return "codex_cli_rs/" + codexRegistryVersion() }

// CodexCLIUserAgent is the User-Agent header the codex backend expects.
func CodexCLIUserAgent() string { return "codex_cli_rs/" + CodexCLIVersion() }

// CodexCLIVersionHeader carries the same value in the `version` header,
// which upstream sends alongside the User-Agent. Omitting it is what
// leaves newer Codex models gated (upstream decolua/9router ca6e8407).
func CodexCLIVersionHeader() string { return CodexCLIVersion() }

func codexCLIVersion(start bool) string {
	auto := codexAutoEnabled()
	if start && auto {
		codexVersion.start()
	}
	if version := strings.TrimSpace(os.Getenv("CODEX_CLIENT_VERSION")); codexVersionValid(version) {
		return version
	}
	if !auto {
		return CodexCLIVersionDefault
	}
	codexVersion.mu.RLock()
	defer codexVersion.mu.RUnlock()
	if codexVersion.version != "" {
		return codexVersion.version
	}
	return CodexCLIVersionDefault
}

// codexAutoEnabled follows the web executor boolean spellings; the npm feed
// defaults on, and an explicit false is the kill switch.
func codexAutoEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CODEX_CLIENT_VERSION_AUTO"))) {
	case "false", "0", "no", "off":
		return false
	default:
		return true
	}
}

func (cache *codexVersionCache) start() {
	cache.lifecycle.Lock()
	defer cache.lifecycle.Unlock()
	if cache.cancel != nil {
		return
	}
	interval := codexVersionRefreshDefault
	if value, err := time.ParseDuration(strings.TrimSpace(os.Getenv("CODEX_CLIENT_VERSION_REFRESH"))); err == nil && value > 0 {
		interval = value
	}
	endpoint := codexVersionEndpoint(os.Getenv("CODEX_NPM_REGISTRY"))
	ctx, cancel := context.WithCancel(context.Background())
	cache.cancel, cache.done = cancel, make(chan struct{})
	go cache.run(ctx, endpoint, interval, cache.done)
}

func (cache *codexVersionCache) run(ctx context.Context, endpoint string, interval time.Duration, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	cache.refresh(ctx, endpoint)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if codexAutoEnabled() {
				cache.refresh(ctx, endpoint)
			}
		}
	}
}

func (cache *codexVersionCache) refresh(ctx context.Context, endpoint string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Warn("codex", "CLI version registry URL is invalid")
		return
	}
	req.Header.Set("Accept", "application/json")
	response, err := codexVersionClient.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			log.Warn("codex", "CLI version refresh failed")
		}
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		log.Warn("codex", "CLI version registry rejected refresh", "status", response.StatusCode)
		return
	}
	var payload struct {
		Version string `json:"version"`
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64*1024+1))
	if err != nil || len(body) > 64*1024 || json.Unmarshal(body, &payload) != nil {
		log.Warn("codex", "CLI version registry returned invalid JSON")
		return
	}
	if !codexVersionValid(payload.Version) || !codexVersionHigher(payload.Version, CodexCLIVersionDefault) {
		log.Warn("codex", "CLI version registry value ignored")
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	// Last good wins: a lower or malformed later response never rolls back a
	// version the backend already accepted.
	if cache.version == "" || codexVersionHigher(payload.Version, cache.version) {
		cache.version = payload.Version
	}
}

func codexVersionEndpoint(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "https://registry.npmjs.org/@openai%2Fcodex/latest"
	}
	endpoint, err := url.Parse(value)
	if err != nil {
		return value
	}
	// Root registry overrides get the package path. A complete endpoint
	// (including a custom mock path) is already a URL and stays untouched.
	if endpoint.Path == "" || endpoint.Path == "/" {
		return strings.TrimRight(value, "/") + "/@openai%2Fcodex/latest"
	}
	return value
}

func codexVersionValid(version string) bool {
	segments := strings.Split(version, ".")
	if len(segments) != 3 {
		return false
	}
	for _, segment := range segments {
		if segment == "" {
			return false
		}
		for _, char := range segment {
			if char < '0' || char > '9' {
				return false
			}
		}
	}
	return true
}

func codexVersionHigher(version, floor string) bool {
	left, right := strings.Split(version, "."), strings.Split(floor, ".")
	if len(left) != 3 || len(right) != 3 {
		return false
	}
	for i := range left {
		// Compare normalized decimal strings, avoiding overflow for loose
		// semver's unbounded numeric segments while preserving leading zeroes.
		a, b := strings.TrimLeft(left[i], "0"), strings.TrimLeft(right[i], "0")
		if len(a) != len(b) {
			return len(a) > len(b)
		}
		if a != b {
			return a > b
		}
	}
	return false
}

// reset cancels and joins the old worker before clearing state, so tests can
// swap mock registries without racing an in-flight fetch.
func (cache *codexVersionCache) reset() {
	cache.lifecycle.Lock()
	defer cache.lifecycle.Unlock()
	if cache.cancel != nil {
		cache.cancel()
		<-cache.done
	}
	cache.cancel, cache.done = nil, nil
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.version = ""
}
