package storagetest

import (
	"errors"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

var start = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

func account(id, role string) storage.Account {
	return storage.Account{ID: id, Email: id + "@example.org", Name: id, PasswordHash: "h", Role: role, CreatedAt: start}
}

func session(token, accountID string) storage.Session {
	return storage.Session{TokenHash: []byte(token), AccountID: accountID, Stage: storage.StageFull, Device: "Safari, macOS",
		CreatedAt: start, LastSeenAt: start, VerifiedAt: start, ExpiresAt: start.Add(time.Hour)}
}

func must(t *testing.T, errs ...error) {
	t.Helper()
	if err := errors.Join(errs...); err != nil {
		t.Fatal(err)
	}
}

func want(t *testing.T, what string, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Errorf("%s: err = %v, want %v", what, err, target)
	}
}

func count(t *testing.T, s storage.Store, accountID string) int {
	t.Helper()
	list, err := s.Sessions(ctx, accountID)
	must(t, err)
	return len(list)
}

func firstAdmin(t *testing.T, s storage.Store) {
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		wg.Go(func() { results <- s.CreateFirstAdmin(ctx, account(id, "")) })
	}
	wg.Wait()
	close(results)
	won := 0
	for err := range results {
		if err == nil {
			won++
		} else {
			want(t, "second setup", err, storage.ErrExists)
		}
	}
	if won != 1 {
		t.Fatalf("%d setups succeeded", won)
	}
}

func accounts(t *testing.T, s storage.Store) {
	if has, err := s.HasAdmin(ctx); err != nil || has {
		t.Fatalf("empty database has an admin: %v, %v", has, err)
	}
	a := account("ada", storage.RoleAdmin)
	must(t, s.CreateFirstAdmin(ctx, a))
	if has, err := s.HasAdmin(ctx); err != nil || !has {
		t.Fatalf("no admin after setup: %v, %v", has, err)
	}
	if got, err := s.AccountByEmail(ctx, a.Email); err != nil || !reflect.DeepEqual(got, a) {
		t.Fatalf("account = %+v, %v", got, err)
	}
	again := account("other", storage.RoleViewer)
	again.Email = a.Email
	want(t, "taken email", s.CreateAccount(ctx, again), storage.ErrExists)
	if err := s.CreateAccount(ctx, account("x", "root")); err == nil {
		t.Error("accepted an unknown role")
	}
	_, err := s.Account(ctx, "none")
	want(t, "Account", err, storage.ErrNotFound)
	want(t, "SetRole", s.SetRole(ctx, "none", storage.RoleViewer), storage.ErrNotFound)
	want(t, "Disable", s.Disable(ctx, "none", start), storage.ErrNotFound)
	want(t, "Enable", s.Enable(ctx, "none"), storage.ErrNotFound)
	want(t, "SetPassword", s.SetPassword(ctx, "none", "h", nil), storage.ErrNotFound)

	want(t, "demote the last admin", s.SetRole(ctx, "ada", storage.RoleEditor), storage.ErrLastAdmin)
	want(t, "disable the last admin", s.Disable(ctx, "ada", start), storage.ErrLastAdmin)
	must(t, s.CreateAccount(ctx, account("ben", storage.RoleAdmin)), s.Disable(ctx, "ben", start))
	// A disabled admin does not count.
	want(t, "only a disabled other admin", s.SetRole(ctx, "ada", storage.RoleEditor), storage.ErrLastAdmin)
	must(t, s.Enable(ctx, "ben"), s.SetRole(ctx, "ada", storage.RoleEditor))
	if got, err := s.Account(ctx, "ada"); err != nil || got.Role != storage.RoleEditor || !got.DisabledAt.IsZero() {
		t.Errorf("account = %+v, %v", got, err)
	}
}

func sessions(t *testing.T, s storage.Store) {
	must(t, s.CreateFirstAdmin(ctx, account("ada", "")), s.CreateAccount(ctx, account("eve", storage.RoleViewer)))
	want(t, "session without account", s.CreateSession(ctx, session("x", "none")), storage.ErrNotFound)
	for _, token := range []string{"e1", "e2", "e3"} {
		must(t, s.CreateSession(ctx, session(token, "eve")))
	}
	must(t, s.CreateSession(ctx, session("a1", "ada")))

	got, owner, err := s.Session(ctx, []byte("e1"))
	if err != nil || !reflect.DeepEqual(got, session("e1", "eve")) || owner.ID != "eve" {
		t.Fatalf("session = %+v, %+v, %v", got, owner, err)
	}
	must(t, s.TouchSession(ctx, []byte("e2"), start.Add(time.Minute)))
	if list, err := s.Sessions(ctx, "eve"); err != nil || string(list[0].TokenHash) != "e2" {
		t.Errorf("last used is not first: %+v, %v", list, err)
	}

	want(t, "end the session of someone else", s.DeleteSession(ctx, "eve", []byte("a1")), storage.ErrNotFound)
	must(t, s.DeleteSession(ctx, "eve", []byte("e3")), s.SetPassword(ctx, "eve", "new", []byte("e1")))
	if n := count(t, s, "eve"); n != 1 {
		t.Errorf("after a new password: %d sessions, want the kept one", n)
	}
	must(t, s.SetPassword(ctx, "eve", "newer", nil))
	if n := count(t, s, "eve"); n != 0 || count(t, s, "ada") != 1 {
		t.Errorf("after a reset: %d sessions of eve", n)
	}

	must(t, s.CreateSession(ctx, session("e4", "eve")), s.CreateSession(ctx, session("e5", "eve")),
		s.DeleteSessions(ctx, "eve", []byte("e4")))
	if n := count(t, s, "eve"); n != 1 {
		t.Errorf("sign out elsewhere: %d left", n)
	}
	must(t, s.Disable(ctx, "eve", start))
	if n := count(t, s, "eve"); n != 0 {
		t.Errorf("disabled with %d sessions", n)
	}
	want(t, "session of a disabled account", s.CreateSession(ctx, session("e6", "eve")), storage.ErrNotFound)

	idle := session("a2", "ada")
	idle.LastSeenAt, idle.ExpiresAt = start.Add(-48*time.Hour), start.Add(time.Hour)
	expired := session("a3", "ada")
	expired.ExpiresAt = start
	must(t, s.CreateSession(ctx, idle), s.CreateSession(ctx, expired), s.PurgeSessions(ctx, start, start.Add(-24*time.Hour)))
	if list, err := s.Sessions(ctx, "ada"); err != nil || len(list) != 1 || string(list[0].TokenHash) != "a1" {
		t.Errorf("after purging: %+v, %v", list, err)
	}
}
