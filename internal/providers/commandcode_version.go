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

// CommandCodeCLIVersionDefault is the compatibility floor reported by an
// upstream Command Code 403 message, recorded on December 16, 2026.
const CommandCodeCLIVersionDefault = "1.96.0"

const commandCodeVersionRefreshDefault = 6 * time.Hour

var commandCodeVersion = &commandCodeVersionCache{}
var commandCodeVersionClient = &http.Client{Timeout: 10 * time.Second}

type commandCodeVersionCache struct {
	lifecycle sync.Mutex
	mu        sync.RWMutex
	version   string
	cancel    context.CancelFunc
	done      chan struct{}
}

// CommandCodeCLIVersion reads COMMAND_CODE_VERSION live on every call. A valid
// override wins over the background npm cache and then the compatibility floor.
// COMMAND_CODE_VERSION_AUTO defaults to true; false/0/no/off skips the npm layer.
// The caller never waits for the network.
func CommandCodeCLIVersion() string { return commandCodeCLIVersion(true) }

// The registry is built during package variable initialization. Read the same
// version source without launching a worker there: requests refresh this header
// through CommandCodeCLIVersion, so the registry snapshot cannot pin its value.
func commandCodeRegistryVersion() string { return commandCodeCLIVersion(false) }

func commandCodeCLIVersion(start bool) string {
	auto := commandCodeAutoEnabled("COMMAND_CODE_VERSION_AUTO")
	if start && auto {
		commandCodeVersion.start()
	}
	if version := strings.TrimSpace(os.Getenv("COMMAND_CODE_VERSION")); commandCodeVersionValid(version) {
		return version
	}
	if !auto {
		return CommandCodeCLIVersionDefault
	}
	commandCodeVersion.mu.RLock()
	defer commandCodeVersion.mu.RUnlock()
	if commandCodeVersion.version != "" {
		return commandCodeVersion.version
	}
	return CommandCodeCLIVersionDefault
}

// commandCodeAutoEnabled follows the web executor boolean spellings, with the
// explicit task contract's default true for these background feed switches.
func commandCodeAutoEnabled(envName string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(envName))) {
	case "false", "0", "no", "off":
		return false
	default:
		return true
	}
}

func (cache *commandCodeVersionCache) start() {
	cache.lifecycle.Lock()
	defer cache.lifecycle.Unlock()
	if cache.cancel != nil {
		return
	}
	interval := commandCodeVersionRefreshDefault
	if value, err := time.ParseDuration(strings.TrimSpace(os.Getenv("COMMAND_CODE_VERSION_REFRESH"))); err == nil && value > 0 {
		interval = value
	}
	endpoint := commandCodeVersionEndpoint(os.Getenv("COMMAND_CODE_NPM_REGISTRY"))
	ctx, cancel := context.WithCancel(context.Background())
	cache.cancel, cache.done = cancel, make(chan struct{})
	go cache.run(ctx, endpoint, interval, cache.done)
}

func (cache *commandCodeVersionCache) run(ctx context.Context, endpoint string, interval time.Duration, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	cache.refresh(ctx, endpoint)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if commandCodeAutoEnabled("COMMAND_CODE_VERSION_AUTO") {
				cache.refresh(ctx, endpoint)
			}
		}
	}
}

func (cache *commandCodeVersionCache) refresh(ctx context.Context, endpoint string) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		log.Warn("commandcode", "CLI version registry URL is invalid")
		return
	}
	req.Header.Set("Accept", "application/json")
	response, err := commandCodeVersionClient.Do(req)
	if err != nil {
		if ctx.Err() == nil {
			log.Warn("commandcode", "CLI version refresh failed")
		}
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		log.Warn("commandcode", "CLI version registry rejected refresh", "status", response.StatusCode)
		return
	}
	var payload struct {
		Version string `json:"version"`
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, 64*1024+1))
	if err != nil || len(body) > 64*1024 || json.Unmarshal(body, &payload) != nil {
		log.Warn("commandcode", "CLI version registry returned invalid JSON")
		return
	}
	if !commandCodeVersionValid(payload.Version) || !commandCodeVersionHigher(payload.Version, CommandCodeCLIVersionDefault) {
		log.Warn("commandcode", "CLI version registry value ignored")
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.version == "" || commandCodeVersionHigher(payload.Version, cache.version) {
		cache.version = payload.Version
	}
}

func commandCodeVersionEndpoint(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "https://registry.npmjs.org/command-code/latest"
	}
	endpoint, err := url.Parse(value)
	if err != nil {
		return value
	}
	// Root registry overrides get the package path. A complete endpoint (including
	// a custom mock path) is already a URL and must not receive a second suffix.
	if endpoint.Path == "" || endpoint.Path == "/" {
		endpoint.Path = "/command-code/latest"
	}
	return endpoint.String()
}

func commandCodeVersionValid(version string) bool {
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

func commandCodeVersionHigher(version, floor string) bool {
	left, right := strings.Split(version, "."), strings.Split(floor, ".")
	if len(left) != 3 || len(right) != 3 {
		return false
	}
	for i := range left {
		// Compare normalized decimal strings, avoiding overflow for loose semver's
		// unbounded numeric segments while preserving leading-zero overrides.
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

// reset cancels and joins the old worker before clearing state. Tests in this
// package can reset between mock registries without racing an in-flight fetch.
func (cache *commandCodeVersionCache) reset() {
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
