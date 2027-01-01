package chat

import (
	"context"
	json "encoding/json/v2"
	"fmt"

	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/proxy/ghecopilot"
	"github.com/yanstd888/9routerx/internal/proxy/oauth"
)

func (h *ChatHandler) gheTargetFormat(model, connectionID string) string {
	if h.Repo != nil {
		connections, err := h.Repo.GetProviderConnections(ghecopilot.Provider, true)
		if err == nil {
			for _, conn := range connections {
				if connectionID != "" && conn.ID != connectionID {
					continue
				}
				var data ConnectionData
				if json.Unmarshal([]byte(conn.Data), &data) == nil {
					if formats, ok := data.ProviderSpecificData["gheModelFormats"].(map[string]any); ok {
						if _, exists := formats[model]; exists {
							return providers.GHECopilotTargetFormat(model, data.ProviderSpecificData)
						}
					}
				}
			}
		}
	}
	return providers.GHECopilotTargetFormat(model, nil)
}

func (h *ChatHandler) prepareGHE(ctx context.Context, id string, incoming *ConnectionData, force bool, rejected string) (*ConnectionData, string, error) {
	if incoming == nil {
		return nil, "", fmt.Errorf("GHE connection data is missing")
	}
	client, err := h.getClientForConnectionContext(ctx, incoming)
	if err != nil {
		return nil, "", err
	}
	var data map[string]any
	if h.Repo != nil && id != "" {
		data, err = oauth.PrepareGHEConnection(ctx, h.Repo, client, id, force, rejected)
	} else {
		// The no-repository path exists for fixture dispatch only, not account lookup.
		raw, marshalErr := json.Marshal(incoming)
		if marshalErr != nil {
			return nil, "", marshalErr
		}
		if err = json.Unmarshal(raw, &data); err == nil {
			_, err = ghecopilot.Renew(ctx, client, data, force)
		}
	}
	if err != nil {
		return nil, "", fmt.Errorf("prepare GHE Copilot credentials: %w", err)
	}
	var fresh ConnectionData
	raw, err := json.Marshal(data)
	if err != nil {
		return nil, "", err
	}
	if err := json.Unmarshal(raw, &fresh); err != nil {
		return nil, "", err
	}
	// Request egress resolution is not a credential; carry it across the
	// rebuild. The persisted payload has no json:"-" fields, and re-resolving
	// would pick a second relay (advancing the pool cursor twice) or drop an
	// ordered multi-pool binding.
	carryRequestEgress(&fresh, incoming)
	base, err := ghecopilot.APIBase(fresh.ProviderSpecificData)
	if err != nil {
		return nil, "", err
	}
	fresh.BaseURL = base + "/chat/completions"
	token := ghecopilot.String(fresh.ProviderSpecificData, "copilotToken")
	if token == "" {
		return nil, "", fmt.Errorf("GHE derived Copilot token is missing")
	}
	return &fresh, token, nil
}

// carryRequestEgress copies per-request egress state onto a connection data
// value rebuilt from persisted JSON. Those fields are not credentials and some
// are json:"-", so the rebuild would otherwise lose them and resolve egress a
// second time for the same request.
func carryRequestEgress(dst, src *ConnectionData) {
	if dst == nil || src == nil {
		return
	}
	dst.ProxyPoolID = src.ProxyPoolID
	dst.ProxyPoolIDs = append([]string(nil), src.ProxyPoolIDs...)
	dst.ConnectionProxyEnabled = src.ConnectionProxyEnabled
	dst.ConnectionProxyURL = src.ConnectionProxyURL
	dst.ConnectionNoProxy = src.ConnectionNoProxy
	dst.StrictProxy = src.StrictProxy
	dst.ResolvedProxyPool = src.ResolvedProxyPool
	dst.ResolvedRelayURL = src.ResolvedRelayURL
}
