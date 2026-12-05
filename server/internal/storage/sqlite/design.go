package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/giordano137/quietform/server/internal/design"
	"github.com/giordano137/quietform/server/internal/storage"
)

// Publish makes a design what visitors see. It replaces the earlier design and logo.
func (s *Store) Publish(ctx context.Context, formID string, in design.Input) error {
	doc, err := json.Marshal(in.Design)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, "UPDATE forms SET design_published = ?, design_draft = '' WHERE id = ?", string(doc), formID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(storage.ErrNotFound, err)
	}
	if in.Roles != nil {
		roles, err := json.Marshal(in.Roles)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE forms SET roles = ? WHERE id = ?", string(roles), formID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM logos WHERE form_id = ?", formID); err != nil {
		return err
	}
	if l := in.Logo; l != nil {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO logos (form_id, state, type, hash, data) VALUES (?, 'published', ?, ?, ?)",
			formID, l.Type, l.Hash, l.Data); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Logo returns the published logo of a form, if the hash still matches it.
func (s *Store) Logo(ctx context.Context, formID, hash string) (design.Logo, error) {
	l := design.Logo{Hash: hash}
	err := s.db.QueryRowContext(ctx,
		"SELECT type, data FROM logos WHERE form_id = ? AND state = 'published' AND hash = ?", formID, hash).
		Scan(&l.Type, &l.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return design.Logo{}, storage.ErrNotFound
	}
	return l, err
}

// SetRetention sets after how many months submissions of a form are deleted.
// Zero keeps them.
func (s *Store) SetRetention(ctx context.Context, formID string, months int) error {
	res, err := s.db.ExecContext(ctx, "UPDATE forms SET retention_months = ?, version = version + 1 WHERE id = ?", months, formID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return errors.Join(storage.ErrNotFound, err)
	}
	return nil
}

// PurgeExpired deletes submissions older than the retention of their form.
func (s *Store) PurgeExpired(ctx context.Context, now time.Time) error {
	if _, err := s.db.ExecContext(ctx,
		`DELETE FROM submissions WHERE id IN (
		   SELECT s.id FROM submissions s JOIN forms f ON f.id = s.form_id
		   WHERE f.retention_months > 0
		     AND s.created_at < unixepoch(?, 'unixepoch', '-' || f.retention_months || ' months'))`,
		now.Unix()); err != nil {
		return err
	}
	return s.erase(ctx)
}
