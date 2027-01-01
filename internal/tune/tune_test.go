// 9RouterX — source port and modifications by https://github.com/yanstd888/
package tune

import (
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/yanstd888/9routerx/internal/db"
)

func fixture() []db.UsageHistoryRow {
	var rows []db.UsageHistoryRow
	base := time.Date(2026, 11, 1, 9, 0, 0, 0, time.UTC)
	for s := 0; s < 3; s++ {
		prompt := 8000
		for i := 0; i < 25; i++ {
			if i%8 == 7 {
				prompt = 9000 // the agent's own compaction: prompt falls back
			}
			rows = append(rows, db.UsageHistoryRow{
				Timestamp:        base.Add(time.Duration(s*25+i) * time.Minute).Format(time.RFC3339),
				Provider:         "anthropic",
				Model:            "claude-sonnet-4-5",
				ClientKey:        fmt.Sprintf("sk-client-%d", s),
				PromptTokens:     prompt,
				CompletionTokens: 300,
				Tokens:           "{}",
			})
			prompt += 2500
		}
	}
	return rows
}

func TestFromRows(t *testing.T) {
	rows := fixture()
	rows = append(rows, db.UsageHistoryRow{Timestamp: "not-a-time", PromptTokens: 1})
	calls := FromRows(rows)
	if len(calls) != 75 {
		t.Fatalf("calls = %d, want 75 (the undated row is dropped)", len(calls))
	}
	if calls[0].Stream != "sk-client-0" || calls[0].Prompt != 8000 || calls[0].Out != 300 {
		t.Fatalf("first call = %+v", calls[0])
	}
	if calls[0].Time.IsZero() {
		t.Fatal("time not parsed")
	}
	// A row without a client key still belongs to a stream.
	if got := FromRows([]db.UsageHistoryRow{{Timestamp: "2026-11-01T09:00:00Z", APIKey: "acct-1", PromptTokens: 5}}); len(got) != 1 || got[0].Stream == "" {
		t.Fatalf("fallback stream = %+v", got)
	}
}

func TestAdviseDeterministic(t *testing.T) {
	rows := fixture()
	a := Advise(rows, DefaultOpts())
	b := Advise(rows, DefaultOpts())
	if len(a) != 1 {
		t.Fatalf("advice = %+v, want one model", a)
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatalf("two runs differ:\n%s\n%s", ja, jb)
	}
	if a[0].Best <= 0 || a[0].Facts.Calls != 75 || a[0].Facts.Streams != 3 {
		t.Fatalf("advice = %+v", a[0])
	}
}

func TestAdviseNeedsData(t *testing.T) {
	if got := Advise(fixture()[:20], DefaultOpts()); got != nil {
		t.Fatalf("advice from 20 calls = %+v, want nil", got)
	}
	if got := Advise(nil, DefaultOpts()); got != nil {
		t.Fatalf("advice from nothing = %+v, want nil", got)
	}
}
