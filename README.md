![leaveword: what your readers want to tell you](docs/images/preview.png)

# leaveword

A self-hosted form for feedback, ideas, wishes and questions about the content of a website.
Readers need no account, and the email address is optional.

**State:** early development, latest release `0.4.1`. It runs, but expect changes before `1.0.0`.

## What it looks like

The inbox of a form, in light and dark, depending on your colour scheme. All messages are made up.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/images/dashboard-inbox-dark.png">
  <img src="docs/images/dashboard-inbox.png" alt="The inbox of a form: a list of messages on the left, the chosen message as a slip with a note on the right, boxes and settings in the sidebar">
</picture>

The design page shows the real widget while you change it, and every form can have a page of its own:

<img src="docs/images/dashboard-design.png" alt="The design page: logo, colour, texts and roles on the left, the widget with the changes on the right">

<img src="docs/images/form-page.png" alt="The page of a form: a greeting and three promises on the left, four tiles to choose from on the right">

## What it does

**For readers**

- Four ways in: give feedback, share an idea, wish for something, ask a question.
- Embedded in a page as a Web Component (about 11 KB compressed, no runtime dependencies), or on a
  page of its own with a short address.
- German and English, light and dark, following the page around it.
- Shows what will be sent before it is sent.

**For you**

- A dashboard: inbox with filters and search, done, spam, highlight and notes, with drag and drop
  and keyboard shortcuts.
- Each form with its own texts, colour, logo and roles, with the real form as preview.
- An owner, admins and members. Members get a role on each form, editor or viewer. Invitations by link.
- Sign-in with a password and a passkey or security key. A passkey alone is possible per account, once its person turns it on.
- Automatic deletion after a retention you choose.
- A webhook that tells you when there is news, as signed JSON or as a notification for ntfy. It never
  contains what a reader wrote.
- Health check for uptime monitoring.

## Privacy and security

- leaveword writes no IP address to its database or its log. For the rate limit it counts requests per
  address in memory, for as long as the window lasts (one hour by default), and forgets them. Other parts
  of your setup, such as a reverse proxy, may log them.
- No cookies for readers, no third-party requests, no analytics. The page that embeds the form does
  load the script from your server.
- Spam protection without CAPTCHA: rate limit, trap field and a signed time stamp.
- Passwords are hashed with Argon2id, the dashboard runs under a strict Content Security Policy.
- Deleted text is also removed from the log of the database. Backups are yours to handle.

Nobody outside the project has audited the code.

## Run it

You need Docker with Compose and, for anything but a quick look, a domain with HTTPS. There is no
published image yet, so it is built from the source.

With [Traefik](https://traefik.io) already running:

```sh
cd deploy
cp .env.example .env     # set SERVER_HOST and TRAEFIK_NETWORK
docker compose up -d --build
docker compose logs leaveword | grep token=     # the setup token
```

Open `https://SERVER_HOST/`, create the owner with the token, then your first form. The
dashboard gives you the code for your page:

```html
<script type="module" src="https://feedback.example.org/v1/widget.js"></script>
<leave-word form="FORM_ID"></leave-word>
```

Without Traefik, use the `compose.yaml` in the root and your own reverse proxy, see
[self-hosting](docs/self-hosting.md).

## How it is built

| Part | |
|---|---|
| `server/` | Go, SQLite. Delivers the widget, the dashboard and both APIs. One instance. |
| `widget/` | TypeScript, one custom element |
| `dashboard/` | Svelte. Static files that only use the admin API, and can be replaced |

- [Public API](docs/api.md) and [admin API](docs/admin-api.md)
- [Webhooks](docs/webhooks.md)
- [Architecture decisions](docs/adr/) and [product decisions](docs/decisions/), with their reasons

## Not there yet

Notification by email, sign-in through an OIDC provider, an activity log and a published image.
See the [changelog](CHANGELOG.md).

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md), the [code of conduct](CODE_OF_CONDUCT.md) and how to
[report a security problem](SECURITY.md). The licences of the software built into leaveword are in
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Licence

leaveword is licensed under the Apache License, Version 2.0 (SPDX: `Apache-2.0`), see
[LICENSE](LICENSE). That covers the server, the dashboard, the widget and the documentation. The software
built into it keeps its own licences, see [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md). The licence
grants no rights to the name.

Copyright (c) 2026 Bruno Deanoz
