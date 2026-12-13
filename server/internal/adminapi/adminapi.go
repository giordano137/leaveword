// Package adminapi is the API of the dashboard: setup, sign-in, sessions and
// second factors so far. Everything here is for the same origin only, there is no CORS. Like the
// public API it never logs client addresses or input.
package adminapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/mail"
	"runtime/debug"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/clientip"
	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/forms"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
)

// "__Host-" makes the browser insist on HTTPS, this host only and the whole path.
const cookieName = "__Host-leaveword"

// API holds the dependencies of the handlers.
type API struct {
	Store   Store
	Keys    *auth.Keys // nil without PUBLIC_URL
	Auth    *auth.Service
	Limiter *ratelimit.Limiter // attempts to set up or sign in
	Starts  *ratelimit.Limiter // challenges handed out to someone who is not signed in
	Clients clientip.Resolver
	Log     *slog.Logger

	SetupToken          string // only used while there is no owner
	Own                 string // origin of the server, empty without PUBLIC_URL
	RequireSecondFactor bool   // for owners and admins
	Version             string // of the program, shown to whoever is signed in
}

// Store is what the handlers need from the database.
type Store interface {
	storage.Accounts
	storage.Keys
	storage.Forms
	storage.Inbox
	storage.People
	Draft(ctx context.Context, formID string) ([]byte, int, error)
	SaveDraft(ctx context.Context, formID string, doc []byte, version int) (int, error)
	PublishVersion(ctx context.Context, formID string, in design.Input, version int) error
	Logo(ctx context.Context, formID, hash string) (design.Logo, error)
	CreateForm(ctx context.Context, f storage.Form) error
	Form(ctx context.Context, id string) (storage.Form, error)
}

type signedIn func(w http.ResponseWriter, r *http.Request, s storage.Session, a storage.Account)

type route struct {
	pattern string
	handler http.HandlerFunc
}

// routes is the whole API. A test expects every entry to say who may call it.
func (a *API) routes() []route {
	return []route{
		{"GET state", a.state},
		{"POST setup", a.setup},
		{"POST session", a.signIn},
		{"POST session/passkey/begin", a.beginPasskey},
		{"POST session/passkey", a.passkey},
		{"DELETE session", a.signOut},
		{"GET sessions", a.full(a.sessions)},
		{"DELETE sessions", a.full(a.endOthers)},
		{"DELETE sessions/{id}", a.full(a.endOne)},
		{"GET keys", a.full(a.listKeys)},
		{"POST keys/begin", a.partly(a.beginAdd)},
		{"POST keys", a.partly(a.finishAdd)},
		{"DELETE keys/{id}", a.full(a.deleteKey)},
		{"POST recovery-codes", a.full(a.newCodes)},
		{"PUT passkey-login", a.full(a.setPasskeyLogin)},
		{"POST confirm/begin", a.full(a.beginConfirm)},
		{"POST confirm", a.full(a.confirm)},
		{"POST second/begin", a.partly(a.beginUse)},
		{"POST second", a.partly(a.finishUse)},
		{"POST second/recovery", a.partly(a.recover)},
		{"POST password", a.full(a.changePassword)},
		{"POST link", a.showLink},
		{"POST link/accept", a.acceptLink},
		{"GET accounts", a.full(a.staff(a.accounts))},
		{"POST invitations", a.full(a.staff(a.invite))},
		{"DELETE invitations/{lid}", a.full(a.staff(a.withdraw))},
		{"PUT accounts/{aid}", a.full(a.staff(a.setAccess))},
		{"DELETE accounts/{aid}", a.full(a.staff(a.deleteAccount))},
		{"POST accounts/{aid}/disable", a.full(a.staff(a.disable))},
		{"POST accounts/{aid}/enable", a.full(a.staff(a.enable))},
		{"DELETE accounts/{aid}/sessions", a.full(a.staff(a.signOutAccount))},
		{"POST accounts/{aid}/reset", a.full(a.staff(a.reset))},
		{"POST accounts/{aid}/owner", a.full(a.ownerOnly(a.handOver))},
		{"GET forms", a.full(a.listForms)},
		{"POST forms", a.full(a.createForm)},
		{"PUT forms/{id}", a.full(a.form(forms.Manage, a.updateForm))},
		{"DELETE forms/{id}", a.full(a.form(forms.Manage, a.deleteForm))},
		{"GET forms/{id}/expiring", a.full(a.form(forms.Manage, a.expiring))},
		{"GET forms/{id}/design", a.full(a.form(forms.Manage, a.design))},
		{"PUT forms/{id}/design/draft", a.full(a.form(forms.Manage, a.saveDraft))},
		{"DELETE forms/{id}/design/draft", a.full(a.form(forms.Manage, a.discardDraft))},
		{"POST forms/{id}/design/publish", a.full(a.form(forms.Manage, a.publish))},
		{"GET forms/{id}/submissions", a.full(a.form(forms.Read, a.inbox))},
		{"GET forms/{id}/pages", a.full(a.form(forms.Read, a.pages))},
		{"POST forms/{id}/submissions/{sid}/read", a.full(a.form(forms.Read, a.markRead))},
		{"PATCH forms/{id}/submissions/{sid}", a.full(a.form(forms.Handle, a.changeSubmission))},
		{"DELETE forms/{id}/submissions/{sid}/email", a.full(a.form(forms.Manage, a.clearEmail))},
		{"DELETE forms/{id}/submissions/{sid}", a.full(a.form(forms.Manage, a.deleteSubmission))},
	}
}

