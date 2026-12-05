// Package storage says what quietform keeps and what a database has to do for
// it. It knows no database itself; each one is a package below this one and has
// to pass storagetest (ADR 0014).
package storage

import (
	"context"
	"errors"
	"time"

	"github.com/giordano137/quietform/server/internal/design"
	"github.com/giordano137/quietform/server/internal/submission"
)

// MaxSuspects bounds the suspected spam kept per form.
const MaxSuspects = 500

// ErrNotFound is returned when a form or logo does not exist.
var ErrNotFound = errors.New("not found")

// Form is what a website embeds.
type Form struct {
	ID      string
	Name    string
	Origins []string
	Options submission.Options
	// What was published. Set by Form, ignored by CreateForm.
	Design   design.Design
	LogoHash string // empty without a logo
}

// Stored is a submission as it was saved.
type Stored struct {
	submission.Submission
	ID        int64
	FormID    string
	CreatedAt time.Time // to the second, in UTC
	Suspect   bool
}

// Store is what a database has to offer. Times are kept to the second.
type Store interface {
	Accounts
	Keys

	CreateForm(ctx context.Context, f Form) error
	// Form returns ErrNotFound for an unknown ID.
	Form(ctx context.Context, id string) (Form, error)

	// Add saves a submission that has already been validated. It fails for an
	// unknown form. Suspected spam is dropped, without an error, once a form
	// holds MaxSuspects of it.
	Add(ctx context.Context, formID string, in submission.Submission, now time.Time, suspect bool) error
	// List returns the submissions of one form, newest first.
	List(ctx context.Context, formID string) ([]Stored, error)

	// Publish makes a design what visitors see. It replaces the earlier design
	// and logo, and the roles unless they are nil. It returns ErrNotFound for
	// an unknown form.
	Publish(ctx context.Context, formID string, in design.Input) error
	// Logo returns the published logo, or ErrNotFound if the hash does not match.
	Logo(ctx context.Context, formID, hash string) (design.Logo, error)
	// SetRetention sets after how many months submissions are deleted. Zero
	// keeps them. It returns ErrNotFound for an unknown form.
	SetRetention(ctx context.Context, formID string, months int) error

	// PurgeSuspects deletes suspected spam received before the given time.
	// PurgeExpired deletes what is older than the retention of its form. Both
	// also remove the old content from whatever the database keeps besides its
	// tables, such as a log, as far as the database allows.
	PurgeSuspects(ctx context.Context, before time.Time) error
	PurgeExpired(ctx context.Context, now time.Time) error

	// Secret returns the random 32 byte key of that name and creates it on
	// first use. It stays the same across restarts.
	Secret(ctx context.Context, name string) ([]byte, error)

	Close() error
}
