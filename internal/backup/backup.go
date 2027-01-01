// 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id
package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yanstd888/9routerx/internal/auth"
	"github.com/yanstd888/9routerx/internal/config"
	"github.com/yanstd888/9routerx/internal/db"
	"github.com/yanstd888/9routerx/internal/keikey"
	"github.com/yanstd888/9routerx/internal/log"
)

// BackupItem represents a single saved backup file on disk.
type BackupItem struct {
	Filename  string    `json:"filename"`
	Path      string    `json:"path"`
	SizeBytes int64     `json:"sizeBytes"`
	Format    string    `json:"format"` // "sqlite" or "json"
	CreatedAt time.Time `json:"createdAt"`
}

// Manager orchestrates periodic and on-demand database backups and rotation.
type Manager struct {
	repo   *db.Repo
	now    func() time.Time
	stopCh chan struct{}
	doneCh chan struct{}
	mu     sync.Mutex
	// seq disambiguates backups taken in the same instant (a frozen test
	// clock, or a coarse system clock), so the name is unique even when the
	// nanosecond part is equal (F-08).
	seq atomic.Uint64
}

// NewManager creates a backup manager for the given repository.
func NewManager(repo *db.Repo) *Manager {
	return &Manager{
		repo:   repo,
		now:    time.Now,
		stopCh: make(chan struct{}),
		doneCh: make(chan struct{}),
	}
}

// SetClock allows tests to simulate time progression.
func (m *Manager) SetClock(nowFn func() time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.now = nowFn
}

// ResolveBackupDir returns the directory where backups are stored.
func (m *Manager) ResolveBackupDir(custom string) string {
	if strings.TrimSpace(custom) != "" {
		return custom
	}
	return filepath.Join(config.ResolveDataDir(), "backups")
}

// BackupResult carries paths of generated backup files.
type BackupResult struct {
	SQLitePath string    `json:"sqlitePath,omitempty"`
	JSONPath   string    `json:"jsonPath,omitempty"`
	CreatedAt  time.Time `json:"createdAt"`
	SizeBytes  int64     `json:"sizeBytes"`
}

