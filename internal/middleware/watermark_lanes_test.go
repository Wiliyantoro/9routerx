package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// laneRequest builds a POST for one completion lane path.
func laneRequest(path, body string) *http.Request {
	return httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
}

// sseOut is one parsed output event frame.
type sseOut struct {
	event string
	data  map[string]any
	raw   string
}

// parseSSEOut splits a recorded SSE body into frames and decodes each data
// payload as JSON.
func parseSSEOut(t *testing.T, body string) []sseOut {
	t.Helper()
	var out []sseOut
	rest := []byte(body)
	for {
		frame, _, r, ok := splitSSEFrame(rest)
		if !ok {
			break
		}
		rest = r
		f := parseSSEFrame(frame)
		var data map[string]any
		if err := json.Unmarshal(f.data, &data); err != nil {
			t.Fatalf("frame data is not valid JSON: %q: %v", string(f.data), err)
		}
		out = append(out, sseOut{event: f.event, data: data, raw: string(frame)})
	}
	if len(strings.TrimSpace(string(rest))) > 0 {
		t.Fatalf("trailing bytes after last SSE frame: %q", string(rest))
	}
	return out
}

// 1. Claude Messages non-stream: footer appended to the last text block only.
func TestWatermarkClaudeNonStreamAppendsToLastTextBlock(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	body := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-x","content":[{"type":"text","text":"first"},{"type":"tool_use","id":"tu_1","name":"f","input":{}},{"type":"text","text":"last"}],"stop_reason":"end_turn"}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	var out struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not valid JSON: %v\n%s", err, rec.Body.String())
	}
	if len(out.Content) != 3 {
		t.Fatalf("content blocks = %d, want 3", len(out.Content))
	}
	if out.Content[0].Text != "first" {
		t.Fatalf("first text block changed: %q", out.Content[0].Text)
	}
	want := "last" + footerPrefix + "Node2Mint Rocks"
	if out.Content[2].Text != want {
		t.Fatalf("last text block = %q, want %q", out.Content[2].Text, want)
	}
	if strings.Contains(rec.Body.String(), "9RouterX") {
		t.Fatalf("default text leaked:\n%s", rec.Body.String())
	}
}

