package media

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// GS-04: models.json is written 0600 and an existing loose file is tightened.
func TestWritePiConfigTightensPermissions(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "models.json")
	if err := os.WriteFile(path, []byte("{}"), 0o644); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if err := writePiConfig(path, map[string]any{"providers": map[string]any{}}); err != nil {
		t.Fatalf("writePiConfig: %v", err)
	}
	if runtime.GOOS == "windows" {
		return // chmod cannot express 0600 on Windows
	}
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := fi.Mode().Perm(); perm != 0o600 {
		t.Fatalf("models.json mode = %o, want 600", perm)
	}
}

// GS-05: config.yaml is written 0600 and the default profile dir is 0700.
func TestWriteHermesConfigPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "profile")
	home := hermesHome{Dir: dir, ConfigPath: filepath.Join(dir, "config.yaml"), EnvPath: filepath.Join(dir, ".env"), IsDefault: true}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("seed dir: %v", err)
	}
	if err := os.WriteFile(home.ConfigPath, []byte("model: x\n"), 0o644); err != nil {
		t.Fatalf("seed config: %v", err)
	}
	if err := writeHermesConfig(home, "model: y\n"); err != nil {
		t.Fatalf("writeHermesConfig: %v", err)
	}
	if runtime.GOOS == "windows" {
		return
	}
	cfi, err := os.Stat(home.ConfigPath)
	if err != nil {
		t.Fatalf("stat config: %v", err)
	}
	if perm := cfi.Mode().Perm(); perm != 0o600 {
		t.Fatalf("config.yaml mode = %o, want 600", perm)
	}
	dfi, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat dir: %v", err)
	}
	if perm := dfi.Mode().Perm(); perm != 0o700 {
		t.Fatalf("profile dir mode = %o, want 700", perm)
	}
}
