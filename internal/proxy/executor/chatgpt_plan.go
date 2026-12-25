// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	json "encoding/json/v2"

	"github.com/yanstd888/9routerx/internal/proxy"
)

// chatGPTPlanOmitFields are parameters the ChatGPT plan Responses endpoint
// rejects or ignores. Port of the omit list in open-sse/executors/chatgpt.ts.
var chatGPTPlanOmitFields = []string{
	"background", "conversation", "max_output_tokens", "max_tokens",
	"max_completion_tokens", "max_tool_calls", "metadata", "moderation",
	"multi_agent", "prompt", "prompt_cache_retention", "safety_identifier",
	"temperature", "top_logprobs", "top_p", "truncation", "user",
	"previous_response_id",
}

// ForwardChatGPTPlan forwards to the ChatGPT plan Responses API. It requires
// the plan scope on the connection, converts the Chat Completions body to
// Responses, applies the plan endpoint's request rules, then streams back.
func ForwardChatGPTPlan(w http.ResponseWriter, req *Request) error {
	if err := requireChatGPTPlanScope(req.ConnData); err != nil {
		return err
	}
	transformed, _, err := buildResponsesBody(req.Body)
	if err != nil {
		return fmt.Errorf("transform body: %w", err)
	}
	body, err := normalizeChatGPTPlanBody(transformed)
	if err != nil {
		return err
	}
	ctx := req.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	resp, err := proxy.ForwardChatGPTPlan(ctx, req.Client, req.Config, req.APIKey, body)
	if err != nil {
		return fmt.Errorf("ForwardChatGPTPlan: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	return handleCodexStream(w, req, resp.Body)
}

// requireChatGPTPlanScope fails closed when the stored connection predates the
// plan scope: the endpoint answers 403 for those tokens, so the request never
// leaves the router.
func requireChatGPTPlanScope(connData map[string]any) error {
	scopes, _ := chatGPTProviderData(connData)["scopes"].(string)
	for _, scope := range strings.Fields(scopes) {
		if scope == "chatgpt.tokens.use.direct" {
			return nil
		}
	}
	return &proxy.UpstreamError{
		StatusCode: http.StatusForbidden,
		Body:       []byte(`{"error":{"message":"this ChatGPT connection was not authorized for plan usage; sign in again","type":"insufficient_scope"}}`),
	}
}

// chatGPTProviderData reads providerSpecificData whether the connection came
// from the DB as an object or still holds its JSON string form.
func chatGPTProviderData(connData map[string]any) map[string]any {
	switch v := connData["providerSpecificData"].(type) {
	case map[string]any:
		return v
	case string:
		var out map[string]any
		if json.Unmarshal([]byte(v), &out) == nil {
			return out
		}
	}
	return nil
}

// normalizeChatGPTPlanBody applies the plan endpoint's request contract:
// always non-stored streaming, no sampling/continuation parameters, only
// server tools inline, and client tools moved into an additional_tools item.
func normalizeChatGPTPlanBody(body []byte) ([]byte, error) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, fmt.Errorf("decode responses body: %w", err)
	}
	payload["store"] = false
	payload["stream"] = true
	for field := range payload {
		if strings.HasPrefix(field, "_") {
			delete(payload, field)
		}
	}
	for _, field := range chatGPTPlanOmitFields {
		delete(payload, field)
	}

	input := normalizeChatGPTPlanInput(payload["input"])
	for _, item := range input {
		msg, ok := item.(map[string]any)
		if !ok {
			continue
		}
		if msg["type"] == "additional_tools" {
			if err := checkChatGPTTools(msg["tools"], 0); err != nil {
				return nil, err
			}
		}
	}
	payload["input"] = input

	if rawTools, exists := payload["tools"]; exists {
		if err := checkChatGPTTools(rawTools, 0); err != nil {
			return nil, err
		}
		var serverTools, clientTools []any
		for _, tool := range rawTools.([]any) {
			typ := tool.(map[string]any)["type"]
			if typ == "function" || typ == "custom" {
				clientTools = append(clientTools, tool)
			} else {
				serverTools = append(serverTools, tool)
			}
		}
		payload["tools"] = serverTools
		if len(clientTools) > 0 {
			payload["input"] = append([]any{map[string]any{
				"type":  "additional_tools",
				"role":  "developer",
				"tools": clientTools,
			}}, input...)
		}
	}

	return json.Marshal(payload)
}

// normalizeChatGPTPlanInput returns the input as a list and rewrites system
// roles to developer, which is the only system role the plan endpoint accepts.
func normalizeChatGPTPlanInput(raw any) []any {
	switch v := raw.(type) {
	case string:
		return []any{map[string]any{"role": "user", "content": v}}
	case []any:
		for _, item := range v {
			if msg, ok := item.(map[string]any); ok {
				if role, _ := msg["role"].(string); role == "system" {
					msg["role"] = "developer"
				}
			}
		}
		return v
	default:
		return []any{}
	}
}

// chatGPTAllowedTools is the plan endpoint's tool whitelist, including the
// server-executed web search types.
var chatGPTAllowedTools = map[string]bool{
	"function":           true,
	"custom":             true,
	"namespace":          true,
	"web_search":         true,
	"web_search_preview": true,
}

// checkChatGPTTools rejects any tool type the plan endpoint does not accept,
// matching the upstream request contract instead of silently dropping tools
// the caller asked for.
func checkChatGPTTools(tools any, depth int) error {
	list, ok := tools.([]any)
	if !ok || depth > 5 {
		return fmt.Errorf("invalid ChatGPT tools")
	}
	for _, raw := range list {
		tool, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("invalid ChatGPT tools")
		}
		typ, _ := tool["type"].(string)
		if !chatGPTAllowedTools[typ] {
			if len(typ) > 60 {
				typ = typ[:60]
			}
			return fmt.Errorf("ChatGPT does not support tool type: %s", typ)
		}
		if typ == "namespace" {
			if err := checkChatGPTTools(tool["tools"], depth+1); err != nil {
				return err
			}
		}
	}
	return nil
}
