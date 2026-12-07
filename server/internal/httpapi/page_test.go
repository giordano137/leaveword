package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/design"
	"github.com/giordano137/leaveword/server/internal/ratelimit"
)

const own = "https://q.example.org"

func TestFormPage(t *testing.T) {
	_, s, _ := setup(t, 10)
	api := &API{Store: s, Own: own, Key: []byte("0123456789abcdef0123456789abcdef"), Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	h := api.Handler()
	get := func(path string, headers ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("GET", path, nil)
		for i := 0; i+1 < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	ctx := context.Background()
	err := s.Publish(ctx, "f1", design.Input{Design: design.Design{Title: `<script>x</script>`, PageLead: "More\nabout it"},
		Logo: &design.Logo{Type: "image/png", Hash: "aa", Data: []byte("x")}})
	if err != nil {
		t.Fatal(err)
	}
	same := []string{"Sec-Fetch-Site", "same-origin"}

	// Off by default: no page, and the server itself may not use the form.
	if w := get("/f/f1"); w.Code != http.StatusNotFound {
		t.Errorf("page while off: %d", w.Code)
	}
	if w := get("/api/v1/forms/f1", same...); w.Code != http.StatusForbidden {
		t.Errorf("own origin while off: %d", w.Code)
	}

	f, _ := s.Form(ctx, "f1")
	f.PageEnabled, f.Slug, f.ImprintURL = true, "mitmachen", "https://docs.example.org/impressum"
	if err := s.UpdateForm(ctx, f); err != nil {
		t.Fatal(err)
	}
	w := get("/f/f1", "Accept-Language", "de-DE,de;q=0.9")
	body := w.Body.String()
	if w.Code != 200 || strings.Contains(body, "<script>x") || !strings.Contains(body, `lang="de"`) || !strings.Contains(body, "noindex") ||
		!strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'") {
		t.Errorf("page: %d %v %s", w.Code, w.Header(), body)
	}
	if w := get("/f/mitmachen"); w.Code != 200 || !strings.Contains(w.Body.String(), `form="f1"`) || !strings.Contains(w.Body.String(), `rel="icon"`) ||
		!strings.Contains(w.Body.String(), `og:image" content="`+own+`/v1/logos/f1/aa"`) {
		t.Errorf("by slug: %d %s", w.Code, w.Body)
	}
	// ?lang= decides over the browser; anything else falls back to the browser.
	for _, c := range []struct{ path, accept, want string }{
		{"/f/f1?lang=en", "de-DE,de;q=0.9", "en"},
		{"/f/f1?lang=de", "en-US", "de"},
		{"/f/f1?lang=de", "", "de"},
		{"/f/f1?lang=fr", "de-DE", "de"},
		{"/f/f1?lang=fr", "en-US", "en"},
		{"/f/f1?lang=", "de", "de"},
		{"/f/f1?lang=DE", "en", "en"},
		{`/f/f1?lang="><script>`, "en", "en"},
		{"/f/f1", "", "en"},
	} {
		w := get(c.path, "Accept-Language", c.accept)
		if w.Code != 200 || !strings.Contains(w.Body.String(), `<html lang="`+c.want+`">`) || w.Header().Get("Vary") != "Accept-Language" {
			t.Errorf("%s with %q: want %s, got %d %s", c.path, c.accept, c.want, w.Code, w.Body.String()[:60])
		}
	}
	if w := get("/f/none"); w.Code != http.StatusNotFound {
		t.Errorf("unknown form: %d", w.Code)
	}

	var got settings
	if err := json.Unmarshal(get("/api/v1/forms/f1", same...).Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Page == nil || got.Page.Imprint != "https://docs.example.org/impressum" || got.Page.Lead != "More\nabout it" || !got.Page.Trust || got.Logo == "" {
		t.Errorf("settings for the page: %+v", got)
	}
	// Sending from the page, with its own address, works.
	api.Limiter = ratelimit.New(10, time.Hour)
	sent := send(h, "POST", "/api/v1/forms/f1/submissions", own, "application/json",
		`{"intent":"idea","message":"from the page","role":"","email":"","page":"`+own+`/f/f1","website":"","token":"`+got.Token+`"}`)
	if sent.Code != http.StatusCreated {
		t.Errorf("submit from the page: %d %s", sent.Code, sent.Body)
	}

	// A website gets neither the page texts nor, unasked, the logo.
	got = settings{}
	if err := json.Unmarshal(get("/api/v1/forms/f1", "Origin", site, "Sec-Fetch-Site", "cross-site").Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Page != nil || got.Logo != "" {
		t.Errorf("settings for a website: %+v", got)
	}
	for _, headers := range [][]string{{}, {"Sec-Fetch-Site", "cross-site"}, {"Origin", "https://evil.example", "Sec-Fetch-Site", "same-origin"}} {
		if w := get("/api/v1/forms/f1", headers...); w.Code != http.StatusForbidden {
			t.Errorf("%v: %d", headers, w.Code)
		}
	}
}
