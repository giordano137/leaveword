-- Schema 2: what the dashboard needs, without accounts (ADR 0013).
ALTER TABLE forms ADD COLUMN design_published TEXT NOT NULL DEFAULT '';  -- JSON, empty means the defaults
ALTER TABLE forms ADD COLUMN design_draft TEXT NOT NULL DEFAULT '';      -- JSON, empty means no changes
ALTER TABLE forms ADD COLUMN retention_months INTEGER NOT NULL DEFAULT 0 CHECK (retention_months >= 0); -- 0 keeps

ALTER TABLE submissions ADD COLUMN done_at INTEGER;                      -- Unix time, NULL means open
ALTER TABLE submissions ADD COLUMN starred INTEGER NOT NULL DEFAULT 0 CHECK (starred IN (0, 1));
ALTER TABLE submissions ADD COLUMN note TEXT NOT NULL DEFAULT '';

-- Apart from the form, so that a logo is not loaded with every request.
CREATE TABLE logos (
    form_id TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    state   TEXT NOT NULL CHECK (state IN ('draft', 'published')),
    type    TEXT NOT NULL,
    hash    TEXT NOT NULL,  -- part of the address of the logo
    data    BLOB NOT NULL,
    PRIMARY KEY (form_id, state)
) STRICT;
