package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/auth"
	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
)

func TestFormAddWithRoles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "q.db")
	env := func(name string) string {
		if name == "DATABASE_PATH" {
			return path
		}
		return ""
	}
	out := &bytes.Buffer{}
	args := []string{"form", "add", "-name", "Docs", "-origin", "https://Example.org:443/", "-role", "ISB", "-role", "C-Level"}
	if err := run(ctx, args, env, out); err != nil {
		t.Fatal(err)
	}
	s, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	form, err := s.Form(ctx, strings.TrimSpace(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(form.Options.Roles, []string{"ISB", "C-Level"}) || !slices.Equal(form.Origins, []string{"https://example.org"}) {
		t.Errorf("%+v", form)
	}
	if err := run(ctx, append(args, "-role", "ISB"), env, out); err == nil {
		t.Error("accepted a repeated role")
	}
}

func TestResetPasswordPrintsALink(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "q.db")
	s, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.CreateFirstOwner(ctx, storage.Account{ID: "ada", Email: "ada@example.org", Name: "Ada", PasswordHash: "old"}); err != nil {
		t.Fatal(err)
	}
	env := func(name string) string {
		return map[string]string{"DATABASE_PATH": path, "PUBLIC_URL": "https://q.example.org/"}[name]
	}
	out := &bytes.Buffer{}
	if err := run(ctx, []string{"account", "reset-password", "nobody@example.org"}, env, out); err == nil {
		t.Error("made a link for nobody")
	}
	if err := run(ctx, []string{"account", "reset-password", " Ada@Example.org "}, env, out); err != nil {
		t.Fatal(err)
	}
	_, token, found := strings.Cut(strings.TrimSpace(out.String()), "https://q.example.org/#invite/")
	if !found || len(token) < 32 {
		t.Fatalf("output = %q", out)
	}
	// The link works once and changes the password.
	if err := s.AcceptReset(ctx, auth.TokenHash(token), "new", time.Now()); err != nil {
		t.Fatal(err)
	}
	if a, err := s.Account(ctx, "ada"); err != nil || a.PasswordHash != "new" {
		t.Errorf("account = %+v, %v", a, err)
	}
}

func TestMakeOwner(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "q.db")
	s, err := sqlite.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, a := range []storage.Account{
		{ID: "ada", Email: "ada@example.org", Name: "Ada", PasswordHash: "h", Role: storage.RoleOwner},
		{ID: "ben", Email: "ben@example.org", Name: "Ben", PasswordHash: "h", Role: storage.RoleMember},
	} {
		if err := s.CreateAccount(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	env := func(name string) string { return map[string]string{"DATABASE_PATH": path}[name] }
	out := &bytes.Buffer{}
	if err := run(ctx, []string{"account", "make-owner", "nobody@example.org"}, env, out); err == nil {
		t.Error("named a nobody owner")
	}
	if err := run(ctx, []string{"account", "make-owner", " Ben@Example.org "}, env, out); err != nil {
		t.Fatal(err)
	}
	for id, role := range map[string]string{"ada": storage.RoleAdmin, "ben": storage.RoleOwner} {
		if a, err := s.Account(ctx, id); err != nil || a.Role != role {
			t.Errorf("%s = %+v, %v, want %s", id, a, err, role)
		}
	}
	if !strings.Contains(out.String(), "ben@example.org is the owner now") {
		t.Errorf("output = %q", out)
	}
}

func TestVersion(t *testing.T) {
	// It needs no database: the path leads nowhere.
	env := func(name string) string { return map[string]string{"DATABASE_PATH": "/nonexistent/dir/q.db"}[name] }
	out := &bytes.Buffer{}
	if err := run(context.Background(), []string{"version"}, env, out); err != nil {
		t.Fatal(err)
	}
	if out.String() != "leaveword dev\n" {
		t.Errorf("output = %q", out)
	}
	old := version
	defer func() { version = old }()
	version = "0.1.0"
	out.Reset()
	if err := run(context.Background(), []string{"version"}, env, out); err != nil || out.String() != "leaveword 0.1.0\n" {
		t.Errorf("output = %q, %v", out, err)
	}
	if err := run(context.Background(), []string{"version", "extra"}, env, out); err == nil {
		t.Error("accepted more words")
	}
}

// A licence asks that its text goes with every copy of the program. So every Go module that is built in has a
// section in THIRD_PARTY_NOTICES.md, which scripts/third-party-notices.sh writes.
func TestThirdPartyNoticesNameEveryModule(t *testing.T) {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		t.Skip("no build information in this binary")
	}
	file, err := os.ReadFile("../../../THIRD_PARTY_NOTICES.md")
	if err != nil {
		t.Fatal(err)
	}
	if len(info.Deps) == 0 {
		t.Fatal("no modules found, so nothing was checked")
	}
	for _, dep := range info.Deps {
		if !strings.Contains(string(file), "\n### "+dep.Path+" ") {
			t.Errorf("%s is built in and not in THIRD_PARTY_NOTICES.md: read its licence, add it to scripts/third-party-notices.sh and run the script", dep.Path)
		}
	}
}
