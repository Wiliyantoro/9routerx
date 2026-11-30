// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"bytes"
	"context"
	json "encoding/json/v2"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// FreePI device-flow endpoints. Consent is a hard prerequisite: upstream
// answers 403 consent_required on every /auth/token poll until it is recorded.
const (
	freepiDeviceURL  = "https://api.freepi.ai/auth/github/device"
	freepiConsentURL = "https://api.freepi.ai/auth/consent"
	freepiTokenURL   = "https://api.freepi.ai/auth/token"
	freepiConsentVer = "4"
	freepiExpiresIn  = 899 // upstream device-code lifetime; poll must not outlive it
)

// FreepiDeviceResult is the token set a completed device flow yields.
type FreepiDeviceResult struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// FreepiDeviceFlow implements device-code auth with consent recorded before
// any token poll. Injected URLs let tests use a fixture server without changing
// the production contract.
type FreepiDeviceFlow struct {
	client     *http.Client
	deviceURL  string
	consentURL string
	tokenURL   string
}

func NewFreepiDeviceFlow(client *http.Client) *FreepiDeviceFlow {
	if client == nil {
		client = http.DefaultClient
	}
	return &FreepiDeviceFlow{client: client, deviceURL: freepiDeviceURL, consentURL: freepiConsentURL, tokenURL: freepiTokenURL}
}

func freepiPOST(ctx context.Context, client *http.Client, url string, body []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	return client.Do(req)
}

// Authenticate performs device-code request, consent, then token poll. The
// consent step is bounded and must succeed; a 4xx breaks the flow rather than
// polling a session that can never be authorised.
func (f *FreepiDeviceFlow) Authenticate(ctx context.Context) (*FreepiDeviceResult, error) {
	resp, err := freepiPOST(ctx, f.client, f.deviceURL, []byte(`{}`))
	if err != nil {
		return nil, fmt.Errorf("freepi device code: %w", err)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("freepi device code returned %d: %s", resp.StatusCode, string(raw))
	}
	var dev struct {
		SessionID string `json:"session_id"`
		ExpiresIn int    `json:"expires_in"`
	}
	if err := json.Unmarshal(raw, &dev); err != nil {
		return nil, fmt.Errorf("freepi device code decode: %w", err)
	}
	if dev.SessionID == "" {
		return nil, fmt.Errorf("freepi device code returned no session_id")
	}

	consentBody, err := json.Marshal(map[string]string{
		"session_id":      dev.SessionID,
		"consent_version": freepiConsentVer,
	})
	if err != nil {
		return nil, err
	}
	consentCtx, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	cResp, err := freepiPOST(consentCtx, f.client, f.consentURL, consentBody)
	if err != nil {
		return nil, fmt.Errorf("freepi consent: %w", err)
	}
	cRaw, _ := io.ReadAll(io.LimitReader(cResp.Body, 4096))
	_ = cResp.Body.Close()
	if cResp.StatusCode >= 400 {
		return nil, fmt.Errorf("freepi consent returned %d: %s", cResp.StatusCode, string(cRaw))
	}

	pollCtx, cancelPoll := context.WithTimeout(ctx, time.Duration(freepiExpiresIn)*time.Second)
	defer cancelPoll()
	tResp, err := freepiPOST(pollCtx, f.client, f.tokenURL, consentBody)
	if err != nil {
		return nil, fmt.Errorf("freepi token poll: %w", err)
	}
	tRaw, err := io.ReadAll(io.LimitReader(tResp.Body, 1<<20))
	_ = tResp.Body.Close()
	if err != nil {
		return nil, err
	}
	if tResp.StatusCode == 404 || tResp.StatusCode == 429 {
		return nil, fmt.Errorf("freepi token poll returned %d: %s", tResp.StatusCode, strings.TrimSpace(string(tRaw)))
	}
	if tResp.StatusCode < 200 || tResp.StatusCode >= 300 {
		return nil, fmt.Errorf("freepi token poll returned %d: %s", tResp.StatusCode, string(tRaw))
	}
	var result FreepiDeviceResult
	if err := json.Unmarshal(tRaw, &result); err != nil {
		return nil, fmt.Errorf("freepi token decode: %w", err)
	}
	if result.AccessToken == "" {
		return nil, fmt.Errorf("freepi token poll returned no access_token")
	}
	if result.ExpiresIn <= 0 {
		result.ExpiresIn = freepiExpiresIn
	}
	return &result, nil
}
