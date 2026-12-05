package adminapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/giordano137/quietform/server/internal/auth"
	"github.com/giordano137/quietform/server/internal/storage"
)

// How long links work (ADR 0018).
const (
	inviteFor = 7 * 24 * time.Hour
	resetFor  = 24 * time.Hour
)

// admin lets only admins through.
func (a *API) admin(next signedIn) signedIn {
	return func(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
		if account.Role != storage.RoleAdmin {
			reply(w, http.StatusForbidden, "not_allowed")
			return
		}
		next(w, r, s, account)
	}
}

// secondFactor says whether signing in to such an account asks for more than the
// password, which decides how long the password has to be.
func (a *API) secondFactor(role string, keys int) bool {
	return keys > 0 || role == storage.RoleAdmin && a.RequireSecondFactor
}

func minLength(secondFactor bool) int {
	if secondFactor {
		return auth.MinPassword
	}
	return auth.MinPasswordAlone
}

type personInfo struct {
	ID       string     `json:"id"`
	Email    string     `json:"email"`
	Name     string     `json:"name"`
	Role     string     `json:"role"`
	FormIDs  []string   `json:"formIds"`
	Keys     int        `json:"keys"`
	LastSeen *time.Time `json:"lastSeen,omitempty"`
	Disabled bool       `json:"disabled,omitempty"`
	Self     bool       `json:"self,omitempty"`
}

type invitationInfo struct {
	ID      string    `json:"id"`
	Email   string    `json:"email"`
	Name    string    `json:"name"`
	Role    string    `json:"role"`
	Expires time.Time `json:"expires"`
}

