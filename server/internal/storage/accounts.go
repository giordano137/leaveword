package storage

import (
	"context"
	"errors"
	"time"
)

// Roles of an account (ADR 0003).
const (
	RoleAdmin  = "admin"
	RoleEditor = "editor"
	RoleViewer = "viewer"
)

// Stages of a session (ADR 0015).
const (
	StagePassword = "password" // the second step is still missing
	StageFull     = "full"
)

var (
	// ErrExists is returned when an email address is taken or an admin exists.
	ErrExists = errors.New("already exists")
	// ErrLastAdmin is returned when a change would leave no active admin.
	ErrLastAdmin = errors.New("the last active admin cannot be removed")
)

// Account is a person who may use the dashboard.
type Account struct {
	ID           string
	Email        string // the sign-in name, already normalised
	Name         string
	PasswordHash string
	Role         string
	Language     string // empty follows the browser
	Theme        string // empty follows the system
	CreatedAt    time.Time
	DisabledAt   time.Time // zero means active
}

// Session is one signed-in device. The value in the cookie is not stored.
type Session struct {
	TokenHash  []byte
	AccountID  string
	Stage      string
	Device     string // such as "Safari, macOS", never an address
	CreatedAt  time.Time
	LastSeenAt time.Time
	VerifiedAt time.Time // last time the person proved who they are
	ExpiresAt  time.Time // the end regardless of use
}

// Accounts is the part of Store about people and their sessions. Every check
// that guards a change happens atomically with it.
type Accounts interface {
	// CreateFirstAdmin saves an admin only while no admin exists, else ErrExists.
	CreateFirstAdmin(ctx context.Context, a Account) error
	// HasAdmin says whether setup is closed. A disabled admin counts.
	HasAdmin(ctx context.Context) (bool, error)
	// CreateAccount returns ErrExists for a taken email address.
	CreateAccount(ctx context.Context, a Account) error
	Account(ctx context.Context, id string) (Account, error)
	AccountByEmail(ctx context.Context, email string) (Account, error)

	// SetRole and Disable return ErrLastAdmin rather than leaving no active admin.
	SetRole(ctx context.Context, id, role string) error
	// Disable also ends all sessions of the account.
	Disable(ctx context.Context, id string, at time.Time) error
	Enable(ctx context.Context, id string) error
	// SetPassword also ends all sessions except the one to keep, which may be nil.
	SetPassword(ctx context.Context, id, hash string, keep []byte) error

	// CreateSession returns ErrNotFound for an unknown or disabled account.
	CreateSession(ctx context.Context, s Session) error
	// Session returns the session and its account. It does not judge expiry.
	Session(ctx context.Context, tokenHash []byte) (Session, Account, error)
	// Sessions of one account, last used first.
	Sessions(ctx context.Context, accountID string) ([]Session, error)
	TouchSession(ctx context.Context, tokenHash []byte, now time.Time) error
	// DeleteSession only ends a session of that account.
	DeleteSession(ctx context.Context, accountID string, tokenHash []byte) error
	// DeleteSessions ends all sessions except the one to keep, which may be nil.
	DeleteSessions(ctx context.Context, accountID string, keep []byte) error
	// PurgeSessions deletes what has expired or was last used before idleSince.
	PurgeSessions(ctx context.Context, now, idleSince time.Time) error
}
