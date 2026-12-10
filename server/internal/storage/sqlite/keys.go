package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	sqlite3 "github.com/mattn/go-sqlite3"

	"github.com/giordano137/leaveword/server/internal/storage"
)

// AddKey is one statement, so that two requests cannot both add the first key.
func (s *Store) AddKey(ctx context.Context, k storage.Key, onlyFirst bool) error {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO keys (id, account_id, name, data, created_at)
		 SELECT ?1, ?2, ?3, ?4, ?5 WHERE NOT ?6 OR NOT EXISTS (SELECT 1 FROM keys WHERE account_id = ?2)`,
		k.ID, k.AccountID, k.Name, k.Data, k.CreatedAt.Unix(), onlyFirst)
	var se sqlite3.Error
	if errors.As(err, &se) && se.ExtendedCode == sqlite3.ErrConstraintPrimaryKey {
		return storage.ErrExists
	}
	if err != nil {
		return err
	}
	return changed(res, storage.ErrExists)
}

// Keys lists the keys of one account.
func (s *Store) Keys(ctx context.Context, accountID string) ([]storage.Key, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT id, name, data, created_at, used_at FROM keys WHERE account_id = ? ORDER BY created_at, rowid", accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Key
	for rows.Next() {
		k := storage.Key{AccountID: accountID}
		var created int64
		var used sql.NullInt64
		if err := rows.Scan(&k.ID, &k.Name, &k.Data, &created, &used); err != nil {
			return nil, err
		}
		k.CreatedAt = unix(created)
		if used.Valid {
			k.UsedAt = unix(used.Int64)
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// UseKey stores the new state of a key after signing in.
func (s *Store) UseKey(ctx context.Context, accountID string, id, data []byte, at time.Time) error {
	res, err := s.db.ExecContext(ctx, "UPDATE keys SET data = ?, used_at = ? WHERE account_id = ? AND id = ?",
		data, at.Unix(), accountID, id)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// DeleteKey removes one key of an account.
func (s *Store) DeleteKey(ctx context.Context, accountID string, id []byte, keepOne bool) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// The write comes first, so the transaction holds the lock while it counts.
	res, err := tx.ExecContext(ctx, "DELETE FROM keys WHERE account_id = ? AND id = ?", accountID, id)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrNotFound); err != nil {
		return err
	}
	var left int
	if err := tx.QueryRowContext(ctx, "SELECT COUNT(*) FROM keys WHERE account_id = ?", accountID).Scan(&left); err != nil {
		return err
	}
	if left == 0 {
		if keepOne {
			return storage.ErrLastKey // rolled back
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM recovery_codes WHERE account_id = ?", accountID); err != nil {
			return err
		}
		// A reset link of an admin was harmless as long as a key was asked for too.
		if _, err := tx.ExecContext(ctx, "DELETE FROM links WHERE account_id = ?"+keepsOwnLink, accountID); err != nil {
			return err
		}
		// Without a key the switch means nothing, and a key added later starts off.
		if _, err := tx.ExecContext(ctx, "UPDATE accounts SET passkey_login = 0 WHERE id = ?", accountID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// RemoveSecondFactor is the last resort of the operator.
func (s *Store) RemoveSecondFactor(ctx context.Context, accountID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, table := range []string{"keys", "recovery_codes", "sessions"} {
		if _, err := tx.ExecContext(ctx, "DELETE FROM "+table+" WHERE account_id = ?", accountID); err != nil {
			return err
		}
	}
	if _, err := tx.ExecContext(ctx, "UPDATE accounts SET passkey_login = 0 WHERE id = ?", accountID); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, dropLinks+keepsOwnLink, accountID); err != nil {
		return err
	}
	return tx.Commit()
}

// EndSessionsOfUnprotectedAdmins signs out owners and admins without a key.
func (s *Store) EndSessionsOfUnprotectedAdmins(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx,
		`DELETE FROM sessions WHERE account_id IN (
		   SELECT a.id FROM accounts a WHERE a.role IN ('owner', 'admin')
		     AND NOT EXISTS (SELECT 1 FROM keys k WHERE k.account_id = a.id))`)
	return err
}

// ReplaceRecoveryCodes stores a new set.
func (s *Store) ReplaceRecoveryCodes(ctx context.Context, accountID string, hashes [][]byte) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM recovery_codes WHERE account_id = ?", accountID); err != nil {
		return err
	}
	for _, h := range hashes {
		if _, err := tx.ExecContext(ctx, "INSERT INTO recovery_codes (account_id, code_hash) VALUES (?, ?)", accountID, h); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UseRecoveryCode consumes a code.
func (s *Store) UseRecoveryCode(ctx context.Context, accountID string, hash []byte) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM recovery_codes WHERE account_id = ? AND code_hash = ?", accountID, hash)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// RecoveryCodesLeft counts the unused codes.
func (s *Store) RecoveryCodesLeft(ctx context.Context, accountID string) (int, error) {
	var n int
	err := s.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM recovery_codes WHERE account_id = ?", accountID).Scan(&n)
	return n, err
}

// SetChallenge replaces the open challenge of a session.
func (s *Store) SetChallenge(ctx context.Context, tokenHash, challenge []byte) error {
	res, err := s.db.ExecContext(ctx, "UPDATE sessions SET challenge = ? WHERE token_hash = ?", challenge, tokenHash)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// TakeChallenge hands out a challenge once.
func (s *Store) TakeChallenge(ctx context.Context, tokenHash []byte) ([]byte, error) {
	var challenge []byte
	err := s.db.QueryRowContext(ctx,
		"SELECT challenge FROM sessions WHERE token_hash = ? AND challenge IS NOT NULL", tokenHash).Scan(&challenge)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	// Of two parallel requests only the one that clears it gets it.
	res, err := s.db.ExecContext(ctx,
		"UPDATE sessions SET challenge = NULL WHERE token_hash = ? AND challenge = ?", tokenHash, challenge)
	if err != nil {
		return nil, err
	}
	return challenge, changed(res, storage.ErrNotFound)
}

// SetLoginChallenge keeps a challenge for a sign-in without a session.
func (s *Store) SetLoginChallenge(ctx context.Context, idHash, challenge []byte, now, expires time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// What was never answered goes with the next one, so the table stays as small as the time allows.
	if _, err := tx.ExecContext(ctx, "DELETE FROM login_challenges WHERE expires_at <= ?", now.Unix()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO login_challenges (id_hash, data, expires_at) VALUES (?, ?, ?)",
		idHash, challenge, expires.Unix()); err != nil {
		return err
	}
	return tx.Commit()
}

// TakeLoginChallenge hands out a challenge once.
func (s *Store) TakeLoginChallenge(ctx context.Context, idHash []byte, now time.Time) ([]byte, error) {
	var challenge []byte
	// One statement: of two parallel requests only one gets a row back.
	err := s.db.QueryRowContext(ctx,
		"DELETE FROM login_challenges WHERE id_hash = ? AND expires_at > ? RETURNING data", idHash, now.Unix()).Scan(&challenge)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, storage.ErrNotFound
	}
	return challenge, err
}
