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
		(SELECT COALESCE(json_group_array(json_object('f', form_id, 'r', role)), '[]') FROM form_access f WHERE f.account_id = a.id),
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
		var access []byte
		var seen sql.NullInt64
		if p.Account, err = scanAccount(rows, &access, &p.Keys, &seen); err != nil {
			return nil, err
		}
		if p.Access, err = unmarshalAccess(access); err != nil {
			return nil, err
		}
		if seen.Valid {
			p.LastSeen = unix(seen.Int64)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// accessJSON is how access is kept inside an invitation and read from a list.
type accessJSON struct {
	Form string `json:"f"`
	Role string `json:"r"`
}

func marshalAccess(access []storage.FormAccess) (string, error) {
	list := make([]accessJSON, 0, len(access))
	for _, a := range access {
		list = append(list, accessJSON{a.FormID, a.Role})
	}
	b, err := json.Marshal(list)
	return string(b), err
}

func unmarshalAccess(b []byte) ([]storage.FormAccess, error) {
	var list []accessJSON
	if err := json.Unmarshal(b, &list); err != nil {
		return nil, err
	}
	out := make([]storage.FormAccess, 0, len(list))
	for _, a := range list {
		out = append(out, storage.FormAccess{FormID: a.Form, Role: a.Role})
	}
	return out, nil
}

// grant gives roles on forms that exist, others are left out.
func grant(ctx context.Context, tx *sql.Tx, accountID string, access []storage.FormAccess) error {
	for _, a := range access {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO form_access (account_id, form_id, role) SELECT ?, id, ? FROM forms WHERE id = ?
			 ON CONFLICT DO UPDATE SET role = excluded.role`,
			accountID, a.Role, a.FormID); err != nil {
			return err
		}
	}
	return nil
}

// SetAccess changes what an account may do.
func (s *Store) SetAccess(ctx context.Context, id, role string, access []storage.FormAccess) error {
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
	if _, err := tx.ExecContext(ctx, dropLinksOfNewRole, id, role); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx,
		"UPDATE accounts SET role = ?1 WHERE id = ?2 AND role != 'owner' AND ?1 != 'owner'", role, id)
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
	// Admins see every form, so what they were given before is of no use.
	if role == storage.RoleMember {
		if err := grant(ctx, tx, id, access); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// DeleteAccount removes an account and erases its traces from the log.
func (s *Store) DeleteAccount(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx,
		"DELETE FROM accounts WHERE id = ? AND role != 'owner'", id)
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
	access, err := marshalAccess(l.Access)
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
		`INSERT INTO links (token_hash, purpose, account_id, email, name, role, access, created_by, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		l.TokenHash, l.Purpose, account, l.Email, l.Name, l.Role, access, l.CreatedBy, l.ExpiresAt.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

const linkColumns = "token_hash, purpose, COALESCE(account_id, ''), email, name, role, access, created_by, expires_at"

func scanLink(r row) (storage.Link, error) {
	var l storage.Link
	var access []byte
	var expires int64
	err := r.Scan(&l.TokenHash, &l.Purpose, &l.AccountID, &l.Email, &l.Name, &l.Role, &access, &l.CreatedBy, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Link{}, storage.ErrNotFound
	}
	if err != nil {
		return storage.Link{}, err
	}
	l.ExpiresAt = unix(expires)
	l.Access, err = unmarshalAccess(access)
	return l, err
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
			"token_hash, purpose, COALESCE(account_id, ''), email, name, role, access, created_by, expires_at",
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
	if a.Role == storage.RoleOwner {
		return storage.ErrOwner
	}
	if _, err := tx.ExecContext(ctx, insertAccount, accountValues(a)...); err != nil {
		return taken(err)
	}
	if a.Role == storage.RoleMember {
		if err := grant(ctx, tx, a.ID, l.Access); err != nil {
			return err
		}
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
