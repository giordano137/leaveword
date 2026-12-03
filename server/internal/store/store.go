// Package store is the only place that talks to the database.
package store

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
	"time"

	sqlite3 "github.com/mattn/go-sqlite3" // also registers the "sqlite3" driver

	"github.com/giordano137/quietform/server/internal/submission"
)

//go:embed schema.sql
var schema string

const schemaVersion = 1

// ErrNotFound is returned when a form does not exist.
var ErrNotFound = errors.New("not found")

// Store gives access to one database file.
type Store struct{ db *sql.DB }

// Form is what a website embeds.
type Form struct {
	ID      string
	Name    string
	Origins []string
	Options submission.Options
}

// Stored is a submission as it was saved.
type Stored struct {
	submission.Submission
	ID        int64
	FormID    string
	CreatedAt time.Time
}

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
		RawQuery: "_foreign_keys=on&_journal_mode=WAL&_busy_timeout=5000"}).String()
	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, err
	}
	s := &Store{db: db}
	if err := retryBusy(ctx, s.migrate); err != nil {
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
	if _, err := tx.ExecContext(ctx, schema); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", schemaVersion)); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateForm saves a new form.
func (s *Store) CreateForm(ctx context.Context, f Form) error {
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
func (s *Store) Form(ctx context.Context, id string) (Form, error) {
	f := Form{ID: id}
	var origins, intents, roles []byte
	err := s.db.QueryRowContext(ctx,
		"SELECT name, origins, intents, roles, max_message FROM forms WHERE id = ?", id).
		Scan(&f.Name, &origins, &intents, &roles, &f.Options.MaxMessage)
	if errors.Is(err, sql.ErrNoRows) {
		return Form{}, ErrNotFound
	}
	if err != nil {
		return Form{}, err
	}
	err = errors.Join(
		json.Unmarshal(origins, &f.Origins),
		json.Unmarshal(intents, &f.Options.Intents),
		json.Unmarshal(roles, &f.Options.Roles))
	return f, err
}

// Add saves a submission that has already been validated.
func (s *Store) Add(ctx context.Context, formID string, in submission.Submission, now time.Time) error {
	_, err := s.db.ExecContext(ctx,
		`INSERT INTO submissions (form_id, intent, message, role, email, page, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		formID, in.Intent, in.Message, in.Role, in.Email, in.Page, now.Unix())
	return err
}

// List returns the submissions of one form, newest first.
func (s *Store) List(ctx context.Context, formID string) ([]Stored, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, intent, message, role, email, page, created_at
		 FROM submissions WHERE form_id = ? ORDER BY id DESC`, formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Stored
	for rows.Next() {
		st := Stored{FormID: formID}
		var created int64
		if err := rows.Scan(&st.ID, &st.Intent, &st.Message, &st.Role, &st.Email, &st.Page, &created); err != nil {
			return nil, err
		}
		st.CreatedAt = time.Unix(created, 0).UTC()
		out = append(out, st)
	}
	return out, rows.Err()
}
