package sqlite

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/giordano137/leaveword/server/internal/submission"
)

// Deleted text must not stay readable in the database files.
func TestPurgedDataLeavesTheFiles(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "q.db")
	s := open(t, path)
	if err := s.CreateForm(ctx, form); err != nil {
		t.Fatal(err)
	}
	const marker = "marker-7f3a9c-to-be-erased"
	old := time.Unix(1000, 0)
	if err := s.Add(ctx, form.ID, submission.Submission{Message: marker}, old, true, 0); err != nil {
		t.Fatal(err)
	}
	contains := func() (found []string) {
		for _, name := range []string{path, path + "-wal"} {
			b, err := os.ReadFile(name)
			if err != nil && !os.IsNotExist(err) {
				t.Fatal(err)
			}
			if bytes.Contains(b, []byte(marker)) {
				found = append(found, filepath.Base(name))
			}
		}
		return found
	}
	if len(contains()) == 0 {
		t.Fatal("marker not found before deleting, the test proves nothing")
	}
	if err := s.PurgeSuspects(ctx, old.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if found := contains(); len(found) > 0 {
		t.Errorf("deleted text is still in %v", found)
	}
}
