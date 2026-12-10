package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/clientip"
	"github.com/giordano137/leaveword/server/internal/formtoken"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
	"github.com/giordano137/leaveword/server/internal/submission"
)

const (
	site = "https://example.org"
	path = "/api/v1/forms/f1/submissions"
)

var key = []byte("test key")

// body is a submission whose form was loaded the given time ago.
func body(age time.Duration) string {
	return `{"intent":"idea","message":"Hello","page":"https://example.org/docs","token":"` +
		formtoken.Sign(key, "f1", time.Now().Add(-age)) + `"}`
}

var good = body(time.Minute)

func setup(t *testing.T, max int) (http.Handler, *sqlite.Store, *bytes.Buffer) {
	t.Helper()
	s, err := sqlite.Open(context.Background(), filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	err = s.CreateForm(context.Background(), storage.Form{ID: "f1", Name: "Docs", Origins: []string{site},
		Options: submission.Options{Intents: []string{"idea", "Report a bug"}, MaxMessage: 100}})
	if err != nil {
		t.Fatal(err)
	}
	clients, err := clientip.New("")
	if err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	api := &API{Store: s, Key: key, Limiter: ratelimit.New(max, time.Hour), Clients: clients,
		Log: slog.New(slog.NewTextHandler(logs, nil))}
	return api.Handler(), s, logs
}

func send(h http.Handler, method, url, origin, contentType, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Forwarded-For", "198.51.100.7")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func TestSubmit(t *testing.T) {
	replace := func(old, new string) string { return strings.Replace(good, old, new, 1) }
	tests := []struct {
		name, url, origin, contentType, body string
		status, stored                       int
		suspect                              bool
	}{
		{"accepted", path, site, "application/json; charset=utf-8", good, 201, 1, false},
		{"trap filled", path, site, "application/json", replace(`{`, `{"website":"x",`), 201, 1, true},
		{"too fast", path, site, "application/json", body(time.Second), 201, 1, true},
		{"no token", path, site, "application/json", replace(`"token":"`, `"token":"x`), 201, 1, true},
		{"expired token", path, site, "application/json", body(TokenLifetime + time.Minute), 422, 0, false},
		{"unknown form", "/api/v1/forms/no/submissions", site, "application/json", good, 404, 0, false},
		{"foreign origin", path, "https://evil.example", "application/json", good, 403, 0, false},
		{"no origin", path, "", "application/json", good, 403, 0, false},
		{"form encoding", path, site, "application/x-www-form-urlencoded", good, 415, 0, false},
		{"not JSON", path, site, "application/json", "{", 400, 0, false},
		{"unknown field", path, site, "application/json", replace(`{`, `{"ip":"x",`), 400, 0, false},
		{"two values", path, site, "application/json", good + good, 400, 0, false},
		{"huge body", path, site, "application/json", replace(`Hello`, strings.Repeat("a", 20_000)), 413, 0, false},
		{"message over form limit", path, site, "application/json", replace(`Hello`, strings.Repeat("a", 101)), 422, 0, false},
		{"page of another site", path, site, "application/json", replace(`example.org/docs`, `other.example/docs`), 422, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, s, _ := setup(t, 10)
			w := send(h, "POST", tt.url, tt.origin, tt.contentType, tt.body)
			if w.Code != tt.status {
				t.Fatalf("status %d: %s", w.Code, w.Body)
			}
			list, err := s.List(context.Background(), "f1")
			if err != nil || len(list) != tt.stored {
				t.Fatalf("stored %d, %v", len(list), err)
			}
			if tt.stored == 1 && list[0].Suspect != tt.suspect {
				t.Errorf("suspect = %v", list[0].Suspect)
			}
		})
	}
}

func TestSettings(t *testing.T) {
	h, s, _ := setup(t, 1)
	var token string
	for range 3 { // loading does not use up the limit
		w := send(h, "GET", "/api/v1/forms/f1", site, "", "")
		var got settings
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || w.Code != 200 {
			t.Fatalf("%d %v", w.Code, err)
		}
		if w.Header().Get("Access-Control-Allow-Origin") != site || !slices.Equal(got.Intents, []intent{{ID: "idea"}, {ID: "Report a bug", Label: "Report a bug"}}) || got.MaxMessage != 100 || !strings.Contains(w.Body.String(), `"roles":[]`) {
			t.Fatalf("%s", w.Body)
		}
		token = got.Token
	}
	// A token that was just handed out is accepted, but too fresh to be a person.
	sent := `{"intent":"idea","message":"Hi","page":"https://example.org/","token":"` + token + `"}`
	if w := send(h, "POST", path, site, "application/json", sent); w.Code != 201 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if list, err := s.List(context.Background(), "f1"); err != nil || len(list) != 1 || !list[0].Suspect {
		t.Fatalf("%+v %v", list, err)
	}
	if w := send(h, "GET", "/api/v1/forms/f1", "https://evil.example", "", ""); w.Code != 403 || strings.Contains(w.Body.String(), "token") {
		t.Errorf("foreign origin: %d %s", w.Code, w.Body)
	}
}

