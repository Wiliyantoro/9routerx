package dashboard

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/vault"
)

// newTestVault builds an enabled vault from a repeated-byte key. Two different
// fills model two installs with different ROUTER_MASTER_KEY values.
func newTestVault(t *testing.T, fill byte) *vault.Vault {
	t.Helper()
	v, err := vault.New(bytes.Repeat([]byte{fill}, vault.KeySize))
	if err != nil {
		t.Fatalf("new vault: %v", err)
	}
	return v
}

// newTestVaultWithPrevious models the only safe way to open another
// install's backup: the destination keeps its own key current and the source
// key as the retired one, exactly like a rotation. Without the source key the
// wrapped DEK is unopenable by design.
func newTestVaultWithPrevious(t *testing.T, currentFill, previousFill byte) *vault.Vault {
	t.Helper()
	v, err := vault.New(bytes.Repeat([]byte{previousFill}, vault.KeySize))
	if err != nil {
		t.Fatalf("new vault: %v", err)
	}
	if err := v.Rotate(bytes.Repeat([]byte{currentFill}, vault.KeySize)); err != nil {
		t.Fatalf("rotate vault: %v", err)
	}
	return v
}

func seedVaultConnection(t *testing.T, repo *db.Repo, id, data string) {
	t.Helper()
	if _, err := repo.RawDB().Exec(
		`INSERT INTO providerConnections (id, provider, authType, isActive, priority, data, createdAt, updatedAt)
		 VALUES (?, 'deepseek', 'apikey', 1, 1, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		id, data,
	); err != nil {
		t.Fatalf("seed connection: %v", err)
	}
}

// sealSlot writes one sealed slot the way a running install with a vault does.
func sealSlot(t *testing.T, repo *db.Repo, v *vault.Vault, id, field, plaintext string) (wrapped, ciphertext string) {
	t.Helper()
	wrapped, ciphertext, err := v.Seal(plaintext)
	if err != nil {
		t.Fatalf("seal %s: %v", field, err)
	}
	if err := repo.SetConnectionSealed(id, field, wrapped, ciphertext); err != nil {
		t.Fatalf("write sealed %s: %v", field, err)
	}
	return wrapped, ciphertext
}

func exportDatabase(t *testing.T, router http.Handler) []byte {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/settings/database", nil)
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("export failed: %d %s", rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

func importDatabase(t *testing.T, router http.Handler, body []byte, contentType, query string) (int, map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/api/settings/database"+query, bytes.NewReader(body))
	req.Header.Set(cliTokenHeader, auth.CLIToken())
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	var out map[string]any
	if rec.Body.Len() > 0 {
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode import response %q: %v", rec.Body.String(), err)
		}
	}
	return rec.Code, out
}

func vaultRestoreReport(t *testing.T, report map[string]any) map[string]any {
	t.Helper()
	vr, ok := report["vaultRestore"].(map[string]any)
	if !ok {
		t.Fatalf("expected vaultRestore in report, got %#v", report)
	}
	return vr
}

// A legacy ciphertext-only slot is plaintext under the vault's passthrough
// rule. Export must never copy it verbatim: with a vault it is re-sealed, and
// without one it is dropped rather than written into the backup.
func TestHandleExportDatabase_SealsLegacyPlaintextSlot(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	v := newTestVault(t, 11)
	repo.SetVault(v)
	seedVaultConnection(t, repo, "conn-legacy", `{}`)
	if _, err := repo.RawDB().Exec(`UPDATE providerConnections SET secretCiphertext='sk-legacy-plain' WHERE id='conn-legacy'`); err != nil {
		t.Fatalf("seed legacy slot: %v", err)
	}

	exported := exportDatabase(t, setupTestRouter(repo))
	if bytes.Contains(exported, []byte("sk-legacy-plain")) {
		t.Fatal("backup must not contain a plaintext sealed slot")
	}
	var payload map[string]any
	if err := json.Unmarshal(exported, &payload); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	secrets, _ := payload["connectionSecrets"].([]any)
	if len(secrets) != 1 {
		t.Fatalf("expected the legacy slot re-sealed into connectionSecrets, got %#v", payload["connectionSecrets"])
	}
	entry := secrets[0].(map[string]any)
	if entry["secretWrappedDEK"] == "" {
		t.Fatal("legacy plaintext slot must gain a wrapped DEK on export")
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstVault := newTestVault(t, 11)
	dstRepo.SetVault(dstVault)
	code, report := importDatabase(t, setupTestRouter(dstRepo), exported, "application/json", "")
	if code != http.StatusOK {
		t.Fatalf("import failed: %d %#v", code, report)
	}
	wrapped, ciphertext, ok, err := dstRepo.GetConnectionSealed("conn-legacy", db.SlotSecret)
	if err != nil || !ok {
		t.Fatalf("read restored legacy slot: ok=%v err=%v", ok, err)
	}
	if plain, err := dstVault.Open(wrapped, ciphertext); err != nil || plain != "sk-legacy-plain" {
		t.Fatalf("restored legacy slot = %q %v, want sk-legacy-plain", plain, err)
	}
}

// The auto-backup path uses ExportDatabaseJSON/ImportDatabaseJSON directly,
// not the HTTP handlers, so prove the sealed section survives that route too.
func TestExportDatabaseJSON_AutoBackupCarriesSecrets(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()
	srcVault := newTestVault(t, 9)
	srcRepo.SetVault(srcVault)
	seedVaultConnection(t, srcRepo, "conn-auto", `{"model":"deepseek-chat"}`)
	sealSlot(t, srcRepo, srcVault, "conn-auto", db.SlotRefresh, "auto-refresh")

	payload, err := NewDashboardHandler(srcRepo).ExportDatabaseJSON(context.Background())
	if err != nil {
		t.Fatalf("auto-backup export: %v", err)
	}
	if !bytes.Contains(payload, []byte(`"connectionSecrets"`)) {
		t.Fatal("auto-backup payload must carry connectionSecrets")
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstVault := newTestVaultWithPrevious(t, 10, 9)
	dstRepo.SetVault(dstVault)
	if err := NewDashboardHandler(dstRepo).ImportDatabaseJSON(context.Background(), payload); err != nil {
		t.Fatalf("auto-backup import: %v", err)
	}
	wrapped, ciphertext, ok, err := dstRepo.GetConnectionSealed("conn-auto", db.SlotRefresh)
	if err != nil || !ok {
		t.Fatalf("read restored refresh slot: ok=%v err=%v", ok, err)
	}
	if plain, err := dstVault.Open(wrapped, ciphertext); err != nil || plain != "auto-refresh" {
		t.Fatalf("restored refresh = %q %v, want auto-refresh", plain, err)
	}
}

// A sealed credential exported from one install must open on another install
// whose ROUTER_MASTER_KEY is different: the backup carries the sealed columns,
// and the restore re-seals them under the destination key.
func TestHandleImportDatabase_ReSealsCredentialsUnderNewKey(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()
	srcVault := newTestVault(t, 1)
	srcRepo.SetVault(srcVault)
	seedVaultConnection(t, srcRepo, "conn-sealed", `{"model":"deepseek-chat"}`)
	srcWrapped, srcCipher := sealSlot(t, srcRepo, srcVault, "conn-sealed", db.SlotSecret, "sk-source-secret")

	exported := exportDatabase(t, setupTestRouter(srcRepo))
	if bytes.Contains(exported, []byte("sk-source-secret")) {
		t.Fatal("backup must never contain a plaintext credential")
	}
	var payload map[string]any
	if err := json.Unmarshal(exported, &payload); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	secrets, _ := payload["connectionSecrets"].([]any)
	if len(secrets) != 1 {
		t.Fatalf("expected one connectionSecrets entry, got %d", len(secrets))
	}
	entry := secrets[0].(map[string]any)
	if entry["secretWrappedDEK"] != srcWrapped || entry["secretCiphertext"] != srcCipher {
		t.Fatalf("sealed pair must be copied verbatim, got %#v", entry)
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstVault := newTestVaultWithPrevious(t, 2, 1)
	dstRepo.SetVault(dstVault)

	code, report := importDatabase(t, setupTestRouter(dstRepo), exported, "application/json", "")
	if code != http.StatusOK {
		t.Fatalf("import failed: %d %#v", code, report)
	}
	vr := vaultRestoreReport(t, report)
	if vr["reSealed"] != float64(1) || vr["unreadable"] != float64(0) {
		t.Fatalf("expected one re-sealed slot and none unreadable, got %#v", vr)
	}

	wrapped, ciphertext, ok, err := dstRepo.GetConnectionSealed("conn-sealed", db.SlotSecret)
	if err != nil || !ok {
		t.Fatalf("read restored slot: ok=%v err=%v", ok, err)
	}
	if wrapped == srcWrapped || ciphertext == srcCipher {
		t.Fatal("restored slot must be re-sealed under the destination key")
	}
	plain, err := dstVault.Open(wrapped, ciphertext)
	if err != nil {
		t.Fatalf("open restored credential: %v", err)
	}
	if plain != "sk-source-secret" {
		t.Fatalf("restored credential = %q, want sk-source-secret", plain)
	}
}

// An install without a vault must export exactly the old payload: no
// connectionSecrets key at all, and credentials stay in the data column.
func TestHandleExportDatabase_NoVaultOmitsConnectionSecrets(t *testing.T) {
	repo, cleanup := setupSettingsTestDB(t)
	defer cleanup()
	seedVaultConnection(t, repo, "conn-plain", `{"apiKey":"sk-plain","model":"deepseek-chat"}`)

	exported := exportDatabase(t, setupTestRouter(repo))
	var payload map[string]any
	if err := json.Unmarshal(exported, &payload); err != nil {
		t.Fatalf("decode export: %v", err)
	}
	if _, present := payload["connectionSecrets"]; present {
		t.Fatalf("a no-vault backup must not grow a connectionSecrets key: %s", exported)
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	code, report := importDatabase(t, setupTestRouter(dstRepo), exported, "application/json", "")
	if code != http.StatusOK {
		t.Fatalf("import failed: %d %#v", code, report)
	}
	var data string
	if err := dstRepo.RawDB().QueryRow(`SELECT data FROM providerConnections WHERE id='conn-plain'`).Scan(&data); err != nil {
		t.Fatalf("read restored connection: %v", err)
	}
	if !strings.Contains(data, "sk-plain") {
		t.Fatalf("plaintext credential must survive a no-vault restore, got %s", data)
	}
}

// A restore with the wrong key must keep the encrypted value instead of
// deleting it: the source key can still be supplied later.
func TestHandleImportDatabase_KeepsCredentialWhenKeyUnavailable(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()
	srcVault := newTestVault(t, 3)
	srcRepo.SetVault(srcVault)
	seedVaultConnection(t, srcRepo, "conn-locked", `{"model":"deepseek-chat"}`)
	srcWrapped, srcCipher := sealSlot(t, srcRepo, srcVault, "conn-locked", db.SlotSecret, "sk-locked")
	exported := exportDatabase(t, setupTestRouter(srcRepo))

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstVault := newTestVault(t, 4)
	dstRepo.SetVault(dstVault)

	code, report := importDatabase(t, setupTestRouter(dstRepo), exported, "application/json", "")
	if code != http.StatusOK {
		t.Fatalf("import failed: %d %#v", code, report)
	}
	vr := vaultRestoreReport(t, report)
	if vr["unreadable"] != float64(1) || vr["needsSourceKey"] != true {
		t.Fatalf("expected one unreadable slot and a source-key warning, got %#v", vr)
	}

	wrapped, ciphertext, ok, err := dstRepo.GetConnectionSealed("conn-locked", db.SlotSecret)
	if err != nil || !ok {
		t.Fatalf("sealed pair must be preserved: ok=%v err=%v", ok, err)
	}
	if wrapped != srcWrapped || ciphertext != srcCipher {
		t.Fatal("the encrypted pair must be kept verbatim when it cannot be opened")
	}
	if _, err := dstVault.Open(wrapped, ciphertext); err == nil {
		t.Fatal("the destination key must not open the source credential")
	}
	if plain, err := srcVault.Open(wrapped, ciphertext); err != nil || plain != "sk-locked" {
		t.Fatalf("source key must still open the preserved pair: %q %v", plain, err)
	}
}

// The legacy zip path and the JSON path share importDatabase, so a zip backup
// must re-seal too.
func TestHandleImportDatabase_ZipReSealsCredentials(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()
	srcVault := newTestVault(t, 5)
	srcRepo.SetVault(srcVault)
	seedVaultConnection(t, srcRepo, "conn-zip-sealed", `{"model":"deepseek-chat"}`)
	sealSlot(t, srcRepo, srcVault, "conn-zip-sealed", db.SlotToken, "refresh-token")

	exported := exportDatabase(t, setupTestRouter(srcRepo))
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	f, err := zw.Create("9router-backup.json")
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := f.Write(exported); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstVault := newTestVaultWithPrevious(t, 6, 5)
	dstRepo.SetVault(dstVault)
	code, report := importDatabase(t, setupTestRouter(dstRepo), buf.Bytes(), "application/zip", "")
	if code != http.StatusOK {
		t.Fatalf("zip import failed: %d %#v", code, report)
	}
	wrapped, ciphertext, ok, err := dstRepo.GetConnectionSealed("conn-zip-sealed", db.SlotToken)
	if err != nil || !ok {
		t.Fatalf("read restored token slot: ok=%v err=%v", ok, err)
	}
	if plain, err := dstVault.Open(wrapped, ciphertext); err != nil || plain != "refresh-token" {
		t.Fatalf("restored token = %q %v, want refresh-token", plain, err)
	}
}

// A dry run reports what it would re-seal but writes nothing: the transaction
// rolls back, so no connection and no sealed pair survive.
func TestHandleImportDatabase_DryRunDoesNotWriteSealedSlots(t *testing.T) {
	srcRepo, srcCleanup := setupSettingsTestDB(t)
	defer srcCleanup()
	srcVault := newTestVault(t, 7)
	srcRepo.SetVault(srcVault)
	seedVaultConnection(t, srcRepo, "conn-dry", `{"model":"deepseek-chat"}`)
	sealSlot(t, srcRepo, srcVault, "conn-dry", db.SlotSecret, "sk-dry")
	exported := exportDatabase(t, setupTestRouter(srcRepo))

	dstRepo, dstCleanup := setupSettingsTestDB(t)
	defer dstCleanup()
	dstRepo.SetVault(newTestVaultWithPrevious(t, 8, 7))
	code, report := importDatabase(t, setupTestRouter(dstRepo), exported, "application/json", "?dryRun=true")
	if code != http.StatusOK {
		t.Fatalf("dry-run import failed: %d %#v", code, report)
	}
	vr := vaultRestoreReport(t, report)
	if vr["wouldReSeal"] != float64(1) || vr["reSealed"] != float64(0) {
		t.Fatalf("expected one planned re-seal and none written, got %#v", vr)
	}
	var count int
	if err := dstRepo.RawDB().QueryRow(`SELECT COUNT(*) FROM providerConnections`).Scan(&count); err != nil {
		t.Fatalf("count connections: %v", err)
	}
	if count != 0 {
		t.Fatalf("dry run must roll back every row, found %d", count)
	}
}
