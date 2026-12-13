# Changelog

What changed for people who run leaveword, newest first. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## Versions

leaveword follows [Semantic Versioning](https://semver.org/), as set out in
[ADR 0008](docs/adr/0008-api-and-versions.md). Three numbers are kept apart:

- **The release** (`0.1.0`): the software.
- **The API** (`v1`): what the widget and the server tell each other. A breaking change needs `v2`, so
  a widget embedded in an old page keeps working.
- **The database schema** (a number in the file): changed by migrations that run when the server starts.

Until `1.0.0` the second number carries breaking changes: `0.2.0` may break what `0.1.0` did, `0.1.1`
will not. `1.0.0` follows when the API has proven itself in operation.

**Breaking for you** means anything that makes you act when you update: a setting renamed or removed,
a step you have to do by hand, a change of behaviour that affects stored data, a change to the API,
to the attributes of the element or to its `--lw-*` CSS variables. Each release lists these first,
under *Before you update*. A release without that heading needs nothing from you.

## Unreleased

### Changed

- The Compose files pull the image `ghcr.io/giordano137/leaveword` instead of building it, so
  `docker compose up -d` is all it takes. To build from the source, add `compose.build.yaml`:
  `docker compose -f compose.yaml -f compose.build.yaml up -d --build`. The image it builds is named
  `leaveword:local`, and `VERSION` still sets what the dashboard shows. New is `LEAVEWORD_VERSION` (default:
  the line `0.4`), see the update section of `docs/self-hosting.md`.

## 0.4.1 (2026-12-13)

Database schema: 11, as before. The public API `v1` and the attributes of the widget are unchanged. This
release needs nothing from you.

### Fixed

- The counts of requests per address are kept for at most 100,000 addresses. When that was reached, a new
  address was refused, so someone with many addresses could lock out new readers and admins on a new
  address. A full table now forgets the entries with the fewest requests instead. With that many addresses
  an attacker can reset the counts of others, the other limits (per form per day, per account after wrong
  passwords) still apply.
- The widget looks at the colours of the page less often. It used to read them again, with a new canvas,
  for every change of an attribute of `<html>` or `<body>`, which a page that writes a style on every scroll
  does many times a second. It now looks at most once per frame, and only when the colours have changed.
  It also no longer takes every page for a dark one when the browser hides what a canvas holds, as some
  browsers with protection against fingerprinting do.
- On the design page the grey texts in the empty fields (greeting, text below, tiles) were always German.
  They follow the language of the dashboard now, like the preview next to them.

## 0.4.0 (2026-12-13)

Database schema: 11, as before. The public API `v1` and the widget are unchanged.

### Before you update

- Deleting a message asks for a recent sign-in, like the other changes that cannot be undone. The
  dashboard asks you in place and carries on. Only a script that calls the admin API itself has to
  handle `sign_in_again`.

### Added

- The address of a reader can be removed from a message without deleting the message, with "Remove"
  next to the address in the dashboard (admins and the owner). Text and note stay, the search no longer
  finds the address. Like deleting a message, it leaves no trace of who did it, there is no activity log
  yet.

### Changed

- The dashboard shows copy, highlight, spam and delete as icon buttons with a tooltip, in place of the
  "..." menu. Copy leaves out the email address, and says so.

### Fixed

- The widget in the preview of the design page showed German whatever the language of the dashboard.
  It follows the language of the dashboard now.

## 0.3.1 (2026-12-12)

Database schema: 11, as before. The API `v1` is unchanged, the widget only in one line of text.

### Changed

- The widget says exactly what it does with the IP address: not stored, only counted briefly in memory
  for the rate limit. Nothing changed in what the server does. If you keep a copy of `widget.js` on your
  own site, take the new one. The same goes for what your privacy statement says about the widget, see the
  Privacy section of `docs/self-hosting.md`.
- The guide names every place where addresses are held in memory: the sign-in and setup limiters too, for
  15 minutes, not only the one for submissions.

### Fixed

- A note that could not be saved is not lost: the dashboard says so, keeps the text for the visit, shows
  it again with the submission and tries once more. After a conflict with someone else's change it stays
  until the page is loaded again, and the text can be copied.
- Deleting a submission removes the row that was asked for, also when another one was chosen meanwhile.
- A saved note no longer shows the submission as read when the server does not know it.
- A form opened from the form list starts in "Open", not in the box that was shown last.
- The sidebar shows what the page shows: no accounts outline for a member, and design and settings are
  not highlighted for someone who cannot manage the form.
- Copying the code of two forms one after the other keeps its confirmation.
- The compose files hand `VERSION` on to the build, so that a server built from the source shows its
  version and not `dev`. How to set it is in the update section of `docs/self-hosting.md`. Before 0.3.1,
  build with `docker compose build --build-arg VERSION=0.3.0`.

## 0.3.0 (2026-12-11)

Database schema: 11, as before. The API `v1` and the widget are unchanged.

### Changed

- The dashboard has a new look. A sidebar holds the inbox boxes, design and settings of the open form,
  with a switcher between forms. The submission is shown as a slip beside the list.
- A submission that is shown without having been chosen counts as read after a moment.
- The settings of a form are four tabs. The sections of the design page fold.
- "My account" and the accounts have their own outline in the sidebar, invitations are a part of it.
- A card in the form list leads to the inbox, design and settings and copies the code to embed.

### Added

- Drag a submission onto another box to move it.
- Take back a move for a few seconds. Deleting stays final.
- Keyboard shortcuts in the inbox (J, K, E, S and /). They can be turned off in the account menu.
- Write and preview the note of a submission. It is saved by itself and says so.

### Fixed

- After saving the settings of a form, its design and settings stayed reachable only after reloading
  the page.

## 0.2.2 (2026-12-11)

### Fixed

- **Security:** built with Go 1.27.5. Go 1.27.4 has known vulnerabilities in its standard library, in
  parts the server uses to send the webhook and to read JSON.

## 0.2.1 (2026-12-10)

### Fixed

- The choice of a section no longer offers the heading of a table of contents ("On this page") or
  other headings of navigation, sidebar and footer.

## 0.2.0 (2026-12-10)

Database schema: 11, as in 0.1.0.

### Before you update

- A form now takes at most 1000 messages in 24 hours, from everyone together. Beyond that it refuses
  them (`form_full`). Set `SUBMISSIONS_PER_DAY` if your forms get more, `0` for no limit.

### Changed

- Adding a website to a form and changing its imprint or privacy link ask you to confirm who you are
  when your sign-in is older than 10 minutes.
- The widget has its own message for a full form.

### Fixed

- **Security:** invitation and reset links stayed valid after the account behind them had changed.
  An admin who had made a reset link for a member could still use it after that member became an
  admin. Links are now removed with a change of role, with disabling, with `account reset-2fa`, and
  reset links with a new password or the removal of the last key. After a hand-over of ownership,
  make the open invitations anew.
- A refused sign-in with a passkey now says that it has to be turned on under My account.
- The hint below the passkey button no longer overlaps it.

## 0.1.0 (2026-12-07)

The first release, under the Apache License 2.0. From this version on the rules above bind, including
for the API `v1`. Database schema: 11.

### Before you use it

There is nothing to update from yet, but these settings are worth a decision first:

- **`PUBLIC_URL`:** security keys and passkeys are bound to this address. If it changes, they stop
  working. Admins then sign in with a recovery code, or you remove the second factor with
  `leaveword account reset-2fa`, and they add a new key. Choose your domain first.
- **`TRUSTED_PROXIES`:** list your reverse proxy, otherwise every reader shares one rate limit, and a few
  wrong sign-in attempts lock everyone out. The server says so in its log when it sees a forwarded request
  from an address that is not listed.
- **`SETUP_TOKEN`:** creates the owner, the first account. Without it the server writes one to its log. Remove it
  after setup.
- **`REQUIRE_ADMIN_2FA`:** owners and admins need a passkey or security key. It is `true` unless you set it to
  `false`, then the password is the only protection.

All settings are in [self-hosting](docs/self-hosting.md) and `deploy/.env.example`.

### Added

- The form as a Web Component (`<leave-word>`) for your pages, and a page of its own for each form,
  with a short address, in German or English (`?lang=de` or `?lang=en` picks one).
- The attribute `server` of the element, for a copy of `widget.js` that is not served by leaveword itself.
- On the form page of its own, the greeting is the `h1` of the page. Embedded in your page it stays an `h2`.
- A dashboard: inbox with filters and search, design per form, settings, accounts.
- Sign-in with password and passkey or security key, recovery codes, invitations by link. Each account
  can also allow a passkey alone (one touch, no typing). It is off until the person turns it on.
  `leaveword account reset-password` and `reset-2fa` for when nobody can sign in.
- An owner (the first account), admins and members. Members get a role on each form, editor or viewer.
  Everyone manages the level below, the owner hands over to an admin, and
  `leaveword account make-owner` names a new owner if that account is lost.
- Changes that can do harm ask for a sign-in from the last 10 minutes. When it is older, a dialog
  confirms it in place, with the passkey or the password, and the change goes on, so nothing typed
  is lost.
- Retention per form, with automatic deletion.
- Notification of new messages by webhook, as signed JSON or as plain text for ntfy. It says that
  there is news, never what it is ([webhooks](docs/webhooks.md)).
- `GET /health` for uptime monitoring, and `leaveword version` for the version, which the dashboard shows
  to whoever is signed in.
- The licences of the software built in are in the image at `/usr/share/doc/leaveword/THIRD_PARTY_NOTICES.md`
  and in the repository.
- `widget.js` starts with a licence notice, so a copy on your own site carries it.
- One container and one SQLite file. A published image will be at `ghcr.io/giordano137/leaveword`.

### Good to know

- A newer database is refused by an older server, and there is no way back: back up before you update.
- The link of an invitation is shown once. If it was not copied, make a new one in the list of
  invitations, the earlier link then stops working.
- Deleted text is removed from the log of the database too. Backups are yours to handle.
- leaveword stores no IP addresses. Your reverse proxy may.
- Nobody outside the project has audited the code.

### Not there yet

- Notification by e-mail, sign-in through an OIDC provider, a database other than SQLite.
- An activity log. You cannot see who deleted a message or changed a role. It comes with a later
  version, as a log that can be trusted rather than a small one now.
- Checked by hand on Safari, Orion and two Android phones. Chrome and Firefox on the desktop have not
  been checked.