// Handler returns the routes, all below /api/admin/v1/.
func (a *API) Handler() http.Handler {
	mux := http.NewServeMux()
	for _, route := range a.routes() {
		method, path, _ := strings.Cut(route.pattern, " ")
		mux.HandleFunc(method+" /api/admin/v1/"+path, route.handler)
	}
	protection := http.NewCrossOriginProtection()
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusForbidden, "cross_origin")
	}))
	return a.guard(protection.Handler(mux))
}

func (a *API) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				a.Log.Error("panic in handler", "stack", string(debug.Stack()))
				reply(w, http.StatusInternalServerError, "internal")
			}
		}()
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		next.ServeHTTP(w, r)
	})
}

// full lets only a completed sign-in through. Every route that shows or changes
// data has to be wrapped in it.
func (a *API) full(next signedIn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, account, err := a.current(r)
		switch {
		case errors.Is(err, auth.ErrSignIn):
			reply(w, http.StatusUnauthorized, "sign_in_required")
		case err != nil:
			a.fail(w, "resume session", err)
		case s.Stage != storage.StageFull:
			reply(w, http.StatusForbidden, "second_step_required")
		default:
			next(w, r, s, account)
		}
	}
}

func (a *API) current(r *http.Request) (storage.Session, storage.Account, error) {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return storage.Session{}, storage.Account{}, auth.ErrSignIn
	}
	return a.Auth.Resume(r.Context(), c.Value)
}

type accountInfo struct {
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role"`
	HasKey   bool   `json:"hasKey,omitempty"` // a confirmation then asks for the key, else the password
	Language string `json:"language,omitempty"`
	Theme    string `json:"theme,omitempty"`
	// A key of this account may sign in without the password.
	PasskeyLogin bool `json:"passkeyLogin,omitempty"`
}

// state tells the dashboard which screen to show.
type state struct {
	Setup   bool         `json:"setup,omitempty"`   // there is no owner yet
	Account *accountInfo `json:"account,omitempty"` // only after a full sign-in
	Next    string       `json:"next,omitempty"`    // "add_key" or "use_key" after the password
	// Owners and admins run without a second factor, the dashboard says so.
	SecondFactorOff bool `json:"secondFactorOff,omitempty"`
	MinPassword     int  `json:"minPassword,omitempty"` // during setup
	// A key can sign in on its own: shown to those who are not signed in.
	Passkey bool `json:"passkey,omitempty"`
	// Of the program, only for someone who is signed in. A version that anybody can read tells
	// attackers which weaknesses to try.
	Version string `json:"version,omitempty"`
}

func (a *API) signedInState(stage string, account storage.Account, hasKey bool) state {
	if stage != storage.StageFull {
		if hasKey {
			return state{Next: "use_key"}
		}
		return state{Next: "add_key"}
	}
	return state{
		Version:         a.Version,
		Account:         &accountInfo{account.Email, account.Name, account.Role, hasKey, account.Language, account.Theme, account.PasskeyLogin},
		SecondFactorOff: forms.Staff(account.Role) && !a.RequireSecondFactor && !hasKey,
	}
}

func (a *API) minPassword() int {
	if a.RequireSecondFactor {
		return auth.MinPassword
	}
	return auth.MinPasswordAlone
}

func (a *API) state(w http.ResponseWriter, r *http.Request) {
	has, err := a.Store.HasOwner(r.Context())
	if err != nil {
		a.fail(w, "look for the owner", err)
		return
	}
	if !has {
		writeJSON(w, http.StatusOK, state{Setup: true, MinPassword: a.minPassword()})
		return
	}
	s, account, err := a.current(r)
	switch {
	case errors.Is(err, auth.ErrSignIn):
		writeJSON(w, http.StatusOK, state{Passkey: a.Keys != nil})
	case err != nil:
		a.fail(w, "resume session", err)
	default:
		keys, err := a.Store.Keys(r.Context(), account.ID)
		if err != nil {
			a.fail(w, "list keys", err)
			return
		}
		writeJSON(w, http.StatusOK, a.signedInState(s.Stage, account, len(keys) > 0))
	}
}