// CreateBackup creates a backup — a SQLite snapshot plus the dashboard JSON
// export, never a walk of DATA_DIR. Browser profiles
// (<DATA_DIR>/browser-profiles/, see internal/browserlogin/profile.go) carry
// live credentials and are deliberately outside any backup surface; there
// is no mechanism here that could include them, and one must not be added.
//
// CreateBackup creates an immediate SQLite point-in-time snapshot using VACUUM INTO,
// and rotates old backups exceeding the configured retention.
func (m *Manager) CreateBackup(ctx context.Context, jsonExporter func(context.Context) ([]byte, error)) (*BackupResult, error) {
	if m.repo == nil {
		return nil, fmt.Errorf("backup manager: nil repo")
	}

	cfg, err := m.repo.GetAutoBackupConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("read backup config: %w", err)
	}

	now := m.now().UTC()
	fail := func(cause error) (*BackupResult, error) {
		// Patch only the attempt fields: the last success and remote push stay.
		// The caller's context may already be cancelled, so record independently.
		statusCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if stErr := m.repo.SetAutoBackupFailure(statusCtx, now.Format(time.RFC3339), cause.Error()); stErr != nil {
			log.Warn("backup", "write auto-backup status failed", "error", stErr)
		}
		return nil, cause
	}

	dir := m.ResolveBackupDir(cfg.Destination)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fail(fmt.Errorf("create backup dir: %w", err))
	}
	cleanStaleStaging(dir)
	// MkdirAll applies 0700 to a directory it creates. An operator-supplied
	// destination that already exists is left untouched: it may be shared and
	// hold unrelated files, so its mode is not ours to change.

	stamp := now.Format("2006-01-02-150405")
	// F-08: the second-resolution stamp collided when a manual and a scheduled
	// backup landed in the same second (VACUUM INTO refuses an existing target
	// and the JSON was overwritten). A nanosecond suffix keeps the name
	// sortable and unique.
	base := fmt.Sprintf("backup-%s-%09d-%d", stamp, now.Nanosecond(), m.seq.Add(1))
	sqliteFile := filepath.Join(dir, base+".sqlite")

	// VACUUM INTO creates the copy with the process umask. A private staging
	// directory keeps it unreadable by others until it is chmodded and moved.
	stagingDir, err := os.MkdirTemp(dir, ".backup-staging-")
	if err != nil {
		return fail(fmt.Errorf("create backup staging dir: %w", err))
	}
	defer func() { _ = os.RemoveAll(stagingDir) }()
	stopTouch := make(chan struct{})
	defer close(stopTouch)
	go func() {
		ticker := time.NewTicker(staleStagingAge / 4)
		defer ticker.Stop()
		for {
			select {
			case <-stopTouch:
				return
			case <-ticker.C:
				ts := time.Now()
				_ = os.Chtimes(stagingDir, ts, ts)
			}
		}
	}()
	sqliteTmp := filepath.Join(stagingDir, base+".sqlite")
	failClean := func(cause error) (*BackupResult, error) {
		if rmErr := os.RemoveAll(stagingDir); rmErr != nil {
			return fail(fmt.Errorf("%w (remove staging %s: %w)", cause, stagingDir, rmErr))
		}
		return fail(cause)
	}

	if err := m.repo.VacuumInto(ctx, sqliteTmp); err != nil {
		// F-08: a failed attempt records LastAttemptAt only — LastSuccessAt /
		// LastBackupAt keep the last real snapshot, and the scheduler retries
		// instead of waiting a full interval from the failure. SQLite can leave
		// a partial staging file behind; failClean removes it.
		return failClean(err)
	}
	if err := os.Chmod(sqliteTmp, 0600); err != nil {
		return failClean(fmt.Errorf("secure sqlite backup: %w", err))
	}
	if err := os.Rename(sqliteTmp, sqliteFile); err != nil {
		return failClean(fmt.Errorf("publish sqlite backup: %w", err))
	}

	fi, err := os.Stat(sqliteFile)
	if err != nil {
		return nil, fmt.Errorf("stat sqlite backup: %w", err)
	}
	totalBytes := fi.Size()

	var jsonFile string
	jsonErr := ""
	if jsonExporter != nil {
		jsonData, expErr := jsonExporter(ctx)
		switch {
		case expErr != nil:
			jsonErr = "json export failed: " + expErr.Error()
		case len(jsonData) == 0:
			jsonErr = "json export returned no data"
		default:
			jsonFile = filepath.Join(dir, base+".json")
			if werr := os.WriteFile(jsonFile, jsonData, 0600); werr != nil {
				jsonErr = "write json backup: " + werr.Error()
				jsonFile = ""
			} else if jfi, sErr := os.Stat(jsonFile); sErr == nil {
				totalBytes += jfi.Size()
			}
		}
	}

	// Rotate backups exceeding retention limit
	m.rotateBackups(dir, cfg.Retention)

	// Update status. F-08: a JSON exporter failure no longer reports a clean
	// success — the durable SQLite snapshot exists, so the status is "partial"
	// with the JSON error attached.
	status := db.AutoBackupStatus{
		LastBackupAt:    now.Format(time.RFC3339),
		LastAttemptAt:   now.Format(time.RFC3339),
		LastSuccessAt:   now.Format(time.RFC3339),
		LastBackupFile:  filepath.Base(sqliteFile),
		LastBackupBytes: totalBytes,
		LastStatus:      "success",
		LastError:       "",
	}
	if jsonErr != "" {
		status.LastStatus = "partial"
		status.LastError = jsonErr
	}
	if stErr := m.repo.SetAutoBackupStatus(ctx, status); stErr != nil {
		log.Warn("backup", "write auto-backup status failed", "error", stErr)
	}

	result := &BackupResult{
		SQLitePath: sqliteFile,
		JSONPath:   jsonFile,
		CreatedAt:  now,
		SizeBytes:  totalBytes,
	}
	// N8: the off-host copy rides the same call the local backup rode, so
	// the manual button and the schedule push alike. A failed push records
	// its own status and never fails the durable local file.
	m.PushRemote(ctx, cfg, result)
	return result, nil
}

// rotateBackups prunes oldest backup files beyond the retention count.
func (m *Manager) rotateBackups(dir string, retention int) {
	if retention <= 0 {
		retention = 7
	}
	items, err := m.ListBackups(dir)
	if err != nil {
		return
	}

	// Filter unique snapshots by prefix (e.g. backup-2006-01-02-150405)
	snapshots := make(map[string][]BackupItem)
	order := make([]string, 0)
	for _, item := range items {
		base := strings.TrimSuffix(item.Filename, filepath.Ext(item.Filename))
		if _, exists := snapshots[base]; !exists {
			order = append(order, base)
		}
		snapshots[base] = append(snapshots[base], item)
	}

	if len(order) > retention {
		toDelete := order[retention:]
		for _, base := range toDelete {
			for _, file := range snapshots[base] {
				_ = os.Remove(file.Path)
			}
		}
	}
}

// ListBackups returns all available backup files sorted newest first.
func (m *Manager) ListBackups(customDir string) ([]BackupItem, error) {
	dir := m.ResolveBackupDir(customDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read backup dir: %w", err)
	}

	var items []BackupItem
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".sqlite" && ext != ".json" {
			continue
		}
		if !strings.HasPrefix(name, "backup-") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		format := "sqlite"
		if ext == ".json" {
			format = "json"
		}
		items = append(items, BackupItem{
			Filename:  name,
			Path:      filepath.Join(dir, name),
			SizeBytes: info.Size(),
			Format:    format,
			CreatedAt: info.ModTime().UTC(),
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].CreatedAt.After(items[j].CreatedAt)
	})

	return items, nil
}

