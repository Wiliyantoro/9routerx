// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"sync"
	"time"
)

// freepiAffinity pins a conversation id to one account fingerprint for 24h.
// FreePI rejects a turn served by a different account mid-conversation with
// 403 "belongs to another free-pi"; the pin prevents that without touching
// routing's cache-optimized strategy (which keys on prompt prefix, not on the
// caller's conversation id).
type freepiAffinity struct {
	mu   sync.Mutex
	ttl  time.Duration
	now  func() time.Time
	pins map[string]freepiPin
}

type freepiPin struct {
	account string
	expires time.Time
}

func newFreepiAffinity(ttl time.Duration, now func() time.Time) *freepiAffinity {
	if now == nil {
		now = time.Now
	}
	return &freepiAffinity{ttl: ttl, now: now, pins: make(map[string]freepiPin)}
}

// Pin returns the account already bound to conversation, or binds candidate
// and returns it when no live pin exists.
func (a *freepiAffinity) Pin(conversation, candidate string) string {
	if conversation == "" {
		return candidate
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	if p, ok := a.pins[conversation]; ok && now.Before(p.expires) {
		return p.account
	}
	a.pins[conversation] = freepiPin{account: candidate, expires: now.Add(a.ttl)}
	return candidate
}

// sweep drops expired pins so idle conversations cannot pin memory forever.
func (a *freepiAffinity) sweep() {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := a.now()
	for id, p := range a.pins {
		if !now.Before(p.expires) {
			delete(a.pins, id)
		}
	}
}