// read is decode for attempts at a secret, which are limited per client.
func (a *API) read(w http.ResponseWriter, r *http.Request, into any) bool {
	if !a.Limiter.Allow(a.Clients.Client(r)) {
		reply(w, http.StatusTooManyRequests, "too_many_requests")
		return false
	}
	return decode(w, r, 8<<10, into)
}

// decode accepts one JSON object.
func decode(w http.ResponseWriter, r *http.Request, max int64, into any) bool {
	if t, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || t != "application/json" {
		reply(w, http.StatusUnsupportedMediaType, "json_required")
		return false
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, max))
	dec.DisallowUnknownFields()
	if dec.Decode(into) != nil || dec.Decode(&struct{}{}) != io.EOF {
		reply(w, http.StatusBadRequest, "invalid_json")
		return false
	}
	return true
}

func (a *API) setup(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Email    string `json:"email"`
		Name     string `json:"name"`
		Password string `json:"password"`
	}
	if !a.read(w, r, &in) {
		return
	}
	has, err := a.Store.HasOwner(r.Context())
	if err != nil {
		a.fail(w, "look for the owner", err)
		return
	}
	if has {
		reply(w, http.StatusConflict, "setup_closed")
		return
	}
	// Hashes, so that the comparison takes the same time for any length.
	got, want := sha256.Sum256([]byte(strings.TrimSpace(in.Token))), sha256.Sum256([]byte(a.SetupToken))
	if a.SetupToken == "" || subtle.ConstantTimeCompare(got[:], want[:]) != 1 {
		reply(w, http.StatusForbidden, "wrong_token")
		return
	}
	email, name := auth.NormalizeEmail(in.Email), strings.TrimSpace(in.Name)
	if !validEmail(email) {
		reply(w, http.StatusUnprocessableEntity, "invalid_email")
		return
	}
	if name == "" || utf8.RuneCountInString(name) > 80 || strings.ContainsFunc(name, unicode.IsControl) {
		reply(w, http.StatusUnprocessableEntity, "invalid_name")
		return
	}
	if auth.CheckPassword(in.Password, a.RequireSecondFactor) != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_password")
		return
	}
	hash, err := auth.HashPassword(r.Context(), in.Password)
	if err != nil {
		a.fail(w, "hash password", err)
		return
	}
	account := storage.Account{ID: strings.ToLower(rand.Text()), Email: email, Name: name,
		PasswordHash: hash, Role: storage.RoleOwner, CreatedAt: a.Auth.Now()}
	err = a.Store.CreateFirstOwner(r.Context(), account)
	if errors.Is(err, storage.ErrExists) {
		reply(w, http.StatusConflict, "setup_closed")
		return
	}
	if err != nil {
		a.fail(w, "create the owner", err)
		return
	}
	a.Log.Info("the owner was created, SETUP_TOKEN has no effect any more and can be removed")
	a.start(w, r, account, http.StatusCreated, false)
}

func validEmail(email string) bool {
	parsed, err := mail.ParseAddress(email)
	return err == nil && parsed.Address == email && len(email) <= 254
}

func (a *API) signIn(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if !a.read(w, r, &in) {
		return
	}
	account, err := a.Auth.Authenticate(r.Context(), in.Email, in.Password)
	if errors.Is(err, auth.ErrSignIn) {
		reply(w, http.StatusUnauthorized, "wrong_email_or_password")
		return
	}
	if err != nil {
		a.fail(w, "authenticate", err)
		return
	}
	a.start(w, r, account, http.StatusOK, false)
}

// start replaces whatever session the browser had with a new one. After the password
// that is one that still has to show the key, if the account has one or needs one.
// alone says the person came with a key and nothing else: that was the proof.
func (a *API) start(w http.ResponseWriter, r *http.Request, account storage.Account, status int, alone bool) {
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return
	}
	// Whoever has a key needs it, also where owners and admins may do without one.
	stage := storage.StageFull
	if !alone && (len(keys) > 0 || forms.Staff(account.Role) && a.RequireSecondFactor) {
		stage = storage.StagePassword
	}
	if err := a.end(r); err != nil {
		a.fail(w, "end the earlier session", err)
		return
	}
	token, err := a.Auth.Start(r.Context(), account.ID, stage, device(r.UserAgent()))
	if err != nil {
		a.fail(w, "start session", err)
		return
	}
	setCookie(w, token, int(a.Auth.Lifetimes.Max/time.Second))
	writeJSON(w, status, a.signedInState(stage, account, len(keys) > 0))
}

