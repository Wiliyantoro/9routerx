package middleware

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func decodeCompletionContent(t *testing.T, body []byte) string {
	t.Helper()
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("response not valid JSON: %v (%s)", err, body)
	}
	if len(out.Choices) == 0 {
		t.Fatalf("no choices in response: %s", body)
	}
	return out.Choices[0].Message.Content
}

func runNonStream(t *testing.T, cfg config, body string) []byte {
	t.Helper()
	SetSource(freshSource(cfg))
	h := Watermark(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(body))
	}))
	rec := recordStatus(h)(jsonReq(t, "{}"))
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	return rec.Body.Bytes()
}

// PR-3: with the strip toggle on, a provider footer at the end of the content
// is removed before the 9RouterX footer is injected — the final content ends
// with the 9RouterX footer only.
func TestWatermarkNonStreamStripsProviderFooter(t *testing.T) {
	defer resetSource()
	cfg := config{Enabled: true, Text: "9RX Footer", StripProviders: true}
	body := completion(`"The answer.\n\n---\n*Generated with ExampleTool*"`)
	got := decodeCompletionContent(t, runNonStream(t, cfg, body))
	want := "The answer." + footerPrefix + "9RX Footer"
	if got != want {
		t.Fatalf("content = %q, want %q (provider footer stripped, 9RX footer only)", got, want)
	}
	if bytes.Contains([]byte(got), []byte("Generated with")) {
		t.Fatalf("provider footer text survived: %q", got)
	}
}

// When the provider footer is the only thing before our footer, the stripped
// content is just the answer part plus our footer (no leading blank lines from
// the removed separator).
func TestWatermarkNonStreamStripsBareProviderFooterLine(t *testing.T) {
	defer resetSource()
	cfg := config{Enabled: true, Text: "9RX Footer", StripProviders: true}
	body := completion(`"The answer.\n*Generated with ExampleTool*"`)
	got := decodeCompletionContent(t, runNonStream(t, cfg, body))
	want := "The answer." + footerPrefix + "9RX Footer"
	if got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

// With strip disabled the provider footer is kept and our footer is appended
// after it (the pre-existing behaviour).
func TestWatermarkNonStreamKeepsProviderFooterWhenStripDisabled(t *testing.T) {
	defer resetSource()
	cfg := config{Enabled: true, Text: "9RX Footer", StripProviders: false}
	body := completion(`"The answer.\n\n---\n*Generated with ExampleTool*"`)
	got := decodeCompletionContent(t, runNonStream(t, cfg, body))
	want := "The answer.\n\n---\n*Generated with ExampleTool*" + footerPrefix + "9RX Footer"
	if got != want {
		t.Fatalf("content = %q, want both footers when strip is off: %q", got, want)
	}
}

// Content without a recognised provider footer must be byte-identical with the
// strip toggle on and off (regression guard).
func TestWatermarkNonStreamPlainContentByteIdentical(t *testing.T) {
	defer resetSource()
	body := completion(`"plain answer with --- a rule\nand more text"`)
	off := runNonStream(t, config{Enabled: true, Text: "9RX Footer", StripProviders: false}, body)
	on := runNonStream(t, config{Enabled: true, Text: "9RX Footer", StripProviders: true}, body)
	if !bytes.Equal(off, on) {
		t.Fatalf("plain content changed when strip is enabled:\noff: %s\non:  %s", off, on)
	}
	if got, want := decodeCompletionContent(t, on), "plain answer with --- a rule\nand more text"+footerPrefix+"9RX Footer"; got != want {
		t.Fatalf("content = %q, want %q", got, want)
	}
}

// A provider footer appended after an existing 9RouterX footer is stripped and
// the 9RouterX footer is not duplicated.
func TestWatermarkNonStreamStripsProviderFooterAfterOwnFooter(t *testing.T) {
	defer resetSource()
	cfg := config{Enabled: true, Text: "9RX Footer", StripProviders: true}
	body := completion(`"The answer.\n\n---\n9RX Footer\n\n---\n*Generated with ExampleTool*"`)
	got := decodeCompletionContent(t, runNonStream(t, cfg, body))
	want := "The answer." + footerPrefix + "9RX Footer"
	if got != want {
		t.Fatalf("content = %q, want a single 9RX footer after stripping the provider footer", got)
	}
}
