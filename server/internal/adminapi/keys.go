package adminapi

import (
	"encoding/base64"
	"encoding/json"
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

// Answers of authenticators can carry certificates.
const maxKeyBody = 64 << 10

// partly passes any good session on, including one after the password alone.
// Each handler behind it has to decide what that stage may do.
func (a *API) partly(next signedIn) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s, account, err := a.current(r)
		switch {
		case errors.Is(err, auth.ErrSignIn):
			reply(w, http.StatusUnauthorized, "sign_in_required")
		case err != nil:
			a.fail(w, "resume session", err)
		default:
			next(w, r, s, account)
		}
	}
}

// mayAdd says whether the session may register a key: after a recent full
// sign-in, or after the password alone while the account has no key at all.
// Otherwise whoever knows the password could add a key of their own.
func (a *API) mayAdd(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) bool {
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return false
	}
	if s.Stage == storage.StageFull {
		return a.fresh(w, s)
	}
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return false
	}
	if len(keys) > 0 {
		reply(w, http.StatusForbidden, "second_step_required")
		return false
	}
	return true
}

func (a *API) fresh(w http.ResponseWriter, s storage.Session) bool {
	if !a.Auth.Fresh(s) {
		reply(w, http.StatusForbidden, "sign_in_again")
		return false
	}
	return true
}

type keyInfo struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	Created time.Time  `json:"created"`
	Used    *time.Time `json:"used,omitempty"`
}

func (a *API) listKeys(w http.ResponseWriter, r *http.Request, _ storage.Session, account storage.Account) {
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return
	}
	codes, err := a.Store.RecoveryCodesLeft(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "count codes", err)
		return
	}
	out := []keyInfo{}
	for _, k := range keys {
		info := keyInfo{ID: base64.RawURLEncoding.EncodeToString(k.ID), Name: k.Name, Created: k.CreatedAt}
		if !k.UsedAt.IsZero() {
			info.Used = &k.UsedAt
		}
		out = append(out, info)
	}
	writeJSON(w, http.StatusOK, map[string]any{"keys": out, "recoveryCodesLeft": codes})
}