func setCookie(w http.ResponseWriter, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: value, Path: "/", MaxAge: maxAge,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode})
}

// end deletes the session of the request, if it has a good one.
func (a *API) end(r *http.Request) error {
	s, account, err := a.current(r)
	if errors.Is(err, auth.ErrSignIn) {
		return nil
	}
	if err != nil {
		return err
	}
	err = a.Store.DeleteSession(r.Context(), account.ID, s.TokenHash)
	if errors.Is(err, storage.ErrNotFound) {
		return nil
	}
	return err
}

func (a *API) signOut(w http.ResponseWriter, r *http.Request) {
	if err := a.end(r); err != nil {
		a.fail(w, "sign out", err)
		return
	}
	setCookie(w, "", -1)
	w.WriteHeader(http.StatusNoContent)
}

type sessionInfo struct {
	ID       string    `json:"id"`
	Device   string    `json:"device"`
	Created  time.Time `json:"created"`
	LastSeen time.Time `json:"lastSeen"`
	Current  bool      `json:"current,omitempty"`
}

func (a *API) sessions(w http.ResponseWriter, r *http.Request, current storage.Session, account storage.Account) {
	list, err := a.Store.Sessions(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list sessions", err)
		return
	}
	out := []sessionInfo{}
	for _, s := range list {
		if s.Stage != storage.StageFull {
			continue
		}
		// The hash names a session. The cookie value cannot be derived from it.
		out = append(out, sessionInfo{ID: hex.EncodeToString(s.TokenHash), Device: s.Device,
			Created: s.CreatedAt, LastSeen: s.LastSeenAt, Current: string(s.TokenHash) == string(current.TokenHash)})
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (a *API) endOthers(w http.ResponseWriter, r *http.Request, current storage.Session, account storage.Account) {
	if err := a.Store.DeleteSessions(r.Context(), account.ID, current.TokenHash); err != nil {
		a.fail(w, "end sessions", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *API) endOne(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account) {
	hash, err := hex.DecodeString(r.PathValue("id"))
	if err == nil && len(hash) > 0 {
		err = a.Store.DeleteSession(r.Context(), account.ID, hash)
	} else {
		err = storage.ErrNotFound
	}
	if errors.Is(err, storage.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_session")
		return
	}
	if err != nil {
		a.fail(w, "end session", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// device keeps only the kind of browser and system, nothing that identifies.
func device(userAgent string) string {
	first := func(pairs [][2]string) string {
		for _, p := range pairs {
			if strings.Contains(userAgent, p[0]) {
				return p[1]
			}
		}
		return ""
	}
	// The order matters: most browsers also claim to be another one.
	browser := first([][2]string{{"Edg", "Edge"}, {"OPR/", "Opera"}, {"Firefox", "Firefox"}, {"FxiOS", "Firefox"},
		{"CriOS", "Chrome"}, {"Chrome", "Chrome"}, {"Safari", "Safari"}})
	system := first([][2]string{{"iPhone", "iOS"}, {"iPad", "iPadOS"}, {"Android", "Android"}, {"Windows", "Windows"},
		{"Mac OS X", "macOS"}, {"CrOS", "ChromeOS"}, {"Linux", "Linux"}})
	return strings.Trim(browser+", "+system, ", ")
}

// CheckSetup prepares setup at start. Without an owner it returns the token to
// use: the configured one, or a new one that is written to the log.
func CheckSetup(ctx context.Context, store storage.Accounts, configured string, log *slog.Logger) (string, error) {
	if configured != "" && len(configured) < 32 {
		return "", errors.New("SETUP_TOKEN needs at least 32 characters")
	}
	has, err := store.HasOwner(ctx)
	switch {
	case err != nil:
		return "", err
	case has:
		if configured != "" {
			log.Warn("the owner exists, SETUP_TOKEN has no effect and should be removed: an empty database would accept it again")
		}
		return "", nil
	case configured != "":
		log.Info("no owner yet, setup asks for SETUP_TOKEN")
		return configured, nil
	}
	token := rand.Text() + rand.Text()
	log.Info("no owner yet, use this token for setup", "token", token)
	return token, nil
}

func (a *API) fail(w http.ResponseWriter, what string, err error) {
	a.Log.Error(what, "error", err)
	reply(w, http.StatusInternalServerError, "internal")
}

func reply(w http.ResponseWriter, status int, result string) {
	writeJSON(w, status, map[string]string{"result": result})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
