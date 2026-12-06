package adminapi

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/forms"
	"github.com/giordano137/leaveword/server/internal/storage"
)

// How long links work (ADR 0020).
const (
	inviteFor = 7 * 24 * time.Hour
	resetFor  = 24 * time.Hour
)

// staff lets only owners and admins through.
func (a *API) staff(next signedIn) signedIn {
	return func(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
		if !forms.Staff(account.Role) {
			reply(w, http.StatusForbidden, "not_allowed")
			return
		}
		next(w, r, s, account)
	}
}

// ownerOnly lets only the owner through.
func (a *API) ownerOnly(next signedIn) signedIn {
	return func(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
		if account.Role != storage.RoleOwner {
			reply(w, http.StatusForbidden, "not_allowed")
			return
		}
		next(w, r, s, account)
	}
}

// secondFactor says whether signing in to such an account asks for more than the
// password, which decides how long the password has to be.
func (a *API) secondFactor(role string, keys int) bool {
	return keys > 0 || forms.Staff(role) && a.RequireSecondFactor
}

func minLength(secondFactor bool) int {
	if secondFactor {
		return auth.MinPassword
	}
	return auth.MinPasswordAlone
}

type personInfo struct {
	ID       string       `json:"id"`
	Email    string       `json:"email"`
	Name     string       `json:"name"`
	Role     string       `json:"role"`
	Access   []accessInfo `json:"access"`
	Keys     int          `json:"keys"`
	LastSeen *time.Time   `json:"lastSeen,omitempty"`
	Disabled bool         `json:"disabled,omitempty"`
	Self     bool         `json:"self,omitempty"`
}

// accessInfo is the role a member has on one form, in a request and in an answer.
type accessInfo struct {
	FormID string `json:"formId"`
	Role   string `json:"role"`
}

func accessOf(list []storage.FormAccess) []accessInfo {
	out := make([]accessInfo, 0, len(list))
	for _, a := range list {
		out = append(out, accessInfo{a.FormID, a.Role})
	}
	return out
}

// access checks what an invitation or a change says about the forms. Only
// members are given roles on forms, for anyone else it is left out.
func access(w http.ResponseWriter, role string, in []accessInfo) ([]storage.FormAccess, bool) {
	out := []storage.FormAccess{}
	if role != storage.RoleMember {
		return out, true
	}
	if len(in) > 500 {
		reply(w, http.StatusUnprocessableEntity, "invalid_access")
		return nil, false
	}
	seen := map[string]int{}
	for _, a := range in {
		if a.FormID == "" || a.Role != storage.FormEditor && a.Role != storage.FormViewer {
			reply(w, http.StatusUnprocessableEntity, "invalid_access")
			return nil, false
		}
		if i, ok := seen[a.FormID]; ok {
			out[i].Role = a.Role
			continue
		}
		seen[a.FormID] = len(out)
		out = append(out, storage.FormAccess{FormID: a.FormID, Role: a.Role})
	}
	return out, true
}

type invitationInfo struct {
	ID      string       `json:"id"`
	Email   string       `json:"email"`
	Name    string       `json:"name"`
	Role    string       `json:"role"`
	Access  []accessInfo `json:"access"`
	Expires time.Time    `json:"expires"`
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
		info := personInfo{ID: p.ID, Email: p.Email, Name: p.Name, Role: p.Role, Access: accessOf(p.Access), Keys: p.Keys,
			Disabled: !p.DisabledAt.IsZero(), Self: p.ID == me.ID}
		if !p.LastSeen.IsZero() {
			info.LastSeen = &p.LastSeen
		}
		accounts = append(accounts, info)
	}
	for _, l := range links {
		if l.Purpose == storage.LinkInvite {
			// The hash names the invitation, the link cannot be derived from it.
			invitations = append(invitations, invitationInfo{hex.EncodeToString(l.TokenHash), l.Email, l.Name, l.Role, accessOf(l.Access), l.ExpiresAt})
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"accounts": accounts, "invitations": invitations})
}

