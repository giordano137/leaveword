package storage

import (
	"context"
	"errors"
	"time"
)

// Roles of an account (ADR 0022). There is one owner, who stays until they
// hand over.
const (
	RoleOwner  = "owner"
	RoleAdmin  = "admin"
	RoleMember = "member"
)

// What a member is given on one form. FormManager is kept for later and is not
// handed out.
const (
	FormEditor  = "editor"
	FormViewer  = "viewer"
	FormManager = "manager"
)

// Stages of a session (ADR 0015).
const (
	StagePassword = "password" // the second step is still missing
	StageFull     = "full"
)

var (
	// ErrExists is returned when an email address is taken or an owner exists.
	ErrExists = errors.New("already exists")
	// ErrOwner is returned when a change would touch the owner. They hand over
	// first, or the server command names a new one.
	ErrOwner = errors.New("the owner cannot be changed, disabled or deleted")
	// ErrHandOver is returned when the owner would hand over to someone who is
	// not an active admin.
	ErrHandOver = errors.New("ownership goes to an active admin")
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
	// PasskeyLogin lets a key sign in without the password. Off unless the person turned it on.
	PasskeyLogin bool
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
//
// Links die with what they were made for (ADR 0018). A new role, Disable and
// RemoveSecondFactor remove the links for the account and those it made,
// SetPassword and the loss of the last key its reset links. A link that names
// the account as its own maker comes from the server command and survives
// MakeOwner, RemoveSecondFactor and DeleteKey.
type Accounts interface {
	// CreateFirstOwner saves the owner only while there is none, else ErrExists.
	CreateFirstOwner(ctx context.Context, a Account) error
	// HasOwner says whether setup is closed.
	HasOwner(ctx context.Context) (bool, error)
	// CreateAccount returns ErrExists for a taken email address.
	CreateAccount(ctx context.Context, a Account) error
	Account(ctx context.Context, id string) (Account, error)
	AccountByEmail(ctx context.Context, email string) (Account, error)

	// SetRole and Disable return ErrOwner for the owner. Nobody becomes owner
	// through SetRole, see HandOver.
	SetRole(ctx context.Context, id, role string) error
	// HandOver makes an active admin the owner and the owner an admin. The
	// sessions of the new owner end, those of the old one except the one to
	// keep, which may be nil. It returns ErrHandOver if from is not the owner
	// or to is not an active admin.
	HandOver(ctx context.Context, from, to string, keep []byte) error
	// MakeOwner names the owner without asking who it is now. It is for the
	// server command. The account has to exist and be active.
	MakeOwner(ctx context.Context, id string) error
	// Disable also ends all sessions of the account.
	Disable(ctx context.Context, id string, at time.Time) error
	Enable(ctx context.Context, id string) error
	// SetPasskeyLogin switches whether a key signs in without the password. It is
	// switched off again when the last key of the account goes.
	SetPasskeyLogin(ctx context.Context, id string, on bool) error
	// SetPassword also ends all sessions except the one to keep, which may be nil.
	SetPassword(ctx context.Context, id, hash string, keep []byte) error

	// CreateSession returns ErrNotFound for an unknown or disabled account.
	CreateSession(ctx context.Context, s Session) error
	// Session returns the session and its account. It does not judge expiry.
	Session(ctx context.Context, tokenHash []byte) (Session, Account, error)
	// Sessions of one account, last used first.
	Sessions(ctx context.Context, accountID string) ([]Session, error)
	TouchSession(ctx context.Context, tokenHash []byte, now time.Time) error
	// ConfirmSession notes that the person proved who they are again, for the
	// changes that ask for a recent sign-in. It returns ErrNotFound for a
	// session that does not exist or is not a full one.
	ConfirmSession(ctx context.Context, tokenHash []byte, at time.Time) error
	// DeleteSession only ends a session of that account.
	DeleteSession(ctx context.Context, accountID string, tokenHash []byte) error
	// DeleteSessions ends all sessions except the one to keep, which may be nil.
	DeleteSessions(ctx context.Context, accountID string, keep []byte) error
	// PurgeSessions deletes what has expired or was last used before idleSince.
	PurgeSessions(ctx context.Context, now, idleSince time.Time) error
}
