// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const autoBackupScope = "autoBackup"

// AutoBackupConfig configures automatic database backups.
type AutoBackupConfig struct {
	Enabled       bool             `json:"enabled"`
	IntervalHours int              `json:"intervalHours"` // e.g. 24 (daily)
	Retention     int              `json:"retention"`     // number of backup snapshots to keep, default 7
	Destination   string           `json:"destination"`   // directory to save backups in, empty = default dataDir/backups
	Remote        AutoBackupRemote `json:"remote"`        // N8: where the backup is also pushed, empty kind = local only
}

// AutoBackupRemote configures the off-host copy of each backup. The
// credentials live in the same kv row as the rest of the config — the
// dashboard sanitizes them on read, and a kv-table dump is already inside
// the thing being backed up.
type AutoBackupRemote struct {
	Kind          string `json:"kind"`                    // "" (local only) | "telegram" | "github"
	TelegramToken string `json:"telegramToken,omitempty"` // bot token
	TelegramChat  string `json:"telegramChat,omitempty"`  // destination chat id
	GithubToken   string `json:"githubToken,omitempty"`   // PAT with contents:write
	GithubRepo    string `json:"githubRepo,omitempty"`    // owner/name
	GithubBranch  string `json:"githubBranch,omitempty"`  // default "main"
	GithubPath    string `json:"githubPath,omitempty"`    // default backups/9routerx-backup.json
}

// RemoteKinds are the remote destinations a backup can be pushed to.
const (
	RemoteKindTelegram = "telegram"
	RemoteKindGithub   = "github"
)

// RemoteArmed reports whether the remote block names a usable destination.
func (c AutoBackupConfig) RemoteArmed() bool {
	switch c.Remote.Kind {
	case RemoteKindTelegram:
		return c.Remote.TelegramToken != "" && c.Remote.TelegramChat != ""
	case RemoteKindGithub:
		return c.Remote.GithubToken != "" && c.Remote.GithubRepo != ""
	}
	return false
}

// AutoBackupStatus holds the status and timestamp of the last backup attempt.
type AutoBackupStatus struct {
	LastBackupAt    string `json:"lastBackupAt,omitempty"` // last successful snapshot (compat alias of LastSuccessAt)
	LastAttemptAt   string `json:"lastAttemptAt,omitempty"`
	LastSuccessAt   string `json:"lastSuccessAt,omitempty"`
	LastBackupFile  string `json:"lastBackupFile,omitempty"`
	LastBackupBytes int64  `json:"lastBackupBytes,omitempty"`
	LastStatus      string `json:"lastStatus,omitempty"` // "success", "partial" or "error"
	LastError       string `json:"lastError,omitempty"`
	// N8: the off-host push rides the same status row, so one glance answers
	// "did the backup actually leave this machine".
	LastRemoteKind   string `json:"lastRemoteKind,omitempty"`
	LastRemoteAt     string `json:"lastRemoteAt,omitempty"`
	LastRemoteStatus string `json:"lastRemoteStatus,omitempty"` // "success" or "error"
	LastRemoteError  string `json:"lastRemoteError,omitempty"`
}

// DefaultAutoBackupConfig returns sensible defaults (daily backup, keep 7 snapshots).
func DefaultAutoBackupConfig() AutoBackupConfig {
	return AutoBackupConfig{
		Enabled:       false,
		IntervalHours: 24,
		Retention:     7,
		Destination:   "",
	}
}

// VacuumInto creates a consistent point-in-time copy of the SQLite database using VACUUM INTO.
// Safe under WAL mode and concurrent read/write traffic.
func (r *Repo) VacuumInto(ctx context.Context, destPath string) error {
	_ = os.Remove(destPath)
	escaped := strings.ReplaceAll(destPath, "'", "''")
	_, err := r.db.ExecContext(ctx, fmt.Sprintf("VACUUM INTO '%s'", escaped))
	if err != nil {
		return fmt.Errorf("vacuum into %s: %w", destPath, err)
	}
	return nil
}

// GetAutoBackupConfig reads configuration from the kv table.
func (r *Repo) GetAutoBackupConfig(ctx context.Context) (AutoBackupConfig, error) {
	cfg := DefaultAutoBackupConfig()
	var raw string
	err := r.db.QueryRowContext(ctx,
		`SELECT value FROM kv WHERE scope = ? AND key = 'config' LIMIT 1`, autoBackupScope,
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read auto backup config: %w", err)
	}
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return DefaultAutoBackupConfig(), fmt.Errorf("parse auto backup config: %w", err)
	}
	if cfg.IntervalHours <= 0 {
		cfg.IntervalHours = 24
	}
	if cfg.Retention <= 0 {
		cfg.Retention = 7
	}
	return cfg, nil
}