// knownRole says whether a role of an account exists at all.
func knownRole(role string) bool { return forms.Rank(role) > 0 }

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
		Email  string       `json:"email"`
		Name   string       `json:"name"`
		Role   string       `json:"role"`
		Access []accessInfo `json:"access"`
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
	case !knownRole(in.Role):
		reply(w, http.StatusUnprocessableEntity, "invalid_role")
	case !forms.MayGrant(me.Role, in.Role):
		reply(w, http.StatusForbidden, "not_allowed")
	default:
		given, ok := access(w, in.Role, in.Access)
		if !ok {
			return
		}
		a.newLink(w, r, storage.Link{Purpose: storage.LinkInvite, Email: email, Name: name, Role: in.Role,
			Access: given, CreatedBy: me.ID, ExpiresAt: a.Auth.Now().Add(inviteFor)})
	}
}

// answer turns the error of a change to an account into a response.
func (a *API) answer(w http.ResponseWriter, what string, err error) {
	switch {
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_account")
	case errors.Is(err, storage.ErrOwner):
		reply(w, http.StatusConflict, "owner_stays")
	case errors.Is(err, storage.ErrHandOver):
		reply(w, http.StatusConflict, "not_an_admin")
	case err != nil:
		a.fail(w, what, err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// withdraw takes an invitation back. Like everything about accounts it follows the
// rank: an invitation for an admin is the owner's to withdraw.
func (a *API) withdraw(w http.ResponseWriter, r *http.Request, _ storage.Session, me storage.Account) {
	hash, err := hex.DecodeString(r.PathValue("lid"))
	if err != nil || len(hash) == 0 {
		a.answer(w, "withdraw", storage.ErrNotFound)
		return
	}
	l, err := a.Store.Link(r.Context(), hash, a.Auth.Now())
	switch {
	case err != nil:
		a.answer(w, "withdraw", err)
	case l.Purpose != storage.LinkInvite:
		a.answer(w, "withdraw", storage.ErrNotFound)
	case !forms.MayManage(me.Role, l.Role):
		reply(w, http.StatusForbidden, "not_allowed")
	default:
		a.answer(w, "withdraw", a.Store.DeleteLink(r.Context(), hash))
	}
}

func (a *API) setAccess(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	var in struct {
		Role   string       `json:"role"`
		Access []accessInfo `json:"access"`
	}
	if !decode(w, r, 64<<10, &in) || !a.fresh(w, s) {
		return
	}
	target, ok := a.other(w, r, me)
	if !ok {
		return
	}
	switch {
	case !knownRole(in.Role):
		reply(w, http.StatusUnprocessableEntity, "invalid_role")
	case !forms.MayGrant(me.Role, in.Role):
		reply(w, http.StatusForbidden, "not_allowed")
	default:
		given, ok := access(w, in.Role, in.Access)
		if ok {
			a.answer(w, "set access", a.Store.SetAccess(r.Context(), target.ID, in.Role, given))
		}
	}
}

// other loads the account of the path. It refuses the own one, so that nobody
// locks themselves out by accident, and any that is not of a lower rank:
// everyone manages the level below (ADR 0022).
func (a *API) other(w http.ResponseWriter, r *http.Request, me storage.Account) (storage.Account, bool) {
	target, err := a.Store.Account(r.Context(), r.PathValue("aid"))
	if err != nil {
		a.answer(w, "load account", err)
		return target, false
	}
	switch {
	case target.ID == me.ID:
		reply(w, http.StatusConflict, "own_account")
		return target, false
	case !forms.MayManage(me.Role, target.Role):
		reply(w, http.StatusForbidden, "not_allowed")
		return target, false
	}
	return target, true
}

// handOver makes an admin the owner. Only the owner may, and the one who does
// stays signed in on this device, as an admin.
func (a *API) handOver(w http.ResponseWriter, r *http.Request, s storage.Session, me storage.Account) {
	target, err := a.Store.Account(r.Context(), r.PathValue("aid"))
	if err != nil {
		a.answer(w, "load account", err)
		return
	}
	switch {
	case target.ID == me.ID:
		reply(w, http.StatusConflict, "own_account")
	case a.fresh(w, s):
		a.answer(w, "hand over", a.Store.HandOver(r.Context(), me.ID, target.ID, s.TokenHash))
	}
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
		a.start(w, r, account, http.StatusCreated, false)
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
