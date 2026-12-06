package adminapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/storage"
)

// design answers with what visitors see and, if there is one, the draft.
func (a *API) design(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	published := design.Input{Design: f.Design, Roles: append([]string{}, f.Options.Roles...)}
	if f.LogoHash != "" {
		logo, err := a.Store.Logo(r.Context(), f.ID, f.LogoHash)
		if err != nil {
			a.fail(w, "load logo", err)
			return
		}
		published.Logo = &logo
	}
	draft, version, err := a.Store.Draft(r.Context(), f.ID)
	if err != nil {
		a.fail(w, "load draft", err)
		return
	}
	out := map[string]any{"published": design.Encode(published), "version": version}
	if len(draft) > 0 {
		out["draft"] = json.RawMessage(draft)
	}
	writeJSON(w, http.StatusOK, out)
}

// saveDraft keeps a design that passes the same checks as a published one.
func (a *API) saveDraft(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	var in struct {
		Version int             `json:"version"`
		Design  json.RawMessage `json:"design"`
	}
	if !decode(w, r, design.MaxInput+1024, &in) {
		return
	}
	parsed, err := design.Parse(bytes.NewReader(in.Design))
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_design")
		return
	}
	if parsed.Roles == nil {
		parsed.Roles = []string{}
	}
	// Written anew, so that only what was understood is kept.
	doc, err := json.Marshal(design.Encode(parsed))
	if err != nil {
		a.fail(w, "write draft", err)
		return
	}
	version, err := a.Store.SaveDraft(r.Context(), f.ID, doc, in.Version)
	if err != nil {
		a.designError(w, "save draft", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"version": version})
}

func (a *API) designError(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, storage.ErrChanged):
		reply(w, http.StatusConflict, "changed_meanwhile")
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_form")
	default:
		a.fail(w, what, err)
	}
}

func (a *API) discardDraft(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	_, version, err := a.Store.Draft(r.Context(), f.ID)
	if err == nil {
		_, err = a.Store.SaveDraft(r.Context(), f.ID, nil, version)
	}
	if err != nil {
		a.designError(w, "discard draft", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// publish makes the saved draft what visitors see.
func (a *API) publish(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account, f storage.Form) {
	var in struct {
		Version int `json:"version"`
	}
	if !decode(w, r, 1024, &in) {
		return
	}
	draft, version, err := a.Store.Draft(r.Context(), f.ID)
	if err != nil {
		a.designError(w, "load draft", err)
		return
	}
	if version != in.Version {
		reply(w, http.StatusConflict, "changed_meanwhile")
		return
	}
	if len(draft) == 0 {
		reply(w, http.StatusConflict, "no_draft")
		return
	}
	parsed, err := design.Parse(bytes.NewReader(draft))
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_design")
		return
	}
	if err := a.Store.PublishVersion(r.Context(), f.ID, parsed, version); err != nil {
		a.designError(w, "publish", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
