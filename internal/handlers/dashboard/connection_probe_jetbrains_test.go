// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/models"
	"github.com/yanstd888/9routerx/internal/providers"
)

// JetBrains inference authenticates with the Grazie license JWT in a custom
// header, so the probe must present that JWT (not the OAuth access token) and
// hit the models endpoint.
func TestJetBrainsProbeUsesGrazieJWT(t *testing.T) {
	original := connectionProbeDo
	t.Cleanup(func() { connectionProbeDo = original })

	var gotURL string
	var gotHeaders map[string]string
	connectionProbeDo = func(_ context.Context, _ *http.Client, _, rawURL string, headers map[string]string, _ []byte) (int, []byte, error) {
		gotURL = rawURL
		gotHeaders = headers
		return http.StatusOK, []byte(`{"data":[]}`), nil
	}

	conn := &models.ProviderConnection{ID: "jb-probe", Provider: "jetbrains"}
	data := connectionProbeData{
		AccessToken:          "oauth-access-token",
		ExpiresAt:            time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		ProviderSpecificData: map[string]any{"grazieJwt": "grazie-license-jwt"},
	}
	out := new(DashboardHandler).probeOAuthConnection(t.Context(), conn, data, nil)
	if !out.valid {
		t.Fatalf("probe invalid: %+v", out)
	}
	if gotURL != providers.JetBrainsModelsURL {
		t.Errorf("probe URL = %q, want %q", gotURL, providers.JetBrainsModelsURL)
	}
	if gotHeaders["Grazie-Authenticate-JWT"] != "grazie-license-jwt" {
		t.Errorf("auth header = %q, want the Grazie JWT", gotHeaders["Grazie-Authenticate-JWT"])
	}
	if gotHeaders["Grazie-Agent"] != `{"name":"Pulse","version":"1"}` {
		t.Errorf("agent header = %q", gotHeaders["Grazie-Agent"])
	}
}

func TestJetBrainsProbeReportsRevokedJWT(t *testing.T) {
	original := connectionProbeDo
	t.Cleanup(func() { connectionProbeDo = original })
	connectionProbeDo = func(context.Context, *http.Client, string, string, map[string]string, []byte) (int, []byte, error) {
		return http.StatusUnauthorized, nil, nil
	}

	conn := &models.ProviderConnection{ID: "jb-revoked", Provider: "jetbrains"}
	data := connectionProbeData{
		AccessToken:          "oauth-access-token",
		ExpiresAt:            time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
		ProviderSpecificData: map[string]any{"grazieJwt": "revoked"},
	}
	out := new(DashboardHandler).probeOAuthConnection(t.Context(), conn, data, nil)
	if out.valid || out.message != "Token invalid or revoked" {
		t.Fatalf("outcome = %+v, want invalid with revocation message", out)
	}
}
