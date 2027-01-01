// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

// Master-key rotation for the credential vault (F-5). Split from vault.go so
// the sealing write path and the rotation pass stay under the file-size
// target; both hang off the same sealed column pairs (slotColumns).

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/yanstd888/9routerx/internal/vault"
)

// errSealedSlotMoved reports that the sealed pair changed between the read and
// the compare-and-swap write — another writer (a token refresh, a re-seal)
// rotated the slot mid-rewrap, so the caller must retry against the fresh pair
// rather than overwrite it.
var errSealedSlotMoved = errors.New("sealed slot changed during rewrap")

// rewrapSlotAttempts bounds the compare-and-swap retries. The slot only moves
// when a concurrent credential writer lands in the window between the read and
// the write, which is rare; four tries leaves a wide margin before the slot is
// reported as a failure (leaving it untouched, which is the safe outcome).
const rewrapSlotAttempts = 4

// RewrapConnectionDEKs re-wraps every stored DEK under newMasterKey, leaving
// ciphertext untouched. Rows whose DEK cannot be unwrapped (wrong current key,
// tampered) are skipped and named in failures, never rewritten: a rotation
// must not destroy the rows it cannot read.
//
// Each slot is written by compare-and-swap: the fresh pair is read, rewrapped,
// and stored back only when the stored pair is still the one that was read. The
// earlier version rewrapped a wrapped DEK snapshotted at the start of the pass
// and then paired it with whatever ciphertext the row held at write time, so a
// token refresh that rotated the slot in between would have stored a wrapped
// DEK that no longer unwraps the stored ciphertext — bricking the credential
// the rotation was meant to protect. A lost race here retries against the new
// pair instead of clobbering it.
func (r *Repo) RewrapConnectionDEKs(v *vault.Vault, newMasterKey []byte) (rewrapped int, failures []string, err error) {
	if v == nil || !v.Enabled() {
		return 0, nil, vault.ErrDisabled
	}
	type target struct{ id, slot string }
	var targets []target
	err = func() error {
		// Repo ini context-free di jalur maintenance; rows dibaca tuntas
		// sebelum rewrap per slot dijalankan.
		rows, err := r.db.QueryContext(context.Background(), `SELECT id, `+sealedColumns+` FROM providerConnections
		WHERE secretWrappedDEK <> '' OR tokenWrappedDEK <> '' OR refreshWrappedDEK <> ''`)
		if err != nil {
			return fmt.Errorf("rewrap connection DEKs: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var (
				id                             string
				secretDEK, secretCT, tokenDEK  string
				tokenCT, refreshDEK, refreshCT string
			)
			if err := rows.Scan(&id, &secretDEK, &secretCT, &tokenDEK, &tokenCT, &refreshDEK, &refreshCT); err != nil {
				return fmt.Errorf("rewrap connection DEKs: scan: %w", err)
			}
			for i, wrapped := range []string{secretDEK, tokenDEK, refreshDEK} {
				if wrapped != "" {
					targets = append(targets, target{id: id, slot: SealedSlots[i]})
				}
			}
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("rewrap connection DEKs: %w", err)
		}
		return nil
	}()
	if err != nil {
		return 0, nil, err
	}

	for _, t := range targets {
		rewrappedSlot, failed := r.rewrapConnectionSlot(v, newMasterKey, t.id, t.slot)
		if rewrappedSlot {
			rewrapped++
		}
		if failed {
			failures = append(failures, t.id+"/"+t.slot)
		}
	}
	return rewrapped, failures, nil
}

// rewrapConnectionSlot rewraps one slot under compare-and-swap and reports
// whether it landed (first bool) and whether it must be named a failure
// (second bool). A lost race is neither: the loop retries against the pair the
// racing writer stored, up to rewrapSlotAttempts, so a busy credential writer
// only delays the rotation instead of failing it.
func (r *Repo) rewrapConnectionSlot(v *vault.Vault, newMasterKey []byte, id, slot string) (bool, bool) {
	for attempt := 0; attempt < rewrapSlotAttempts; attempt++ {
		wrapped, ciphertext, present, getErr := r.GetConnectionSealed(id, slot)
		if getErr != nil {
			return false, true
		}
		// The slot was cleared while this pass ran: there is nothing left to
		// rewrap, and writing a pair would re-seal a deliberately emptied row.
		if !present {
			return false, true
		}
		newWrapped, rewrapErr := v.Rewrap(wrapped, newMasterKey)
		if rewrapErr != nil {
			// A DEK that cannot be unwrapped under the current master key is
			// left exactly as it is: rewriting it would destroy the only copy
			// of a credential this pass could not read anyway.
			return false, true
		}
		if setErr := r.setConnectionSealedIfUnchanged(id, slot, wrapped, ciphertext, newWrapped); setErr != nil {
			if errors.Is(setErr, errSealedSlotMoved) {
				continue // the pair moved mid-rewrap: retry against the fresh one
			}
			return false, true
		}
		return true, false
	}
	// Every attempt lost the race. The slot is untouched and still opens under
	// the current master key, so it is a skipped rotation, not a lost
	// credential — but the operator must know it was not rewrapped.
	return false, true
}

