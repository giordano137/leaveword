package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/storage"
)

// Publish makes a design what visitors see. It replaces the earlier design and logo.
func (s *Store) Publish(ctx context.Context, formID string, in design.Input) error {
	return s.publish(ctx, formID, in, -1)
}

// PublishVersion publishes only if nobody changed the design since.
func (s *Store) PublishVersion(ctx context.Context, formID string, in design.Input, version int) error {
	return s.publish(ctx, formID, in, version)
}

// Draft reads the unpublished design.
func (s *Store) Draft(ctx context.Context, formID string) ([]byte, int, error) {
	var doc []byte
	var version int
	err := s.db.QueryRowContext(ctx, "SELECT design_draft, design_version FROM forms WHERE id = ?", formID).Scan(&doc, &version)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, 0, storage.ErrNotFound
	}
	return doc, version, err
}

// SaveDraft stores or discards the draft.
func (s *Store) SaveDraft(ctx context.Context, formID string, doc []byte, version int) (int, error) {
	res, err := s.db.ExecContext(ctx,
		"UPDATE forms SET design_draft = ?, design_version = design_version + 1 WHERE id = ? AND design_version = ?",
		string(doc), formID, version)
	if err != nil {
		return 0, err
	}
	if err := changed(res, storage.ErrChanged); err != nil {
		if _, _, missing := s.Draft(ctx, formID); missing != nil {
			return 0, missing
		}
		return 0, err
	}
	return version + 1, nil
}

// publish with a version below zero replaces whatever is there.
func (s *Store) publish(ctx context.Context, formID string, in design.Input, version int) error {
	doc, err := json.Marshal(in.Design)
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, `UPDATE forms SET design_published = ?1, design_draft = '', design_version = design_version + 1
		 WHERE id = ?2 AND (?3 < 0 OR design_version = ?3)`, string(doc), formID, version)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		if err != nil {
			return err
		}
		tx.Rollback()
		if _, _, missing := s.Draft(ctx, formID); missing != nil {
			return missing
		}
		return storage.ErrChanged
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
