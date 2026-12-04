// 9RouterX — this file is part of a port maintained by https://github.com/yanstd888/ — https://t.me/aiclub_id
package reversiblerecall

import (
	"strings"
	"testing"
	"time"
)

// TestStoreAndRecall_RoundTrip pins the headline: a big payload stored under a
// marker id is returned byte-identical by Recall before its TTL lapses.
func TestStoreAndRecall_RoundTrip(t *testing.T) {
	s := NewStore(time.Hour)
	original := strings.Repeat("x", 10000)

	id, marker := s.Store(original)
	if id == "" {
		t.Fatal("Store returned an empty id")
	}
	if !strings.Contains(marker, id) {
		t.Fatalf("marker %q does not carry the id %q", marker, id)
	}
	got, ok := s.Recall(id)
	if !ok {
		t.Fatal("Recall missed a just-stored payload before TTL")
	}
	if got != original {
		t.Fatalf("Recall returned %d chars, want the original %d chars intact", len(got), len(original))
	}
}

// TestRecall_UnknownIDIsClearError pins that an unknown id (never stored, or a
// made-up one) returns a clear not-found rather than empty content that reads as
// "the tool worked".
func TestRecall_UnknownIDIsClearError(t *testing.T) {
	s := NewStore(time.Hour)
	if _, ok := s.Recall("9rx-ref:does-not-exist"); ok {
		t.Fatal("Recall of an unknown id reported ok, want a miss")
	}
}

// TestRecall_TTLExpiryIsClear pins the TTL contract: after expiry the payload is
// gone and Recall reports a miss, so the caller can answer with a clear "expired"
// message instead of stale or empty content.
func TestRecall_TTLExpiryIsClear(t *testing.T) {
	s := NewStore(10 * time.Millisecond)
	id, _ := s.Store("original body")

	time.Sleep(30 * time.Millisecond)
	if _, ok := s.Recall(id); ok {
		t.Fatal("Recall served an expired payload, want a miss after TTL")
	}
}

// TestMarkerShape pins the marker contract: it is a bracketed token the model
// can read and echo back into a get_original_context(id) call, and it is far
// smaller than the payload it stands in for.
func TestMarkerShape(t *testing.T) {
	s := NewStore(time.Hour)
	original := strings.Repeat("y", 8000)

	_, marker := s.Store(original)
	if len(marker) >= 200 {
		t.Fatalf("marker is %d chars, want a compact token far smaller than the payload", len(marker))
	}
	if !strings.Contains(marker, MarkerPrefix) {
		t.Fatalf("marker %q missing the %q prefix", marker, MarkerPrefix)
	}
}

// TestStore_DeterministicIDsForSameContent pins that identical content maps to
// the same id, so a marker re-resolves across requests carrying the same
// context (the marker re-resolution requirement).
func TestStore_DeterministicIDsForSameContent(t *testing.T) {
	s := NewStore(time.Hour)
	original := "the exact same big payload"

	id1, _ := s.Store(original)
	id2, _ := s.Store(original)
	if id1 != id2 {
		t.Fatalf("same content stored to ids %q and %q, want deterministic ids", id1, id2)
	}
}
