// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package media

import (
	"bytes"
	"context"
	"encoding/base64"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/yanstd888/9routerx/internal/handlers/chat"
	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/log"
	"github.com/yanstd888/9routerx/internal/models"
	"github.com/yanstd888/9routerx/internal/providers"
	"github.com/yanstd888/9routerx/internal/usagetracker"
)

// nvidiaTTSMaxResponseBytes bounds the synthesized audio. The request input is
// already bounded, so an answer beyond this is a hostile or broken provider,
// not a longer utterance.
const nvidiaTTSMaxResponseBytes = 32 << 20

// nvidiaTTSTimeout bounds the whole NVIDIA synthesis request, including
// connection rotation and response body read. The shared media client has no
// Timeout of its own (long downloads use it), so this path carries its own
// deadline. Override with NVIDIA_TTS_TIMEOUT in seconds.
const defaultNvidiaTTSTimeout = 120 * time.Second

func nvidiaTTSTimeout() time.Duration {
	raw := strings.TrimSpace(os.Getenv("NVIDIA_TTS_TIMEOUT"))
	if raw == "" {
		return defaultNvidiaTTSTimeout
	}
	seconds, err := strconv.ParseUint(raw, 10, 32)
	if err != nil || seconds == 0 {
		return defaultNvidiaTTSTimeout
	}
	return time.Duration(seconds) * time.Second
}

