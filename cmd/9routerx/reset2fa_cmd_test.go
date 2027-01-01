// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// A non-object value is exactly what reset-2fa must repair; reading it as
// "nothing enrolled" is what left the login gate permanently blocked.
func TestTOTPEnrollmentCleared(t *testing.T) {
	cases := []struct {
		in   any
		want bool
	}{
		{nil, true},
		{map[string]any{"enabled": false}, true},
		{map[string]any{}, true},
		{map[string]any{"enabled": true}, false},
		{map[string]any{"secret": "JBSWY3DPEHPK3PXP"}, false},
		{map[string]any{"enabled": false, "backupCodes": []any{"hash"}}, false},
		// Present fields of the wrong type are malformed, not "off": reset-2fa
		// must repair them, because readTOTPConfig rejects the object.
		{map[string]any{"enabled": false, "secret": 123}, false},
		{map[string]any{"backupCodes": "not-a-list"}, false},
		{map[string]any{"enrolledAt": 123}, false},
		{"broken", false},
		{float64(1), false},
	}
	for _, c := range cases {
		if got := totpEnrollmentCleared(c.in); got != c.want {
			t.Errorf("totpEnrollmentCleared(%#v) = %v, want %v", c.in, got, c.want)
		}
	}
}

// The dashboard stores the bcrypt hash under "password"; reading the old
// "dashboardPasswordHash" key made reset-2fa refuse on every real install.
func TestDashboardPasswordHash(t *testing.T) {
	raw := map[string]any{"password": "$2a$10$abcdef", "dashboardPasswordHash": "stale"}
	if got := dashboardPasswordHash(raw); got != "$2a$10$abcdef" {
		t.Fatalf("dashboardPasswordHash = %q, want the \"password\" value", got)
	}
	if got := dashboardPasswordHash(map[string]any{}); got != "" {
		t.Fatalf("dashboardPasswordHash(empty) = %q, want empty", got)
	}
	if got := dashboardPasswordHash(map[string]any{"password": 42}); got != "" {
		t.Fatalf("dashboardPasswordHash(non-string) = %q, want empty", got)
	}
}

// Piped input stays supported: automation feeds the password on stdin, and the
// read must not require a terminal.
func TestReadPasswordFromPipe(t *testing.T) {
	f, err := os.CreateTemp(t.TempDir(), "password")
	if err != nil {
		t.Fatalf("temp file: %v", err)
	}
	defer f.Close()
	if _, err := f.WriteString("hunter2\n"); err != nil {
		t.Fatalf("write: %v", err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatalf("seek: %v", err)
	}

	password, err := readPassword(f)
	if err != nil {
		t.Fatalf("readPassword: %v", err)
	}
	if strings.TrimSpace(password) != "hunter2" {
		t.Fatalf("password = %q, want hunter2", password)
	}
}

// The reset runs under the settings write lock against the row as it is: a
// password rotation or new enrollment that landed while the prompt was open
// must stop it, and unrelated settings must survive.
func TestApplyTOTPReset(t *testing.T) {
	t.Run("clears enrollment and keeps other settings", func(t *testing.T) {
		totp := map[string]any{"enabled": true, "secret": "JBSWY3DPEHPK3PXP"}
		existing := map[string]any{
			"password": "hash-1",
			"totp":     totp,
			"model":    "keep",
		}
		changed, err := applyTOTPReset(existing, "hash-1", totp)
		if err != nil {
			t.Fatalf("applyTOTPReset: %v", err)
		}
		if !changed {
			t.Fatal("changed = false, want true")
		}
		blob, err := json.Marshal(existing["totp"])
		if err != nil {
			t.Fatalf("marshal totp: %v", err)
		}
		var stored any
		if err := json.Unmarshal(blob, &stored); err != nil {
			t.Fatalf("unmarshal totp: %v", err)
		}
		if !totpEnrollmentCleared(stored) {
			t.Fatalf("totp = %s, want cleared", blob)
		}
		if existing["model"] != "keep" {
			t.Fatalf("unrelated setting lost: %#v", existing["model"])
		}
	})
	t.Run("already cleared", func(t *testing.T) {
		existing := map[string]any{"password": "hash-1", "totp": map[string]any{"enabled": false}}
		changed, err := applyTOTPReset(existing, "hash-1", existing["totp"])
		if err != nil || changed {
			t.Fatalf("changed=%v err=%v, want false, nil", changed, err)
		}
	})
	t.Run("password changed while prompting", func(t *testing.T) {
		existing := map[string]any{
			"password": "hash-2",
			"totp":     map[string]any{"enabled": true, "secret": "JBSWY3DPEHPK3PXP"},
		}
		changed, err := applyTOTPReset(existing, "hash-1", existing["totp"])
		if err == nil {
			t.Fatal("applyTOTPReset accepted a stale password hash")
		}
		if changed {
			t.Fatal("changed = true on refusal")
		}
		if totpEnrollmentCleared(existing["totp"]) {
			t.Fatal("enrollment cleared after refusal")
		}
	})
	t.Run("enrollment changed while prompting", func(t *testing.T) {
		observed := map[string]any{"enabled": true, "secret": "OLD"}
		existing := map[string]any{
			"password": "hash-1",
			"totp":     map[string]any{"enabled": true, "secret": "NEW"},
		}
		changed, err := applyTOTPReset(existing, "hash-1", observed)
		if err == nil {
			t.Fatal("applyTOTPReset accepted a stale enrollment snapshot")
		}
		if changed || totpEnrollmentCleared(existing["totp"]) {
			t.Fatal("reset applied after enrollment changed")
		}
	})
}
