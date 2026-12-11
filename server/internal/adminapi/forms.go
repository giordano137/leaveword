package adminapi

import (
	"crypto/rand"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/giordano137/leaveword/server/internal/forms"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

type formHandler func(w http.ResponseWriter, r *http.Request, s storage.Session, a storage.Account, f storage.Form)

// form loads the form of the path and asks whether the account may do the
// action. Every route with a form ID goes through here.
func (a *API) form(action forms.Action, next formHandler) signedIn {
	return func(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
		f, err := a.Store.Form(r.Context(), r.PathValue("id"))
		if errors.Is(err, storage.ErrNotFound) {
			reply(w, http.StatusNotFound, "unknown_form")
			return
		}
		if err != nil {
			a.fail(w, "load form", err)
			return
		}
		given, err := a.Store.FormRole(r.Context(), account.ID, f.ID)
		if err != nil {
			a.fail(w, "check access", err)
			return
		}
		switch {
		case !forms.Allowed(account.Role, given, forms.Read):
			reply(w, http.StatusNotFound, "unknown_form")
		case !forms.Allowed(account.Role, given, action):
			reply(w, http.StatusForbidden, "not_allowed")
		default:
			next(w, r, s, account, f)
		}
	}
}

type formInfo struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Origins         []string   `json:"origins"`
	RetentionMonths int        `json:"retentionMonths"`
	Version         int        `json:"version"`
	Page            bool       `json:"page"`
	PageURL         string     `json:"pageUrl,omitempty"`
	Slug            string     `json:"slug"`
	ImprintURL      string     `json:"imprintUrl"`
	PrivacyURL      string     `json:"privacyUrl"`
	Access          string     `json:"access"` // what you may do here: "manage", "edit" or "read"
	Open            int        `json:"open"`
	Unread          int        `json:"unread"`
	Latest          string     `json:"latest,omitempty"`
	LatestAt        *time.Time `json:"latestAt,omitempty"`
}

func (a *API) info(f storage.Form) formInfo {
	i := formInfo{Page: f.PageEnabled, Slug: f.Slug, ImprintURL: f.ImprintURL, PrivacyURL: f.PrivacyURL, ID: f.ID, Name: f.Name, Origins: f.Origins, RetentionMonths: f.RetentionMonths, Version: f.Version}
	if f.PageEnabled && a.Own != "" {
		name := f.Slug
		if name == "" {
			name = f.ID
		}
		i.PageURL = a.Own + "/f/" + name
	}
	return i
}

func (a *API) listForms(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account) {
	only := account.ID
	if forms.Staff(account.Role) {
		only = ""
	}
	list, err := a.Store.Overview(r.Context(), only)
	if err != nil {
		a.fail(w, "list forms", err)
		return
	}
	unread, err := a.Store.Unread(r.Context(), reader(account))
	if err != nil {
		a.fail(w, "count unread", err)
		return
	}
	out := []formInfo{}
	for _, o := range list {
		i := a.info(o.Form)
		i.Open, i.Unread = o.Open, unread[o.ID]
		switch {
		case forms.Allowed(account.Role, o.Role, forms.Manage):
			i.Access = "manage"
		case forms.Allowed(account.Role, o.Role, forms.Handle):
			i.Access = "edit"
		default:
			i.Access = "read"
		}
		if !o.LatestAt.IsZero() {
			// A beginning is enough for the list.
			runes := []rune(o.Latest)
			i.Latest, i.LatestAt = string(runes[:min(len(runes), 200)]), &o.LatestAt
		}
		out = append(out, i)
	}
	writeJSON(w, http.StatusOK, map[string]any{"forms": out})
}

// settings checks what both creating and changing a form accept.
func settings(w http.ResponseWriter, name string, origins []string) (string, []string, bool) {
	name, err := forms.Name(name)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_name")
		return "", nil, false
	}
	origins, err = forms.Origins(origins)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_origin")
		return "", nil, false
	}
	return name, origins, true
}