func (h *MediaHandler) forwardTTSRequest(w http.ResponseWriter, r *http.Request, body []byte) {
	var req struct {
		Model          string `json:"model"`
		Input          string `json:"input"`
		Voice          string `json:"voice"`
		ResponseFormat string `json:"response_format"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Input) == "" {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "Missing required field: input")
		return
	}

	// Gate here, not in forwardMediaRequest: the edge-tts and google-tts
	// branches below resolve the model and synthesise locally, never reaching
	// the shared funnel. Gating only the funnel would leave those two paths
	// serving a restricted key.
	if !h.ChatH.EnforceModelAccess(w, r, req.Model) {
		return
	}
	modelInfo, err := h.ChatH.ResolveModel(req.Model)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	// 1. edge-tts
	if modelInfo.Provider == "edge-tts" {
		voice := req.Voice
		if voice == "" || voice == "alloy" || voice == "default" {
			voice = strings.Split(modelInfo.Model, "/")[0]
		}
		if voice == "" || voice == "edge-tts" {
			voice = "en-US-AriaNeural"
		}
		audio, err := SynthesizeEdgeTTS(r.Context(), h.Client, req.Input, voice)
		if err != nil {
			log.Error("media", "edge-tts synthesis failed", "error", err)
			handlerutil.WriteJSONError(w, http.StatusBadGateway, err.Error())
			return
		}
		h.writeTTSResponse(w, r, req.ResponseFormat, audio, "audio/mpeg", "mp3")
		h.trackTTSUsage(r.Context(), modelInfo.Provider, modelInfo.Model)
		return
	}

	// 2. google-tts
	if modelInfo.Provider == "google-tts" {
		lang := req.Voice
		if lang == "" || lang == "alloy" || lang == "default" {
			lang = strings.Split(modelInfo.Model, "/")[0]
		}
		if lang == "" || lang == "google-tts" {
			lang = "en"
		}
		audio, err := SynthesizeGoogleTTS(r.Context(), h.Client, req.Input, lang)
		if err != nil {
			log.Error("media", "google-tts synthesis failed", "error", err)
			handlerutil.WriteJSONError(w, http.StatusBadGateway, err.Error())
			return
		}
		h.writeTTSResponse(w, r, req.ResponseFormat, audio, "audio/mpeg", "mp3")
		h.trackTTSUsage(r.Context(), modelInfo.Provider, modelInfo.Model)
		return
	}

	// 3. nvidia
	if modelInfo.Provider == "nvidia" {
		h.forwardNvidiaTTS(w, r, body, modelInfo, req.Input, req.Voice, req.ResponseFormat)
		return
	}

	// 4. Default OpenAI-compatible TTS
	h.forwardMediaRequest(w, r, body, "tts-1", "/v1/audio/speech")
}

func (h *MediaHandler) trackTTSUsage(ctx context.Context, provider, model string) {
	usagetracker.GetTracker().PushRecentContext(ctx, usagetracker.RecentRequest{
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		Model:     model,
		Provider:  provider,
		Status:    "ok",
	}, h.Repo)
}

func (h *MediaHandler) writeTTSResponse(w http.ResponseWriter, r *http.Request, reqFormat string, audio []byte, mimeType, ext string) {
	isJSON := reqFormat == "json" || r.URL.Query().Get("response_format") == "json"
	if isJSON {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		jsonBytes, _ := json.Marshal(map[string]any{
			"format": ext,
			"audio":  base64.StdEncoding.EncodeToString(audio),
		})
		_, _ = w.Write(jsonBytes)
		return
	}
	w.Header().Set("Content-Type", mimeType)
	w.Header().Set("Content-Length", strconv.Itoa(len(audio)))
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"speech.%s\"", ext))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(audio)
}

func (h *MediaHandler) forwardNvidiaTTS(w http.ResponseWriter, r *http.Request, body []byte, modelInfo *chat.ModelInfo, input, voice, respFmt string) {
	ctx, cancel := context.WithTimeout(r.Context(), nvidiaTTSTimeout())
	defer cancel()
	r = r.WithContext(ctx)

	preferredConnID := r.Header.Get("x-connection-id")
	if preferredConnID == "" {
		preferredConnID = r.Header.Get("x-provider-connection-id")
	}
	if preferredConnID == "" {
		preferredConnID = modelInfo.ConnectionID
	}
	// Upstream parity (tts.js credential loop): rotate accounts, lock failures.
	usePinned := preferredConnID != ""
	excludeIDs := []string{}
	var lastStatus int
	var lastMsg string
	for {
		conn, connData, err := h.ChatH.GetBestConnectionWithContext(r.Context(), "nvidia", preferredConnID, excludeIDs, modelInfo.Model)
		if err != nil || connData == nil {
			if errors.Is(err, context.Canceled) || errors.Is(r.Context().Err(), context.Canceled) {
				handlerutil.WriteJSONError(w, chat.StatusClientClosedRequest, "client closed request")
				return
			}
			if errors.Is(err, context.DeadlineExceeded) || errors.Is(r.Context().Err(), context.DeadlineExceeded) {
				handlerutil.WriteJSONError(w, http.StatusGatewayTimeout, "nvidia tts request timed out")
				return
			}
			if lastMsg != "" {
				h.writeNvidiaTTSTerminalError(w, r, lastStatus, lastMsg)
				return
			}
			handlerutil.WriteJSONError(w, http.StatusNotFound, "no active connections for provider: nvidia")
			return
		}
		status, msg, done := h.tryNvidiaTTSConn(w, r, body, modelInfo, input, voice, respFmt, conn, connData)
		if done {
			h.writeNvidiaTTSTerminalError(w, r, status, msg)
			return
		}
		if !handlerutil.ProbeConnectionRecorderFrom(r.Context()).KeepPreviousFailure() {
			lastStatus, lastMsg = status, msg
		}
		if usePinned {
			h.writeNvidiaTTSTerminalError(w, r, status, msg)
			return
		}
		excludeIDs = append(excludeIDs, conn.ID)
	}
}

// writeNvidiaTTSTerminalError returns the final answer for a failed synthesis.
// Only a successful synthesis writes its own response (status 0). Every
// terminal failure still needs an explicit response so the client never hangs
// waiting for a status/body; non-probe callers get generic text and the detail
// stays in the log.
func (h *MediaHandler) writeNvidiaTTSTerminalError(w http.ResponseWriter, r *http.Request, status int, msg string) {
	if status == 0 {
		return
	}
	clientStatus := status
	clientMsg := msg
	if !handlerutil.IsProbeContext(r.Context()) {
		log.Warn("media", "nvidia tts terminal failure", "status", status, "error", msg)
		if clientStatus != chat.StatusClientClosedRequest && clientStatus < 500 {
			clientStatus = http.StatusBadGateway
		}
		clientMsg = http.StatusText(clientStatus)
		if clientMsg == "" {
			clientMsg = "request failed"
		}
		clientMsg = "nvidia tts: " + clientMsg
	}
	handlerutil.WriteJSONError(w, clientStatus, clientMsg)
}

func (h *MediaHandler) tryNvidiaTTSConn(w http.ResponseWriter, r *http.Request, body []byte, modelInfo *chat.ModelInfo, input, voice, respFmt string, conn *models.ProviderConnection, connData *chat.ConnectionData) (int, string, bool) {
	apiKey := chat.ExtractAPIKey(connData)
	if apiKey == "" {
		handlerutil.ProbeConnectionRecorderFrom(r.Context()).MarkNotAttempted("connection has no API key")
		return http.StatusUnauthorized, "no API key found for nvidia", false
	}

	modelID := strings.Split(modelInfo.Model, "/")[0]
	if modelID == "" {
		modelID = "fastpitch"
	}
	voiceID := voice
	if voiceID == "" || voiceID == "alloy" {
		parts := strings.Split(modelInfo.Model, "/")
		if len(parts) > 1 {
			voiceID = parts[1]
		} else {
			voiceID = "default"
		}
	}

	payload := map[string]any{
		"input": map[string]string{
			"text": input,
		},
		"voice": voiceID,
		"model": modelID,
	}
	payloadBytes, _ := json.Marshal(payload)

	targetURL := nvidiaTTSURL(h.ChatH, connData)
	ctx := r.Context()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, nvidiaTTSTimeout())
		defer cancel()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return http.StatusInternalServerError, "failed to create nvidia tts request", false
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+apiKey)

	client, clientErr := h.ChatH.GetClientForConnectionContext(ctx, connData)
	if clientErr != nil {
		if errors.Is(clientErr, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		if errors.Is(clientErr, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
			return chat.StatusClientClosedRequest, "client closed request", true
		}
		return http.StatusBadGateway, clientErr.Error(), false
	}
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		var netErr net.Error
		if errors.As(err, &netErr) && netErr.Timeout() {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		return http.StatusBadGateway, "nvidia tts request failed: " + err.Error(), true
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		errBytes, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		if readErr != nil && (errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(readErr, context.DeadlineExceeded)) {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		errText := strings.TrimSpace(string(errBytes))
		if errText == "" {
			errText = resp.Status
		}
		log.Warn("media", "nvidia tts upstream error", "status", resp.StatusCode, "body", errText)
		if h.Repo != nil {
			backoff := h.Repo.GetConnectionBackoffLevelContext(ctx, conn.ID)
			if classification := providers.ClassifyError(resp.StatusCode, errText, backoff); classification.ShouldFallback {
				cooldownSec := max(classification.CooldownMs/1000, 1)
				if !handlerutil.IsProbeContext(r.Context()) {
					_ = h.Repo.LockConnectionModelContext(ctx, conn.ID, modelInfo.Model, cooldownSec, classification.NewBackoffLevel)
				}
				return resp.StatusCode, errText, false
			}
		}
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		if errors.Is(ctx.Err(), context.Canceled) {
			return chat.StatusClientClosedRequest, "client closed request", true
		}
		return resp.StatusCode, errText, false
	}

	audioBytes, err := io.ReadAll(io.LimitReader(resp.Body, nvidiaTTSMaxResponseBytes+1))
	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) || errors.Is(err, context.DeadlineExceeded) {
			return http.StatusGatewayTimeout, "nvidia tts request timed out", true
		}
		return http.StatusBadGateway, "failed to read nvidia audio response", true
	}
	if len(audioBytes) > nvidiaTTSMaxResponseBytes {
		return http.StatusBadGateway, fmt.Sprintf("nvidia tts response exceeds %d bytes", nvidiaTTSMaxResponseBytes), true
	}

	if h.Repo != nil {
		_ = h.Repo.RecordConnectionSuccessContext(ctx, conn)
		// A probe must not clear production state: the lock belongs to a real
		// failure, and one click of Test would erase the backoff the
		// operator is relying on. RecordConnectionSuccess still runs — the
		// probe really did reach the provider.
		if !handlerutil.IsProbeContext(r.Context()) {
			_ = h.Repo.UnlockConnectionModelContext(ctx, conn.ID, modelInfo.Model)
		}
	}
	h.writeTTSResponse(w, r, respFmt, audioBytes, "audio/wav", "wav")
	h.trackTTSUsage(r.Context(), "nvidia", modelInfo.Model)
	return 0, "", true
}

// nvidiaTTSURL honors provider/connection base URL overrides (upstream
// genericFormats nvidia uses cfg.baseUrl); falls back to NVIDIA NIM cloud.
func nvidiaTTSURL(chatH *chat.ChatHandler, connData *chat.ConnectionData) string {
	if connData != nil && connData.BaseURL != "" {
		return strings.TrimRight(connData.BaseURL, "/")
	}
	if cfg, err := chatH.GetProviderConfig("nvidia", connData); err == nil && cfg != nil && cfg.BaseURL != "" {
		return strings.TrimRight(cfg.BaseURL, "/")
	}
	return "https://integrate.api.nvidia.com/v1/audio/speech"
}
