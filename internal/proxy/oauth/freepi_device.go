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

// FreepiDeviceCode is the user-facing device authorization returned by FreePI.
type FreepiDeviceCode struct {
	SessionID               string `json:"session_id"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	Interval                int    `json:"interval"`
	ExpiresIn               int    `json:"expires_in"`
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

func (f *FreepiDeviceFlow) Start(ctx context.Context) (*FreepiDeviceCode, error) {
	resp, err := freepiPOST(ctx, f.client, f.deviceURL, []byte(`{}`))
	if err != nil {
		return nil, fmt.Errorf("freepi device code: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("freepi device code returned %d: %s", resp.StatusCode, string(raw))
	}
	var code FreepiDeviceCode
	if err := json.Unmarshal(raw, &code); err != nil {
		return nil, fmt.Errorf("freepi device code decode: %w", err)
	}
	if code.SessionID == "" {
		return nil, fmt.Errorf("freepi device code returned no session_id")
	}
	if code.ExpiresIn <= 0 {
		code.ExpiresIn = freepiExpiresIn
	}
	if code.Interval <= 0 {
		code.Interval = 5
	}
	return &code, nil
}

func (f *FreepiDeviceFlow) Poll(ctx context.Context, sessionID string) (*FreepiDeviceResult, error) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, fmt.Errorf("freepi device session is required")
	}
	consentBody, err := json.Marshal(map[string]string{"session_id": sessionID, "consent_version": freepiConsentVer})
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
	if tResp.StatusCode == http.StatusAccepted || tResp.StatusCode == http.StatusNotFound || tResp.StatusCode == http.StatusTooManyRequests {
		return nil, fmt.Errorf("authorization_pending")
	}
	if tResp.StatusCode < 200 || tResp.StatusCode >= 300 {
		return nil, fmt.Errorf("freepi token poll returned %d: %s", tResp.StatusCode, string(tRaw))
	}
	// Upstream signals PENDING with HTTP 200 and a {"status":"pending"} body,
	// not with a 202/404/429. Decoding the envelope before the token shape is
	// what keeps a 200-pending from falling through to a token decode that
	// finds no access_token: the handler's retry loop re-polls on a message
	// containing "pending", and "no access_token" does not, so the device flow
	// aborted while the operator was still completing GitHub login.
	var envelope struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(tRaw, &envelope); err == nil {
		switch strings.ToLower(strings.TrimSpace(envelope.Status)) {
		case "pending", "authorization_pending", "slow_down":
			return nil, fmt.Errorf("authorization_pending")
		case "":
			// A bare success body carries no status; the token decode below
			// decides.
		default:
			return nil, fmt.Errorf("freepi token poll returned status %q", envelope.Status)
		}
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
