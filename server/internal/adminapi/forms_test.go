package adminapi

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/submission"
)

const newForm = `{"name":" Docs ","origins":["https://Docs.example.org/"]}`

func TestForms(t *testing.T) {
	api, c, _ := setup(t, false)
	now := time.Now()
	api.Auth.Now = func() time.Time { return now }
	c.do("POST", "setup", admin)

	for body, want := range map[string]string{`{"name":"","origins":["https://a.example"]}`: "invalid_name",
		`{"name":"x","origins":[]}`: "invalid_origin", `{"name":"x","origins":["a.example"]}`: "invalid_origin"} {
		if _, out := c.do("POST", "forms", body); out["result"] != want {
			t.Errorf("%s: %v", body, out)
		}
	}
	code, made := c.do("POST", "forms", newForm)
	if code != 201 || made["name"] != "Docs" || made["origins"].([]any)[0] != "https://docs.example.org" {
		t.Fatalf("create: %d %v", code, made)
	}
	// The dashboard takes the answer as the form: without the right it would hide what manages it.
	if made["access"] != "manage" {
		t.Errorf("create: access %v", made["access"])
	}
	id := "forms/" + made["id"].(string)
	update := func(retention, version int) (int, map[string]any) {
		return c.do("PUT", id, `{"name":"Handbook","origins":["https://a.example"],"retentionMonths":`+
			string(rune('0'+retention))+`,"version":`+string(rune('0'+version))+`}`)
	}
	if code, out := update(6, 0); code != 200 || out["version"] != 1.0 || out["access"] != "manage" {
		t.Fatalf("update: %d %v", code, out)
	}
	if _, out := update(6, 0); out["result"] != "changed_meanwhile" {
		t.Errorf("stale: %v", out)
	}
	_, list := c.do("GET", "forms", "")
	if f := list["forms"].([]any)[0].(map[string]any); f["name"] != "Handbook" || f["retentionMonths"] != 6.0 {
		t.Errorf("list: %v", list)
	}
	if _, out := c.do("GET", id+"/expiring?months=1", ""); out["count"] != 0.0 {
		t.Errorf("expiring: %v", out)
	}

	// Later, only what destroys nothing goes through.
	now = now.Add(11 * time.Minute)
	if _, out := update(3, 1); out["result"] != "sign_in_again" {
		t.Errorf("shorten: %v", out)
	}
	if _, out := c.do("DELETE", id, ""); out["result"] != "sign_in_again" {
		t.Errorf("delete: %v", out)
	}
	if code, out := update(9, 1); code != 200 {
		t.Errorf("lengthen: %d %v", code, out)
	}
	c.do("POST", "session", login)
	if code, _ := c.do("DELETE", id, ""); code != 204 {
		t.Errorf("delete: %d", code)
	}
	if code, _ := c.do("DELETE", id, ""); code != 404 {
		t.Errorf("deleted twice: %d", code)
	}
}

