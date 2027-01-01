// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	json "encoding/json/v2"
	"errors"
	"io"
	"net/http"
	"sync"

	"github.com/yanstd888/9routerx/internal/handlerutil"
	"github.com/yanstd888/9routerx/internal/vault"
)

// HandleGetVaultStatus handles GET /api/vault/status.
//
// It reports whether sealing is active and how many connections are sealed
// versus still holding a plaintext credential, so an operator can see the
// migration state without reading the database.
func (h *DashboardHandler) HandleGetVaultStatus(w http.ResponseWriter, r *http.Request) {
	v := h.Repo.Vault()
	sealed, plaintext, err := h.Repo.VaultCounts(r.Context())
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"enabled":        v != nil && v.Enabled(),
		"sealedCount":    sealed,
		"plaintextCount": plaintext,
	})
}

// vaultRotationMu serializes rotations. Two admitted requests must not advance
// the key slots under each other: a rewrap pass acknowledges rows for the
// rotation that started it, and a later request could retire both of its keys
// before it commits.
var vaultRotationMu sync.Mutex

// HandleRotateVault handles POST /api/vault/rotate.
//
// It re-wraps every stored data-encryption key under a new master key. The
// secret ciphertext is never touched — that is the whole point of envelope
// encryption — so this is cheap regardless of how many connections hold
// credentials.
//
// Rows whose DEK cannot be unwrapped are reported and skipped, never rewritten:
// a rotation must not destroy the rows it cannot read.
func (h *DashboardHandler) HandleRotateVault(w http.ResponseWriter, r *http.Request) {
	v := h.Repo.Vault()
	if v == nil || !v.Enabled() {
		handlerutil.WriteJSONError(
			w, http.StatusBadRequest,
			"Credential vault is disabled. Set ROUTER_MASTER_KEY before rotating.",
		)
		return
	}

	var req struct {
		MasterKey string `json:"masterKey"`
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, "failed to read body")
		return
	}
	defer func() { _ = r.Body.Close() }()
	if len(body) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, "invalid JSON")
			return
		}
	}

	newKey, err := vault.DecodeMasterKey(req.MasterKey)
	if err != nil {
		handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
		return
	}

	vaultRotationMu.Lock()
	defer vaultRotationMu.Unlock()

	// Rotate first: the old key moves to the previous slot, so every row stays
	// readable under one of the two keys at every point. Rewrapping first would
	// write rows under newKey while the vault still held only the old key, and
	// an error or crash before the rotate would lose them for good.
	if err := v.Rotate(newKey); err != nil {
		if errors.Is(err, vault.ErrPreviousKeyPending) {
			handlerutil.WriteJSONError(w, http.StatusConflict,
				err.Error()+". Submit the current key to finish rewrapping and retire it, then rotate again.")
			return
		}
		handlerutil.WriteJSONError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// From here the new key is active: a failure must say so, or an operator
	// could restart with only the old environment key and lose every write
	// accepted under the new one.
	rewrapped, failures, err := h.Repo.RewrapConnectionDEKs(v, newKey)
	if err == nil {
		var sessionRewrapped int
		var sessionFailures []string
		sessionRewrapped, sessionFailures, err = h.Repo.RewrapSessionDEKs(v, newKey)
		rewrapped += sessionRewrapped
		failures = append(failures, sessionFailures...)
	}
	if err != nil {
		if errors.Is(err, vault.ErrDisabled) {
			handlerutil.WriteJSONError(w, http.StatusBadRequest, err.Error())
			return
		}
		handlerutil.WriteJSONError(w, http.StatusInternalServerError,
			"the new master key is active; persist it as ROUTER_MASTER_KEY and retry the rewrap: "+err.Error())
		return
	}
	if len(failures) == 0 {
		// Every sealed row now opens under the new key, so the old one can go:
		// keeping it would block the next rotation.
		v.DropPrevious()
	}

	status := "ok"
	if len(failures) > 0 {
		status = "partial"
	}
	handlerutil.WriteJSON(w, http.StatusOK, map[string]any{
		"status":          status,
		"rewrapped":       rewrapped,
		"failures":        failures,
		"keyActive":       true,
		"previousRetired": len(failures) == 0,
	})
}
