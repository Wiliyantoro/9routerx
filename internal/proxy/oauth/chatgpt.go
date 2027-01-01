// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	json "encoding/json/v2"

	"github.com/yanstd888/9routerx/internal/providers"
)

const (
	chatGPTPlanResource = "https://api.openai.com/v1"
)

// chatGPTPlanTokenURL is a var so the refresh tests can point it at a local
// token endpoint; production never changes it.
var chatGPTPlanTokenURL = "https://auth.openai.com/api/accounts/oauth/token"

func init() {
	Register("chatgpt", refreshChatGPTPlan)
}

// refreshChatGPTPlan refreshes a ChatGPT plan token. The grant is bound to the
// API resource and to the oaiapp_ client registered at sign-in, and the token
// endpoint can report an earliest_refresh_at before which a refresh is
// rejected, so that gate is checked before spending the single-use token.
func refreshChatGPTPlan(ctx context.Context, p *Params) (*TokenResult, error) {
	if earliest, ok := parseEarliestRefresh(stringValue(p.ProviderSpecificData["earliestRefreshAt"])); ok && time.Now().Before(earliest) {
		return nil, fmt.Errorf("chatgpt refresh is not available until %s", earliest.UTC().Format(time.RFC3339))
	}
	clientID := stringValue(p.ProviderSpecificData["clientId"])
	if clientID == "" {
		return nil, fmt.Errorf("chatgpt connection is missing clientId; sign in again")
	}
	if p.RefreshToken == "" {
		return nil, fmt.Errorf("chatgpt connection has no refresh token; sign in again")
	}

	vals := url.Values{
		"grant_type":    {"refresh_token"},
		"client_id":     {clientID},
		"refresh_token": {p.RefreshToken},
		"resource":      {chatGPTPlanResource},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, chatGPTPlanTokenURL, strings.NewReader(vals.Encode()))
	if err != nil {
		return nil, fmt.Errorf("chatgpt create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := refreshHTTPClient(p.Client).Do(req)
	if err != nil {
		return nil, fmt.Errorf("chatgpt POST: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := readTokenBody(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("chatgpt read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("chatgpt %w", &providers.OAuthRefreshError{Status: resp.StatusCode, Body: truncateBody(body)})
	}

	var wire struct {
		AccessToken       string `json:"access_token"`
		RefreshToken      string `json:"refresh_token"`
		ExpiresIn         int    `json:"expires_in"`
		Scope             string `json:"scope"`
		EarliestRefreshAt any    `json:"earliest_refresh_at"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return nil, fmt.Errorf("chatgpt parse: %w", err)
	}
	if wire.AccessToken == "" {
		return nil, fmt.Errorf("chatgpt empty access token")
	}
	refreshToken := wire.RefreshToken
	if refreshToken == "" {
		refreshToken = p.RefreshToken
	}
	psd := map[string]any{}
	if earliest := rawJSONValue(wire.EarliestRefreshAt); earliest != "" {
		psd["earliestRefreshAt"] = earliest
	}
	if wire.Scope != "" {
		psd["scopes"] = wire.Scope
	}
	return &TokenResult{
		AccessToken:          wire.AccessToken,
		RefreshToken:         refreshToken,
		ExpiresIn:            wire.ExpiresIn,
		Scope:                wire.Scope,
		ProviderSpecificData: psd,
	}, nil
}

func stringValue(v any) string {
	s, _ := v.(string)
	return s
}

func rawJSONValue(raw any) string {
	switch v := raw.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatInt(int64(v), 10)
	default:
		return fmt.Sprint(v)
	}
}

// parseEarliestRefresh accepts the forms the token endpoint has used: Unix
// seconds, Unix milliseconds, or an RFC3339 timestamp.
func parseEarliestRefresh(raw string) (time.Time, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return time.Time{}, false
	}
	if n, err := strconv.ParseInt(raw, 10, 64); err == nil {
		if n > 1e12 {
			n /= 1000
		}
		return time.Unix(n, 0), true
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, raw); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}
