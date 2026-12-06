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
	// the role on the form: none, editor, viewer; read, handle, manage
	type row struct{ none, editor, viewer [3]bool }
	all, nothing := [3]bool{true, true, true}, [3]bool{}
	for role, want := range map[string]row{
		"owner":  {all, all, all},
		"admin":  {all, all, all},
		"member": {nothing, [3]bool{true, true, false}, [3]bool{true, false, false}},
		"":       {},
	} {
		for form, wants := range map[string][3]bool{"": want.none, "editor": want.editor, "viewer": want.viewer} {
			for action, ok := range wants {
				if Allowed(role, form, Action(action)) != ok {
					t.Errorf("role %q, on the form %q, action %d: want %v", role, form, action, ok)
				}
			}
		}
	}
	// A form role that does not exist gives nothing, also the one kept for later.
	for _, form := range []string{"manager", "owner", "nonsense"} {
		if Allowed("member", form, Read) {
			t.Errorf("a member with the form role %q may read", form)
		}
	}
}

func TestRanks(t *testing.T) {
	roles := []string{"owner", "admin", "member"}
	// who may act on whom: only on a lower rank, never on the own
	for i, actor := range roles {
		for j, target := range roles {
			if got, want := MayManage(actor, target), i < j; got != want {
				t.Errorf("%s manages %s: %v, want %v", actor, target, got, want)
			}
		}
	}
	// a role that does not exist neither acts nor is acted on
	for _, other := range []string{"", "root", "editor", "viewer"} {
		if MayManage(other, "member") || MayManage("owner", other) {
			t.Errorf("role %q takes part", other)
		}
	}
	// who may give which role: only below the own, and never owner
	for actor, want := range map[string][3]bool{"owner": {false, true, true}, "admin": {false, false, true}, "member": {}, "": {}} {
		for i, role := range roles {
			if MayGrant(actor, role) != want[i] {
				t.Errorf("%q gives %s: %v", actor, role, want[i])
			}
		}
		if MayGrant(actor, "") || MayGrant(actor, "root") {
			t.Errorf("%q gives a role that does not exist", actor)
		}
	}
	if !Staff("owner") || !Staff("admin") || Staff("member") || Staff("") {
		t.Error("staff are owners and admins")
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
