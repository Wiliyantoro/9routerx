// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"bytes"
	"context"
	"database/sql"
	"fmt"
	"os"
	"sync"
	"testing"
)

// TestAuditChainIntact pins the happy path: sequential entries verify clean.
func TestAuditChainIntact(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	// Clear any bootstrap audit entries so the chain starts fresh.
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 5; i++ {
		entry := AuditLogEntry{
			Actor:  "test",
			Action: "write",
			Target: "key-" + string(rune('a'+i)),
		}
		if err := repo.RecordAuditChainEntry(ctx, entry); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !status.Intact {
		t.Errorf("chain broken at %s (id %d)", status.BrokenAt, status.BrokenID)
	}
	if status.Total < 5 {
		t.Errorf("total = %d, want >= 5", status.Total)
	}
}

// TestAuditChainTamperDetection pins the security contract: a direct SQL
// update that changes an entry's action breaks the chain at that row.
func TestAuditChainTamperDetection(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		entry := AuditLogEntry{Actor: "test", Action: "write"}
		if err := repo.RecordAuditChainEntry(ctx, entry); err != nil {
			t.Fatalf("entry %d: %v", i, err)
		}
	}
	// Tamper with entry 2 (the middle one).
	if _, err := repo.RawDB().Exec(`UPDATE auditLog SET action = 'tampered' WHERE id = 2`); err != nil {
		t.Fatal(err)
	}
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if status.Intact {
		t.Error("tampered chain verified as intact")
	}
	if status.BrokenID == 0 {
		t.Error("broken location not reported")
	}
}

// TestAuditChainConcurrentWritesStayLinear pins the chain under concurrency:
// each entry hashes its predecessor, so two writers that read the same
// predecessor both link to it and fork the chain VerifyAuditChain expects to be
// one line. The read and the insert are serialized, so every entry has exactly
// one successor and every row is written.
func TestAuditChainConcurrentWritesStayLinear(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	const writers, perWriter = 8, 5
	var wg sync.WaitGroup
	for w := 0; w < writers; w++ {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for i := 0; i < perWriter; i++ {
				entry := AuditLogEntry{Actor: "test", Action: "write", Target: fmt.Sprintf("w%d-%d", w, i)}
				if err := repo.RecordAuditChainEntry(ctx, entry); err != nil {
					t.Errorf("writer %d entry %d: %v", w, i, err)
				}
			}
		}(w)
	}
	wg.Wait()
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !status.Intact {
		t.Fatalf("chain forked or broken at %s (id %d)", status.BrokenAt, status.BrokenID)
	}
	if status.Total != writers*perWriter {
		t.Fatalf("total = %d, want %d", status.Total, writers*perWriter)
	}
}

