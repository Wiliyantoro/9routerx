// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleBypassRequestAssistantBraceIsNaming(t *testing.T) {
	body := []byte(`{"model":"m","messages":[{"role":"user","content":"hi"},{"role":"assistant","content":"{"}]}`)
	rec := httptest.NewRecorder()

	if !handleBypassRequest(rec, body, "m", false) {
		t.Fatal("bypass not handled")
	}
	if got := rec.Body.String(); !strings.Contains(got, "isNewTopic") {
		t.Fatalf("assistant brace did not produce naming response: %s", got)
	}
}
