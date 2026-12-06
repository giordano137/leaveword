package storage

import (
	"context"
	"errors"
	"time"
)

// ErrLastKey is returned when the last key of an account may not be removed.
var ErrLastKey = errors.New("the last key cannot be removed")

// Key is a passkey or security key of an account.
type Key struct {
	ID        []byte // the credential ID chosen by the authenticator
	AccountID string
	Name      string
	Data      []byte // what is needed to check the key, only auth reads it
	CreatedAt time.Time
	UsedAt    time.Time // zero if never used to sign in
}

// Keys is the part of Store about second factors.
type Keys interface {
	// AddKey returns ErrExists for a known key, and with onlyFirst also if the
	// account already has one. The check is atomic.
	AddKey(ctx context.Context, k Key, onlyFirst bool) error
	// Keys of one account, oldest first.
	Keys(ctx context.Context, accountID string) ([]Key, error)
	// UseKey stores what signing in changed.
	UseKey(ctx context.Context, accountID string, id, data []byte, at time.Time) error
	// DeleteKey removes one key. With keepOne it returns ErrLastKey rather than
	// removing the last. Without keys left the recovery codes are deleted too.
	DeleteKey(ctx context.Context, accountID string, id []byte, keepOne bool) error
	// RemoveSecondFactor deletes all keys, codes and sessions of an account.
	RemoveSecondFactor(ctx context.Context, accountID string) error

	// EndSessionsOfUnprotectedAdmins signs out admins who have no key, for when
	// a second factor becomes required again.
	EndSessionsOfUnprotectedAdmins(ctx context.Context) error

	// ReplaceRecoveryCodes invalidates the earlier codes.
	ReplaceRecoveryCodes(ctx context.Context, accountID string, hashes [][]byte) error
	// UseRecoveryCode deletes the code, so it works once. ErrNotFound otherwise.
	UseRecoveryCode(ctx context.Context, accountID string, hash []byte) error
	RecoveryCodesLeft(ctx context.Context, accountID string) (int, error)

	// SetChallenge keeps what the server asked a key to sign with the session.
	SetChallenge(ctx context.Context, tokenHash, challenge []byte) error
	// TakeChallenge returns and removes it, so it is answered once. ErrNotFound
	// if there is none.
	TakeChallenge(ctx context.Context, tokenHash []byte) ([]byte, error)

	// SetLoginChallenge keeps what a key was asked to sign for a sign-in without a
	// session, until it expires. It also removes those that have expired.
	SetLoginChallenge(ctx context.Context, idHash, challenge []byte, now, expires time.Time) error
	// TakeLoginChallenge returns and removes it, so it is answered once. ErrNotFound
	// if there is none or it has expired.
	TakeLoginChallenge(ctx context.Context, idHash []byte, now time.Time) ([]byte, error)
}
