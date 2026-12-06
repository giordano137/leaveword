-- Schema 10: a chosen address of the form page and its legal links.
ALTER TABLE forms ADD COLUMN slug TEXT NOT NULL DEFAULT '';
ALTER TABLE forms ADD COLUMN imprint_url TEXT NOT NULL DEFAULT '';
ALTER TABLE forms ADD COLUMN privacy_url TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX forms_by_slug ON forms (slug) WHERE slug != '';
