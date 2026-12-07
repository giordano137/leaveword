-- Schema 3: accounts and their sessions (ADR 0015, 0022).
CREATE TABLE accounts (
    id            TEXT PRIMARY KEY,
    email         TEXT NOT NULL UNIQUE,
    name          TEXT NOT NULL,
    password_hash TEXT NOT NULL,   -- empty: no password, for a later OIDC
    role          TEXT NOT NULL CHECK (role IN ('owner', 'admin', 'member')),
    language      TEXT NOT NULL DEFAULT '',
    theme         TEXT NOT NULL DEFAULT '' CHECK (theme IN ('', 'light', 'dark')),
    -- 1: a key may sign in without the password. Off unless the person turns it on.
    passkey_login INTEGER NOT NULL DEFAULT 0 CHECK (passkey_login IN (0, 1)),
    created_at    INTEGER NOT NULL,
    disabled_at   INTEGER          -- NULL means active
) STRICT;

-- At most one owner.
CREATE UNIQUE INDEX one_owner ON accounts (role) WHERE role = 'owner';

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
