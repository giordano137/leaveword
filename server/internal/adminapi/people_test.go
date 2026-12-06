package adminapi

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/storage"
)

func TestInviteResetAndRemove(t *testing.T) {
	api, c, _ := setup(t, false)
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	c.do("POST", "setup", admin)
	_, form := c.do("POST", "forms", newForm)
	formID := form["id"].(string)

	invitation := `{"email":"Eve@Example.org","name":"Eve","role":"member","access":[{"formId":"` + formID + `","role":"editor"}]}`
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
	if code != 201 || out["account"].(map[string]any)["role"] != "member" {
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
	if _, out := c.do("PUT", "accounts/"+adaID, `{"role":"member","access":[]}`); out["result"] != "own_account" {
		t.Errorf("demote oneself: %v", out)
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
		{"PUT", "accounts/" + eveID, `{"role":"member","access":[]}`}, {"DELETE", "accounts/" + eveID, ""}, {"POST", "accounts/" + eveID + "/reset", ""}} {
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

// Everyone manages the level below, and the owner hands over (ADR 0022).
func TestRanksAndHandOver(t *testing.T) {
	api, owner, _ := setup(t, false)
	owner.do("POST", "setup", admin)
	ctx := context.Background()
	hash, _ := auth.HashPassword(ctx, password)
	ids := map[string]string{}
	person := func(name, role string) *client {
		t.Helper()
		id := name + "-id"
		ids[name] = id
		if err := api.Store.CreateAccount(ctx, storage.Account{ID: id, Email: name + "@example.org", Name: name, PasswordHash: hash, Role: role, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
		x := &client{t: t, h: owner.h}
		if code, out := x.do("POST", "session", `{"email":"`+name+`@example.org","password":"`+password+`"}`); code != 200 {
			t.Fatalf("%s signs in: %d %v", name, code, out)
		}
		return x
	}
	ben := person("ben", storage.RoleAdmin)
	di := person("di", storage.RoleAdmin)
	cy := person("cy", storage.RoleMember)
	_, out := owner.do("GET", "accounts", "")
	for _, p := range out["accounts"].([]any) {
		if person := p.(map[string]any); person["email"] == "ada@example.org" {
			ids["ada"] = person["id"].(string)
		}
	}

	// Who may give which role.
	invite := func(x *client, email, role string) int {
		code, _ := x.do("POST", "invitations", `{"email":"`+email+`","name":"N","role":"`+role+`","access":[]}`)
		return code
	}
	for who, want := range map[string]map[string]int{
		"owner": {"owner": 403, "admin": 201, "member": 201, "root": 422},
		"ben":   {"owner": 403, "admin": 403, "member": 201, "root": 422},
		"cy":    {"owner": 403, "admin": 403, "member": 403, "root": 403},
	} {
		x := map[string]*client{"owner": owner, "ben": ben, "cy": cy}[who]
		for role, code := range want {
			if got := invite(x, who+"-"+role+"@example.org", role); got != code {
				t.Errorf("%s invites a %s: %d, want %d", who, role, got, code)
			}
		}
	}
	// An invitation is withdrawn like an account is managed: only from a lower rank.
	_, listed := owner.do("GET", "accounts", "")
	var forAdmin, forMember string
	for _, i := range listed["invitations"].([]any) {
		invitation := i.(map[string]any)
		switch invitation["email"] {
		case "owner-admin@example.org":
			forAdmin = invitation["id"].(string)
		case "ben-member@example.org":
			forMember = invitation["id"].(string)
		}
	}
	if forAdmin == "" || forMember == "" {
		t.Fatalf("invitations not found: %v", listed["invitations"])
	}
	if code, _ := ben.do("DELETE", "invitations/"+forAdmin, ""); code != 403 {
		t.Errorf("an admin withdraws an invitation for an admin: %d", code)
	}
	if code, _ := ben.do("DELETE", "invitations/"+forMember, ""); code != 204 {
		t.Errorf("an admin withdraws an invitation for a member: %d", code)
	}
	if code, _ := ben.do("DELETE", "invitations/"+forMember, ""); code != 404 {
		t.Errorf("withdrawn twice: %d", code)
	}
	if code, _ := owner.do("DELETE", "invitations/"+forAdmin, ""); code != 204 {
		t.Errorf("the owner withdraws an invitation for an admin: %d", code)
	}
	if code, out := ben.do("POST", "invitations", `{"email":"x@example.org","name":"N","role":"member","access":[{"formId":"f","role":"manager"}]}`); code != 422 || out["result"] != "invalid_access" {
		t.Errorf("a role on a form that is kept for later: %d %v", code, out)
	}

	// Who may act on whom: on a lower rank only.
	acts := func(x *client, target string) []int {
		var codes []int
		for _, r := range [][3]string{
			{"PUT", "accounts/" + ids[target], `{"role":"member","access":[]}`},
			{"POST", "accounts/" + ids[target] + "/reset", ""},
			{"POST", "accounts/" + ids[target] + "/disable", ""},
			{"POST", "accounts/" + ids[target] + "/enable", ""},
			{"DELETE", "accounts/" + ids[target] + "/sessions", ""},
		} {
			code, _ := x.do(r[0], r[1], r[2])
			codes = append(codes, code)
		}
		return codes
	}
	for _, c := range []struct {
		who    *client
		target string
	}{{ben, "ada"}, {ben, "di"}, {cy, "ada"}, {cy, "ben"}, {cy, "cy"}} {
		got := acts(c.who, c.target)
		if cy == c.who && c.target == "cy" {
			got = got[:1] // a member may not call it at all, which is the same answer
		}
		for _, code := range got {
			if code != 403 {
				t.Errorf("an account acts on one that is not below: %v", got)
				break
			}
		}
	}
	if code, _ := ben.do("POST", "accounts/"+ids["cy"]+"/disable", ""); code != 204 {
		t.Errorf("an admin disables a member: %d", code)
	}
	if code, _ := cy.do("GET", "forms", ""); code != 401 {
		t.Error("a disabled member stays signed in")
	}
	if code, _ := owner.do("POST", "accounts/"+ids["ben"]+"/disable", ""); code != 204 {
		t.Errorf("the owner disables an admin: %d", code)
	}
	for _, r := range [][2]string{{"POST", "accounts/" + ids["ada"] + "/disable"}, {"DELETE", "accounts/" + ids["ada"]}, {"POST", "accounts/" + ids["ada"] + "/reset"}} {
		if _, out := owner.do(r[0], r[1], ""); out["result"] != "own_account" {
			t.Errorf("the owner on themselves, %v: %v", r, out)
		}
	}

	// Handing over: only the owner, only to an active admin.
	if code, _ := di.do("POST", "accounts/"+ids["ada"]+"/owner", ""); code != 403 {
		t.Errorf("an admin hands over: %d", code)
	}
	if _, out := owner.do("POST", "accounts/"+ids["cy"]+"/owner", ""); out["result"] != "not_an_admin" {
		t.Errorf("to a member: %v", out)
	}
	if _, out := owner.do("POST", "accounts/"+ids["ben"]+"/owner", ""); out["result"] != "not_an_admin" {
		t.Errorf("to a disabled admin: %v", out)
	}
	if _, out := owner.do("POST", "accounts/"+ids["ada"]+"/owner", ""); out["result"] != "own_account" {
		t.Errorf("to oneself: %v", out)
	}
	if code, out := owner.do("POST", "accounts/"+ids["di"]+"/owner", ""); code != 204 {
		t.Fatalf("hand over: %d %v", code, out)
	}
	// The one who handed over stays signed in, as an admin, and the new owner has to sign in again.
	_, state := owner.do("GET", "state", "")
	if state["account"].(map[string]any)["role"] != "admin" {
		t.Errorf("after the hand-over: %v", state)
	}
	if code, _ := di.do("GET", "forms", ""); code != 401 {
		t.Error("the new owner kept the old session")
	}
	if code, _ := di.do("POST", "session", `{"email":"di@example.org","password":"`+password+`"}`); code != 200 {
		t.Fatalf("the new owner signs in: %d", code)
	}
	if code, _ := owner.do("POST", "accounts/"+ids["ada"]+"/owner", ""); code != 403 {
		t.Errorf("the old owner hands over again: %d", code)
	}
	if code, _ := owner.do("POST", "accounts/"+ids["di"]+"/disable", ""); code != 403 {
		t.Errorf("an admin disables the new owner: %d", code)
	}
	if code, _ := di.do("POST", "accounts/"+ids["ada"]+"/disable", ""); code != 204 {
		t.Errorf("the new owner disables the old one: %d", code)
	}
}
