package dashboard

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/models"
)

// The OpenDesign control-plane key never leaves the server in a provider API
// response: the response is built from a whitelist, so the field must not
// appear even though non-secret PSD fields do.
func TestSanitizeProviderConnection_DropsOpenDesignControlKey(t *testing.T) {
	conn := &models.ProviderConnection{
		ID:       "conn-opendesign",
		Provider: "opendesign",
		AuthType: "api_key",
		IsActive: 1,
		Data: `{
			"apiKey": "sk-amr-runtime",
			"providerSpecificData": {
				"controlKey": "vela_ctrl_secret_control_key",
				"opendesignWorkspaceId": "ws-123",
				"baseUrl": "https://amr-link.open-design.ai/v1"
			}
		}`,
	}

	safe := sanitizeProviderConnection(conn)
	if _, ok := safe["apiKey"]; ok {
		t.Error("raw apiKey leaked into the response")
	}
	if _, ok := safe["apiKeyMasked"]; !ok {
		t.Error("expected the masked credential hint for the edit form")
	}
	psd, ok := safe["providerSpecificData"].(map[string]any)
	if !ok {
		t.Fatalf("providerSpecificData missing: %v", safe)
	}
	if v, leaked := psd["controlKey"]; leaked {
		t.Errorf("controlKey leaked into providerSpecificData: %v", v)
	}
	if psd["baseUrl"] != "https://amr-link.open-design.ai/v1" {
		t.Errorf("baseUrl = %v, want the configured value preserved", psd["baseUrl"])
	}
}
