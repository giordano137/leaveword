# Admin API

For the dashboard, under `/api/admin/v1/`. Same origin only, there is no CORS. Changing requests that
a browser marks as coming from another origin are refused. Bodies are JSON with
`Content-Type: application/json`. Errors are `{"result": "..."}`.

The session is the cookie `__Host-quietform` (`HttpOnly`, `Secure`, `SameSite=Lax`).

| Request | Body | Answer |
|---|---|---|
| `GET state` | | state |
| `POST setup` | `token`, `email`, `name`, `password` | 201 and state |
| `POST session` | `email`, `password` | state |
| `DELETE session` | | 204 |
| `GET sessions` | | `{"sessions": [{id, device, created, lastSeen, current}]}` |
| `DELETE sessions` | | 204, ends all other sessions |
| `DELETE sessions/{id}` | | 204 |

State, with only what applies:

| Field | Meaning |
|---|---|
| `setup` | there is no admin yet; `minPassword` is the required length |
| `account` | `email`, `name`, `role`, `language`, `theme`; only after a full sign-in |
| `next` | `add_key`: the password was right, a key has to be added (not built yet) |
| `secondFactorOff` | an admin without second factor, because the operator turned it off |

Without any of them nobody is signed in.

Errors: `sign_in_required` (401), `second_step_required` (403), `wrong_email_or_password` (401),
`wrong_token` (403), `setup_closed` (409), `invalid_email`, `invalid_name`, `invalid_password` (422),
`unknown_session` (404), `too_many_requests` (429, 10 attempts per client in 15 minutes),
`cross_origin` (403), `json_required` (415), `invalid_json` (400).
