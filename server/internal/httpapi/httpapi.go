// Package httpapi receives submissions over HTTP. It never logs client
// addresses or anything a sender wrote.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/giordano137/quietform/server/internal/clientip"
	"github.com/giordano137/quietform/server/internal/ratelimit"
	"github.com/giordano137/quietform/server/internal/store"
	"github.com/giordano137/quietform/server/internal/submission"
)

// MinFillTime is how long a person needs at least to fill in the form.
const MinFillTime = 3 * time.Second

// Store is what the handlers need from the database.
type Store interface {
	Form(ctx context.Context, id string) (store.Form, error)
	Add(ctx context.Context, formID string, in submission.Submission, now time.Time, suspect bool) error
}

// API holds the dependencies of the handlers.
type API struct {
	Store   Store
	Limiter *ratelimit.Limiter
	Clients clientip.Resolver
	Log     *slog.Logger

	warnProxy sync.Once
}

// request is the JSON a widget sends.
type request struct {
	Intent    string `json:"intent"`
	Message   string `json:"message"`
	Role      string `json:"role"`
	Email     string `json:"email"`
	Page      string `json:"page"`
	Website   string `json:"website"`   // trap field, people leave it empty
	ElapsedMS int64  `json:"elapsedMs"` // time between showing and sending
}

// Handler returns the routes.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/forms/{id}/submissions", a.submit)
	mux.HandleFunc("OPTIONS /api/v1/forms/{id}/submissions", a.preflight)
	return a.recoverPanic(mux)
}

// recoverPanic replaces the recovery of net/http, which logs the client address.
func (a *API) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				// The panic value can contain input, so only the code path is logged.
				a.Log.Error("panic in handler", "stack", string(debug.Stack()))
				reply(w, http.StatusInternalServerError, "internal")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// allowedForm loads the form and checks that the calling website may use it.
// On success the response carries the CORS header for that origin.
func (a *API) allowedForm(w http.ResponseWriter, r *http.Request) (store.Form, string, bool) {
	w.Header().Add("Vary", "Origin")
	form, err := a.Store.Form(r.Context(), r.PathValue("id"))
	if errors.Is(err, store.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_form")
		return store.Form{}, "", false
	}
	if err != nil {
		a.Log.Error("load form", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return store.Form{}, "", false
	}
	origin := r.Header.Get("Origin")
	if !slices.Contains(form.Origins, origin) {
		reply(w, http.StatusForbidden, "origin_not_allowed")
		return store.Form{}, "", false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	return form, origin, true
}

func (a *API) preflight(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := a.allowedForm(w, r); !ok {
		return
	}
	w.Header().Set("Access-Control-Allow-Methods", "POST")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "600")
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) submit(w http.ResponseWriter, r *http.Request) {
	form, origin, ok := a.allowedForm(w, r)
	if !ok {
		return
	}
	// Requiring JSON makes browsers ask first (preflight). A plain HTML form
	// on a foreign site cannot send it.
	if t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || t != "application/json" {
		reply(w, http.StatusUnsupportedMediaType, "json_required")
		return
	}
	a.checkProxy(r)
	if !a.Limiter.Allow(a.Clients.Client(r)) {
		reply(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}

	// A character takes at most 12 bytes in JSON (two \u escapes).
	body := http.MaxBytesReader(w, r.Body, int64(form.Options.MessageLimit())*12+8192)
	var in request
	dec := json.NewDecoder(body)
	dec.DisallowUnknownFields()
	err := dec.Decode(&in)
	if err == nil && dec.Decode(&struct{}{}) != io.EOF {
		err = errors.New("more than one value")
	}
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		reply(w, http.StatusRequestEntityTooLarge, "too_large")
		return
	}
	if err != nil {
		reply(w, http.StatusBadRequest, "invalid_json")
		return
	}

	clean, err := submission.Validate(submission.Submission{
		Intent: in.Intent, Message: in.Message, Role: in.Role, Email: in.Email, Page: in.Page,
	}, form.Options)
	if err == nil && !sameOrigin(clean.Page, origin) {
		err = submission.ErrPage
	}
	if err != nil {
		reply(w, http.StatusUnprocessableEntity, code(err))
		return
	}

	// Suspects get the same answer, so that a bot learns nothing.
	suspect := in.Website != "" || in.ElapsedMS < MinFillTime.Milliseconds()
	if err := a.Store.Add(r.Context(), form.ID, clean, time.Now(), suspect); err != nil {
		a.Log.Error("save submission", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return
	}
	reply(w, http.StatusCreated, "received")
}

// checkProxy warns once if a proxy seems to be missing from the configuration.
// Behind such a proxy all clients would share one rate limit.
func (a *API) checkProxy(r *http.Request) {
	if r.Header.Get("X-Forwarded-For") != "" && !a.Clients.Trusted(r) {
		a.warnProxy.Do(func() {
			a.Log.Warn("X-Forwarded-For from an untrusted peer is ignored, check TRUSTED_PROXIES")
		})
	}
}

func sameOrigin(page, origin string) bool {
	u, err := url.Parse(page)
	return err == nil && strings.EqualFold(u.Scheme+"://"+u.Host, origin)
}

func code(err error) string {
	for want, name := range map[error]string{
		submission.ErrIntent:  "invalid_intent",
		submission.ErrMessage: "invalid_message",
		submission.ErrRole:    "invalid_role",
		submission.ErrEmail:   "invalid_email",
		submission.ErrPage:    "invalid_page",
	} {
		if errors.Is(err, want) {
			return name
		}
	}
	return "invalid"
}

func reply(w http.ResponseWriter, status int, result string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"result": result})
}
