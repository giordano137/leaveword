package auth

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
)

var ctx = context.Background()

const password = "correct horse battery"

func TestPasswordHash(t *testing.T) {
	hash, err := HashPassword(ctx, password)
	if err != nil || !strings.HasPrefix(hash, "$argon2id$v=19$m=19456,t=2,p=1$") {
		t.Fatalf("hash = %q, %v", hash, err)
	}
	if other, _ := HashPassword(ctx, password); other == hash {
		t.Error("two hashes of one password are equal")
	}
	for pw, want := range map[string]bool{password: true, password + " ": false, "": false} {
		if ok, err := VerifyPassword(ctx, hash, pw); err != nil || ok != want {
			t.Errorf("%q: %v, %v", pw, ok, err)
		}
	}
	for _, damaged := range []string{"", "plain", "$argon2id$v=19$m=19456,t=0,p=1$AAAA$AAAAAAAAAAAAAAAAAAAAAA",
		"$argon2id$v=19$m=4000000000,t=2,p=1$AAAA$AAAAAAAAAAAAAAAAAAAAAA", "$argon2id$v=19$m=19456,t=2,p=0$AAAA$AAAAAAAAAAAAAAAAAAAAAA"} {
		if ok, err := VerifyPassword(ctx, damaged, password); ok || err == nil {
			t.Errorf("accepted %q", damaged)
		}
	}
}

func TestPasswordLength(t *testing.T) {
	for _, c := range []struct {
		length       int
		secondFactor bool
		ok           bool
	}{{11, true, false}, {12, true, true}, {14, false, false}, {15, false, true}, {256, true, true}, {257, true, false}} {
		if err := CheckPassword(strings.Repeat("ä", c.length), c.secondFactor); (err == nil) != c.ok {
			t.Errorf("%d characters, second factor %v: %v", c.length, c.secondFactor, err)
		}
	}
}

