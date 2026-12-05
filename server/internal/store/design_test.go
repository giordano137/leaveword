package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/giordano137/quietform/server/internal/design"
	"github.com/giordano137/quietform/server/internal/submission"
)

func TestPublishAndRetention(t *testing.T) {
	ctx := context.Background()
	s := open(t, filepath.Join(t.TempDir(), "q.db"))
	for _, id := range []string{"keeps", "expires"} {
		if err := s.CreateForm(ctx, Form{ID: id, Name: id, Origins: []string{"https://a.example"},
			Options: submission.Options{Intents: submission.BuiltinIntents, Roles: []string{"old"}}}); err != nil {
			t.Fatal(err)
		}
	}

	in := design.Input{Design: design.Design{Title: "Hi"}, Logo: &design.Logo{Type: "image/png", Hash: "aa", Data: []byte("x")}}
	if err := s.Publish(ctx, "keeps", in); err != nil {
		t.Fatal(err)
	}
	f, err := s.Form(ctx, "keeps")
	if err != nil || f.Design.Title != "Hi" || f.LogoHash != "aa" || f.Options.Roles[0] != "old" {
		t.Fatalf("form = %+v, err = %v", f, err)
	}
	if err := s.Publish(ctx, "keeps", design.Input{Roles: []string{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Logo(ctx, "keeps", "aa"); !errors.Is(err, ErrNotFound) {
		t.Errorf("removed logo: err = %v", err)
	}
	if f, _ = s.Form(ctx, "keeps"); f.Design.Title != "" || len(f.Options.Roles) != 0 || f.LogoHash != "" {
		t.Errorf("form = %+v", f)
	}
	if err := s.Publish(ctx, "none", in); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown form: err = %v", err)
	}

	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"keeps", "expires"} {
		for _, at := range []time.Time{now.AddDate(0, -7, 0), now.AddDate(0, -5, 0)} {
			if err := s.Add(ctx, id, submission.Submission{Intent: "idea", Message: "m"}, at, false); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.SetRetention(ctx, "expires", 6); err != nil {
		t.Fatal(err)
	}
	if err := s.PurgeExpired(ctx, now); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]int{"keeps": 2, "expires": 1} {
		if items, err := s.List(ctx, id); err != nil || len(items) != want {
			t.Errorf("%s: %d items, want %d (err %v)", id, len(items), want, err)
		}
	}
}