// 2. Claude Messages non-stream tool-only: no text block, body untouched.
func TestWatermarkClaudeNonStreamToolOnlyUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	body := `{"id":"msg_2","type":"message","role":"assistant","content":[{"type":"tool_use","id":"tu_1","name":"f","input":{"a":1}}],"stop_reason":"tool_use"}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	if rec.Body.String() != body {
		t.Fatalf("tool-only Claude body must be untouched:\n%s", rec.Body.String())
	}
}

const claudeTextStream = "" +
	"event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_1\",\"type\":\"message\",\"role\":\"assistant\",\"content\":[],\"model\":\"claude-x\"}}\n\n" +
	"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"text\",\"text\":\"\"}}\n\n" +
	"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"text_delta\",\"text\":\"hi\"}}\n\n" +
	"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n" +
	"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"},\"usage\":{\"output_tokens\":3}}\n\n" +
	"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"

// 3. Claude Messages stream: footer block lands right before message_delta and
// message_stop stays last.
func TestWatermarkClaudeStreamInjectsFooterBlock(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(claudeTextStream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	frames := parseSSEOut(t, rec.Body.String())
	if len(frames) != 9 {
		t.Fatalf("frames = %d, want 9 (6 upstream + 3 footer block):\n%s", len(frames), rec.Body.String())
	}
	if frames[len(frames)-1].data["type"] != "message_stop" {
		t.Fatalf("last frame = %v, want message_stop", frames[len(frames)-1].data["type"])
	}
	msgDelta := -1
	for i, f := range frames {
		if f.data["type"] == "message_delta" {
			msgDelta = i
			break
		}
	}
	if msgDelta < 3 {
		t.Fatalf("message_delta not found or too early: %d", msgDelta)
	}
	start, delta, stop := frames[msgDelta-3], frames[msgDelta-2], frames[msgDelta-1]
	if start.data["type"] != "content_block_start" || start.data["index"] != float64(1) {
		t.Fatalf("footer block start = %v", start.data)
	}
	block, _ := start.data["content_block"].(map[string]any)
	if block == nil || block["type"] != "text" {
		t.Fatalf("footer block start content_block = %v", start.data["content_block"])
	}
	if delta.data["type"] != "content_block_delta" || delta.data["index"] != float64(1) {
		t.Fatalf("footer delta = %v", delta.data)
	}
	d, _ := delta.data["delta"].(map[string]any)
	if d == nil || d["type"] != "text_delta" || d["text"] != footerPrefix+"Node2Mint Rocks" {
		t.Fatalf("footer delta payload = %v", delta.data["delta"])
	}
	if stop.data["type"] != "content_block_stop" || stop.data["index"] != float64(1) {
		t.Fatalf("footer block stop = %v", stop.data)
	}
	// The original text delta is untouched.
	if !strings.Contains(rec.Body.String(), `"text":"hi"`) {
		t.Fatalf("original text delta missing:\n%s", rec.Body.String())
	}
}

// 4. Claude Messages stream tool-only: no text delta, stream untouched.
func TestWatermarkClaudeStreamToolOnlyUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	stream := "" +
		"event: message_start\ndata: {\"type\":\"message_start\",\"message\":{\"id\":\"msg_2\",\"type\":\"message\",\"role\":\"assistant\",\"content\":[]}}\n\n" +
		"event: content_block_start\ndata: {\"type\":\"content_block_start\",\"index\":0,\"content_block\":{\"type\":\"tool_use\",\"id\":\"tu_1\",\"name\":\"f\",\"input\":{}}}\n\n" +
		"event: content_block_delta\ndata: {\"type\":\"content_block_delta\",\"index\":0,\"delta\":{\"type\":\"input_json_delta\",\"partial_json\":\"{\\\"a\\\":1}\"}}\n\n" +
		"event: content_block_stop\ndata: {\"type\":\"content_block_stop\",\"index\":0}\n\n" +
		"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"tool_use\"}}\n\n" +
		"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(stream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	if rec.Body.String() != stream {
		t.Fatalf("tool-only Claude stream must be untouched:\n%s", rec.Body.String())
	}
}

// 5. Frames split across writes are reassembled before inspection.
func TestWatermarkClaudeStreamSplitFrames(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Split OK"}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		for i := 0; i < len(claudeTextStream); i += 7 {
			end := i + 7
			if end > len(claudeTextStream) {
				end = len(claudeTextStream)
			}
			_, _ = w.Write([]byte(claudeTextStream[i:end]))
		}
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	frames := parseSSEOut(t, rec.Body.String())
	if len(frames) != 9 {
		t.Fatalf("split stream frames = %d, want 9:\n%s", len(frames), rec.Body.String())
	}
	found := false
	for _, f := range frames {
		if f.data["type"] == "content_block_delta" {
			if d, _ := f.data["delta"].(map[string]any); d != nil && d["text"] == footerPrefix+"Split OK" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("footer delta missing from split stream:\n%s", rec.Body.String())
	}
}

// 6. Responses non-stream: footer appended to the message output_text part.
func TestWatermarkResponsesNonStreamAppendsOutputText(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	body := `{"id":"resp_1","object":"response","status":"completed","output":[{"id":"rs_1","type":"reasoning","summary":[]},{"id":"msg_1","type":"message","role":"assistant","content":[{"type":"output_text","annotations":[],"text":"answer"}]}]}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	var out struct {
		Output []struct {
			Type    string `json:"type"`
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
		} `json:"output"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response not valid JSON: %v\n%s", err, rec.Body.String())
	}
	if len(out.Output) != 2 || len(out.Output[1].Content) != 1 {
		t.Fatalf("unexpected output shape: %s", rec.Body.String())
	}
	want := "answer" + footerPrefix + "Node2Mint Rocks"
	if got := out.Output[1].Content[0].Text; got != want {
		t.Fatalf("output_text = %q, want %q", got, want)
	}
}

// 7. Responses non-stream tool-only: no output text, body untouched.
func TestWatermarkResponsesNonStreamNoTextUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	body := `{"id":"resp_2","object":"response","status":"completed","output":[{"id":"fc_1","type":"function_call","call_id":"c1","name":"f","arguments":"{}"}]}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	if rec.Body.String() != body {
		t.Fatalf("tool-only Responses body must be untouched:\n%s", rec.Body.String())
	}
}