func TestLifetimes(t *testing.T) {
	const day = 24 * time.Hour
	if l, err := ParseLifetimes("", ""); err != nil || l != (Lifetimes{7 * day, 30 * day}) {
		t.Errorf("default = %v, %v", l, err)
	}
	if l, err := ParseLifetimes("30", "1"); err != nil || l != (Lifetimes{day, day}) {
		t.Errorf("short total = %v, %v", l, err)
	}
	for _, bad := range []string{"0", "91", "-1", "7d"} {
		if _, err := ParseLifetimes(bad, ""); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestSignInAndSessions(t *testing.T) {
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	hash, _ := HashPassword(ctx, password)
	if err := store.CreateFirstOwner(ctx, storage.Account{ID: "ada", Email: "ada@example.org", PasswordHash: hash}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	a := &Service{Store: store, Lifetimes: Lifetimes{Idle: 48 * time.Hour, Max: 96 * time.Hour}, Now: func() time.Time { return now }}

	if got, err := a.Authenticate(ctx, " Ada@Example.org ", password); err != nil || got.ID != "ada" {
		t.Fatalf("authenticate: %+v, %v", got, err)
	}
	for _, c := range [][2]string{{"ada@example.org", "wrong"}, {"nobody@example.org", password}} {
		if _, err := a.Authenticate(ctx, c[0], c[1]); !errors.Is(err, ErrSignIn) {
			t.Errorf("%s: %v", c[0], err)
		}
	}

	start := func(stage string) string {
		token, err := a.Start(ctx, "ada", stage, "test")
		if err != nil {
			t.Fatal(err)
		}
		return token
	}
	good := func(token string) bool {
		_, _, err := a.Resume(ctx, token)
		if err != nil && !errors.Is(err, ErrSignIn) {
			t.Fatal(err)
		}
		return err == nil
	}

	// Repeated failures make the next attempt wait, also the right one.
	var waited []time.Duration
	a.Wait = func(_ context.Context, d time.Duration) error { waited = append(waited, d); return nil }
	for range 6 {
		a.Authenticate(ctx, "eve@example.org", "wrong")
	}
	if len(waited) != 3 || waited[0] != 500*time.Millisecond || waited[2] != 2*time.Second {
		t.Errorf("waited %v", waited)
	}
	waited = nil
	if _, err := a.Authenticate(ctx, "ada@example.org", password); err != nil || len(waited) != 0 {
		t.Errorf("another address waited %v, %v", waited, err)
	}
	now = now.Add(forgetAfter)
	a.Authenticate(ctx, "eve@example.org", "wrong")
	if len(waited) != 0 {
		t.Errorf("not forgotten: %v", waited)
	}

	// The password stage is short, and completing it replaces the value.
	partial := start(storage.StagePassword)
	if s, _, _ := a.Resume(ctx, partial); s.Stage != storage.StagePassword || a.Fresh(s) {
		t.Errorf("password stage = %+v", s)
	}
	full, err := a.Complete(ctx, partial)
	if err != nil || full == partial || good(partial) || !good(full) {
		t.Fatalf("complete: %v", err)
	}
	if _, err := a.Complete(ctx, full); !errors.Is(err, ErrSignIn) {
		t.Errorf("completed a full session: %v", err)
	}
	abandoned := start(storage.StagePassword)
	now = now.Add(passwordStageFor)
	if good(abandoned) {
		t.Error("the password stage did not end")
	}
	if s, _, _ := a.Resume(ctx, full); !a.Fresh(s) {
		t.Error("not fresh five minutes after signing in")
	}
	now = now.Add(freshFor)
	if s, _, _ := a.Resume(ctx, full); a.Fresh(s) {
		t.Error("still fresh")
	}

	// Use keeps a session alive, but not beyond the total.
	for range 3 {
		now = now.Add(30 * time.Hour)
		if !good(full) {
			t.Fatal("a used session ended")
		}
	}
	now = now.Add(30 * time.Hour)
	if good(full) {
		t.Error("alive after the total lifetime")
	}
	unused := start(storage.StageFull)
	now = now.Add(48 * time.Hour)
	if good(unused) {
		t.Error("alive after being unused")
	}
	if good("") || good("made up") {
		t.Error("accepted an unknown value")
	}
}

// Attempts that start together are counted when they start, not when they have been checked. Else a burst of
// wrong passwords sees no failure yet, and none of them waits.
func TestSlowingCountsAttemptsThatAreStillRunning(t *testing.T) {
	store, err := sqlite.Open(ctx, filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	hash, _ := HashPassword(ctx, password)
	if err := store.CreateFirstOwner(ctx, storage.Account{ID: "ada", Email: "ada@example.org", PasswordHash: hash}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	a := &Service{Store: store, Lifetimes: Lifetimes{Idle: time.Hour, Max: time.Hour}, Now: func() time.Time { return now }}
	var mu sync.Mutex
	var waited []time.Duration
	a.Wait = func(_ context.Context, d time.Duration) error {
		mu.Lock()
		defer mu.Unlock()
		waited = append(waited, d)
		return nil
	}

	const burst = 12
	begin := make(chan struct{})
	var wg sync.WaitGroup
	for range burst {
		wg.Go(func() {
			<-begin
			a.Authenticate(ctx, "ada@example.org", "a wrong password")
		})
	}
	close(begin)
	wg.Wait()

	if want := burst - freeFailures; len(waited) != want {
		t.Errorf("%d of %d attempts had to wait, want %d", len(waited), burst, want)
	}
	// The right password still gets in, after the pause, and ends the slowing.
	if _, err := a.Authenticate(ctx, "ada@example.org", password); err != nil {
		t.Errorf("the right password: %v", err)
	}
	waited = nil
	if _, err := a.Authenticate(ctx, "ada@example.org", "a wrong password"); !errors.Is(err, ErrSignIn) || len(waited) != 0 {
		t.Errorf("after signing in the counting starts again: %v, waited %v", err, waited)
	}
}
