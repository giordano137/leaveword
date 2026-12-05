package main

import (
	"bytes"
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/giordano137/quietform/server/internal/storage/sqlite"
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
