package sqlite_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/giordano137/leaveword/server/internal/storage"
	"github.com/giordano137/leaveword/server/internal/storage/sqlite"
	"github.com/giordano137/leaveword/server/internal/storage/storagetest"
)

func TestContract(t *testing.T) {
	storagetest.Run(t, func(t *testing.T) func() storage.Store {
		// The name checks that the path is not read as a list of options.
		path := filepath.Join(t.TempDir(), "odd ?#name.db")
		return func() storage.Store {
			s, err := sqlite.Open(context.Background(), path)
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
	})
}
