// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	json "encoding/json/v2"
	"fmt"
	"net/http"
	"strings"

	"github.com/yanstd888/9routerx/internal/providers"
)

// opencodeTokenURL is a var so tests can point the refresher at a local server.
var opencodeTokenURL = "https://opencode.ai/console/auth/device/token"

func init() {
	// Both OpenCode Go and Zen use the Console device grant (upstream
	// opencode-console.js). Register explicitly so RegisterAll's standard
	// form-urlencoded refresher does not claim them.
	Register("opencode-go", refreshOpencode)
	Register("opencode-zen", refreshOpencode)
}

// refreshOpencode renews an OpenCode Console token with the JSON refresh grant
// used by upstream tokenRefresh/providers.js (genericOpenCodeRefresh):
// {client_id, grant_type, refresh_token, org_id?}.
func refreshOpencode(ctx context.Context, p *Params) (*TokenResult, error) {
	body := map[string]any{
		"client_id":     "opencode-cli",
		"grant_type":    "refresh_token",
		"refresh_token": p.RefreshToken,
	}
	if orgID := strings.TrimSpace(p.ProviderSpecificData["orgId"]); orgID != "" {
		body["org_id"] = orgID
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("marshal OpenCode refresh request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, opencodeTokenURL, strings.NewReader(string(raw)))
	if err != nil {
		return nil, fmt.Errorf("create OpenCode refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "opencode/1.18.31")

	resp, err := refreshHTTPClient(p.Client).Do(req)
	if err != nil {
		return nil, fmt.Errorf("OpenCode refresh POST: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := readTokenBody(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read OpenCode refresh response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &providers.OAuthRefreshError{Status: resp.StatusCode, Body: truncateBody(out)}
	}

	var result struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int    `json:"expires_in"`
		OrgID        string `json:"org_id"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		return nil, fmt.Errorf("parse OpenCode refresh response: %w", err)
	}
	if result.AccessToken == "" {
		return nil, fmt.Errorf("OpenCode refresh returned an empty access token")
	}
	var psd map[string]any
	if result.OrgID != "" {
		psd = map[string]any{"orgId": result.OrgID}
	}
	return &TokenResult{
		AccessToken:          result.AccessToken,
		RefreshToken:         result.RefreshToken,
		ExpiresIn:            result.ExpiresIn,
		ProviderSpecificData: psd,
	}, nil
}
