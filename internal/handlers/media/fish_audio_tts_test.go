// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package media

import (
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

// fish-audio's BaseURL is already the TTS endpoint. Without an explicit
// TTSURL the generic join appends /v1/audio/speech to it and targets a path
// that does not exist upstream.
func TestFishAudioTTSURLIsNotJoinedTwice(t *testing.T) {
	cfg, ok := providers.KnownProviders["fish-audio"]
	if !ok {
		t.Fatal("fish-audio provider config missing")
	}

	got := resolveTTSURL(&cfg, strings.TrimRight(cfg.BaseURL, "/"), false)
	if got != cfg.TTSURL {
		t.Fatalf("TTS target = %q, want the configured TTSURL %q", got, cfg.TTSURL)
	}
	if strings.Contains(got, "/tts/v1/audio/speech") {
		t.Errorf("TTS target %q doubles the endpoint path", got)
	}
}
