// Package webhook tells another system that something happened (ADR 0021).
//
// It sends a signed POST in the format of Standard Webhooks 1.0 (symmetric
// scheme), which many receivers and libraries already verify. A message says
// that there is news and where to read it. It never carries what a visitor
// wrote.
package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

const (
	secretPrefix = "whsec_"
	// Interval is how often events are collected. Everything that happened to a
	// form in between goes out as one message.
	Interval = 30 * time.Second
	timeout  = 10 * time.Second
	// MaxAttempts: after that a batch is dropped, the messages are still in the
	// dashboard. With the pauses below that is about three hours.
	MaxAttempts = 8
	maxPause    = time.Hour
	// KeepEvents is how long an event waits at most.
	KeepEvents = 3 * 24 * time.Hour
)

// Formats of a message.
const (
	FormatJSON = "json" // signed JSON, the default
	FormatNtfy = "ntfy" // plain text for a topic of ntfy, which has no signature
)

// Config says where messages go. The zero value means off.
type Config struct {
	URL    string // https, or http for a receiver in your own network
	Format string // FormatJSON if empty
	Secret string // JSON: "whsec_" and base64 of 24 to 64 random bytes
	Token  string // ntfy: an access token, if the server asks for one
	Public string // address of the server, for the links
}

// Sender sends batches.
type Sender struct {
	url    string
	format string
	token  string
	key    []byte
	public string
	client *http.Client
	Now    func() time.Time
}

