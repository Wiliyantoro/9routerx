// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import "testing"

// TestResponsesRecoveryEnvName pins the exact env knob spelling. The repo's
// convention is a 9ROUTERX_ prefix on every operator knob (AGENTS.md, README
// knobs table); this regression guards the A3 gate against drifting off it —
// the original bug shipped as ROUTERX_RESPONSES_RECOVERY (missing the 9), which
// silently orphaned the feature from the documented config surface.
func TestResponsesRecoveryEnvName(t *testing.T) {
	cases := []struct {
		env  string
		want bool
	}{
		{"", false},  // unset / empty = default OFF
		{"0", false}, // explicit off
		{"1", true},  // canonical 9ROUTERX_ spelling enables
	}
	for _, tc := range cases {
		t.Setenv("9ROUTERX_RESPONSES_RECOVERY", tc.env)
		if got := responsesRecoveryEnabled(); got != tc.want {
			t.Errorf("9ROUTERX_RESPONSES_RECOVERY=%q -> enabled=%v, want %v", tc.env, got, tc.want)
		}
	}
	// The typo'd spelling must NOT enable the feature — that is the whole point
	// of pinning the name.
	t.Setenv("9ROUTERX_RESPONSES_RECOVERY", "")
	t.Setenv("ROUTERX_RESPONSES_RECOVERY", "1")
	if responsesRecoveryEnabled() {
		t.Error("typo'd ROUTERX_RESPONSES_RECOVERY=1 enabled the feature; only the 9ROUTERX_-prefixed name must work")
	}
}