const responsesTextStream = "" +
	"event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_1\",\"object\":\"response\",\"status\":\"in_progress\",\"output\":[]}}\n\n" +
	"event: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"output_index\":0,\"item\":{\"id\":\"msg_1\",\"type\":\"message\",\"content\":[],\"role\":\"assistant\"}}\n\n" +
	"event: response.content_part.added\ndata: {\"type\":\"response.content_part.added\",\"item_id\":\"msg_1\",\"output_index\":0,\"content_index\":0,\"part\":{\"type\":\"output_text\",\"annotations\":[],\"logprobs\":[],\"text\":\"\"}}\n\n" +
	"event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"item_id\":\"msg_1\",\"output_index\":0,\"content_index\":0,\"delta\":\"hel\",\"logprobs\":[]}\n\n" +
	"event: response.output_text.delta\ndata: {\"type\":\"response.output_text.delta\",\"item_id\":\"msg_1\",\"output_index\":0,\"content_index\":0,\"delta\":\"lo\",\"logprobs\":[]}\n\n" +
	"event: response.output_text.done\ndata: {\"type\":\"response.output_text.done\",\"item_id\":\"msg_1\",\"output_index\":0,\"content_index\":0,\"text\":\"hello\",\"logprobs\":[]}\n\n" +
	"event: response.content_part.done\ndata: {\"type\":\"response.content_part.done\",\"item_id\":\"msg_1\",\"output_index\":0,\"content_index\":0,\"part\":{\"type\":\"output_text\",\"annotations\":[],\"logprobs\":[],\"text\":\"hello\"}}\n\n" +
	"event: response.output_item.done\ndata: {\"type\":\"response.output_item.done\",\"output_index\":0,\"item\":{\"id\":\"msg_1\",\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"annotations\":[],\"logprobs\":[],\"text\":\"hello\"}],\"role\":\"assistant\"}}\n\n" +
	"event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_1\",\"object\":\"response\",\"status\":\"completed\",\"output\":[{\"id\":\"msg_1\",\"type\":\"message\",\"content\":[{\"type\":\"output_text\",\"annotations\":[],\"logprobs\":[],\"text\":\"hello\"}],\"role\":\"assistant\"}]}}\n\n"

