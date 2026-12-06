-- Schema 11: events waiting to be sent to the webhook (ADR 0021).
-- A row says that something happened, never what a visitor wrote. AUTOINCREMENT,
-- because the webhook names a message by the ID and one is never used twice.
CREATE TABLE outbox (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    form_id    TEXT NOT NULL REFERENCES forms (id) ON DELETE CASCADE,
    kind       TEXT NOT NULL,
    created_at INTEGER NOT NULL
) STRICT;

CREATE INDEX outbox_by_form ON outbox (form_id, kind, id);