func TestWidget(t *testing.T) {
	h := (&API{Widget: []byte("export {}")}).Handler()
	w := send(h, "GET", "/v1/widget.js", "https://anywhere.example", "", "")
	if w.Code != 200 || w.Body.String() != "export {}" || w.Header().Get("Access-Control-Allow-Origin") != "*" ||
		!strings.HasPrefix(w.Header().Get("Content-Type"), "text/javascript") {
		t.Fatalf("%d %v %q", w.Code, w.Header(), w.Body)
	}
	req := httptest.NewRequest("GET", "/v1/widget.js", nil)
	req.Header.Set("If-None-Match", w.Header().Get("ETag"))
	cached := httptest.NewRecorder()
	h.ServeHTTP(cached, req)
	if cached.Code != 304 {
		t.Errorf("status %d with a matching ETag", cached.Code)
	}
	if got := send((&API{}).Handler(), "GET", "/v1/widget.js", "", "", ""); got.Code != 404 {
		t.Errorf("status %d without a built widget", got.Code)
	}
}

func TestPreflight(t *testing.T) {
	h, _, _ := setup(t, 1)
	for range 3 { // preflights do not use up the limit
		w := send(h, "OPTIONS", path, site, "", "")
		if w.Code != 204 || w.Header().Get("Access-Control-Allow-Origin") != site {
			t.Fatalf("%d %v", w.Code, w.Header())
		}
	}
	if w := send(h, "OPTIONS", path, "https://evil.example", "", ""); w.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Error("foreign origin got a CORS header")
	}
}

type panicking struct{ Store }

func (panicking) Form(context.Context, string) (storage.Form, error) { panic("secret input") }

func TestPanicIsLoggedWithoutItsValue(t *testing.T) {
	logs := &bytes.Buffer{}
	api := &API{Store: panicking{}, Log: slog.New(slog.NewTextHandler(logs, nil))}
	w := send(api.Handler(), "POST", path, site, "application/json", good)
	out := logs.String()
	if w.Code != 500 || !strings.Contains(out, "httpapi_test.go") {
		t.Fatalf("%d %q", w.Code, out)
	}
	if strings.Contains(out, "secret input") || strings.Contains(out, "192.0.2.1") {
		t.Errorf("log leaks: %q", out)
	}
}

func TestRateLimitAndLogs(t *testing.T) {
	h, _, logs := setup(t, 1)
	send(h, "POST", path, site, "application/json", good)
	w := send(h, "POST", path, site, "application/json", good)
	// The widget can only read the error if the CORS header is present.
	if w.Code != 429 || w.Header().Get("Access-Control-Allow-Origin") != site {
		t.Fatalf("%d %v", w.Code, w.Header())
	}
	out := logs.String()
	if strings.Count(out, "TRUSTED_PROXIES") != 1 {
		t.Errorf("want one proxy warning, got %q", out)
	}
	for _, secret := range []string{"192.0.2.1", "198.51.100.7", "Hello"} {
		if strings.Contains(out, secret) {
			t.Errorf("log contains %q", secret)
		}
	}
}

func (panicking) FormBySlug(context.Context, string) (string, error) { return "", nil }

func (panicking) Ping(context.Context) error { return errors.New("file /secret/path is gone") }

func TestHealth(t *testing.T) {
	h, _, _ := setup(t, 10)
	if w := send(h, "GET", "/health", "", "", ""); w.Code != 200 || strings.TrimSpace(w.Body.String()) != `{"result":"ok"}` {
		t.Errorf("healthy: %d %s", w.Code, w.Body)
	}
	broken := (&API{Store: panicking{}, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}).Handler()
	if w := send(broken, "GET", "/health", "", "", ""); w.Code != 503 || strings.Contains(w.Body.String(), "secret") {
		t.Errorf("broken: %d %s", w.Code, w.Body)
	}
}

func TestAFullForm(t *testing.T) {
	_, s, logs := setup(t, 10)
	clients, _ := clientip.New("")
	h := (&API{Store: s, Key: key, Limiter: ratelimit.New(10, time.Hour), Clients: clients, Daily: 1,
		Log: slog.New(slog.NewTextHandler(logs, nil))}).Handler()
	if w := send(h, "POST", path, site, "application/json", good); w.Code != 201 {
		t.Fatalf("first: %d %s", w.Code, w.Body)
	}
	// A suspect gets the same answer as anyone, so that a bot learns nothing.
	for _, b := range []string{good, strings.Replace(good, `{`, `{"website":"x",`, 1)} {
		if w := send(h, "POST", path, site, "application/json", b); w.Code != 429 || !strings.Contains(w.Body.String(), "form_full") {
			t.Errorf("full: %d %s", w.Code, w.Body)
		}
	}
	if list, err := s.List(context.Background(), "f1"); err != nil || len(list) != 1 {
		t.Errorf("stored %d, %v", len(list), err)
	}
	if n := strings.Count(logs.String(), "SUBMISSIONS_PER_DAY"); n != 1 {
		t.Errorf("warned %d times", n)
	}
}
