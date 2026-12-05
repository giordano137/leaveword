# ADR 0014: Storage boundary

Status: accepted, 2026-12-05

## Context

ADR 0001 chose SQLite and keeps database access behind one boundary. A later change to PostgreSQL
should stay possible. The dashboard will make the storage code grow a lot, so the boundary is drawn
before that.

## Decision

- `internal/storage` holds the types and the `Store` interface. It knows no database.
- `internal/storage/sqlite` is the one implementation.
- `internal/storage/storagetest` checks the behaviour the interface promises. Every implementation
  runs it. What only one database does (file permissions, migrations, erasing from the log) is
  tested in its package.
- No second backend and no setting to choose one.

This does not change ADR 0001: SQLite, one instance.

## What a PostgreSQL backend would still need

- Its own package, schema and migrations, and a setting to select it.
- An answer for deleting. SQLite overwrites deleted content and truncates its log; PostgreSQL has no
  direct equivalent, so the promise to operators has to be worded again.
- A way to move existing data.
- Tests against a real server in CI.
- Several instances need more than that: the rate limit is held in memory.

## Consequences

- New storage functions go into the interface and get a check in `storagetest`.
- Whether the interface really fits a second database is only known once one is built.
