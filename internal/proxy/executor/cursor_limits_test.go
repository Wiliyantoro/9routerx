package executor

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/binary"
	"io"
	"testing"
	"time"
)

func gzipTestBytes(t *testing.T, b []byte) []byte {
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

func zlibTestBytes(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w := zlib.NewWriter(&buf)
	if _, err := w.Write(b); err != nil {
		t.Fatalf("zlib write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("zlib close: %v", err)
	}
	return buf.Bytes()
}

func flateTestBytes(t *testing.T, b []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	w, err := flate.NewWriter(&buf, flate.BestCompression)
	if err != nil {
		t.Fatalf("flate writer: %v", err)
	}
	if _, err := w.Write(b); err != nil {
		t.Fatalf("flate write: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("flate close: %v", err)
	}
	return buf.Bytes()
}

// GS-01: the 4-byte PoC {0x0A,0x03,'a','b'} used to panic in pbDecode (the
// length was checked before the length-varint bytes were advanced, and after
// an int conversion that could wrap).
func TestPbDecodeTruncatedLengthDoesNotPanic(t *testing.T) {
	if fields := pbDecode([]byte{0x0A, 0x03, 'a', 'b'}); len(fields) != 0 {
		t.Fatalf("fields = %v, want none for a truncated length-delimited field", fields)
	}
	huge := append([]byte{0x0A}, bytes.Repeat([]byte{0xff}, 9)...)
	huge = append(huge, 0x01, 'x')
	if got := pbDecode(huge); len(got) != 0 {
		t.Fatalf("huge length varint produced %v, want none", got)
	}
	// A valid field still decodes.
	ok := pbDecode([]byte{0x0A, 0x02, 'h', 'i'})
	if len(ok) != 1 || string(ok[0].Val) != "hi" {
		t.Fatalf("valid field = %v, want one 'hi' field", ok)
	}
}

func TestPbReadVarintRejectsOverlong(t *testing.T) {
	over := append(bytes.Repeat([]byte{0xff}, 10), 0x01)
	if _, n := pbReadVarint(over); n != 0 {
		t.Fatalf("11-byte varint accepted (n=%d)", n)
	}
	tenBad := append(bytes.Repeat([]byte{0xff}, 9), 0x02)
	if _, n := pbReadVarint(tenBad); n != 0 {
		t.Fatalf("10-byte varint with high 10th byte accepted (n=%d)", n)
	}
	tenOK := append(bytes.Repeat([]byte{0xff}, 9), 0x01)
	if v, n := pbReadVarint(tenOK); n != 10 || v != ^uint64(0) {
		t.Fatalf("valid max varint = (%d,%d), want (max,10)", v, n)
	}
	if _, n := pbReadVarint([]byte{0x80, 0x80}); n != 0 {
		t.Fatal("truncated varint accepted")
	}
}

// GS-02: a gzip bomb is cut at the frame cap (ROUTER_CURSOR_MAX_FRAME, clamped
// to 1 MiB..64 MiB) and the oversize counter moves; zlib and raw deflate use
// the same cap, and a small payload still inflates.
func TestCursorDecompressBombCapped(t *testing.T) {
	t.Setenv("ROUTER_CURSOR_MAX_FRAME", "1048576")
	big := make([]byte, 8<<20)
	comp := gzipTestBytes(t, big)
	if len(comp) > 64<<10 {
		t.Fatalf("bomb fixture is not small: %d bytes", len(comp))
	}
	before := CursorOversizeFrames()
	if out, ok := cursorGunzip(comp); ok || out != nil {
		t.Fatalf("gzip bomb accepted: %d bytes", len(out))
	}
	if CursorOversizeFrames() <= before {
		t.Fatal("oversize counter did not move on the gzip bomb")
	}
	small := gzipTestBytes(t, []byte("hello cursor"))
	if out, ok := cursorGunzip(small); !ok || string(out) != "hello cursor" {
		t.Fatalf("small gzip rejected: ok=%v out=%q", ok, out)
	}
	if _, ok := cursorZlibInflate(zlibTestBytes(t, big)); ok {
		t.Fatal("zlib bomb accepted")
	}
	if _, ok := cursorRawInflate(flateTestBytes(t, big)); ok {
		t.Fatal("raw deflate bomb accepted")
	}
}

func TestCursorDecodeFramesRejectsOversizeLength(t *testing.T) {
	t.Setenv("ROUTER_CURSOR_MAX_FRAME", "1048576")
	buf := make([]byte, 5)
	binary.BigEndian.PutUint32(buf[1:5], 2<<20)
	before := CursorOversizeFrames()
	frames, rest := cursorDecodeFrames(buf)
	if len(frames) != 0 || len(rest) != 0 {
		t.Fatalf("oversize frame not dropped: frames=%d rest=%d", len(frames), len(rest))
	}
	if CursorOversizeFrames() <= before {
		t.Fatal("oversize counter did not move on a declared oversize frame")
	}
}

// EX-02: an incomplete frame that grows past the cap is dropped and counted
// instead of buffered forever.
func TestCursorFramePumpDropsOversizePending(t *testing.T) {
	t.Setenv("ROUTER_CURSOR_MAX_FRAME", "1048576")
	before := CursorOversizeFrames()
	head := make([]byte, 5)
	binary.BigEndian.PutUint32(head[1:5], 1<<20)
	body := io.MultiReader(bytes.NewReader(head), bytes.NewReader(bytes.Repeat([]byte{'x'}, (1<<20)+4096)))
	if err := cursorFramePump(context.Background(), body, func([]byte) bool { return true }); err != nil {
		t.Fatalf("pump: %v", err)
	}
	if CursorOversizeFrames() <= before {
		t.Fatal("pending cap did not count a dropped frame")
	}
}

// EX-01: deeply nested google.protobuf.Value is bounded by the depth guard
// (the recursion used to be unbounded and could exhaust the goroutine stack).
func TestCursorDecodeAgentValueDepthCap(t *testing.T) {
	cur := pbTestLenField(cursorValueString, []byte("leaf"))
	for i := 0; i < 150; i++ {
		cur = pbTestLenField(cursorValueList, pbTestLenField(cursorListItem, cur))
	}
	done := make(chan any, 1)
	go func() { done <- cursorDecodeAgentValue(cur) }()
	var got any
	select {
	case got = <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("cursorDecodeAgentValue did not terminate on deep nesting")
	}
	depth := 0
	for {
		arr, ok := got.([]any)
		if !ok || len(arr) != 1 {
			break
		}
		depth++
		got = arr[0]
	}
	if depth > cursorMaxAgentValueDepth+1 {
		t.Fatalf("decoded nesting depth = %d, want capped at %d", depth, cursorMaxAgentValueDepth)
	}
	if got != nil {
		t.Fatalf("deepest value = %v, want nil past the depth cap", got)
	}
}

func pbTestLenField(num int, payload []byte) []byte {
	out := pbAppendVarint(nil, uint64(num)<<3|2)
	out = pbAppendVarint(out, uint64(len(payload)))
	return append(out, payload...)
}

// FuzzCursorPbDecode keeps the old 4-byte panic and huge varints in the seed
// corpus so the regression is exercised on every `go test`.
func FuzzCursorPbDecode(f *testing.F) {
	f.Add([]byte{0x0A, 0x03, 'a', 'b'})
	f.Add(append([]byte{0x0A}, bytes.Repeat([]byte{0xff}, 9)...))
	f.Add([]byte{0x0A, 0x02, 'h', 'i'})
	f.Add([]byte{})
	f.Fuzz(func(t *testing.T, data []byte) {
		fields := pbDecode(data)
		for _, fl := range fields {
			_ = fl.Str()
		}
		_ = cursorDecompressPayload(data, 0x03)
		_ = cursorDecodeAgentValue(data)
	})
}
