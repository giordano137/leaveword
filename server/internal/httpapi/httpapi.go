// Package httpapi receives submissions over HTTP. It never logs client
// addresses or anything a sender wrote.
package httpapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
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

	"github.com/giordano137/leaveword/server/internal/clientip"
	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/formtoken"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

const (
	// MinFillTime is how long a person needs at least to fill in the form.
	MinFillTime = 3 * time.Second
	// TokenLifetime is how long a form can stay open before it has to be loaded again.
	TokenLifetime = 7 * 24 * time.Hour
)

// Store is what the handlers need from the database.
type Store interface {
	Form(ctx context.Context, id string) (storage.Form, error)
	Add(ctx context.Context, formID string, in submission.Submission, now time.Time, suspect bool, daily int) error
	Logo(ctx context.Context, formID, hash string) (design.Logo, error)
	FormBySlug(ctx context.Context, slug string) (string, error)
	Ping(ctx context.Context) error
}

// API holds the dependencies of the handlers.
type API struct {
	Store   Store
	Limiter *ratelimit.Limiter
	Clients clientip.Resolver
	Log     *slog.Logger
	Key     []byte // signs form tokens
	Widget  []byte // the built widget script, may be empty
	// Own is the origin of this server, such as https://feedback.example.org.
	// Without it there is no form page.
	Own string
	// Daily is how many messages a form takes in 24 hours, 0 means no limit. The
	// limit per client does not stop someone with many addresses.
	Daily int

	warnProxy sync.Once
	fullMu    sync.Mutex
	fullSaid  time.Time // the last warning about a full form
}

// request is the JSON a widget sends.
type request struct {
	Intent  string `json:"intent"`
	Message string `json:"message"`
	Role    string `json:"role"`
	Email   string `json:"email"`
	Page    string `json:"page"`
	Website string `json:"website"` // trap field, people leave it empty
	Token   string `json:"token"`   // from the form settings
}

// settings is what a widget needs to show a form. Intents are objects, so that
// fields such as a follow-up question can be added without a new API version.
type settings struct {
	Intents    []intent `json:"intents"`
	Roles      []string `json:"roles"`
	MaxMessage int      `json:"maxMessage"`
	Token      string   `json:"token"`
	Title      string   `json:"title,omitempty"`
	Lead       string   `json:"lead,omitempty"`
	Accent     string   `json:"accent,omitempty"`
	Beam       bool     `json:"beam,omitempty"`
	Logo       string   `json:"logo,omitempty"` // relative to the root of the server
	// "top" or "side", empty lets the widget decide.
	LogoPosition string `json:"logoPosition,omitempty"`
	// Only for the form page of this server.
	Page *pageSettings `json:"page,omitempty"`
}

// intent has no label if it is built in, the widget translates it then.
type intent struct {
	ID       string `json:"id"`
	Label    string `json:"label,omitempty"`
	Question string `json:"question,omitempty"`
}

// Handler returns the routes.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/v1/forms/{id}", a.settings)
	mux.HandleFunc("GET /v1/logos/{id}/{hash}", a.logo)
	mux.HandleFunc("GET /health", a.health)
	mux.HandleFunc("GET /f/{id}", a.page)
	mux.HandleFunc("GET /v1/page.css", a.pageStyle)
	mux.HandleFunc("POST /api/v1/forms/{id}/submissions", a.submit)
	mux.HandleFunc("OPTIONS /api/v1/forms/{id}/submissions", a.preflight)
	if len(a.Widget) > 0 {
		mux.HandleFunc("GET /v1/widget.js", a.widget())
	}
	return a.recoverPanic(mux)
}

// health is for monitoring: 200 while the database answers. It says nothing
// else, because anyone can ask.
func (a *API) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := a.Store.Ping(ctx); err != nil {
		a.Log.Error("health check", "error", err)
		reply(w, http.StatusServiceUnavailable, "unavailable")
		return
	}
	reply(w, http.StatusOK, "ok")
}

// widget serves the script to any website. Module scripts from another origin
// need the CORS header. Which website may use a form is checked by the API.
func (a *API) widget() http.HandlerFunc {
	etag := fmt.Sprintf(`"%x"`, sha256.Sum256(a.Widget))
	return func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Type", "text/javascript; charset=utf-8")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Access-Control-Allow-Origin", "*")
		h.Set("Cross-Origin-Resource-Policy", "cross-origin")
		h.Set("Cache-Control", "public, max-age=300")
		h.Set("ETag", etag)
		http.ServeContent(w, r, "widget.js", time.Time{}, bytes.NewReader(a.Widget))
	}
}

