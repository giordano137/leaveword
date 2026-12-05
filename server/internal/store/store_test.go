package store

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/giordano137/quietform/server/internal/submission"
)

var form = Form{
	ID:      "f1",
	Name:    "Docs",
	Origins: []string{"https://example.org"},
	Options: submission.Options{Intents: []string{"idea"}, Roles: []string{"implementation"}, MaxMessage: 20_000},
}

func open(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestRoundTripSurvivesReopen(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "odd ?#name.db")
	s := open(t, path)
	if err := s.CreateForm(ctx, form); err != nil {
		t.Fatal(err)
	}
	in := submission.Submission{Intent: "idea", Message: "'); DROP TABLE forms;--", Page: "https://example.org/"}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	if err := s.Add(ctx, form.ID, in, now, false); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s = open(t, path)
	got, err := s.Form(ctx, form.ID)
	if err != nil || !reflect.DeepEqual(got, form) {
		t.Fatalf("form = %+v, %v", got, err)
	}
	list, err := s.List(ctx, form.ID)
	if err != nil || len(list) != 1 || list[0].Submission != in || !list[0].CreatedAt.Equal(now) {
		t.Fatalf("list = %+v, %v", list, err)
	}
}

func TestUnknownForm(t *testing.T) {
	ctx := context.Background()
	s := open(t, filepath.Join(t.TempDir(), "q.db"))
	if _, err := s.Form(ctx, "missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("Form: %v", err)
	}
	if err := s.Add(ctx, "missing", submission.Submission{}, time.Now(), false); err == nil {
		t.Error("Add accepted a submission for a form that does not exist")
	}
}

func TestFileIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.db")
	open(t, path)
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode&0o077 != 0 {
		t.Errorf("mode = %o", mode)
	}
}

func TestSuspectsAreBoundedAndPurged(t *testing.T) {
	ctx := context.Background()
	s := open(t, filepath.Join(t.TempDir(), "q.db"))
	if err := s.CreateForm(ctx, form); err != nil {
		t.Fatal(err)
	}
	old := time.Unix(1000, 0)
	add := func(suspect bool) {
		if err := s.Add(ctx, form.ID, submission.Submission{}, old, suspect); err != nil {
			t.Fatal(err)
		}
	}
	count := func() int {
		list, err := s.List(ctx, form.ID)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	for range MaxSuspects + 5 {
		add(true)
	}
	add(false) // real messages are not affected by the bound
	if got := count(); got != MaxSuspects+1 {
		t.Fatalf("stored %d", got)
	}
	if err := s.PurgeSuspects(ctx, old.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if got := count(); got != 1 {
		t.Fatalf("left %d, want the real message only", got)
	}
}

// A new column has to be a deliberate change of this list (ADR 0002).
func TestSubmissionColumns(t *testing.T) {
	s := open(t, filepath.Join(t.TempDir(), "q.db"))
	rows, err := s.db.Query("SELECT name FROM pragma_table_info('submissions')")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		got = append(got, name)
	}
	want := []string{"id", "form_id", "intent", "message", "role", "email", "page", "created_at", "suspect", "done_at", "starred", "note"}
	if !slices.Equal(got, want) {
		t.Errorf("columns = %v, want %v", got, want)
	}
}

func TestNewerSchemaIsRefused(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.db")
	s := open(t, path)
	if _, err := s.db.Exec("PRAGMA user_version = 99"); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(context.Background(), path); err == nil {
		t.Error("opened a database from a newer version")
	}
}

func TestSchema1KeepsItsData(t *testing.T) {
	path := filepath.Join(t.TempDir(), "q.db")
	old, err := sql.Open("sqlite3", path)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{
		schema,
		"PRAGMA user_version = 1",
		`INSERT INTO forms VALUES ('f', 'Docs', '["https://a.example"]', '["idea"]', '[]', 0)`,
		`INSERT INTO submissions (form_id, intent, message, role, email, page, created_at, suspect)
		 VALUES ('f', 'idea', 'kept', '', '', 'https://a.example/', 1, 0)`,
	} {
		if _, err := old.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	s := open(t, path)
	items, err := s.List(context.Background(), "f")
	if err != nil || len(items) != 1 || items[0].Message != "kept" {
		t.Fatalf("items = %v, err = %v", items, err)
	}
	var version, open_, starred int
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 2 {
		t.Fatalf("version = %d, err = %v", version, err)
	}
	if err := s.db.QueryRow("SELECT COUNT(*), SUM(starred) FROM submissions WHERE done_at IS NULL").Scan(&open_, &starred); err != nil || open_ != 1 || starred != 0 {
		t.Fatalf("open = %d, starred = %d, err = %v", open_, starred, err)
	}
}
