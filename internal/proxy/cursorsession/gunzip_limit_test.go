package cursorsession

import (
	"bytes"
	"compress/gzip"
	"testing"
)

func gzipBytesForTest(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(b); err != nil {
		t.Fatalf("gzip write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("gzip close: %v", err)
	}
	return buf.Bytes()
}

// GS-03: the session trailer gunzip is capped at maxSessionGunzipBytes, so a
// decompression bomb is refused instead of inflated without limit.
func TestGunzipSessionTrailerCapped(t *testing.T) {
	big := make([]byte, 4<<20)
	comp := gzipBytesForTest(t, big)
	if len(comp) > 64<<10 {
		t.Fatalf("bomb fixture is not small: %d bytes", len(comp))
	}
	if out, ok := gunzip(comp); ok || out != nil {
		t.Fatalf("session gunzip bomb accepted: %d bytes", len(out))
	}
	small := gzipBytesForTest(t, []byte(`{"ok":true}`))
	if out, ok := gunzip(small); !ok || string(out) != `{"ok":true}` {
		t.Fatalf("small trailer rejected: ok=%v out=%q", ok, out)
	}
}
