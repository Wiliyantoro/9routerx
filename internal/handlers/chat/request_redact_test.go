// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"strings"
	"testing"
)

// TestRedactRequestDetail_OffKeepsPayload pins the default: with redaction off
// the payload is stored complete and byte-identical.
func TestRedactRequestDetail_OffKeepsPayload(t *testing.T) {
	payload := `{"auth":"Bearer sk-live-abc123","api_key":"sk-secret-999","email":"a@b.com"}`
	if got := RedactRequestDetail(payload, RedactionOff); got != payload {
		t.Errorf("off preset changed the payload:\n got  %s\n want %s", got, payload)
	}
}

// TestRedactRequestDetail_Bearer masks a bearer token while leaving the rest.
func TestRedactRequestDetail_Bearer(t *testing.T) {
	payload := `{"auth":"Bearer sk-live-abc123","other":"x"}`
	got := RedactRequestDetail(payload, RedactionBearer)
	if strings.Contains(got, "sk-live-abc123") {
		t.Errorf("bearer value not masked: %s", got)
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Errorf("no [REDACTED] marker: %s", got)
	}
	if !strings.Contains(got, `"other":"x"`) {
		t.Errorf("unrelated field altered: %s", got)
	}
}

// TestRedactRequestDetail_APIKey masks api_key / api-key values.
func TestRedactRequestDetail_APIKey(t *testing.T) {
	payload := `{"api_key":"sk-secret-999","other":"y"}`
	got := RedactRequestDetail(payload, RedactionAPIKey)
	if strings.Contains(got, "sk-secret-999") {
		t.Errorf("api_key not masked: %s", got)
	}
	if !strings.Contains(got, `[REDACTED]`) {
		t.Errorf("no [REDACTED] marker: %s", got)
	}
}

// TestRedactRequestDetail_Email masks email addresses.
func TestRedactRequestDetail_Email(t *testing.T) {
	payload := `{"user":"john.doe@example.com","other":"z"}`
	got := RedactRequestDetail(payload, RedactionEmail)
	if strings.Contains(got, "john.doe@example.com") {
		t.Errorf("email not masked: %s", got)
	}
}

// TestRedactionPresetFromEnv pins the env parsing.
func TestRedactionPresetFromEnv(t *testing.T) {
	if got := redactionPresetFromEnv(""); got != RedactionOff {
		t.Errorf("empty env = %q, want off", got)
	}
	for _, v := range []string{"bearer", "api-key", "email"} {
		if got := redactionPresetFromEnv(v); got != RedactionPreset(v) {
			t.Errorf("env %q = %q, want %q", v, got, v)
		}
	}
	if got := redactionPresetFromEnv("bogus"); got != RedactionOff {
		t.Errorf("bogus env = %q, want off", got)
	}
}
