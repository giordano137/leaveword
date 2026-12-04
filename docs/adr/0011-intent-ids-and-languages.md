# ADR 0011: Intent IDs and languages

Status: accepted, 2026-12-04

## Context

The widget is shown in several languages. If intents are stored as their text, a translated text does
not match the list of the form, and the same intent appears under several names.

## Decision

- The built-in intents are stored as `feedback`, `idea`, `wish` and `question`. Their text comes from
  the language file of the widget.
- Other intents of a form are stored as their own text. Roles are always stored as their text.
- The API describes an intent as `id` with an optional `label`.
- **One language is one file** in the widget, so that a translation needs no change to code. German
  (informal and formal) and English ship first, English is the fallback. A test compares the keys.
- The layout uses logical directions, so that right-to-left languages stay possible.

This replaces, for built-in intents only, the rule of ADR 0004 to store the label as it was sent.

## Alternatives

| Alternative | Why not |
|---|---|
| Store the translated text | Fails validation or splits one intent by language. |
| IDs for everything | Needs per-language texts for custom intents and roles in the dashboard first. |

## Consequences

- A custom intent named like a built-in ID is treated as the built-in one.
- Custom intents and roles are shown in one language only.
- Right-to-left layout is not tested.
