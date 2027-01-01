// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"database/sql"
	"fmt"
)

// legacyProviderIDs maps a stored providerConnections.provider value that no
// longer exists in the catalog to its current canonical id. Only ids the
// catalog actually dropped belong here: "ollama-cloud" is a live provider id
// (its own registry entry, executor and model list), so rewriting it to
// "ollama" would silently change a connection's model catalog and quota.
var legacyProviderIDs = map[string]string{
	// Baidu Yiyan was stored as muse-web before the yiyan-web rename. The old
	// id stays a request alias, but stored connections must move to the
	// canonical id or they disappear from the provider lookup.
	"muse-web": "yiyan-web",
}

// MigrateLegacyProviderIDs rewrites providerConnections rows stuck on a
// provider id the catalog no longer recognizes. It is idempotent — rows
// already on the canonical id are untouched — and is safe to run on every
// boot. Failure is logged by the caller and does not block startup: a row
// left on the legacy id just keeps failing the way it already was.
func MigrateLegacyProviderIDs(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("migrate legacy provider ids: nil db")
	}
	// F-03: the rewrite runs in one transaction so a crash between two legacy
	// ids cannot leave half the connections on the legacy spelling.
	tx, err := db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("migrate legacy provider ids: begin: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	for legacy, canonical := range legacyProviderIDs {
		if _, err := tx.ExecContext(context.Background(),
			`UPDATE providerConnections SET provider = ? WHERE provider = ?`,
			canonical, legacy,
		); err != nil {
			return fmt.Errorf("migrate legacy provider id %q -> %q: %w", legacy, canonical, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("migrate legacy provider ids: commit: %w", err)
	}
	return nil
}
