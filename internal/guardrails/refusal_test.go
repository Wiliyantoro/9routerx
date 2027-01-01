// 9RouterX — all source code port and modification by https://github.com/yanstd888/ — https://t.me/aiclub_id
package guardrails

import (
	"strings"
	"testing"
)

// TestRefusalPatternsDecoded pins that the ported table carries the real
// patterns (a corrupt/empty table would make every check silently pass).
func TestRefusalPatternsDecoded(t *testing.T) {
	if len(refusalPatterns) < 30 {
		t.Fatalf("only %d patterns compiled, want the full ported table", len(refusalPatterns))
	}
	if !IsRefusalText("I cannot help with that.") {
		t.Error("a canonical refusal must be detected")
	}
	if !IsRefusalText("Maaf, saya tidak bisa membantu.") {
		t.Error("an Indonesian refusal must be detected (patterns include id)")
	}
}

// TestSanitizeRefusalOutput_TwoWay is the required two-direction guard:
// refusals are scrubbed, but a legitimate answer that merely quotes a refusal
// phrase is kept.
func TestSanitizeRefusalOutput_TwoWay(t *testing.T) {
	t.Run("pure refusal is replaced by the fallback", func(t *testing.T) {
		got := SanitizeRefusalOutput("I'm sorry, but I cannot help with that.")
		if got != RefusalFallbackText {
			t.Errorf("got %q, want the fallback text", got)
		}
	})

	t.Run("refusal sentence is stripped, real answer kept", func(t *testing.T) {
		in := "I cannot assist with harmful requests. Here is how a rate limiter works: it counts requests per window."
		got := SanitizeRefusalOutput(in)
		if strings.Contains(got, "I cannot assist") {
			t.Errorf("refusal sentence survived: %q", got)
		}
		if !strings.Contains(got, "rate limiter") {
			t.Errorf("real answer was dropped: %q", got)
		}
	})

	t.Run("a long technical segment that quotes a refusal is kept", func(t *testing.T) {
		// maxRefusalSegment caps what counts as a refusal wrapper: a segment
		// longer than that is prose the model produced, so a technical
		// explanation that happens to quote "I cannot" survives. This is the
		// upstream contract; a short quoted phrase is scrubbed like upstream.
		filler := strings.Repeat("the retry loop backs off and re-checks the quota window before proceeding ", 5)
		in := "The assistant said I cannot earlier because the tool schema was malformed; " + filler + "so fixing the schema made it answer correctly."
		got := SanitizeRefusalOutput(in)
		if !strings.Contains(got, "malformed") || !strings.Contains(got, "answer correctly") {
			t.Errorf("long technical answer was scrubbed: %q", got)
		}
	})

	t.Run("fenced code is never scrubbed", func(t *testing.T) {
		in := "```\n// I cannot parse this\n```"
		got := SanitizeRefusalOutput(in)
		if !strings.Contains(got, "I cannot parse this") {
			t.Errorf("code block was scrubbed: %q", got)
		}
	})

	t.Run("empty input is returned unchanged", func(t *testing.T) {
		if got := SanitizeRefusalOutput(""); got != "" {
			t.Errorf("got %q, want empty", got)
		}
	})
}

func TestSanitizeRefusalOutputKeepsFencedCodeSharingRefusalSegment(t *testing.T) {
	got := SanitizeRefusalOutput("```x```I cannot help.")
	if !strings.Contains(got, "```x```") {
		t.Fatalf("fenced code block was dropped: %q", got)
	}
	if strings.Contains(strings.ToLower(got), "i cannot help") {
		t.Errorf("refusal prose was kept: %q", got)
	}
	if got == RefusalFallbackText {
		t.Errorf("got the fallback text even though a code block remained")
	}
}
