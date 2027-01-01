// 9RouterX — source port and modifications by https://github.com/yanstd888/
package middleware

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/models"
)

type fakeConnReader struct {
	conns    []*models.ProviderConnection
	err      error
	asked    string
	allCalls int
}

func (f *fakeConnReader) GetProviderConnections(provider string, enabledOnly bool) ([]*models.ProviderConnection, error) {
	f.asked = provider
	if provider == "" {
		f.allCalls++
	}
	return f.conns, f.err
}

func conn(provider, data string) *models.ProviderConnection {
	return &models.ProviderConnection{Provider: provider, Data: data}
}

func TestProviderWindowReset(t *testing.T) {
	now := time.Date(2026, 11, 4, 9, 0, 0, 0, time.UTC)
	quotas := `{"quotas":{"session":{"remainingPercentage":90,"resetAt":"2026-11-04T14:00:00Z"},` +
		`"weekly":{"remainingPercentage":50,"resetAt":"2026-11-09T14:00:00Z"}}}`

	t.Run("nearest reported reset wins", func(t *testing.T) {
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"cx/gpt-5"}`))
		got := providerWindowReset(r, &fakeConnReader{conns: []*models.ProviderConnection{conn("codex", quotas)}}, now)
		if !got.Equal(time.Date(2026, 11, 4, 14, 0, 0, 0, time.UTC)) {
			t.Fatalf("reset = %v, want the session reset 14:00", got)
		}
	})

	t.Run("alias resolves to the canonical provider", func(t *testing.T) {
		f := &fakeConnReader{conns: []*models.ProviderConnection{conn("codex", quotas)}}
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"cx/gpt-5"}`))
		providerWindowReset(r, f, now)
		if f.asked != "codex" {
			t.Fatalf("asked for %q, want canonical codex", f.asked)
		}
	})

	t.Run("body is handed back to the handler", func(t *testing.T) {
		const body = `{"model":"cx/gpt-5","messages":[{"role":"user","content":"hi"}]}`
		r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(body))
		providerWindowReset(r, &fakeConnReader{conns: []*models.ProviderConnection{conn("codex", quotas)}}, now)
		left, err := io.ReadAll(r.Body)
		if err != nil || string(left) != body {
			t.Fatalf("body after lookup = %q, %v; want the original", left, err)
		}
	})

	t.Run("no reported window keeps the calendar path", func(t *testing.T) {
		cases := []struct {
			name  string
			conns []*models.ProviderConnection
			err   error
			model string
		}{
			{"no connections", nil, nil, "cx/gpt-5"},
			{"read error", nil, errors.New("boom"), "cx/gpt-5"},
			{"no quotas", []*models.ProviderConnection{conn("codex", `{"other":1}`)}, nil, "cx/gpt-5"},
			{"window already past", []*models.ProviderConnection{conn("codex", `{"quotas":{"session":{"resetAt":"2026-11-04T08:00:00Z"}}}`)}, nil, "cx/gpt-5"},
			{"model names no provider", []*models.ProviderConnection{conn("codex", quotas)}, nil, "gpt-5"},
			{"malformed data", []*models.ProviderConnection{conn("codex", `{not json`)}, nil, "cx/gpt-5"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				r := httptest.NewRequest("POST", "/v1/chat/completions", strings.NewReader(`{"model":"`+tc.model+`"}`))
				if got := providerWindowReset(r, &fakeConnReader{conns: tc.conns, err: tc.err}, now); !got.IsZero() {
					t.Fatalf("reset = %v, want zero (calendar fallback)", got)
				}
			})
		}
	})
}
