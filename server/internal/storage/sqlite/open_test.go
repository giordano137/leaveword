package sqlite

import (
	"context"
	"path/filepath"
	"sync"
	"testing"
)

// A command can run while the server starts on a new database.
func TestConcurrentFirstOpen(t *testing.T) {
	for range 20 {
		path := filepath.Join(t.TempDir(), "q.db")
		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				s, err := Open(context.Background(), path)
				if err != nil {
					t.Error(err)
					return
				}
				s.Close()
			})
		}
		wg.Wait()
		if t.Failed() {
			return
		}
	}
}
