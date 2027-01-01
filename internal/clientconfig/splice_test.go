package clientconfig

import "testing"

// A parser bug must never panic on an out-of-range span; splice reports it and
// the caller's read-back turns that into ErrInternalInconsistency.
func TestSpliceRejectsInvalidSpan(t *testing.T) {
	src := []byte("abc")
	for _, span := range [][2]int{{-1, 1}, {2, 1}, {0, 4}} {
		if got := splice(src, span[0], span[1], nil); got != nil {
			t.Errorf("splice(%d, %d) = %q, want nil", span[0], span[1], got)
		}
	}
	if got := splice(src, 1, 2, []byte("X")); string(got) != "aXc" {
		t.Errorf("splice(1, 2) = %q, want %q", got, "aXc")
	}
}
