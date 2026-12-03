// Package ratelimit counts requests per client address, in memory only.
// Nothing here is written to disk or logged (ADR 0002).
package ratelimit

import (
	"net/netip"
	"sync"
	"time"
)

// maxKeys bounds the memory an attacker with many addresses can use.
const maxKeys = 100_000

// Limiter allows a number of requests per client and window.
type Limiter struct {
	max    int
	window time.Duration
	now    func() time.Time
	limit  int // highest number of clients tracked at once

	mu        sync.Mutex
	clients   map[netip.Prefix]counter
	nextSweep time.Time
}

type counter struct {
	count   int
	expires time.Time
}

// New returns a limiter. max and window must be positive.
func New(max int, window time.Duration) *Limiter {
	return &Limiter{max: max, window: window, now: time.Now, limit: maxKeys,
		clients: map[netip.Prefix]counter{}}
}

// Allow counts a request from addr and reports whether it is within the limit.
// An invalid address is refused. So is a new client while the table is full.
func (l *Limiter) Allow(addr netip.Addr) bool {
	key, ok := clientKey(addr)
	if !ok {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	if !now.Before(l.nextSweep) {
		for k, c := range l.clients {
			if !now.Before(c.expires) {
				delete(l.clients, k)
			}
		}
		l.nextSweep = now.Add(min(l.window, time.Minute))
	}

	c, known := l.clients[key]
	if !known || !now.Before(c.expires) {
		if !known && len(l.clients) >= l.limit {
			return false
		}
		c = counter{expires: now.Add(l.window)}
	}
	if c.count >= l.max {
		return false
	}
	c.count++
	l.clients[key] = c
	return true
}

// clientKey groups IPv6 addresses by /64, because one connection usually has a
// whole block of them. IPv4 addresses count one by one.
func clientKey(addr netip.Addr) (netip.Prefix, bool) {
	if !addr.IsValid() {
		return netip.Prefix{}, false
	}
	addr = addr.Unmap().WithZone("")
	bits := 64
	if addr.Is4() {
		bits = 32
	}
	p, err := addr.Prefix(bits)
	return p, err == nil
}
