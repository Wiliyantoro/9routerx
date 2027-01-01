// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package db

import (
	"testing"
	"time"
)

// An increment between the period boundary and the hourly reset pass must not
// make the old period look current.
func TestIncrementDoesNotMaskFreeTierRollover(t *testing.T) {
	repo := openEphemeralSchemaDB(t)
	if err := repo.SetFreeTierBudget("provider", 1000, 3); err != nil {
		t.Fatalf("seed budget: %v", err)
	}
	if _, err := repo.db.Exec(
		`UPDATE freeTierBudget SET usedThisPeriod = 50, lastUpdated = ?, periodStart = ? WHERE provider = 'provider'`,
		"2026-02-10T12:00:00Z", "2026-02-03T00:00:00Z",
	); err != nil {
		t.Fatalf("seed stale period: %v", err)
	}

	if err := repo.IncrementFreeTierUsage("provider", 25); err != nil {
		t.Fatalf("increment: %v", err)
	}
	reset, err := repo.ResetFreeTierPeriodsDue(time.Date(2026, 3, 4, 1, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("reset due: %v", err)
	}
	if len(reset) != 1 || reset[0] != "provider" {
		t.Fatalf("reset = %v, want [provider]", reset)
	}
	budgets, err := repo.GetFreeTierBudgets()
	if err != nil {
		t.Fatalf("get budgets: %v", err)
	}
	if budgets[0].UsedThisPeriod != 0 {
		t.Fatalf("usedThisPeriod = %d, want 0", budgets[0].UsedThisPeriod)
	}
}
