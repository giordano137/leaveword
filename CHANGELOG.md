# Changelog

What changed for people who run leaveword. A release lists what you have to do first, then what is
new. Nothing is released yet: this is the entry for the first version as it stands, and it is
completed when the version is tagged.

## Unreleased (planned 0.1.0)

The first release.

### What you get

- The form as a Web Component (`<leave-word>`) for your pages, and a page of its own for each form.
- A dashboard with an inbox, design per form, settings and accounts.
- Sign-in with password and passkey or security key, three roles, invitations by link.
- Retention with automatic deletion, per form.
- Notification of new messages by webhook, as signed JSON or as plain text for ntfy.
- `GET /health` for uptime monitoring.
- Everything in one container with one SQLite file. A published image will be at
  `ghcr.io/giordano137/leaveword`.

### Decide before you use it

- **`PUBLIC_URL`:** security keys and passkeys are bound to this address. If it changes, they stop
  working. Admins then sign in with a recovery code, or you remove the second factor with
  `leaveword account reset-2fa`, and add a new key. Choose your domain first.
- **`TRUSTED_PROXIES`:** list your reverse proxy, otherwise every reader shares one rate limit.
- **`SETUP_TOKEN`:** creates the first admin. Without it the server writes one to its log. Remove it
  after setup.
- **`REQUIRE_ADMIN_2FA`:** admins need a passkey or security key. It is `true` unless you set it to
  `false`, then the password is the only protection.

All settings are in [self-hosting](docs/self-hosting.md) and `deploy/.env.example`.

### Good to know

- The database is migrated when the server starts. A newer database is refused by an older server,
  and there is no way back: back up before you update.
- Deleted text is removed from the log of the database too. Backups are yours to handle.
- leaveword stores no IP addresses. Your reverse proxy may.
- Nobody outside the project has audited the code.

### Not there yet

- Notification by e-mail, sign-in through an OIDC provider, a database other than SQLite.
- Checked by hand on Safari, Orion and two Android phones. Chrome and Firefox on the desktop have not
  been checked.
