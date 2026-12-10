package storagetest

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

func people(t *testing.T, s storage.Store) {
	create(t, s, "f", "g")
	must(t, s.CreateFirstOwner(ctx, account("ada", "")))
	link := func(token, purpose, email string) storage.Link {
		return storage.Link{TokenHash: []byte(token), Purpose: purpose, Email: email, Name: "Eve", Role: storage.RoleMember,
			Access:    []storage.FormAccess{{FormID: "f", Role: storage.FormEditor}, {FormID: "gone", Role: storage.FormViewer}},
			CreatedBy: "ada", ExpiresAt: start.Add(time.Hour)}
	}
	want(t, "invite a taken address", s.CreateLink(ctx, link("x", storage.LinkInvite, "ada@example.org")), storage.ErrExists)
	must(t, s.CreateLink(ctx, link("old", storage.LinkInvite, "eve@example.org")), s.CreateLink(ctx, link("new", storage.LinkInvite, "eve@example.org")))
	_, err := s.Link(ctx, []byte("old"), start)
	want(t, "replaced link", err, storage.ErrNotFound)
	_, err = s.Link(ctx, []byte("new"), start.Add(time.Hour))
	want(t, "expired link", err, storage.ErrNotFound)
	if list, err := s.Links(ctx, start); err != nil || len(list) != 1 || list[0].Email != "eve@example.org" {
		t.Fatalf("links = %+v, %v", list, err)
	}

	// The caller cannot choose a role of their own.
	invited := storage.Account{ID: "eve", Email: "boss@example.org", Role: storage.RoleAdmin, PasswordHash: "h", CreatedAt: start}
	want(t, "wrong purpose", s.AcceptReset(ctx, []byte("new"), "h", start), storage.ErrNotFound)
	must(t, s.AcceptInvitation(ctx, []byte("new"), invited, start))
	want(t, "used twice", s.AcceptInvitation(ctx, []byte("new"), invited, start), storage.ErrNotFound)
	list, err := s.People(ctx)
	if err != nil || len(list) != 2 {
		t.Fatalf("people = %+v, %v", list, err)
	}
	eve := list[1]
	if eve.ID != "eve" || eve.Email != "eve@example.org" || eve.Role != storage.RoleMember ||
		!slices.Equal(eve.Access, []storage.FormAccess{{FormID: "f", Role: storage.FormEditor}}) {
		t.Errorf("eve = %+v", eve)
	}

	// Another role on the forms of a member is no new role: the sessions stay.
	must(t, s.CreateSession(ctx, session("e", "eve")),
		s.SetAccess(ctx, "eve", storage.RoleMember, []storage.FormAccess{{FormID: "g", Role: storage.FormViewer}}))
	if count(t, s, "eve") != 1 {
		t.Error("same role, but signed out")
	}
	if list, _ := s.People(ctx); !slices.Equal(list[1].Access, []storage.FormAccess{{FormID: "g", Role: storage.FormViewer}}) {
		t.Errorf("access after a change: %+v", list[1].Access)
	}
	// An admin sees every form, what was given before is dropped.
	must(t, s.SetAccess(ctx, "eve", storage.RoleAdmin, []storage.FormAccess{{FormID: "f", Role: storage.FormEditor}}))
	if count(t, s, "eve") != 0 {
		t.Error("a new role kept the sessions")
	}
	if list, _ := s.People(ctx); list[1].Role != storage.RoleAdmin || len(list[1].Access) != 0 {
		t.Errorf("an admin: %+v", list[1])
	}
	must(t, s.SetAccess(ctx, "eve", storage.RoleMember, []storage.FormAccess{{FormID: "f", Role: storage.FormViewer}, {FormID: "g", Role: storage.FormEditor}}))

	// Nobody touches the owner, and nobody becomes owner this way.
	must(t, s.CreateSession(ctx, session("a", "ada")))
	want(t, "demote the owner", s.SetAccess(ctx, "ada", storage.RoleMember, nil), storage.ErrOwner)
	want(t, "make an owner", s.SetAccess(ctx, "eve", storage.RoleOwner, nil), storage.ErrOwner)
	if count(t, s, "ada") != 1 {
		t.Error("a refused change signed out")
	}
	want(t, "unknown", s.SetAccess(ctx, "none", storage.RoleMember, nil), storage.ErrNotFound)
	want(t, "delete the owner", s.DeleteAccount(ctx, "ada"), storage.ErrOwner)
	owner := link("o", storage.LinkInvite, "owner@example.org")
	owner.Role = storage.RoleOwner
	must(t, s.CreateLink(ctx, owner))
	want(t, "invited as owner", s.AcceptInvitation(ctx, []byte("o"), storage.Account{ID: "mallory", PasswordHash: "h", CreatedAt: start}, start), storage.ErrOwner)
	must(t, s.DeleteLink(ctx, []byte("o")))

	reset := link("r", storage.LinkReset, "eve@example.org")
	reset.AccountID = "eve"
	must(t, s.CreateLink(ctx, reset), s.CreateSession(ctx, session("e2", "eve")), s.AcceptReset(ctx, []byte("r"), "changed", start))
	if a, err := s.Account(ctx, "eve"); err != nil || a.PasswordHash != "changed" || count(t, s, "eve") != 0 {
		t.Errorf("after reset: %+v, %v", a, err)
	}
	must(t, s.CreateLink(ctx, reset), s.Disable(ctx, "eve", start))
	want(t, "reset of a disabled account", s.AcceptReset(ctx, []byte("r"), "h", start), storage.ErrNotFound)

	must(t, s.DeleteAccount(ctx, "eve"))
	want(t, "deleted", s.DeleteAccount(ctx, "eve"), storage.ErrNotFound)
	if list, err := s.Links(ctx, start); err != nil || len(list) != 0 {
		t.Errorf("links of a deleted account: %+v, %v", list, err)
	}
}

