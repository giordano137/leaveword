// Package submission holds the rules for what a form accepts.
// It knows nothing about HTTP or the database.
package submission

import (
	"errors"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"unicode/utf8"
)

// The message limit counts characters, email and page address count bytes.
const (
	DefaultMaxMessage = 10_000
	CeilingMaxMessage = 50_000 // no form can allow more
	MaxEmail          = 254
	MaxPage           = 2048
)

var (
	ErrIntent  = errors.New("unknown intent")
	ErrMessage = errors.New("message is empty, too long or not valid text")
	ErrRole    = errors.New("unknown role")
	ErrEmail   = errors.New("invalid email address")
	ErrPage    = errors.New("invalid page address")
)

// Options are the choices a form offers.
type Options struct {
	Intents []string
	Roles   []string
	// MaxMessage is the longest message in characters. Zero means the default.
	MaxMessage int
}

// MessageLimit is the limit that applies to this form.
func (o Options) MessageLimit() int {
	if o.MaxMessage <= 0 {
		return DefaultMaxMessage
	}
	return min(o.MaxMessage, CeilingMaxMessage)
}

// Submission is one message sent through a form. Role and Email may be empty.
// There is deliberately no field for a client address.
type Submission struct {
	Intent  string
	Message string
	Role    string
	Email   string
	Page    string
}

// Validate checks untrusted input against a form and returns the cleaned value.
func Validate(in Submission, opts Options) (Submission, error) {
	out := Submission{
		Intent:  in.Intent,
		Message: strings.TrimSpace(in.Message),
		Role:    in.Role,
		Email:   strings.TrimSpace(in.Email),
	}
	if !slices.Contains(opts.Intents, out.Intent) {
		return Submission{}, ErrIntent
	}
	if out.Message == "" || !utf8.ValidString(out.Message) || strings.ContainsRune(out.Message, 0) ||
		utf8.RuneCountInString(out.Message) > opts.MessageLimit() {
		return Submission{}, ErrMessage
	}
	if out.Role != "" && !slices.Contains(opts.Roles, out.Role) {
		return Submission{}, ErrRole
	}
	if out.Email != "" && !validEmail(out.Email) {
		return Submission{}, ErrEmail
	}
	page, err := cleanPage(in.Page)
	if err != nil {
		return Submission{}, err
	}
	out.Page = page
	return out, nil
}

// validEmail accepts a bare address only, without a display name.
func validEmail(s string) bool {
	if len(s) > MaxEmail {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}

// cleanPage keeps scheme, host and path. Query and fragment are dropped,
// because they can carry tokens or other personal data.
func cleanPage(s string) (string, error) {
	if len(s) > MaxPage {
		return "", ErrPage
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", ErrPage
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String(), nil
}
