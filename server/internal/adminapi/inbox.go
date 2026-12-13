package adminapi

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/giordano137/leaveword/server/internal/storage"
)

const (
	pageSize  = 30
	maxSearch = 200
	maxNote   = 5000
)

// reader is who looks: unread starts with the creation of the account.
func reader(a storage.Account) storage.Reader {
	return storage.Reader{AccountID: a.ID, Since: a.CreatedAt}
}

// item is a submission as the dashboard gets it. All text in it comes from
// strangers and must be shown as text.
type item struct {
	ID          int64     `json:"id"`
	Intent      string    `json:"intent"`
	Message     string    `json:"message"`
	Role        string    `json:"role"`
	Email       string    `json:"email"`
	Page        string    `json:"page"`
	CreatedAt   time.Time `json:"createdAt"`
	Unread      bool      `json:"unread"`
	Done        bool      `json:"done"`
	Spam        bool      `json:"spam"`
	Starred     bool      `json:"starred"`
	Note        string    `json:"note"`
	NoteVersion int       `json:"noteVersion"`
}

func toItem(x storage.Item) item {
	return item{x.ID, x.Intent, x.Message, x.Role, x.Email, x.Page, x.CreatedAt, x.Unread, x.Done, x.Suspect, x.Starred, x.Note, x.NoteVersion}
}

func (a *API) inbox(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account, f storage.Form) {
	q := r.URL.Query()
	filter := storage.Filter{Box: q.Get("box"), Intent: q.Get("intent"), Page: q.Get("page"),
		Search: strings.TrimSpace(q.Get("search")), Limit: pageSize}
	if filter.Box == "" {
		filter.Box = storage.BoxOpen
	}
	var err error
	if after := q.Get("after"); after != "" {
		filter.After, err = strconv.ParseInt(after, 10, 64)
	}
	switch filter.Box {
	case storage.BoxOpen, storage.BoxDone, storage.BoxStarred, storage.BoxSpam:
	default:
		err = errors.New("box")
	}
	if err != nil || filter.After < 0 || utf8.RuneCountInString(filter.Search) > maxSearch {
		reply(w, http.StatusUnprocessableEntity, "invalid_filter")
		return
	}
	found, more, err := a.Store.Query(r.Context(), f.ID, reader(account), filter)
	if err != nil {
		a.fail(w, "read inbox", err)
		return
	}
	out := []item{}
	for _, x := range found {
		out = append(out, toItem(x))
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "more": more})
}

func (a *API) pages(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	pages, err := a.Store.Pages(r.Context(), f.ID)
	if err != nil {
		a.fail(w, "list pages", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": append([]string{}, pages...)})
}

// submissionID reads the ID of the path, 0 matches nothing.
func submissionID(r *http.Request) int64 {
	id, err := strconv.ParseInt(r.PathValue("sid"), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

// done answers a change of one submission that has no content to return.
func (a *API) done(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_submission")
	case errors.Is(err, storage.ErrChanged):
		reply(w, http.StatusConflict, "changed_meanwhile")
	case err != nil:
		a.fail(w, what, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *API) markRead(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account, f storage.Form) {
	a.done(w, "mark read", a.Store.MarkRead(r.Context(), f.ID, submissionID(r), account.ID))
}

func (a *API) changeSubmission(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account, f storage.Form) {
	var in struct {
		Done        *bool   `json:"done"`
		Starred     *bool   `json:"starred"`
		Spam        *bool   `json:"spam"`
		Note        *string `json:"note"`
		NoteVersion int     `json:"noteVersion"`
	}
	// A character takes at most 12 bytes in JSON.
	if !decode(w, r, maxNote*12+1024, &in) {
		return
	}
	if in.Note != nil && (utf8.RuneCountInString(*in.Note) > maxNote || strings.ContainsFunc(*in.Note, func(c rune) bool {
		return unicode.IsControl(c) && c != '\n' && c != '\t' && c != '\r'
	})) {
		reply(w, http.StatusUnprocessableEntity, "invalid_note")
		return
	}
	x, err := a.Store.Change(r.Context(), f.ID, submissionID(r), reader(account),
		storage.Change{Done: in.Done, Starred: in.Starred, Spam: in.Spam, Note: in.Note, NoteVersion: in.NoteVersion}, a.Auth.Now())
	if err != nil {
		a.done(w, "change submission", err)
		return
	}
	writeJSON(w, http.StatusOK, toItem(x))
}

// clearEmail takes the address off a submission and leaves the text and the note.
func (a *API) clearEmail(w http.ResponseWriter, r *http.Request, s storage.Session, _ storage.Account, f storage.Form) {
	if !a.fresh(w, s) {
		return
	}
	err := a.Store.ClearEmail(r.Context(), f.ID, submissionID(r))
	if errors.Is(err, storage.ErrNotErased) {
		a.Log.Warn("clear email", "error", err)
		err = nil
	}
	a.done(w, "clear email", err)
}

func (a *API) deleteSubmission(w http.ResponseWriter, r *http.Request, s storage.Session, _ storage.Account, f storage.Form) {
	if !a.fresh(w, s) {
		return
	}
	err := a.Store.DeleteSubmission(r.Context(), f.ID, submissionID(r))
	if errors.Is(err, storage.ErrNotErased) {
		a.Log.Warn("delete submission", "error", err)
		err = nil
	}
	a.done(w, "delete submission", err)
}
