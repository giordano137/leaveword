# ADR 0020: Access and deletion

Status: accepted, 2026-12-06

## Context

Rules that protect data were recorded inside product decisions about the form page, the inbox and the
accounts ([0012](../decisions/0012-logo-and-form-page.md),
[0016](../decisions/0016-forms-and-inbox.md), [0018](../decisions/0018-managing-accounts.md)). They
are architecture and belong here. Nothing is decided anew.

## Decision

### Who may do what

- **One place decides** what an account may do with a form. A form someone has no access to is
  answered like one that does not exist. A test runs every route with every kind of caller, and fails
  for a route nobody decided about.
- A change of role ends the sessions of that account. There is always one owner, and nobody
  disables or deletes their own account. Who may act on whom is in [ADR 0022](0022-owners-and-form-roles.md).
- A sign-in from the last 10 minutes is needed to delete a form, to shorten its retention, to let
  another website use it, to change its imprint or privacy link, and to invite, change, enable, reset
  or delete accounts. Disabling and signing someone out do not need it: they only protect. Publishing a
  design does not need it either, it would interrupt the work on it again and again.
- An editor cannot delete, but can mark a message as spam, and spam is deleted after 30 days. Sorting
  out spam is the work of an editor, and there are 30 days to take it back.
- Changes that two people can make to the same thing are refused if they are stale.

### Links

- An invitation works once, for 7 days; the account exists only after it was used. A reset link works
  for 24 hours and changes only the password, a second factor is still asked for.
- The token stands behind `#`, which browsers do not send to servers. Only its hash is stored.

### The form page

- It is off unless switched on for a form. While on, the server itself (`PUBLIC_URL`) may use that
  form without being listed as a website, and only it gets what belongs to the page.

### Deleting

- Deleting always removes the text from the log of the database too. Every deletion goes through the
  same step.

### Sign-in through a provider

- OIDC, when it comes, is configured in the environment, not in the dashboard: the client secret does
  not belong in the database, and a taken-over admin session must not be able to change the identity
  provider.

## Consequences

A new route, a new way to delete and a new kind of link have to follow these rules.