// Every route is listed here with what each kind of caller gets. A new route
// fails this test until somebody decides who may call it.
func TestWhoMayCallWhat(t *testing.T) {
	// anonymous, password only (the owner before the second step), viewer, editor with the form,
	// member without the form, admin, owner
	signIn := [7]int{401, 403, 200, 200, 200, 200, 200}
	rules := map[string][7]int{
		// Their own checks are tested with the flows they belong to.
		"GET state": {}, "POST setup": {}, "POST session": {}, "DELETE session": {},
		"POST session/passkey/begin": {}, "POST session/passkey": {},
		"POST keys/begin": {}, "POST keys": {}, "POST second/begin": {}, "POST second": {}, "POST second/recovery": {},

		"GET sessions": signIn, "GET keys": signIn, "GET forms": signIn,
		"DELETE sessions":      {401, 403, 204, 204, 204, 204, 204},
		"DELETE sessions/{id}": {401, 403, 404, 404, 404, 404, 404},
		"DELETE keys/{id}":     {401, 403, 404, 404, 404, 404, 404},
		"POST recovery-codes":  {401, 403, 409, 409, 409, 409, 409},
		"PUT passkey-login":    {401, 403, 415, 415, 415, 415, 415},
		"POST confirm/begin":   {401, 403, 409, 409, 409, 409, 409},
		"POST confirm":         {401, 403, 415, 415, 415, 415, 415},

		"POST link": {}, "POST link/accept": {},
		"POST password":                  {401, 403, 415, 415, 415, 415, 415},
		"GET accounts":                   {401, 403, 403, 403, 403, 200, 200},
		"POST invitations":               {401, 403, 403, 403, 403, 415, 415},
		"DELETE invitations/{lid}":       {401, 403, 403, 403, 403, 404, 404},
		"PUT accounts/{aid}":             {401, 403, 403, 403, 403, 415, 415},
		"DELETE accounts/{aid}":          {401, 403, 403, 403, 403, 404, 404},
		"POST accounts/{aid}/disable":    {401, 403, 403, 403, 403, 404, 404},
		"POST accounts/{aid}/enable":     {401, 403, 403, 403, 403, 404, 404},
		"DELETE accounts/{aid}/sessions": {401, 403, 403, 403, 403, 404, 404},
		"POST accounts/{aid}/reset":      {401, 403, 403, 403, 403, 404, 404},
		// Only the owner hands over.
		"POST accounts/{aid}/owner": {401, 403, 403, 403, 403, 403, 404},

		"POST forms":              {401, 403, 403, 403, 403, 415, 415},
		"PUT forms/{id}":          {401, 403, 403, 403, 404, 415, 415},
		"DELETE forms/{id}":       {401, 403, 403, 403, 404, 204, 204},
		"GET forms/{id}/expiring": {401, 403, 403, 403, 404, 422, 422},

		"GET forms/{id}/design":          {401, 403, 403, 403, 404, 200, 200},
		"PUT forms/{id}/design/draft":    {401, 403, 403, 403, 404, 415, 415},
		"DELETE forms/{id}/design/draft": {401, 403, 403, 403, 404, 204, 204},
		"POST forms/{id}/design/publish": {401, 403, 403, 403, 404, 415, 415},

		"GET forms/{id}/submissions":                {401, 403, 200, 200, 404, 200, 200},
		"GET forms/{id}/pages":                      {401, 403, 200, 200, 404, 200, 200},
		"POST forms/{id}/submissions/{sid}/read":    {401, 403, 404, 404, 404, 404, 404},
		"PATCH forms/{id}/submissions/{sid}":        {401, 403, 403, 415, 404, 415, 415},
		"DELETE forms/{id}/submissions/{sid}":       {401, 403, 403, 403, 404, 404, 404},
		"DELETE forms/{id}/submissions/{sid}/email": {401, 403, 403, 403, 404, 404, 404},
	}
	api, c, _ := setup(t, false)
	api.Limiter = ratelimit.New(1000, time.Hour)
	for _, r := range api.routes() {
		if _, ok := rules[r.pattern]; !ok {
			t.Errorf("%s: nobody decided who may call it", r.pattern)
		}
	}
	if len(rules) != len(api.routes()) {
		t.Errorf("%d rules for %d routes", len(rules), len(api.routes()))
	}

	ctx := context.Background()
	c.do("POST", "setup", admin)
	hash, _ := auth.HashPassword(ctx, password)
	for name, role := range map[string]string{"viewer": storage.RoleMember, "editor": storage.RoleMember, "other": storage.RoleMember, "admin": storage.RoleAdmin} {
		if err := api.Store.(interface {
			CreateAccount(context.Context, storage.Account) error
		}).CreateAccount(ctx, storage.Account{ID: name, Email: name + "@example.org", Name: name, PasswordHash: hash, Role: role, CreatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	clients := []*client{{t: t, h: c.h}, {t: t, h: c.h}}
	for _, name := range []string{"viewer", "editor", "other", "admin"} {
		x := &client{t: t, h: c.h}
		x.do("POST", "session", strings.Replace(login, "ada@", name+"@", 1))
		clients = append(clients, x)
	}
	clients = append(clients, c)

	for pattern, want := range rules {
		if want == ([7]int{}) {
			continue
		}
		// Anew each time: an owner signing out elsewhere would end it.
		api.RequireSecondFactor = true
		clients[1].do("POST", "session", login) // the owner after the password alone
		api.RequireSecondFactor = false
		for i, x := range clients {
			// A form of its own for each caller, so that one deleting it changes nothing for the next.
			_, made := c.do("POST", "forms", newForm)
			formID := made["id"].(string)
			for name, role := range map[string]string{"viewer": storage.FormViewer, "editor": storage.FormEditor} {
				if err := api.Store.GrantForm(ctx, name, formID, role); err != nil {
					t.Fatal(err)
				}
			}
			method, path, _ := strings.Cut(pattern, " ")
			if strings.HasPrefix(path, "forms/") {
				path = strings.Replace(path, "{id}", formID, 1)
			}
			path = strings.Replace(path, "{id}", "abcd", 1)
			path = strings.Replace(strings.Replace(path, "{aid}", "nobody", 1), "{lid}", "abcd", 1)
			path = strings.Replace(path, "{sid}", "999999", 1)
			// Bodies are left out: the answer to that shows the check let the caller through.
			var headers []string
			if method != "GET" && method != "DELETE" {
				headers = []string{"Content-Type", "none"}
			}
			if code, out := x.do(method, path, "", headers...); code != want[i] {
				t.Errorf("%s, caller %d: %d %v, want %d", pattern, i, code, out, want[i])
			}
		}
	}
}

func TestInbox(t *testing.T) {
	api, c, _ := setup(t, false)
	c.do("POST", "setup", admin)
	_, made := c.do("POST", "forms", newForm)
	id := made["id"].(string)
	err := api.Store.(interface {
		Add(context.Context, string, submission.Submission, time.Time, bool, int) error
	}).Add(context.Background(), id, submission.Submission{Intent: "idea", Message: "<b>hi</b>", Page: "https://docs.example.org/a"}, time.Now(), false, 0)
	if err != nil {
		t.Fatal(err)
	}
	base := "forms/" + id + "/submissions"
	code, out := c.do("GET", base+"?box=open", "")
	items := out["items"].([]any)
	if code != 200 || len(items) != 1 || out["more"] != false {
		t.Fatalf("inbox: %d %v", code, out)
	}
	item := items[0].(map[string]any)
	if item["message"] != "<b>hi</b>" || item["unread"] != true || item["done"] != false {
		t.Errorf("item = %v", item)
	}
	one := base + "/1"
	if code, _ := c.do("POST", one+"/read", ""); code != 204 {
		t.Errorf("read: %d", code)
	}
	code, out = c.do("PATCH", one, `{"done":true,"note":"ok","noteVersion":0}`)
	if code != 200 || out["done"] != true || out["unread"] != false || out["noteVersion"] != 1.0 {
		t.Errorf("change: %d %v", code, out)
	}
	for body, want := range map[string]string{`{"note":"again","noteVersion":0}`: "changed_meanwhile",
		`{"note":"a\u0000b","noteVersion":1}`: "invalid_note", `{"message":"forged"}`: "invalid_json"} {
		if _, out := c.do("PATCH", one, body); out["result"] != want {
			t.Errorf("%s: %v", body, out)
		}
	}
	for _, query := range []string{"?box=nonsense", "?after=x", "?search=" + strings.Repeat("a", 201)} {
		if _, out := c.do("GET", base+query, ""); out["result"] != "invalid_filter" {
			t.Errorf("%s: %v", query, out)
		}
	}
	if code, _ := c.do("DELETE", one+"/email", ""); code != 204 {
		t.Errorf("clear email: %d", code)
	}
	if _, out := c.do("GET", base+"?box=done", ""); out["items"].([]any)[0].(map[string]any)["note"] != "ok" {
		t.Errorf("clearing the address touched the note: %v", out)
	}
	if code, out := c.do("DELETE", base+"/99/email", ""); code != 404 || out["result"] != "unknown_submission" {
		t.Errorf("clear email of nothing: %d %v", code, out)
	}
	if code, _ := c.do("DELETE", one, ""); code != 204 {
		t.Errorf("delete: %d", code)
	}
	if _, out := c.do("GET", base+"?box=done", ""); len(out["items"].([]any)) != 0 {
		t.Errorf("after deleting: %v", out)
	}
}

func TestDesignDraftAndPublish(t *testing.T) {
	_, c, _ := setup(t, false)
	c.do("POST", "setup", admin)
	_, made := c.do("POST", "forms", newForm)
	base := "forms/" + made["id"].(string) + "/design"

	_, out := c.do("GET", base, "")
	if out["draft"] != nil || out["version"] != 0.0 {
		t.Fatalf("new form: %v", out)
	}
	if _, out := c.do("POST", base+"/publish", `{"version":0}`); out["result"] != "no_draft" {
		t.Errorf("nothing to publish: %v", out)
	}
	logo := "data:image/png;base64,iVBORw0KGgo="
	doc := `{"title":"Hi","logoPosition":"side","roles":["Ops"],"logo":"` + logo + `"}`
	if _, out := c.do("PUT", base+"/draft", `{"version":0,"design":{"accent":"red"}}`); out["result"] != "invalid_design" {
		t.Errorf("bad colour: %v", out)
	}
	if code, out := c.do("PUT", base+"/draft", `{"version":0,"design":`+doc+`}`); code != 200 || out["version"] != 1.0 {
		t.Fatalf("save: %d %v", code, out)
	}
	if _, out := c.do("PUT", base+"/draft", `{"version":0,"design":`+doc+`}`); out["result"] != "changed_meanwhile" {
		t.Errorf("stale: %v", out)
	}
	_, out = c.do("GET", base, "")
	if out["published"].(map[string]any)["title"] != nil || out["draft"].(map[string]any)["title"] != "Hi" {
		t.Errorf("a draft is not published: %v", out)
	}
	if code, out := c.do("POST", base+"/publish", `{"version":1}`); code != 204 {
		t.Fatalf("publish: %d %v", code, out)
	}
	_, out = c.do("GET", base, "")
	published := out["published"].(map[string]any)
	if out["draft"] != nil || published["title"] != "Hi" || published["logoPosition"] != "side" || published["logo"] != logo ||
		published["roles"].([]any)[0] != "Ops" {
		t.Errorf("after publishing: %v", out)
	}
}

func TestPageAddress(t *testing.T) {
	api, c, _ := setup(t, false)
	c.do("POST", "setup", admin)
	_, made := c.do("POST", "forms", newForm)
	id := made["id"].(string)
	put := func(extra string, version int) map[string]any {
		_, out := c.do("PUT", "forms/"+id, fmt.Sprintf(`{"name":"x","origins":["https://a.example"],"version":%d,%s}`, version, extra))
		return out
	}
	if out := put(`"page":true`, 0); out["result"] != "public_url_missing" {
		t.Errorf("page without address: %v", out)
	}
	api.Own = "https://q.example.org"
	for extra, want := range map[string]string{`"slug":"A b"`: "invalid_slug", `"imprintUrl":"javascript:x"`: "invalid_link", `"privacyUrl":"x"`: "invalid_link"} {
		if out := put(extra, 0); out["result"] != want {
			t.Errorf("%s: %v", extra, out)
		}
	}
	if out := put(`"page":true,"slug":"Mitmachen"`, 0); out["pageUrl"] != "https://q.example.org/f/mitmachen" {
		t.Errorf("slug: %v", out)
	}
	_, other := c.do("POST", "forms", newForm)
	id = other["id"].(string)
	if out := put(`"slug":"mitmachen"`, 0); out["result"] != "slug_taken" {
		t.Errorf("taken: %v", out)
	}
}
