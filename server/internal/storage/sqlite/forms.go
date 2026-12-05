package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/giordano137/quietform/server/internal/storage"
)

// Overview lists forms for the dashboard.
func (s *Store) Overview(ctx context.Context, accountID string) ([]storage.Overview, error) {
	const open = "FROM submissions s WHERE s.form_id = f.id AND s.done_at IS NULL AND NOT s.suspect"
	rows, err := s.db.QueryContext(ctx,
		`SELECT f.id, f.name, f.origins, f.retention_months, f.version, f.page_enabled,
		   (SELECT COUNT(*) `+open+`),
		   (SELECT s.message `+open+` ORDER BY s.id DESC LIMIT 1),
		   (SELECT s.created_at `+open+` ORDER BY s.id DESC LIMIT 1)
		 FROM forms f
		 WHERE ?1 = '' OR EXISTS (SELECT 1 FROM form_access a WHERE a.account_id = ?1 AND a.form_id = f.id)
		 ORDER BY f.name COLLATE NOCASE, f.id`, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Overview
	for rows.Next() {
		var o storage.Overview
		var origins []byte
		var latest sql.NullString
		var at sql.NullInt64
		if err := rows.Scan(&o.ID, &o.Name, &origins, &o.RetentionMonths, &o.Version, &o.PageEnabled, &o.Open, &latest, &at); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(origins, &o.Origins); err != nil {
			return nil, err
		}
		if at.Valid {
			o.Latest, o.LatestAt = latest.String, unix(at.Int64)
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// UpdateForm changes the settings of a form.
func (s *Store) UpdateForm(ctx context.Context, id, name string, origins []string, page bool, retentionMonths, version int) error {
	list, err := json.Marshal(origins)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx,
		"UPDATE forms SET name = ?, origins = ?, page_enabled = ?, retention_months = ?, version = version + 1 WHERE id = ? AND version = ?",
		name, string(list), page, retentionMonths, id, version)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrChanged); err != nil {
		if _, missing := s.Form(ctx, id); missing != nil {
			return missing
		}
		return err
	}
	return nil
}

// DeleteForm removes a form and everything that belongs to it.
func (s *Store) DeleteForm(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM forms WHERE id = ?", id)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrNotFound); err != nil {
		return err
	}
	return s.erase(ctx)
}

// Expiring counts like PurgeExpired deletes.
func (s *Store) Expiring(ctx context.Context, id string, months int, now time.Time) (int, error) {
	if months <= 0 {
		return 0, nil
	}
	var n int
	err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM submissions
		 WHERE form_id = ?1 AND created_at < unixepoch(?2, 'unixepoch', '-' || ?3 || ' months')`,
		id, now.Unix(), months).Scan(&n)
	return n, err
}

// GrantForm gives an account access to a form.
func (s *Store) GrantForm(ctx context.Context, accountID, formID string) error {
	_, err := s.db.ExecContext(ctx,
		"INSERT INTO form_access (account_id, form_id) VALUES (?, ?) ON CONFLICT DO NOTHING", accountID, formID)
	return err
}

// HasForm reports whether a form was given to an account.
func (s *Store) HasForm(ctx context.Context, accountID, formID string) (bool, error) {
	var found bool
	err := s.db.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM form_access WHERE account_id = ? AND form_id = ?)", accountID, formID).Scan(&found)
	return found, err
}
