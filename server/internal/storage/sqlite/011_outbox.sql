-- Schema 11: events waiting to be sent to the webhook (ADR 0021).
-- A row says that something happened, never what a visitor wrote.
CREATE TABLE outbox (
    id         INTEGER PRIMARY KEY,
    form_id    TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX outbox_by_form ON outbox (form_id, kind, id);
