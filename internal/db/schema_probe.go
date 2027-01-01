package db

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// schemaProbe caches the answer of a PRAGMA table_info probe. A probe that
// errored is NOT cached: the next call retries instead of answering "column
// absent" for the life of the process (CCE-05). The old sync.Once cached a
// transient failure forever, silently degrading every key read to the legacy
// schema.
type schemaProbe struct {
	mu     sync.Mutex
	probed bool
	result bool
}

// present runs probe once successfully and caches the answer. When probe
// fails it returns false for this call only and leaves the cache empty so a
// later call tries again.
func (p *schemaProbe) present(probe func() (bool, error)) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.probed {
		return p.result
	}
	ok, err := probe()
	if err != nil {
		return false
	}
	p.probed = true
	p.result = ok
	return ok
}

// columnPresent probes PRAGMA table_info(table) for column. A query, scan or
// iteration error is returned as an error so the caller does not cache it.
func columnPresent(db *sql.DB, table, column string) (bool, error) {
	rows, err := db.QueryContext(context.Background(), fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return false, err
	}
	defer func() { _ = rows.Close() }()
	found := false
	for rows.Next() {
		var cid, notNull, pk int
		var name, colType string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return false, err
		}
		if name == column {
			found = true
		}
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	return found, nil
}
