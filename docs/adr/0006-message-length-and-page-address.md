# ADR 0006: Message length and page address

Status: accepted, 2026-12-04

## Context

Detailed technical feedback can be long. The page address tells which content is meant, down to the
section, but can also carry secrets.

## Decision

- **Message length** is set per form. Default 10 000 characters, hard ceiling 50 000. The widget
  shows a counter only close to the limit and keeps the text if sending fails.
- **Page address:** scheme, host and path are kept. User info and query are dropped. A fragment is
  kept if it looks like a heading anchor: at most 100 characters, letters, digits and `- _ . :`.
- "What is sent" shows exactly the cleaned address. Server and widget share the test cases in
  `testdata/page-addresses.json`.

This adds to ADR 0002 and ADR 0004.

## Alternatives

| Alternative | Why not |
|---|---|
| 4 000 characters | Too short for a reasoned requirement. |
| No limit | Anyone could fill the disk. |
| Drop every fragment | Loses the section, which matters for feedback on content. |
| Keep the query | Often carries tokens or identifiers. Allowing single parameters per form can come later. |

## Consequences

- The address rule is a heuristic. A token in the path, or one that looks like an anchor, is kept.
- Sites that select content through the query lose that information.
