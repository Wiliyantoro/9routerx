// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package config

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// TestLoadJWTSecret_RejectsWeakSecret pins the F-J1 fix: an operator-set
// JWT_SECRET below the 16-byte (128-bit) floor is rejected (returns empty, which
// makes the gateway generate a strong random secret instead) rather than being
// used verbatim for HS256 signing.
func TestLoadJWTSecret_RejectsWeakSecret(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret") // 6 bytes — far below the floor
	got := loadJWTSecret(nil, t.TempDir())
	if got == "secret" {
		t.Fatal("weak JWT_SECRET was used verbatim; want it rejected so a strong random secret is generated")
	}
}

// TestLoadJWTSecret_AcceptsStrongSecret pins that a sufficiently long
// operator-set secret is honoured (an operator who deliberately sets a 16+ byte
// secret keeps control of it).
func TestLoadJWTSecret_AcceptsStrongSecret(t *testing.T) {
	strong := "this-is-a-strong-secret-key!!" // 29 bytes — above the 16-byte floor
	t.Setenv("JWT_SECRET", strong)
	got := loadJWTSecret(nil, t.TempDir())
	if got != strong {
		t.Fatalf("strong JWT_SECRET not honoured: got %d bytes, want the %d-byte secret verbatim", len(got), len(strong))
	}
}

// An empty secret file must not become the signing key, and it must not be
// overwritten either: the operator controls that file's permissions.
func TestLoadJWTSecret_RefusesEmptyFile(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	path := filepath.Join(dir, "jwt-secret")
	if err := os.WriteFile(path, []byte("  \n"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadJWTSecret(nil, dir); got != "" {
		t.Fatalf("empty secret file yielded a key of %d bytes; want fail-closed", len(got))
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "  \n" {
		t.Fatalf("empty secret file was rewritten: %q", data)
	}
}

// A generated secret must be the one persisted in the file, so every process
// that reloads the configuration signs with the same key.
func TestLoadJWTSecret_PersistsGeneratedKey(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	got := loadJWTSecret(nil, dir)
	if got == "" {
		t.Fatal("no secret generated for a missing secret file")
	}
	data, err := os.ReadFile(filepath.Join(dir, "jwt-secret"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(data)) != got {
		t.Fatal("returned key differs from the persisted key")
	}
	if again := loadJWTSecret(nil, dir); again != got {
		t.Fatal("second load did not reuse the persisted key")
	}
}

// An existing but weak or placeholder secret file must not become the signing
// key, and must not be rewritten either.
func TestLoadJWTSecret_RefusesWeakFile(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	for _, tt := range []struct {
		name    string
		content string
	}{
		{"short", "secret"},
		{"placeholder", sampleJWTSecret},
		{"below floor", strings.Repeat("a", minJWTSecretBytes-1)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "jwt-secret")
			if err := os.WriteFile(path, []byte(tt.content), 0600); err != nil {
				t.Fatal(err)
			}
			if got := loadJWTSecret(nil, dir); got != "" {
				t.Fatalf("weak secret file yielded a key of %d bytes; want fail-closed", len(got))
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.content {
				t.Fatalf("secret file was rewritten: %q", data)
			}
		})
	}
}

// An unreadable secret path must fail closed instead of signing with a key
// that was never persisted.
func TestLoadJWTSecret_RefusesUnreadablePath(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "jwt-secret"), 0700); err != nil {
		t.Fatal(err)
	}
	if got := loadJWTSecret(nil, dir); got != "" {
		t.Fatalf("unreadable secret path yielded a key of %d bytes; want fail-closed", len(got))
	}
}

// An empty JWT secret is a known key, so the server must refuse to boot.
func TestValidateRejectsEmptyJWTSecret(t *testing.T) {
	cfg := &Config{dataDir: t.TempDir(), JWTSecret: ""}
	err := cfg.Validate()
	if err == nil {
		t.Fatal("empty JWTSecret validated")
	}
	if !strings.Contains(err.Error(), "JWT_SECRET") {
		t.Errorf("expected the error to name JWT_SECRET, got %q", err.Error())
	}
}

// An existing non-empty file keeps its exact bytes as the key, whitespace
// included, so upgrading does not silently rotate the signing key.
func TestLoadJWTSecret_ReusesFileVerbatim(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	pinned := "pinned-secret-0123456789\n"
	if err := os.WriteFile(filepath.Join(dir, "jwt-secret"), []byte(pinned), 0600); err != nil {
		t.Fatal(err)
	}
	if got := loadJWTSecret(nil, dir); got != pinned {
		t.Fatalf("file secret identity changed: got %q, want %q", got, pinned)
	}
}

// Concurrent first boots must agree on one key: the loser of the publish race
// adopts the committed file instead of signing with its own unpersisted key.
func TestLoadJWTSecret_ConcurrentBootsAgree(t *testing.T) {
	t.Setenv("JWT_SECRET", "")
	dir := t.TempDir()
	const n = 8
	results := make([]string, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			results[i] = loadJWTSecret(nil, dir)
		}(i)
	}
	close(start)
	wg.Wait()
	for i, got := range results {
		if got == "" || got != results[0] {
			t.Fatalf("boot %d got %q, want the same non-empty key as boot 0 (%q)", i, got, results[0])
		}
	}
}
