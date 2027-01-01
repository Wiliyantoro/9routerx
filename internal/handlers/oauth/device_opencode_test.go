// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package oauth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/db"
)

func TestOpencodeDeviceFlowHandler(t *testing.T) {
	database, cleanup := setupTestDB(t)
	defer cleanup()

	original := deviceClient.Transport
	deviceClient.Transport = deviceRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		rec.Header().Set("Content-Type", "application/json")
		var body map[string]any
		if req.Body != nil {
			_ = json.NewDecoder(req.Body).Decode(&body)
		}
		switch req.URL.Path {
		case "/console/auth/device/code":
			if req.Method != http.MethodPost || body["client_id"] != "opencode-cli" || body["supports_org_scope"] != true {
				t.Errorf("device start request = %s %s body=%v", req.Method, req.URL.Path, body)
			}
			_, _ = rec.WriteString(`{"device_code":"fixture-device","user_code":"ABCD","verification_uri":"/device","verification_uri_complete":"/device?code=ABCD","interval":5,"expires_in":600}`)
		case "/console/auth/device/token":
			if req.Method != http.MethodPost || body["client_id"] != "opencode-cli" || body["grant_type"] != opencodeGrantType || body["device_code"] != "fixture-device" {
				t.Errorf("device token request = %s %s body=%v", req.Method, req.URL.Path, body)
			}
			_, _ = rec.WriteString(`{"access_token":"fixture-access","refresh_token":"fixture-refresh","expires_in":3600}`)
		case "/console/api/user":
			if got := req.Header.Get("Authorization"); got != "Bearer fixture-access" {
				t.Errorf("user Authorization = %q", got)
			}
			_, _ = rec.WriteString(`{"id":"user-1"}`)
		case "/console/api/orgs":
			if got := req.Header.Get("Authorization"); got != "Bearer fixture-access" {
				t.Errorf("orgs Authorization = %q", got)
			}
			_, _ = rec.WriteString(`{"orgs":[{"id":"org-b","name":"Beta"},{"id":"org-a","name":"Alpha"}]}`)
		default:
			t.Errorf("unexpected OpenCode path %s", req.URL.Path)
			rec.WriteHeader(http.StatusNotFound)
		}
		return rec.Result(), nil
	})
	t.Cleanup(func() { deviceClient.Transport = original })

	handler := NewOAuthHandler(db.NewRepo(database))
	for _, provider := range []string{"opencode-go", "opencode-zen"} {
		t.Run(provider, func(t *testing.T) {
			start := httptest.NewRecorder()
			handler.HandleDeviceStart(start, httptest.NewRequest(http.MethodPost, "/api/oauth/device/start", strings.NewReader(`{"provider":"`+provider+`"}`)))
			if start.Code != http.StatusOK {
				t.Fatalf("device start = %d %s", start.Code, start.Body.String())
			}
			if !strings.Contains(start.Body.String(), `"verification_uri":"https://opencode.ai/device"`) {
				t.Errorf("verification_uri not absolute: %s", start.Body.String())
			}

			poll := httptest.NewRecorder()
			handler.HandleDevicePoll(poll, httptest.NewRequest(http.MethodPost, "/api/oauth/device/poll", strings.NewReader(`{"provider":"`+provider+`","device_code":"fixture-device"}`)))
			if poll.Code != http.StatusOK || !strings.Contains(poll.Body.String(), `"status":"authorized"`) {
				t.Fatalf("device poll = %d %s", poll.Code, poll.Body.String())
			}

			var raw string
			if err := database.QueryRow(`SELECT data FROM providerConnections WHERE provider = ?`, provider).Scan(&raw); err != nil {
				t.Fatalf("read %s connection: %v", provider, err)
			}
			var saved struct {
				RefreshToken         string         `json:"refreshToken"`
				ProviderSpecificData map[string]any `json:"providerSpecificData"`
			}
			if err := json.Unmarshal([]byte(raw), &saved); err != nil {
				t.Fatalf("parse %s connection: %v", provider, err)
			}
			if saved.RefreshToken != "fixture-refresh" {
				t.Errorf("%s refreshToken = %q", provider, saved.RefreshToken)
			}
			psd := saved.ProviderSpecificData
			if psd["server"] != opencodeServer || psd["accountId"] != "user-1" || psd["orgId"] != "org-a" || psd["orgName"] != "Alpha" {
				t.Errorf("%s providerSpecificData = %v", provider, psd)
			}
		})
	}
}

func TestOpencodeDeviceFlowPending(t *testing.T) {
	original := deviceClient.Transport
	deviceClient.Transport = deviceRoundTripperFunc(func(req *http.Request) (*http.Response, error) {
		rec := httptest.NewRecorder()
		rec.Header().Set("Content-Type", "application/json")
		if req.URL.Path != "/console/auth/device/token" {
			t.Errorf("unexpected path %s", req.URL.Path)
		}
		_, _ = io.WriteString(rec, `{"error":"authorization_pending"}`)
		return rec.Result(), nil
	})
	t.Cleanup(func() { deviceClient.Transport = original })

	handler := NewOAuthHandler(nil)
	poll := httptest.NewRecorder()
	handler.HandleDevicePoll(poll, httptest.NewRequest(http.MethodPost, "/api/oauth/device/poll", strings.NewReader(`{"provider":"opencode-go","device_code":"pending"}`)))
	if poll.Code != http.StatusOK || !strings.Contains(poll.Body.String(), `"status":"pending"`) {
		t.Fatalf("device poll = %d %s", poll.Code, poll.Body.String())
	}
}
