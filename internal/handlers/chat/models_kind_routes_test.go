// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestHandleModelLookupVersionedKinds pins that /v1/models/{kind} resolves the
// same kinds the bare kind listing handles. systemone and rerank used to 404
// here while /v1/models/systemone worked, because the slug map lagged the
// HandleModelsByKind switch; video had no surface at all.
func TestHandleModelLookupVersionedKinds(t *testing.T) {
	h := NewChatHandler(nil)
	for _, kind := range []string{"systemone", "rerank", "video"} {
		req := httptest.NewRequest(http.MethodGet, "/v1/models/"+kind, nil)
		rec := httptest.NewRecorder()
		h.HandleModelLookup(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("/v1/models/%s status = %d, want 200: %s", kind, rec.Code, rec.Body.String())
			continue
		}
		var out struct {
			Data []map[string]any `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Errorf("/v1/models/%s decode: %v", kind, err)
			continue
		}
		if len(out.Data) == 0 {
			t.Errorf("/v1/models/%s returned no providers", kind)
		}
	}
}

// TestKindEndpointVideo pins the video lane's advertised route: the provider
// registry declares VideoURL and the router serves /v1/videos/generations.
func TestKindEndpointVideo(t *testing.T) {
	if got := kindEndpoint("video"); got != "/v1/videos/generations" {
		t.Errorf("kindEndpoint(video) = %q, want %q", got, "/v1/videos/generations")
	}
}
