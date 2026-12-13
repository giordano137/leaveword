package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/giordano137/leaveword/server/internal/storage"
)

func searchText(message, email string) string { return strings.ToLower(message + "\n" + email) }

// fillSearch completes rows from before the column existed.
func (s *Store) fillSearch(ctx context.Context) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	rows, err := tx.QueryContext(ctx, "SELECT id, message, email FROM submissions WHERE search IS NULL")
	if err != nil {
		return err
	}
	filled := map[int64]string{}
	for rows.Next() {
		var id int64
		var message, email string
		if err := rows.Scan(&id, &message, &email); err != nil {
			rows.Close()
			return err
		}
		filled[id] = searchText(message, email)
	}
	if err := errors.Join(rows.Err(), rows.Close()); err != nil || len(filled) == 0 {
		return err
	}
	for id, text := range filled {
		if _, err := tx.ExecContext(ctx, "UPDATE submissions SET search = ? WHERE id = ?", text, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ?1 is the account and ?2 the time since which something can be unread.
const itemColumns = `s.id, s.form_id, s.intent, s.message, s.role, s.email, s.page, s.created_at, s.suspect,
	s.done_at IS NOT NULL, s.starred, s.note, s.note_version,
	s.created_at >= ?2 AND NOT EXISTS (SELECT 1 FROM reads r WHERE r.account_id = ?1 AND r.submission_id = s.id)`

func scanItem(r row) (storage.Item, error) {
	var it storage.Item
	var created int64
	err := r.Scan(&it.ID, &it.FormID, &it.Intent, &it.Message, &it.Role, &it.Email, &it.Page, &created, &it.Suspect,
		&it.Done, &it.Starred, &it.Note, &it.NoteVersion, &it.Unread)
	if errors.Is(err, sql.ErrNoRows) {
		return storage.Item{}, storage.ErrNotFound
	}
	it.CreatedAt = unix(created)
	return it, err
}

var boxes = map[string]string{
	storage.BoxOpen:    "NOT s.suspect AND s.done_at IS NULL",
	storage.BoxDone:    "NOT s.suspect AND s.done_at IS NOT NULL",
	storage.BoxStarred: "NOT s.suspect AND s.starred",
	storage.BoxSpam:    "s.suspect",
}

// Query reads one page of the inbox.
func (s *Store) Query(ctx context.Context, formID string, r storage.Reader, f storage.Filter) ([]storage.Item, bool, error) {
	box, ok := boxes[f.Box]
	if !ok || f.Limit < 1 {
		return nil, false, errors.New("unknown box or no limit")
	}
	// Only fixed text is joined into the statement, values are parameters.
	// instr instead of LIKE, so that "%" and "_" mean themselves.
	rows, err := s.db.QueryContext(ctx, "SELECT "+itemColumns+` FROM submissions s
		WHERE s.form_id = ?3 AND `+box+`
		  AND (?4 = '' OR s.intent = ?4) AND (?5 = '' OR s.page = ?5)
		  AND (?6 = '' OR instr(s.search, ?6) > 0) AND (?7 = 0 OR s.id < ?7)
		ORDER BY s.id DESC LIMIT ?8`,
		r.AccountID, r.Since.Unix(), formID, f.Intent, f.Page, strings.ToLower(f.Search), f.After, f.Limit+1)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var out []storage.Item
	for rows.Next() {
		it, err := scanItem(rows)
		if err != nil {
			return nil, false, err
		}
		out = append(out, it)
	}
	more := len(out) > f.Limit
	return out[:min(len(out), f.Limit)], more, rows.Err()
}

// Pages lists where submissions of a form came from.
func (s *Store) Pages(ctx context.Context, formID string) ([]string, error) {
	rows, err := s.db.QueryContext(ctx,
		"SELECT DISTINCT page FROM submissions WHERE form_id = ? AND NOT suspect ORDER BY page LIMIT 500", formID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var page string
		if err := rows.Scan(&page); err != nil {
			return nil, err
		}
		out = append(out, page)
	}
	return out, rows.Err()
}

// Unread counts per form.
func (s *Store) Unread(ctx context.Context, r storage.Reader) (map[string]int, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT s.form_id, COUNT(*) FROM submissions s
		 WHERE NOT s.suspect AND s.done_at IS NULL AND s.created_at >= ?2
		   AND NOT EXISTS (SELECT 1 FROM reads r WHERE r.account_id = ?1 AND r.submission_id = s.id)
		 GROUP BY s.form_id`, r.AccountID, r.Since.Unix())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			return nil, err
		}
		out[id] = n
	}
	return out, rows.Err()
}

func (s *Store) item(ctx context.Context, q interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}, formID string, id int64, r storage.Reader) (storage.Item, error) {
	return scanItem(q.QueryRowContext(ctx, "SELECT "+itemColumns+" FROM submissions s WHERE s.form_id = ?3 AND s.id = ?4",
		r.AccountID, r.Since.Unix(), formID, id))
}

// Change alters one submission.
func (s *Store) Change(ctx context.Context, formID string, id int64, r storage.Reader, c storage.Change, now time.Time) (storage.Item, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return storage.Item{}, err
	}
	defer tx.Rollback()

	set := func(columns string, values ...any) error {
		res, err := tx.ExecContext(ctx, "UPDATE submissions SET "+columns+" WHERE form_id = ? AND id = ?",
			append(values, formID, id)...)
		if err != nil {
			return err
		}
		return changed(res, storage.ErrNotFound)
	}
	// The note first: it is the part that can be refused.
	if c.Note != nil {
		res, err := tx.ExecContext(ctx,
			"UPDATE submissions SET note = ?, note_version = note_version + 1 WHERE form_id = ? AND id = ? AND note_version = ?",
			*c.Note, formID, id, c.NoteVersion)
		if err != nil {
			return storage.Item{}, err
		}
		if err := changed(res, storage.ErrChanged); err != nil {
			if _, missing := s.item(ctx, tx, formID, id, r); missing != nil {
				return storage.Item{}, missing
			}
			return storage.Item{}, err
		}
	}
	var errs []error
	if c.Done != nil && *c.Done {
		errs = append(errs, set("done_at = COALESCE(done_at, ?)", now.Unix()))
	} else if c.Done != nil {
		errs = append(errs, set("done_at = NULL"))
	}
	if c.Starred != nil {
		errs = append(errs, set("starred = ?", *c.Starred))
	}
	if c.Spam != nil && *c.Spam {
		errs = append(errs, set("spam_at = CASE WHEN suspect THEN spam_at ELSE ? END, suspect = 1", now.Unix()))
	} else if c.Spam != nil {
		errs = append(errs, set("suspect = 0, spam_at = NULL"))
	}
	if err := errors.Join(errs...); err != nil {
		return storage.Item{}, err
	}
	it, err := s.item(ctx, tx, formID, id, r)
	if err != nil {
		return storage.Item{}, err
	}
	return it, tx.Commit()
}

// MarkRead notes that an account opened a submission.
func (s *Store) MarkRead(ctx context.Context, formID string, id int64, accountID string) error {
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO reads (account_id, submission_id) SELECT ?, id FROM submissions WHERE form_id = ? AND id = ?
		 ON CONFLICT DO UPDATE SET submission_id = submission_id`, accountID, formID, id)
	if err != nil {
		return err
	}
	return changed(res, storage.ErrNotFound)
}

// ClearEmail removes the address of one submission and erases it. The search
// column holds a copy of it, so that is rewritten from the message alone.
func (s *Store) ClearEmail(ctx context.Context, formID string, id int64) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var message string
	if err := tx.QueryRowContext(ctx, "SELECT message FROM submissions WHERE form_id = ? AND id = ?", formID, id).Scan(&message); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return storage.ErrNotFound
		}
		return err
	}
	if _, err := tx.ExecContext(ctx, "UPDATE submissions SET email = '', search = ? WHERE form_id = ? AND id = ?",
		searchText(message, ""), formID, id); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.erase(ctx)
}

// DeleteSubmission removes one submission and erases its text.
func (s *Store) DeleteSubmission(ctx context.Context, formID string, id int64) error {
	res, err := s.db.ExecContext(ctx, "DELETE FROM submissions WHERE form_id = ? AND id = ?", formID, id)
	if err != nil {
		return err
	}
	if err := changed(res, storage.ErrNotFound); err != nil {
		return err
	}
	return s.erase(ctx)
}
