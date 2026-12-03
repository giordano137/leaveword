# ADR 0005: SQLite library

Status: accepted, 2026-12-04

## Context

ADR 0001 chose SQLite. quietform is delivered for Linux: as a binary or container image, also used
under WSL2 and possibly on Kubernetes. Most operators are expected to use a built artefact.

## Decision

`github.com/mattn/go-sqlite3`: the original SQLite in C with Go bindings and no further modules.
All SQL stays in one package, so that a change of library stays local.

## Alternatives

`modernc.org/sqlite`, SQLite translated to Go. It builds without a C compiler and cross-compiles
easily. Not chosen, because it links nine modules into the program and the translated code is harder
to review. It would be the better choice if binaries for many platforms mattered, or if building had
to work without a C toolchain.

## Checked and not checked

Checked on 2026-12-04 from the downloaded modules:

| | mattn/go-sqlite3 | modernc.org/sqlite |
|---|---|---|
| Version | v1.14.53 (2026-11-05) | v1.64.0 (2026-12-01) |
| Bundled SQLite | 3.54.1 | 3.54.1 |
| Licence | MIT, SQLite is public domain | BSD-3-Clause, dependencies permissive per the project's own list |

**Not checked:** known vulnerabilities of either library, open issues, performance. No security
advantage is claimed: C code can have memory errors.

## Consequences

- Building needs CGO and a C compiler, in CI, in the container build and for contributors.
- CI has to produce Linux builds for amd64 and arm64. Static linking needs setup.
- Distributed artefacts carry the MIT notice.
- `govulncheck` belongs into CI. It does not cover the bundled C code, so SQLite releases have to be
  followed separately.
