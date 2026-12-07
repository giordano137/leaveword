package adminapi

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
)

const (
	present  = 0x01 // the flags of an answer: the person was there ...
	verified = 0x04 // ... and proved it with touch, face or PIN
)

// signIn answers a challenge the way a passkey does: it names the account it belongs to.
func (a *authenticator) signIn(options map[string]any, handle string, flags byte) string {
	client := a.clientData("webauthn.get", options)
	data := a.data(flags, nil)
	hash := sha256.Sum256(client)
	digest := sha256.Sum256(append(append([]byte{}, data...), hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, digest[:])
	if err != nil {
		a.t.Fatal(err)
	}
	return a.credential(map[string]any{"clientDataJSON": b64(client), "authenticatorData": b64(data), "signature": b64(signature),
		"userHandle": b64([]byte(handle))})
}

// begin asks for a challenge as someone who is not signed in.
func (c *client) begin() (options map[string]any, ceremony string) {
	c.t.Helper()
	code, out := c.do("POST", "session/passkey/begin", "")
	if code != 200 {
		c.t.Fatalf("begin: %d %v", code, out)
	}
	return out["options"].(map[string]any), out["ceremony"].(string)
}

func (c *client) answer(ceremony, credential string) (int, map[string]any) {
	c.t.Helper()
	return c.do("POST", "session/passkey", `{"ceremony":"`+ceremony+`","credential":`+credential+`}`)
}

// owner has a key and the operator asks for it, so the password alone leads to the second step.
func withPasskey(t *testing.T) (*API, *client, *time.Time, *authenticator, string) {
	t.Helper()
	api, c, now := withKeys(t, true)
	stick := newAuthenticator(t)
	c.do("POST", "setup", admin)
	if code, out := c.add(stick); code != 201 {
		t.Fatalf("add a key: %d %v", code, out)
	}
	ada, err := api.Store.AccountByEmail(context.Background(), "ada@example.org")
	if err != nil {
		t.Fatal(err)
	}
	api.Starts = ratelimit.New(1000, time.Hour)
	// The person turned it on: without that a key does not sign in alone.
	if err := api.Store.SetPasskeyLogin(context.Background(), ada.ID, true); err != nil {
		t.Fatal(err)
	}
	return api, c, now, stick, ada.ID
}

func TestAKeyDoesNotSignInAloneUnlessItsPersonSaidSo(t *testing.T) {
	api, c, _, stick, id := withPasskey(t)
	if err := api.Store.SetPasskeyLogin(context.Background(), id, false); err != nil {
		t.Fatal(err)
	}
	x := &client{t: t, h: c.h}
	options, ceremony := x.begin()
	// The same answer as for a key that is not accepted at all.
	if code, out := x.answer(ceremony, stick.signIn(options, id, present|verified)); code != 401 || out["result"] != "key_not_accepted" {
		t.Errorf("a key with the switch off: %d %v", code, out)
	}
	if code, _ := x.do("GET", "forms", ""); code != 401 {
		t.Error("signed in with a key that may not sign in alone")
	}
	// It is still the second step after the password.
	y := &client{t: t, h: c.h}
	if _, out := y.do("POST", "session", login); out["next"] != "use_key" {
		t.Errorf("password: %v", out)
	}
}

func TestTurningOnTheSignInWithAKeyNeedsARecentSignIn(t *testing.T) {
	api, c, now, stick, id := withPasskey(t)
	ctx := context.Background()
	off := func() { api.Store.SetPasskeyLogin(ctx, id, false) }
	on := func() bool { a, _ := api.Store.Account(ctx, id); return a.PasskeyLogin }
	off()
	*now = now.Add(stale)
	if _, out := c.do("PUT", "passkey-login", `{"enabled":true}`); out["result"] != "sign_in_again" || on() {
		t.Fatalf("stale: %v, on: %v", out, on())
	}
	// Turning it off never asks.
	api.Store.SetPasskeyLogin(ctx, id, true)
	if code, _ := c.do("PUT", "passkey-login", `{"enabled":false}`); code != 204 || on() {
		t.Errorf("turn off while stale: %d, on: %v", code, on())
	}
	// Fresh again, it can be turned on, and the state tells it.
	_, options := c.do("POST", "confirm/begin", "")
	if code, out := c.do("POST", "confirm", `{"credential":`+stick.get(options)+`}`); code != 204 {
		t.Fatalf("confirm: %d %v", code, out)
	}
	off()
	if code, out := c.do("PUT", "passkey-login", `{"enabled":true}`); code != 204 || !on() {
		t.Fatalf("turn on while fresh: %d %v, on: %v", code, out, on())
	}
	if _, out := c.do("GET", "state", ""); out["account"].(map[string]any)["passkeyLogin"] != true {
		t.Errorf("the state does not tell: %v", out)
	}
}

func TestTheSignInWithAKeyNeedsAKey(t *testing.T) {
	_, c, _ := withKeys(t, false)
	c.do("POST", "setup", admin)
	if code, out := c.do("PUT", "passkey-login", `{"enabled":true}`); code != 409 || out["result"] != "no_key" {
		t.Errorf("without a key: %d %v", code, out)
	}
}

func TestSignInWithAPasskeyAlone(t *testing.T) {
	_, c, _, stick, id := withPasskey(t)
	x := &client{t: t, h: c.h}
	// The password alone only leads to the second step, the key alone leads in.
	if _, out := (&client{t: t, h: c.h}).do("POST", "session", login); out["next"] != "use_key" {
		t.Fatalf("password: %v", out)
	}
	options, ceremony := x.begin()
	if allowed := options["publicKey"].(map[string]any)["allowCredentials"]; allowed != nil && len(allowed.([]any)) != 0 {
		t.Errorf("the browser is told which keys to use, so nobody can be found by guessing: %v", allowed)
	}
	code, out := x.answer(ceremony, stick.signIn(options, id, present|verified))
	if code != 200 || out["account"] == nil || out["next"] != nil {
		t.Fatalf("sign in with a key: %d %v", code, out)
	}
	if out["account"].(map[string]any)["email"] != "ada@example.org" {
		t.Errorf("signed in as %v", out["account"])
	}
	if code, _ := x.do("GET", "forms", ""); code != 200 {
		t.Errorf("a full session: %d", code)
	}
	// Signing in is the proof, a recent one: no second question for what needs it.
	if _, out := x.do("POST", "recovery-codes", ""); out["result"] == "sign_in_again" {
		t.Errorf("a sign-in with a key is not recent: %v", out)
	}
}

func TestAPasskeyHasToShowThatThePersonWasThere(t *testing.T) {
	_, c, _, stick, id := withPasskey(t)
	x := &client{t: t, h: c.h}
	options, ceremony := x.begin()
	// Present, but not verified: anyone holding the device could have done it.
	if code, out := x.answer(ceremony, stick.signIn(options, id, present)); code != 401 || out["result"] != "key_not_accepted" {
		t.Errorf("without the proof: %d %v", code, out)
	}
	if code, _ := x.do("GET", "forms", ""); code != 401 {
		t.Error("signed in without the proof")
	}
}

func TestAPasskeyAnswerIsAcceptedOnceAndOnlyForAWhile(t *testing.T) {
	_, c, now, stick, id := withPasskey(t)
	x := &client{t: t, h: c.h}
	options, ceremony := x.begin()
	answer := stick.signIn(options, id, present|verified)
	if code, _ := x.answer(ceremony, answer); code != 200 {
		t.Fatalf("first answer: %d", code)
	}
	y := &client{t: t, h: c.h}
	if code, out := y.answer(ceremony, answer); code != 401 {
		t.Errorf("the same answer again: %d %v", code, out)
	}
	// An answer after the time is up.
	options, ceremony = y.begin()
	late := stick.signIn(options, id, present|verified)
	*now = now.Add(6 * time.Minute)
	if code, out := y.answer(ceremony, late); code != 401 {
		t.Errorf("too late: %d %v", code, out)
	}
	if code, out := y.answer("no such ceremony", late); code != 401 {
		t.Errorf("an unknown ceremony: %d %v", code, out)
	}
}

func TestAPasskeyIsAcceptedForItsOwnerOnly(t *testing.T) {
	api, c, _, stick, id := withPasskey(t)
	hash, _ := auth.HashPassword(context.Background(), password)
	if err := api.Store.CreateAccount(context.Background(), storage.Account{ID: "eve", Email: "eve@example.org", Name: "Eve", PasswordHash: hash,
		Role: storage.RoleMember, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	x := &client{t: t, h: c.h}
	for name, handle := range map[string]string{"another account": "eve", "nobody": "nobody", "a handle with nothing in it": " "} {
		options, ceremony := x.begin()
		if code, out := x.answer(ceremony, stick.signIn(options, handle, present|verified)); code != 401 || out["result"] != "key_not_accepted" {
			t.Errorf("%s: %d %v", name, code, out)
		}
	}
	// A key somebody made up, with the right name on it.
	stranger := newAuthenticator(t)
	stranger.id = stick.id
	options, ceremony := x.begin()
	if code, out := x.answer(ceremony, stranger.signIn(options, id, present|verified)); code != 401 {
		t.Errorf("a key that is not the registered one: %d %v", code, out)
	}
	// And for another site.
	stick.origin = "https://evil.example"
	options, ceremony = x.begin()
	if code, out := x.answer(ceremony, stick.signIn(options, id, present|verified)); code != 401 {
		t.Errorf("signed for another site: %d %v", code, out)
	}
}

func TestADisabledAccountDoesNotSignInWithAPasskey(t *testing.T) {
	api, c, _, _, _ := withPasskey(t)
	ctx := context.Background()
	hash, _ := auth.HashPassword(ctx, password)
	if err := api.Store.CreateAccount(ctx, storage.Account{ID: "eve", Email: "eve@example.org", Name: "Eve", PasswordHash: hash,
		Role: storage.RoleMember, CreatedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	eve := &client{t: t, h: c.h}
	eve.do("POST", "session", strings.Replace(login, "ada@", "eve@", 1))
	mine := newAuthenticator(t)
	if code, out := eve.add(mine); code != 201 && code != 200 {
		t.Fatalf("eve adds a key: %d %v", code, out)
	}
	if err := api.Store.SetPasskeyLogin(ctx, "eve", true); err != nil {
		t.Fatal(err)
	}
	x := &client{t: t, h: c.h}
	options, ceremony := x.begin()
	if code, out := x.answer(ceremony, mine.signIn(options, "eve", present|verified)); code != 200 {
		t.Fatalf("a member signs in with a key: %d %v", code, out)
	}
	if err := api.Store.Disable(ctx, "eve", time.Now()); err != nil {
		t.Fatal(err)
	}
	y := &client{t: t, h: c.h}
	options, ceremony = y.begin()
	if code, out := y.answer(ceremony, mine.signIn(options, "eve", present|verified)); code != 401 {
		t.Errorf("a disabled account: %d %v", code, out)
	}
}

func TestPasskeySignInIsLimited(t *testing.T) {
	api, c, _, stick, id := withPasskey(t)
	api.Starts = ratelimit.New(2, time.Hour)
	x := &client{t: t, h: c.h}
	x.begin()
	x.begin()
	if code, _ := x.do("POST", "session/passkey/begin", ""); code != 429 {
		t.Errorf("too many challenges: %d", code)
	}
	// Answers are limited like attempts at a password.
	api.Starts = ratelimit.New(1000, time.Hour)
	api.Limiter = ratelimit.New(2, time.Hour)
	y := &client{t: t, h: c.h}
	options, ceremony := y.begin()
	bad := stick.signIn(options, id, present)
	y.answer(ceremony, bad)
	y.answer(ceremony, bad)
	if code, _ := y.answer(ceremony, bad); code != 429 {
		t.Errorf("too many answers: %d", code)
	}
}

func TestSignedOutStateTellsThatAKeyCanSignIn(t *testing.T) {
	_, c, _, _, _ := withPasskey(t)
	if _, out := (&client{t: t, h: c.h}).do("GET", "state", ""); out["passkey"] != true {
		t.Errorf("state with PUBLIC_URL: %v", out)
	}
	// Without PUBLIC_URL there are no keys, and the dashboard shows no button.
	_, plain, _ := setup(t, false)
	plain.do("POST", "setup", admin)
	if _, out := (&client{t: t, h: plain.h}).do("GET", "state", ""); out["passkey"] != nil {
		t.Errorf("state without PUBLIC_URL: %v", out)
	}
	if code, _ := (&client{t: t, h: plain.h}).do("POST", "session/passkey/begin", ""); code != 409 {
		t.Errorf("begin without PUBLIC_URL: %d", code)
	}
}
