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

func firstOwner(t *testing.T, s storage.Store) {
	var wg sync.WaitGroup
	results := make(chan error, 8)
	for _, id := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		wg.Go(func() { results <- s.CreateFirstOwner(ctx, account(id, "")) })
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
	if has, err := s.HasOwner(ctx); err != nil || has {
		t.Fatalf("empty database has an owner: %v, %v", has, err)
	}
	a := account("ada", storage.RoleOwner)
	must(t, s.CreateFirstOwner(ctx, a))
	if has, err := s.HasOwner(ctx); err != nil || !has {
		t.Fatalf("no owner after setup: %v, %v", has, err)
	}
	if got, err := s.AccountByEmail(ctx, a.Email); err != nil || !reflect.DeepEqual(got, a) {
		t.Fatalf("account = %+v, %v", got, err)
	}
	again := account("other", storage.RoleMember)
	again.Email = a.Email
	want(t, "taken email", s.CreateAccount(ctx, again), storage.ErrExists)
	if err := s.CreateAccount(ctx, account("x", "root")); err == nil {
		t.Error("accepted an unknown role")
	}
	if err := s.CreateAccount(ctx, account("y", "editor")); err == nil {
		t.Error("accepted a role of the old model")
	}
	_, err := s.Account(ctx, "none")
	want(t, "Account", err, storage.ErrNotFound)
	want(t, "SetRole", s.SetRole(ctx, "none", storage.RoleMember), storage.ErrNotFound)
	want(t, "Disable", s.Disable(ctx, "none", start), storage.ErrNotFound)
	want(t, "Enable", s.Enable(ctx, "none"), storage.ErrNotFound)
	want(t, "SetPassword", s.SetPassword(ctx, "none", "h", nil), storage.ErrNotFound)

	// There is one owner, and nobody changes, disables or deletes them.
	if err := s.CreateAccount(ctx, account("second", storage.RoleOwner)); err == nil {
		t.Error("a second owner was accepted")
	}
	want(t, "demote the owner", s.SetRole(ctx, "ada", storage.RoleAdmin), storage.ErrOwner)
	want(t, "disable the owner", s.Disable(ctx, "ada", start), storage.ErrOwner)
	must(t, s.CreateAccount(ctx, account("ben", storage.RoleAdmin)))
	want(t, "make an admin the owner", s.SetRole(ctx, "ben", storage.RoleOwner), storage.ErrOwner)
	must(t, s.SetRole(ctx, "ben", storage.RoleMember), s.Disable(ctx, "ben", start), s.Enable(ctx, "ben"))
	if got, err := s.Account(ctx, "ada"); err != nil || got.Role != storage.RoleOwner || !got.DisabledAt.IsZero() {
		t.Errorf("owner = %+v, %v", got, err)
	}
}

