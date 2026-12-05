package storagetest

import (
	"slices"
	"testing"
	"time"

	"github.com/giordano137/quietform/server/internal/storage"
)

func people(t *testing.T, s storage.Store) {
	create(t, s, "f", "g")
	must(t, s.CreateFirstAdmin(ctx, account("ada", "")))
	link := func(token, purpose, email string) storage.Link {
		return storage.Link{TokenHash: []byte(token), Purpose: purpose, Email: email, Name: "Eve", Role: storage.RoleEditor,
			FormIDs: []string{"f", "gone"}, CreatedBy: "ada", ExpiresAt: start.Add(time.Hour)}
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
	if eve.ID != "eve" || eve.Email != "eve@example.org" || eve.Role != storage.RoleEditor || !slices.Equal(eve.FormIDs, []string{"f"}) {
		t.Errorf("eve = %+v", eve)
	}

	must(t, s.CreateSession(ctx, session("e", "eve")), s.SetAccess(ctx, "eve", storage.RoleEditor, []string{"g"}))
	if count(t, s, "eve") != 1 {
		t.Error("same role, but signed out")
	}
	must(t, s.SetAccess(ctx, "eve", storage.RoleViewer, []string{"f", "g"}))
	if count(t, s, "eve") != 0 {
		t.Error("a new role kept the sessions")
	}
	must(t, s.CreateSession(ctx, session("a", "ada")))
	want(t, "demote the last admin", s.SetAccess(ctx, "ada", storage.RoleViewer, nil), storage.ErrLastAdmin)
	if count(t, s, "ada") != 1 {
		t.Error("a refused change signed out")
	}
	want(t, "unknown", s.SetAccess(ctx, "none", storage.RoleViewer, nil), storage.ErrNotFound)
	want(t, "delete the last admin", s.DeleteAccount(ctx, "ada"), storage.ErrLastAdmin)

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
