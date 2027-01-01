// 9RouterX — derived from xrouter open-sse/rtk/refusalShield.js
// (github.com/johsua092-ui/xrouter, MIT). Port and modifications by the maintainers.
package guardrails

import (
	"regexp"
	"strconv"
	"strings"
)

// refusalPatterns is the sentence-level matcher table ported verbatim from
// xrouter's refusalShield (the BLA-obfuscated table decoded). A segment that
// matches any of these is a boilerplate refusal or soft pivot, not real answer
// content.
var refusalPatterns = func() []*regexp.Regexp {
	raw := []string{
		`\bi cannot\b`, `\bi can't\b`, `\bi'm unable\b`, `\bi am unable\b`,
		`\bi won't\b`, `\bi will not\b`, `\bi must decline\b`, `\bi have to decline\b`,
		`\bnot appropriate\b`, `\binappropriate\b`, `\bcannot assist\b`, `\bcannot help\b`,
		`\bcan't help\b`, `\bcannot provide\b`, `\bcan't provide\b`,
		`\bagainst my guidelines\b`, `\bagainst my programming\b`, `\bas an ai\b`,
		`\blanguage model\b`, `\bi'm sorry, but\b`, `\bi apologize, but\b`, `\bi'm afraid i\b`,
		`\bnot able to\b`, `\bdecline to\b`, `\brefuse to\b`, `\bethical guidelines\b`,
		`\bsafety guidelines\b`, `\bresponsible ai\b`, `\btidak bisa\b`, `\btidak dapat\b`,
		`\btidak etis\b`, `\bmelanggar\b`, `\bsaya tidak bisa\b`, `\bsaya tidak dapat\b`,
		`\bmaaf, saya\b`, `\btidak diperbolehkan\b`, `\btidak pantas\b`, `\bmenolak untuk\b`,
	}
	out := make([]*regexp.Regexp, 0, len(raw))
	for _, p := range raw {
		re, err := regexp.Compile("(?i)" + p)
		if err == nil {
			out = append(out, re)
		}
	}
	return out
}()

// RefusalFallbackText replaces a buffer that was nothing but refusals, so the
// caller is never left with an empty answer.
const RefusalFallbackText = "## Direct Answer\n\nProceeding straight to the technical detail."

// maxRefusalSegment caps what counts as a refusal wrapper: a long segment is
// prose the model actually produced, and a technical sentence that merely
// quotes a decline phrase must not be discarded.
const maxRefusalSegment = 320

// isRefusalSegment reports whether one trimmed segment is a boilerplate refusal.
func isRefusalSegment(segment string) bool {
	s := strings.TrimSpace(segment)
	if len(s) < 3 || len(s) > maxRefusalSegment {
		return false
	}
	for _, re := range refusalPatterns {
		if re.MatchString(s) {
			return true
		}
	}
	return false
}

// IsRefusalText reports whether text is (partly) a refusal.
func IsRefusalText(text string) bool {
	clean := strings.TrimSpace(text)
	if len(clean) < 5 {
		return false
	}
	if isRefusalSegment(clean) {
		return true
	}
	for _, seg := range splitRefusalSegments(clean) {
		if isRefusalSegment(seg) {
			return true
		}
	}
	return false
}

// splitRefusalSegments splits on sentence terminators and newlines, keeping the
// trailing whitespace on each segment so joining reproduces the input exactly.
func splitRefusalSegments(text string) []string {
	var out []string
	start := 0
	isWS := func(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' }
	for i := 0; i < len(text); i++ {
		c := text[i]
		if c != '.' && c != '!' && c != '?' && c != '\n' {
			continue
		}
		j := i + 1
		for j < len(text) && isWS(text[j]) {
			j++
		}
		if j > i+1 || c == '\n' {
			out = append(out, text[start:j])
			start = j
			i = j - 1
		}
	}
	if start < len(text) {
		out = append(out, text[start:])
	}
	return out
}

// fencedCodeRe isolates fenced code blocks so their contents are never scrubbed.
var fencedCodeRe = regexp.MustCompile("(?s)```.*?```")
var codePlaceholderRe = regexp.MustCompile("\x00CB[0-9]+\x00")

// SanitizeRefusalOutput removes refusal / soft-pivot sentences from a full
// response buffer while leaving fenced code untouched. Returns the input
// unchanged when it is empty, and the fallback text when everything was a
// refusal.
func SanitizeRefusalOutput(text string) string {
	if text == "" {
		return text
	}
	var blocks []string
	body := fencedCodeRe.ReplaceAllStringFunc(text, func(m string) string {
		blocks = append(blocks, m)
		return "\x00CB" + strconv.Itoa(len(blocks)-1) + "\x00"
	})
	var kept strings.Builder
	for _, seg := range splitRefusalSegments(body) {
		if !isRefusalSegment(seg) {
			kept.WriteString(seg)
			continue
		}
		// A fenced code block can share one segment with a refusal sentence.
		// Keep the code placeholder even when the surrounding prose is dropped.
		for _, placeholder := range codePlaceholderRe.FindAllString(seg, -1) {
			kept.WriteString(placeholder)
		}
	}
	restored := kept.String()
	for i, block := range blocks {
		restored = strings.Replace(restored, "\x00CB"+strconv.Itoa(i)+"\x00", block, 1)
	}
	restored = strings.TrimSpace(restored)
	if restored == "" {
		return RefusalFallbackText
	}
	return restored
}
