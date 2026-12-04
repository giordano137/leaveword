# ADR 0008: API and versions

Status: accepted, 2026-12-04

## Context

The widget is embedded in websites that are not updated at the same moment as the server, and
browsers cache scripts.

## Decision

### Three separate versions

| Version | What it covers | Form |
|---|---|---|
| API | the contract between widget and server | path prefix, `/api/v1/` |
| Release | the software | SemVer, tags such as `v0.1.0` |
| Database schema | the layout of the database file | a number stored in the file |

- The first release is `0.1.0`, once the product can be used: widget, server, dashboard and sign-in.
  `1.0.0` follows when the API has proven itself in operation.
- While the version is `0.x`, a breaking change raises the minor number and is named in the change log.
- The compatibility rules below bind from the first release. Before that, `v1` may change.
- From the first release, schema changes need a migration.

### Compatibility within `v1`

Allowed: new endpoints, new optional request fields, new response fields a widget may ignore, new
error codes if widgets treat unknown codes generically.

Needs `v2`: removing or renaming a field, changing its type or meaning, making an optional field
required, changing the status code of an existing case.

### Strict input

The server **rejects unknown request fields**, so that nothing is dropped silently.

The server delivers the widget itself (planned: `/v1/widget.js`), so that both are updated together.

### Current endpoints

`POST /api/v1/forms/{id}/submissions` with `Content-Type: application/json` and an allowed `Origin`.
Fields: `intent`, `message`, `role`, `email`, `page`, `website` (trap, stays empty), `elapsedMs`.
The answer is `{"result": "..."}`:

| Status | Result |
|---|---|
| 201 | `received` |
| 400 | `invalid_json` |
| 403 | `origin_not_allowed` |
| 404 | `unknown_form` |
| 413 | `too_large` |
| 415 | `json_required` |
| 422 | `invalid_intent`, `invalid_message`, `invalid_role`, `invalid_email`, `invalid_page` |
| 429 | `too_many_requests` |
| 500 | `internal` |

## Alternatives

| Alternative | Why not |
|---|---|
| Ignore unknown fields | More tolerant, but a sender could believe something was sent that was never stored. |
| No version in the path | A breaking change would break every embedded widget at once. |
| Start at `1.0.0` | Promises a stability that is not known yet. |

## Consequences

- A widget that sends a new field fails against an older server. A cached older widget must keep
  working against a newer server.
- A website that embeds the widget runs a script from its quietform server and has to trust it.
