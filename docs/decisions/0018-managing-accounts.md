# ADR 0018: Managing accounts

Status: accepted, 2026-12-06

## Decision

- **Invitations** are a link that the admin passes on. It works once and is valid for 7 days. The
  account exists only after the link was used. A new invitation for an address replaces the earlier one.
- **Reset links** are valid for 24 hours and change only the password; a second factor is still asked
  for. All sessions end.
- The token is part of the address after `#`, which browsers do not send to servers. Only its hash is
  stored.
- Accounts can be **disabled** (reversible) or **deleted** (with sessions, keys and access). There is
  always one owner, and nobody disables or deletes their own account; who may act on whom and how
  the owner hands over is in [ADR 0022](../adr/0022-owners-and-form-roles.md).
- A change of role ends the sessions of that account.
- A link does not outlive what it was made for. A change of role, disabling and
  `account reset-2fa` remove the links for that account and the links it made. A new password and
  removing the last key remove its reset links. The link of `account reset-password` survives
  `reset-2fa`, `make-owner` and removing the last key, so the order of those steps does not matter.
- Inviting, changing, enabling, resetting and deleting need a sign-in from the last 10 minutes.
  Disabling and signing someone out do not: they only protect.
- **OIDC**, when it comes, is configured in the environment, not in the dashboard: the client secret
  does not belong in the database, and a taken-over admin session must not be able to change the
  identity provider.
