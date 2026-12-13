# Admin API

For the dashboard, under `/api/admin/v1/`. Same origin only, there is no CORS. Changing requests that
a browser marks as coming from another origin are refused. Bodies are JSON with
`Content-Type: application/json`. Errors are `{"result": "..."}`.

The session is the cookie `__Host-leaveword` (`HttpOnly`, `Secure`, `SameSite=Lax`).

| Request | Body | Answer |
|---|---|---|
| `GET state` | | state |
| `POST setup` | `token`, `email`, `name`, `password` | 201 and state |
| `POST session` | `email`, `password` | state |
| `POST session/passkey/begin` | | `{"options": ..., "ceremony": "..."}`, options for `navigator.credentials.get` without a list of keys. 409 `public_url_missing` without `PUBLIC_URL` |
| `POST session/passkey` | `ceremony`, `credential` | state, a full session. `key_not_accepted` (401) for everything that does not check out |
| `DELETE session` | | 204 |
| `GET sessions` | | `{"sessions": [{id, device, created, lastSeen, current}]}` |
| `DELETE sessions` | | 204, ends all other sessions |
| `DELETE sessions/{id}` | | 204 |
| `GET keys` | | `{"keys": [{id, name, created, used}], "recoveryCodesLeft": n}` |
| `POST keys/begin` | | options for `navigator.credentials.create` |
| `POST keys` | `name`, `credential` | 201, `recoveryCodes` with the first key |
| `DELETE keys/{id}` | | 204 |
| `PUT passkey-login` | `enabled` | 204. Whether a key of this account signs in without the password (off by default). Turning on needs a recent sign-in, 409 `no_key` without a key; turning off always works |
| `POST recovery-codes` | | `recoveryCodes`, the earlier ones stop working |
| `PUT passkey-login` | `enabled` | 204. Whether a key of this account signs in without the password, off by default. Turning on needs a recent sign-in and a key (409 `no_key`), turning off always works. `account.passkeyLogin` in the state tells where it stands |
| `POST second/begin` | | options for `navigator.credentials.get` |
| `POST second` | `credential` | state |
| `POST second/recovery` | `code` | state |
| `POST confirm/begin` | | options for `navigator.credentials.get`, 409 `no_key` without a key |
| `POST confirm` | `credential` or `password` | 204, renews the time of the last sign-in of this session |

`credential` is the JSON of the browser's `PublicKeyCredential` (`toJSON()`). Options are in the same
form, below `publicKey`.

After the password alone a session may use `second…`, and `keys/begin` and `keys` while the account
has no key. Adding a key then completes the sign-in. After a full sign-in, adding and deleting keys
and new codes need one from the last 10 minutes.

A change that needs a recent sign-in answers `sign_in_again` (403) when the last one is older, and has
changed nothing then. The client can ask the person to confirm, with `confirm/begin` and `confirm` or
with `confirm` and the password, and send the same request again. The session stays, nothing is signed
in anew. An account that has a key confirms with the key and only with it, `key_required` (409) for a
password. An account without a key confirms with the password, and guessing is limited like at the
sign-in (`wrong_password` 403, `too_many_requests` 429). `account.hasKey` in the state says which of the
two applies.

### Forms

After a full sign-in. Who may do what follows [ADR 0022](adr/0022-owners-and-form-roles.md). Owners and
admins ("staff") may do everything with every form. A member has a role on each form they were given,
`editor` or `viewer`. A form someone has no access to is answered like one that does not exist.

| Request | Who | Body | Answer |
|---|---|---|---|
| `GET forms` | all, staff every form, members their own | | `{"forms": [form]}` |
| `POST forms` | staff | `name`, `origins` | 201 and form |
| `PUT forms/{id}` | staff | `name`, `origins`, `retentionMonths`, `version` | form |
| `DELETE forms/{id}` | staff | | 204 |
| `GET forms/{id}/expiring?months=n` | staff | | `{"count": n}`, what such a retention would delete |

A form is `id`, `name`, `origins`, `retentionMonths`, `version`, `access` (`manage`, `edit` or `read`:
what the caller may do with it), `open`, `unread`, and in the list `latest` and `latestAt`. Send back the `version` you read: if someone else changed the form, the answer is
`changed_meanwhile` (409). Deleting, a shorter retention, an added origin and another `imprintUrl` or
`privacyUrl` need a sign-in from the last 10 minutes.

Errors: `unknown_form` (404), `not_allowed` (403), `invalid_origin`, `invalid_retention` (422).

