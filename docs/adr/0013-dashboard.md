# ADR 0013: A replaceable dashboard

Status: accepted, 2026-12-05. Accounts and roles follow [ADR 0022](0022-owners-and-form-roles.md), sign-in
[ADR 0015](0015-passwords-passkeys-sessions.md).

## Context

The dashboard manages what was sent through forms. It is not a project management tool, but it
should be easy to connect one later. The demands on design and security are high.

## Decision

### Scope

- Start with the forms. Each form has an inbox, an overview and settings.
- A submission is **open** or **done**. Suspected spam is kept apart. Read and unread are kept per account. It can carry
  a note, be copied (without the email address) and be deleted.
- It can be highlighted, a single mark the whole team sees. There are no tags.
- Not part of it: boards, assignees, priorities, due dates, roadmaps, voting.

### No level above forms

This replaces "website" in ADR 0003: there are only forms, each with its allowed origins, and access
is given per form. A grouping may be added later.

### Separation

- The dashboard lives in `dashboard/` and consists of static files.
- It reaches data only through a documented API under `/api/admin/v1/`, separate from the API of the
  widget. It has no private way to the data.
- Permissions and rules are enforced in the server, in a core that does not depend on HTTP.
- The server embeds the dashboard. A setting can serve another directory instead or turn it off.
  A replacement is served from the same origin.
- From the first release the compatibility rules of ADR 0008 apply to this API too.

### Prepared for connections

Submissions have a lasting ID and a link. Changes happen in one place in the core, where events for
webhooks can be added. Nothing else is built for this now.

### Technology and design

Svelte with Vite, without SvelteKit. Colours are defined in OKLCH. The dashboard has a light and a dark
appearance. It follows the system and can be chosen per account.

### First account and further accounts

- While there is no owner, the setup page asks for a token. It is `SETUP_TOKEN` if set (at least 32
  characters, otherwise the server does not start). Without it the server creates one and writes it to
  its log. A set token is never written to the log.
- Once the owner exists, setup is closed and the token has no effect. The log then suggests removing
  the variable, because an empty database would accept it again. Attempts are limited.
- Further accounts are invited with a link that the owner or an admin passes on. It works once and
  expires. Sign-in is a password plus a passkey or security key, or a passkey alone (ADR 0015).

### Access requests through OIDC

OIDC itself still comes after the first version. This extends ADR 0003, which requires an existing
account: the operator may allow unknown people to ask for access. It is off by default.

- A pending account sees nothing until an admin gives it a role and forms.
- Accounts are recognised by issuer and subject of the provider, not by email address.
- Requests expire and their number is limited.

Roles from groups of the provider may follow later. The data model must not prevent it.

### Languages

- No text is written into components. Each language is one file of keys, as in the widget.
- German and English are shipped. English is the fallback. A test compares the keys.
- Dates, numbers and plurals are formatted with the `Intl` functions of the browser.
- The language follows the browser and can be chosen per account.

### Security requirements

- Sign-in exists before any endpoint returns submissions.
- Session in a cookie with `HttpOnly`, `Secure` and `SameSite`. No token readable by scripts.
- Protection against cross-site request forgery for every change.
- A strict Content Security Policy: own origin only, no inline script, no `eval`, no framing.
- Everything a sender wrote is shown as text. `{@html}` is not used. The dashboard may format a light
  subset of Markdown (headings, lists, bold, italic, code) with its own parser. No links, images or
  HTML.
- No requests to third parties: no CDN, external fonts or analytics.
- Every endpoint has tests for who may not use it.
- Dependencies are few, pinned and checked for licence and known vulnerabilities.

## Alternatives

| Alternative | Why not |
|---|---|
| Fumadocs | Made for documentation sites. |
| Vue | Equally suitable. Svelte was preferred for little code and a small output. |
| React | More than this scope needs. |
| No framework | Sign-in, lists and settings become hard to keep clear. |
| Server-rendered pages | Would not give a replaceable dashboard on a public contract. |
| A plugin interface | The API is enough. |

## Consequences

- A second API to document and test.
- Whoever replaces the dashboard has to trust it like the server itself.
- The build needs Node for the dashboard as it does for the widget.

## Settled since

- There is no archive, open and done are enough ([decision 0016](../decisions/0016-forms-and-inbox.md)).
- Password hashing, the WebAuthn library and the sessions are in [ADR 0015](0015-passwords-passkeys-sessions.md).
- The Content Security Policy works with the dashboard as built. A chosen logo is shown before it is
  uploaded, which is why `img-src` allows `data:`.
