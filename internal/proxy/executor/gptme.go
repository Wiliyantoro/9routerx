// 9RouterX — derived from xrouter's gptme executor (upstream reverse-engineered
// from gpt.me/assets/chat). Port and modifications by the maintainers.
package executor

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	json "encoding/json/v2"

	"9routerx/proxy/internal/handlerutil"
	"9routerx/proxy/internal/proxy"
	"9routerx/proxy/internal/translator"
)

// GPT.me keyless free lane (xrouter A1). The endpoint answers anonymously:
// POST {model, role, messages} returns an OpenAI-style SSE stream. No key.
const (
	gptmeURL          = "https://gpt.me/api/chat"
	gptmeDefaultModel = "gpt-6-luna"
	gptmeLockedModel  = "gpt-6-sol"
	gptmeBrowserUA    = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/146.0.0.0 Safari/537.36"
)

// gptmeModelAliases maps short client names onto the upstream ids.
var gptmeModelAliases = map[string]string{
	"luna":  "gpt-6-luna",
	"terra": "gpt-6-1-terra",
	"sol":   "gpt-6-sol",
}

// errGptmeModelLocked marks the subscription-locked model, so the handler can
// answer the 403 the upstream client expects instead of a generic 400.
var errGptmeModelLocked = errors.New("gptme: model is subscription-locked upstream")

// resolveGptmeModel normalizes a requested id and refuses the locked model with
// a clear message instead of silently swapping it.
func resolveGptmeModel(raw string) (string, error) {
	id := strings.TrimSpace(raw)
	id = strings.TrimPrefix(id, "gptme/")
	if id == "" || id == "auto" {
		return gptmeDefaultModel, nil
	}
	if mapped, ok := gptmeModelAliases[strings.ToLower(id)]; ok {
		id = mapped
	}
	if id == gptmeLockedModel {
		return "", fmt.Errorf("%w: %s; choose %s or another free model", errGptmeModelLocked, gptmeLockedModel, gptmeDefaultModel)
	}
	return id, nil
}

// gptmeMessage is one upstream turn. role is the OpenAI role; content is text
// or a parts array for images.
type gptmeMessage struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

// buildGptmePayload converts the OpenAI request into gpt.me's body: consecutive
// same-role turns are merged, and image parts are preserved in the content
// array. A system turn is kept as its own leading message.
func buildGptmePayload(model string, messages []translator.OpenAIMessage) map[string]any {
	var turns []gptmeMessage
	for _, m := range messages {
		content := m.Content
		// Merge a same-role consecutive turn into the previous one.
		if n := len(turns); n > 0 && turns[n-1].Role == m.Role {
			turns[n-1].Content = mergeGptmeContent(turns[n-1].Content, content)
			continue
		}
		turns = append(turns, gptmeMessage{Role: m.Role, Content: content})
	}
	return map[string]any{
		"model":    model,
		"role":     "user",
		"messages": turns,
	}
}

// mergeGptmeContent joins two content values: strings concatenate, and a parts
// array absorbs the other side as an extra text part so images are never lost.
func mergeGptmeContent(a, b any) any {
	as, aIsStr := a.(string)
	bs, bIsStr := b.(string)
	if aIsStr && bIsStr {
		return as + "\n" + bs
	}
	var parts []any
	appendParts := func(v any) {
		if s, ok := v.(string); ok {
			parts = append(parts, map[string]any{"type": "text", "text": s})
			return
		}
		if arr, ok := v.([]any); ok {
			parts = append(parts, arr...)
		}
	}
	appendParts(a)
	appendParts(b)
	return parts
}

