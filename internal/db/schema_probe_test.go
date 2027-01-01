package db

import (
	"errors"
	"testing"
)

// CCE-05: a probe that errors is not cached; the next call retries and picks
// up the real answer.
func TestSchemaProbeRetriesAfterError(t *testing.T) {
	var p schemaProbe
	calls := 0
	flaky := func() (bool, error) {
		calls++
		if calls == 1 {
			return false, errors.New("transient busy")
		}
		return true, nil
	}
	if p.present(flaky) {
		t.Fatal("present() = true on the first (failing) probe")
	}
	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if !p.present(flaky) {
		t.Fatal("present() = false on the retry after the transient error")
	}
	if calls != 2 {
		t.Fatalf("calls = %d, want 2 (the error must not be cached)", calls)
	}
	// A successful answer IS cached.
	if !p.present(func() (bool, error) { t.Fatal("probe ran again after a successful answer"); return false, nil }) {
		t.Fatal("cached answer lost")
	}
}

func TestSchemaProbeCachesFalseAfterSuccess(t *testing.T) {
	var p schemaProbe
	if p.present(func() (bool, error) { return false, nil }) {
		t.Fatal("present() = true for a successful false probe")
	}
	if p.present(func() (bool, error) { t.Fatal("probe re-ran after a successful false answer"); return true, nil }) {
		t.Fatal("present() = true after cached false")
	}
}
