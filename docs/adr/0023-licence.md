# ADR 0023: Licence

Status: proposed, 2026-12-13

## Context

leaveword has two kinds of users with different needs. Whoever hosts it runs the server on their own
machine, often a company with a policy about licences. Whoever embeds the form copies a script
(`widget.js`) into pages that have their own licence, and may serve that copy from their own site.
A licence that makes the second group hesitate defeats the purpose of the widget.

## Decision

- **Apache License 2.0 for the whole repository**: server, dashboard, widget and documentation. `LICENSE`
  holds the unchanged standard text, the README names it by its SPDX identifier (`Apache-2.0`).
- **`NOTICE` carries the copyright line.** Apache-2.0 requires a redistributed copy to keep it. A copy of
  the widget on someone else's site therefore needs `LICENSE` and `NOTICE` next to it, or the banner
  below.
- **The widget names its licence itself.** The first line of `widget.js` is a comment with the licence, the
  holder and the address of the project. The build stops when it is missing, so a copy that is served
  from another host still says what it is.
- **The licence grants no rights to the name** (Apache-2.0 section 6, stated in the README).
- **Third-party licences** are listed in `THIRD_PARTY_NOTICES.md`. A test fails for a Go module that is
  not in it.

Why this one: it is permissive, so the widget can be copied into any site; it has an explicit grant of
patent rights; it has a notice mechanism that fits a script that is copied around; and companies
usually accept it without a review. One licence for everything keeps files, contributions and the
list of notices simple.

## Alternatives

| Alternative | Why not |
|---|---|
| MIT for everything | Also permissive. No explicit grant of patent rights, no notice mechanism beyond keeping one line. |
| Apache-2.0 widget, AGPL-3.0 server | Would stop others from running a changed server as a closed service (section 13 asks them to offer the source to its users). But two licences in one repository, a dashboard that the server serves and a widget that talks to it, make the boundary unclear. Many companies exclude AGPL by policy, and these are the people who host it. Hosted offers by others are not the risk this project faces. |
| AGPL-3.0 for everything | The widget in other people's pages would carry the obligations of the AGPL. |
| GPL-3.0 | Does not cover use over a network, so it protects less than the AGPL and still deters the same people. |
| Source-available licence | Not open source, against the aim of the project. |

## Checked and not checked

Checked on 2026-12-13: `LICENSE` is the standard Apache-2.0 text; README, `NOTICE` and the banner in
`widget/build.mjs` name it; `THIRD_PARTY_NOTICES.md` and its test cover the dependencies.

Not checked: the legal effect of any of this in a given country, whether every dependency is compatible
beyond what the notices test covers, and whether somebody holds rights to a similar name (see
[ADR 0019](../decisions/0019-rename-to-leaveword.md)). This is a description of how the repository is set up, not legal advice.

## Consequences

- Anyone may host, change and sell a hosted version without releasing their changes. That is accepted.
- A release that has been published stays under Apache-2.0 for everyone who got it. A later change of
  licence applies to later releases only.
- The holder line stands in four places: README, `NOTICE`, the banner in `widget/build.mjs` and so in every
  served `widget.js`. Changing it means a new build and a new release.
- Contributions are made under the same licence (section 5 of Apache-2.0), unless a contributor says
  otherwise.
