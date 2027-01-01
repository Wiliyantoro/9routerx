// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"golang.org/x/crypto/bcrypt"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/db"
)

// storedTOTPConfig reads the persisted TOTP blob straight from the settings
// row, bypassing the live copy readTOTPConfig prefers while 2FA is enabled.
func storedTOTPConfig(t *testing.T, repo *db.Repo) auth.TOTPConfig {
	t.Helper()
	raw, err := repo.GetSettingsRaw()
	if err != nil {
		t.Fatalf("read settings: %v", err)
	}
	blob, ok := raw["totp"].(map[string]any)
	if !ok {
		t.Fatalf("stored totp setting has type %T, want object", raw["totp"])
	}
	b, err := json.Marshal(blob)
	if err != nil {
		t.Fatalf("encode stored totp: %v", err)
	}
	var cfg auth.TOTPConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatalf("decode stored totp: %v", err)
	}
	return cfg
}

// runTOTPConcurrentIteration runs a TOTP code record and a backup-code burn
// against the same stored blob at the same time, then asserts both writes
// survived: the burned backup code stays gone and the accepted TOTP step stays
// recorded so the code cannot be replayed.
func runTOTPConcurrentIteration(t *testing.T, iteration int) {
	t.Helper()
	auth.ResetLoginLimiter()
	secret, _, err := auth.GenerateTOTPSecret("dashboard-owner", "9RouterX")
	if err != nil {
		t.Fatalf("generate secret: %v", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte("backup-code-1"), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash backup code: %v", err)
	}
	repo, cleanup := setupTestDB(t)
	defer cleanup()
	defer auth.SetTOTPConfig(auth.TOTPConfig{})
	storePassword(t, repo, "s3cret-pass")
	seed := auth.TOTPConfig{Enabled: true, Secret: secret, BackupCodes: []string{string(hash)}}
	if err := repo.UpdateSettingsRaw(map[string]any{"totp": seed}); err != nil {
		t.Fatalf("seed totp config: %v", err)
	}
	auth.SetTOTPConfig(seed)
	h := NewDashboardHandler(repo)

	code, err := totp.GenerateCode(secret, time.Now())
	if err != nil {
		t.Fatalf("generate code: %v", err)
	}
	step, ok := auth.VerifyTOTPCodeStep(secret, code, time.Now())
	if !ok {
		t.Fatalf("generated TOTP code did not verify")
	}

	codes := []string{code, "backup-code-1"}
	bodies := []string{
		`{"password":"s3cret-pass","code":` + mustJSON(t, codes[0]) + `}`,
		`{"password":"s3cret-pass","code":` + mustJSON(t, codes[1]) + `}`,
	}
	start := make(chan struct{})
	recs := make([]*httptest.ResponseRecorder, len(codes))
	var wg sync.WaitGroup
	for j := range codes {
		wg.Add(1)
		go func(j int) {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/auth/login/totp", strings.NewReader(bodies[j]))
			req.Host = "127.0.0.1:20128"
			rec := httptest.NewRecorder()
			h.HandleAuthLoginTOTP(rec, req)
			recs[j] = rec
		}(j)
	}
	close(start)
	wg.Wait()

	for j, rec := range recs {
		if rec.Code != http.StatusOK {
			t.Fatalf("iteration %d: login with %q: got %d: %s", iteration, codes[j], rec.Code, rec.Body.String())
		}
	}
	got := storedTOTPConfig(t, repo)
	if len(got.BackupCodes) != 0 {
		t.Fatalf("iteration %d: burned backup code was resurrected: %d left", iteration, len(got.BackupCodes))
	}
	if got.LastUsedStep != step {
		t.Fatalf("iteration %d: stored LastUsedStep = %d, want %d (used TOTP step was lost)", iteration, got.LastUsedStep, step)
	}
}

// TestTOTPConfig_ConcurrentTOTPAndBackupBurnKeepBoth repeats the interleaving
// enough times that a snapshot-overwriting writer loses one of the two updates.
func TestTOTPConfig_ConcurrentTOTPAndBackupBurnKeepBoth(t *testing.T) {
	authTestEnv(t)
	for i := 0; i < 25; i++ {
		runTOTPConcurrentIteration(t, i)
	}
}
