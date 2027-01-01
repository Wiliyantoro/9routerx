// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

func TestMultimodalPathKeepsVideoSubpath(t *testing.T) {
	cfg := &providers.ProviderConfig{
		BaseURL:  "https://api.example.com/v1/chat/completions",
		ImageURL: "https://img.example.com/generate",
		VideoURL: "https://video.example.com/v1/videos/",
	}
	cases := map[string]string{
		"/videos/generations": "https://video.example.com/v1/videos/generations",
		"/videos/edits":       "https://video.example.com/v1/videos/edits",
		"/videos/extensions":  "https://video.example.com/v1/videos/extensions",
		"/images/generations": "https://img.example.com/generate",
		"/audio/speech":       "https://api.example.com/v1/audio/speech",
	}
	for path, want := range cases {
		if got := multimodalPath(cfg, path); got != want {
			t.Errorf("multimodalPath(%q) = %q, want %q", path, got, want)
		}
	}
}
