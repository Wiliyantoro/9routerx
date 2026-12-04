// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package notifications

import (
	"context"
	"testing"
	"time"
)

// TestDailyCostWarningHonoursAlertPct pins A2: the daily-cost soft warning uses
// the key's AlertPct instead of a hard-coded 90%. A key at 50% alert threshold
// warns at 60% spend even though 60% < the old 90% default.
func TestDailyCostWarningHonoursAlertPct(t *testing.T) {
	repo := openScannerTestRepo(t)
	scanner := NewScanner(repo)
	baseTime := time.Date(2026, 11, 5, 12, 0, 0, 0, time.UTC)
	scanner.SetClock(func() time.Time { return baseTime })
	ctx := context.Background()

	if err := repo.CreateApiKey("k-pct", "sk-pct", "Pct Key", ""); err != nil {
		t.Fatalf("CreateApiKey: %v", err)
	}
	if err := repo.SetApiKeyDailyCostLimit("k-pct", 10.0); err != nil {
		t.Fatalf("SetApiKeyDailyCostLimit: %v", err)
	}
	// AlertPct=50, spend 6.0/10.0 = 60% -> should warn because 60 >= 50.
	if err := repo.SetApiKeyPeriodBudget("k-pct", 0, 0, "daily", 50, false); err != nil {
		t.Fatalf("SetApiKeyPeriodBudget: %v", err)
	}
	if err := repo.BumpApiKeyCostSpent("k-pct", 6.0, "2026-11-05"); err != nil {
		t.Fatalf("BumpApiKeyCostSpent: %v", err)
	}

	res, err := scanner.Scan(ctx)
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	found := false
	for _, k := range res.Created {
		if k == "quota:k-pct:cost:warning" {
			found = true
		}
	}
	if !found {
		t.Fatalf("daily-cost warning did not honour AlertPct=50 at 60%% spend: %+v", res.Created)
	}
}
