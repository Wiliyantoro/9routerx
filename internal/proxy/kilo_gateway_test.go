// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxy

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// TestKiloGatewayAnonymousHeaderOmitted pins the kilo-gateway lane against the
// live-verified upstream behaviour (2026-12-22): the gateway answers anonymous
// requests, so an empty key must omit Authorization, while a user-supplied key
// still rides along for the paid auto tiers.
func TestKiloGatewayAnonymousHeaderOmitted(t *testing.T) {
	entry, ok := providers.KnownProviders["kilo-gateway"]
	if !ok {
		t.Fatal("expected KnownProviders to contain 'kilo-gateway'")
	}
	if entry.NoAuth {
		t.Fatal("kilo-gateway must not be NoAuth: the paid tiers still accept a key")
	}
	if !entry.AuthOptional {
		t.Fatal("kilo-gateway must be AuthOptional")
	}

	for _, tc := range []struct {
		name string
		key  string
		want string
	}{
		{"anonymous omits Authorization", "", ""},
		{"supplied key is preserved", "sk-user-key", "Bearer sk-user-key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got string
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Header.Get("Authorization")
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()

			cfg := entry
			cfg.BaseURL = server.URL
			resp, err := ForwardOpenAI(WithAllowLoopback(t.Context()), server.Client(), &cfg, tc.key, []byte(`{}`), false)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			if got != tc.want {
				t.Errorf("Authorization = %q, want %q", got, tc.want)
			}
		})
	}
}
