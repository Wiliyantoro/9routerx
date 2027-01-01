// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package app

import (
	"bytes"
	jsonv1 "encoding/json"
	"fmt"
	"log"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/db"
)

func settingsRepo(t *testing.T, data string) *db.Repo {
	t.Helper()
	database, err := db.OpenDatabase(filepath.Join(t.TempDir(), "settings.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.Close() })
	if err := db.EnsureCoreSchema(database); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Exec(`INSERT INTO settings (id, data) VALUES (1, ?) ON CONFLICT(id) DO UPDATE SET data = excluded.data`, data); err != nil {
		t.Fatal(err)
	}
	return db.NewRepo(database)
}

func TestSettingSeconds(t *testing.T) {
	tests := []struct {
		name string
		in   any
		want int64
		ok   bool
	}{
		{"float64", float64(1712345678), 1712345678, true},
		{"json number", jsonv1.Number("1712345678"), 1712345678, true},
		{"int", 1712345678, 1712345678, true},
		{"int64", int64(1712345678), 1712345678, true},
		{"uint64", uint64(1712345678), 1712345678, true},
		{"fractional", 1.5, 0, false},
		{"json number fractional", jsonv1.Number("1.5"), 0, false},
		{"nan", math.NaN(), 0, false},
		{"string", "1712345678", 0, false},
		{"uint64 overflow", ^uint64(0), 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := settingSeconds(tt.in)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("settingSeconds(%#v) = (%d, %v), want (%d, %v)", tt.in, got, ok, tt.want, tt.ok)
			}
		})
	}
}

func TestRestoreSessionRevocationFloorSeedsPersistedValue(t *testing.T) {
	auth.SeedRevokedBefore(0)
	t.Cleanup(func() { auth.SeedRevokedBefore(0) })

	floor := time.Now().Add(-time.Hour).Unix()
	repo := settingsRepo(t, fmt.Sprintf(`{"sessionRevokedBefore":%d}`, floor))
	oldToken, err := auth.Sign(auth.Secret(), time.Now().Add(-2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	freshToken, err := auth.Sign(auth.Secret(), time.Now())
	if err != nil {
		t.Fatal(err)
	}

	restoreSessionRevocationFloor(repo)

	if got := auth.RevokedBefore(); got != floor {
		t.Fatalf("floor = %d, want %d", got, floor)
	}
	if auth.Verify(oldToken, auth.Secret()) {
		t.Fatal("token issued before the persisted floor still verifies")
	}
	if !auth.Verify(freshToken, auth.Secret()) {
		t.Fatal("token issued after the persisted floor was rejected")
	}
}

func TestRestoreSessionRevocationFloorFailsClosed(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantLog string
	}{
		{"corrupt settings", `{not json`, "cannot read settings"},
		{"string value", `{"sessionRevokedBefore":"1712345678"}`, "not a usable timestamp"},
		{"fractional value", `{"sessionRevokedBefore":1.5}`, "not a usable timestamp"},
		{"negative value", `{"sessionRevokedBefore":-5}`, "not a usable timestamp"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			auth.SeedRevokedBefore(0)
			t.Cleanup(func() { auth.SeedRevokedBefore(0) })

			token, err := auth.Sign(auth.Secret(), time.Now().Add(-time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			repo := settingsRepo(t, tt.data)

			var logs bytes.Buffer
			prev := log.Writer()
			log.SetOutput(&logs)
			t.Cleanup(func() { log.SetOutput(prev) })

			restoreSessionRevocationFloor(repo)

			if got := auth.RevokedBefore(); got < time.Now().Unix() {
				t.Fatalf("floor = %d, want a fail-closed value at or after now", got)
			}
			if auth.Verify(token, auth.Secret()) {
				t.Fatal("pre-existing token still verifies after an untrusted settings read")
			}
			if !strings.Contains(logs.String(), tt.wantLog) {
				t.Fatalf("log = %q, want substring %q", logs.String(), tt.wantLog)
			}
		})
	}
}

func TestRestoreSessionRevocationFloorWithoutValueDoesNotRevoke(t *testing.T) {
	auth.SeedRevokedBefore(0)
	t.Cleanup(func() { auth.SeedRevokedBefore(0) })

	restoreSessionRevocationFloor(settingsRepo(t, `{"otherSetting":true}`))

	if got := auth.RevokedBefore(); got != 0 {
		t.Fatalf("floor = %d, want 0 when no revocation was persisted", got)
	}
}
