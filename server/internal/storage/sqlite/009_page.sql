-- Schema 9: the form page, off unless switched on (ADR 0012).
ALTER TABLE forms ADD COLUMN page_enabled INTEGER NOT NULL DEFAULT 0 CHECK (page_enabled IN (0, 1));
