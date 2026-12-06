# ADR 0004: The form, its customisation and the first version

Status: accepted, 2026-12-04

## Context

The form should invite people to write and should fit into very different websites.

## Decision

### Flow

- Greeting and four intents: give feedback, share an idea, wish for something, ask a question.
- After a choice the intent tiles slim down, and a message field with a matching question, the roles
  and the send button unfold.
- The email field sits behind a button. Closing it clears the value.
- The focus does not jump into the message field by itself.

### Customisation per form, in the dashboard

- All texts, the intents with their questions, and the roles. Plain text only, no HTML.
- A form without roles does not show the question. "Prefer not to say" cannot be removed.
- A submission stores the intent and role labels as they were when it was sent.
- Languages: German and English. German ships with informal and formal address, informal by default.
- Logo as SVG, PNG or WebP, served by the quietform server with headers that forbid scripts.
- Accent colour: suggested from the logo, always editable. Host pages can also set it through CSS.
  Contrast is enforced.
- The animated border light is optional and off by default.
- No free form builder: no custom field types, required fields or conditions.

### First version

In: widget, server, spam protection, dashboard with website and form selection, roles, sign-in,
archive and delete, optional retention period, and an optional email notification over SMTP that
contains a link but no content of the submission.

Amended 2026-12-06: the first version notifies by webhook ([ADR 0021](../adr/0021-webhook.md)), not by
email. Email comes later, as another way on the same outbox.

Later: OIDC, reply by secret link without an email address (kept possible in the data model),
feedback per page section.

### Quality floor

Keyboard use, visible focus, sufficient contrast, large touch targets and reduced motion. The layout
follows the space the widget gets, not the screen. Newer browser features may only add polish:
sending must work without them.

## Checked and assumed

The design was tried as an HTML prototype in one desktop browser, light and dark. **Not tested:** real
phones, screen readers, keyboard use, other browsers. That it helps conversion is an assumption.

## Consequences

- Many settings per form need a clear settings page and good defaults.
- Renaming an intent or role splits it into two values when filtering.
