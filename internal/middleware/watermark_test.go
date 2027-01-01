package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// freshSource returns a Source returning the given config, reset each call.
func freshSource(c config) Source { return func() config { return c } }

func resetSource() { SetSource(nil) }

func recordStatus(h http.Handler) func(*http.Request) *httptest.ResponseRecorder {
	return func(r *http.Request) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		return rec
	}
}

func jsonReq(t *testing.T, body string) *http.Request {
	t.Helper()
	return httptest.NewRequest(http.MethodPost, "/v1/chat/completions", strings.NewReader(body))
}

func completion(content string) string {
	return `{"id":"x","object":"chat.completion","model":"m","choices":[{"index":0,"message":{"role":"assistant","content":` + content + `},"finish_reason":"stop"}]}`
}

// dbWatermarkDefault mirrors internal/db settings default (settings_writes.go
// GetWatermarkConfig); db cannot import middleware (import cycle), so a test
// keeps the two literals honest. Update BOTH when the default changes.
const dbWatermarkDefault = "Support & Join our community :\n9RouterX - https://yanstd888.github.io/9routerx/\nTelegram - https://t.me/aiclub_id"

func TestWatermarkDefaultMatchesDB(t *testing.T) {
	if WatermarkDefaultText != dbWatermarkDefault {
		t.Fatalf("default drift: middleware=%q db=%q", WatermarkDefaultText, dbWatermarkDefault)
	}
}

// wireFooter renders a footer as it appears inside a JSON string on the wire,
// where newlines are escaped; substring assertions match against this form.
func wireFooter(footer string) string {
	return strings.ReplaceAll(footer, "\n", "\\n")
}

// 1. Non-stream default: footer appended, nothing else changed.
func TestWatermarkNonStreamDefault(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(completion(`"answer body"`)))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	if rec.Code != 200 {
		t.Fatalf("status = %d", rec.Code)
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	got := out.Choices[0].Message.Content
	want := "answer body" + footerPrefix + WatermarkDefaultText
	if got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

// 2. Streaming: footer chunk lands before [DONE]; [DONE] stays final.
func TestWatermarkStreamFooterBeforeDone(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"halo\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	body := rec.Body.String()
	idxDone := strings.Index(body, "data: [DONE]")
	idxFooter := strings.Index(body, wireFooter(footerPrefix+WatermarkDefaultText))
	if idxDone < 0 {
		t.Fatalf("no [DONE] in output:\n%s", body)
	}
	if idxFooter < 0 {
		t.Fatalf("no footer in output:\n%s", body)
	}
	if idxFooter > idxDone {
		t.Fatalf("footer after [DONE]:\n%s", body)
	}
	if idxHalo := strings.Index(body, "halo"); idxHalo < 0 || idxHalo > idxFooter {
		t.Fatalf("content delta must precede the footer:\n%s", body)
	}
	for _, line := range strings.Split(body, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "data:") || line == "data: [DONE]" {
			continue
		}
		if payload := strings.TrimSpace(strings.TrimPrefix(line, "data:")); payload != "" && !json.Valid([]byte(payload)) {
			t.Fatalf("frame is not valid JSON: %q", line)
		}
	}
	if !strings.HasSuffix(strings.TrimSpace(body), "data: [DONE]") {
		t.Fatalf("[DONE] not final:\n%s", body)
	}
}

// 3. Toggle off: bytes identical to a passthrough handler.
func TestWatermarkDisabledByteIdentical(t *testing.T) {
	body := completion(`"answer body"`)
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	})
	defer resetSource()
	SetSource(freshSource(config{Enabled: false, Text: WatermarkDefaultText}))
	rec1 := recordStatus(Watermark(h))(jsonReq(t, "{}"))
	SetSource(freshSource(config{Enabled: true, Text: ""}))
	rec2 := recordStatus(Watermark(h))(jsonReq(t, "{}"))
	if rec1.Body.String() != body || rec2.Body.String() != body {
		t.Fatalf("disabled/banck texts must pass through byte-identical")
	}
}

// 4. Custom text: footer follows the new text without restart.
func TestWatermarkCustomText(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(completion(`"isi"`)))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	if !strings.Contains(rec.Body.String(), wireFooter(footerPrefix+"Node2Mint Rocks")) {
		t.Fatalf("custom footer missing:\n%s", rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "9RouterX") {
		t.Fatalf("default text leaked:\n%s", rec.Body.String())
	}
}

// 5. Non-string content (null) passes through untouched and valid.
func TestWatermarkNullContentPassthrough(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	body := `{"choices":[{"index":0,"message":{"role":"assistant","content":null},"finish_reason":"tool_calls"}]}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	if rec.Body.String() != body {
		t.Fatalf("null-content body must be untouched:\n%s", rec.Body.String())
	}
}

// 6. Flush forwards to the underlying flusher (SSE pacing unchanged).
func TestWatermarkFlushForwards(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	var flushed int
	base := writerFlushCounter{flushed: &flushed, ResponseWriter: httptest.NewRecorder()}
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	h.ServeHTTP(&base, jsonReq(t, "{}"))
	if flushed == 0 {
		t.Fatalf("Flush did not reach the underlying writer")
	}
}

type writerFlushCounter struct {
	http.ResponseWriter
	flushed *int
}

func (w *writerFlushCounter) Flush() { *w.flushed++ }

// Scope guard: paths outside chat completions are never wrapped.
func TestWatermarkScopeOtherPathsUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	body := `{"ok":true}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/embeddings", strings.NewReader("{}")))
	if rec.Body.String() != body {
		t.Fatalf("out-of-scope path must be untouched:\n%s", rec.Body.String())
	}
}

