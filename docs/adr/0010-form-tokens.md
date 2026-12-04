# ADR 0010: Form tokens

Status: accepted, 2026-12-04

## Context

A fill time reported by the sender (ADR 0007) can simply be made up.

## Decision

- The form settings carry a time stamp signed with HMAC-SHA-256, bound to the form. The server
  measures the fill time from it. It replaces `elapsedMs`.
- A missing or invalid token, or one younger than 3 seconds, marks the submission as suspected spam.
- A token older than 7 days is refused with `token_expired`, so that nothing is lost silently.
- The key is random, used for this only and stored in the database.
- The current API contract is kept in `docs/api.md` instead of in decision records.

## Alternatives

| Alternative | Why not |
|---|---|
| Key in memory only | A restart would invalidate open forms. Either real messages become suspects or forged tokens pass. |
| One-time tokens | Needs state per visitor. |

## Consequences

- Whoever has the key, for example from a backup, can forge tokens and pass the time check.
- A token can be used more than once until it expires. The rate limit still applies.
- A patient bot passes. This stops simple ones.