// SetAutoBackupConfig stores configuration into the kv table.
func (r *Repo) SetAutoBackupConfig(ctx context.Context, cfg AutoBackupConfig) error {
	// F-08: an interval below one hour made the hourly tick fire a backup on
	// every tick. It is refused at the write instead of being silently
	// replaced, so a caller cannot believe it stored a zero interval.
	if cfg.IntervalHours < 1 {
		return fmt.Errorf("auto backup intervalHours must be at least 1, got %d", cfg.IntervalHours)
	}
	if cfg.Retention <= 0 {
		cfg.Retention = 7
	}
	data, err := json.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("marshal auto backup config: %w", err)
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO kv (scope, key, value) VALUES (?, 'config', ?)
		 ON CONFLICT(scope, key) DO UPDATE SET value = excluded.value`,
		autoBackupScope, string(data),
	)
	if err != nil {
		return fmt.Errorf("write auto backup config: %w", err)
	}
	return nil
}

// GetAutoBackupStatus reads the last backup status from the kv table.
func (r *Repo) GetAutoBackupStatus(ctx context.Context) (AutoBackupStatus, error) {
	var status AutoBackupStatus
	var raw string
	err := r.db.QueryRowContext(ctx,
		`SELECT value FROM kv WHERE scope = ? AND key = 'status' LIMIT 1`, autoBackupScope,
	).Scan(&raw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return status, nil
		}
		return status, fmt.Errorf("read auto backup status: %w", err)
	}
	_ = json.Unmarshal([]byte(raw), &status)
	return status, nil
}

// SetAutoBackupStatus records the last backup status into the kv table.
func (r *Repo) SetAutoBackupStatus(ctx context.Context, status AutoBackupStatus) error {
	data, err := json.Marshal(status)
	if err != nil {
		return fmt.Errorf("marshal auto backup status: %w", err)
	}
	_, err = r.db.ExecContext(ctx,
		`INSERT INTO kv (scope, key, value) VALUES (?, 'status', ?)
		 ON CONFLICT(scope, key) DO UPDATE SET value = excluded.value`,
		autoBackupScope, string(data),
	)
	if err != nil {
		return fmt.Errorf("write auto backup status: %w", err)
	}
	return nil
}

// SetAutoBackupFailure records only the failed attempt. The JSON patch runs as
// one statement, so a concurrent success cannot be overwritten by a stale
// read-modify-write, and the last success/remote fields stay intact.
func (r *Repo) SetAutoBackupFailure(ctx context.Context, attemptAt, errMsg string) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO kv (scope, key, value)
		 VALUES (?, 'status', json_object('lastAttemptAt', ?, 'lastStatus', 'error', 'lastError', ?))
		 ON CONFLICT(scope, key) DO UPDATE SET value = json_set(
		   kv.value,
		   '$.lastAttemptAt', json_extract(excluded.value, '$.lastAttemptAt'),
		   '$.lastStatus', 'error',
		   '$.lastError', json_extract(excluded.value, '$.lastError')
		 )`,
		autoBackupScope, attemptAt, errMsg,
	)
	if err != nil {
		return fmt.Errorf("write auto backup failure: %w", err)
	}
	return nil
}

// restoreTableSQLQuotes marks a table name safe to interpolate into the copy
// statements. The names come from the backup file's own sqlite_master, so they
// are data, not code: a backup carrying a table named `main; DROP TABLE
// apiKeys--` must be skipped, not executed. SQLite identifiers cannot contain
// a double quote unescaped and every table this schema creates is plain
// alphanumeric, so the conservative check costs nothing real.
var restoreTableNameOK = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// RestoreReport describes what a SQLite restore did: which tables were
// restored, which were skipped, and which columns had no counterpart on
// either side (F-05). It travels with the error so a refused restore names
// the mismatched table and columns instead of failing silently.
type RestoreReport struct {
	Snapshot        string              `json:"snapshot,omitempty"`
	Tables          []string            `json:"tables"`
	SkippedTables   []string            `json:"skippedTables,omitempty"`
	LiveOnlyTables  []string            `json:"liveOnlyTables,omitempty"`
	SkippedColumns  map[string][]string `json:"skippedColumns,omitempty"`
	LiveOnlyColumns map[string][]string `json:"liveOnlyColumns,omitempty"`
}

func quoteRestoreIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func tableColumnsOnConn(ctx context.Context, conn *sql.Conn, schema, table string) ([]string, error) {
	rows, err := conn.QueryContext(ctx, fmt.Sprintf("PRAGMA %s.table_info(%s)", schema, quoteRestoreIdent(table)))
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var cols []string
	for rows.Next() {
		var (
			cid, notNull, pk int
			name, colType    string
			dflt             sql.NullString
		)
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dflt, &pk); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

// mainDBFilePath returns the on-disk path of the main database, or "" for an
// in-memory database.
func (r *Repo) mainDBFilePath(ctx context.Context) string {
	rows, err := r.db.QueryContext(ctx, "PRAGMA database_list")
	if err != nil {
		return ""
	}
	defer func() { _ = rows.Close() }()
	path := ""
	for rows.Next() {
		var seq int
		var name, file string
		if err := rows.Scan(&seq, &name, &file); err == nil && name == "main" {
			path = file
		}
	}
	if rows.Err() != nil {
		return ""
	}
	return path
}

// backupIntegrityCheck runs PRAGMA integrity_check on the attached backup and
// fails unless it answers exactly "ok".
func backupIntegrityCheck(ctx context.Context, conn *sql.Conn) error {
	chkRows, err := conn.QueryContext(ctx, "PRAGMA backupDb.integrity_check")
	if err != nil {
		return fmt.Errorf("backup integrity check: %w", err)
	}
	defer func() { _ = chkRows.Close() }()
	var messages []string
	for chkRows.Next() {
		var line string
		if err := chkRows.Scan(&line); err == nil {
			messages = append(messages, line)
		}
	}
	if err := chkRows.Err(); err != nil {
		return fmt.Errorf("backup integrity check: %w", err)
	}
	if len(messages) != 1 || messages[0] != "ok" {
		return fmt.Errorf("backup integrity check failed: %s", strings.Join(messages, "; "))
	}
	return nil
}

// queryTableNames reads the table names one sqlite_master query returns.
func queryTableNames(ctx context.Context, conn *sql.Conn, query string, args ...any) ([]string, error) {
	rows, err := conn.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err == nil {
			names = append(names, name)
		}
	}
	return names, rows.Err()
}

// RestoreFromSQLiteBackup restores tables from an external SQLite backup file
// by attaching the backup file and synchronizing tables inside a single
// transaction. It is the error-only form of RestoreFromSQLiteBackupReport.
func (r *Repo) RestoreFromSQLiteBackup(ctx context.Context, backupPath string) error {
	_, err := r.RestoreFromSQLiteBackupReport(ctx, backupPath)
	return err
}

