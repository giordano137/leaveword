package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/giordano137/leaveword/server/internal/storage"
)

const recoveryCodes = 10

// ErrKey is the answer to anything a key sends that does not check out.
var ErrKey = errors.New("the key was not accepted")

// KeyStore is what keys need from the database: the keys, and the account a key
// names when it signs in alone.
type KeyStore interface {
	storage.Keys
	Account(ctx context.Context, id string) (storage.Account, error)
}

// Keys handles passkeys and security keys.
type Keys struct {
	Store KeyStore
	web   *webauthn.WebAuthn
}

// NewKeys binds keys to the address the dashboard is reached at, such as
// https://feedback.example.org. Keys registered for one host work nowhere else.
func NewKeys(store KeyStore, publicURL string) (*Keys, error) {
	u, err := url.Parse(strings.TrimSuffix(publicURL, "/"))
	if err != nil || u.Hostname() == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.User != nil ||
		(u.Scheme != "https" && !(u.Scheme == "http" && u.Hostname() == "localhost")) {
		return nil, errors.New("PUBLIC_URL must look like https://feedback.example.org (http only for localhost)")
	}
	timeout := webauthn.TimeoutConfig{Enforce: true, Timeout: passwordStageFor, TimeoutUVD: passwordStageFor}
	web, err := webauthn.New(&webauthn.Config{
		RPID: u.Hostname(), RPDisplayName: "leaveword", RPOrigins: []string{u.Scheme + "://" + u.Host},
		Timeouts: webauthn.TimeoutsConfig{Login: timeout, Registration: timeout},
	})
	if err != nil {
		return nil, err
	}
	return &Keys{Store: store, web: web}, nil
}

// user presents an account to the library. It gets the random ID of the
// account, not the email address, as handle.
type user struct {
	account     storage.Account
	credentials []webauthn.Credential
}

func (u user) WebAuthnID() []byte                         { return []byte(u.account.ID) }
func (u user) WebAuthnName() string                       { return u.account.Email }
func (u user) WebAuthnDisplayName() string                { return u.account.Name }
func (u user) WebAuthnCredentials() []webauthn.Credential { return u.credentials }

func (k *Keys) user(ctx context.Context, account storage.Account) (user, error) {
	stored, err := k.Store.Keys(ctx, account.ID)
	if err != nil {
		return user{}, err
	}
	u := user{account: account}
	for _, s := range stored {
		var c webauthn.Credential
		if err := json.Unmarshal(s.Data, &c); err != nil {
			return user{}, err
		}
		u.credentials = append(u.credentials, c)
	}
	return u, nil
}

// ceremony is what is kept between the question and the answer.
type ceremony struct {
	Register bool
	Data     webauthn.SessionData
}

func (k *Keys) keep(ctx context.Context, tokenHash []byte, register bool, data *webauthn.SessionData) error {
	b, err := json.Marshal(ceremony{register, *data})
	if err != nil {
		return err
	}
	return k.Store.SetChallenge(ctx, tokenHash, b)
}

func (k *Keys) take(ctx context.Context, tokenHash []byte, register bool) (webauthn.SessionData, error) {
	b, err := k.Store.TakeChallenge(ctx, tokenHash)
	if errors.Is(err, storage.ErrNotFound) {
		return webauthn.SessionData{}, ErrKey
	}
	if err != nil {
		return webauthn.SessionData{}, err
	}
	var c ceremony
	if err := json.Unmarshal(b, &c); err != nil || c.Register != register {
		return webauthn.SessionData{}, ErrKey
	}
	return c.Data, nil
}

// BeginAdd returns what the browser needs to create a key.
func (k *Keys) BeginAdd(ctx context.Context, account storage.Account, session storage.Session) (any, error) {
	u, err := k.user(ctx, account)
	if err != nil {
		return nil, err
	}
	options, data, err := k.web.BeginRegistration(u,
		webauthn.WithExclusions(webauthn.Credentials(u.credentials).CredentialDescriptors()),
		// A discoverable key, so that signing in with it alone stays possible later.
		webauthn.WithResidentKeyRequirement(protocol.ResidentKeyRequirementPreferred))
	if err != nil {
		return nil, err
	}
	return options, k.keep(ctx, session.TokenHash, true, data)
}

// FinishAdd checks the answer of the browser and stores the key. With
// onlyFirst it fails if the account has a key by now.
func (k *Keys) FinishAdd(ctx context.Context, account storage.Account, session storage.Session, name string, response []byte, onlyFirst bool, key storage.Key) error {
	data, err := k.take(ctx, session.TokenHash, true)
	if err != nil {
		return err
	}
	u, err := k.user(ctx, account)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(response)
	if err != nil {
		return ErrKey
	}
	credential, err := k.web.CreateCredential(u, data, parsed)
	if err != nil {
		return ErrKey
	}
	b, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	key.ID, key.AccountID, key.Name, key.Data = credential.ID, account.ID, name, b
	return k.Store.AddKey(ctx, key, onlyFirst)
}