// ForwardGptme handles chat completions for the GPT.me keyless lane.
func ForwardGptme(w http.ResponseWriter, req *Request) error {
	var parsed struct {
		Model    string                     `json:"model"`
		Messages []translator.OpenAIMessage `json:"messages"`
		Stream   bool                       `json:"stream"`
	}
	if err := json.Unmarshal(req.Body, &parsed); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "gptme: invalid request body")
		return err
	}
	model, err := resolveGptmeModel(parsed.Model)
	if err != nil {
		// A locked model is a refusal, not a malformed request: answer the
		// same 403 model_locked the upstream client returns.
		if errors.Is(err, errGptmeModelLocked) {
			handlerutil.WriteJSON(w, http.StatusForbidden, map[string]any{
				"error": map[string]string{"code": "model_locked", "message": err.Error()},
			})
			return err
		}
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return err
	}

	payloadBytes, err := json.Marshal(buildGptmePayload(model, parsed.Messages), json.Deterministic(true))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, "gptme: marshal error")
		return err
	}

	ctx := req.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	endpoint := gptmeURL
	if req.Config != nil && strings.TrimSpace(req.Config.BaseURL) != "" {
		endpoint = req.Config.BaseURL
	}
	if req.ConnData != nil {
		if u, ok := req.ConnData["baseUrl"].(string); ok && strings.TrimSpace(u) != "" {
			endpoint = strings.TrimSpace(u)
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(payloadBytes))
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "text/event-stream")
	httpReq.Header.Set("User-Agent", gptmeBrowserUA)
	// The web client sends these; the endpoint reads them as same-origin
	// browser context (xrouter's executor sends the same pair).
	httpReq.Header.Set("Origin", "https://gpt.me")
	httpReq.Header.Set("Referer", "https://gpt.me/chat")

	client := req.Client
	if client == nil {
		client = &http.Client{Timeout: 120 * time.Second}
	}
	resp, err := client.Do(httpReq)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadGateway, "gptme: upstream error: "+err.Error())
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 64*1024))
		handlerutil.WriteJSONError(w, resp.StatusCode, fmt.Sprintf("gptme: upstream error %d: %s", resp.StatusCode, string(bodyBytes)))
		return &proxy.UpstreamError{StatusCode: resp.StatusCode, Body: bodyBytes}
	}

	return streamGptmeResponse(w, resp.Body, model, req.IsStream)
}

// streamGptmeResponse forwards gpt.me's OpenAI-style SSE to the client, or
// aggregates it into one JSON completion when the caller asked for non-stream.
func streamGptmeResponse(w http.ResponseWriter, upstream io.Reader, model string, isStream bool) error {
	scanner := bufio.NewScanner(upstream)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)

	flusher, isFlusher := w.(http.Flusher)
	if isStream {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		w.WriteHeader(http.StatusOK)
		if isFlusher {
			flusher.Flush()
		}
	}

	var accumulated strings.Builder
	id := fmt.Sprintf("chatcmpl-gptme-%d", time.Now().UnixMilli())

	for scanner.Scan() {
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(trimmed, "data:"))
		if data == "" {
			continue
		}
		if data == "[DONE]" {
			break
		}
		delta := gptmeDelta(data)
		if delta == "" {
			continue
		}
		accumulated.WriteString(delta)
		if isStream {
			chunk := map[string]any{
				"id": id, "object": "chat.completion.chunk", "created": time.Now().Unix(), "model": model,
				"choices": []any{map[string]any{
					"index": 0, "delta": map[string]string{"content": delta}, "finish_reason": nil,
				}},
			}
			chunkBytes, _ := json.Marshal(chunk, json.Deterministic(true))
			_, _ = fmt.Fprintf(w, "data: %s\n\n", chunkBytes)
			if isFlusher {
				flusher.Flush()
			}
		}
	}

	if isStream {
		termChunk := map[string]any{
			"id": id, "object": "chat.completion.chunk", "created": time.Now().Unix(), "model": model,
			"choices": []any{map[string]any{"index": 0, "delta": map[string]string{}, "finish_reason": "stop"}},
		}
		termBytes, _ := json.Marshal(termChunk, json.Deterministic(true))
		_, _ = fmt.Fprintf(w, "data: %s\n\ndata: [DONE]\n\n", termBytes)
		if isFlusher {
			flusher.Flush()
		}
		return scanner.Err()
	}

	fullResp := map[string]any{
		"id": id, "object": "chat.completion", "created": time.Now().Unix(), "model": model,
		"choices": []any{map[string]any{
			"index":         0,
			"message":       map[string]string{"role": "assistant", "content": accumulated.String()},
			"finish_reason": "stop",
		}},
	}
	handlerutil.WriteJSON(w, http.StatusOK, fullResp)
	return scanner.Err()
}

// gptmeDelta extracts the text delta from one SSE data payload, tolerating the
// OpenAI chunk shape and a few flatter variants.
func gptmeDelta(data string) string {
	var event map[string]any
	if json.Unmarshal([]byte(data), &event) != nil {
		return ""
	}
	if choices, ok := event["choices"].([]any); ok && len(choices) > 0 {
		if ch, ok := choices[0].(map[string]any); ok {
			if d, ok := ch["delta"].(map[string]any); ok {
				if c, ok := d["content"].(string); ok {
					return c
				}
			}
			if msg, ok := ch["message"].(map[string]any); ok {
				if c, ok := msg["content"].(string); ok {
					return c
				}
			}
		}
	}
	if c, ok := event["content"].(string); ok {
		return c
	}
	return ""
}
