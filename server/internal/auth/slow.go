package auth

import (
	"context"
	"crypto/sha256"
	"sync"
	"time"
)

// Wrong passwords for one address make the next attempt wait. The account is
// never locked, or strangers could lock out an admin (ADR 0015).
const (
	freeFailures = 3
	maxDelay     = 5 * time.Second
	forgetAfter  = 15 * time.Minute
	maxTracked   = 10_000
)

type failures struct {
	mu   sync.Mutex
	seen map[[32]byte]failure
}

type failure struct {
	count int
	last  time.Time
}

// reserve counts an attempt at the moment it starts and says how long it has to wait for the ones
// before it. Counting only after the password was checked would let a burst of attempts that start
// together all see no failure yet. A right password ends the counting with clear.
func (f *failures) reserve(email string, now time.Time) time.Duration {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.seen == nil {
		f.seen = map[[32]byte]failure{}
	}
	key := sha256.Sum256([]byte(email))
	x, known := f.seen[key]
	if !known && len(f.seen) >= maxTracked {
		for k, v := range f.seen {
			if now.Sub(v.last) >= forgetAfter {
				delete(f.seen, k)
			}
		}
		if len(f.seen) >= maxTracked {
			return 0 // the limit per client still applies
		}
	}
	if now.Sub(x.last) >= forgetAfter {
		x.count = 0
	}
	f.seen[key] = failure{count: x.count + 1, last: now}
	if x.count < freeFailures {
		return 0
	}
	return min(500*time.Millisecond<<min(x.count-freeFailures, 8), maxDelay)
}

func (f *failures) clear(email string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.seen, sha256.Sum256([]byte(email)))
}

// Sleep is the Wait of a running server.
func Sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
