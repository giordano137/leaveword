-- Schema 5: managing forms in the dashboard (ADR 0016).
ALTER TABLE forms ADD COLUMN version INTEGER NOT NULL DEFAULT 0;

CREATE TABLE form_access (
    account_id TEXT NOT NULL REFERENCES accounts (id) ON DELETE CASCADE,
    form_id    TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    PRIMARY KEY (account_id, form_id)
) STRICT;
