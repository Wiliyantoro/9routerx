// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	json "encoding/json/v2"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf16"

	"github.com/yanstd888/9routerx/internal/proxy"
)

const (
	// xrouter caps the request at ~922K tokens by counting characters: the
	// OpenAI wire is text, and 5.2M characters is the conservative proxy for
	// the model's 922K input-token limit.
	jetBrainsMaxInputChars = 5_200_000
	jetBrainsModel         = "gpt-6-luna"
	jetBrainsContextError  = `{"error":{"message":"Input tokens exceed the configured limit of 922000 tokens. Please reduce the length of the messages.","type":"invalid_request_error","code":"context_length_exceeded"}}`
)

// ForwardJetBrains shapes the OpenAI-compatible body for the JetBrains AI
// (Grazie Lite) lane, then reuses the generic OpenAI transport. The lane
// authenticates with the Grazie license JWT, so that JWT replaces the resolved
// API key when present (xrouter executors/jetbrains.js).
func ForwardJetBrains(w http.ResponseWriter, req *Request) error {
	if req == nil {
		return ForwardOpenAI(w, req)
	}
	if len(req.Body) > 0 {
		body, fits := transformJetBrainsBody(req.Body, req.IsStream)
		if !fits {
			return &proxy.UpstreamError{StatusCode: http.StatusBadRequest, Body: []byte(jetBrainsContextError)}
		}
		req.Body = body
	}
	jwt := ""
	if req.ConnData != nil {
		if v, ok := req.ConnData["grazieJwt"].(string); ok {
			jwt = v
		}
	}
	if jwt == "" {
		jwt = req.APIKey
	}
	req.APIKey = jwt
	return ForwardOpenAI(w, req)
}

// transformJetBrainsBody applies the reference request transforms. It returns
// fits=false only when the input character cap is exceeded; a body that is not
// a JSON object is passed through untouched.
func transformJetBrainsBody(body []byte, isStream bool) (out []byte, fits bool) {
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return body, true
	}

	chars := 0
	if messages, ok := payload["messages"].([]any); ok {
		for _, raw := range messages {
			msg, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			content, exists := msg["content"]
			if !exists || content == nil {
				chars += 0
			} else {
				chars += jetBrainsContentChars(content)
			}
			msg["content"] = jetBrainsMessageContent(content)
		}
	}
	if chars > jetBrainsMaxInputChars {
		return nil, false
	}

	payload["model"] = jetBrainsModel
	if maxTokens, ok := payload["max_tokens"]; ok {
		payload["max_completion_tokens"] = maxTokens
		delete(payload, "max_tokens")
	}
	if v, ok := payload["max_completion_tokens"]; !ok || jetBrainsFalsyOrBelow500(v) {
		payload["max_completion_tokens"] = 4096
	}

	stream := isStream
	if v, ok := payload["stream"]; ok && jetBrainsTruthy(v) {
		stream = true
	}
	if stream {
		payload["stream"] = true
		options, _ := payload["stream_options"].(map[string]any)
		if options == nil {
			options = map[string]any{}
		}
		options["include_usage"] = true
		payload["stream_options"] = options
	}

	for _, key := range []string{"top_p", "logprobs", "top_logprobs", "stop", "modalities", "audio", "text", "truncation", "previous_response_id"} {
		delete(payload, key)
	}
	if v, ok := payload["temperature"]; ok {
		if n, isNumber := v.(float64); !isNumber || n != 1 {
			delete(payload, "temperature")
		}
	}
	if _, ok := payload["metadata"]; ok {
		if store, _ := payload["store"].(bool); !store {
			delete(payload, "metadata")
		}
	}
	for _, key := range []string{"tools", "functions"} {
		if arr, ok := payload[key].([]any); ok && len(arr) == 0 {
			delete(payload, key)
		}
	}
	if jetBrainsHasTools(payload) {
		payload["reasoning_effort"] = "none"
	} else {
		delete(payload, "parallel_tool_calls")
	}

	shaped, err := json.Marshal(payload)
	if err != nil {
		return body, true
	}
	return shaped, true
}

// jetBrainsMessageContent coerces a message's content to the string or text-part
// array the lane accepts (null becomes "").
func jetBrainsMessageContent(content any) any {
	switch c := content.(type) {
	case nil:
		return ""
	case string:
		return c
	case []any:
		parts := make([]any, 0, len(c))
		for _, raw := range c {
			if raw == nil {
				continue
			}
			if s, ok := raw.(string); ok {
				parts = append(parts, s)
				continue
			}
			part, ok := raw.(map[string]any)
			if !ok {
				parts = append(parts, raw)
				continue
			}
			text, hasText := part["text"]
			if !hasText {
				parts = append(parts, part)
				continue
			}
			copied := make(map[string]any, len(part))
			for k, v := range part {
				copied[k] = v
			}
			switch t := text.(type) {
			case nil:
				copied["text"] = ""
			case string:
				copied["text"] = t
			default:
				copied["text"] = fmt.Sprint(t)
			}
			parts = append(parts, copied)
		}
		return parts
	default:
		return fmt.Sprint(c)
	}
}

// jetBrainsContentChars counts only text the model reads: string content and
// text parts, measured in UTF-16 code units to match the reference's
// JavaScript string length.
func jetBrainsContentChars(content any) int {
	switch c := content.(type) {
	case string:
		return jetBrainsStringLength(c)
	case []any:
		total := 0
		for _, raw := range c {
			part, ok := raw.(map[string]any)
			if !ok || part["type"] != "text" {
				continue
			}
			if s, ok := part["text"].(string); ok {
				total += jetBrainsStringLength(s)
			}
		}
		return total
	}
	return 0
}

func jetBrainsStringLength(s string) int {
	return len(utf16.Encode([]rune(s)))
}

func jetBrainsFalsyOrBelow500(v any) bool {
	switch n := v.(type) {
	case float64:
		return n < 500
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return err != nil || f < 500
	default:
		// JS coercion treats every other type as falsy or non-numeric here.
		return true
	}
}

// jetBrainsTruthy mirrors JavaScript truthiness for the JSON values a client
// can put in `stream`: only null, false, 0 and "" are falsy.
func jetBrainsTruthy(v any) bool {
	switch x := v.(type) {
	case nil:
		return false
	case bool:
		return x
	case string:
		return x != ""
	case float64:
		return x != 0
	default:
		return true
	}
}

func jetBrainsHasTools(payload map[string]any) bool {
	for _, key := range []string{"tools", "functions"} {
		if arr, ok := payload[key].([]any); ok && len(arr) > 0 {
			return true
		}
	}
	return false
}
