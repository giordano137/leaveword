// Package storage says what leaveword keeps and what a database has to do for
// it. It knows no database itself; each one is a package below this one and has
// to pass storagetest (ADR 0014).
package storage

import (
	"context"
	"errors"
	"time"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/submission"
)

// ErrFull is returned when a form took as many messages as it may in 24 hours.
var ErrFull = errors.New("the form is full for now")

// MaxSuspects bounds the suspected spam kept per form.
const MaxSuspects = 500

// ErrChanged is returned when someone else changed it first.
var ErrChanged = errors.New("changed in the meantime")

// ErrNotErased says that something was deleted but its text is still in a log
// of the database. A later purge removes it.
var ErrNotErased = errors.New("deleted data is still in the log, the database is busy")

// Overview is a form with what the list of forms shows.
type Overview struct {
	Form
	Role     string    // what the account asked for was given on it, empty for all forms
	Open     int       // neither done nor suspected spam
	Latest   string    // the newest open message
	LatestAt time.Time // zero without one
}

// Forms is the part of Store about managing forms.
type Forms interface {
	// Overview lists all forms by name, or those given to an account.
	Overview(ctx context.Context, accountID string) ([]Overview, error)
	// UpdateForm stores the settings of f (name, websites, page, slug, links,
	// retention) if f.Version still matches, else ErrChanged. A slug another
	// form has is ErrExists. Options and design stay.
	UpdateForm(ctx context.Context, f Form) error
	// FormBySlug returns the ID of the form with that address, or ErrNotFound.
	FormBySlug(ctx context.Context, slug string) (string, error)
	// DeleteForm removes a form with its submissions and logo.
	DeleteForm(ctx context.Context, id string) error
	// Expiring counts the submissions a retention would delete now.
	Expiring(ctx context.Context, id string, months int, now time.Time) (int, error)

	// GrantForm gives an account a role on a form, or changes it.
	GrantForm(ctx context.Context, accountID, formID, role string) error
	// FormRole returns what an account was given on a form, empty if nothing.
	FormRole(ctx context.Context, accountID, formID string) (string, error)
}

// ErrNotFound is returned when a form or logo does not exist.
var ErrNotFound = errors.New("not found")

// Form is what a website embeds.
type Form struct {
	ID      string
	Name    string
	Origins []string
	Options submission.Options
	// Set by Form, ignored by CreateForm.
	RetentionMonths int    // 0 keeps
	PageEnabled     bool   // the form page of the server (ADR 0020)
	Slug            string // a chosen address of the page, empty for the ID
	ImprintURL      string // linked on the page, empty for none
	PrivacyURL      string
	Version         int // raised by every change of the settings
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
	Forms
	Inbox
	People
	Outbox

	CreateForm(ctx context.Context, f Form) error
	// Form returns ErrNotFound for an unknown ID.
	Form(ctx context.Context, id string) (Form, error)

	// Add saves a submission that has already been validated. It fails for an
	// unknown form. Suspected spam is dropped, without an error, once a form
	// holds MaxSuspects of it. A form that got daily messages in the 24 hours
	// before now keeps nothing and returns ErrFull, suspected or not. Zero means
	// no limit.
	Add(ctx context.Context, formID string, in submission.Submission, now time.Time, suspect bool, daily int) error
	// List returns the submissions of one form, newest first.
	List(ctx context.Context, formID string) ([]Stored, error)

	// Publish makes a design what visitors see. It replaces the earlier design
	// and logo, and the roles unless they are nil. It returns ErrNotFound for
	// an unknown form.
	Publish(ctx context.Context, formID string, in design.Input) error
	// Draft returns the unpublished design as it was saved, empty without one,
	// and the version of the design.
	Draft(ctx context.Context, formID string) (doc []byte, version int, err error)
	// SaveDraft replaces the draft, an empty one discards it. It returns the new
	// version, or ErrChanged if the version given is not the current one.
	SaveDraft(ctx context.Context, formID string, doc []byte, version int) (int, error)
	// PublishVersion is Publish, refused with ErrChanged if the design changed.
	PublishVersion(ctx context.Context, formID string, in design.Input, version int) error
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

	// Ping reports whether the database can be read.
	Ping(ctx context.Context) error

	Close() error
}