// StartOnContext is Start bound to a shutdown context: the ticker exits when
// the context does, so a caller that owns no Stop() hook — the boot path's
// scheduler helpers — still terminates the goroutine cleanly. Reaching the
// first tick immediately is deliberate: a gateway that was off for a while
// owes its backup the moment it is up, not an hour later.
func (m *Manager) StartOnContext(ctx context.Context, jsonExporter func(context.Context) ([]byte, error)) {
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		m.tick(jsonExporter)
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				m.tick(jsonExporter)
			}
		}
	}()
}

func (m *Manager) tick(jsonExporter func(context.Context) ([]byte, error)) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	cfg, err := m.repo.GetAutoBackupConfig(ctx)
	if err != nil || !cfg.Enabled {
		return
	}

	status, _ := m.repo.GetAutoBackupStatus(ctx)
	interval := time.Duration(cfg.IntervalHours) * time.Hour
	now := m.now().UTC()

	// F-08: schedule from the last SUCCESS. A failed attempt records only
	// LastAttemptAt, so the next hourly tick retries instead of waiting a full
	// interval; legacy status rows only carry lastBackupAt.
	lastSuccess := status.LastSuccessAt
	if lastSuccess == "" && status.LastStatus == "success" {
		lastSuccess = status.LastBackupAt
	}
	if lastSuccess != "" {
		if last, err := time.Parse(time.RFC3339, lastSuccess); err == nil {
			if now.Sub(last) < interval {
				return
			}
		}
	}

	if _, err := m.CreateBackup(ctx, jsonExporter); err != nil {
		log.Warn("backup", "periodic auto-backup failed", "error", err)
	}
}

// RestoreDatabase restores the database from a given file (.sqlite or .json).
func RestoreDatabase(ctx context.Context, repo *db.Repo, filePath string, jsonImporter func(context.Context, []byte) error) error {
	if _, err := os.Stat(filePath); err != nil {
		return fmt.Errorf("backup file does not exist: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".sqlite":
		if err := repo.RestoreFromSQLiteBackup(ctx, filePath); err != nil {
			return err
		}
		// The restore replaced apiKeys wholesale, so every cached verification
		// may belong to a key the snapshot removed or disabled. The middleware
		// re-arms an entry on every request, so a stale row would never age out
		// while the key stays in use.
		keikey.DefaultAuthCache().Clear()
		// The snapshot's settings carry the revocation floor they were taken
		// with, and boot trusts that value. Stamp a fresh one so a session an
		// operator already killed before the backup cannot verify again.
		floor := auth.RevokeSessionsAt(time.Now())
		if err := repo.UpdateSettingsRaw(map[string]any{"sessionRevokedBefore": floor}); err != nil {
			log.Warn("auth", "restore could not persist the session revocation floor", "error", err)
		}
		return nil
	case ".json":
		data, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("read json backup: %w", err)
		}
		if jsonImporter != nil {
			return jsonImporter(ctx, data)
		}
		return fmt.Errorf("no json importer provided")
	default:
		return fmt.Errorf("unsupported backup format %q (expected .sqlite or .json)", ext)
	}
}

// staleStagingAge bounds how long an abandoned staging directory may linger.
// ponytail: age-based recovery; a backup cannot run for a day. Add a lock file
// if overlapping processes ever need an exact liveness check.
const staleStagingAge = 24 * time.Hour

// legacyStagingPattern is the exact name older versions used for a staging
// snapshot: backup-<stamp>-<nanos>-<seq>.sqlite.tmp.
var legacyStagingPattern = regexp.MustCompile(`^backup-\d{4}-\d{2}-\d{2}-\d{6}-\d{9}-\d+\.sqlite\.tmp$`)

// cleanStaleStaging removes staging output left by a process that died before
// cleanup. Fresh entries are kept: another Manager may be writing them now,
// and the active run touches its staging directory.
func cleanStaleStaging(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	cutoff := time.Now().Add(-staleStagingAge)
	for _, entry := range entries {
		name := entry.Name()
		info, err := entry.Info()
		if err != nil || info.ModTime().After(cutoff) {
			continue
		}
		path := filepath.Join(dir, name)
		switch {
		case entry.IsDir() && strings.HasPrefix(name, ".backup-staging-"):
			if err := os.RemoveAll(path); err != nil {
				log.Warn("backup", "remove stale staging dir failed", "path", name, "error", err)
			}
		case info.Mode().IsRegular() && legacyStagingPattern.MatchString(name):
			if err := os.Remove(path); err != nil {
				log.Warn("backup", "remove stale staging file failed", "path", name, "error", err)
			}
		}
	}
}
