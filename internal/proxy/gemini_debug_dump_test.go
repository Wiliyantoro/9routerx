package proxy

import (
	"os"
	"testing"
)

// GS-06: the debug dump uses a fresh random temp file (0600), not a fixed path.
func TestWriteDebugDumpCreatesUniqueFiles(t *testing.T) {
	p1, err := writeDebugDump("9router-test-*.json", []byte(`{"a":1}`))
	if err != nil {
		t.Fatalf("writeDebugDump: %v", err)
	}
	defer os.Remove(p1)
	p2, err := writeDebugDump("9router-test-*.json", []byte(`{"a":1}`))
	if err != nil {
		t.Fatalf("writeDebugDump second: %v", err)
	}
	defer os.Remove(p2)
	if p1 == p2 {
		t.Fatal("two dumps landed on the same path")
	}
	got, err := os.ReadFile(p1)
	if err != nil || string(got) != `{"a":1}` {
		t.Fatalf("dump content = %q (err %v)", got, err)
	}
}
