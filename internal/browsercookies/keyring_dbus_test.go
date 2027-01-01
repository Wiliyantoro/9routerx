//go:build !windows && !darwin

// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package browsercookies

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSecretToolLookupPreservesStoredSecret(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "secret-tool")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf ' spaced \\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	const want = " spaced \n"
	if got := secretToolLookup(context.Background(), "test-app"); got != want {
		t.Fatalf("secretToolLookup = %q, want %q", got, want)
	}
}

func TestCandidatePasswordsTriesExactKeyringSecretBeforeTrimmed(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "secret-tool")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf ' spaced \\n'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CHROME_PASS", "")

	const exact = " spaced \n"
	const trimmed = "spaced"
	exactAt, trimmedAt := -1, -1
	for i, pass := range candidatePasswords(context.Background(), filepath.Join(dir, "Cookies")) {
		switch pass {
		case exact:
			if exactAt < 0 {
				exactAt = i
			}
		case trimmed:
			if trimmedAt < 0 {
				trimmedAt = i
			}
		}
	}
	if exactAt < 0 || trimmedAt < 0 {
		t.Fatalf("candidates missing exact (%d) or trimmed (%d) secret", exactAt, trimmedAt)
	}
	if exactAt > trimmedAt {
		t.Fatalf("trimmed secret at %d tried before exact secret at %d", trimmedAt, exactAt)
	}
}
