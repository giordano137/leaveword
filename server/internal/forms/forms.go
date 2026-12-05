// Package forms holds the rules for a form and who may do what with it. It
// knows nothing about HTTP or the database.
package forms

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxName    = 80
	maxOrigins = 20
	// MaxRetention is the longest retention in months.
	MaxRetention = 1200
)

var (
	ErrName   = errors.New("a form needs a name of at most 80 characters")
	ErrOrigin = errors.New("expected something like https://example.org")
)

// Origin returns what a browser sends as Origin: scheme and host, nothing else.
func Origin(v string) (string, error) {
	u, err := url.Parse(strings.TrimSuffix(strings.TrimSpace(v), "/"))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || len(u.Host) > 255 ||
		strings.ContainsFunc(u.Host, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == '*' }) {
		return "", ErrOrigin
	}
	host := strings.ToLower(u.Host)
	if u.Scheme == "https" {
		host = strings.TrimSuffix(host, ":443")
	} else {
		host = strings.TrimSuffix(host, ":80")
	}
	return u.Scheme + "://" + host, nil
}

// Origins checks a list and removes repetitions. At least one is needed.
func Origins(values []string) ([]string, error) {
	var out []string
	for _, v := range values {
		o, err := Origin(v)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, o) {
			out = append(out, o)
		}
	}
	if len(out) == 0 || len(out) > maxOrigins {
		return nil, ErrOrigin
	}
	return out, nil
}

// Name checks and trims the name of a form.
func Name(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || utf8.RuneCountInString(v) > maxName || strings.ContainsFunc(v, unicode.IsControl) {
		return "", ErrName
	}
	return v, nil
}

// Shortens reports whether a new retention deletes what the old one kept. Zero
// keeps everything.
func Shortens(old, new int) bool { return new != 0 && (old == 0 || new < old) }

// Action is something done with a form.
type Action int

const (
	Read   Action = iota // see the form and its submissions
	Handle               // done, highlight, spam, notes
	Manage               // settings, design, deleting
)

// Allowed is the one place that decides (ADR 0003). assigned says whether the
// form was given to the account. Whoever may not even read a form must not
// learn that it exists.
func Allowed(role string, assigned bool, action Action) bool {
	switch role {
	case "admin":
		return true
	case "editor":
		return assigned && action != Manage
	case "viewer":
		return assigned && action == Read
	}
	return false
}