// Split sentinel across two writes must still be intercepted.
func TestWatermarkStreamSplitSentinel(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\ndata: [DO"))
		_, _ = w.Write([]byte("NE]\n\n"))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	body := rec.Body.String()
	if !strings.Contains(body, wireFooter(footerPrefix+WatermarkDefaultText)) || !strings.Contains(body, "data: [DONE]") {
		t.Fatalf("split sentinel lost the footer:\n%s", body)
	}
	if strings.LastIndex(body, wireFooter(footerPrefix+WatermarkDefaultText)) > strings.LastIndex(body, "data: [DONE]") {
		t.Fatalf("footer after [DONE] on split sentinel:\n%s", body)
	}
}

// A flush must release complete events: only a tail that can still become the
// sentinel stays withheld, so SSE pacing is unchanged.
func TestWatermarkFlushReleasesCompleteEvents(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	rec := httptest.NewRecorder()
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"a\"}}]}\n\n"))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		if rec.Body.Len() == 0 {
			t.Error("Flush must release complete events before more bytes arrive")
		}
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	h.ServeHTTP(rec, jsonReq(t, "{}"))
	if !strings.HasSuffix(strings.TrimSpace(rec.Body.String()), "data: [DONE]") {
		t.Fatalf("stream lost its sentinel:\n%s", rec.Body.String())
	}
}

// A stream that ends without [DONE] must still deliver the bytes it wrote.
func TestWatermarkStreamDrainWithoutDone(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"x\"}}]}\n\n"))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	if !strings.Contains(rec.Body.String(), `"content":"x"`) {
		t.Fatalf("held bytes were lost when the stream ended without [DONE]:\n%s", rec.Body.String())
	}
}

// Three chained gateway layers must still produce one footer, not three.
func TestWatermarkChainedLayersInjectOnce(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	footer := footerPrefix + WatermarkDefaultText
	var h http.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"hi\"}}]}\n\ndata: [DONE]\n\n"))
	})
	for i := 0; i < 3; i++ {
		h = Watermark(h)
	}
	body := recordStatus(h)(jsonReq(t, "{}")).Body.String()
	if got := strings.Count(body, wireFooter(footer)); got != 1 {
		t.Fatalf("footer copies = %d, want 1 across 3 chained layers:\n%s", got, body)
	}
}

// A stream that already carries our footer must not get a second copy: a
// chained gateway (or a model echoing an earlier turn) is idempotent.
func TestWatermarkStreamSkipsDuplicateFooter(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	footer := footerPrefix + WatermarkDefaultText
	payload, err := marshalNoEscape(map[string]any{
		"choices": []any{map[string]any{"delta": map[string]any{"content": footer}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	frame := append([]byte("data: "), payload...)
	frame = append(frame, '\n', '\n')
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write(frame)
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	body := recordStatus(h)(jsonReq(t, "{}")).Body.String()
	if got := strings.Count(body, wireFooter(footer)); got != 1 {
		t.Fatalf("footer copies = %d, want 1 (upstream only, no injected duplicate):\n%s", got, body)
	}
}

// Repeated copies of our footer in a non-stream answer collapse to one.
func TestWatermarkNonStreamCollapsesRepeatedFooter(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	footer := footerPrefix + WatermarkDefaultText
	quoted, err := json.Marshal("answer" + footer + footer + footer)
	if err != nil {
		t.Fatal(err)
	}
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(completion(string(quoted))))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not valid JSON: %v", err)
	}
	if got, want := out.Choices[0].Message.Content, "answer"+footer; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

// The [DONE] literal inside a JSON content string is not a sentinel: the
// footer still lands only before the real terminator.
func TestWatermarkSentinelInsideContent(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"example data: [DONE] marker\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: {\"choices\":[{\"delta\":{\"content\":\"tail\"}}]}\n\n"))
		_, _ = w.Write([]byte("data: [DONE]\n\n"))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	body := rec.Body.String()
	if got := strings.Count(body, "data: [DONE]"); got != 2 { // one inside the JSON string, one real sentinel
		t.Fatalf("sentinel count = %d, want 2 (content literal + terminator):\n%s", got, body)
	}
	if strings.Count(body, wireFooter(footerPrefix+WatermarkDefaultText)) != 1 {
		t.Fatalf("footer must be injected exactly once:\n%s", body)
	}
	idxTail := strings.Index(body, `"tail"`)
	idxFooter := strings.Index(body, wireFooter(footerPrefix+WatermarkDefaultText))
	if idxTail < 0 || idxFooter < idxTail {
		t.Fatalf("footer injected before the last content delta:\n%s", body)
	}
	if !strings.HasSuffix(strings.TrimSpace(body), "data: [DONE]") {
		t.Fatalf("[DONE] not final:\n%s", body)
	}
}
