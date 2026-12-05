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

### Forms

After a full sign-in. Who may do what follows ADR 0003; a form someone has no access to is answered
like one that does not exist.

| Request | Who | Body | Answer |
|---|---|---|---|
| `GET forms` | all, their own forms | | `{"forms": [form]}` |
| `POST forms` | admin | `name`, `origins` | 201 and form |
| `PUT forms/{id}` | admin | `name`, `origins`, `retentionMonths`, `version` | form |
| `DELETE forms/{id}` | admin | | 204 |
| `GET forms/{id}/expiring?months=n` | admin | | `{"count": n}`, what such a retention would delete |

A form is `id`, `name`, `origins`, `retentionMonths`, `version`, `open`, `unread`, and in the list
`latest` and `latestAt`. Send back the `version` you read: if someone else changed the form, the answer is
`changed_meanwhile` (409). Deleting and a shorter retention need a sign-in from the last 10 minutes.

Errors: `unknown_form` (404), `not_allowed` (403), `invalid_origin`, `invalid_retention` (422).

### Inbox

Below `forms/{id}/`. All text of a submission comes from a stranger and has to be shown as text.

| Request | Who | Answer |
|---|---|---|
| `GET submissions?box=&intent=&page=&search=&after=` | all with the form | `{"items": [item], "more": bool}`, newest first |
| `GET pages` | all with the form | `{"pages": [url]}` |
| `POST submissions/{sid}/read` | all with the form | 204, for the own account |
| `PATCH submissions/{sid}` | admin, editor | item |
| `DELETE submissions/{sid}` | admin | 204 |

`box` is `open` (default), `done`, `starred` or `spam`. `after` is the ID of the last item shown. An
item is `id`, `intent`, `message`, `role`, `email`, `page`, `createdAt`, `unread`, `done`, `spam`,
`starred`, `note`, `noteVersion`. `PATCH` takes any of `done`, `starred`, `spam`, `note`; a note
needs the `noteVersion` that was read, else `changed_meanwhile` (409). Spam is deleted 30 days after
it arrived or was marked.

Errors: `unknown_submission` (404), `invalid_filter`, `invalid_note` (422).

### Design

Below `forms/{id}/design`, admins only.

| Request | Body | Answer |
|---|---|---|
| `GET` | | `{"published": design, "draft": design, "version": n}`, `draft` only if there is one |
| `PUT draft` | `version`, `design` | `{"version": n}` |
| `DELETE draft` | | 204 |
| `POST publish` | `version` | 204, the saved draft becomes what visitors see |

A design has the fields of the design file (`docs/self-hosting.md`). A stale `version` gets
`changed_meanwhile` (409). Other errors: `invalid_design` (422), `no_draft` (409).

### Accounts

| Request | Who | Body | Answer |
|---|---|---|---|
| `GET accounts` | admin | | `{"accounts": [...], "invitations": [...]}` |
| `POST invitations` | admin, fresh | `email`, `name`, `role`, `formIds` | 201, `token` and `expires` |
| `DELETE invitations/{id}` | admin | | 204 |
| `PUT accounts/{id}` | admin, fresh | `role`, `formIds` | 204 |
| `POST accounts/{id}/disable` | admin | | 204 |
| `POST accounts/{id}/enable` | admin, fresh | | 204 |
| `DELETE accounts/{id}/sessions` | admin | | 204 |
| `POST accounts/{id}/reset` | admin, fresh | | 201, `token` and `expires` |
| `DELETE accounts/{id}` | admin, fresh | | 204 |
| `POST password` | everyone | `current`, `password` | 204, ends the other sessions |
| `POST link` | whoever has one | `token` | `purpose`, `email`, `name`, `minPassword` |
| `POST link/accept` | whoever has one | `token`, `password` | state; a reset does not sign in |

"fresh" needs a sign-in from the last 10 minutes. The dashboard puts a token into the address as
`#invite/{token}`.

Errors: `unknown_account`, `unknown_link` (404), `email_taken`, `last_admin`, `own_account`,
`account_disabled` (409), `invalid_role` (422), `wrong_password` (403).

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