### Inbox

Below `forms/{id}/`. All text of a submission comes from a stranger and has to be shown as text.

| Request | Who | Answer |
|---|---|---|
| `GET submissions?box=&intent=&page=&search=&after=` | all with the form | `{"items": [item], "more": bool}`, newest first |
| `GET pages` | all with the form | `{"pages": [url]}` |
| `POST submissions/{sid}/read` | all with the form | 204, for the own account |
| `PATCH submissions/{sid}` | staff, editors of the form | item |
| `DELETE submissions/{sid}/email` | staff, fresh | 204, the address is gone, the text and the note stay |
| `DELETE submissions/{sid}` | staff, fresh | 204 |

`box` is `open` (default), `done`, `starred` or `spam`. `after` is the ID of the last item shown. An
item is `id`, `intent`, `message`, `role`, `email`, `page`, `createdAt`, `unread`, `done`, `spam`,
`starred`, `note`, `noteVersion`. `PATCH` takes any of `done`, `starred`, `spam`, `note`; a note
needs the `noteVersion` that was read, else `changed_meanwhile` (409). Spam is deleted 30 days after
it arrived or was marked.

Errors: `unknown_submission` (404), `invalid_filter`, `invalid_note` (422).

### Design

Below `forms/{id}/design`, staff only.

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
| `GET accounts` | staff | | `{"accounts": [...], "invitations": [...]}` |
| `POST invitations` | staff, fresh | `email`, `name`, `role`, `access` | 201, `token` and `expires` |
| `DELETE invitations/{id}` | staff, by rank | | 204 |
| `PUT accounts/{id}` | staff, fresh | `role`, `access` | 204 |
| `POST accounts/{id}/disable` | staff | | 204 |
| `POST accounts/{id}/enable` | staff, fresh | | 204 |
| `DELETE accounts/{id}/sessions` | staff | | 204 |
| `POST accounts/{id}/reset` | staff, fresh | | 201, `token` and `expires` |
| `DELETE accounts/{id}` | staff, fresh | | 204 |
| `POST accounts/{id}/owner` | owner, fresh | | 204, hands over the ownership to an active admin |
| `POST password` | everyone | `current`, `password` | 204, ends the other sessions |
| `POST link` | whoever has one | `token` | `purpose`, `email`, `name`, `minPassword` |
| `POST link/accept` | whoever has one | `token`, `password` | state; a reset does not sign in |

"fresh" needs a sign-in from the last 10 minutes. The dashboard puts a token into the address as
`#invite/{token}`.

Roles of an account are `owner` (one, the first account), `admin` and `member`. `access` is a list of
`{"formId", "role"}` with the role `editor` or `viewer`; it counts for members only and is left out for
the others. Everyone manages the level below: the owner acts on admins and members, an admin on members.
Nobody acts on themselves, an account of the same or a higher rank answers `not_allowed` (403). An
invitation or a change may give `admin` or `member`, only the owner gives `admin`, and nobody becomes
owner this way: the owner hands over with `POST accounts/{id}/owner`, after which they are an admin and
stay signed in on that device. The new owner has to sign in again.

Errors: `unknown_account`, `unknown_link` (404), `email_taken`, `owner_stays`, `not_an_admin`,
`own_account`, `account_disabled` (409), `invalid_role`, `invalid_access` (422), `not_allowed`,
`wrong_password` (403).

State, with only what applies:

| Field | Meaning |
|---|---|
| `setup` | there is no owner yet; `minPassword` is the required length |
| `account` | `email`, `name`, `role`, `language`, `theme`; only after a full sign-in |
| `next` | after the password: `use_key`, or `add_key` if there is none yet |
| `passkey` | a key can sign in on its own (the server has `PUBLIC_URL`), for those who are not signed in |
| `secondFactorOff` | an owner or admin without a key, because the operator does not require one |

Without any of them nobody is signed in.

Errors: `sign_in_required` (401), `second_step_required` (403), `wrong_email_or_password` (401),
`wrong_token` (403), `setup_closed` (409), `invalid_email`, `invalid_name`, `invalid_password` (422),
`unknown_session`, `unknown_key` (404), `sign_in_again` (403), `key_not_accepted` (401 or 422),
`wrong_code` (401), `key_exists`, `last_key`, `no_key`, `already_signed_in`, `public_url_missing` (409), `too_many_requests` (429, 10 attempts at a password, token or code per client in 15 minutes),
`cross_origin` (403), `json_required` (415), `invalid_json` (400).
