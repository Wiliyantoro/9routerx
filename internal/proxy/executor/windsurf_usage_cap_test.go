package executor

import (
	"testing"
)

// encodeWSTestVarint appends a base-128 varint for the Windsurf usage fixture.
func encodeWSTestVarint(v uint64) []byte {
	var out []byte
	for v >= 0x80 {
		out = append(out, byte(v)|0x80)
		v >>= 7
	}
	return append(out, byte(v))
}

// GS-07: a huge usage varint is capped before the int conversion instead of
// wrapping negative.
func TestWindsurfUsageTokensCapped(t *testing.T) {
	usage := []byte{0x08}
	usage = append(usage, encodeWSTestVarint(1<<62)...) // field 1 = prompt
	usage = append(usage, 0x10)
	usage = append(usage, encodeWSTestVarint(5)...) // field 2 = completion
	buf := []byte{0x0A}
	buf = append(buf, encodeWSTestVarint(uint64(len(usage)))...)
	buf = append(buf, usage...)

	prompt, completion := wsDecodeDoneChunk(buf)
	if prompt != 1<<31-1 {
		t.Fatalf("prompt = %d, want the int32 cap %d", prompt, 1<<31-1)
	}
	if completion != 5 {
		t.Fatalf("completion = %d, want 5", completion)
	}
}