// RestoreFromSQLiteBackupReport restores tables by COLUMN NAME (F-05): the
// copy is `INSERT INTO main.t (cols) SELECT cols FROM backupDb.t` over the
// intersection of live and backup columns, so a backup whose column order
// differs can no longer shift values between columns. The backup's
// integrity_check runs before anything is overwritten; a table with no
// column names in common fails with a report naming both column lists; tables
// present only in the backup are skipped and reported, tables present only
// live are kept and reported; a pre-restore VACUUM INTO snapshot is taken and
// its path returned.
//
// The whole restore runs on one dedicated pooled connection: ATTACH and
// DETACH are connection-scoped, not session-scoped (see the earlier note in
// the git history: attaching through a *sql.Tx and detaching through r.db
// left backupDb attached to whichever pooled connection the transaction had
// pinned).
func (r *Repo) RestoreFromSQLiteBackupReport(ctx context.Context, backupPath string) (RestoreReport, error) {
	report := RestoreReport{
		Tables:          []string{},
		SkippedColumns:  map[string][]string{},
		LiveOnlyColumns: map[string][]string{},
	}
	if _, err := os.Stat(backupPath); err != nil {
		return report, fmt.Errorf("backup file not found: %w", err)
	}

	// F-05: pre-restore snapshot (VACUUM INTO cannot run inside the restore
	// transaction, so it is taken first, on the live database).
	if mainPath := r.mainDBFilePath(ctx); mainPath != "" && !strings.HasPrefix(mainPath, ":") && !strings.HasPrefix(mainPath, "file::memory:") {
		dir := filepath.Join(filepath.Dir(mainPath), "backups")
		if err := os.MkdirAll(dir, 0o700); err == nil {
			snap := filepath.Join(dir, snapshotFileName("pre-restore"))
			if err := r.VacuumInto(ctx, snap); err == nil {
				report.Snapshot = snap
			}
		}
	}

	escaped := strings.ReplaceAll(backupPath, "'", "''")
	conn, err := r.db.Conn(ctx)
	if err != nil {
		return report, fmt.Errorf("reserve connection for restore: %w", err)
	}
	defer func() { _ = conn.Close() }()

	if _, err := conn.ExecContext(ctx, fmt.Sprintf("ATTACH '%s' AS backupDb", escaped)); err != nil {
		return report, fmt.Errorf("attach backup database: %w", err)
	}
	// DETACH must not run inside the copy transaction (SQLite forbids ATTACH
	// and DETACH within one), and must run even when the copy fails, or the
	// attachment outlives the restore on this connection.
	defer func() {
		_, _ = conn.ExecContext(context.Background(), "DETACH backupDb")
	}()

	// F-05: the backup must pass SQLite's own integrity check before any live
	// table is overwritten.
	if err := backupIntegrityCheck(ctx, conn); err != nil {
		return report, err
	}

	if _, err := conn.ExecContext(ctx, "BEGIN IMMEDIATE"); err != nil {
		return report, fmt.Errorf("begin restore transaction: %w", err)
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = conn.ExecContext(context.Background(), "ROLLBACK")
		}
	}()

	// Query tables that exist in the backup database
	tables, err := queryTableNames(ctx, conn, `SELECT name FROM backupDb.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return report, fmt.Errorf("inspect backup tables: %w", err)
	}

	mainTableNames, err := queryTableNames(ctx, conn, `SELECT name FROM main.sqlite_master WHERE type = 'table' AND name NOT LIKE 'sqlite_%'`)
	if err != nil {
		return report, fmt.Errorf("inspect live tables: %w", err)
	}
	mainTables := make(map[string]bool, len(mainTableNames))
	for _, name := range mainTableNames {
		mainTables[name] = true
	}

	inBackup := map[string]bool{}
	for _, tbl := range tables {
		inBackup[tbl] = true
		if !restoreTableNameOK.MatchString(tbl) || !mainTables[tbl] {
			report.SkippedTables = append(report.SkippedTables, tbl)
			continue
		}
		mainCols, err := tableColumnsOnConn(ctx, conn, "main", tbl)
		if err != nil {
			return report, fmt.Errorf("inspect live columns of %s: %w", tbl, err)
		}
		bakCols, err := tableColumnsOnConn(ctx, conn, "backupDb", tbl)
		if err != nil {
			return report, fmt.Errorf("inspect backup columns of %s: %w", tbl, err)
		}
		mainSet := make(map[string]bool, len(mainCols))
		for _, c := range mainCols {
			mainSet[c] = true
		}
		bakSet := make(map[string]bool, len(bakCols))
		for _, c := range bakCols {
			bakSet[c] = true
		}
		var common []string
		for _, c := range bakCols {
			if mainSet[c] {
				common = append(common, c)
			} else {
				report.SkippedColumns[tbl] = append(report.SkippedColumns[tbl], c)
			}
		}
		for _, c := range mainCols {
			if !bakSet[c] {
				report.LiveOnlyColumns[tbl] = append(report.LiveOnlyColumns[tbl], c)
			}
		}
		if len(common) == 0 {
			return report, fmt.Errorf("restore table %s: no columns in common between backup (%s) and live (%s)",
				tbl, strings.Join(bakCols, ", "), strings.Join(mainCols, ", "))
		}
		quoted := make([]string, len(common))
		for i, c := range common {
			quoted[i] = quoteRestoreIdent(c)
		}
		colList := strings.Join(quoted, ", ")
		if _, err := conn.ExecContext(ctx, fmt.Sprintf("DELETE FROM main.%s", quoteRestoreIdent(tbl))); err != nil {
			return report, fmt.Errorf("clear table %s: %w", tbl, err)
		}
		if _, err := conn.ExecContext(ctx, fmt.Sprintf(
			"INSERT INTO main.%s (%s) SELECT %s FROM backupDb.%s",
			quoteRestoreIdent(tbl), colList, colList, quoteRestoreIdent(tbl),
		)); err != nil {
			return report, fmt.Errorf("copy table %s: %w", tbl, err)
		}
		report.Tables = append(report.Tables, tbl)
	}
	for name := range mainTables {
		if !inBackup[name] {
			report.LiveOnlyTables = append(report.LiveOnlyTables, name)
		}
	}

	if _, err := conn.ExecContext(ctx, "COMMIT"); err != nil {
		return report, fmt.Errorf("commit restore transaction: %w", err)
	}
	committed = true
	return report, nil
}
