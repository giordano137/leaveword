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
| `GET keys` | | `{"keys": [{id, name, created, used}], "recoveryCodesLeft": n}` |
| `POST keys/begin` | | options for `navigator.credentials.create` |
| `POST keys` | `name`, `credential` | 201, `recoveryCodes` with the first key |
| `DELETE keys/{id}` | | 204 |
| `POST recovery-codes` | | `recoveryCodes`, the earlier ones stop working |
| `POST second/begin` | | options for `navigator.credentials.get` |
| `POST second` | `credential` | state |
| `POST second/recovery` | `code` | state |

`credential` is the JSON of the browser's `PublicKeyCredential` (`toJSON()`). Options are in the same
form, below `publicKey`.

After the password alone a session may use `second…`, and `keys/begin` and `keys` while the account
has no key. Adding a key then completes the sign-in. After a full sign-in, adding and deleting keys
and new codes need one from the last 10 minutes.

State, with only what applies:

| Field | Meaning |
|---|---|
| `setup` | there is no admin yet; `minPassword` is the required length |
| `account` | `email`, `name`, `role`, `language`, `theme`; only after a full sign-in |
| `next` | after the password: `use_key`, or `add_key` if there is none yet |
| `secondFactorOff` | an admin without a key, because the operator does not require one |

Without any of them nobody is signed in.

Errors: `sign_in_required` (401), `second_step_required` (403), `wrong_email_or_password` (401),
`wrong_token` (403), `setup_closed` (409), `invalid_email`, `invalid_name`, `invalid_password` (422),
`unknown_session`, `unknown_key` (404), `sign_in_again` (403), `key_not_accepted` (401 or 422),
`wrong_code` (401), `key_exists`, `last_key`, `no_key`, `already_signed_in`, `public_url_missing` (409), `too_many_requests` (429, 10 attempts at a password, token or code per client in 15 minutes),
`cross_origin` (403), `json_required` (415), `invalid_json` (400).
