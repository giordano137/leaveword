# ADR 0019: The project is called leaveword

Status: accepted, 2026-12-06

## Context

The working name "quietform" is used by a form service for static sites (quietform.dev) and by an
organisation on GitHub. Visitors would confuse the two. Nothing was released yet.

## Decision

The project is **leaveword**, from "to leave word". The element is `<leave-word>`, the CSS
variables start with `--lw-`, the database is `leaveword.db`, the cookie `__Host-leaveword`. The
repository was renamed.

Earlier ADRs keep the old name: they say what was decided then.

## Checked and not checked

Checked on 2026-12-06: GitHub, npm, PyPI, crates.io and Docker Hub held nothing of that name,
a web search found no product, and TMview showed one trade mark, a US registration of 1987 with the
status "ended". `leaveword.com` is taken.

**Not checked:** unregistered rights, similar sounding names, and whether other domains can be bought.

## Consequences

Instances and pages from before the rename do not carry over: new database, new embed code.
