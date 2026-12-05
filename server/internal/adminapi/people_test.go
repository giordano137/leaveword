package adminapi

import (
	"strings"
	"testing"
	"time"
)

func TestInviteResetAndRemove(t *testing.T) {
	api, c, _ := setup(t, false)
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	c.do("POST", "setup", admin)
	_, form := c.do("POST", "forms", newForm)
	formID := form["id"].(string)

	invitation := `{"email":"Eve@Example.org","name":"Eve","role":"editor","formIds":["` + formID + `"]}`
	code, out := c.do("POST", "invitations", invitation)
	if code != 201 {
		t.Fatalf("invite: %d %v", code, out)
	}
	token := out["token"].(string)
	eve := &client{t: t, h: c.h}
	code, out = eve.do("POST", "link", `{"token":"`+token+`"}`)
	if code != 200 || out["email"] != "eve@example.org" || out["purpose"] != "invite" || out["minPassword"] != 15.0 {
		t.Fatalf("link: %d %v", code, out)
	}
	accept := `{"token":"` + token + `","password":"` + password + `"}`
	if _, out := eve.do("POST", "link/accept", `{"token":"`+token+`","password":"too short"}`); out["result"] != "invalid_password" {
		t.Errorf("short: %v", out)
	}
	code, out = eve.do("POST", "link/accept", accept)
	if code != 201 || out["account"].(map[string]any)["role"] != "editor" {
		t.Fatalf("accept: %d %v", code, out)
	}
	if _, out := eve.do("POST", "link/accept", accept); out["result"] != "unknown_link" {
		t.Errorf("used twice: %v", out)
	}
	if _, list := eve.do("GET", "forms", ""); len(list["forms"].([]any)) != 1 {
		t.Errorf("eve sees %v", list)
	}
	if code, _ := eve.do("GET", "accounts", ""); code != 403 {
		t.Errorf("editor lists accounts: %d", code)
	}
	if _, out := c.do("POST", "invitations", invitation); out["result"] != "email_taken" {
		t.Errorf("invite again: %v", out)
	}

	_, out = c.do("GET", "accounts", "")
	var eveID, adaID string
	for _, p := range out["accounts"].([]any) {
		person := p.(map[string]any)
		if person["email"] == "eve@example.org" {
			eveID = person["id"].(string)
		} else {
			adaID = person["id"].(string)
		}
	}
	for _, route := range [][2]string{{"POST", "accounts/" + adaID + "/disable"}, {"DELETE", "accounts/" + adaID}, {"POST", "accounts/" + adaID + "/reset"}} {
		if _, out := c.do(route[0], route[1], ""); out["result"] != "own_account" {
			t.Errorf("%v on oneself: %v", route, out)
		}
	}
	if _, out := c.do("PUT", "accounts/"+adaID, `{"role":"viewer","formIds":[]}`); out["result"] != "last_admin" {
		t.Errorf("demote the last admin: %v", out)
	}

	// A reset changes the password and ends sessions.
	_, out = c.do("POST", "accounts/"+eveID+"/reset", "")
	reset := out["token"].(string)
	const better = "another long passphrase"
	if code, out := eve.do("POST", "link/accept", `{"token":"`+reset+`","password":"`+better+`"}`); code != 200 || out["account"] != nil {
		t.Fatalf("reset: %d %v", code, out)
	}
	if code, _ := eve.do("GET", "forms", ""); code != 401 {
		t.Error("still signed in after the reset")
	}
	login := `{"email":"eve@example.org","password":"` + better + `"}`
	if code, _ := eve.do("POST", "session", login); code != 200 {
		t.Fatalf("sign in with the new password: %d", code)
	}

	// Changing the own password needs the current one.
	if _, out := eve.do("POST", "password", `{"current":"wrong","password":"yet another passphrase"}`); out["result"] != "wrong_password" {
		t.Errorf("wrong current: %v", out)
	}
	if code, out := eve.do("POST", "password", `{"current":"`+better+`","password":"yet another passphrase"}`); code != 204 {
		t.Errorf("change: %d %v", code, out)
	}
	if code, _ := eve.do("GET", "forms", ""); code != 200 {
		t.Error("changing the password ended the own session")
	}

	// Later only what protects goes through without signing in again.
	now = now.Add(11 * time.Minute)
	for _, route := range [][3]string{{"POST", "invitations", strings.Replace(invitation, "Eve@", "x@", 1)},
		{"PUT", "accounts/" + eveID, `{"role":"viewer","formIds":[]}`}, {"DELETE", "accounts/" + eveID, ""}, {"POST", "accounts/" + eveID + "/reset", ""}} {
		if _, out := c.do(route[0], route[1], route[2]); out["result"] != "sign_in_again" {
			t.Errorf("%v: %v", route, out)
		}
	}
	if code, _ := c.do("POST", "accounts/"+eveID+"/disable", ""); code != 204 {
		t.Errorf("disable: %d", code)
	}
	if code, _ := eve.do("GET", "forms", ""); code != 401 {
		t.Error("disabled but signed in")
	}
	c.do("POST", "session", `{"email":"ada@example.org","password":"`+password+`"}`)
	if code, _ := c.do("DELETE", "accounts/"+eveID, ""); code != 204 {
		t.Errorf("delete: %d", code)
	}
}