// setConnectionSealedIfUnchanged stores a rewrapped DEK only when the stored
// (wrappedDEK, ciphertext) pair is still the one the caller read, so a writer
// that rotated the slot in between can never be clobbered by the rewrap.
// errSealedSlotMoved names the lost race; any other error is a real write
// failure.
func (r *Repo) setConnectionSealedIfUnchanged(id, field, wantWrapped, wantCiphertext, newWrapped string) error {
	cols, known := slotColumns[field]
	if !known {
		return fmt.Errorf("set connection sealed %s: unknown slot %q", id, field)
	}
	res, err := r.db.ExecContext(context.Background(),
		`UPDATE providerConnections SET `+cols[0]+` = ?, `+cols[1]+` = ?, updatedAt = ?
		  WHERE id = ? AND `+cols[0]+` = ? AND `+cols[1]+` = ?`,
		newWrapped, wantCiphertext, nowUTC(), id, wantWrapped, wantCiphertext)
	if err != nil {
		return fmt.Errorf("set connection sealed %s/%s: %w", id, field, err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errSealedSlotMoved
	}
	return nil
}

// sessionSealedPrefix marks a browser-session envelope written by
// sessionvault: "sv1:<wrappedDEK>:<ciphertext>". It is repeated here because
// sessionvault imports db, so db cannot import it back.
const sessionSealedPrefix = "sv1:"

// RewrapSessionDEKs re-wraps the DEK of every sealed browser session under
// newMasterKey, leaving the session ciphertext untouched. Rows that cannot be
// migrated are named in failures and never rewritten, exactly like connection
// slots: a rotation must not destroy a session it cannot read.
func (r *Repo) RewrapSessionDEKs(v *vault.Vault, newMasterKey []byte) (rewrapped int, failures []string, err error) {
	if v == nil || !v.Enabled() {
		return 0, nil, vault.ErrDisabled
	}
	type target struct{ provider, accountID string }
	var targets []target
	err = func() error {
		rows, err := r.db.QueryContext(context.Background(),
			`SELECT provider, accountID FROM webexecSessions WHERE sessionData LIKE '`+sessionSealedPrefix+`%'`)
		if err != nil {
			return fmt.Errorf("rewrap session DEKs: %w", err)
		}
		defer func() { _ = rows.Close() }()
		for rows.Next() {
			var t target
			if err := rows.Scan(&t.provider, &t.accountID); err != nil {
				return fmt.Errorf("rewrap session DEKs: scan: %w", err)
			}
			targets = append(targets, t)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("rewrap session DEKs: %w", err)
		}
		return nil
	}()
	if err != nil {
		return 0, nil, err
	}
	for _, t := range targets {
		done, failed := r.rewrapSessionDEK(v, newMasterKey, t.provider, t.accountID)
		if done {
			rewrapped++
		}
		if failed {
			failures = append(failures, t.provider+"/"+t.accountID+"/session")
		}
	}
	return rewrapped, failures, nil
}

// rewrapSessionDEK migrates one row with a compare-and-swap on the whole stored
// envelope, so a concurrent re-store is retried instead of clobbered.
func (r *Repo) rewrapSessionDEK(v *vault.Vault, newMasterKey []byte, provider, accountID string) (bool, bool) {
	for attempt := 0; attempt < rewrapSlotAttempts; attempt++ {
		var stored string
		err := r.db.QueryRowContext(context.Background(),
			`SELECT sessionData FROM webexecSessions WHERE provider = ? AND accountID = ?`,
			provider, accountID,
		).Scan(&stored)
		if errors.Is(err, sql.ErrNoRows) {
			return false, false // deleted while the pass ran: nothing left to migrate
		}
		if err != nil {
			return false, true
		}
		rest, ok := strings.CutPrefix(stored, sessionSealedPrefix)
		if !ok {
			return false, false // re-stored unsealed: the writer owns it now
		}
		wrapped, ciphertext, ok := strings.Cut(rest, ":")
		if !ok || wrapped == "" || ciphertext == "" {
			return false, true
		}
		newWrapped, rewrapErr := v.Rewrap(wrapped, newMasterKey)
		if rewrapErr != nil {
			return false, true
		}
		res, setErr := r.db.ExecContext(context.Background(),
			`UPDATE webexecSessions SET sessionData = ? WHERE provider = ? AND accountID = ? AND sessionData = ?`,
			sessionSealedPrefix+newWrapped+":"+ciphertext, provider, accountID, stored)
		if setErr != nil {
			return false, true
		}
		if n, _ := res.RowsAffected(); n == 0 {
			continue // the row changed mid-rewrap: retry against the fresh value
		}
		return true, false
	}
	return false, true
}