func (a *API) createForm(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account) {
	if !forms.Allowed(account.Role, "", forms.Manage) {
		reply(w, http.StatusForbidden, "not_allowed")
		return
	}
	var in struct {
		Name    string   `json:"name"`
		Origins []string `json:"origins"`
	}
	if !decode(w, r, 16<<10, &in) {
		return
	}
	name, origins, ok := settings(w, in.Name, in.Origins)
	if !ok {
		return
	}
	f := storage.Form{ID: strings.ToLower(rand.Text()), Name: name, Origins: origins,
		Options: submission.Options{Intents: submission.BuiltinIntents}}
	if err := a.Store.CreateForm(r.Context(), f); err != nil {
		a.fail(w, "create form", err)
		return
	}
	i := a.info(f)
	i.Access = "manage" // Only who manages forms creates one.
	writeJSON(w, http.StatusCreated, i)
}

func (a *API) updateForm(w http.ResponseWriter, r *http.Request, s storage.Session, _ storage.Account, f storage.Form) {
	var in struct {
		Name            string   `json:"name"`
		Origins         []string `json:"origins"`
		Page            bool     `json:"page"`
		Slug            string   `json:"slug"`
		ImprintURL      string   `json:"imprintUrl"`
		PrivacyURL      string   `json:"privacyUrl"`
		RetentionMonths int      `json:"retentionMonths"`
		Version         int      `json:"version"`
	}
	if !decode(w, r, 16<<10, &in) {
		return
	}
	name, origins, ok := settings(w, in.Name, in.Origins)
	if !ok {
		return
	}
	if in.RetentionMonths < 0 || in.RetentionMonths > forms.MaxRetention {
		reply(w, http.StatusUnprocessableEntity, "invalid_retention")
		return
	}
	if in.Page && a.Own == "" {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	slug, err := forms.Slug(in.Slug)
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_slug")
		return
	}
	imprint, err1 := forms.Link(in.ImprintURL)
	privacy, err2 := forms.Link(in.PrivacyURL)
	if err1 != nil || err2 != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_link")
		return
	}
	// What deletes messages, lets another website in or sends readers somewhere
	// else needs a recent sign-in. Taking a website away does not.
	added := slices.ContainsFunc(origins, func(o string) bool { return !slices.Contains(f.Origins, o) })
	moved := imprint != f.ImprintURL || privacy != f.PrivacyURL
	if (added || moved || forms.Shortens(f.RetentionMonths, in.RetentionMonths)) && !a.fresh(w, s) {
		return
	}
	next := f
	next.Name, next.Origins, next.PageEnabled, next.Slug, next.ImprintURL, next.PrivacyURL = name, origins, in.Page, slug, imprint, privacy
	next.RetentionMonths, next.Version = in.RetentionMonths, in.Version
	err = a.Store.UpdateForm(r.Context(), next)
	switch {
	case errors.Is(err, storage.ErrExists):
		reply(w, http.StatusConflict, "slug_taken")
	case errors.Is(err, storage.ErrChanged):
		reply(w, http.StatusConflict, "changed_meanwhile")
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_form")
	case err != nil:
		a.fail(w, "update form", err)
	default:
		next.Version++
		i := a.info(next)
		i.Access = "manage" // This route is closed to everyone else.
		writeJSON(w, http.StatusOK, i)
	}
}

func (a *API) deleteForm(w http.ResponseWriter, r *http.Request, s storage.Session, _ storage.Account, f storage.Form) {
	if !a.fresh(w, s) {
		return
	}
	err := a.Store.DeleteForm(r.Context(), f.ID)
	if errors.Is(err, storage.ErrNotErased) {
		// Gone for everyone; the hourly purge empties the log.
		a.Log.Warn("delete form", "error", err)
		err = nil
	}
	if errors.Is(err, storage.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_form")
		return
	}
	if err != nil {
		a.fail(w, "delete form", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// expiring says how many submissions a retention would delete.
func (a *API) expiring(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	months, err := strconv.Atoi(r.URL.Query().Get("months"))
	if err != nil || months < 0 || months > forms.MaxRetention {
		reply(w, http.StatusUnprocessableEntity, "invalid_retention")
		return
	}
	n, err := a.Store.Expiring(r.Context(), f.ID, months, a.Auth.Now())
	if err != nil {
		a.fail(w, "count expiring", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"count": n})
}
