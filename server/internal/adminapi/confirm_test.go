package adminapi

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
)

const stale = 11 * time.Minute // a sign-in is recent for ten

func TestConfirmWithThePassword(t *testing.T) {
	api, c, _ := setup(t, false)
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	c.do("POST", "setup", admin)
	invite := `{"email":"x@example.org","name":"X","role":"member","access":[]}`
	if code, out := c.do("POST", "invitations", invite); code != 201 {
		t.Fatalf("invite: %d %v", code, out)
	}
	cookie := c.cookie.Value

	now = now.Add(stale)
	if _, out := c.do("POST", "invitations", invite); out["result"] != "sign_in_again" {
		t.Fatalf("stale: %v", out)
	}
	api.Limiter = ratelimit.New(3, time.Hour)
	if code, out := c.do("POST", "confirm", `{"password":"wrong password here"}`); code != 403 || out["result"] != "wrong_password" {
		t.Errorf("wrong password: %d %v", code, out)
	}
	if _, out := c.do("POST", "invitations", invite); out["result"] != "sign_in_again" {
		t.Errorf("a wrong password confirmed: %v", out)
	}
	if code, out := c.do("POST", "confirm", `{"password":"`+password+`"}`); code != 204 {
		t.Fatalf("confirm: %d %v", code, out)
	}
	if code, out := c.do("POST", "invitations", invite); code != 201 {
		t.Errorf("after confirming: %d %v", code, out)
	}
	// It is the same session: nothing was signed in anew.
	if c.cookie.Value != cookie {
		t.Error("confirming changed the session")
	}

	// Guessing is limited like at the sign-in.
	now = now.Add(stale)
	c.do("POST", "confirm", `{"password":"wrong password here"}`)
	if code, out := c.do("POST", "confirm", `{"password":"wrong password here"}`); code != 429 {
		t.Errorf("too many attempts: %d %v", code, out)
	}
	if _, out := c.do("POST", "invitations", invite); out["result"] != "sign_in_again" {
		t.Errorf("still stale: %v", out)
	}
}

func TestConfirmWithAKey(t *testing.T) {
	_, c, now := withKeys(t, true)
	stick := newAuthenticator(t)
	c.do("POST", "setup", admin)
	if code, out := c.add(stick); code != 201 {
		t.Fatalf("add a key: %d %v", code, out)
	}
	cookie := c.cookie.Value
	*now = now.Add(stale)
	if _, out := c.do("POST", "recovery-codes", ""); out["result"] != "sign_in_again" {
		t.Fatalf("stale: %v", out)
	}

	// The password alone is less than this account gives at a sign-in.
	if code, out := c.do("POST", "confirm", `{"password":"`+password+`"}`); code != 409 || out["result"] != "key_required" {
		t.Errorf("password for an account with a key: %d %v", code, out)
	}
	stranger := newAuthenticator(t)
	stranger.id = stick.id
	_, options := c.do("POST", "confirm/begin", "")
	if code, out := c.do("POST", "confirm", `{"credential":`+stranger.get(options)+`}`); code != 401 || out["result"] != "key_not_accepted" {
		t.Errorf("a foreign key: %d %v", code, out)
	}
	if _, out := c.do("POST", "recovery-codes", ""); out["result"] != "sign_in_again" {
		t.Errorf("a foreign key confirmed: %v", out)
	}

	_, options = c.do("POST", "confirm/begin", "")
	answer := stick.get(options)
	if code, out := c.do("POST", "confirm", `{"credential":`+answer+`}`); code != 204 {
		t.Fatalf("confirm with the key: %d %v", code, out)
	}
	if _, out := c.do("POST", "recovery-codes", ""); out["result"] == "sign_in_again" {
		t.Errorf("still stale after the key: %v", out)
	}
	// An answer works once: its challenge is used up.
	*now = now.Add(stale)
	if code, out := c.do("POST", "confirm", `{"credential":`+answer+`}`); code != 401 {
		t.Errorf("the same answer again: %d %v", code, out)
	}
	if c.cookie.Value != cookie {
		t.Error("confirming changed the session")
	}
}

