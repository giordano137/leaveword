package storage

import (
	"context"
	"time"
)

// Kinds of events. They are part of the webhook contract (docs/webhooks.md).
const EventSubmissionCreated = "submission.created"

// Batch is what has happened to one form since the last time it was sent.
type Batch struct {
	FormID   string
	FormName string
	Kind     string
	Count    int
	LastID   int64     // Sent needs it to remove exactly what was counted
	LastAt   time.Time // of the newest event
}

// Outbox keeps events until they are sent. Events carry no message text.
type Outbox interface {
	// Pending groups the events not yet sent by form and kind, oldest first.
	Pending(ctx context.Context) ([]Batch, error)
	// Sent removes the events of a batch, those up to and including LastID.
	// Newer events stay.
	Sent(ctx context.Context, b Batch) error
	// PurgeOutbox removes events created before the given time, sent or not, so
	// that an unreachable receiver or no receiver at all does not fill the file.
	PurgeOutbox(ctx context.Context, before time.Time) error
}