// TestInsertAuditLogJoinsChain pins that the plain audit writer extends the
// hash chain instead of appending an unchained row that forks the next link.
func TestInsertAuditLogJoinsChain(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	if err := repo.RecordAuditChainEntry(ctx, AuditLogEntry{Actor: "a", Action: "first"}); err != nil {
		t.Fatalf("record first: %v", err)
	}
	// A pre-migration row can sit between chained writes. The next chained
	// entry must link past it to the last hashed row, not fork from its empty
	// entryHash.
	if _, err := repo.RawDB().Exec(
		`INSERT INTO auditLog (timestamp, actor, action, target, beforeJSON, afterJSON, ip)
		 VALUES ('2026-01-01T00:00:00Z', 'legacy', 'unchained', '', '', '', '')`); err != nil {
		t.Fatalf("insert legacy row: %v", err)
	}
	if err := repo.InsertAuditLog(ctx, AuditLogEntry{Actor: "b", Action: "middle"}); err != nil {
		t.Fatalf("InsertAuditLog: %v", err)
	}
	if err := repo.RecordAuditChainEntry(ctx, AuditLogEntry{Actor: "c", Action: "last"}); err != nil {
		t.Fatalf("record last: %v", err)
	}

	rows, err := repo.RawDB().Query(`SELECT prevHash, entryHash FROM auditLog WHERE entryHash != '' ORDER BY id ASC`)
	if err != nil {
		t.Fatalf("query chain: %v", err)
	}
	defer rows.Close()
	var hashes []string
	var prevs []string
	for rows.Next() {
		var prev, hash string
		if err := rows.Scan(&prev, &hash); err != nil {
			t.Fatalf("scan: %v", err)
		}
		prevs = append(prevs, prev)
		hashes = append(hashes, hash)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	if len(hashes) != 3 {
		t.Fatalf("rows = %d, want 3", len(hashes))
	}
	for i := 1; i < len(hashes); i++ {
		if prevs[i] != hashes[i-1] {
			t.Errorf("row %d prev = %q, want %q", i, prevs[i], hashes[i-1])
		}
	}
	// The verifier flags an unchained row after the chain started, so drop the
	// synthetic legacy row before checking that the chained rows stay intact.
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog WHERE entryHash = ''`); err != nil {
		t.Fatalf("delete legacy row: %v", err)
	}
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !status.Intact || status.Total != 3 {
		t.Fatalf("verify = %+v, want intact with 3 entries", status)
	}
}

func TestEnsureAuditChainColumnsIsIdempotent(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	for i := 0; i < 2; i++ {
		if err := EnsureAuditChainColumns(repo.RawDB()); err != nil {
			t.Fatalf("call %d: %v", i, err)
		}
	}

	rows, err := repo.RawDB().Query(`PRAGMA table_info(auditLog)`)
	if err != nil {
		t.Fatalf("table info: %v", err)
	}
	defer rows.Close()
	found := map[string]bool{}
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			t.Fatalf("scan column: %v", err)
		}
		found[name] = true
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("read table info: %v", err)
	}
	if !found["prevHash"] || !found["entryHash"] {
		t.Fatalf("chain columns missing: %v", found)
	}

	var indexes int
	if err := repo.RawDB().QueryRow(
		`SELECT COUNT(*) FROM sqlite_master WHERE type = 'index' AND name = 'idx_audit_prev_hash'`,
	).Scan(&indexes); err != nil {
		t.Fatalf("count index: %v", err)
	}
	if indexes != 1 {
		t.Fatalf("prevHash index count = %d, want 1", indexes)
	}
}

// TestVerifyAuditChain_ChecksRowsErr pins S2 deterministically: the loop must
// call rows.Err() after rows.Next() ends, otherwise a read that fails partway
// returns a silent "intact" verdict over the rows it happened to see. This is a
// source guard because a sqlite cancel cannot be made to fail mid-scan reliably
// in-process; the behavioural test below covers the readable path.
func TestVerifyAuditChain_ChecksRowsErr(t *testing.T) {
	src, err := os.ReadFile("auditlog_chain.go")
	if err != nil {
		t.Fatalf("read source: %v", err)
	}
	i := bytes.Index(src, []byte("func (r *Repo) VerifyAuditChain"))
	if i < 0 {
		t.Fatal("VerifyAuditChain not found")
	}
	body := src[i:]
	// Trim at the next top-level func to keep the check local.
	const nextFunc = "\nfunc "
	if j := bytes.Index(body[len("func (r *Repo) VerifyAuditChain"):], []byte(nextFunc)); j >= 0 {
		body = body[:len("func (r *Repo) VerifyAuditChain")+j]
	}
	if !bytes.Contains(body, []byte("rows.Next()")) {
		t.Fatal("VerifyAuditChain no longer loops rows.Next()")
	}
	if !bytes.Contains(body, []byte("rows.Err()")) {
		t.Error("VerifyAuditChain does not check rows.Err(); a truncated read would report intact")
	}
}

// TestAuditChainCanonicalV2IsUnambiguous pins the framing: moving a separator
// from one field to the next must not produce the same canonical string.
func TestAuditChainCanonicalV2IsUnambiguous(t *testing.T) {
	a := auditChainCanonicalV2("ts", "a|b", "write", "target", "ip", "before", "after")
	b := auditChainCanonicalV2("ts", "a", "b|write", "target", "ip", "before", "after")
	if a == b {
		t.Fatalf("canonical strings collide: %q", a)
	}
}

// TestAuditChainPayloadTamperDetection pins that the mutation payload is part
// of the hash: editing beforeJSON directly in the DB must break the chain.
func TestAuditChainPayloadTamperDetection(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	entry := AuditLogEntry{
		Actor:      "test",
		Action:     "update",
		Target:     "key-1",
		BeforeJSON: `{"enabled":true}`,
		AfterJSON:  `{"enabled":false}`,
	}
	if err := repo.RecordAuditChainEntry(ctx, entry); err != nil {
		t.Fatalf("record: %v", err)
	}
	var id int64
	if err := repo.RawDB().QueryRow(`SELECT id FROM auditLog ORDER BY id DESC LIMIT 1`).Scan(&id); err != nil {
		t.Fatalf("last id: %v", err)
	}
	if _, err := repo.RawDB().Exec(`UPDATE auditLog SET beforeJSON = '{"enabled":false}' WHERE id = ?`, id); err != nil {
		t.Fatal(err)
	}
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if status.Intact {
		t.Error("payload tamper verified as intact")
	}
	if status.BrokenID != id {
		t.Errorf("broken id = %d, want %d", status.BrokenID, id)
	}
}

// TestAuditChainLegacyEntriesStillVerify pins the versioning: a chain written
// with the old canonical form must verify, and a new v2 entry can extend it.
func TestAuditChainLegacyEntriesStillVerify(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := EnsureAdditiveColumns(repo.RawDB()); err != nil {
		t.Fatalf("ensure columns: %v", err)
	}
	ctx := context.Background()
	if _, err := repo.RawDB().Exec(`DELETE FROM auditLog`); err != nil {
		t.Fatal(err)
	}
	const ts, actor, action, target, ip = "2020-01-01T00:00:00Z", "old", "write", "legacy", "1.2.3.4"
	legacyHash := auditChainHash("", ts, actor, action, target, ip)
	if _, err := repo.RawDB().Exec(
		`INSERT INTO auditLog (timestamp, actor, action, target, beforeJSON, afterJSON, ip, prevHash, entryHash)
		 VALUES (?, ?, ?, ?, '', '', ?, '', ?)`,
		ts, actor, action, target, ip, legacyHash,
	); err != nil {
		t.Fatal(err)
	}
	if err := repo.RecordAuditChainEntry(ctx, AuditLogEntry{Actor: "new", Action: "write"}); err != nil {
		t.Fatalf("record v2: %v", err)
	}
	status, err := repo.VerifyAuditChain(ctx)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if !status.Intact {
		t.Fatalf("legacy + v2 chain broken at %s (id %d)", status.BrokenAt, status.BrokenID)
	}
	if status.Total != 2 {
		t.Errorf("total = %d, want 2", status.Total)
	}
}
