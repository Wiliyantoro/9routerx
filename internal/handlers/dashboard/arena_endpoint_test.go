// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import "testing"

func TestArenaChatEndpoint(t *testing.T) {
	cases := []struct {
		base string
		want string
	}{
		{"https://api.openai.com/v1/chat/completions", "https://api.openai.com/v1/chat/completions"},
		{"https://api.openai.com/v1/chat/completions/", "https://api.openai.com/v1/chat/completions"},
		{"https://api.openai.com/v1", "https://api.openai.com/v1/chat/completions"},
		{"https://api.openai.com/v1/", "https://api.openai.com/v1/chat/completions"},
		{"https://host", "https://host/v1/chat/completions"},
		{"https://host/", "https://host/v1/chat/completions"},
	}
	for _, tc := range cases {
		if got := arenaChatEndpoint(tc.base); got != tc.want {
			t.Errorf("arenaChatEndpoint(%q) = %q, want %q", tc.base, got, tc.want)
		}
	}
}
