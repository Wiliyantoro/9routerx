// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/config"
	"github.com/yanstd888/9routerx/internal/db"

	"github.com/urfave/cli/v2"
	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

// readPassword reads the dashboard password without echoing it when stdin is a
// terminal; piped input (automation) keeps the plain scan.
func readPassword(in *os.File) (string, error) {
	if term.IsTerminal(int(in.Fd())) {
		secret, err := term.ReadPassword(int(in.Fd()))
		fmt.Println()
		return string(secret), err
	}
	var password string
	_, err := fmt.Fscanln(in, &password)
	return password, err
}

// dashboardPasswordHash reads the stored bcrypt hash of the dashboard
// password. The settings key is "password" (see internal/handlers/dashboard
// settings/auth), not "dashboardPasswordHash".
func dashboardPasswordHash(raw map[string]any) string {
	hash, _ := raw["password"].(string)
	return hash
}

// totpEnrollmentCleared reports whether a stored "totp" value holds no
// enrollment. A non-object value is never cleared: it is the malformed shape
// that must be repaired, not read as "2FA off".
func totpEnrollmentCleared(v any) bool {
	if v == nil {
		return true
	}
	m, ok := v.(map[string]any)
	if !ok {
		return false
	}
	if enabled, present := m["enabled"]; present {
		b, ok := enabled.(bool)
		if !ok || b {
			return false
		}
	}
	if secret, present := m["secret"]; present {
		s, ok := secret.(string)
		if !ok || s != "" {
			return false
		}
	}
	switch codes := m["backupCodes"].(type) {
	case nil:
	case []any:
		if len(codes) > 0 {
			return false
		}
	case []string:
		if len(codes) > 0 {
			return false
		}
	default:
		// Present but not a list: malformed, so reset-2fa must repair it.
		return false
	}
	if enrolled, present := m["enrolledAt"]; present {
		s, ok := enrolled.(string)
		if !ok || (s != "" && s != "0001-01-01T00:00:00Z") {
			return false
		}
	}
	return true
}

// applyTOTPReset clears the stored enrollment in existing, but only if the
// dashboard password hash is still the one the operator confirmed. It runs
// inside the repository's settings write lock, so a password rotation or a
// fresh enrollment that landed while the prompt was open is not overwritten.
// It reports whether the stored value changed.
func applyTOTPReset(existing map[string]any, confirmedHash string, confirmedTOTP any) (bool, error) {
	if dashboardPasswordHash(existing) != confirmedHash {
		return false, fmt.Errorf("dashboard password changed while waiting for confirmation — re-run reset-2fa")
	}
	if !sameJSONValue(existing["totp"], confirmedTOTP) {
		return false, fmt.Errorf("TOTP enrollment changed while waiting for confirmation — re-run reset-2fa")
	}
	if totpEnrollmentCleared(existing["totp"]) {
		return false, nil
	}
	existing["totp"] = auth.TOTPConfig{}
	return true, nil
}

// sameJSONValue compares two settings values by their JSON encoding, so a
// value read before the prompt matches the same value decoded again later.
func sameJSONValue(a, b any) bool {
	encode := func(v any) []byte {
		out, err := json.Marshal(v)
		if err != nil {
			return nil
		}
		return out
	}
	return bytes.Equal(encode(a), encode(b))
}

// newReset2FACommand builds the `9routerx reset-2fa` recovery command: it
// clears the TOTP enrollment after a dashboard-password confirmation, so a
// lost phone is never a permanent lock-out. The command reads the same
// database the gateway runs, and the confirmation is the dashboard password
// itself — an attacker with shell access to the DATA_DIR has the database
// either way.
func newReset2FACommand() *cli.Command {
	return &cli.Command{
		Name:  "reset-2fa",
		Usage: "Clear the dashboard TOTP enrollment (recovery for a lost authenticator)",
		Action: func(cCtx *cli.Context) error {
			cfg := config.LoadConfig()
			database, err := db.OpenDatabase(cfg.DatabasePath)
			if err != nil {
				return fmt.Errorf("open database at %s: %w", cfg.DatabasePath, err)
			}
			defer func() { _ = database.Close() }()
			repo := db.NewRepo(database)

			raw, err := repo.GetSettingsRaw()
			if err != nil {
				return fmt.Errorf("read settings: %w", err)
			}
			hash := dashboardPasswordHash(raw)
			fmt.Print("Dashboard password: ")
			password, err := readPassword(os.Stdin)
			if err != nil {
				return fmt.Errorf("read password: %w", err)
			}
			if hash == "" {
				// No stored hash: the dashboard is running with the default
				// password, which reset cannot confirm — refuse rather than
				// clear the enrollment for free.
				return fmt.Errorf("no dashboard password hash stored; set INITIAL_PASSWORD or the dashboard password first")
			}
			if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
				return fmt.Errorf("wrong dashboard password — 2FA enrollment left untouched")
			}

			changed := false
			if err := repo.MutateSettingsRaw(func(existing map[string]any) error {
				var resetErr error
				changed, resetErr = applyTOTPReset(existing, hash, raw["totp"])
				return resetErr
			}); err != nil {
				return fmt.Errorf("clear enrollment: %w", err)
			}
			if !changed {
				fmt.Println("TOTP is not enrolled in the database.")
				fmt.Println("If the running gateway still asks for a code, restart it so its cached login gate is dropped.")
				return nil
			}
			stored, err := repo.GetSettingsRaw()
			if err != nil {
				return fmt.Errorf("verify cleared enrollment: %w", err)
			}
			if !totpEnrollmentCleared(stored["totp"]) {
				return fmt.Errorf("clear enrollment: stored TOTP value is still present after write")
			}
			fmt.Println("[OK] TOTP enrollment cleared in the database.")
			fmt.Println("Restart the running gateway so its cached login gate drops the old enrollment, then log in with the dashboard password and re-enroll.")
			return nil
		},
	}
}

var _ = os.Getenv
