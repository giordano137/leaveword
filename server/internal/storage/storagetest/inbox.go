package storagetest

import (
	"slices"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

func inbox(t *testing.T, s storage.Store) {
	create(t, s, "f", "other")
	must(t, s.CreateFirstOwner(ctx, account("ada", "")))
	reader := storage.Reader{AccountID: "ada", Since: start}
	put := func(formID, intent, message, email, page string, at time.Time, suspect bool) {
		must(t, s.Add(ctx, formID, submission.Submission{Intent: intent, Message: message, Email: email, Page: page}, at, suspect, 0))
	}
	put("f", "idea", "Änderung 100% nötig", "", "https://a.example/x", start.Add(-time.Hour), false) // 1, before the account
	put("f", "wish", "second", "Mara@Example.org", "https://a.example/y", start, false)              // 2
	put("f", "idea", "third", "", "https://a.example/x", start, false)                               // 3
	put("f", "idea", "buy now", "", "https://a.example/z", start, true)                              // 4
	put("other", "idea", "elsewhere", "", "https://b.example/", start, false)                        // 5

	ids := func(f storage.Filter) []int64 {
		if f.Box == "" {
			f.Box = storage.BoxOpen
		}
		if f.Limit == 0 {
			f.Limit = 10
		}
		items, _, err := s.Query(ctx, "f", reader, f)
		must(t, err)
		out := []int64{}
		for _, it := range items {
			out = append(out, it.ID)
		}
		return out
	}
	for name, c := range map[string]struct {
		filter storage.Filter
		want   []int64
	}{
		"open":             {storage.Filter{}, []int64{3, 2, 1}},
		"spam":             {storage.Filter{Box: storage.BoxSpam}, []int64{4}},
		"intent":           {storage.Filter{Intent: "idea"}, []int64{3, 1}},
		"page":             {storage.Filter{Page: "https://a.example/y"}, []int64{2}},
		"case of umlauts":  {storage.Filter{Search: "änderung"}, []int64{1}},
		"percent is text":  {storage.Filter{Search: "100%"}, []int64{1}},
		"underscore":       {storage.Filter{Search: "_"}, []int64{}},
		"email":            {storage.Filter{Search: "mara@"}, []int64{2}},
		"after":            {storage.Filter{After: 3}, []int64{2, 1}},
		"page and nothing": {storage.Filter{Page: "https://b.example/"}, []int64{}},
	} {
		if got := ids(c.filter); !slices.Equal(got, c.want) {
			t.Errorf("%s: %v, want %v", name, got, c.want)
		}
	}
	if items, more, err := s.Query(ctx, "f", reader, storage.Filter{Box: storage.BoxOpen, Limit: 2}); err != nil || !more || len(items) != 2 ||
		!items[0].Unread || items[0].Done {
		t.Errorf("first page: %+v, %v, %v", items, more, err)
	}
	if pages, err := s.Pages(ctx, "f"); err != nil || !slices.Equal(pages, []string{"https://a.example/x", "https://a.example/y"}) {
		t.Errorf("pages: %v, %v", pages, err)
	}

	// What came before the account is not unread.
	count := func() int {
		n, err := s.Unread(ctx, reader)
		must(t, err)
		return n["f"]
	}
	if n := count(); n != 2 {
		t.Errorf("unread = %d", n)
	}
	must(t, s.MarkRead(ctx, "f", 3, "ada"), s.MarkRead(ctx, "f", 3, "ada"))
	if n := count(); n != 1 {
		t.Errorf("after reading: %d", n)
	}
	want(t, "read across forms", s.MarkRead(ctx, "f", 5, "ada"), storage.ErrNotFound)

	yes, no, note := true, false, "call back"
	it, err := s.Change(ctx, "f", 2, reader, storage.Change{Done: &yes, Starred: &yes, Note: &note}, start)
	if err != nil || !it.Done || !it.Starred || it.Note != note || it.NoteVersion != 1 {
		t.Fatalf("change: %+v, %v", it, err)
	}
	_, err = s.Change(ctx, "f", 2, reader, storage.Change{Note: &note, Done: &no}, start)
	want(t, "stale note", err, storage.ErrChanged)
	if got := ids(storage.Filter{Box: storage.BoxDone}); !slices.Equal(got, []int64{2}) {
		t.Errorf("a refused change was half applied: %v", got)
	}
	_, err = s.Change(ctx, "f", 5, reader, storage.Change{Done: &yes}, start)
	want(t, "change across forms", err, storage.ErrNotFound)
	want(t, "delete across forms", s.DeleteSubmission(ctx, "f", 5), storage.ErrNotFound)

	// The address goes, the text and the note stay, and the search forgets it.
	want(t, "clear across forms", s.ClearEmail(ctx, "f", 5), storage.ErrNotFound)
	must(t, s.ClearEmail(ctx, "f", 2), s.ClearEmail(ctx, "f", 3))
	if got := ids(storage.Filter{Search: "mara@"}); len(got) != 0 {
		t.Errorf("search still finds the address: %v", got)
	}
	if got := ids(storage.Filter{Box: storage.BoxDone, Search: "second"}); !slices.Equal(got, []int64{2}) {
		t.Errorf("search for the text: %v", got)
	}
	if items, _, err := s.Query(ctx, "f", reader, storage.Filter{Box: storage.BoxDone, Limit: 10, Search: "second"}); err != nil || len(items) != 1 ||
		items[0].Email != "" || items[0].Note != note || items[0].Message != "second" {
		t.Errorf("after clearing: %+v, %v", items, err)
	}

	// Marking something old as spam does not delete it at the next purge.
	_, err = s.Change(ctx, "f", 1, reader, storage.Change{Spam: &yes}, start.Add(48*time.Hour))
	must(t, err, s.PurgeSuspects(ctx, start.Add(24*time.Hour)))
	if got := ids(storage.Filter{Box: storage.BoxSpam}); !slices.Equal(got, []int64{1}) {
		t.Errorf("spam after purging: %v, want the one marked later", got)
	}
	_, err = s.Change(ctx, "f", 1, reader, storage.Change{Spam: &no}, start)
	must(t, err, s.DeleteSubmission(ctx, "f", 3))
	if got := ids(storage.Filter{}); !slices.Equal(got, []int64{1}) {
		t.Errorf("open: %v", got)
	}
}
