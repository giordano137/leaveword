package storagetest

import (
	"slices"
	"testing"
	"time"

	"github.com/giordano137/quietform/server/internal/design"
	"github.com/giordano137/quietform/server/internal/storage"
)

func managingForms(t *testing.T, s storage.Store) {
	create(t, s, "b", "a")
	must(t, s.CreateFirstAdmin(ctx, account("ada", "")), s.CreateAccount(ctx, account("eve", storage.RoleViewer)))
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
	must(t, s.GrantForm(ctx, "eve", "b"), s.GrantForm(ctx, "eve", "b"))
	if list, err := s.Overview(ctx, "eve"); err != nil || len(list) != 1 || list[0].ID != "b" {
		t.Errorf("with access: %+v, %v", list, err)
	}
	if has, err := s.HasForm(ctx, "eve", "a"); err != nil || has {
		t.Errorf("has a: %v, %v", has, err)
	}

	origins := []string{"https://new.example"}
	must(t, s.UpdateForm(ctx, "a", "Z", origins, true, 6, 0))
	want(t, "stale version", s.UpdateForm(ctx, "a", "other", origins, false, 0, 0), storage.ErrChanged)
	want(t, "unknown form", s.UpdateForm(ctx, "none", "x", origins, false, 0, 0), storage.ErrNotFound)
	f, err := s.Form(ctx, "a")
	if err != nil || f.Name != "Z" || !slices.Equal(f.Origins, origins) || f.RetentionMonths != 6 || !f.PageEnabled || f.Version != 1 {
		t.Errorf("form = %+v, %v", f, err)
	}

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
	if has, _ := s.HasForm(ctx, "eve", "b"); has {
		t.Error("access to a deleted form remains")
	}
}
