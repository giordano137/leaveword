-- Schema 3: accounts and their sessions (ADR 0003, 0015).
CREATE TABLE accounts (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    password_hash TEXT NOT NULL,   -- empty: no password, for a later OIDC
    role          TEXT NOT NULL CHECK (role IN ('admin', 'editor', 'viewer')),
    language      TEXT NOT NULL DEFAULT '',
    theme         TEXT NOT NULL DEFAULT '' CHECK (theme IN ('', 'light', 'dark')),
    created_at    INTEGER NOT NULL,
    disabled_at   INTEGER          -- NULL means active
) STRICT;

CREATE TABLE sessions (
    token_hash   BLOB PRIMARY KEY,
    account_id   TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    stage        TEXT NOT NULL CHECK (stage IN ('password', 'full')),
    device       TEXT NOT NULL,
    created_at   INTEGER NOT NULL,
    last_seen_at INTEGER NOT NULL,
    verified_at  INTEGER NOT NULL,
    expires_at   INTEGER NOT NULL
) STRICT;

CREATE INDEX sessions_by_account ON sessions (account_id);
