// Package design holds the rules for how a form may look. It knows nothing
// about HTTP or the database.
package design

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/giordano137/leaveword/server/internal/submission"
)

// MaxLogo is the largest logo in bytes, MaxInput the largest design document.
const (
	MaxLogo  = 512 << 10
	MaxInput = MaxLogo*2 + 64<<10
	maxRoles = 20
)

// Intent replaces the built-in texts of one built-in intent.
type Intent struct {
	Label    string `json:"label,omitempty"`
	Question string `json:"question,omitempty"`
}

// Design is what a form shows. Empty fields mean the texts and colour of the widget.
type Design struct {
	Title  string `json:"title,omitempty"`
	Lead   string `json:"lead,omitempty"`
	Accent string `json:"accent,omitempty"`
	// The form page (decision 0012): "centered" or empty for two columns, a longer
	// introduction, and whether the three assurances are left out.
	PageLayout string `json:"pageLayout,omitempty"`
	PageLead   string `json:"pageLead,omitempty"`
	HideTrust  bool   `json:"hideTrust,omitempty"`
	// Whether the embedded form shows the logo (decision 0012).
	WidgetLogo bool `json:"widgetLogo,omitempty"`
	// "top", "side", or empty: the widget decides by room and shape.
	LogoPosition string            `json:"logoPosition,omitempty"`
	Beam         bool              `json:"beam,omitempty"`
	Intents      map[string]Intent `json:"intents,omitempty"`
}

// Logo is an image. Hash is part of its address, so a new logo gets a new one.
type Logo struct {
	Type string
	Data []byte
	Hash string
}

// Input is what is published: the design, and optionally roles and a logo.
type Input struct {
	Design Design
	Roles  []string // nil keeps the roles of the form
	Logo   *Logo    // nil means no logo
}

var hexColour = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// Parse reads and checks a design document.
func Parse(r io.Reader) (Input, error) {
	var raw struct {
		Design
		Roles []string `json:"roles"`
		Logo  string   `json:"logo"` // a data URL
	}
	dec := json.NewDecoder(io.LimitReader(r, MaxInput))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Input{}, fmt.Errorf("not a design: %w", err)
	}
	if dec.Decode(&struct{}{}) != io.EOF {
		return Input{}, errors.New("not a design: more than one value")
	}
	d := raw.Design
	if !text(d.Title, 120) || !text(d.Lead, 300) {
		return Input{}, errors.New("title or lead is too long or holds control characters")
	}
	if d.PageLayout != "" && d.PageLayout != "centered" {
		return Input{}, errors.New("pageLayout must be centered")
	}
	// The only text that may have paragraphs.
	if !text(strings.NewReplacer("\r", "", "\n", " ").Replace(d.PageLead), 1000) {
		return Input{}, errors.New("pageLead is too long or holds control characters")
	}
	if d.LogoPosition != "" && d.LogoPosition != "top" && d.LogoPosition != "side" {
		return Input{}, errors.New("logoPosition must be top or side")
	}
	if d.Accent != "" && !hexColour.MatchString(d.Accent) {
		return Input{}, errors.New("accent must look like #0b6e75")
	}
	for id, in := range d.Intents {
		if !slices.Contains(submission.BuiltinIntents, id) {
			return Input{}, fmt.Errorf("unknown intent %q", id)
		}
		if !text(in.Label, 40) || !text(in.Question, 120) {
			return Input{}, fmt.Errorf("a text of intent %q is too long", id)
		}
	}
	if len(raw.Roles) > maxRoles {
		return Input{}, fmt.Errorf("at most %d roles", maxRoles)
	}
	for i, role := range raw.Roles {
		if strings.TrimSpace(role) != role || role == "" || !text(role, 80) || slices.Contains(raw.Roles[:i], role) {
			return Input{}, fmt.Errorf("role %q is empty, too long, repeated or has outer spaces", role)
		}
	}
	out := Input{Design: d, Roles: raw.Roles}
	if raw.Logo != "" {
		logo, err := parseLogo(raw.Logo)
		if err != nil {
			return Input{}, err
		}
		out.Logo = &logo
	}
	return out, nil
}

func text(s string, max int) bool {
	return utf8.RuneCountInString(s) <= max && !strings.ContainsFunc(s, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r)
	})
}

// parseLogo checks that the content is what the type says. SVG may hold
// scripts. The server therefore delivers logos sandboxed.
func parseLogo(url string) (Logo, error) {
	head, encoded, found := strings.Cut(url, ";base64,")
	kind, isData := strings.CutPrefix(head, "data:")
	if !found || !isData {
		return Logo{}, errors.New("logo must be a base64 data URL")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) == 0 || len(data) > MaxLogo {
		return Logo{}, errors.New("logo is not readable or larger than 512 KB")
	}
	ok := false
	switch kind {
	case "image/png":
		ok = bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	case "image/webp":
		ok = len(data) > 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP"
	case "image/svg+xml":
		ok = isSVG(data)
	}
	if !ok {
		return Logo{}, errors.New("logo must be an SVG, PNG or WebP image")
	}
	sum := sha256.Sum256(data)
	return Logo{Type: kind, Data: data, Hash: fmt.Sprintf("%x", sum[:8])}, nil
}

func isSVG(data []byte) bool {
	dec := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := dec.Token()
		if err != nil {
			return false
		}
		if start, ok := token.(xml.StartElement); ok {
			return start.Name.Local == "svg"
		}
	}
}

// Document is the JSON Parse reads.
type Document struct {
	Design
	Roles []string `json:"roles"`
	Logo  string   `json:"logo,omitempty"` // a data URL
}

// Encode writes an input as a document.
func Encode(in Input) Document {
	doc := Document{Design: in.Design, Roles: in.Roles}
	if in.Logo != nil {
		doc.Logo = "data:" + in.Logo.Type + ";base64," + base64.StdEncoding.EncodeToString(in.Logo.Data)
	}
	return doc
}
