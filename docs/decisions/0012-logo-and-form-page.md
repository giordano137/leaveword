# ADR 0012: No logo in the widget, a form page with logo

Status: accepted, 2026-12-04, changed 2026-12-05

## Context

An embedded form sits on a website that already shows who it belongs to. A logo repeats that and
makes the form taller. A form reached through a link has no such surroundings.

## Decision

- **The embedded widget shows a logo only if the form asks for it**, off by default. (Changed on
  2026-12-05; before, it never showed one.)
- Part of the first version, together with the dashboard: **a form page served by quietform**
  (planned: `/f/{id}`) with the widget, a title and a logo. It is switched on per form and off by
  default.
- The logo (SVG, PNG, WebP, served with headers that forbid scripts) and the accent colour suggested
  from it, both from ADR 0004, apply to that page.

## Alternatives

| Alternative | Why not |
|---|---|
| Logo always in the widget | Duplicates the logo of the website. |
| No form page | No way to link to a form from an email or a README, or to use it where scripts cannot be added. |

## Consequences

- The intermediate step needs no upload and no image handling.
- Decided on 2026-12-06: while the page is on, the server itself (`PUBLIC_URL`) may use the form
  without being listed as a website, and only it gets the page texts and, unasked, the logo. The page
  address of a submission is the address of the page. Without `PUBLIC_URL` there is no page.
- The page is the widget in a page mode, in two columns or centred, with an optional introduction of
  its own and three assurances. Its title is the greeting, search engines are asked not to list it.
