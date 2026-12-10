package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
	"github.com/giordano137/leaveword/server/internal/submission"
)

var secret = "whsec_" + base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7}, 32))

func TestNewChecksTheSettings(t *testing.T) {
	good := Config{URL: "https://n8n.example/webhook/x", Secret: secret, Public: "https://feedback.example"}
	if s, err := New(good); err != nil || s == nil {
		t.Fatalf("good settings: %v", err)
	}
	if s, err := New(Config{}); s != nil || err != nil {
		t.Errorf("off: %v, %v", s, err)
	}
	for name, c := range map[string]Config{
		"secret alone":  {Secret: secret},
		"no secret":     {URL: good.URL, Public: good.Public},
		"short secret":  {URL: good.URL, Public: good.Public, Secret: "whsec_" + base64.StdEncoding.EncodeToString([]byte("short"))},
		"no prefix":     {URL: good.URL, Public: good.Public, Secret: strings.TrimPrefix(secret, "whsec_")},
		"not base64":    {URL: good.URL, Public: good.Public, Secret: "whsec_!!!"},
		"no public":     {URL: good.URL, Secret: secret},
		"ftp":           {URL: "ftp://x.example/", Secret: secret, Public: good.Public},
		"no host":       {URL: "https:///x", Secret: secret, Public: good.Public},
		"with password": {URL: "https://u:p@x.example/", Secret: secret, Public: good.Public},
		"relative":      {URL: "/hook", Secret: secret, Public: good.Public},
	} {
		if s, err := New(c); err == nil || s != nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestNewChecksTheFormat(t *testing.T) {
	ok := Config{URL: "https://ntfy.example/leaveword", Format: FormatNtfy, Public: "https://feedback.example"}
	if s, err := New(ok); err != nil || s == nil {
		t.Fatalf("ntfy without a secret: %v", err)
	}
	withToken := ok
	withToken.Token = "tk_abc"
	if _, err := New(withToken); err != nil {
		t.Errorf("ntfy with a token: %v", err)
	}
	for name, c := range map[string]Config{
		"ntfy with a secret":  {URL: ok.URL, Format: FormatNtfy, Public: ok.Public, Secret: secret},
		"json with a token":   {URL: ok.URL, Public: ok.Public, Secret: secret, Token: "tk_abc"},
		"unknown format":      {URL: ok.URL, Format: "xml", Public: ok.Public, Secret: secret},
		"token with a space":  {URL: ok.URL, Format: FormatNtfy, Public: ok.Public, Token: "tk_a b"},
		"ntfy without public": {URL: ok.URL, Format: FormatNtfy},
	} {
		if s, err := New(c); err == nil || s != nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestSendNtfy(t *testing.T) {
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r, must(io.ReadAll(r.Body))
	}))
	defer srv.Close()
	s := must(New(Config{URL: srv.URL + "/leaveword", Format: FormatNtfy, Token: "tk_secret", Public: "https://feedback.example/"}))
	// A name may be anything an admin typed: umlauts, and a line break that
	// must not become a header of its own.
	b := storage.Batch{FormID: "abc", FormName: "Über uns\r\nX-Evil: 1", Kind: storage.EventSubmissionCreated, Count: 3, LastID: 5}
	if err := s.Send(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	if got.Method != "POST" || got.URL.Path != "/leaveword" || string(body) != "3 new messages" ||
		got.Header.Get("Click") != "https://feedback.example/#form/abc" ||
		got.Header.Get("Authorization") != "Bearer tk_secret" || got.Header.Get("X-Evil") != "" {
		t.Errorf("request: %s %s %v %q", got.Method, got.URL, got.Header, body)
	}
	title, err := new(mime.WordDecoder).DecodeHeader(got.Header.Get("Title"))
	if err != nil || title != "Über uns X-Evil: 1" {
		t.Errorf("title %q decodes to %q, %v", got.Header.Get("Title"), title, err)
	}
	for h := range got.Header {
		if strings.HasPrefix(strings.ToLower(h), "webhook-") {
			t.Errorf("a signature header on a message without signature: %s", h)
		}
	}
	b.Count = 1
	if err := s.Send(context.Background(), b); err != nil || string(body) != "1 new message" {
		t.Errorf("one message: %q, %v", body, err)
	}
}

// verify is what a receiver does, written out from the specification.
func verify(t *testing.T, r *http.Request, body []byte) {
	t.Helper()
	key, err := ParseSecret(secret)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s.%s.%s", r.Header.Get("webhook-id"), r.Header.Get("webhook-timestamp"), body)
	want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(want), []byte(r.Header.Get("webhook-signature"))) {
		t.Errorf("signature %q, want %q", r.Header.Get("webhook-signature"), want)
	}
}

func TestSignMatchesTheSpecificationExample(t *testing.T) {
	// A fixed input, so that a change of the format is noticed.
	key := bytes.Repeat([]byte{7}, 32)
	got := Sign(key, "msg_1", time.Unix(1700000000, 0), []byte(`{"a":1}`))
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte(`msg_1.1700000000.{"a":1}`))
	if want := "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil)); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestSend(t *testing.T) {
	var got *http.Request
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got, body = r, must(io.ReadAll(r.Body))
	}))
	defer srv.Close()
	s, err := New(Config{URL: srv.URL + "/hook?x=1", Secret: secret, Public: "https://feedback.example/"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return now }
	b := storage.Batch{FormID: "abc", FormName: "Docs", Kind: storage.EventSubmissionCreated, Count: 3, LastID: 42}
	if err := s.Send(context.Background(), b); err != nil {
		t.Fatal(err)
	}
	if got.Method != "POST" || got.URL.RawQuery != "x=1" || got.Header.Get("Content-Type") != "application/json" ||
		got.Header.Get("webhook-id") != "msg_abc_42" || got.Header.Get("webhook-timestamp") != fmt.Sprint(now.Unix()) {
		t.Errorf("request: %s %s %v", got.Method, got.URL, got.Header)
	}
	verify(t, got, body)
	want := `{"type":"submission.created","timestamp":"2026-12-06T10:00:00Z","data":{"form":{"id":"abc","name":"Docs"},"count":3,"link":"https://feedback.example/#form/abc"}}`
	if string(body) != want {
		t.Errorf("body\n got %s\nwant %s", body, want)
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		t.Error(err)
	}
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func TestSendFailures(t *testing.T) {
	for name, handler := range map[string]http.HandlerFunc{
		"server error": func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 500) },
		"not found":    func(w http.ResponseWriter, r *http.Request) { http.Error(w, "no", 404) },
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "http://elsewhere.invalid/", http.StatusTemporaryRedirect)
		},
	} {
		srv := httptest.NewServer(handler)
		s := must(New(Config{URL: srv.URL, Secret: secret, Public: "https://x.example"}))
		err := s.Send(context.Background(), storage.Batch{FormID: "a", Kind: "k", Count: 1, LastID: 1})
		srv.Close()
		if err == nil {
			t.Errorf("%s: no error", name)
		}
	}

	// The log must not learn the address of the receiver.
	s := must(New(Config{URL: "http://secret-host.invalid:1/path-token", Secret: secret, Public: "https://x.example"}))
	err := s.Send(context.Background(), storage.Batch{FormID: "a", Kind: "k", Count: 1, LastID: 1})
	if err == nil || strings.Contains(err.Error(), "secret-host") || strings.Contains(err.Error(), "path-token") {
		t.Errorf("error = %v", err)
	}
}

