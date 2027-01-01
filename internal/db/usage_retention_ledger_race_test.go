// 9RouterX — source port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"sync"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/handlerutil"
)

// A reset that commits while a prune is running must not be undone by the prune.
//
// PruneUsageHistory reads every key's reset mark once, up front, and each chunk
// is folded against that snapshot. ResetApiKeyQuota raises the mark past the
// doomed rows and clears the key's carryover in one transaction — so a reset
// landing between the snapshot and a later chunk used to have its carryover
// re-banked by that chunk, against the older mark, and the key was charged again
// for spend it had just been forgiven.
//
// The sequence below is the race without goroutines or sleeps: snapshot, reset,
// then fold-and-delete the next chunk, which is exactly the order the two
// concurrent operations produce.
func TestPruneUsageHistory_HonoursResetThatLandsMidPrune(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	ctx := t.Context()

	const rawKey = "sk-ledger-mid-prune-reset-01"
	if err := repo.CreateApiKey("kr", rawKey, "mid-prune reset key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}

	seedLedgerRow(t, repo, 0, handlerutil.MaskAPIKey(rawKey), handlerutil.MaskAPIKey(rawKey), 500, 0,
		time.Now().UTC().Add(-40*24*time.Hour))

	// The prune's up-front snapshot of every key's reset mark.
	watched, err := repo.ledgerWatchedKeys(ctx)
	if err != nil {
		t.Fatalf("ledgerWatchedKeys: %v", err)
	}

	// A reset commits after that snapshot: the mark moves past the doomed row
	// and the key's carryover is cleared.
	if _, err := repo.ResetApiKeyQuota(ctx, "kr"); err != nil {
		t.Fatalf("ResetApiKeyQuota: %v", err)
	}

	// The prune keeps going and folds the doomed row against its stale snapshot.
	chunk, err := repo.readLedgerChunk(ctx, 0, ledgerCutoff(30*24*time.Hour))
	if err != nil {
		t.Fatalf("readLedgerChunk: %v", err)
	}
	if len(chunk) != 1 {
		t.Fatalf("chunk rows = %d, want 1", len(chunk))
	}
	if _, err := repo.deleteLedgerChunk(ctx, chunk, watched); err != nil {
		t.Fatalf("deleteLedgerChunk: %v", err)
	}

	used, err := repo.GetApiKeyTokenUsageByID(ctx, "kr")
	if err != nil {
		t.Fatalf("GetApiKeyTokenUsageByID: %v", err)
	}
	if used != 0 {
		t.Errorf("usage after a reset that landed mid-prune = %d, want 0: the prune re-banked spend the reset forgave", used)
	}

	// And the row itself is gone, so the prune still did its job.
	if got := countRows(t, repo, "usageHistory"); got != 0 {
		t.Errorf("usageHistory rows = %d, want 0", got)
	}
}

// The same reset, this time landing before the snapshot, must keep working —
// that path was already correct and this pins it so a fix for the race above
// cannot regress it.
func TestPruneUsageHistory_HonoursResetBeforePrune(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	ctx := t.Context()

	const rawKey = "sk-ledger-pre-prune-reset-02"
	if err := repo.CreateApiKey("kr", rawKey, "pre-prune reset key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	seedLedgerRow(t, repo, 0, handlerutil.MaskAPIKey(rawKey), handlerutil.MaskAPIKey(rawKey), 500, 0,
		time.Now().UTC().Add(-40*24*time.Hour))

	if _, err := repo.ResetApiKeyQuota(ctx, "kr"); err != nil {
		t.Fatalf("ResetApiKeyQuota: %v", err)
	}
	if _, err := repo.PruneUsageHistory(ctx, 30*24*time.Hour); err != nil {
		t.Fatalf("PruneUsageHistory: %v", err)
	}

	used, err := repo.GetApiKeyTokenUsageByID(ctx, "kr")
	if err != nil {
		t.Fatalf("GetApiKeyTokenUsageByID: %v", err)
	}
	if used != 0 {
		t.Errorf("usage after reset-then-prune = %d, want 0", used)
	}
}

// Two prunes running at the same time must bank each row's spend exactly once.
//
// PruneUsageHistory reads a chunk outside the write transaction that folds and
// deletes it. Two overlapping prunes can read the same chunk: the first banks
// the spend and deletes the rows, the second re-folds the same rows, banks the
// same spend again and deletes nothing, and the key is over-charged until a
// quota reset. The chunk size is shrunk so the two prunes interleave across
// many chunks instead of racing once.
func TestPruneUsageHistory_ConcurrentPrunesCarryOnce(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	ctx := t.Context()

	const rawKey = "sk-concurrent-prune"
	masked := handlerutil.MaskAPIKey(rawKey)
	if err := repo.CreateApiKey("kc", rawKey, "concurrent prune key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}

	prevChunk := retentionChunkSize
	retentionChunkSize = 5
	t.Cleanup(func() { retentionChunkSize = prevChunk })

	const (
		rows   = 40
		perRow = 10
	)
	old := time.Now().UTC().Add(-40 * 24 * time.Hour)
	for i := 0; i < rows; i++ {
		seedLedgerRow(t, repo, 0, masked, masked, perRow, 0, old.Add(time.Duration(i)*time.Second))
	}

	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := repo.PruneUsageHistory(ctx, 30*24*time.Hour)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatalf("concurrent PruneUsageHistory: %v", err)
		}
	}

	want := rows * perRow
	used, err := repo.GetApiKeyTokenUsageByID(ctx, "kc")
	if err != nil {
		t.Fatalf("GetApiKeyTokenUsageByID: %v", err)
	}
	if used != want {
		t.Errorf("usage after concurrent prunes = %d, want %d: the same spend was carried twice", used, want)
	}
	if got := countRows(t, repo, "usageHistory"); got != 0 {
		t.Errorf("usageHistory rows = %d, want 0", got)
	}
}

