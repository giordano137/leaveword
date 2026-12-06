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
  always an active admin. Nobody disables or deletes their own account.
- A change of role ends the sessions of that account.
- Inviting, changing, enabling, resetting and deleting need a sign-in from the last 10 minutes.
  Disabling and signing someone out do not: they only protect.
- **OIDC**, when it comes, is configured in the environment, not in the dashboard: the client secret
  does not belong in the database, and a taken-over admin session must not be able to change the
  identity provider.
