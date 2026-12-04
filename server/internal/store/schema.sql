CREATE TABLE forms (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    origins     TEXT NOT NULL,   -- JSON array of allowed origins
    intents     TEXT NOT NULL,   -- JSON array of labels
    roles       TEXT NOT NULL,   -- JSON array of labels
    max_message INTEGER NOT NULL -- characters, 0 means the default
) STRICT;

-- No column for a client address, see ADR 0002.
-- Intent and role are stored as text, as they were named when sent (ADR 0004).
CREATE TABLE submissions (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    form_id    TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    intent     TEXT NOT NULL,
    message    TEXT NOT NULL,
    role       TEXT NOT NULL,
    email      TEXT NOT NULL,
    page       TEXT NOT NULL,
    created_at INTEGER NOT NULL, -- Unix time in seconds
    suspect    INTEGER NOT NULL  -- 1 if it looks like spam (ADR 0007)
) STRICT;

CREATE INDEX submissions_by_form ON submissions (form_id, id);

CREATE TABLE secrets (
    name  TEXT PRIMARY KEY,
    value BLOB NOT NULL
) STRICT;