// A chunk that two prunes both read must be banked once, not twice.
//
// PruneUsageHistory reads a chunk outside the write transaction that folds and
// deletes it. When two prunes overlap, both hold the same chunk: the first
// banks the spend and deletes the rows, the second used to re-fold the same
// rows, bank the same spend again and delete nothing, leaving the key
// over-charged until a quota reset. The second delete must now notice it
// removed nothing and roll its carryover back.
func TestPruneUsageHistory_StaleChunkIsNotBankedTwice(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	ctx := t.Context()

	const rawKey = "sk-stale-chunk"
	masked := handlerutil.MaskAPIKey(rawKey)
	if err := repo.CreateApiKey("ks", rawKey, "stale chunk key", "m"); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	seedLedgerRow(t, repo, 0, masked, masked, 400, 0, time.Now().UTC().Add(-40*24*time.Hour))

	watched, err := repo.ledgerWatchedKeys(ctx)
	if err != nil {
		t.Fatalf("ledgerWatchedKeys: %v", err)
	}
	chunk, err := repo.readLedgerChunk(ctx, 0, ledgerCutoff(30*24*time.Hour))
	if err != nil {
		t.Fatalf("readLedgerChunk: %v", err)
	}
	if len(chunk) != 1 {
		t.Fatalf("chunk rows = %d, want 1", len(chunk))
	}

	// The first prune folds and deletes the chunk.
	if _, err := repo.deleteLedgerChunk(ctx, chunk, watched); err != nil {
		t.Fatalf("first deleteLedgerChunk: %v", err)
	}
	// The second prune still holds the same chunk read before that delete.
	_, _ = repo.deleteLedgerChunk(ctx, chunk, watched)

	used, err := repo.GetApiKeyTokenUsageByID(ctx, "ks")
	if err != nil {
		t.Fatalf("GetApiKeyTokenUsageByID: %v", err)
	}
	if used != 400 {
		t.Errorf("usage after a chunk was pruned twice = %d, want 400: the same spend was carried twice", used)
	}
	if got := countRows(t, repo, "usageHistory"); got != 0 {
		t.Errorf("usageHistory rows = %d, want 0", got)
	}
}