// logo serves the image of a form to anyone: an <img> sends no Origin, and
// every visitor sees it anyway. An SVG opened directly must not run anything.
func (a *API) logo(w http.ResponseWriter, r *http.Request) {
	logo, err := a.Store.Logo(r.Context(), r.PathValue("id"), r.PathValue("hash"))
	if errors.Is(err, storage.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_logo")
		return
	}
	if err != nil {
		a.Log.Error("load logo", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return
	}
	h := w.Header()
	h.Set("Content-Type", logo.Type)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; sandbox")
	h.Set("Cross-Origin-Resource-Policy", "cross-origin")
	h.Set("Access-Control-Allow-Origin", "*")
	h.Set("Cache-Control", "public, max-age=31536000, immutable")
	_, _ = w.Write(logo.Data)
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
func (a *API) allowedForm(w http.ResponseWriter, r *http.Request) (storage.Form, string, bool) {
	w.Header().Add("Vary", "Origin")
	form, err := a.Store.Form(r.Context(), r.PathValue("id"))
	if errors.Is(err, storage.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_form")
		return storage.Form{}, "", false
	}
	if err != nil {
		a.Log.Error("load form", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return storage.Form{}, "", false
	}
	origin := r.Header.Get("Origin")
	if a.fromPage(r, form) {
		// A same-origin GET carries no Origin.
		origin = a.Own
	} else if !slices.Contains(form.Origins, origin) {
		reply(w, http.StatusForbidden, "origin_not_allowed")
		return storage.Form{}, "", false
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

func (a *API) settings(w http.ResponseWriter, r *http.Request) {
	form, origin, ok := a.allowedForm(w, r)
	if !ok {
		return
	}
	onPage := form.PageEnabled && a.Own != "" && origin == a.Own
	out := settings{Intents: []intent{}, Roles: append([]string{}, form.Options.Roles...),
		MaxMessage: form.Options.MessageLimit(), Token: formtoken.Sign(a.Key, form.ID, time.Now()),
		Title: form.Design.Title, Lead: form.Design.Lead, Accent: form.Design.Accent, Beam: form.Design.Beam,
		LogoPosition: form.Design.LogoPosition}
	// The website usually shows already who it belongs to (decision 0012).
	if onPage {
		out.Page = &pageSettings{Layout: form.Design.PageLayout, Lead: form.Design.PageLead, Trust: !form.Design.HideTrust,
			Imprint: form.ImprintURL, Privacy: form.PrivacyURL}
	}
	// The form page always shows the logo, a website only if asked for.
	if form.LogoHash != "" && (form.Design.WidgetLogo || onPage) {
		out.Logo = "v1/logos/" + url.PathEscape(form.ID) + "/" + form.LogoHash
	}
	for _, id := range form.Options.Intents {
		it := intent{ID: id}
		if !slices.Contains(submission.BuiltinIntents, id) {
			it.Label = id
		} else if own, ok := form.Design.Intents[id]; ok {
			it.Label, it.Question = own.Label, own.Question
		}
		out.Intents = append(out.Intents, it)
	}
	writeJSON(w, http.StatusOK, out)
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

	issued, signed := formtoken.Issued(a.Key, form.ID, in.Token)
	age := time.Since(issued)
	if signed && age > TokenLifetime {
		reply(w, http.StatusUnprocessableEntity, "token_expired")
		return
	}
	// Suspects get the same answer, so that a bot learns nothing.
	suspect := in.Website != "" || !signed || age < MinFillTime
	err = a.Store.Add(r.Context(), form.ID, clean, time.Now(), suspect, a.Daily)
	if errors.Is(err, storage.ErrFull) {
		a.warnFull(form.ID)
		reply(w, http.StatusTooManyRequests, "form_full")
		return
	}
	if err != nil {
		a.Log.Error("save submission", "error", err)
		reply(w, http.StatusInternalServerError, "internal")
		return
	}
	reply(w, http.StatusCreated, "received")
}

// warnFull tells the operator, at most once an hour: a flood must not flood the log.
func (a *API) warnFull(formID string) {
	a.fullMu.Lock()
	defer a.fullMu.Unlock()
	if time.Since(a.fullSaid) < time.Hour {
		return
	}
	a.fullSaid = time.Now()
	a.Log.Warn("a form reached SUBMISSIONS_PER_DAY and refuses messages", "form", formID)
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
	writeJSON(w, status, map[string]string{"result": result})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
