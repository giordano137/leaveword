# ADR 0002: Privacy and spam protection

Status: accepted, 2026-12-04

## Context

People should be able to write without an account, a name or a phone number. The form still has to
resist spam.

## Decision

- **No IP address is stored**, and there is no setting to turn storage on.
- **Rate limit in memory only**, per client address and configurable through `RATE_LIMIT_MAX` and
  `RATE_LIMIT_WINDOW`. Starting value: 20 per hour. IPv6 addresses are counted per /64.
- Forwarded client addresses are trusted only from a configured reverse proxy.
- A hidden honeypot field and a minimum fill time. Proof of work is an option for later.
- Each website has a public ID and a list of allowed origins. This stops foreign embeds in browsers,
  not scripts that forge the origin.
- **Email and role are optional.**
- **"What is sent"** lists everything the widget transmits. It is shown by default and can be turned
  off per form. Its entries cannot be hidden individually. A test keeps it complete.
- The product says "without a name", not "anonymous": text and role can identify a person.
- No analytics and no tracking, also not to measure conversion.
- Documentation sentence: "leaveword does not store IP addresses. Other components of your setup,
  such as a reverse proxy, may log them."
  Made more exact on 2026-12-11, the decision stays: "not stored" means not written to the database or
  the log. The rate limit holds addresses in memory for one window, and the widget and the guide say so.

## Alternatives

| Alternative | Why not |
|---|---|
| Stored hash of the address | Pseudonymous data that has to be explained and expired. |
| Stored address with a retention period | Collects the most for little gain. |
| Third-party captcha | Sends visitor data to another service. |

## Assumed, not tested

The starting limit and the effect of honeypot and fill time against real spam. No compliance with any
law is claimed.

## Consequences

- A restart clears the rate limit.
- People behind one shared address share one limit.
- Abuse cannot be traced afterwards.
