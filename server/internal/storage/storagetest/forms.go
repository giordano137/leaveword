package storagetest

import (
	"slices"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/storage"
)

func managingForms(t *testing.T, s storage.Store) {
	create(t, s, "b", "a")
	must(t, s.CreateFirstOwner(ctx, account("ada", "")), s.CreateAccount(ctx, account("eve", storage.RoleMember)))
	add(t, s, "a", "older", start.Add(-time.Hour), false)
	add(t, s, "a", "newest", start, false)
	add(t, s, "a", "spam", start, true)

	list, err := s.Overview(ctx, "")
	if err != nil || len(list) != 2 || list[0].ID != "a" || list[0].Open != 2 || list[0].Latest != "newest" ||
		!list[0].LatestAt.Equal(start) || list[1].Open != 0 || !list[1].LatestAt.IsZero() {
		t.Fatalf("overview = %+v, %v", list, err)
	}
	if list, err := s.Overview(ctx, "eve"); err != nil || len(list) != 0 {
		t.Errorf("without access: %+v, %v", list, err)
	}
	must(t, s.GrantForm(ctx, "eve", "b", storage.FormViewer), s.GrantForm(ctx, "eve", "b", storage.FormViewer))
	if list, err := s.Overview(ctx, "eve"); err != nil || len(list) != 1 || list[0].ID != "b" || list[0].Role != storage.FormViewer {
		t.Errorf("with access: %+v, %v", list, err)
	}
	// The role on a form can change.
	must(t, s.GrantForm(ctx, "eve", "b", storage.FormEditor))
	if role, err := s.FormRole(ctx, "eve", "b"); err != nil || role != storage.FormEditor {
		t.Errorf("role on b after a change: %q, %v", role, err)
	}
	if role, err := s.FormRole(ctx, "eve", "a"); err != nil || role != "" {
		t.Errorf("role on a: %q, %v", role, err)
	}
	// Everyone sees every form when asked for all, with no role on it.
	if list, err := s.Overview(ctx, ""); err != nil || len(list) != 2 || list[0].Role != "" || list[1].Role != "" {
		t.Errorf("all forms: %+v, %v", list, err)
	}
	if err := s.GrantForm(ctx, "eve", "a", "root"); err == nil {
		t.Error("accepted a role on a form that does not exist")
	}

	change := storage.Form{ID: "a", Name: "Z", Origins: []string{"https://new.example"}, PageEnabled: true, Slug: "hello",
		ImprintURL: "https://new.example/i", PrivacyURL: "https://new.example/p", RetentionMonths: 6}
	must(t, s.UpdateForm(ctx, change))
	want(t, "stale version", s.UpdateForm(ctx, change), storage.ErrChanged)
	want(t, "unknown form", s.UpdateForm(ctx, storage.Form{ID: "none"}), storage.ErrNotFound)
	f, err := s.Form(ctx, "a")
	if err != nil || f.Name != "Z" || !slices.Equal(f.Origins, change.Origins) || f.RetentionMonths != 6 || !f.PageEnabled ||
		f.Slug != "hello" || f.ImprintURL != change.ImprintURL || f.PrivacyURL != change.PrivacyURL || f.Version != 1 {
		t.Errorf("form = %+v, %v", f, err)
	}
	if id, err := s.FormBySlug(ctx, "hello"); err != nil || id != "a" {
		t.Errorf("by slug: %q, %v", id, err)
	}
	for _, none := range []string{"", "other"} {
		_, err = s.FormBySlug(ctx, none)
		want(t, "slug "+none, err, storage.ErrNotFound)
	}
	twice := change
	twice.ID, twice.Version = "b", 0
	want(t, "taken slug", s.UpdateForm(ctx, twice), storage.ErrExists)
	add(t, s, "a", "ancient", start.AddDate(-1, 0, 0), false)
	for months, n := range map[int]int{0: 0, 6: 1, 24: 0} {
		if got, err := s.Expiring(ctx, "a", months, start); err != nil || got != n {
			t.Errorf("expiring after %d months: %d, %v", months, got, err)
		}
	}

	must(t, s.Publish(ctx, "b", design.Input{Logo: &design.Logo{Type: "image/png", Hash: "aa", Data: []byte("x")}}))
	must(t, s.DeleteForm(ctx, "b"))
	want(t, "deleted twice", s.DeleteForm(ctx, "b"), storage.ErrNotFound)
	_, err = s.Logo(ctx, "b", "aa")
	want(t, "logo of a deleted form", err, storage.ErrNotFound)
	if role, _ := s.FormRole(ctx, "eve", "b"); role != "" {
		t.Error("access to a deleted form remains")
	}
}
