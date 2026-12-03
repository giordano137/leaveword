package submission

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

var opts = Options{Intents: []string{"feedback", "idea"}, Roles: []string{"implementation"}}

func valid() Submission {
	return Submission{Intent: "idea", Message: "Hello", Page: "https://example.org/docs/start"}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Submission)
		want   error
	}{
		{"minimal", func(*Submission) {}, nil},
		{"with role and email", func(s *Submission) { s.Role, s.Email = "implementation", "a@example.org" }, nil},
		{"longest message", func(s *Submission) { s.Message = strings.Repeat("ä", DefaultMaxMessage) }, nil},
		{"unknown intent", func(s *Submission) { s.Intent = "other" }, ErrIntent},
		{"blank message", func(s *Submission) { s.Message = " \n\t" }, ErrMessage},
		{"message too long", func(s *Submission) { s.Message = strings.Repeat("ä", DefaultMaxMessage+1) }, ErrMessage},
		{"message with NUL", func(s *Submission) { s.Message = "a\x00b" }, ErrMessage},
		{"message not UTF-8", func(s *Submission) { s.Message = "\xff" }, ErrMessage},
		{"unknown role", func(s *Submission) { s.Role = "admin" }, ErrRole},
		{"email with display name", func(s *Submission) { s.Email = "A <a@example.org>" }, ErrEmail},
		{"email with override character", func(s *Submission) { s.Email = "a\u202e@example.org" }, ErrEmail},
		{"email without domain", func(s *Submission) { s.Email = "a" }, ErrEmail},
		{"script address as page", func(s *Submission) { s.Page = "javascript:alert(1)" }, ErrPage},
		{"page without host", func(s *Submission) { s.Page = "/docs" }, ErrPage},
		{"page too long", func(s *Submission) { s.Page = "https://example.org/" + strings.Repeat("a", MaxPage) }, ErrPage},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid()
			tt.change(&in)
			if _, err := Validate(in, opts); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestValidateCleans(t *testing.T) {
	in := valid()
	in.Message = "  Hello \n"
	in.Page = "https://example.org/"
	got, err := Validate(in, opts)
	if err != nil {
		t.Fatal(err)
	}
	if got.Message != "Hello" {
		t.Errorf("message = %q", got.Message)
	}
}

func TestMessageHiddenCharacters(t *testing.T) {
	in := valid()
	in.Message = "a\r\nb\tc \x1b[2Jd\re\u202ef \U0001F469\u200d\U0001F4BB"
	got, err := Validate(in, opts)
	if err != nil {
		t.Fatal(err)
	}
	if want := "a\nb\tc [2Jdef \U0001F469\u200d\U0001F4BB"; got.Message != want {
		t.Errorf("message = %q, want %q", got.Message, want)
	}
}

func TestMessageLimit(t *testing.T) {
	for set, want := range map[int]int{0: DefaultMaxMessage, -1: DefaultMaxMessage, 20: 20, 1_000_000: CeilingMaxMessage} {
		o := opts
		o.MaxMessage = set
		in := valid()
		in.Message = strings.Repeat("a", want)
		if _, err := Validate(in, o); err != nil {
			t.Errorf("limit %d: %d characters refused: %v", set, want, err)
		}
		in.Message += "a"
		if _, err := Validate(in, o); !errors.Is(err, ErrMessage) {
			t.Errorf("limit %d: %d characters accepted", set, want+1)
		}
	}
}

// The widget has to show the same address as the server stores, so the cases
// live outside the server and are meant to be used by both.
func TestPageAddresses(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/page-addresses.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct{ In, Want string }
	if err := json.Unmarshal(raw, &cases); err != nil || len(cases) == 0 {
		t.Fatalf("%d cases, %v", len(cases), err)
	}
	for _, c := range cases {
		got, err := cleanPage(c.In)
		if err != nil || got != c.Want {
			t.Errorf("cleanPage(%q) = %q, %v, want %q", c.In, got, err, c.Want)
		}
	}
}
