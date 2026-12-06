-- Schema 5: managing forms in the dashboard (ADR 0016, 0022).
ALTER TABLE forms ADD COLUMN version INTEGER NOT NULL DEFAULT 0;

CREATE TABLE form_access (
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    form_id    TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    -- 'manager' is kept for later, nothing hands it out yet.
    role       TEXT NOT NULL CHECK (role IN ('viewer', 'editor', 'manager')),
    PRIMARY KEY (account_id, form_id)
) STRICT;
