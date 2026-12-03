package ratelimit

import (
	"net/netip"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var ip = netip.MustParseAddr

func newTest(max int) (*Limiter, *time.Time) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	l := New(max, time.Hour)
	l.now = func() time.Time { return now }
	return l, &now
}

func TestWindow(t *testing.T) {
	l, now := newTest(2)
	a := ip("192.0.2.1")
	if !l.Allow(a) || !l.Allow(a) {
		t.Fatal("refused within the limit")
	}
	*now = now.Add(time.Hour - time.Second)
	if l.Allow(a) {
		t.Fatal("allowed over the limit")
	}
	if !l.Allow(ip("192.0.2.2")) {
		t.Fatal("another client is affected")
	}
	*now = now.Add(time.Second)
	if !l.Allow(a) {
		t.Fatal("still refused after the window")
	}
}

func TestGrouping(t *testing.T) {
	tests := []struct {
		first, second string
		shared        bool
	}{
		{"2001:db8:1:2::1", "2001:db8:1:2:ffff::9", true},
		{"2001:db8:1:2::1", "2001:db8:1:3::1", false},
		{"192.0.2.1", "::ffff:192.0.2.1", true},
		{"::ffff:192.0.2.1", "::ffff:192.0.2.2", false},
		{"fe80::1%en0", "fe80::2%en1", true},
	}
	for _, tt := range tests {
		l, _ := newTest(1)
		l.Allow(ip(tt.first))
		if got := !l.Allow(ip(tt.second)); got != tt.shared {
			t.Errorf("%s and %s: shared = %v, want %v", tt.first, tt.second, got, tt.shared)
		}
	}
}

func TestExpiredClientsAreForgotten(t *testing.T) {
	l, now := newTest(1)
	l.limit = 1
	l.Allow(ip("192.0.2.1"))
	if l.Allow(ip("192.0.2.2")) {
		t.Fatal("the table grew beyond its bound")
	}
	*now = now.Add(time.Hour)
	if !l.Allow(ip("192.0.2.2")) || len(l.clients) != 1 {
		t.Fatalf("expired client kept, %d entries", len(l.clients))
	}
}

func TestInvalidAddress(t *testing.T) {
	l, _ := newTest(1)
	if l.Allow(netip.Addr{}) {
		t.Fatal("allowed a request without an address")
	}
}

func TestConcurrent(t *testing.T) {
	l, _ := newTest(50)
	var allowed atomic.Int32
	var wg sync.WaitGroup
	for range 200 {
		wg.Go(func() {
			if l.Allow(ip("192.0.2.1")) {
				allowed.Add(1)
			}
		})
	}
	wg.Wait()
	if allowed.Load() != 50 {
		t.Fatalf("allowed %d of 50", allowed.Load())
	}
}
