# ADR 0003: Accounts and roles

Status: accepted, 2026-12-04. The roles and the rule about the last admin are replaced by
[ADR 0022](0022-owners-and-form-roles.md).

## Context

The dashboard is used by one person or a small team. There are no customers or tenants.

## Decision

| May | admin | editor | viewer |
|---|---|---|---|
| Read submissions | all | assigned forms | assigned forms |
| Set status, write notes, archive | yes | assigned forms | no |
| Delete submissions | yes | no | no |
| Manage websites and forms | yes | no | no |
| Manage accounts and permissions | yes | no | no |

- One website has one or more forms. Access is assigned per form, or for all forms of a website at once.
- The roles are fixed. The last admin cannot be removed or downgraded.
- The server checks permissions on every request, and tests cover them.
- **Sign-in:** password, plus a passkey or hardware key (WebAuthn) as the second factor. No TOTP.
  Several keys per account.
- The second factor is required for admins. `REQUIRE_ADMIN_2FA=false` turns that off, and the
  dashboard then shows a notice. It is recommended for editors and viewers.
- Recovery through one-time codes, and a server command as the last resort.
- **OIDC comes after the first version**, with a configurable button label. An account must exist
  before it can sign in through a provider. The data model allows accounts without a password.

## Alternatives

| Alternative | Why not |
|---|---|
| TOTP | Can be phished. WebAuthn is bound to the domain. |
| One role for everyone | No way to limit access to one form. |
| Custom roles, organisations, tenants | Far beyond a small team. |

## Consequences

- WebAuthn needs HTTPS (except on `localhost`). After a domain change, keys have to be registered again.
- The password hashing method and the WebAuthn library are not chosen yet.
