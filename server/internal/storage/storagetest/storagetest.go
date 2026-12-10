// Package storagetest checks that a database behaves as storage.Store says.
// Every implementation runs it; what only one database does is tested there.
package storagetest

import (
	"bytes"
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

// New creates an empty database and returns a function that opens it. Calling
// that again opens the same data.
type New func(t *testing.T) (open func() storage.Store)

var ctx = context.Background()

// Run runs all checks, each on a database of its own.
func Run(t *testing.T, empty New) {
	for name, check := range map[string]func(*testing.T, storage.Store){
		"unknown":     unknown,
		"order":       order,
		"suspects":    suspects,
		"publish":     publish,
		"retention":   retention,
		"first owner": firstOwner,
		"hand over":   handOver,
		"accounts":    accounts,
		"sessions":    sessions,
		"keys":        keys,
		"forms":       managingForms,
		"inbox":       inbox,
		"daily limit": dailyLimit,
		"people":      people,
		"stale links": staleLinks,
		"outbox":      outbox,
	} {
		t.Run(name, func(t *testing.T) {
			s := empty(t)()
			t.Cleanup(func() { s.Close() })
			check(t, s)
		})
	}
	t.Run("reopen", func(t *testing.T) { reopen(t, empty(t)) })
}

func form(id string) storage.Form {
	return storage.Form{
		ID:      id,
		Name:    "Docs",
		Origins: []string{"https://example.org"},
		Options: submission.Options{Intents: []string{"idea"}, Roles: []string{"implementation"}, MaxMessage: 20_000},
	}
}

func create(t *testing.T, s storage.Store, ids ...string) {
	t.Helper()
	for _, id := range ids {
		if err := s.CreateForm(ctx, form(id)); err != nil {
			t.Fatal(err)
		}
	}
}

func add(t *testing.T, s storage.Store, formID, message string, at time.Time, suspect bool) {
	t.Helper()
	if err := s.Add(ctx, formID, submission.Submission{Intent: "idea", Message: message}, at, suspect, 0); err != nil {
		t.Fatal(err)
	}
}

func list(t *testing.T, s storage.Store, formID string) []storage.Stored {
	t.Helper()
	items, err := s.List(ctx, formID)
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// What was written is there after reopening, unchanged.
func reopen(t *testing.T, open func() storage.Store) {
	s := open()
	if err := s.Ping(ctx); err != nil {
		t.Fatalf("ping: %v", err)
	}
	create(t, s, "f1")
	in := submission.Submission{Intent: "idea", Message: "'); DROP TABLE forms;--\nä 🙂", Role: "r", Email: "a@example.org", Page: "https://example.org/"}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := s.Add(ctx, "f1", in, now, false, 0); err != nil {
		t.Fatal(err)
	}
	key, err := s.Secret(ctx, "a")
	if err != nil || len(key) != 32 {
		t.Fatalf("secret: %d bytes, %v", len(key), err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s = open()
	t.Cleanup(func() { s.Close() })
	if got, err := s.Form(ctx, "f1"); err != nil || !reflect.DeepEqual(got, form("f1")) {
		t.Errorf("form = %+v, %v", got, err)
	}
	items := list(t, s, "f1")
	if len(items) != 1 || items[0].Submission != in || items[0].FormID != "f1" || items[0].Suspect || !items[0].CreatedAt.Equal(now) {
		t.Errorf("items = %+v", items)
	}
	if again, err := s.Secret(ctx, "a"); err != nil || !bytes.Equal(again, key) {
		t.Errorf("secret changed after reopening: %v", err)
	}
	if other, err := s.Secret(ctx, "b"); err != nil || bytes.Equal(other, key) {
		t.Errorf("two names share a key: %v", err)
	}
}

func unknown(t *testing.T, s storage.Store) {
	if _, err := s.Form(ctx, "none"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Form: %v", err)
	}
	if err := s.Add(ctx, "none", submission.Submission{}, time.Now(), false, 0); err == nil {
		t.Error("Add accepted a submission for a form that does not exist")
	}
	if err := s.Publish(ctx, "none", design.Input{}); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("Publish: %v", err)
	}
	if err := s.SetRetention(ctx, "none", 1); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("SetRetention: %v", err)
	}
}

func order(t *testing.T, s storage.Store) {
	create(t, s, "f", "other")
	at := time.Unix(1000, 0)
	add(t, s, "f", "first", at, false)
	add(t, s, "other", "elsewhere", at, false)
	add(t, s, "f", "second", at, false)
	items := list(t, s, "f")
	if len(items) != 2 || items[0].Message != "second" || items[1].Message != "first" || items[0].ID <= items[1].ID {
		t.Errorf("items = %+v", items)
	}
}

func suspects(t *testing.T, s storage.Store) {
	create(t, s, "f")
	old := time.Unix(1000, 0)
	for range storage.MaxSuspects + 5 {
		add(t, s, "f", "spam", old, true)
	}
	add(t, s, "f", "real", old, false) // not affected by the bound
	if got := len(list(t, s, "f")); got != storage.MaxSuspects+1 {
		t.Fatalf("stored %d", got)
	}
	if err := s.PurgeSuspects(ctx, old.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if items := list(t, s, "f"); len(items) != 1 || items[0].Message != "real" {
		t.Fatalf("left %d, want the real message only", len(items))
	}
}

func publish(t *testing.T, s storage.Store) {
	create(t, s, "f")
	in := design.Input{Design: design.Design{Title: "Hi"}, Logo: &design.Logo{Type: "image/png", Hash: "aa", Data: []byte("x")}}
	if err := s.Publish(ctx, "f", in); err != nil {
		t.Fatal(err)
	}
	f, err := s.Form(ctx, "f")
	if err != nil || f.Design.Title != "Hi" || f.LogoHash != "aa" || len(f.Options.Roles) != 1 {
		t.Fatalf("form = %+v, %v", f, err)
	}
	if l, err := s.Logo(ctx, "f", "aa"); err != nil || !reflect.DeepEqual(l, *in.Logo) {
		t.Errorf("logo = %+v, %v", l, err)
	}
	// Without a logo it is removed, empty roles remove the roles.
	if err := s.Publish(ctx, "f", design.Input{Roles: []string{}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Logo(ctx, "f", "aa"); !errors.Is(err, storage.ErrNotFound) {
		t.Errorf("removed logo: %v", err)
	}
	_, version, err := s.Draft(ctx, "f")
	must(t, err)
	next, err := s.SaveDraft(ctx, "f", []byte(`{"title":"draft"}`), version)
	if err != nil || next != version+1 {
		t.Fatalf("save draft: %d, %v", next, err)
	}
	_, err = s.SaveDraft(ctx, "f", nil, version)
	want(t, "stale draft", err, storage.ErrChanged)
	want(t, "stale publish", s.PublishVersion(ctx, "f", design.Input{Design: design.Design{Title: "old"}}, version), storage.ErrChanged)
	if doc, _, err := s.Draft(ctx, "f"); err != nil || string(doc) != `{"title":"draft"}` {
		t.Errorf("draft = %s, %v", doc, err)
	}
	must(t, s.PublishVersion(ctx, "f", design.Input{}, next))
	if doc, _, err := s.Draft(ctx, "f"); err != nil || len(doc) != 0 {
		t.Errorf("draft after publishing = %s, %v", doc, err)
	}
	_, err = s.SaveDraft(ctx, "none", nil, 0)
	want(t, "draft of nothing", err, storage.ErrNotFound)
	if f, err = s.Form(ctx, "f"); err != nil || f.Design.Title != "" || len(f.Options.Roles) != 0 || f.LogoHash != "" {
		t.Errorf("form = %+v, %v", f, err)
	}
}

func retention(t *testing.T, s storage.Store) {
	create(t, s, "keeps", "expires")
	now := time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"keeps", "expires"} {
		add(t, s, id, "old", now.AddDate(0, -7, 0), false)
		add(t, s, id, "new", now.AddDate(0, -5, 0), false)
	}
	if err := s.SetRetention(ctx, "expires", 6); err != nil {
		t.Fatal(err)
	}
	if err := s.PurgeExpired(ctx, now); err != nil {
		t.Fatal(err)
	}
	if got := len(list(t, s, "keeps")); got != 2 {
		t.Errorf("keeps: %d items, want 2", got)
	}
	if items := list(t, s, "expires"); len(items) != 1 || items[0].Message != "new" {
		t.Errorf("expires: %+v", items)
	}
}

// A form takes only so many messages in 24 hours.
func dailyLimit(t *testing.T, s storage.Store) {
	create(t, s, "f", "g")
	send := func(form string, at time.Time, suspect bool) error {
		return s.Add(ctx, form, submission.Submission{Intent: "idea", Message: "x"}, at, suspect, 3)
	}
	// Suspects do not count.
	must(t, send("f", start, true), send("f", start, false), send("f", start.Add(time.Hour), false), send("f", start.Add(2*time.Hour), false))
	want(t, "full", send("f", start.Add(3*time.Hour), false), storage.ErrFull)
	want(t, "full for a suspect too", send("f", start.Add(3*time.Hour), true), storage.ErrFull)
	must(t, send("g", start.Add(3*time.Hour), false))
	// A day after the oldest of the three there is room for one.
	must(t, send("f", start.Add(24*time.Hour), false))
	want(t, "full again", send("f", start.Add(24*time.Hour), false), storage.ErrFull)
	items, err := s.List(ctx, "f")
	must(t, err)
	if len(items) != 5 {
		t.Errorf("%d submissions kept, want 5", len(items))
	}
}
