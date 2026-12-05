package storage

import (
	"context"
	"time"
)

// Purposes of a link.
const (
	LinkInvite = "invite"
	LinkReset  = "reset"
)

// Link lets someone create an account or set a new password, once. The value in
// the address is not stored.
type Link struct {
	TokenHash []byte
	Purpose   string
	AccountID string // of a reset
	Email     string
	Name      string   // of an invitation
	Role      string   // of an invitation
	FormIDs   []string // of an invitation
	CreatedBy string
	ExpiresAt time.Time
}

// Person is an account as admins see it.
type Person struct {
	Account
	FormIDs  []string
	Keys     int
	LastSeen time.Time // zero without a session
}

// People is the part of Store about managing other accounts.
type People interface {
	People(ctx context.Context) ([]Person, error)
	// SetAccess changes role and forms together and ends the sessions if the
	// role changes. ErrLastAdmin rather than leaving no active admin.
	SetAccess(ctx context.Context, id, role string, formIDs []string) error
	// DeleteAccount removes an account and what belongs to it.
	DeleteAccount(ctx context.Context, id string) error

	// CreateLink replaces an earlier link of the same purpose for the address.
	// An invitation for an address with an account is ErrExists.
	CreateLink(ctx context.Context, l Link) error
	// Links lists those still valid.
	Links(ctx context.Context, now time.Time) ([]Link, error)
	// Link returns a valid link, or ErrNotFound.
	Link(ctx context.Context, tokenHash []byte, now time.Time) (Link, error)
	DeleteLink(ctx context.Context, tokenHash []byte) error
	// AcceptInvitation consumes the link and creates the account with its
	// access, in one step.
	AcceptInvitation(ctx context.Context, tokenHash []byte, a Account, now time.Time) error
	// AcceptReset consumes the link, sets the password of an active account and
	// ends its sessions.
	AcceptReset(ctx context.Context, tokenHash []byte, passwordHash string, now time.Time) error
}
