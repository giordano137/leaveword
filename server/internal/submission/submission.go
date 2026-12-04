// Package submission holds the rules for what a form accepts.
// It knows nothing about HTTP or the database.
package submission

import (
	"errors"
	"net/mail"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Message and anchor limits count characters, email and page address count bytes.
const (
	DefaultMaxMessage = 10_000
	CeilingMaxMessage = 50_000 // no form can allow more
	MaxEmail          = 254
	MaxPage           = 2048
	maxAnchor         = 100
)

var (
	ErrIntent  = errors.New("unknown intent")
	ErrMessage = errors.New("message is empty, too long or not valid text")
	ErrRole    = errors.New("unknown role")
	ErrEmail   = errors.New("invalid email address")
	ErrPage    = errors.New("invalid page address")
)

// BuiltinIntents are stored by these IDs. A widget shows them in the language of
// the page. Any other intent of a form is its own label (ADR 0011).
var BuiltinIntents = []string{"feedback", "idea", "wish", "question"}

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
		Message: strings.TrimSpace(cleanText(in.Message)),
		Role:    in.Role,
		Email:   strings.TrimSpace(in.Email),
	}
	if !slices.Contains(opts.Intents, out.Intent) {
		return Submission{}, ErrIntent
	}
	if out.Message == "" || !utf8.ValidString(in.Message) || strings.ContainsRune(in.Message, 0) ||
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

// cleanText unifies line breaks and removes characters that are invisible but
// can change how a terminal or page displays the text around them.
func cleanText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Map(func(r rune) rune {
		if r != '\n' && r != '\t' && isHidden(r) {
			return -1
		}
		return r
	}, s)
}

// isHidden reports control characters and bidirectional overrides. Other format
// characters stay, emoji sequences and some scripts need them.
func isHidden(r rune) bool {
	return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
}

// validEmail accepts a bare address only, without a display name.
func validEmail(s string) bool {
	if len(s) > MaxEmail || strings.ContainsFunc(s, isHidden) {
		return false
	}
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Address == s
}

// cleanPage keeps scheme, host, path and a fragment that looks like a heading
// anchor. User info and query are dropped, because they can carry tokens or
// other personal data. A token inside the path is not detected.
func cleanPage(s string) (string, error) {
	if len(s) > MaxPage {
		return "", ErrPage
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", ErrPage
	}
	clean := &url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}
	if isAnchor(u.Fragment) {
		clean.Fragment, clean.RawFragment = u.Fragment, u.RawFragment
	}
	return clean.String(), nil
}

// isAnchor is a heuristic: letters, digits and a little punctuation, not too long.
func isAnchor(s string) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > maxAnchor {
		return false
	}
	return !strings.ContainsFunc(s, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) && !strings.ContainsRune("-_.:", r)
	})
}