// BeginUse returns the challenge for the keys of an account.
func (k *Keys) BeginUse(ctx context.Context, account storage.Account, session storage.Session) (any, error) {
	u, err := k.user(ctx, account)
	if err != nil {
		return nil, err
	}
	if len(u.credentials) == 0 {
		return nil, ErrKey
	}
	options, data, err := k.web.BeginLogin(u)
	if err != nil {
		return nil, err
	}
	return options, k.keep(ctx, session.TokenHash, false, data)
}

// FinishUse checks the signature of a key.
func (k *Keys) FinishUse(ctx context.Context, account storage.Account, session storage.Session, response []byte, key storage.Key) error {
	data, err := k.take(ctx, session.TokenHash, false)
	if err != nil {
		return err
	}
	u, err := k.user(ctx, account)
	if err != nil {
		return err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return ErrKey
	}
	credential, err := k.web.ValidateLogin(u, data, parsed)
	// A counter that went backwards means there may be a copy of the key.
	if err != nil || credential.Authenticator.CloneWarning {
		return ErrKey
	}
	b, err := json.Marshal(credential)
	if err != nil {
		return err
	}
	return k.Store.UseKey(ctx, account.ID, credential.ID, b, key.UsedAt)
}

// NewRecoveryCodes replaces the codes of an account and returns the new ones.
// This is the only time they can be read.
func NewRecoveryCodes(ctx context.Context, store storage.Keys, accountID string) ([]string, error) {
	codes := make([]string, recoveryCodes)
	hashes := make([][]byte, recoveryCodes)
	for i := range codes {
		t := strings.ToLower(rand.Text()) // 16 of its characters are 80 bits
		codes[i] = t[0:4] + "-" + t[4:8] + "-" + t[8:12] + "-" + t[12:16]
		hashes[i] = recoveryHash(codes[i])
	}
	return codes, store.ReplaceRecoveryCodes(ctx, accountID, hashes)
}

// recoveryHash ignores case, spaces and dashes, as people type codes.
func recoveryHash(code string) []byte {
	clean := strings.NewReplacer("-", "", " ", "").Replace(strings.ToLower(code))
	sum := sha256.Sum256([]byte(clean))
	return sum[:]
}

// UseRecoveryCode consumes a code, or returns ErrKey.
func UseRecoveryCode(ctx context.Context, store storage.Keys, accountID, code string) error {
	err := store.UseRecoveryCode(ctx, accountID, recoveryHash(code))
	if errors.Is(err, storage.ErrNotFound) {
		return ErrKey
	}
	return err
}

// BeginSignIn starts a sign-in with a key alone, before anyone is known. The browser
// offers the passkeys it holds for this site and the person chooses one. The answer
// has to prove the person was there (touch, face, PIN): that is what makes a key
// alone as much as a password and a key together. The value returned goes back with
// the answer, only a hash of it is kept.
func (k *Keys) BeginSignIn(ctx context.Context, now time.Time) (options any, ceremony string, err error) {
	options, data, err := k.web.BeginDiscoverableLogin(webauthn.WithUserVerification(protocol.VerificationRequired))
	if err != nil {
		return nil, "", err
	}
	b, err := json.Marshal(data)
	if err != nil {
		return nil, "", err
	}
	ceremony = rand.Text() + rand.Text()
	return options, ceremony, k.Store.SetLoginChallenge(ctx, TokenHash(ceremony), b, now, now.Add(passwordStageFor))
}

// FinishSignIn checks the answer and returns the account whose key it was. Anything
// that does not check out is ErrKey, whatever the reason: no such ceremony or one
// that was answered or has expired, a key nobody knows, an answer that does not show
// the person was there, a disabled account.
func (k *Keys) FinishSignIn(ctx context.Context, ceremony string, response []byte, now time.Time) (storage.Account, error) {
	b, err := k.Store.TakeLoginChallenge(ctx, TokenHash(ceremony), now)
	if errors.Is(err, storage.ErrNotFound) {
		return storage.Account{}, ErrKey
	}
	if err != nil {
		return storage.Account{}, err
	}
	var data webauthn.SessionData
	if err := json.Unmarshal(b, &data); err != nil {
		return storage.Account{}, ErrKey
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(response)
	if err != nil {
		return storage.Account{}, ErrKey
	}
	var account storage.Account
	who, credential, err := k.web.ValidatePasskeyLogin(func(_, handle []byte) (webauthn.User, error) {
		a, err := k.Store.Account(ctx, string(handle))
		if err != nil {
			return nil, err
		}
		account = a
		return k.user(ctx, a)
	}, data, parsed)
	// A counter that went backwards means there may be a copy of the key.
	// A key is a second factor until its person says it may sign in alone. The answer
	// is the same as for any other failure.
	if err != nil || who == nil || credential == nil || credential.Authenticator.CloneWarning || !account.DisabledAt.IsZero() ||
		!account.PasskeyLogin {
		return storage.Account{}, ErrKey
	}
	raw, err := json.Marshal(credential)
	if err != nil {
		return storage.Account{}, err
	}
	return account, k.Store.UseKey(ctx, account.ID, credential.ID, raw, now)
}
