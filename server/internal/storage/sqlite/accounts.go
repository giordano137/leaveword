package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3"

	"github.com/giordano137/leaveword/server/internal/storage"
)

const accountColumns = "a.id, a.email, a.name, a.password_hash, a.role, a.language, a.theme, a.passkey_login, a.created_at, a.disabled_at"

const insertAccount = `INSERT INTO accounts (id, email, name, password_hash, role, language, theme, created_at)
	SELECT ?, ?, ?, ?, ?, ?, ?, ?`

func accountValues(a storage.Account) []any {
	return []any{a.ID, a.Email, a.Name, a.PasswordHash, a.Role, a.Language, a.Theme, a.CreatedAt.Unix()}
}

func taken(err error) error {
	var se sqlite3.Error
	if errors.As(err, &se) && se.ExtendedCode == sqlite3.ErrConstraintUnique {
		return storage.ErrExists
	}
	return err
}

// CreateFirstOwner is one statement, so that two setups cannot both succeed.
func (s *Store) CreateFirstOwner(ctx context.Context, a storage.Account) error {
	a.Role = storage.RoleOwner
	res, err := s.db.ExecContext(ctx,
		insertAccount+" WHERE NOT EXISTS (SELECT 1 FROM accounts WHERE role = 'owner')", accountValues(a)...)
	if err != nil {
		return taken(err)
	}
	return changed(res, storage.ErrExists)
}

// HasOwner reports whether the owner exists.
func (s *Store) HasOwner(ctx context.Context) (bool, error) {
	var found bool
	err := s.db.QueryRowContext(ctx, "SELECT EXISTS (SELECT 1 FROM accounts WHERE role = 'owner')").Scan(&found)
	return found, err
}

// CreateAccount saves a new account.
func (s *Store) CreateAccount(ctx context.Context, a storage.Account) error {
	_, err := s.db.ExecContext(ctx, insertAccount, accountValues(a)...)
	return taken(err)
}

// changed returns otherwise if the statement did not touch a row.
func changed(res sql.Result, otherwise error) error {
	n, err := res.RowsAffected()
	if err == nil && n == 0 {
		return otherwise
	}
	return err
}

// A link must not outlive what it was made for: when an account changes what it is, or what
// protects it, the links for it and those it made go in the same transaction (ADR 0018).
const (
	// Every link for the account ?1 or made by it.
	dropLinks = "DELETE FROM links WHERE (account_id = ?1 OR created_by = ?1)"
	// The same, but only if ?2 is a new role. It has to run before the role is changed.
	dropLinksOfNewRole = dropLinks + " AND (SELECT role FROM accounts WHERE id = ?1) != ?2"
	// The server command makes a link that names the account as its own maker. It stays, so
	// that the order of two commands does not matter.
	keepsOwnLink = " AND account_id IS NOT created_by"
)

type row interface{ Scan(...any) error }

func scanAccount(r row, more ...any) (storage.Account, error) {
	var a storage.Account
	var created int64
	var disabled sql.NullInt64
	var login int
	err := r.Scan(append([]any{&a.ID, &a.Email, &a.Name, &a.PasswordHash, &a.Role, &a.Language, &a.Theme, &login, &created, &disabled}, more...)...)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Account{}, storage.ErrNotFound
	}
	a.PasskeyLogin = login == 1
	a.CreatedAt = unix(created)
	if disabled.Valid {
		a.DisabledAt = unix(disabled.Int64)
	}
	return a, err
}

func unix(seconds int64) time.Time { return time.Unix(seconds, 0).UTC() }

// Account loads one account by its ID.
func (s *Store) Account(ctx context.Context, id string) (storage.Account, error) {
	return scanAccount(s.db.QueryRowContext(ctx, "SELECT "+accountColumns+" FROM accounts a WHERE a.id = ?", id))
}

// AccountByEmail loads one account by its sign-in name.
func (s *Store) AccountByEmail(ctx context.Context, email string) (storage.Account, error) {
	return scanAccount(s.db.QueryRowContext(ctx, "SELECT "+accountColumns+" FROM accounts a WHERE a.email = ?", email))
}