func handOver(t *testing.T, s storage.Store) {
	create(t, s, "f")
	must(t, s.CreateFirstOwner(ctx, account("ada", "")), s.CreateAccount(ctx, account("ben", storage.RoleAdmin)),
		s.CreateAccount(ctx, account("cy", storage.RoleMember)), s.CreateAccount(ctx, account("di", storage.RoleAdmin)))
	for _, id := range []string{"ada", "ben", "cy"} {
		must(t, s.CreateSession(ctx, session(id+"1", id)), s.CreateSession(ctx, session(id+"2", id)))
	}

	// Only the owner hands over, and only to an active admin.
	want(t, "an admin hands over", s.HandOver(ctx, "ben", "di", nil), storage.ErrHandOver)
	want(t, "to a member", s.HandOver(ctx, "ada", "cy", nil), storage.ErrHandOver)
	want(t, "to nobody", s.HandOver(ctx, "ada", "none", nil), storage.ErrHandOver)
	want(t, "to oneself", s.HandOver(ctx, "ada", "ada", nil), storage.ErrHandOver)
	must(t, s.Disable(ctx, "di", start))
	want(t, "to a disabled admin", s.HandOver(ctx, "ada", "di", nil), storage.ErrHandOver)
	if got, _ := s.Account(ctx, "ada"); got.Role != storage.RoleOwner || count(t, s, "ada") != 2 {
		t.Fatalf("a refused hand-over changed something: %+v", got)
	}

	must(t, s.HandOver(ctx, "ada", "ben", []byte("ada1")))
	for id, role := range map[string]string{"ada": storage.RoleAdmin, "ben": storage.RoleOwner, "cy": storage.RoleMember} {
		if got, err := s.Account(ctx, id); err != nil || got.Role != role {
			t.Errorf("%s = %+v, %v, want %s", id, got, err, role)
		}
	}
	// A new role ends the sessions, the old owner keeps the one they handed over from.
	if count(t, s, "ada") != 1 || count(t, s, "ben") != 0 || count(t, s, "cy") != 2 {
		t.Errorf("sessions: ada %d, ben %d, cy %d", count(t, s, "ada"), count(t, s, "ben"), count(t, s, "cy"))
	}
	want(t, "the one who handed over is no owner now", s.HandOver(ctx, "ada", "ben", nil), storage.ErrHandOver)

	// The server command names an owner without asking, for the case an account is lost.
	must(t, s.CreateSession(ctx, session("ben3", "ben")), s.GrantForm(ctx, "cy", "f", storage.FormViewer))
	must(t, s.MakeOwner(ctx, "cy"))
	if role, err := s.FormRole(ctx, "cy", "f"); err != nil || role != "" {
		t.Errorf("an owner keeps what was given to them as a member: %q, %v", role, err)
	}
	for id, role := range map[string]string{"ada": storage.RoleAdmin, "ben": storage.RoleAdmin, "cy": storage.RoleOwner} {
		if got, err := s.Account(ctx, id); err != nil || got.Role != role {
			t.Errorf("after MakeOwner %s = %+v, %v, want %s", id, got, err, role)
		}
	}
	if count(t, s, "cy") != 0 || count(t, s, "ben") != 0 {
		t.Error("a new role kept the sessions")
	}
	must(t, s.MakeOwner(ctx, "cy"))
	want(t, "MakeOwner of nobody", s.MakeOwner(ctx, "none"), storage.ErrNotFound)
	want(t, "MakeOwner of a disabled account", s.MakeOwner(ctx, "di"), storage.ErrHandOver)
	if got, _ := s.Account(ctx, "cy"); got.Role != storage.RoleOwner {
		t.Errorf("a refused MakeOwner took the ownership away: %+v", got)
	}
}

func sessions(t *testing.T, s storage.Store) {
	must(t, s.CreateFirstOwner(ctx, account("ada", "")), s.CreateAccount(ctx, account("eve", storage.RoleMember)))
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

	// Proving who one is again renews the time of that one session, and nothing else.
	must(t, s.ConfirmSession(ctx, []byte("e3"), start.Add(5*time.Minute)))
	for token, verified := range map[string]time.Time{"e1": start, "e2": start, "e3": start.Add(5 * time.Minute)} {
		if x, _, err := s.Session(ctx, []byte(token)); err != nil || !x.VerifiedAt.Equal(verified) {
			t.Errorf("verified at of %s: %v, %v, want %v", token, x.VerifiedAt, err, verified)
		}
	}
	want(t, "confirm an unknown session", s.ConfirmSession(ctx, []byte("none"), start), storage.ErrNotFound)
	partial := session("p", "eve")
	partial.Stage = storage.StagePassword
	must(t, s.CreateSession(ctx, partial))
	want(t, "confirm a session after the password alone", s.ConfirmSession(ctx, []byte("p"), start.Add(time.Hour)), storage.ErrNotFound)
	must(t, s.DeleteSession(ctx, "eve", []byte("p")))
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