// Asking again repeats a request, so a request that was refused for being stale has to have changed nothing.
func TestAStaleRequestChangesNothing(t *testing.T) {
	api, c, _ := setup(t, false)
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	c.do("POST", "setup", admin)
	ctx := context.Background()
	hash, _ := auth.HashPassword(ctx, password)
	for id, role := range map[string]string{"ben": storage.RoleAdmin, "eve": storage.RoleMember} {
		if err := api.Store.CreateAccount(ctx, storage.Account{ID: id, Email: id + "@example.org", Name: id, PasswordHash: hash, Role: role, CreatedAt: now}); err != nil {
			t.Fatal(err)
		}
	}
	_, made := c.do("POST", "forms", newForm)
	form := "forms/" + made["id"].(string)
	if code, out := c.do("PUT", form, `{"name":"Handbook","origins":["https://a.example"],"retentionMonths":6,"version":0}`); code != 200 {
		t.Fatalf("set a retention: %d %v", code, out)
	}

	now = now.Add(stale)
	for _, r := range [][3]string{
		{"DELETE", form, ""},
		{"PUT", form, `{"name":"Handbook","origins":["https://a.example"],"retentionMonths":3,"version":1}`},
		{"PUT", form, `{"name":"Handbook","origins":["https://a.example","https://evil.example"],"retentionMonths":6,"version":1}`},
		{"PUT", form, `{"name":"Handbook","origins":["https://a.example"],"privacyUrl":"https://evil.example/privacy","retentionMonths":6,"version":1}`},
		{"PUT", form, `{"name":"Handbook","origins":["https://a.example"],"imprintUrl":"https://evil.example/imprint","retentionMonths":6,"version":1}`},
		{"POST", "invitations", `{"email":"new@example.org","name":"New","role":"member","access":[]}`},
		{"PUT", "accounts/eve", `{"role":"admin","access":[]}`},
		{"DELETE", "accounts/eve", ""},
		{"POST", "accounts/eve/enable", ""},
		{"POST", "accounts/eve/reset", ""},
		{"POST", "accounts/ben/owner", ""},
		{"PUT", "passkey-login", `{"enabled":true}`},
		{"DELETE", form + "/submissions/1", ""},
		{"DELETE", form + "/submissions/1/email", ""},
	} {
		if _, out := c.do(r[0], r[1], r[2]); out["result"] != "sign_in_again" {
			t.Errorf("%s %s: %v", r[0], r[1], out)
		}
	}

	// What lets nobody new in and moves no link needs no confirmation.
	if code, out := c.do("PUT", form, `{"name":"Manual","origins":["https://a.example"],"retentionMonths":6,"version":1}`); code != 200 {
		t.Errorf("rename: %d %v", code, out)
	}

	// All of it is as it was.
	_, forms := c.do("GET", "forms", "")
	if list := forms["forms"].([]any); len(list) != 1 || list[0].(map[string]any)["retentionMonths"] != 6.0 ||
		!reflect.DeepEqual(list[0].(map[string]any)["origins"], []any{"https://a.example"}) || list[0].(map[string]any)["privacyUrl"] != "" {
		t.Errorf("forms: %v", forms)
	}
	_, people := c.do("GET", "accounts", "")
	roles := map[string]any{}
	for _, p := range people["accounts"].([]any) {
		person := p.(map[string]any)
		roles[person["name"].(string)] = person["role"]
	}
	if len(roles) != 3 || roles["eve"] != "member" || roles["ben"] != "admin" || roles["Ada"] != "owner" {
		t.Errorf("accounts: %v", people["accounts"])
	}
	if invitations := people["invitations"].([]any); len(invitations) != 0 {
		t.Errorf("invitations: %v", invitations)
	}
}
