# ADR 0009: Feedback per section, and the order of work

Status: accepted, 2026-12-04

## Context

On documentation pages it matters which section a message is about. A usable form is also needed
early, to learn from real use before the larger parts are built.

## Decision

### Section feedback

- **First:** the form offers an optional choice of the section. The widget reads the first two heading
  levels of the page that have an anchor, and adds the chosen one to the page address. An anchor
  already in the address is preselected. Without such headings the choice is not shown. Anchors the
  server would drop are not offered.
- **Later, optional:** a button at each heading that opens the form with that section preselected.
  Requirement: a website switches it on without code of its own, for example by one attribute on
  `<quiet-form>`.
- No marking of free text.

No change to the API or the database. This moves one item of ADR 0004 from "later" to the first version.

### Order of work

1. Intermediate step: form settings endpoint, widget and container image. Forms are managed and
   submissions read with the commands on the server. There is no web view without sign-in.
2. Then sign-in, dashboard, roles, customisation and operation, which completes `0.1.0`.

The widget loads the settings of a form only when it comes into view, and receives a signed time stamp
with them, which replaces the fill time reported by the sender.

## Alternatives

| Alternative | Why not |
|---|---|
| Buttons at headings right away | Changes the layout of the host page and needs testing per framework. |
| Build everything before first use | Dashboard and customisation would rest on untested assumptions. |

## Assumed, not checked

That the documentation frameworks in use give their headings anchors, and how the widget notices page
changes in single page applications. Both are checked while building the widget.

## Consequences

- A renamed heading leaves older messages pointing to an anchor that no longer exists.
