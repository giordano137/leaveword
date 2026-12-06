package storagetest

import (
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

func outbox(t *testing.T, s storage.Store) {
	create(t, s, "a", "b")
	pending := func() []storage.Batch {
		t.Helper()
		got, err := s.Pending(ctx)
		must(t, err)
		return got
	}
	if got := pending(); len(got) != 0 {
		t.Fatalf("empty database: %+v", got)
	}

	add(t, s, "a", "one", start, false)
	add(t, s, "a", "two", start.Add(time.Minute), false)
	add(t, s, "b", "other", start.Add(2*time.Minute), false)
	add(t, s, "a", "buy now", start.Add(3*time.Minute), true) // suspected spam says nothing
	got := pending()
	if len(got) != 2 || got[0].FormID != "a" || got[0].Count != 2 || got[0].FormName != "Docs" ||
		got[0].Kind != storage.EventSubmissionCreated || !got[0].LastAt.Equal(start.Add(time.Minute)) ||
		got[1].FormID != "b" || got[1].Count != 1 {
		t.Fatalf("pending = %+v", got)
	}

	// What arrives while a batch is on its way stays for the next one.
	first := got[0]
	add(t, s, "a", "three", start.Add(4*time.Minute), false)
	must(t, s.Sent(ctx, first))
	got = pending()
	if len(got) != 2 || got[0].FormID != "b" || got[1].FormID != "a" || got[1].Count != 1 {
		t.Fatalf("after sending the first batch: %+v", got)
	}

	must(t, s.PurgeOutbox(ctx, start.Add(3*time.Minute)))
	if got := pending(); len(got) != 1 || got[0].FormID != "a" {
		t.Errorf("after the purge: %+v", got)
	}

	// An ID is never used twice, not even once everything has been sent. The
	// webhook names a message by it and receivers drop what they have seen.
	all := pending()
	var last int64
	for _, b := range all {
		last = max(last, b.LastID)
		must(t, s.Sent(ctx, b))
	}
	add(t, s, "b", "later", start.Add(5*time.Minute), false)
	if got := pending(); len(got) != 1 || got[0].LastID <= last {
		t.Errorf("after sending everything: %+v, the last ID before was %d", got, last)
	}
	must(t, s.Sent(ctx, pending()[0]))
	add(t, s, "a", "again", start.Add(6*time.Minute), false)

	must(t, s.DeleteForm(ctx, "a"))
	if got := pending(); len(got) != 0 {
		t.Errorf("a deleted form leaves events: %+v", got)
	}
}
