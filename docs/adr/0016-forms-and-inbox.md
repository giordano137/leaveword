# ADR 0016: Forms and inbox in the admin API

Status: accepted, 2026-12-05

## Decision

- **No archive.** Open and done are enough. This replaces "archive" in ADR 0003 and 0004.
- **The design has a draft** with texts, colour, roles and logo. Visitors see it only after publishing.
- **Built-in intents are stored as their ID** (ADR 0011), also if their label was changed. Older
  submissions then show the current label. This narrows the rule of ADR 0004.
- **Deleting a form and shortening its retention** need a sign-in from the last 10 minutes, and the
  dashboard says how many submissions are affected.
- **One place decides** what an account may do with a form. A form someone has no access to is
  answered like one that does not exist. A test runs every route with every role.
- **Stale changes are refused** where two people can edit the same thing.
- **Unread** is per account and starts with submissions that arrived after the account was created.
- Search ignores case for all letters, so the server keeps a lower-case column for it.
- Deleting always erases the text from the log of the database.

Not now: own intents, live updates, full-text search for very large amounts.
