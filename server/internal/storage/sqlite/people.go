package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

// People lists all accounts by name.
func (s *Store) People(ctx context.Context) ([]storage.Person, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+accountColumns+`,
		(SELECT COALESCE(json_group_array(form_id), '[]') FROM form_access f WHERE f.account_id = a.id),
		(SELECT COUNT(*) FROM keys k WHERE k.account_id = a.id),
		(SELECT MAX(last_seen_at) FROM sessions s WHERE s.account_id = a.id)
		FROM accounts a ORDER BY a.name COLLATE NOCASE, a.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Person
	for rows.Next() {
		var p storage.Person
		var formIDs []byte
		var seen sql.NullInt64
		if p.Account, err = scanAccount(rows, &formIDs, &p.Keys, &seen); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(formIDs, &p.FormIDs); err != nil {
			return nil, err
		}
		if seen.Valid {
			p.LastSeen = unix(seen.Int64)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// grant gives forms that exist, others are left out.
func grant(ctx context.Context, tx *sql.Tx, accountID string, formIDs []string) error {
	for _, id := range formIDs {
		if _, err := tx.ExecContext(ctx,
			"INSERT INTO form_access (account_id, form_id) SELECT ?, id FROM forms WHERE id = ? ON CONFLICT DO NOTHING",
			accountID, id); err != nil {
			return err
		}
	}
	return nil
}

// SetAccess changes what an account may do.
func (s *Store) SetAccess(ctx context.Context, id, role string, formIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Sessions first: afterwards the old role is gone. This write also takes
	// the lock before anything is read.
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM sessions WHERE account_id = ?1 AND (SELECT role FROM accounts WHERE id = ?1) != ?2", id, role); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx,
		`UPDATE accounts SET role = ?1 WHERE id = ?2
		 AND (?1 = 'admin' OR role != 'admin' OR disabled_at IS NOT NULL OR `+otherAdmin+")", role, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		if err != nil {
			return err
		}
		tx.Rollback()
		return s.guarded(ctx, id, res)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM form_access WHERE account_id = ?", id); err != nil {
		return err
	}
	if err := grant(ctx, tx, id, formIDs); err != nil {
		return err
	}
	return tx.Commit()
}

// DeleteAccount removes an account and erases its traces from the log.
func (s *Store) DeleteAccount(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx,
		"DELETE FROM accounts WHERE id = ? AND (role != 'admin' OR disabled_at IS NOT NULL OR "+otherAdmin+")", id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		if err != nil {
			return err
		}
		return s.guarded(ctx, id, res)
	}
	return s.erase(ctx)
}

// CreateLink stores an invitation or a reset.
func (s *Store) CreateLink(ctx context.Context, l storage.Link) error {
	forms, err := json.Marshal(append([]string{}, l.FormIDs...))
	if err != nil {
		return err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM links WHERE purpose = ? AND email = ?", l.Purpose, l.Email); err != nil {
		return err
	}
	if l.Purpose == storage.LinkInvite {
		var taken bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM accounts WHERE email = ?)", l.Email).Scan(&taken); err != nil {
			return err
		}
		if taken {
			return storage.ErrExists
		}
	}
	account := sql.NullString{String: l.AccountID, Valid: l.AccountID != ""}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO links (token_hash, purpose, account_id, email, name, role, form_ids, created_by, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.TokenHash, l.Purpose, account, l.Email, l.Name, l.Role, string(forms), l.CreatedBy, l.ExpiresAt.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

const linkColumns = "token_hash, purpose, COALESCE(account_id, ''), email, name, role, form_ids, created_by, expires_at"

func scanLink(r row) (storage.Link, error) {
	var l storage.Link
	var forms []byte
	var expires int64
	err := r.Scan(&l.TokenHash, &l.Purpose, &l.AccountID, &l.Email, &l.Name, &l.Role, &forms, &l.CreatedBy, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Link{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.Link{}, err
	}
	l.ExpiresAt = unix(expires)
	return l, json.Unmarshal(forms, &l.FormIDs)
}

// Links lists valid links by address.
func (s *Store) Links(ctx context.Context, now time.Time) ([]storage.Link, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT "+linkColumns+" FROM links WHERE expires_at > ? ORDER BY email, purpose", now.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Link
	for rows.Next() {
		l, err := scanLink(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// Link finds a valid link.
func (s *Store) Link(ctx context.Context, tokenHash []byte, now time.Time) (storage.Link, error) {
	return scanLink(s.db.QueryRowContext(ctx,
		"SELECT "+linkColumns+" FROM links WHERE token_hash = ? AND expires_at > ?", tokenHash, now.Unix()))
}

// DeleteLink withdraws a link.
func (s *Store) DeleteLink(ctx context.Context, tokenHash []byte) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM links WHERE token_hash = ?", tokenHash)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// take consumes a valid link inside a transaction, so that it works once.
func take(ctx context.Context, tx *sql.Tx, tokenHash []byte, purpose string, now time.Time) (storage.Link, error) {
	return scanLink(tx.QueryRowContext(ctx,
		"DELETE FROM links WHERE token_hash = ? AND purpose = ? AND expires_at > ? RETURNING "+
			"token_hash, purpose, COALESCE(account_id, ''), email, name, role, form_ids, created_by, expires_at",
		tokenHash, purpose, now.Unix()))
}

// AcceptInvitation creates the invited account.
func (s *Store) AcceptInvitation(ctx context.Context, tokenHash []byte, a storage.Account, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	l, err := take(ctx, tx, tokenHash, storage.LinkInvite, now)
	if err != nil {
		return err
	}
	// Who may do what comes from the invitation, never from the caller.
	a.Email, a.Name, a.Role = l.Email, l.Name, l.Role
	if _, err := tx.ExecContext(ctx, insertAccount, accountValues(a)...); err != nil {
		return taken(err)
	}
	if err := grant(ctx, tx, a.ID, l.FormIDs); err != nil {
		return err
	}
	return tx.Commit()
}

// AcceptReset sets a new password.
func (s *Store) AcceptReset(ctx context.Context, tokenHash []byte, passwordHash string, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	l, err := take(ctx, tx, tokenHash, storage.LinkReset, now)
	if err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, "UPDATE accounts SET password_hash = ? WHERE id = ? AND disabled_at IS NULL", passwordHash, l.AccountID)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrNotFound); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ?", l.AccountID); err != nil {
		return err
	}
	return tx.Commit()
}