// 8. Responses stream: one footer delta before done, every full-text carrier
// patched to the same final text.
func TestWatermarkResponsesStreamInjectsDeltaAndPatchesCarriers(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(responsesTextStream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	frames := parseSSEOut(t, rec.Body.String())
	if len(frames) != 10 {
		t.Fatalf("frames = %d, want 10 (9 upstream + injected delta):\n%s", len(frames), rec.Body.String())
	}
	want := "hello" + footerPrefix + "Node2Mint Rocks"
	doneIdx := -1
	for i, f := range frames {
		if f.data["type"] == "response.output_text.done" {
			doneIdx = i
		}
	}
	if doneIdx < 1 {
		t.Fatalf("output_text.done not found")
	}
	inj := frames[doneIdx-1]
	if inj.event != "response.output_text.delta" || inj.data["delta"] != footerPrefix+"Node2Mint Rocks" {
		t.Fatalf("frame before done = %v, want the injected footer delta", inj.data)
	}
	if inj.data["item_id"] != "msg_1" || inj.data["output_index"] != float64(0) || inj.data["content_index"] != float64(0) {
		t.Fatalf("injected delta target fields = %v", inj.data)
	}
	if frames[doneIdx].data["text"] != want {
		t.Fatalf("done text = %q, want %q", frames[doneIdx].data["text"], want)
	}
	partDone := frames[doneIdx+1].data
	if part, _ := partDone["part"].(map[string]any); part == nil || part["text"] != want {
		t.Fatalf("content_part.done part.text = %v, want %q", partDone["part"], want)
	}
	itemDone := frames[doneIdx+2].data
	item, _ := itemDone["item"].(map[string]any)
	content, _ := item["content"].([]any)
	part0, _ := content[0].(map[string]any)
	if part0 == nil || part0["text"] != want {
		t.Fatalf("output_item.done item.content[0].text = %v, want %q", itemDone["item"], want)
	}
	completed := frames[doneIdx+3].data
	resp, _ := completed["response"].(map[string]any)
	outArr, _ := resp["output"].([]any)
	outItem, _ := outArr[0].(map[string]any)
	outContent, _ := outItem["content"].([]any)
	outPart, _ := outContent[0].(map[string]any)
	if outPart == nil || outPart["text"] != want {
		t.Fatalf("response.completed output text = %v, want %q", completed["response"], want)
	}
	// Earlier deltas untouched.
	if !strings.Contains(rec.Body.String(), `"delta":"hel"`) || !strings.Contains(rec.Body.String(), `"delta":"lo"`) {
		t.Fatalf("original deltas changed:\n%s", rec.Body.String())
	}
}

// jsonBodyForTest encodes s as it appears inside a JSON string literal.
func jsonBodyForTest(t *testing.T, s string) string {
	t.Helper()
	b, err := marshalNoEscape(s)
	if err != nil || len(b) < 2 {
		t.Fatalf("marshal %q: %v", s, err)
	}
	return string(b[1 : len(b)-1])
}

// A Claude stream that already carries our footer must not get a second block.
func TestWatermarkClaudeStreamSkipsDuplicateFooter(t *testing.T) {
	defer resetSource()
	footer := footerPrefix + "Node2Mint Rocks"
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	payload, err := marshalNoEscape(map[string]any{
		"type": "content_block_delta", "index": 0,
		"delta": map[string]any{"type": "text_delta", "text": footer},
	})
	if err != nil {
		t.Fatal(err)
	}
	stream := "event: content_block_delta\ndata: " + string(payload) + "\n\n" +
		"event: message_delta\ndata: {\"type\":\"message_delta\",\"delta\":{\"stop_reason\":\"end_turn\"}}\n\n" +
		"event: message_stop\ndata: {\"type\":\"message_stop\"}\n\n"
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(stream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/messages", "{}"))
	if got := strings.Count(rec.Body.String(), jsonBodyForTest(t, footer)); got != 1 {
		t.Fatalf("footer copies = %d, want 1 (upstream only):\n%s", got, rec.Body.String())
	}
}

// A Responses stream whose done event already carries our footer is not
// extended a second time, and its carriers are left alone.
func TestWatermarkResponsesStreamSkipsDuplicateFooter(t *testing.T) {
	defer resetSource()
	footer := footerPrefix + "Node2Mint Rocks"
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	escaped := jsonBodyForTest(t, footer)
	stream := strings.Replace(responsesTextStream,
		`"text":"hello","logprobs":[]}`,
		`"text":"`+escaped+`","logprobs":[]}`, 1)
	if stream == responsesTextStream {
		t.Fatal("responsesTextStream fixture changed; update the replacement")
	}
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(stream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	if got := strings.Count(rec.Body.String(), escaped); got != 1 {
		t.Fatalf("footer copies = %d, want 1 (upstream only):\n%s", got, rec.Body.String())
	}
}

// 9. Native streams carry sequence_number: the injected delta takes the done
// frame's number and every later frame shifts up by one, staying increasing.
func TestWatermarkResponsesStreamShiftsSequenceNumbers(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: "Node2Mint Rocks"}))
	// Add a running sequence_number to every frame of the shared stream.
	var b strings.Builder
	rest := []byte(responsesTextStream)
	seq := 0
	for {
		frame, delim, r, ok := splitSSEFrame(rest)
		if !ok {
			break
		}
		rest = r
		f := parseSSEFrame(frame)
		obj, _ := decodeObject(f.data)
		obj["sequence_number"] = json.RawMessage(strconv.Itoa(seq))
		seq++
		newData, _ := encodeObject(obj)
		b.WriteString(string(f.rebuild(newData)))
		b.WriteByte(10)
		_ = delim
	}
	stream := b.String()
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		for i := 0; i < len(stream); i += 11 {
			end := i + 11
			if end > len(stream) {
				end = len(stream)
			}
			_, _ = w.Write([]byte(stream[i:end]))
		}
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	frames := parseSSEOut(t, rec.Body.String())
	if len(frames) != 10 {
		t.Fatalf("frames = %d, want 10", len(frames))
	}
	prev := -1.0
	for i, f := range frames {
		n, ok := f.data["sequence_number"].(float64)
		if !ok {
			t.Fatalf("frame %d has no sequence_number: %v", i, f.data)
		}
		if n <= prev {
			t.Fatalf("sequence not strictly increasing at frame %d: %v after %v", i, n, prev)
		}
		prev = n
	}
	// Injected delta duplicates the done frame's original number (5), done
	// shifts to 6, everything after shifts by one.
	inj := frames[5]
	if inj.data["type"] != "response.output_text.delta" || inj.data["delta"] != footerPrefix+"Node2Mint Rocks" || inj.data["sequence_number"] != float64(5) {
		t.Fatalf("injected delta = %v, want delta with sequence_number 5", inj.data)
	}
	if frames[6].data["type"] != "response.output_text.done" || frames[6].data["sequence_number"] != float64(6) {
		t.Fatalf("done frame = %v, want sequence_number 6", frames[6].data)
	}
	if frames[9].data["type"] != "response.completed" || frames[9].data["sequence_number"] != float64(9) {
		t.Fatalf("completed frame = %v, want sequence_number 9", frames[9].data)
	}
}

