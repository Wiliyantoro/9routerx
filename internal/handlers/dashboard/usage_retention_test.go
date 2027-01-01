// 9RouterX — ported & modified by https://github.com/yanstd888/ — https://t.me/aiclub_id
package dashboard

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// The handler's parameter parsing is what decides how much of the billing ledger
// a single request deletes, so the refusals matter as much as the happy path: a
// window that silently rounded to zero would read in the UI as "nothing to prune"
// while the operator believed they had asked for a deletion.
func TestRequestedLedgerDays(t *testing.T) {
	tests := []struct {
		name     string
		target   string
		body     string
		want     int
		wantErr  bool
		errMatch string
	}{
		{name: "query days wins", target: "/x?days=90", want: 90},
		{name: "query days zero refused", target: "/x?days=0", wantErr: true, errMatch: "positive"},
		{name: "query days negative refused", target: "/x?days=-5", wantErr: true, errMatch: "positive"},
		{name: "query days non-numeric refused", target: "/x?days=abc", wantErr: true, errMatch: "positive"},
		{name: "query days above ceiling refused", target: "/x?days=999999", wantErr: true, errMatch: "ceiling"},
		{name: "query days at ceiling accepted", target: "/x?days=36500", want: 36500},
		{name: "body days accepted", target: "/x", body: `{"days":45}`, want: 45},
		{name: "body days zero refused", target: "/x", body: `{"days":0}`, wantErr: true, errMatch: "positive"},
		{name: "empty body defers to setting", target: "/x", want: 0},
		{name: "shared body with other keys defers", target: "/x", body: `{}`, want: 0},
		{name: "query wins over body", target: "/x?days=10", body: `{"days":99}`, want: 10},
		{name: "malformed body is refused", target: "/x", body: `not json`, wantErr: true},
		{name: "wrongly typed days is refused", target: "/x", body: `{"days":"thirty"}`, wantErr: true},
		{name: "truncated body is refused", target: "/x", body: `{"days":`, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r *http.Request
			if tt.body == "" {
				r = httptest.NewRequest(http.MethodPost, tt.target, nil)
			} else {
				r = httptest.NewRequest(http.MethodPost, tt.target, strings.NewReader(tt.body))
			}
			got, err := requestedLedgerDays(r)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("requestedLedgerDays = %d, want an error", got)
				}
				if tt.errMatch != "" && !strings.Contains(err.Error(), tt.errMatch) {
					t.Errorf("error = %q, want it to mention %q", err, tt.errMatch)
				}
				return
			}
			if err != nil {
				t.Fatalf("requestedLedgerDays: %v", err)
			}
			if got != tt.want {
				t.Errorf("requestedLedgerDays = %d, want %d", got, tt.want)
			}
		})
	}
}

// An explicit cutoff is converted into the day window the repository takes, and
// the derived value answers the same ceilings and refusals as a literal count.
// The clock is injected so the day-boundary cases are exact: the repository
// prunes rows older than now-days*24h, so the window must round UP to the
// elapsed time and never shrink the keep-range below the requested instant.
func TestDaysFromBefore(t *testing.T) {
	now := time.Date(2026, 6, 15, 12, 0, 0, 0, time.UTC)

	tests := []struct {
		name    string
		before  string
		want    int
		wantErr error
	}{
		{
			name:   "a date-only cutoff keeps the whole elapsed day",
			before: "2026-06-14", // midnight UTC, 36h before now
			want:   2,
		},
		{
			name:   "1.9 days rounds up to 2",
			before: now.Add(-45*time.Hour - 36*time.Minute).Format(time.RFC3339),
			want:   2,
		},
		{
			name:   "an exact multiple of a day stays exact",
			before: now.Add(-72 * time.Hour).Format(time.RFC3339),
			want:   3,
		},
		{
			name:   "less than a day rounds up to one, never zero",
			before: now.Add(-1 * time.Hour).Format(time.RFC3339),
			want:   1,
		},
		{
			name:    "a future instant is refused",
			before:  now.Add(48 * time.Hour).Format(time.RFC3339),
			wantErr: errLedgerBeforeFuture,
		},
		{
			name:    "an unparseable cutoff is refused",
			before:  "last tuesday",
			wantErr: errBadLedgerBefore,
		},
		{
			name:    "an ancient cutoff is refused by the ceiling",
			before:  "1800-01-01",
			wantErr: errLedgerDaysTooWide,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := daysFromBefore(tt.before, now)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("daysFromBefore(%q) error = %v, want %v", tt.before, err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("daysFromBefore: %v", err)
			}
			if got != tt.want {
				t.Errorf("daysFromBefore(%q) = %d, want %d", tt.before, got, tt.want)
			}
		})
	}
}

// ?dryRun= only accepts the affirmative spellings; anything else must be read as
// a real deletion request, never silently treated as a preview.
func TestIsDryRun(t *testing.T) {
	for _, tt := range []struct {
		query string
		want  bool
	}{
		{"", false},
		{"?dryRun=1", true},
		{"?dryRun=true", true},
		{"?dryRun=yes", true},
		{"?dryRun=0", false},
		{"?dryRun=false", false},
		{"?dryRun=", false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/x"+tt.query, nil)
		if got := isDryRun(r); got != tt.want {
			t.Errorf("isDryRun(%q) = %v, want %v", tt.query, got, tt.want)
		}
	}
}

// A prune body that cannot be read or decoded must not be mistaken for an
// absent one: the fallback would delete with the configured window, which the
// caller never asked for. The seeded old row is what a fallback would prune, so
// its survival is the assertion that PruneUsageHistory never ran.
func TestHandlePruneUsageHistoryRejectsUnreadableBody(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		limit      int64
		wantStatus int
	}{
		{name: "wrongly typed days", body: `{"days":"thirty"}`, wantStatus: http.StatusBadRequest},
		{name: "truncated JSON", body: `{"days":`, wantStatus: http.StatusBadRequest},
		{name: "over the body limit", body: `{"days":30}`, limit: 4, wantStatus: http.StatusRequestEntityTooLarge},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, cleanup := setupTestDB(t)
			defer cleanup()

			if _, err := repo.RawDB().Exec(
				`INSERT INTO settings (id, data) VALUES (1, '{"usageHistoryRetentionDays":1}')`); err != nil {
				t.Fatalf("seed settings: %v", err)
			}
			if _, err := repo.RawDB().Exec(
				`INSERT INTO usageHistory (timestamp, provider, apiKey, clientKey, promptTokens, completionTokens)
				 VALUES ('2000-01-01T00:00:00Z', 'openai', '', '', 10, 5)`); err != nil {
				t.Fatalf("seed usageHistory: %v", err)
			}

			h := &DashboardHandler{Repo: repo}
			req := httptest.NewRequest(http.MethodPost, "/api/settings/database/prune-usage", strings.NewReader(tt.body))
			if tt.limit > 0 {
				req.Body = http.MaxBytesReader(httptest.NewRecorder(), req.Body, tt.limit)
			}
			rec := httptest.NewRecorder()
			h.HandlePruneUsageHistory(rec, req)

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			var rows int
			if err := repo.RawDB().QueryRow(`SELECT COUNT(*) FROM usageHistory`).Scan(&rows); err != nil {
				t.Fatalf("count usageHistory: %v", err)
			}
			if rows != 1 {
				t.Errorf("usageHistory rows = %d, want 1: an unreadable body pruned with the fallback window", rows)
			}
		})
	}
}