// guarded explains why a statement on one account changed nothing: there is no
// such account, or it is the owner.
func (s *Store) guarded(ctx context.Context, id string, res sql.Result) error {
	err := changed(res, storage.ErrOwner)
	if errors.Is(err, storage.ErrOwner) {
		if _, missing := s.Account(ctx, id); missing != nil {
			return missing
		}
	}
	return err
}

// SetRole changes what an account may do.
func (s *Store) SetRole(ctx context.Context, id, role string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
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
	return tx.Commit()
}

// HandOver makes an active admin the owner and the owner an admin.
func (s *Store) HandOver(ctx context.Context, from, to string, keep []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The owner first, so that there is room for the next one: one index allows only one.
	res, err := tx.ExecContext(ctx,
		`UPDATE accounts SET role = 'admin' WHERE id = ?1 AND role = 'owner'
		 AND EXISTS (SELECT 1 FROM accounts t WHERE t.id = ?2 AND t.role = 'admin' AND t.disabled_at IS NULL)`, from, to)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrHandOver); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE accounts SET role = 'owner' WHERE id = ?", to); err != nil {
		return err
	}
	// A new role ends the sessions of whoever has it.
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ? AND token_hash IS NOT ?", from, keep); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ?", to); err != nil {
		return err
	}
	for _, id := range []string{from, to} {
		if _, err := tx.ExecContext(ctx, dropLinks, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// MakeOwner names the owner. The previous one becomes an admin.
func (s *Store) MakeOwner(ctx context.Context, id string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Writing first takes the lock before anything is read.
	if _, err := tx.ExecContext(ctx,
		"DELETE FROM sessions WHERE account_id IN (SELECT id FROM accounts WHERE role = 'owner' AND id != ?)", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM links WHERE (account_id IN (SELECT id FROM accounts WHERE role = 'owner' AND id != ?1)
		OR created_by IN (SELECT id FROM accounts WHERE role = 'owner' AND id != ?1))`+keepsOwnLink, id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE accounts SET role = 'admin' WHERE role = 'owner' AND id != ?", id); err != nil {
		return err
	}
	var disabled sql.NullInt64
	var role string
	if err := tx.QueryRowContext(ctx, "SELECT role, disabled_at FROM accounts WHERE id = ?", id).Scan(&role, &disabled); errors.Is(err, sql.ErrNoRows) {
		return storage.ErrNotFound
	} else if err != nil {
		return err
	}
	if disabled.Valid {
		return storage.ErrHandOver
	}
	if role != storage.RoleOwner {
		if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ?", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, dropLinks+keepsOwnLink, id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM form_access WHERE account_id = ?", id); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE accounts SET role = 'owner' WHERE id = ?", id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// Disable stops an account from signing in and ends its sessions.
func (s *Store) Disable(ctx context.Context, id string, at time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx,
		"UPDATE accounts SET disabled_at = COALESCE(disabled_at, ?) WHERE id = ? AND role != 'owner'", at.Unix(), id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		tx.Rollback()
		if err != nil {
			return err
		}
		return s.guarded(ctx, id, res)
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ?", id); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, dropLinks, id); err != nil {
		return err
	}
	return tx.Commit()
}

// Enable lets a disabled account sign in again.
func (s *Store) Enable(ctx context.Context, id string) error {
	res, err := s.db.ExecContext(ctx, "UPDATE accounts SET disabled_at = NULL WHERE id = ?", id)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// SetPassword replaces the password hash and ends the other sessions.
func (s *Store) SetPassword(ctx context.Context, id, hash string, keep []byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, "UPDATE accounts SET password_hash = ? WHERE id = ?", hash, id)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrNotFound); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "DELETE FROM links WHERE account_id = ? AND purpose = 'reset'", id); err != nil {
		return err
	}
	// IS NOT, because "!=" is never true against a nil value to keep.
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ? AND token_hash IS NOT ?", id, keep); err != nil {
		return err
	}
	return tx.Commit()
}

// CreateSession saves a session for an active account.
func (s *Store) CreateSession(ctx context.Context, x storage.Session) error {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO sessions (token_hash, account_id, stage, device, created_at, last_seen_at, verified_at, expires_at)
		 SELECT ?, id, ?, ?, ?, ?, ?, ? FROM accounts WHERE id = ? AND disabled_at IS NULL`,
		x.TokenHash, x.Stage, x.Device, x.CreatedAt.Unix(), x.LastSeenAt.Unix(), x.VerifiedAt.Unix(), x.ExpiresAt.Unix(), x.AccountID)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

const sessionColumns = "s.token_hash, s.account_id, s.stage, s.device, s.created_at, s.last_seen_at, s.verified_at, s.expires_at"

type sessionRow struct {
	storage.Session
	created, seen, verified, expires int64
}

func (r *sessionRow) targets() []any {
	return []any{&r.TokenHash, &r.AccountID, &r.Stage, &r.Device, &r.created, &r.seen, &r.verified, &r.expires}
}

func (r *sessionRow) session() storage.Session {
	r.CreatedAt, r.LastSeenAt, r.VerifiedAt, r.ExpiresAt = unix(r.created), unix(r.seen), unix(r.verified), unix(r.expires)
	return r.Session
}

// Session loads a session together with its account.
func (s *Store) Session(ctx context.Context, tokenHash []byte) (storage.Session, storage.Account, error) {
	var x sessionRow
	row := s.db.QueryRowContext(ctx,
		"SELECT "+accountColumns+", "+sessionColumns+
			" FROM sessions s JOIN accounts a ON a.id = s.account_id WHERE s.token_hash = ?", tokenHash)
	a, err := scanAccount(row, x.targets()...)
	if err != nil {
		return storage.Session{}, storage.Account{}, err
	}
	return x.session(), a, nil
}

// Sessions lists the sessions of one account.
func (s *Store) Sessions(ctx context.Context, accountID string) ([]storage.Session, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT "+sessionColumns+" FROM sessions s WHERE s.account_id = ? ORDER BY s.last_seen_at DESC, s.created_at DESC", accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Session
	for rows.Next() {
		var x sessionRow
		if err := rows.Scan(x.targets()...); err != nil {
			return nil, err
		}
		out = append(out, x.session())
	}
	return out, rows.Err()
}

// TouchSession notes that a session was used.
func (s *Store) TouchSession(ctx context.Context, tokenHash []byte, now time.Time) error {
	_, err := s.db.ExecContext(ctx, "UPDATE sessions SET last_seen_at = ? WHERE token_hash = ?", now.Unix(), tokenHash)
	return err
}

// ConfirmSession notes that the person proved who they are again.
func (s *Store) ConfirmSession(ctx context.Context, tokenHash []byte, at time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE sessions SET verified_at = ? WHERE token_hash = ? AND stage = 'full'", at.Unix(), tokenHash)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// DeleteSession ends one session of an account.
func (s *Store) DeleteSession(ctx context.Context, accountID string, tokenHash []byte) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ? AND token_hash = ?", accountID, tokenHash)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// DeleteSessions signs an account out everywhere, or everywhere else.
func (s *Store) DeleteSessions(ctx context.Context, accountID string, keep []byte) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE account_id = ? AND token_hash IS NOT ?", accountID, keep)
	return err
}

// PurgeSessions removes sessions nobody can use any more.
func (s *Store) PurgeSessions(ctx context.Context, now, idleSince time.Time) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM sessions WHERE expires_at <= ? OR last_seen_at < ?", now.Unix(), idleSince.Unix())
	return err
}

// SetPasskeyLogin switches the sign-in with a key alone for one account.
func (s *Store) SetPasskeyLogin(ctx context.Context, id string, on bool) error {
	res, err := s.db.ExecContext(ctx, "UPDATE accounts SET passkey_login = ? WHERE id = ?", on, id)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}
