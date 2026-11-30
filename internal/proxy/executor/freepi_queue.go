// 9RouterX — port and modifications by https://github.com/yanstd888/ — https://t.me/aiclub_id
package executor

import (
	"context"
	"errors"
	"sync"
	"time"
)

// ErrFreepiQueueTimeout reports that a request waited too long for the
// single-concurrency slot of a FreePI account. Upstream serialises one stream
// per token, so a queue that waits until the client aborts produces tens of
// seconds of silence; a bounded wait lets the caller fail over instead.
var ErrFreepiQueueTimeout = errors.New("freepi: queue slot wait timed out")

// freepiTokenQueue enforces strict serialisation per token (limit = 1). A
// channel of capacity one is the lock: the holder owns the token until it
// calls the returned unlock, and every other caller waits on the same channel.
type freepiTokenQueue struct {
	mu      sync.Mutex
	slots   map[string]chan struct{}
	inUse   map[string]int
	waitMax time.Duration
}

func newFreepiTokenQueue(waitMax time.Duration) *freepiTokenQueue {
	return &freepiTokenQueue{
		slots:   make(map[string]chan struct{}),
		inUse:   make(map[string]int),
		waitMax: waitMax,
	}
}

func (q *freepiTokenQueue) slot(token string) chan struct{} {
	q.mu.Lock()
	defer q.mu.Unlock()
	if s, ok := q.slots[token]; ok {
		return s
	}
	s := make(chan struct{}, 1)
	s <- struct{}{}
	q.slots[token] = s
	return s
}

// Acquire takes the per-token slot. The returned function releases it exactly
// once; callers must defer it on every path (success, error, cancel, panic).
func (q *freepiTokenQueue) Acquire(ctx context.Context, token string) (func(), error) {
	s := q.slot(token)
	timer := time.NewTimer(q.waitMax)
	defer timer.Stop()
	select {
	case <-s:
		q.mu.Lock()
		q.inUse[token]++
		q.mu.Unlock()
		var once sync.Once
		return func() {
			once.Do(func() {
				s <- struct{}{}
				q.mu.Lock()
				q.inUse[token]--
				q.mu.Unlock()
			})
		}, nil
	case <-timer.C:
		return nil, ErrFreepiQueueTimeout
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// sweep drops slots for tokens no longer in use. Callers supply the set of
// live token keys so a token that never returns cannot pin a channel forever.
func (q *freepiTokenQueue) sweep(live map[string]bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for token := range q.slots {
		if q.inUse[token] > 0 || live[token] {
			continue
		}
		// A buffered permit means nobody holds the slot. Drop the entry only
		// then: a future Acquire creates a fresh channel, and no in-flight
		// request can be split across two channels.
		select {
		case <-q.slots[token]:
			delete(q.slots, token)
			delete(q.inUse, token)
		default:
			// Slot is held by a waiter that has not yet incremented inUse;
			// leave it alone.
		}
	}
}
