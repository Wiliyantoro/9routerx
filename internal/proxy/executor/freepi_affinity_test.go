// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"testing"
	"time"
)

// TestFreepiConversationAffinity pins FreePI's 24-hour conversation affinity:
// a conversation id keeps the same account fingerprint until the TTL expires,
// and a different conversation gets its own pin. Without this, switching
// accounts mid-conversation answers 403 "belongs to another free-pi".
func TestFreepiConversationAffinity(t *testing.T) {
	now := time.Unix(1000, 0)
	a := newFreepiAffinity(24*time.Hour, func() time.Time { return now })
	if got := a.Pin("conv-1", "acct-a"); got != "acct-a" {
		t.Fatalf("first pin = %q", got)
	}
	if got := a.Pin("conv-1", "acct-b"); got != "acct-a" {
		t.Fatalf("affinity broke: got %q, want acct-a", got)
	}
	if got := a.Pin("conv-2", "acct-b"); got != "acct-b" {
		t.Fatalf("distinct conversation = %q", got)
	}
	now = now.Add(23 * time.Hour)
	if got := a.Pin("conv-1", "acct-b"); got != "acct-a" {
		t.Fatalf("affinity broke inside TTL: %q", got)
	}
	now = now.Add(2 * time.Hour)
	if got := a.Pin("conv-1", "acct-b"); got != "acct-b" {
		t.Fatalf("affinity did not expire after 24h: %q", got)
	}
}
