// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"context"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/yanstd888/9routerx/internal/providers"
)

func init() { Register("jetbrains", refreshJetBrains) }

// refreshJetBrains mirrors xrouter's refreshJetBrainsToken: the token endpoint
// is a form-encoded refresh grant for the public junie-cli PKCE client, and a
// fresh id_token is exchanged again for the Grazie Lite license JWT so the
// inference lane keeps a usable credential.
func refreshJetBrains(ctx context.Context, p *Params) (*TokenResult, error) {
	if p.RefreshToken == "" {
		return nil, fmt.Errorf("jetbrains: refresh token is required")
	}
	client := p.Client
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	oauthCfg := providers.KnownOAuthConfigs["jetbrains"]
	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", oauthCfg.ClientID)
	if oauthCfg.ClientSecret != "" {
		form.Set("client_secret", oauthCfg.ClientSecret)
	}
	form.Set("refresh_token", p.RefreshToken)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthCfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("jetbrains refresh request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("jetbrains refresh: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("jetbrains refresh response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, &providers.OAuthRefreshError{Status: resp.StatusCode, Body: truncateBody(body)}
	}
	var payload struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
		ExpiresIn    int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("jetbrains refresh response: %w", err)
	}
	if payload.AccessToken == "" {
		return nil, fmt.Errorf("jetbrains refresh returned no access token")
	}
	refreshToken := payload.RefreshToken
	if refreshToken == "" {
		refreshToken = p.RefreshToken
	}

	psd := make(map[string]any, len(p.ProviderSpecificData)+2)
	for k, v := range p.ProviderSpecificData {
		psd[k] = v
	}
	licenseID := p.ProviderSpecificData["licenseId"]
	grazieJWT := p.ProviderSpecificData["grazieJwt"]
	if payload.IDToken != "" {
		newLicenseID, newJWT := providers.ObtainJetBrainsLicense(ctx, client, payload.IDToken)
		if newLicenseID != "" {
			licenseID = newLicenseID
		}
		if newJWT != "" {
			grazieJWT = newJWT
		}
	}
	if licenseID == "" {
		licenseID = "GZL"
	}
	psd["licenseId"] = licenseID
	if grazieJWT != "" {
		psd["grazieJwt"] = grazieJWT
	}
	return &TokenResult{
		AccessToken:          payload.AccessToken,
		RefreshToken:         refreshToken,
		ExpiresIn:            payload.ExpiresIn,
		ProviderSpecificData: psd,
	}, nil
}
