package executor

import (
	"testing"

	"github.com/yanstd888/9routerx/internal/providers"
)

func TestKimiConfigStampsTelemetryHeaders(t *testing.T) {
	cfg := providers.ProviderConfig{
		BaseURL:       "https://api.kimi.com/coding/v1/chat/completions",
		StaticHeaders: map[string]string{"X-Msh-Platform": "custom"},
	}
	got := kimiConfig(&Request{Config: &cfg, ConnData: map[string]any{"deviceId": "dev-123"}}, kimiChatPath)
	if got.StaticHeaders["X-Msh-Platform"] != "custom" {
		t.Errorf("existing header was overwritten: %q", got.StaticHeaders["X-Msh-Platform"])
	}
	if got.StaticHeaders["X-Msh-Version"] != kimiAppVersion {
		t.Errorf("X-Msh-Version = %q", got.StaticHeaders["X-Msh-Version"])
	}
	if got.StaticHeaders["X-Msh-Device-Id"] != "dev-123" {
		t.Errorf("X-Msh-Device-Id = %q", got.StaticHeaders["X-Msh-Device-Id"])
	}
	if got.StaticHeaders["X-Msh-Device-Name"] == "" || got.StaticHeaders["X-Msh-Device-Model"] == "" {
		t.Error("device name/model must not be empty")
	}
	if cfg.StaticHeaders["X-Msh-Version"] != "" {
		t.Error("registry map was mutated; kimiConfig must copy")
	}
}

func TestKimiConfigUsesStableFallbackDeviceID(t *testing.T) {
	cfg := providers.ProviderConfig{BaseURL: "https://api.kimi.com/coding/v1/chat/completions"}
	got := kimiConfig(&Request{Config: &cfg}, kimiChatPath)
	if got.StaticHeaders["X-Msh-Device-Id"] != "unknown" {
		t.Errorf("X-Msh-Device-Id = %q, want unknown", got.StaticHeaders["X-Msh-Device-Id"])
	}
}
