# API v1

The compatibility rules are in [ADR 0008](adr/0008-api-and-versions.md). This file describes the
current contract. Nothing is released yet, so it may still change.

Every request needs an `Origin` header that is on the list of the form.

## Health

`GET /health`: 200 `{"result":"ok"}`, or 503 `{"result":"unavailable"}`.

## `GET /api/v1/forms/{id}`

The settings of a form. Load them when the form comes into view.

```json
{
  "intents": [{ "id": "idea" }, { "id": "Report a bug", "label": "Report a bug" }],
  "roles": [],
  "maxMessage": 10000,
  "token": "..."
}
```

An intent without a `label` is built in (`feedback`, `idea`, `wish`, `question`) and the widget shows
it in the language of the page. A `label`, where present, is shown as it is.

Optional fields, from the published design. Without them the widget uses its own texts and colours.

| Field | Content |
|---|---|
| `title`, `lead` | greeting and the text below it |
| `intents[].question` | question above the text field |
| `accent` | six-digit hex colour, `--lw-accent` of the website still wins |
| `logo` | `v1/logos/{form}/{hash}`, relative to the server. A new logo has a new address |
| `beam` | `true` for the running light |

`logo` is only sent if the form shows its logo when embedded. `logoPosition` is `top` or `side`;
without it the widget decides.

`token` is a signed time stamp for this form. It is sent back with the submission and is valid for
7 days.

## `POST /api/v1/forms/{id}/submissions`

`Content-Type: application/json`. Unknown fields are rejected.

| Field | Content |
|---|---|
| `intent` | the `id` of one of the intents of the form |
| `message` | at most `maxMessage` characters |
| `role` | empty or one of the roles |
| `email` | empty or a bare address |
| `page` | address of the page, on the same origin as the request. The server keeps scheme, host and path, and a fragment that looks like a heading anchor. User info and the query string are dropped, because they can carry tokens or personal data, so a site that tells its pages apart by `?id=` shows one address for all of them |
| `website` | trap field, stays empty |
| `token` | from the settings |

## Results

Errors and the answer to a submission are `{"result": "..."}`.

| Status | Result |
|---|---|
| 201 | `received` |
| 400 | `invalid_json` |
| 403 | `origin_not_allowed` |
| 404 | `unknown_form` |
| 413 | `too_large` |
| 415 | `json_required` |
| 422 | `invalid_intent`, `invalid_message`, `invalid_role`, `invalid_email`, `invalid_page`, `token_expired` |
| 429 | `too_many_requests`: this client sent too many. `form_full`: the form took as many messages as it may in 24 hours |
| 500 | `internal` |

On `token_expired` a widget loads the settings again and keeps what was typed.
