// Package sqlite keeps the data of leaveword in one SQLite file.
package sqlite

import (
	"context"
	"database/sql"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3" // also registers the "sqlite3" driver

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

//go:embed schema.sql
var schema string

//go:embed 002_dashboard.sql
var dashboard string

//go:embed 003_accounts.sql
var accounts string

//go:embed 004_keys.sql
var keys string

//go:embed 005_forms.sql
var access string

//go:embed 006_inbox.sql
var inbox string

//go:embed 007_design.sql
var drafts string

//go:embed 008_links.sql
var links string

//go:embed 009_page.sql
var page string

//go:embed 010_page_address.sql
var address string

//go:embed 011_outbox.sql
var outbox string

// migrations[n] leads from schema n to n+1. A released step is never changed.
var migrations = []string{schema, dashboard, accounts, keys, access, inbox, drafts, links, page, address, outbox}

var schemaVersion = len(migrations)

// Store gives access to one database file.
type Store struct{ db *sql.DB }

var _ storage.Store = (*Store)(nil)

// Open opens or creates the database. A new file is readable by its owner only.
func Open(ctx context.Context, path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(abs, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	// A file URI, so that characters such as "?" in the path are not read as options.
	dsn := (&url.URL{Scheme: "file", Path: abs,
		RawQuery: "_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000&_secure_delete=on"}).String()
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	err = retryBusy(ctx, s.migrate)
	if err == nil {
		err = retryBusy(ctx, s.fillSearch)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return s, nil
}

// retryBusy repeats op while another process holds the database. The busy
// timeout does not cover switching a new file to WAL mode.
func retryBusy(ctx context.Context, op func(context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	for {
		err := op(ctx)
		var se sqlite3.Error
		if !errors.As(err, &se) || (se.Code != sqlite3.ErrBusy && se.Code != sqlite3.ErrLocked) {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(10 * time.Millisecond):
		}
	}
}

// Ping reads from the file, which a mere open connection would not.
func (s *Store) Ping(ctx context.Context) error {
	var n int
	return s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM (SELECT 1 FROM forms LIMIT 1)").Scan(&n)
}

// Close closes the database.
func (s *Store) Close() error { return s.db.Close() }

func (s *Store) migrate(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch {
	case version == schemaVersion:
		return nil
	case version > schemaVersion:
		return fmt.Errorf("database has schema %d, this version knows %d", version, schemaVersion)
	}
	// All steps in one transaction: the file is never left half way.
	for _, step := range migrations[version:] {
		if _, err := tx.ExecContext(ctx, step); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateForm saves a new form.
func (s *Store) CreateForm(ctx context.Context, f storage.Form) error {
	var cols [3]string
	for i, list := range [][]string{f.Origins, f.Options.Intents, f.Options.Roles} {
		b, err := json.Marshal(list)
		if err != nil {
			return err
		}
		cols[i] = string(b)
	}
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO forms (id, name, origins, intents, roles, max_message) VALUES (?, ?, ?, ?, ?, ?)",
		f.ID, f.Name, cols[0], cols[1], cols[2], f.Options.MaxMessage)
	return err
}

// Form loads one form by its public ID.
func (s *Store) Form(ctx context.Context, id string) (storage.Form, error) {
	f := storage.Form{ID: id}
	var origins, intents, roles, published []byte
	err := s.db.QueryRowContext(ctx,
		`SELECT name, origins, intents, roles, max_message, retention_months, version, page_enabled, slug, imprint_url, privacy_url, design_published,
		   COALESCE((SELECT hash FROM logos WHERE form_id = forms.id AND state = 'published'), '')
		 FROM forms WHERE id = ?`, id).
		Scan(&f.Name, &origins, &intents, &roles, &f.Options.MaxMessage, &f.RetentionMonths, &f.Version, &f.PageEnabled, &f.Slug, &f.ImprintURL, &f.PrivacyURL, &published, &f.LogoHash)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Form{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.Form{}, err
	}
	err = errors.Join(
		json.Unmarshal(origins, &f.Origins),
		json.Unmarshal(intents, &f.Options.Intents),
		json.Unmarshal(roles, &f.Options.Roles))
	if len(published) > 0 {
		err = errors.Join(err, json.Unmarshal(published, &f.Design))
	}
	return f, err
}

// Add saves a submission that has already been validated. Suspected spam is
// dropped once a form holds storage.MaxSuspects of it. A form that got daily
// messages in the last 24 hours takes nothing more and returns storage.ErrFull,
// suspected or not, so that the answer does not tell the two apart. Zero means no
// limit. What is kept and not
// suspected also leaves an event for the webhook, in the same transaction, so
// that neither exists without the other.
func (s *Store) Add(ctx context.Context, formID string, in submission.Submission, now time.Time, suspect bool, daily int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The newest daily messages are all that has to be looked at: full means that the
	// oldest of them is still younger than a day. IDs grow with time.
	const full = `?11 > 0 AND COALESCE((SELECT created_at FROM submissions WHERE form_id = ?1 AND NOT suspect
		ORDER BY id DESC LIMIT 1 OFFSET MAX(?11 - 1, 0)), 0) > ?12`
	since := now.Add(-24 * time.Hour).Unix()
	res, err := tx.ExecContext(ctx,
		`INSERT INTO submissions (form_id, intent, message, role, email, page, created_at, suspect, search)
		 SELECT ?1, ?2, ?3, ?4, ?5, ?6, ?7, ?8, ?10
		 WHERE (NOT ?8 OR (SELECT COUNT(*) FROM submissions WHERE form_id = ?1 AND suspect) < ?9)
		   AND NOT (`+full+`)`,
		formID, in.Intent, in.Message, in.Role, in.Email, in.Page, now.Unix(), suspect, storage.MaxSuspects, searchText(in.Message, in.Email), daily, since)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		// Why nothing was kept: a full form is an answer, dropped spam is not.
		var isFull bool
		query := "SELECT " + strings.NewReplacer("?11", "?2", "?12", "?3").Replace(full)
		if err := tx.QueryRowContext(ctx, query, formID, daily, since).Scan(&isFull); err != nil {
			return err
		}
		if isFull {
			return storage.ErrFull
		}
	}
	if n == 1 && !suspect {
		if _, err := tx.ExecContext(ctx, "INSERT INTO outbox (form_id, kind, created_at) VALUES (?, ?, ?)",
			formID, storage.EventSubmissionCreated, now.Unix()); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// PurgeSuspects deletes suspected spam received before the given time.
func (s *Store) PurgeSuspects(ctx context.Context, before time.Time) error {
	if _, err := s.db.ExecContext(ctx, "DELETE FROM submissions WHERE suspect AND COALESCE(spam_at, created_at) < ?", before.Unix()); err != nil {
		return err
	}
	return s.erase(ctx)
}

// erase removes old content from the write-ahead log. secure_delete only
// overwrites pages, earlier copies stay in the log until it is truncated.
// Every function that deletes data has to call this.
func (s *Store) erase(ctx context.Context) error {
	var busy, logged, moved int
	err := s.db.QueryRowContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)").Scan(&busy, &logged, &moved)
	if err == nil && busy != 0 {
		err = storage.ErrNotErased
	}
	return err
}

// List returns the submissions of one form, newest first.
func (s *Store) List(ctx context.Context, formID string) ([]storage.Stored, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, intent, message, role, email, page, created_at, suspect
		 FROM submissions WHERE form_id = ? ORDER BY id DESC`, formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []storage.Stored
	for rows.Next() {
		st := storage.Stored{FormID: formID}
		var created int64
		if err := rows.Scan(&st.ID, &st.Intent, &st.Message, &st.Role, &st.Email, &st.Page, &created, &st.Suspect); err != nil {
			return nil, err
		}
		st.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, st)
	}
	return out, rows.Err()
}
