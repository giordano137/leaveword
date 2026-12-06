package sqlite

import (
	"context"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

// Pending groups the events not yet sent by form and kind.
func (s *Store) Pending(ctx context.Context) ([]storage.Batch, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT o.form_id, f.name, o.kind, COUNT(*), MAX(o.id), MAX(o.created_at)
		 FROM outbox o JOIN forms f ON f.id = o.form_id
		 GROUP BY o.form_id, o.kind ORDER BY MIN(o.id)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []storage.Batch
	for rows.Next() {
		var b storage.Batch
		var at int64
		if err := rows.Scan(&b.FormID, &b.FormName, &b.Kind, &b.Count, &b.LastID, &at); err != nil {
			return nil, err
		}
		b.LastAt = time.Unix(at, 0).UTC()
		out = append(out, b)
	}
	return out, rows.Err()
}

// Sent removes the events of a batch.
func (s *Store) Sent(ctx context.Context, b storage.Batch) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM outbox WHERE form_id = ? AND kind = ? AND id <= ?", b.FormID, b.Kind, b.LastID)
	return err
}

// PurgeOutbox removes events created before the given time.
func (s *Store) PurgeOutbox(ctx context.Context, before time.Time) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM outbox WHERE created_at < ?", before.Unix())
	return err
}
