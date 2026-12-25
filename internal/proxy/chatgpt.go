// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxy

import (
	"context"
	"net/http"

	"github.com/yanstd888/9routerx/internal/providers"
)

// ForwardChatGPTPlan posts a Responses API body to the ChatGPT plan endpoint.
// The endpoint only streams, so no non-stream variant exists.
func ForwardChatGPTPlan(ctx context.Context, client *http.Client, cfg *providers.ProviderConfig, apiKey string, body []byte) (*http.Response, error) {
	headers := map[string]string{}
	setAuth(headers, cfg, apiKey)
	streamHeaders(headers, true)
	return DoRequest(ctx, client, http.MethodPost, cfg.BaseURL, headers, body)
}
