package httpapi

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/quietform/server/internal/clientip"
	"github.com/giordano137/quietform/server/internal/ratelimit"
	"github.com/giordano137/quietform/server/internal/store"
	"github.com/giordano137/quietform/server/internal/submission"
)

const (
	site = "https://example.org"
	path = "/api/v1/forms/f1/submissions"
	good = `{"intent":"idea","message":"Hello","page":"https://example.org/docs","elapsedMs":5000}`
)

func setup(t *testing.T, max int) (http.Handler, *store.Store, *bytes.Buffer) {
	t.Helper()
	s, err := store.Open(context.Background(), filepath.Join(t.TempDir(), "q.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	err = s.CreateForm(context.Background(), store.Form{ID: "f1", Name: "Docs", Origins: []string{site},
		Options: submission.Options{Intents: []string{"idea"}, MaxMessage: 100}})
	if err != nil {
		t.Fatal(err)
	}
	clients, err := clientip.New("")
	if err != nil {
		t.Fatal(err)
	}
	logs := &bytes.Buffer{}
	api := &API{Store: s, Limiter: ratelimit.New(max, time.Hour), Clients: clients,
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
		{"too fast", path, site, "application/json", replace(`5000`, `100`), 201, 1, true},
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

func (panicking) Form(context.Context, string) (store.Form, error) { panic("secret input") }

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
