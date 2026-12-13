package storage

import (
	"context"
	"time"
)

// Boxes of the inbox. Starred spans open and done.
const (
	BoxOpen    = "open"
	BoxDone    = "done"
	BoxStarred = "starred"
	BoxSpam    = "spam"
)

// Filter selects submissions of one form, newest first.
type Filter struct {
	Box    string
	Intent string // empty for all
	Page   string // empty for all
	Search string // in message and email address, ignoring case
	After  int64  // only older than this ID, 0 starts at the newest
	Limit  int
}

// Reader is the account that looks, for what counts as unread.
type Reader struct {
	AccountID string
	Since     time.Time // earlier submissions are never unread (decision 0016)
}

// Item is a submission in the inbox. Suspect means it counts as spam.
type Item struct {
	Stored
	Done        bool
	Starred     bool
	Unread      bool
	Note        string
	NoteVersion int
}

// Change names what to alter, nil fields stay.
type Change struct {
	Done, Starred, Spam *bool
	Note                *string
	NoteVersion         int // of the note that was read, else ErrChanged
}

// Inbox is the part of Store about reading and handling submissions. Every
// call names the form, so an ID of another form is not found.
type Inbox interface {
	Query(ctx context.Context, formID string, r Reader, f Filter) (items []Item, more bool, err error)
	// Pages lists the addresses submissions came from, spam left out.
	Pages(ctx context.Context, formID string) ([]string, error)
	// Unread counts open submissions the reader has not opened, per form.
	Unread(ctx context.Context, r Reader) (map[string]int, error)
	// Change returns the item as it is afterwards. A change to spam starts the
	// time after which spam is deleted.
	Change(ctx context.Context, formID string, id int64, r Reader, c Change, now time.Time) (Item, error)
	MarkRead(ctx context.Context, formID string, id int64, accountID string) error
	// ClearEmail removes the address of one submission and keeps the rest,
	// also from what the search looks through. See ErrNotErased.
	ClearEmail(ctx context.Context, formID string, id int64) error
	// DeleteSubmission removes the text for good, see ErrNotErased.
	DeleteSubmission(ctx context.Context, formID string, id int64) error
}