// 10. Responses stream without output text: untouched byte for byte.
func TestWatermarkResponsesStreamNoTextUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	stream := "" +
		"event: response.created\ndata: {\"type\":\"response.created\",\"response\":{\"id\":\"resp_2\",\"status\":\"in_progress\",\"output\":[]}}\n\n" +
		"event: response.output_item.added\ndata: {\"type\":\"response.output_item.added\",\"output_index\":0,\"item\":{\"id\":\"fc_1\",\"type\":\"function_call\",\"call_id\":\"c1\",\"name\":\"f\",\"arguments\":\"\"}}\n\n" +
		"event: response.function_call_arguments.done\ndata: {\"type\":\"response.function_call_arguments.done\",\"output_index\":0,\"arguments\":\"{}\"}\n\n" +
		"event: response.output_item.done\ndata: {\"type\":\"response.output_item.done\",\"output_index\":0,\"item\":{\"id\":\"fc_1\",\"type\":\"function_call\",\"call_id\":\"c1\",\"name\":\"f\",\"arguments\":\"{}\"}}\n\n" +
		"event: response.completed\ndata: {\"type\":\"response.completed\",\"response\":{\"id\":\"resp_2\",\"status\":\"completed\",\"output\":[{\"id\":\"fc_1\",\"type\":\"function_call\",\"call_id\":\"c1\",\"name\":\"f\",\"arguments\":\"{}\"}]}}\n\n"
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.WriteHeader(200)
		_, _ = w.Write([]byte(stream))
	}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, laneRequest("/v1/responses", "{}"))
	if rec.Body.String() != stream {
		t.Fatalf("no-text Responses stream must be untouched:\n%s", rec.Body.String())
	}
}

// 11. Sibling routes (count_tokens, responses/compact, embeddings) stay out of
// scope even when their bodies carry watermark-shaped fields.
func TestWatermarkLaneScopeSiblingsUntouched(t *testing.T) {
	defer resetSource()
	SetSource(freshSource(config{Enabled: true, Text: WatermarkDefaultText}))
	body := `{"content":[{"type":"text","text":"hello"}],"output":[{"type":"message","content":[{"type":"output_text","text":"hello"}]}],"choices":[{"message":{"content":"hello"}}]}`
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	for _, path := range []string{"/v1/messages/count_tokens", "/v1/responses/compact", "/v1/embeddings", "/v1/models"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, laneRequest(path, "{}"))
		if rec.Body.String() != body {
			t.Fatalf("%s must stay untouched:\n%s", path, rec.Body.String())
		}
	}
}
