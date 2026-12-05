-- Schema 8: invitations and password resets (ADR 0018).
CREATE TABLE links (
    token_hash BLOB PRIMARY KEY,
    purpose    TEXT NOT NULL CHECK (purpose IN ('invite', 'reset')),
    account_id TEXT REFERENCES accounts (id) ON DELETE CASCADE,
    email      TEXT NOT NULL,
    name       TEXT NOT NULL,
    role       TEXT NOT NULL,
    form_ids   TEXT NOT NULL,  -- JSON array
    created_by TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    expires_at INTEGER NOT NULL
) STRICT;
