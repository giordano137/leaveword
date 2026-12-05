# ADR 0015: Passwords, security keys and sessions

Status: accepted, 2026-12-05

## Context

ADR 0003 decided on a password plus WebAuthn as second factor and left the password hashing method,
the WebAuthn library and the session storage open.

## Decision

- **Passwords:** Argon2id from `golang.org/x/crypto/argon2` with 19 MiB, 2 iterations and
  parallelism 1. The parameters are stored with every hash, so they can be raised. A 16 byte salt, no
  pepper. Only a few hashes are computed at the same time, and attempts are limited.
- **Length:** at least 12 characters, at least 15 for an account without a second factor. No rules
  about the kinds of characters.
- **WebAuthn:** `github.com/go-webauthn/webauthn`. Passkeys and security keys are the second factor,
  they do not replace the password.
- **Sessions:** our own. A random 32 byte value in a `__Host-` cookie (`HttpOnly`, `Secure`,
  `SameSite=Lax`), only its hash in the database. A session can be ended on the server.
- **CSRF:** `http.CrossOriginProtection` of the standard library.
- **Second factor:** as in ADR 0003. Admins need it unless the operator sets
  `REQUIRE_ADMIN_2FA=false`, then the dashboard shows a notice. Editors and viewers may skip it. The
  setup screen says what to do without a key.
- The table for keys is made so that signing in with a passkey alone could be offered per account
  later. That is not decided.

## Alternatives

| Alternative | Why not |
|---|---|
| Passkeys only | A security key only works where it can be plugged in or reached. Using a phone for another computer needs scanning and Bluetooth. Not everyone has a passkey. |
| Sign-in only through an OIDC provider | Whoever hosts quietform would need such a service first. |
| bcrypt | At most 72 bytes of password, weaker against graphics cards. |
| JWT as session | Hard to withdraw once issued. |
| A session library | What is needed is small. |

## Checked and not checked

Checked on 2026-12-05: `x/crypto` v0.60.0 and `go-webauthn/webauthn` v0.18.2, BSD-style licences.
The latter brings about ten further modules (MIT, BSD, Apache-2.0), is below version 1.0, and GitHub
lists no security advisory for it. `govulncheck` found nothing the code would call. The parameters
are the baseline of the OWASP Password Storage Cheat Sheet.

**Not checked:** the code of the WebAuthn library, whether it was ever audited, and how long a hash
takes on a small server.

## Consequences

- Every sign-in attempt costs 19 MiB for a moment.
- Updates of the WebAuthn library can change its interface.
