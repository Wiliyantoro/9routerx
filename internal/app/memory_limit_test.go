// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"strings"
	"testing"
)

// TestParseMemoryLimit pins the 9ROUTERX_GOMEMLIMIT contract: only an explicit,
// positive value produces a limit; unset, empty and malformed values leave the
// Go default untouched so existing deployments keep their behaviour.
func TestParseMemoryLimit(t *testing.T) {
	cases := []struct {
		raw     string
		want    int64
		wantErr bool
	}{
		{"", 0, false},
		{"   ", 0, false},
		{"512MiB", 512 << 20, false},
		{"1.5GiB", int64(1.5 * (1 << 30)), false},
		{"0", 0, false},
		{"-1MiB", 0, true},
		{"garbage", 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			got, err := ParseMemoryLimit(tc.raw)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ParseMemoryLimit(%q) = %d, want error", tc.raw, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseMemoryLimit(%q): %v", tc.raw, err)
			}
			if got != tc.want {
				t.Fatalf("ParseMemoryLimit(%q) = %d, want %d", tc.raw, got, tc.want)
			}
		})
	}
}

func TestParseMemoryLimitRejectsOverflow(t *testing.T) {
	_, err := ParseMemoryLimit(strings.Repeat("9", 40) + "GiB")
	if err == nil {
		t.Fatal("overflowing limit must be rejected")
	}
}