// A link dies when what the account is, or what protects it, changes (ADR 0018).
func staleLinks(t *testing.T, s storage.Store) {
	create(t, s, "f")
	must(t, s.CreateFirstOwner(ctx, account("ada", "")), s.CreateAccount(ctx, account("ben", storage.RoleAdmin)),
		s.CreateAccount(ctx, account("di", storage.RoleAdmin)))
	n := 0
	// reset makes a link for the password of target, invite one that creator hands out.
	add := func(purpose, target, creator string) []byte {
		t.Helper()
		n++
		l := storage.Link{TokenHash: []byte{byte(n)}, Purpose: purpose, Email: fmt.Sprintf("new%d@example.org", n), Name: "N",
			Role: storage.RoleMember, CreatedBy: creator, ExpiresAt: start.Add(time.Hour)}
		if purpose == storage.LinkReset {
			l.AccountID, l.Email = target, target+"@example.org"
		}
		must(t, s.CreateLink(ctx, l))
		return l.TokenHash
	}
	live := func(hash []byte) bool {
		t.Helper()
		_, err := s.Link(ctx, hash, start)
		if err != nil && !errors.Is(err, storage.ErrNotFound) {
			t.Fatal(err)
		}
		return err == nil
	}
	expect := func(what string, alive bool, hashes ...[]byte) {
		t.Helper()
		for i, h := range hashes {
			if live(h) != alive {
				t.Errorf("%s: link %d alive = %v, want %v", what, i, !alive, alive)
			}
		}
	}
	member := func(id string) {
		t.Helper()
		must(t, s.CreateAccount(ctx, account(id, storage.RoleMember)))
	}

	other := add(storage.LinkInvite, "", "di") // of someone nothing happens to

	member("eve")
	r, i := add(storage.LinkReset, "eve", "ben"), add(storage.LinkInvite, "", "eve")
	must(t, s.SetAccess(ctx, "eve", storage.RoleMember, nil))
	expect("same role", true, r, i)
	must(t, s.SetAccess(ctx, "eve", storage.RoleAdmin, nil))
	expect("new role", false, r, i)

	r, i = add(storage.LinkReset, "eve", "ada"), add(storage.LinkInvite, "", "eve")
	must(t, s.SetRole(ctx, "eve", storage.RoleMember))
	expect("SetRole", false, r, i)

	r, i = add(storage.LinkReset, "eve", "ben"), add(storage.LinkInvite, "", "eve")
	must(t, s.Disable(ctx, "eve", start), s.Enable(ctx, "eve"))
	expect("disabled", false, r, i)

	r, i = add(storage.LinkReset, "eve", "ben"), add(storage.LinkInvite, "", "eve")
	must(t, s.SetPassword(ctx, "eve", "new", nil))
	expect("new password", false, r)
	expect("new password, invitation", true, i)

	// The server command makes a link for the account itself. It stays, so that the
	// order of the two commands does not matter.
	r = add(storage.LinkReset, "eve", "eve")
	i = add(storage.LinkInvite, "", "eve")
	must(t, s.RemoveSecondFactor(ctx, "eve"))
	expect("second factor removed, own link", true, r)
	expect("second factor removed", false, i)
	r = add(storage.LinkReset, "eve", "ben")
	must(t, s.RemoveSecondFactor(ctx, "eve"))
	expect("second factor removed, link of an admin", false, r)

	must(t, s.AddKey(ctx, storage.Key{ID: []byte("1"), AccountID: "eve", Name: "k", Data: []byte("{}"), CreatedAt: start}, false),
		s.AddKey(ctx, storage.Key{ID: []byte("2"), AccountID: "eve", Name: "k", Data: []byte("{}"), CreatedAt: start}, false))
	r = add(storage.LinkReset, "eve", "ben")
	must(t, s.DeleteKey(ctx, "eve", []byte("1"), false))
	expect("one key of two gone", true, r)
	must(t, s.DeleteKey(ctx, "eve", []byte("2"), false))
	expect("last key gone", false, r)

	r, i = add(storage.LinkReset, "ben", "ada"), add(storage.LinkInvite, "", "ada")
	i2 := add(storage.LinkInvite, "", "ben")
	must(t, s.HandOver(ctx, "ada", "ben", nil))
	expect("handed over", false, r, i, i2)

	r, i = add(storage.LinkReset, "ada", "ben"), add(storage.LinkInvite, "", "ben")
	own := add(storage.LinkReset, "eve", "eve")
	must(t, s.MakeOwner(ctx, "eve"))
	expect("owner named", false, r, i)
	expect("owner named, own link", true, own)

	expect("someone else", true, other)
}