func (a *API) beginAdd(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	if !a.mayAdd(w, r, s, account) {
		return
	}
	options, err := a.Keys.BeginAdd(r.Context(), account, s)
	if err != nil {
		a.fail(w, "begin adding a key", err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

func (a *API) finishAdd(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Name       string          `json:"name"`
		Credential json.RawMessage `json:"credential"`
	}
	if !decode(w, r, maxKeyBody, &in) || !a.mayAdd(w, r, s, account) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 60 || strings.ContainsFunc(name, unicode.IsControl) {
		reply(w, http.StatusUnprocessableEntity, "invalid_name")
		return
	}
	partial := s.Stage != storage.StageFull
	err := a.Keys.FinishAdd(r.Context(), account, s, name, in.Credential, partial, storage.Key{CreatedAt: a.Auth.Now()})
	switch {
	case errors.Is(err, auth.ErrKey):
		reply(w, http.StatusUnprocessableEntity, "key_not_accepted")
		return
	case errors.Is(err, storage.ErrExists):
		reply(w, http.StatusConflict, "key_exists")
		return
	case err != nil:
		a.fail(w, "add key", err)
		return
	}
	// The first key brings the recovery codes.
	out := struct {
		RecoveryCodes []string `json:"recoveryCodes,omitempty"`
	}{}
	left, err := a.Store.RecoveryCodesLeft(r.Context(), account.ID)
	if err == nil && left == 0 {
		out.RecoveryCodes, err = auth.NewRecoveryCodes(r.Context(), a.Store, account.ID)
	}
	if err != nil {
		a.fail(w, "create recovery codes", err)
		return
	}
	if partial && !a.complete(w, r) {
		return
	}
	writeJSON(w, http.StatusCreated, out)
}

// complete turns the session after the password into a full one.
func (a *API) complete(w http.ResponseWriter, r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		reply(w, http.StatusUnauthorized, "sign_in_required")
		return false
	}
	token, err := a.Auth.Complete(r.Context(), c.Value)
	if errors.Is(err, auth.ErrSignIn) {
		reply(w, http.StatusUnauthorized, "sign_in_required")
		return false
	}
	if err != nil {
		a.fail(w, "complete sign-in", err)
		return false
	}
	setCookie(w, token, int(a.Auth.Lifetimes.Max/time.Second))
	return true
}

func (a *API) deleteKey(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	if !a.fresh(w, s) {
		return
	}
	id, err := base64.RawURLEncoding.DecodeString(r.PathValue("id"))
	if err != nil || len(id) == 0 {
		reply(w, http.StatusNotFound, "unknown_key")
		return
	}
	err = a.Store.DeleteKey(r.Context(), account.ID, id, forms.Staff(account.Role) && a.RequireSecondFactor)
	switch {
	case errors.Is(err, storage.ErrNotFound):
		reply(w, http.StatusNotFound, "unknown_key")
	case errors.Is(err, storage.ErrLastKey):
		reply(w, http.StatusConflict, "last_key")
	case err != nil:
		a.fail(w, "delete key", err)
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

func (a *API) newCodes(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	if !a.fresh(w, s) {
		return
	}
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return
	}
	if len(keys) == 0 {
		reply(w, http.StatusConflict, "no_key")
		return
	}
	codes, err := auth.NewRecoveryCodes(r.Context(), a.Store, account.ID)
	if err != nil {
		a.fail(w, "create recovery codes", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"recoveryCodes": codes})
}

// second guards the routes of the second step of signing in.
func (a *API) second(w http.ResponseWriter, s storage.Session) bool {
	if s.Stage != storage.StagePassword {
		reply(w, http.StatusConflict, "already_signed_in")
		return false
	}
	return true
}

func (a *API) beginUse(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	if !a.second(w, s) {
		return
	}
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	options, err := a.Keys.BeginUse(r.Context(), account, s)
	if errors.Is(err, auth.ErrKey) {
		reply(w, http.StatusConflict, "no_key")
		return
	}
	if err != nil {
		a.fail(w, "begin using a key", err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

func (a *API) finishUse(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Credential json.RawMessage `json:"credential"`
	}
	if !a.second(w, s) || !decode(w, r, maxKeyBody, &in) {
		return
	}
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	err := a.Keys.FinishUse(r.Context(), account, s, in.Credential, storage.Key{UsedAt: a.Auth.Now()})
	if errors.Is(err, auth.ErrKey) {
		reply(w, http.StatusUnauthorized, "key_not_accepted")
		return
	}
	if err != nil {
		a.fail(w, "use key", err)
		return
	}
	if a.complete(w, r) {
		writeJSON(w, http.StatusOK, a.signedInState(storage.StageFull, account, true))
	}
}

// recover accepts a recovery code instead of a key. Guessing is limited like
// guessing a password.
func (a *API) recover(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Code string `json:"code"`
	}
	if !a.second(w, s) || !a.read(w, r, &in) {
		return
	}
	err := auth.UseRecoveryCode(r.Context(), a.Store, account.ID, in.Code)
	if errors.Is(err, auth.ErrKey) {
		reply(w, http.StatusUnauthorized, "wrong_code")
		return
	}
	if err != nil {
		a.fail(w, "use recovery code", err)
		return
	}
	if a.complete(w, r) {
		writeJSON(w, http.StatusOK, a.signedInState(storage.StageFull, account, true))
	}
}

// beginConfirm starts proving who is there again, with a key. It is the same
// challenge as for the second step of a sign-in. Whoever has no key confirms
// with the password.
func (a *API) beginConfirm(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	options, err := a.Keys.BeginUse(r.Context(), account, s)
	if errors.Is(err, auth.ErrKey) {
		reply(w, http.StatusConflict, "no_key")
		return
	}
	if err != nil {
		a.fail(w, "begin confirming", err)
		return
	}
	writeJSON(w, http.StatusOK, options)
}

// confirm renews the time of the last sign-in of this session, for the changes
// that ask for a recent one, without signing in anew. It asks for what a
// sign-in asks for last: the key of an account that has one, and only then. The
// password of such an account would be less than the account has to give, and
// someone who holds a stolen session must not be able to use it to get past the key.
func (a *API) confirm(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Credential json.RawMessage `json:"credential"`
		Password   string          `json:"password"`
	}
	if !decode(w, r, maxKeyBody, &in) {
		return
	}
	keys, err := a.Store.Keys(r.Context(), account.ID)
	if err != nil {
		a.fail(w, "list keys", err)
		return
	}
	switch {
	case len(keys) > 0 && in.Password != "":
		reply(w, http.StatusConflict, "key_required")
		return
	case len(keys) > 0:
		if a.Keys == nil {
			reply(w, http.StatusConflict, "public_url_missing")
			return
		}
		err = a.Keys.FinishUse(r.Context(), account, s, in.Credential, storage.Key{UsedAt: a.Auth.Now()})
		if errors.Is(err, auth.ErrKey) {
			reply(w, http.StatusUnauthorized, "key_not_accepted")
			return
		}
	default:
		// A secret to guess, so attempts are limited like at the sign-in.
		if !a.Limiter.Allow(a.Clients.Client(r)) {
			reply(w, http.StatusTooManyRequests, "too_many_requests")
			return
		}
		_, err = a.Auth.Authenticate(r.Context(), account.Email, in.Password)
		if errors.Is(err, auth.ErrSignIn) {
			reply(w, http.StatusForbidden, "wrong_password")
			return
		}
	}
	if err == nil {
		err = a.Store.ConfirmSession(r.Context(), s.TokenHash, a.Auth.Now())
	}
	if err != nil {
		a.fail(w, "confirm", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// beginPasskey hands a challenge to someone who is not signed in. Anyone may ask, so
// it is limited per client, and each one lives only a few minutes.
func (a *API) beginPasskey(w http.ResponseWriter, r *http.Request) {
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	if a.Starts != nil && !a.Starts.Allow(a.Clients.Client(r)) {
		reply(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	options, ceremony, err := a.Keys.BeginSignIn(r.Context(), a.Auth.Now())
	if err != nil {
		a.fail(w, "begin a sign-in with a key", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"options": options, "ceremony": ceremony})
}

// passkey signs in with a key alone. The key has to show that the person was there
// (touch, face, PIN), which is why it counts as the password and the key together.
func (a *API) passkey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Ceremony   string          `json:"ceremony"`
		Credential json.RawMessage `json:"credential"`
	}
	if a.Keys == nil {
		reply(w, http.StatusConflict, "public_url_missing")
		return
	}
	// Answers are guessed at like a password, so they are limited like one.
	if !a.Limiter.Allow(a.Clients.Client(r)) {
		reply(w, http.StatusTooManyRequests, "too_many_requests")
		return
	}
	if !decode(w, r, maxKeyBody, &in) {
		return
	}
	account, err := a.Keys.FinishSignIn(r.Context(), in.Ceremony, in.Credential, a.Auth.Now())
	if errors.Is(err, auth.ErrKey) {
		reply(w, http.StatusUnauthorized, "key_not_accepted")
		return
	}
	if err != nil {
		a.fail(w, "sign in with a key", err)
		return
	}
	a.start(w, r, account, http.StatusOK, true)
}

// setPasskeyLogin switches whether a key of this account signs in without the
// password. Turning it on makes the account easier to enter, so it needs a recent
// sign-in. Turning it off never does, and is always allowed.
func (a *API) setPasskeyLogin(w http.ResponseWriter, r *http.Request, s storage.Session, account storage.Account) {
	var in struct {
		Enabled bool `json:"enabled"`
	}
	if !decode(w, r, 1<<10, &in) {
		return
	}
	if in.Enabled {
		if !a.fresh(w, s) {
			return
		}
		keys, err := a.Store.Keys(r.Context(), account.ID)
		if err != nil {
			a.fail(w, "list keys", err)
			return
		}
		if len(keys) == 0 {
			reply(w, http.StatusConflict, "no_key")
			return
		}
	}
	if err := a.Store.SetPasskeyLogin(r.Context(), account.ID, in.Enabled); err != nil {
		a.fail(w, "switch the sign-in with a key", err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