type recorder struct {
	mu    sync.Mutex
	calls []string
	fail  bool
}

func (r *recorder) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls = append(r.calls, req.Header.Get("webhook-id"))
	if r.fail {
		http.Error(w, "down", 503)
	}
}

func TestFlush(t *testing.T) {
	ctx := context.Background()
	store := must(sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.db")))
	defer store.Close()
	for _, id := range []string{"a", "b"} {
		if err := store.CreateForm(ctx, storage.Form{ID: id, Name: id, Options: submission.Options{Intents: []string{"idea"}}}); err != nil {
			t.Fatal(err)
		}
	}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	add := func(form string) {
		t.Helper()
		if err := store.Add(ctx, form, submission.Submission{Intent: "idea", Message: "secret words"}, now, false, 0); err != nil {
			t.Fatal(err)
		}
	}
	add("a")
	add("a")
	add("b")

	rec := &recorder{fail: true}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	d := &Dispatcher{Store: store, Sender: must(New(Config{URL: srv.URL, Secret: secret, Public: "https://x.example"})),
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}

	// The receiver is down: one try per form, not per message.
	if err := d.Flush(ctx, now); err != nil {
		t.Fatal(err)
	}
	if len(rec.calls) != 2 {
		t.Fatalf("calls = %v", rec.calls)
	}
	// Not yet due: nothing is sent.
	if err := d.Flush(ctx, now.Add(30*time.Second)); err != nil || len(rec.calls) != 2 {
		t.Fatalf("too early: %v, %v", rec.calls, err)
	}
	// Later and the receiver is back. A new message joins the batch of a.
	rec.fail = false
	add("a")
	if err := d.Flush(ctx, now.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if len(rec.calls) != 4 {
		t.Fatalf("calls = %v", rec.calls)
	}
	if left := must(store.Pending(ctx)); len(left) != 0 {
		t.Errorf("still pending: %+v", left)
	}
	// Nothing to do, nothing sent.
	if err := d.Flush(ctx, now.Add(time.Hour)); err != nil || len(rec.calls) != 4 {
		t.Errorf("idle: %v, %v", rec.calls, err)
	}
}

func TestFlushGivesUp(t *testing.T) {
	ctx := context.Background()
	store := must(sqlite.Open(ctx, filepath.Join(t.TempDir(), "t.db")))
	defer store.Close()
	if err := store.CreateForm(ctx, storage.Form{ID: "a", Name: "a", Options: submission.Options{Intents: []string{"idea"}}}); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	if err := store.Add(ctx, "a", submission.Submission{Intent: "idea", Message: "x"}, now, false, 0); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{fail: true}
	srv := httptest.NewServer(rec)
	defer srv.Close()
	d := &Dispatcher{Store: store, Sender: must(New(Config{URL: srv.URL, Secret: secret, Public: "https://x.example"})),
		Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for i := range MaxAttempts {
		if err := d.Flush(ctx, now.Add(time.Duration(i)*2*time.Hour)); err != nil {
			t.Fatal(err)
		}
	}
	if len(rec.calls) != MaxAttempts {
		t.Errorf("tried %d times, want %d", len(rec.calls), MaxAttempts)
	}
	if left := must(store.Pending(ctx)); len(left) != 0 {
		t.Errorf("a batch given up on stays: %+v", left)
	}
}
