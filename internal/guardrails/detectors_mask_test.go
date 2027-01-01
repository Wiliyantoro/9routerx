// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package guardrails

import "testing"

func TestMaskFindingsKeepsTextAroundOverlappingSpans(t *testing.T) {
	text := "abcdef"
	got := maskFindings(text, []Finding{
		{Start: 1, End: 4, Redacted: "[A]"},
		{Start: 3, End: 5, Redacted: "[B]"},
	})
	if got != "a[A][B]f" {
		t.Fatalf("maskFindings = %q, want %q", got, "a[A][B]f")
	}
}
