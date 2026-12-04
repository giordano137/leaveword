package store

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"
)

func TestSecretIsStable(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "q.db")
	get := func(s *Store, name string) []byte {
		v, err := s.Secret(ctx, name)
		if err != nil || len(v) != 32 {
			t.Fatalf("%d bytes, %v", len(v), err)
		}
		return v
	}
	s := open(t, path)
	first := get(s, "a")
	s.Close()
	s = open(t, path)
	if !bytes.Equal(get(s, "a"), first) {
		t.Error("changed after reopening")
	}
	if bytes.Equal(get(s, "b"), first) {
		t.Error("two names share a key")
	}
}
