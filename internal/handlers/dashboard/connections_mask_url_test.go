package dashboard

import (
	"strings"
	"testing"
)

// TestMaskURLUserInfo: a URL the parser rejects must still have its userinfo
// stripped, otherwise a malformed proxy URL leaks its password to the
// dashboard.
func TestMaskURLUserInfo(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		secrets []string
	}{
		{
			name:    "valid userinfo masked",
			in:      "https://user:pass@proxy.example:8080",
			want:    "https://%2A%2A%2A@proxy.example:8080",
			secrets: []string{"user", "pass"},
		},
		{
			name: "no userinfo unchanged",
			in:   "https://proxy.example:8080",
			want: "https://proxy.example:8080",
		},
		{
			name: "empty unchanged",
			in:   "",
			want: "",
		},
		{
			name:    "malformed port",
			in:      "https://user:pass@host:bad",
			want:    "https://host:bad",
			secrets: []string{"user", "pass"},
		},
		{
			name:    "malformed escape",
			in:      "https://user:pass@host/%zz",
			want:    "https://host/%zz",
			secrets: []string{"user", "pass"},
		},
		{
			name:    "missing bracket",
			in:      "http://user:pass@[::1",
			want:    "http://[::1",
			secrets: []string{"user", "pass"},
		},
		{
			name:    "malformed host without scheme",
			in:      "user:pass@host\x7f",
			want:    "***",
			secrets: []string{"user", "pass"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := maskURLUserInfo(tt.in)
			if got != tt.want {
				t.Fatalf("maskURLUserInfo(%q) = %q, want %q", tt.in, got, tt.want)
			}
			for _, s := range tt.secrets {
				if strings.Contains(got, s) {
					t.Errorf("maskURLUserInfo(%q) = %q still contains %q", tt.in, got, s)
				}
			}
		})
	}
}
