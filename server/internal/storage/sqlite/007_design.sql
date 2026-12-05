-- Schema 7: so that two people cannot overwrite each other's draft.
ALTER TABLE forms ADD COLUMN design_version INTEGER NOT NULL DEFAULT 0;
