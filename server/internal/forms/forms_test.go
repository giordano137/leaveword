package forms

import (
	"slices"
	"strings"
	"testing"
)

func TestOrigins(t *testing.T) {
	got, err := Origins([]string{" https://Docs.Example.org:443/ ", "https://docs.example.org", "http://localhost:3000"})
	if err != nil || !slices.Equal(got, []string{"https://docs.example.org", "http://localhost:3000"}) {
		t.Fatalf("%v, %v", got, err)
	}
	for _, bad := range []string{"", "docs.example.org", "https://a.example/path", "ftp://a.example", "https://u@a.example",
		"javascript:alert(1)", "https://*.example.org", "https://a.example?x=1"} {
		if _, err := Origins([]string{bad}); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := Origins(nil); err == nil {
		t.Error("accepted no website")
	}
}

func TestNameAndRetention(t *testing.T) {
	for name, ok := range map[string]bool{" Docs ": true, "": false, "  ": false, "a\nb": false, strings.Repeat("ä", 80): true, strings.Repeat("a", 81): false} {
		if _, err := Name(name); (err == nil) != ok {
			t.Errorf("%q: %v", name, err)
		}
	}
	for _, c := range []struct {
		old, new int
		want     bool
	}{{0, 6, true}, {12, 6, true}, {6, 12, false}, {6, 0, false}, {0, 0, false}, {6, 6, false}} {
		if Shortens(c.old, c.new) != c.want {
			t.Errorf("%d to %d", c.old, c.new)
		}
	}
}

func TestAllowed(t *testing.T) {
	for role, want := range map[string][6]bool{
		// unassigned: read, handle, manage; assigned: the same
		"admin":  {true, true, true, true, true, true},
		"editor": {false, false, false, true, true, false},
		"viewer": {false, false, false, true, false, false},
		"":       {},
	} {
		for i, ok := range want {
			if Allowed(role, i >= 3, Action(i%3)) != ok {
				t.Errorf("%q, assigned %v, action %d", role, i >= 3, i%3)
			}
		}
	}
}

func TestSlugAndLink(t *testing.T) {
	for in, ok := range map[string]bool{"": true, "mitmachen": true, " Grund-Schutz ": true, "ab": false, "-ab": false, "ab-": false,
		"a b": false, "ä-b-c": false, "a/b": false, "..": false, strings.Repeat("a", 41): false, strings.Repeat("a", 26): false} {
		if _, err := Slug(in); (err == nil) != ok {
			t.Errorf("slug %q: %v", in, err)
		}
	}
	for in, ok := range map[string]bool{"": true, "https://example.org/impressum#x": true, "javascript:alert(1)": false,
		"data:text/html,x": false, "//example.org": false, "example.org": false, "https://u@example.org": false, "https://exa mple.org": false} {
		if _, err := Link(in); (err == nil) != ok {
			t.Errorf("link %q: %v", in, err)
		}
	}
}