// New checks the settings. It returns nil, nil for an empty URL.
func New(c Config) (*Sender, error) {
	if c.URL == "" {
		if c.Secret != "" {
			return nil, errors.New("WEBHOOK_SECRET is set without WEBHOOK_URL")
		}
		return nil, nil
	}
	u, err := url.Parse(c.URL)
	switch {
	case err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http"):
		return nil, errors.New("WEBHOOK_URL must be an http or https address")
	case u.User != nil:
		// It would end up in logs and process listings. The signature is the proof.
		return nil, errors.New("WEBHOOK_URL must not contain a user name or password, receivers check the signature")
	}
	format := c.Format
	if format == "" {
		format = FormatJSON
	}
	var key []byte
	switch format {
	case FormatJSON:
		if c.Token != "" {
			return nil, errors.New("WEBHOOK_TOKEN is only used with WEBHOOK_FORMAT=ntfy, a JSON message is signed instead")
		}
		if key, err = ParseSecret(c.Secret); err != nil {
			return nil, err
		}
	case FormatNtfy:
		if c.Secret != "" {
			return nil, errors.New("WEBHOOK_SECRET is not used with WEBHOOK_FORMAT=ntfy, ntfy has no signature, remove it")
		}
		if strings.ContainsAny(c.Token, " \t\r\n") {
			return nil, errors.New("WEBHOOK_TOKEN must not contain spaces")
		}
	default:
		return nil, errors.New("WEBHOOK_FORMAT must be json or ntfy")
	}
	if c.Public == "" {
		return nil, errors.New("WEBHOOK_URL needs PUBLIC_URL, the messages link to the dashboard")
	}
	return &Sender{
		url: c.URL, format: format, token: c.Token, key: key, public: strings.TrimSuffix(c.Public, "/"),
		client: &http.Client{
			Timeout: timeout,
			// A redirect would send the signed message somewhere else.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
		Now: time.Now,
	}, nil
}

// ParseSecret returns the key inside a secret such as "whsec_MfKQ9r8G...".
func ParseSecret(secret string) ([]byte, error) {
	raw, ok := strings.CutPrefix(secret, secretPrefix)
	if !ok {
		return nil, fmt.Errorf("WEBHOOK_SECRET must start with %q, make one with: echo %s$(openssl rand -base64 32)", secretPrefix, secretPrefix)
	}
	key, err := base64.StdEncoding.DecodeString(raw)
	if err != nil || len(key) < 24 || len(key) > 64 {
		return nil, errors.New("WEBHOOK_SECRET must hold 24 to 64 random bytes in base64")
	}
	return key, nil
}

// Sign returns the value of the webhook-signature header.
func Sign(key []byte, id string, at time.Time, body []byte) string {
	mac := hmac.New(sha256.New, key)
	fmt.Fprintf(mac, "%s.%d.", id, at.Unix())
	mac.Write(body)
	return "v1," + base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

type message struct {
	Type      string    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
	Data      data      `json:"data"`
}

type data struct {
	Form  form   `json:"form"`
	Count int    `json:"count"`
	Link  string `json:"link"`
}

type form struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ID names a batch. A repeated attempt has the same one, so a receiver can
// recognise it.
func ID(b storage.Batch) string { return "msg_" + b.FormID + "_" + strconv.FormatInt(b.LastID, 10) }

// Send delivers one batch. Anything but a 2xx answer is an error.
func (s *Sender) Send(ctx context.Context, b storage.Batch) error {
	now := s.Now().UTC().Truncate(time.Second)
	link := s.public + "/#form/" + b.FormID
	var body []byte
	header := http.Header{"User-Agent": {"leaveword"}}
	switch s.format {
	case FormatNtfy:
		body = []byte(plainText(b))
		header.Set("Content-Type", "text/plain; charset=utf-8")
		header.Set("Title", headerText(b.FormName))
		header.Set("Click", link)
		if s.token != "" {
			header.Set("Authorization", "Bearer "+s.token)
		}
	default:
		var err error
		body, err = json.Marshal(message{
			Type:      b.Kind,
			Timestamp: now,
			Data:      data{Form: form{ID: b.FormID, Name: b.FormName}, Count: b.Count, Link: link},
		})
		if err != nil {
			return err
		}
		id := ID(b)
		header.Set("Content-Type", "application/json")
		header.Set("webhook-id", id)
		header.Set("webhook-timestamp", strconv.FormatInt(now.Unix(), 10))
		header.Set("webhook-signature", Sign(s.key, id, now, body))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url, bytes.NewReader(body))
	if err != nil {
		return errors.New("build request")
	}
	req.Header = header
	resp, err := s.client.Do(req)
	if err != nil {
		// The error of net/http names the address. Leave it out of the log.
		var timedOut interface{ Timeout() bool }
		if errors.As(err, &timedOut) && timedOut.Timeout() {
			return errors.New("receiver did not answer in time")
		}
		return errors.New("receiver not reachable")
	}
	defer resp.Body.Close()
	io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("receiver answered %d", resp.StatusCode)
	}
	return nil
}

// Dispatcher sends what the outbox holds.
type Dispatcher struct {
	Store  storage.Outbox
	Sender *Sender
	Log    *slog.Logger

	tries map[string]*attempt // by form and kind, lost on restart
}

type attempt struct {
	n    int
	next time.Time
}

// Flush sends every pending batch that is due. A failing receiver costs one
// try per batch, not one per message.
func (d *Dispatcher) Flush(ctx context.Context, now time.Time) error {
	batches, err := d.Store.Pending(ctx)
	if err != nil {
		return err
	}
	if d.tries == nil {
		d.tries = map[string]*attempt{}
	}
	for _, b := range batches {
		key := b.FormID + "/" + b.Kind
		a := d.tries[key]
		if a != nil && now.Before(a.next) {
			continue
		}
		err := d.Sender.Send(ctx, b)
		if err == nil {
			delete(d.tries, key)
			if err := d.Store.Sent(ctx, b); err != nil {
				return err
			}
			continue
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if a == nil {
			a = &attempt{}
			d.tries[key] = a
		}
		a.n++
		if a.n >= MaxAttempts {
			d.Log.Error("webhook given up, the messages are in the dashboard", "form", b.FormID, "events", b.Count, "error", err)
			delete(d.tries, key)
			if err := d.Store.Sent(ctx, b); err != nil {
				return err
			}
			continue
		}
		a.next = now.Add(min(time.Minute<<(a.n-1), maxPause))
		d.Log.Warn("webhook failed, will try again", "form", b.FormID, "attempt", a.n, "error", err)
	}
	return nil
}

// Run flushes every Interval until ctx ends.
func (d *Dispatcher) Run(ctx context.Context) {
	tick := time.NewTicker(Interval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		if err := d.Flush(ctx, time.Now()); err != nil && ctx.Err() == nil {
			d.Log.Error("webhook", "error", err)
		}
	}
}

// plainText is the line of a notification: that there is news, not what it is.
func plainText(b storage.Batch) string {
	if b.Kind == storage.EventSubmissionCreated {
		if b.Count == 1 {
			return "1 new message"
		}
		return strconv.Itoa(b.Count) + " new messages"
	}
	return "News in the form"
}

// headerText makes a name safe for a header: no control characters, so that
// nothing can add a header of its own, and RFC 2047 where it is not plain ASCII.
func headerText(v string) string {
	v = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return ' '
		}
		return r
	}, v)
	return mime.QEncoding.Encode("UTF-8", strings.Join(strings.Fields(v), " "))
}
