# ADR 0021: Webhook

Status: accepted, 2026-12-06

## Context

Whoever runs a form wants to hear of new messages without looking at the dashboard. E-mail needs an
outgoing mail server and the DNS entries that make mail arrive (SPF, DKIM, DMARC). Many operators have
a tool such as n8n or ntfy anyway. A webhook is also the way later connections, for example to project
management, can be made.

## Decision

- **One way to notify: a webhook.** leaveword sends a `POST` with JSON to an address. Other ways, such
  as e-mail, can be added later on the same outbox.
- **Two formats: signed JSON, and plain text for ntfy.** ntfy is common among people who host their
  own services, free software, and cannot verify a signature. Requiring a workflow tool in between
  would make a tool with a restrictive licence a prerequisite. Other formats are not added until
  someone needs them: JSON covers what can read it. The ntfy format carries no signature, so
  `WEBHOOK_SECRET` is refused with it, and `WEBHOOK_TOKEN` (sent as `Authorization: Bearer`) is
  refused with JSON, so that no setting suggests a protection that is not there.
- **It says that there is news, never what it is.** The message names the form, a count and a link to
  the dashboard. Message text would end up in the logs and mailboxes of other systems, outlive its
  retention, and leave the access rules of the dashboard behind.
- **Only the operator sets it, in the environment (`WEBHOOK_URL`, `WEBHOOK_SECRET`).** The server calls
  this address. A setting in the dashboard would let any admin account make the server call addresses
  of their choice (server-side request forgery), including ones in the internal network. Addresses in
  the internal network are not blocked, because receivers such as n8n usually are there.
- **Signed as in Standard Webhooks 1.0** (shared secret, HMAC-SHA256, headers `webhook-id`,
  `webhook-timestamp`, `webhook-signature`; Apache 2.0). Receivers and libraries exist, and we did not
  invent a scheme. Done with the standard library, no dependency.
- **An outbox in the database.** The event is written in the same transaction as the message, so
  neither exists without the other. A loop sends what is pending every 30 seconds, one message per
  form (batching), and removes it after a 2xx answer. A failing receiver costs one try per form, not
  one per message. It tries again for about three hours, then gives up. Events older than three days
  are deleted either way, so that an unreachable receiver, or none at all, does not fill the file. Delivery is at least once.
- **Suspected spam sends nothing**, so a flood of it cannot flood the receiver.
- **The call is limited:** 10 seconds, no redirects (a signed message must not travel on), the answer
  is not read beyond 64 KB, and errors and logs do not contain the address, which may hold a secret.

## Consequences

- The outbox survives a restart, the pause between tries does not: after a restart it tries at once.
- A chat service or another receiver with a format of its own needs a step in between.
- The outbox adds a table (schema 11) and a step to every deletion of a form (it goes with it).
