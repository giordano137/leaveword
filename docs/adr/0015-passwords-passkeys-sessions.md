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
  they are a second factor by default. A key replaces the password only for an account whose person turned
  that on (see below).
- **Sessions:** our own. A random 32 byte value in a `__Host-` cookie (`HttpOnly`, `Secure`,
  `SameSite=Lax`), only its hash in the database. A session can be ended on the server.
- **CSRF:** `http.CrossOriginProtection` of the standard library.
- **Second factor:** as in ADR 0003. Admins need it unless the operator sets
  `REQUIRE_ADMIN_2FA=false`, then the dashboard shows a notice. Editors and viewers may skip it. The
  setup screen says what to do without a key.

### Accounts and sessions

- The sign-in name is the email address. quietform sends nothing to it for now.
- A session ends after 7 days without use and at the latest after 30. The operator can change this
  with `SESSION_IDLE_DAYS` and `SESSION_MAX_DAYS` (at most 90), the dashboard cannot.
- A session after the password alone may only do the second step and ends after a few minutes. It may
  add a key only while the account has none. Every change of the step gives a new cookie.
- Everyone sees their sessions and can end one or all others. Admins can sign others out everywhere.
  Changing or resetting a password and disabling an account end the sessions.
- A session stores a rough device name such as "Safari, macOS" and when it was last used, no IP
  address (ADR 0002).
- Changing keys or password and inviting need a sign-in within the last 10 minutes.
- **Confirming again instead of signing in again.** When that time has passed, the person confirms in
  place and the request is repeated, so that nothing typed is lost. An account with a key confirms with
  the key and only with it: the password alone would be less than a sign-in asks for, and a stolen
  session could then get past the key. An account without a key confirms with the password, with the
  same limit on attempts. This only renews the time of the last sign-in of the session, it does not
  create a session. The server checks the time before it changes anything, so a refused request has
  changed nothing and can be repeated; a test holds that.
- **A key alone can sign in, if its person allows it.** The setting is per account, off by default, and
  turned on under My account, which needs a sign-in from the last 10 minutes. Turning it off needs
  nothing, it is the safer direction. It switches itself off when the last key goes. The reason: a key
  that was added as a second factor must not become the only factor without anyone saying so, and
  `REQUIRE_ADMIN_2FA` would lose its meaning, because a synced passkey is only as safe as the cloud
  account behind it. Whoever turns it on is told that. For an account that has not, a key is refused at
  the sign-in with the same `key_not_accepted` as any other failure, and stays the second step after
  the password. The dashboard offers it below the form, "Sign in with a passkey". The
  browser lists the passkeys it holds for the site and the person picks one, no email address or
  password is typed. The answer has to show that the person was there (touch, face or PIN): that is
  what makes a key alone as much as a password and a key together, so the session is a full one at
  once. Without that proof the answer is refused, and so is a disabled account, an unknown key, an
  answer for another site, a ceremony that has expired or was answered, and a counter that went
  backwards. All of it is the same answer, `key_not_accepted`, so nothing shows which part failed.
  There is no session yet while the question is open, so it is kept for five minutes under a hash
  of a random value the browser holds, and removed when answered. Asking for questions is limited
  per client, answering like attempts at a password. The password stays: for accounts without a
  passkey, for a security key that cannot hold a key of its own, and for when a key is lost. Keys
  are created as "discoverable if possible", so whether a given key can sign in alone depends on
  the key. Not checked: which security keys these are.
- The role is read from the account on every request, never kept in the session.
- Accounts can be disabled without deleting them. There is always an active admin.
- The first admin is created in one atomic step, so two setups cannot both succeed.
- Wrong attempts slow sign-in down, they do not lock the account: strangers could lock out an admin.
- A link to reset a password changes only the password, the second factor is still asked for.
- WebAuthn gets the random ID of the account, not the email address.

Not part of this, noted for later: a log of who did what.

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
- The counts per address live in a table of at most 100,000 entries. When it is full, a new address
  is not refused: the cheapest of a few entries is forgotten (the one with the fewest requests). Refusing
  would let someone with many addresses, easy to get with IPv6, lock out every new visitor and every
  admin on a new address. The price: with that many addresses an attacker can make the counts of others
  start again, so the limit per address no longer holds against him. The wait after wrong passwords
  per account, the daily limit of a form and the cost of that many addresses stay in place.
- Updates of the WebAuthn library can change its interface.
