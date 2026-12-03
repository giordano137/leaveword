# ADR 0001: Architecture, languages and operation

Status: accepted, 2026-12-04

## Context

quietform collects feedback, ideas, requests and questions about the content of a website. It is
embedded into sites built with different frameworks (for example Astro Starlight, Fumadocs, Vue) and
is self-hosted. It accepts input from strangers, so the amount of third-party code matters.

## Decision

- **Server and dashboard in Go.** The dashboard is rendered by the server from HTML templates.
- **Widget in TypeScript**, as a Web Component with a Shadow DOM. Small scripts that the dashboard
  needs, for example for WebAuthn, are an exception to server-only rendering.
- **SQLite** as the database.
- **One repository** with `server/`, `widget/` and `docs/adr/`.
- **Operation** as a container or a single binary (Docker, Kubernetes, systemd, platforms such as
  Coolify). **One instance only**, because of SQLite and the in-memory rate limit.
- The widget works on any website, wherever it is hosted. The server does not target serverless
  functions.
- Database access is kept behind one boundary in the code. No second backend is built.
- The server is the only authority for validation. Checks in the widget are a convenience.

## Alternatives

| Alternative | Why not |
|---|---|
| TypeScript for the server | One language, but a runtime and a larger dependency tree. The stronger choice if the server had to run on serverless platforms. |
| Rust | More effort than this use case asks for. |
| PostgreSQL | A second service to run, with no need without high availability. |
| iframe instead of a Web Component | Stronger isolation, harder to size and to adapt to the host design. |
| Server on serverless functions | Needs a hosted database and an external rate limit store. |

## Checked and assumed

- **Checked** (search results from vercel.com, 2026-12-04): Vercel Functions have no durable local
  storage and instance reuse cannot be relied on.
  <https://vercel.com/kb/guide/is-sqlite-supported-in-vercel>,
  <https://vercel.com/docs/functions/troubleshooting>
- **Assumed, not measured:** SQLite is fast enough for the expected load. The comparison of the
  languages is a judgement.

## Consequences

- Two languages, and validation rules exist twice.
- No high availability and no horizontal scaling.
- The SQLite library and the supported browser versions are not chosen yet.
