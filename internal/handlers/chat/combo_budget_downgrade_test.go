// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package chat

import (
	"context"
	"net/http/httptest"
	"testing"

	"github.com/yanstd888/9routerx/internal/budget"
)

func TestComboBudgetGateDowngradeReservesRestrictedSpend(t *testing.T) {
	repo := comboBudgetTestSetup(t, 1_000_000, budget.PeriodTotal) // $1
	stampComboSpend(t, repo, "n3-budgeted", 0.30)
	budget.SetBreachMode(budget.BreachModeDowngrade)
	h := &ChatHandler{Repo: repo}
	members := []string{"openai/gpt-4o-mini", "openai/gpt-4.1"}
	body := []byte(`{"model":"n3-budgeted","max_tokens":1000000,"messages":[{"role":"user","content":"hi"}]}`)

	var rel1, rel2, rel3 func()
	t.Cleanup(func() {
		if rel1 != nil {
			rel1()
		}
		if rel2 != nil {
			rel2()
		}
		if rel3 != nil {
			rel3()
		}
	})

	rec1 := httptest.NewRecorder()
	got1, blocked1, r1 := h.comboBudgetGate(context.Background(), rec1, "n3-budgeted", members, body)
	rel1 = r1
	if blocked1 {
		t.Fatalf("first downgraded request was blocked: status %d", rec1.Code)
	}
	if len(got1) != 1 {
		t.Fatalf("restricted members = %v, want the single cheapest", got1)
	}
	if rel1 == nil {
		t.Fatal("downgraded request admitted without reserving its restricted cost")
	}

	rec2 := httptest.NewRecorder()
	_, blocked2, r2 := h.comboBudgetGate(context.Background(), rec2, "n3-budgeted", members, body)
	rel2 = r2
	if !blocked2 {
		t.Fatal("second downgraded request passed although the first reserved the remaining budget")
	}
	if r2 != nil {
		t.Fatal("blocked request received a release function")
	}

	rel1()
	rel1 = nil

	rec3 := httptest.NewRecorder()
	_, blocked3, r3 := h.comboBudgetGate(context.Background(), rec3, "n3-budgeted", members, body)
	rel3 = r3
	if blocked3 {
		t.Fatal("request blocked after the downgrade reservation was released")
	}
	if r3 == nil {
		t.Fatal("second downgrade after release did not reserve")
	}
}
