-- Schema 6: the inbox (ADR 0016).
-- Message and email in lower case, because SQLite only folds A to Z. NULL: to be filled.
ALTER TABLE submissions ADD COLUMN search TEXT;
-- When it was marked as spam by hand, NULL: it arrived that way or is none.
ALTER TABLE submissions ADD COLUMN spam_at INTEGER;
ALTER TABLE submissions ADD COLUMN note_version INTEGER NOT NULL DEFAULT 0;

CREATE TABLE reads (
    account_id    TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    submission_id INTEGER NOT NULL REFERENCES submissions (id) ON DELETE CASCADE,
    PRIMARY KEY (account_id, submission_id)
) STRICT;

CREATE INDEX reads_by_submission ON reads (submission_id);
