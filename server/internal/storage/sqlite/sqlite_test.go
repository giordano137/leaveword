package sqlite

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

var form = storage.Form{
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
	want := []string{"id", "form_id", "intent", "message", "role", "email", "page", "created_at", "suspect", "done_at", "starred", "note", "search", "spam_at", "note_version"}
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
	var search string
	if err := s.db.QueryRow("SELECT search FROM submissions").Scan(&search); err != nil || search != "kept\n" {
		t.Errorf("search = %q, %v", search, err)
	}
	if err := s.db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != schemaVersion {
		t.Fatalf("version = %d, err = %v", version, err)
	}
	if err := s.db.QueryRow("SELECT COUNT(*), SUM(starred) FROM submissions WHERE done_at IS NULL").Scan(&open_, &starred); err != nil || open_ != 1 || starred != 0 {
		t.Fatalf("open = %d, starred = %d, err = %v", open_, starred, err)
	}
}
