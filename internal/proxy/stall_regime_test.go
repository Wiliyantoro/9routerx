// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package proxy

import (
	"testing"
	"time"
)

// TestResolveStallTimeoutForRegime pins the per-regime stall contract: free
// tiers get a tighter budget, premium keeps the historical default, and a
// configured per-provider value or the global env override wins in that order.
func TestResolveStallTimeoutForRegime(t *testing.T) {
	const freeBudget = 120 * time.Second
	cases := []struct {
		name     string
		regime   string
		provider int64
		want     time.Duration
	}{
		{"free default", "free", 0, freeBudget},
		{"premium default", "premium", 0, DefaultStallTimeout},
		{"unknown default", "", 0, DefaultStallTimeout},
		{"provider wins on free", "free", 90_000, 90 * time.Second},
		{"provider wins on premium", "premium", 30_000, 30 * time.Second},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("STREAM_STALL_TIMEOUT_MS", "")
			t.Setenv("9ROUTERX_STREAM_STALL_TIMEOUT_MS", "")
			t.Setenv("NINEROUTER_STREAM_STALL_TIMEOUT_MS", "")
			got := ResolveStallTimeoutForRegime(tc.regime, tc.provider)
			if got != tc.want {
				t.Fatalf("ResolveStallTimeoutForRegime(%q, %d) = %v, want %v", tc.regime, tc.provider, got, tc.want)
			}
		})
	}
}

func TestResolveStallTimeoutForRegimeEnvWins(t *testing.T) {
	t.Setenv("STREAM_STALL_TIMEOUT_MS", "15000")
	t.Setenv("9ROUTERX_STREAM_STALL_TIMEOUT_MS", "")
	t.Setenv("NINEROUTER_STREAM_STALL_TIMEOUT_MS", "")
	// Env is the global default; the per-regime resolver must not let a free
	// regime silently override an operator's explicit global setting.
	if got := ResolveStallTimeoutForRegime("free", 0); got != 15*time.Second {
		t.Fatalf("env override = %v, want 15s", got)
	}
}

func TestFreeTierStallBudgetConstant(t *testing.T) {
	if FreeTierStallBudget != 120*time.Second {
		t.Fatalf("FreeTierStallBudget = %v, want 120s", FreeTierStallBudget)
	}
}