func (a *API) accounts(w http.ResponseWriter, r *http.Request, _ storage.Session, me storage.Account) {
	people, err := a.Store.People(r.Context())
	if err != nil {
		a.fail(w, "list accounts", err)
		return
	}
	links, err := a.Store.Links(r.Context(), a.Auth.Now())
	if err != nil {
		a.fail(w, "list invitations", err)
		return
	}
	accounts, invitations := []personInfo{}, []invitationInfo{}
	for _, p := range people {
		info := personInfo{ID: p.ID, Email: p.Email, Name: p.Name, Role: p.Role, FormIDs: p.FormIDs, Keys: p.Keys,
			Disabled: !p.DisabledAt.IsZero(), Self: p.ID == me.ID}
		if !p.LastSeen.IsZero() {
			info.LastSeen = &p.LastSeen
		}
		accounts = append(accounts, info)
	}
	for _, l := range links {
		if l.Purpose == storage.LinkInvite {
			// The hash names the invitation, the link cannot be derived from it.
			invitations = append(invitations, invitationInfo{hex.EncodeToString(l.TokenHash), l.Email, l.Name, l.Role, l.ExpiresAt})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": accounts, "invitations": invitations})
}

func validRole(role string) bool {
	return slices.Contains([]string{storage.RoleAdmin, storage.RoleEditor, storage.RoleViewer}, role)
}

func validName(name string) bool {
	return name != "" && utf8.RuneCountInString(name) <= 80 && !strings.ContainsFunc(name, unicode.IsControl)
}

// newLink stores a link and answers with its token, the only time it is seen.
func (a *API) newLink(w http.ResponseWriter, r *http.Request, l storage.Link) {
	token := rand.Text() + rand.Text()
	l.TokenHash = auth.TokenHash(token)
	err := a.Store.CreateLink(r.Context(), l)
	if errors.Is(err, storage.ErrExists) {
		reply(w, http.StatusConflict, "email_taken")
		return
	}
	if err != nil {
		a.fail(w, "create link", err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"token": token, "expires": l.ExpiresAt})
}

func (a *API) invite(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	var in struct {
		Email   string   `json:"email"`
		Name    string   `json:"name"`
		Role    string   `json:"role"`
		FormIDs []string `json:"formIds"`
	}
	if !decode(w, r, 64<<10, &in) || !a.fresh(w, s) {
		return
	}
	email, name := auth.NormalizeEmail(in.Email), strings.TrimSpace(in.Name)
	switch {
	case !validEmail(email):
		reply(w, http.StatusUnprocessableEntity, "invalid_email")
	case !validName(name):
		reply(w, http.StatusUnprocessableEntity, "invalid_name")
	case !validRole(in.Role):
		reply(w, http.StatusUnprocessableEntity, "invalid_role")
	default:
		a.newLink(w, r, storage.Link{Purpose: storage.LinkInvite, Email: email, Name: name, Role: in.Role,
			FormIDs: in.FormIDs, CreatedBy: me.ID, ExpiresAt: a.Auth.Now().Add(inviteFor)})
	}
}

// answer turns the error of a change to an account into a response.
func (a *API) answer(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_account")
	case errors.Is(err, storage.ErrLastAdmin):
		reply(w, http.StatusConflict, "last_admin")
	case err != nil:
		a.fail(w, what, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *API) withdraw(w http.ResponseWriter, r *http.Request, _ storage.Session, _ storage.Account) {
	hash, err := hex.DecodeString(r.PathValue("lid"))
	if err != nil || len(hash) == 0 {
		a.answer(w, "withdraw", storage.ErrNotFound)
		return
	}
	a.answer(w, "withdraw", a.Store.DeleteLink(r.Context(), hash))
}

func (a *API) setAccess(w http.ResponseWriter, r *http.Request, s storage.Session, _ storage.Account) {
	var in struct {
		Role    string   `json:"role"`
		FormIDs []string `json:"formIds"`
	}
	if !decode(w, r, 64<<10, &in) || !a.fresh(w, s) {
		return
	}
	if !validRole(in.Role) {
		reply(w, http.StatusUnprocessableEntity, "invalid_role")
		return
	}
	a.answer(w, "set access", a.Store.SetAccess(r.Context(), r.PathValue("aid"), in.Role, in.FormIDs))
}

// other loads the account of the path and refuses the own one, so that nobody
// locks themselves out by accident.
func (a *API) other(w http.ResponseWriter, r *http.Request, me storage.Account) (storage.Account, bool) {
	target, err := a.Store.Account(r.Context(), r.PathValue("aid"))
	if err != nil {
		a.answer(w, "load account", err)
		return target, false
	}
	if target.ID == me.ID {
		reply(w, http.StatusConflict, "own_account")
		return target, false
	}
	return target, true
}

func (a *API) deleteAccount(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	target, ok := a.other(w, r, me)
	if !ok || !a.fresh(w, s) {
		return
	}
	err := a.Store.DeleteAccount(r.Context(), target.ID)
	if errors.Is(err, storage.ErrNotErased) {
		a.Log.Warn("delete account", "error", err)
		err = nil
	}
	a.answer(w, "delete account", err)
}

func (a *API) disable(w http.ResponseWriter, r *http.Request, _ storage.Session, me storage.Account) {
	if target, ok := a.other(w, r, me); ok {
		a.answer(w, "disable", a.Store.Disable(r.Context(), target.ID, a.Auth.Now()))
	}
}

func (a *API) enable(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	if target, ok := a.other(w, r, me); ok && a.fresh(w, s) {
		a.answer(w, "enable", a.Store.Enable(r.Context(), target.ID))
	}
}

func (a *API) signOutAccount(w http.ResponseWriter, r *http.Request, _ storage.Session, me storage.Account) {
	if target, ok := a.other(w, r, me); ok {
		a.answer(w, "sign out", a.Store.DeleteSessions(r.Context(), target.ID, nil))
	}
}

func (a *API) reset(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	target, ok := a.other(w, r, me)
	if !ok || !a.fresh(w, s) {
		return
	}
	if !target.DisabledAt.IsZero() {
		reply(w, http.StatusConflict, "account_disabled")
		return
	}
	a.newLink(w, r, storage.Link{Purpose: storage.LinkReset, AccountID: target.ID, Email: target.Email, Name: target.Name,
		Role: target.Role, CreatedBy: me.ID, ExpiresAt: a.Auth.Now().Add(resetFor)})
}

// linked loads a valid link and says how long the password has to be.
func (a *API) linked(w http.ResponseWriter, r *http.Request, token string) (storage.Link, bool, bool) {
	l, err := a.Store.Link(r.Context(), auth.TokenHash(token), a.Auth.Now())
	if errors.Is(err, storage.ErrNotFound) {
		reply(w, http.StatusNotFound, "unknown_link")
		return l, false, false
	}
	keys := []storage.Key{}
	if err == nil && l.AccountID != "" {
		keys, err = a.Store.Keys(r.Context(), l.AccountID)
	}
	if err != nil {
		a.fail(w, "load link", err)
		return l, false, false
	}
	return l, a.secondFactor(l.Role, len(keys)), true
}

// showLink tells the person with the link what it is for.
func (a *API) showLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !a.read(w, r, &in) {
		return
	}
	if l, second, ok := a.linked(w, r, in.Token); ok {
		writeJSON(w, http.StatusOK, map[string]any{"purpose": l.Purpose, "email": l.Email, "name": l.Name, "minPassword": minLength(second)})
	}
}

// acceptLink creates the invited account and signs it in, or sets a new password.
func (a *API) acceptLink(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token    string `json:"token"`
		Password string `json:"password"`
	}
	if !a.read(w, r, &in) {
		return
	}
	l, second, ok := a.linked(w, r, in.Token)
	if !ok {
		return
	}
	if auth.CheckPassword(in.Password, second) != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_password")
		return
	}
	hash, err := auth.HashPassword(r.Context(), in.Password)
	if err != nil {
		a.fail(w, "hash password", err)
		return
	}
	account := storage.Account{ID: strings.ToLower(rand.Text()), PasswordHash: hash, CreatedAt: a.Auth.Now()}
	if l.Purpose == storage.LinkReset {
		err = a.Store.AcceptReset(r.Context(), l.TokenHash, hash, a.Auth.Now())
	} else {
		err = a.Store.AcceptInvitation(r.Context(), l.TokenHash, account, a.Auth.Now())
	}
	switch {
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_link")
	case errors.Is(err, storage.ErrExists):
		reply(w, http.StatusConflict, "email_taken")
	case err != nil:
		a.fail(w, "accept link", err)
	case l.Purpose == storage.LinkReset:
		// Signing in follows, with the second factor if there is one.
		setCookie(w, "", -1)
		writeJSON(w, http.StatusOK, state{})
	default:
		account.Email, account.Name, account.Role = l.Email, l.Name, l.Role
		a.start(w, r, account, http.StatusCreated)
	}
}

func (a *API) changePassword(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Current  string `json:"current"`
		Password string `json:"password"`
	}
	// The current password is a secret to guess, so attempts are limited.
	if !a.read(w, r, &in) {
		return
	}
	if _, err := a.Auth.Authenticate(r.Context(), account.Email, in.Current); errors.Is(err, auth.ErrSignIn) {
		reply(w, http.StatusForbidden, "wrong_password")
		return
	} else if err != nil {
		a.fail(w, "authenticate", err)
		return
	}
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return
	}
	if auth.CheckPassword(in.Password, a.secondFactor(account.Role, len(keys))) != nil {
		reply(w, http.StatusUnprocessableEntity, "invalid_password")
		return
	}
	hash, err := auth.HashPassword(r.Context(), in.Password)
	if err == nil {
		err = a.Store.SetPassword(r.Context(), account.ID, hash, s.TokenHash)
	}
	if err != nil {
		a.fail(w, "set password", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
