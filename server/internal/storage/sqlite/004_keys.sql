-- Schema 4: second factors and signing in with a key (ADR 0015).
CREATE TABLE keys (
    id         BLOB PRIMARY KEY,
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    data       BLOB NOT NULL,   -- public key and counters, as JSON
    created_at INTEGER NOT NULL,
    used_at    INTEGER          -- NULL means never used to sign in
) STRICT;

CREATE INDEX keys_by_account ON keys (account_id);

CREATE TABLE recovery_codes (
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    code_hash  BLOB NOT NULL,
    PRIMARY KEY (account_id, code_hash)
) STRICT;

ALTER TABLE sessions ADD COLUMN challenge BLOB;  -- NULL: nothing to answer

-- What a sign-in with a key alone asked for until it is answered. There is no session yet, so it
-- cannot sit with one. Only a hash of the value the browser holds is kept.
CREATE TABLE login_challenges (
    id_hash    BLOB PRIMARY KEY,
    data       BLOB NOT NULL,
    expires_at INTEGER NOT NULL
) STRICT;
