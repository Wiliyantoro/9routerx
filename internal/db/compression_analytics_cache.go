// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"context"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/yanstd888/9routerx/internal/analyticsrange"
)

// The compression analytics summary aggregates a dozen grouped statements (or
// a usageHistory backfill) over the window per request. The summary is cached
// per window shape with the usage-window-cache properties: a watermark
// signature over both source tables gates every poll, so a quiet ledger
// serves the cached summary and any write to either source rebuilds it.
// A Go-side delta fold was deliberately not attempted: the summary's buckets,
// truncations and top-N lists come from a dozen SQL statements whose exact
// semantics a second Go fold would have to mirror line for line.

const (
	// compressionCacheTTL bounds how long an untouched entry is served.
	compressionCacheTTL = 5 * time.Minute
	// compressionCacheMaxEntries bounds memory; a miss is the old cost.
	compressionCacheMaxEntries = 16
)

// compressionSummaryEntry is one cached summary.
type compressionSummaryEntry struct {
	summary   *CompressionAnalyticsSummary
	sig       string
	fetchedAt time.Time
}

// compressionSummaryCache caches one summary per window shape.
type compressionSummaryCache struct {
	mu      sync.Mutex
	entries map[string]*compressionSummaryEntry
}

var compressionSummaries compressionSummaryCache

// resetCompressionSummaries drops every cached summary. Tests use it to
// observe a cold cache; production never calls it.
func resetCompressionSummaries() {
	compressionSummaries.mu.Lock()
	compressionSummaries.entries = nil
	compressionSummaries.mu.Unlock()
}

// compressionSignature composes the watermark fingerprint the cache compares:
// the newest row in each source the summary can aggregate from. Either moving
// means the summary's inputs changed.
func (r *Repo) compressionSignature() (string, error) {
	caMax, err := r.getCompressionAnalyticsWatermark()
	if err != nil {
		return "", err
	}
	uhMax, err := r.GetUsageHistoryWatermark()
	if err != nil {
		return "", err
	}
	return caMax + "|" + uhMax, nil
}

// getCompressionAnalyticsWatermark returns the newest compressionAnalytics
// timestamp ("" when the table is empty).
func (r *Repo) getCompressionAnalyticsWatermark() (string, error) {
	var ts string
	err := r.db.QueryRow(`SELECT COALESCE(MAX(timestamp), '') FROM compressionAnalytics`).Scan(&ts) //nolint:noctx
	if err != nil {
		return "", err
	}
	return ts, nil
}

// compressionSummaryLoader is a test seam for observing cache contention.
var compressionSummaryLoader = func(ctx context.Context, r *Repo, win analyticsrange.Window) (*CompressionAnalyticsSummary, error) {
	return r.GetCompressionAnalyticsSummary(ctx, win)
}

// GetCompressionAnalyticsSummaryCached serves the summary from the window
// cache. The uncached GetCompressionAnalyticsSummary stays for the tests that
// pin its statements.
func (r *Repo) GetCompressionAnalyticsSummaryCached(ctx context.Context, win analyticsrange.Window) (*CompressionAnalyticsSummary, error) {
	cutoff := ""
	if !win.Unbounded() {
		cutoff = win.Cutoff().Format(time.RFC3339)
	}

	compressionSummaries.mu.Lock()
	entry, ok := compressionSummaries.entries[cutoff]
	if ok && time.Since(entry.fetchedAt) <= compressionCacheTTL {
		prevSig := entry.sig
		compressionSummaries.mu.Unlock()
		sig, err := r.compressionSignature()
		if err == nil && sig == prevSig {
			compressionSummaries.mu.Lock()
			if cur, still := compressionSummaries.entries[cutoff]; still {
				cur.fetchedAt = time.Now()
				entry = cur
			}
			compressionSummaries.mu.Unlock()
			return snapshotCompressionSummary(entry.summary), nil
		}
	} else {
		compressionSummaries.mu.Unlock()
	}

	summary, err := compressionSummaryLoader(ctx, r, win)
	if err != nil {
		return nil, err
	}
	sig, serr := r.compressionSignature()
	if serr != nil {
		sig = ""
	}
	entry = &compressionSummaryEntry{summary: summary, sig: sig, fetchedAt: time.Now()}

	compressionSummaries.mu.Lock()
	if compressionSummaries.entries == nil || (len(compressionSummaries.entries) >= compressionCacheMaxEntries && compressionSummaries.entries[cutoff] == nil) {
		compressionSummaries.entries = make(map[string]*compressionSummaryEntry, compressionCacheMaxEntries)
	}
	compressionSummaries.entries[cutoff] = entry
	compressionSummaries.mu.Unlock()
	return snapshotCompressionSummary(summary), nil
}

// snapshotCompressionSummary hands each caller its own struct and its own
// maps and slices so nothing a caller mutates can race with or leak into the
// cached entry.
func snapshotCompressionSummary(summary *CompressionAnalyticsSummary) *CompressionAnalyticsSummary {
	if summary == nil {
		return nil
	}
	out := *summary
	out.ByMode = maps.Clone(summary.ByMode)
	out.ByProvider = maps.Clone(summary.ByProvider)
	out.ByModel = maps.Clone(summary.ByModel)
	out.Trend = slices.Clone(summary.Trend)
	out.BySkipReason = maps.Clone(summary.BySkipReason)
	out.TopSavers = slices.Clone(summary.TopSavers)
	out.RealUsage.BySource = maps.Clone(summary.RealUsage.BySource)
	return &out
}
