// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"net/http"
	"testing"
)

// TestValidateWebCookieProvidersWithoutProbeIsUnsupported pins that a
// web-session provider with no dedicated probe is reported as "auto-check
// unavailable" rather than "Valid".
//
// The generic probe GETs <base>/models and falls back to a chat POST; a web
// session's base URL is not an OpenAI chat endpoint, so any answer that is not
// 401/403 (a 404, a GraphQL 400, an HTML 200) was being read as a valid
// credential. That is a false "Valid" verdict for every one of these eight.
func TestValidateWebCookieProvidersWithoutProbeIsUnsupported(t *testing.T) {
	calls := staticProbeStub(t, http.StatusOK)

	for _, provider := range []string{
		"muse-web", "meta-web", "musat-web", "copilot-web",
		"yuanbao-web", "zai-web", "notion-web", "arena-ai",
	} {
		t.Run(provider, func(t *testing.T) {
			rec, _ := postValidate(t, `{"provider":"`+provider+`","apiKey":"cookie"}`)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("%s: expected 400 (unsupported), got %d (%s)", provider, rec.Code, rec.Body.String())
			}
		})
	}

	if len(*calls) != 0 {
		t.Errorf("expected no upstream probe for providers without a dedicated check, got %d", len(*calls))
	}
}
