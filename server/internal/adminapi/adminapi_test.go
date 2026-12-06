package adminapi

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
)

const (
	token    = "0123456789abcdef0123456789abcdef"
	password = "correct horse battery"
	base     = "/api/admin/v1/"
	admin    = `{"token":"` + token + `","email":"Ada@Example.org","name":"Ada","password":"` + password + `"}`
	login    = `{"email":"ada@example.org","password":"` + password + `"}`
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path, body string, headers ...string) (int, map[string]any) {
	c.t.Helper()
	r := httptest.NewRequest(method, "https://q.example.org"+base+path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("User-Agent", "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Version/19 Safari/605.1")
	for i := 0; i+1 < len(headers); i += 2 {
		r.Header.Set(headers[i], headers[i+1])
	}
	if c.cookie != nil {
		r.AddCookie(c.cookie)
	}
	w := httptest.NewRecorder()
	c.h.ServeHTTP(w, r)
	for _, got := range w.Result().Cookies() {
		if got.Name != cookieName || !got.HttpOnly || !got.Secure || got.SameSite != http.SameSiteLaxMode || got.Path != "/" || got.Domain != "" {
			c.t.Errorf("cookie = %+v", got)
		}
		c.cookie = got
		if got.MaxAge < 0 {
			c.cookie = nil
		}
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "" {
		c.t.Error("the admin API must not allow other origins")
	}
	var out map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &out)
	return w.Code, out
}

func setup(t *testing.T, requireSecondFactor bool) (*API, *client, *bytes.Buffer) {
	t.Helper()
	store, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	var logged bytes.Buffer
	api := &API{Store: store, Limiter: ratelimit.New(100, time.Hour), Log: slog.New(slog.NewTextHandler(&logged, nil)),
		Auth:       &auth.Service{Store: store, Lifetimes: auth.Lifetimes{Idle: time.Hour, Max: time.Hour}, Now: time.Now},
		SetupToken: token, RequireSecondFactor: requireSecondFactor}
	return api, &client{t: t, h: api.Handler()}, &logged
}

func TestSetupSignInAndSessions(t *testing.T) {
	_, c, logged := setup(t, false)
	if _, s := c.do("GET", "state", ""); s["setup"] != true || s["minPassword"] != 15.0 {
		t.Fatalf("state = %v", s)
	}
	for body, want := range map[string]string{
		strings.Replace(admin, token, "wrong", 1):                "wrong_token",
		strings.Replace(admin, "Ada@Example.org", "nope", 1):     "invalid_email",
		strings.Replace(admin, `"name":"Ada"`, `"name":" "`, 1):  "invalid_name",
		strings.Replace(admin, password, "only14chars!!!", 1):    "invalid_password",
		strings.Replace(admin, `"name"`, `"role":"x","name"`, 1): "invalid_json",
	} {
		if _, out := c.do("POST", "setup", body); out["result"] != want {
			t.Errorf("%s: %v, want %s", body, out, want)
		}
	}
	if code, out := c.do("GET", "sessions", ""); code != 401 {
		t.Errorf("sessions without sign-in: %d %v", code, out)
	}

	code, out := c.do("POST", "setup", admin)
	if code != 201 || out["secondFactorOff"] != true || out["account"].(map[string]any)["email"] != "ada@example.org" {
		t.Fatalf("setup: %d %v", code, out)
	}
	if code, out := c.do("POST", "setup", admin); code != 409 {
		t.Errorf("second setup: %d %v", code, out)
	}

	other := &client{t: t, h: c.h}
	if code, out := other.do("POST", "session", strings.Replace(login, password, "wrong", 1)); code != 401 || other.cookie != nil {
		t.Errorf("wrong password: %d %v", code, out)
	}
	if code, _ := other.do("POST", "session", login); code != 200 {
		t.Fatalf("sign in: %d", code)
	}
	_, list := c.do("GET", "sessions", "")
	sessions := list["sessions"].([]any)
	if len(sessions) != 2 || sessions[0].(map[string]any)["device"] != "Safari, macOS" {
		t.Fatalf("sessions = %v", sessions)
	}

	if code, _ := c.do("DELETE", "sessions", ""); code != 204 {
		t.Fatalf("end others: %d", code)
	}
	if code, _ := other.do("GET", "sessions", ""); code != 401 {
		t.Errorf("signed out elsewhere, but: %d", code)
	}
	if code, _ := c.do("DELETE", "sessions/abcd", ""); code != 404 {
		t.Errorf("unknown session: %d", code)
	}

	old := *c.cookie
	if code, _ := c.do("DELETE", "session", ""); code != 204 || c.cookie != nil {
		t.Fatalf("sign out: %d", code)
	}
	c.cookie = &old
	if code, _ := c.do("GET", "sessions", ""); code != 401 {
		t.Errorf("the old cookie still works: %d", code)
	}
	for _, secret := range []string{password, token, old.Value, "ada@example.org"} {
		if strings.Contains(logged.String(), secret) {
			t.Errorf("the log holds %q", secret)
		}
	}
}

// The password alone opens nothing while a second factor is required.
func TestSecondFactorRequired(t *testing.T) {
	_, c, _ := setup(t, true)
	code, out := c.do("POST", "setup", admin)
	if code != 201 || out["next"] != "add_key" || out["account"] != nil {
		t.Fatalf("setup: %d %v", code, out)
	}
	for _, route := range [][2]string{{"GET", "sessions"}, {"DELETE", "sessions"}, {"DELETE", "sessions/ab"}} {
		if code, out := c.do(route[0], route[1], ""); code != 403 {
			t.Errorf("%v: %d %v", route, code, out)
		}
	}
	if _, s := c.do("GET", "state", ""); s["next"] != "add_key" || s["account"] != nil {
		t.Errorf("state = %v", s)
	}
}

func TestForeignAndPlainRequests(t *testing.T) {
	api, c, _ := setup(t, false)
	for _, h := range [][]string{{"Sec-Fetch-Site", "cross-site"}, {"Sec-Fetch-Site", "same-site"}, {"Origin", "https://evil.example"}} {
		if code, out := c.do("POST", "setup", admin, h...); code != 403 || out["result"] != "cross_origin" {
			t.Errorf("%v: %d %v", h, code, out)
		}
	}
	if code, _ := c.do("POST", "setup", admin, "Content-Type", "text/plain"); code != 415 {
		t.Error("accepted a plain form")
	}
	api.Limiter = ratelimit.New(2, time.Hour)
	for i, want := range []int{401, 401, 429} {
		if code, _ := c.do("POST", "session", login); code != want {
			t.Errorf("attempt %d: %d, want %d", i+1, code, want)
		}
	}
}

func TestCheckSetup(t *testing.T) {
	api, c, logged := setup(t, false)
	ctx := context.Background()
	if _, err := CheckSetup(ctx, api.Store, "short", api.Log); err == nil {
		t.Error("accepted a short token")
	}
	if got, err := CheckSetup(ctx, api.Store, token, api.Log); err != nil || got != token || strings.Contains(logged.String(), token) {
		t.Errorf("configured token: %q, %v, or it was logged", got, err)
	}
	made, err := CheckSetup(ctx, api.Store, "", api.Log)
	if err != nil || len(made) < 32 || !strings.Contains(logged.String(), made) {
		t.Errorf("generated token: %q, %v", made, err)
	}
	c.do("POST", "setup", admin)
	if got, err := CheckSetup(ctx, api.Store, token, api.Log); err != nil || got != "" {
		t.Errorf("after setup: %q, %v", got, err)
	}
}

func TestOnlyWhoIsSignedInSeesTheVersion(t *testing.T) {
	api, c, _ := setup(t, false)
	api.Version = "1.2.3"
	// Before anyone is signed in nothing says which version this is, also during setup.
	for _, x := range []*client{c} {
		if _, out := x.do("GET", "state", ""); out["version"] != nil {
			t.Errorf("the version is public during setup: %v", out)
		}
	}
	c.do("POST", "setup", admin)
	if _, out := (&client{t: t, h: c.h}).do("GET", "state", ""); out["version"] != nil {
		t.Errorf("the version is public: %v", out)
	}
	if _, out := c.do("GET", "state", ""); out["version"] != "1.2.3" {
		t.Errorf("state when signed in: %v", out)
	}
	// After the password alone the sign-in is not finished.
	api2, c2, _ := setup(t, true)
	api2.Version = "1.2.3"
	_, out := c2.do("POST", "setup", admin)
	if out["version"] != nil {
		t.Errorf("the version before the second step: %v", out)
	}
}
