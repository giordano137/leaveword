# ADR 0007: Receiving submissions

Status: accepted, 2026-12-04

## Context

Spam should be held back without losing a real message and without recording who sent it.

## Decision

- **A filled trap field or a fill time under 3 seconds** marks a submission as suspected spam. It is
  stored, answered like any other and deleted after 30 days. At most 500 are kept per form.
- **Origin** must be on the list of the form. The page address must belong to that origin.
- **JSON only**, so that browsers send a preflight request first.
- **Proxies:** `X-Forwarded-For` is read from the right and only from `TRUSTED_PROXIES`. None are
  trusted by default.
- **Logs** contain no client address and nothing a sender wrote. The error log of `net/http` is
  discarded because it contains addresses.
- Control characters and bidirectional overrides are removed from messages.

This adds to ADR 0002.

## Alternatives

| Alternative | Why not |
|---|---|
| Drop what hits the trap | A password manager filling the field would lose a real message unnoticed. |
| Filter the `net/http` error log | Fragile, the wording is not a stable interface. |

## Checked and assumed

The fill time comes from the sender and can be forged. It only stops simple bots. Neither measure was
tested against real spam.

## Consequences

- Connection errors of the HTTP server are not visible in the logs.
- A flood of suspects can push later suspects out, including a real message among them.
