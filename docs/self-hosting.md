# Self-hosting

leaveword is in early development, expect changes before `1.0.0`. The image is pulled from
`ghcr.io/giordano137/leaveword`. To build it from the source instead, see [Build from the
source](#build-from-the-source). Read the [changelog](../CHANGELOG.md) before you update.

## Start

```sh
docker compose up -d
```

The server listens on `127.0.0.1:8080` of the host. Set `LEAVEWORD_PORT` to use another port. Put a
reverse proxy with HTTPS in front of it, because a page served over HTTPS cannot call a server over
plain HTTP.

## Behind Traefik

`deploy/` has a Compose file for a host that already runs Traefik. It opens no port itself.

```sh
cd deploy
cp .env.example .env   # then adjust it
docker compose up -d
```

Run the commands below in `deploy/` if you use this file. Volume and network names are the same.

## Create a form

```sh
docker compose exec leaveword leaveword form add -name "Docs" -origin https://docs.example.org
```

The command prints the ID of the form. `-origin` is the website that may use the form, as scheme and
host. `-origin` and `-role` can be repeated.

Read what was sent:

```sh
docker compose exec leaveword leaveword list FORM_ID
```

## Design and retention

The dashboard does both in the browser. On the server, a design can also be published from a file:

```sh
docker compose exec -T leaveword leaveword form design FORM_ID < design.json
```

```json
{
  "title": "Good to have you here",
  "lead": "No account needed.",
  "accent": "#243b30",
  "beam": false,
  "widgetLogo": true,
  "logoPosition": "side",
  "intents": { "idea": { "label": "Share an idea", "question": "Which idea?" } },
  "roles": ["Operations", "Management"],
  "logo": "data:image/png;base64,..."
}
```

Every field is optional. Each call replaces the design and the logo. Without `roles` the roles stay.
Visitors see the change when they load the page the next time.

Delete submissions automatically after a number of months, `0` keeps them. Deleted data can still be
in backups.

```sh
docker compose exec leaveword leaveword form retention FORM_ID 12
```

## Add the form to a page

```html
<script type="module" src="https://feedback.example.org/v1/widget.js"></script>
<leave-word form="FORM_ID"></leave-word>
```

The browser requests `widget.js` from your server on every view of a page that includes it. To serve a
copy of the script from your own site instead, name the server in the element:

```html
<leave-word form="FORM_ID" server="https://feedback.example.org"></leave-word>
```

The address of the page that embeds it must still be among the websites of the form, the server checks
that on every request.

## Settings

| Variable | Default | |
|---|---|---|
| `TRUSTED_PROXIES` | none | addresses or ranges of your reverse proxies |
| `RATE_LIMIT_MAX` | `20` | submissions per client and window |
| `RATE_LIMIT_WINDOW` | `1h` | |
| `SUBMISSIONS_PER_DAY` | `1000` | messages a form takes in 24 hours from everyone together, so that someone with many addresses cannot fill the disk. A full form answers `form_full`, also to real readers. `0` means no limit |

The `compose.yaml` in the root does not pass the rate limit settings on; add them under `environment`
to change them. `deploy/compose.yaml` passes them on.

Behind a reverse proxy every request reaches the server from the address of the proxy. Until that
address is listed in `TRUSTED_PROXIES`, all visitors share one rate limit, and a few wrong sign-in
attempts lock everyone out. The server writes a warning to its log when a request with a forwarding
header comes from an address that is not listed (no address is logged). A proxy on the Docker host
appears as the gateway of the Compose network:

```sh
docker network inspect leaveword_default -f '{{(index .IPAM.Config 0).Gateway}}'
```

The name of the network starts with the name of the Compose project. List only addresses of your
own proxies, because the server believes what they say about the client.

## Sign-in and the second factor

The dashboard is at the address of the server. It covers setup, sign-in, your keys and devices,
forms (create, embed code, websites, retention, delete), the inbox (filter, search, done, spam,
highlight, note, delete), the design (logo, colour, texts, roles, with a preview) and accounts
(invitations, roles, forms, disable, password reset, delete). leaveword sends no email: you pass the
invitation links on yourself. `DASHBOARD=off`
leaves it out, a path serves that directory instead. Whatever is there has to be trusted like the
server itself.

With `PUBLIC_URL` set, the sign-in page has a second way in below the form, "Sign in with a passkey":
the browser offers the passkeys it holds for the site, and one touch signs in, without typing an email
address or password. It works for a key that can hold its own identity (Touch ID and phone passkeys
do, some security keys do not); the password stays for the others and for when a key is lost.

It is **off for every account** until its person turns on "Sign in with a passkey alone" under My
account. Until then a key is the second step after the password. Think before you turn it on for an
owner or an admin: a passkey that syncs through a cloud account is only as safe as that account, and
`REQUIRE_ADMIN_2FA` then no longer asks for a second factor in addition to the password.

Changes that can do harm, such as deleting a form or an account, changing roles, shortening a
retention, adding a website to a form, changing its imprint or privacy link or inviting someone, need a sign-in from the **last 10 minutes**. When yours is older, the
dashboard asks in place: with the key if your account has one, with the password if not. It then goes on
with what you were doing, and what you had typed is still there. There is nothing to set up.

Passkeys and security keys need `PUBLIC_URL`, the address of the server such as
`https://feedback.example.org` (`deploy/` sets it from `SERVER_HOST`). Every key is bound to that
host: after a change of the domain all keys have to be added again.

Forgotten the password and nobody above you can help (the owner is the only one who can reset an
admin, an admin resets members):

```sh
docker compose exec leaveword leaveword account reset-password you@example.org
```

It prints a link that works once, for 24 hours. A second factor is still asked for afterwards.

The first key comes with ten recovery codes, each works once. Without keys and codes, remove the
second factor of an account on the server, then sign in and add a new key:

```sh
docker compose exec leaveword leaveword account reset-2fa you@example.org
```

The account made at setup is the **owner**. There is one, and nobody else changes, disables or deletes
that account. The owner leaves by handing over to an admin in the dashboard. If the account is lost,
name a new owner on the server:

```sh
docker compose exec leaveword leaveword account make-owner someone@example.org
```

The earlier owner becomes an admin. Owners and admins see every form. Members get a role on each form
they are given, editor or viewer. Everyone manages the level below.

While there is no owner, setup asks for a token: `SETUP_TOKEN` if set (at least 32 characters, for
example from `openssl rand -hex 32`), otherwise a new one that the server writes to its log. Remove
`SETUP_TOKEN` after setup.

Owners and admins sign in with a password and a passkey or security key. Without any of these, set

```sh
REQUIRE_ADMIN_2FA=false
```

in `.env` and restart with `docker compose up -d`. An account that has a key keeps needing it. The password then has to be at least 15
characters long instead of 12, and the password is the only protection of such an account, so use a
password manager. Members may always skip the second factor. To require it again, remove
the line.

`SESSION_IDLE_DAYS` (7) and `SESSION_MAX_DAYS` (30, at most 90) set how long a sign-in lasts.

Sign-in needs HTTPS, the browser does not keep the cookie otherwise.

## Form page

Switch it on per form under Settings. The address is `PUBLIC_URL/f/FORM_ID`, or `PUBLIC_URL/f/` and a
short name you choose there. It needs `PUBLIC_URL`. Your own domain is `PUBLIC_URL` (`SERVER_HOST` in
`deploy/`); decide on it early, because security keys are bound to it.

The page is German for browsers that ask for German, otherwise English. `?lang=de` or `?lang=en` at the end
of the address decides instead, for a link from a page in a known language. Other values are ignored.

Under Settings you can link an imprint and a privacy notice of whoever offers the page. The logo is the
icon of the browser tab. A preview image in chats appears only for a PNG or WebP logo, not for SVG.

## Notifications

Set `WEBHOOK_URL` and `WEBHOOK_SECRET` in `.env` and leaveword tells that address when there are new
messages, without their text. For ntfy set `WEBHOOK_FORMAT=ntfy` instead of the secret. How it looks and how to verify it is in [webhooks](webhooks.md). Only
you can set the address, it is not in the dashboard.

## Monitoring

`GET /health` answers 200 with `{"result":"ok"}` while the server runs and can read its database,
otherwise 503. For Uptime Kuma or similar, add an HTTP monitor for
`https://your-server/health`. The address needs no sign-in and says nothing else.

## Privacy

leaveword writes no IP address to its database or its log. To limit abuse the server counts requests per
address in memory: submissions for as long as the window lasts (`RATE_LIMIT_WINDOW`, one hour by default),
sign-in and setup attempts for 15 minutes. An entry that has run out is dropped when the next request
comes, not at the moment it runs out. Nothing of it survives a restart. IPv6 addresses are counted per /64. At most 100,000 addresses are counted at a time. If more come, the entries
with the fewest requests are forgotten first, so that nobody is turned away for want of room. Other components of your setup, such as a reverse proxy,
may log IP addresses, and your privacy statement has to cover that.

## Backup and restore

All data is in the volume `data`. Stop the server so that the copy is consistent:

```sh
docker compose stop
docker compose cp leaveword:/data/. ./backup/
docker compose start
```

The backup contains the messages and email addresses. Protect it accordingly.

To restore, the directory and the files must belong to user 65532, which runs the server. `docker compose
cp` into the container does not do that, and a volume that was made by hand (for example after
`docker compose down -v`) has a directory that belongs to root, where the database cannot make the
files it needs next to itself. With the volume name from `docker volume ls`:

```sh
docker compose stop
docker run --rm -v leaveword_data:/data -v "$PWD/backup":/backup:ro debian:trixie-slim sh -c \
  'rm -f /data/leaveword.db* && cp /backup/leaveword.db* /data/ && chown 65532:65532 /data /data/leaveword.db*'
docker compose start
```

## Looking into the database

The image has no shell and no `sqlite3`, by design. To look at the database, read it from a second,
short-lived container that uses the same volume. This one only reads, and checks the file:

```sh
docker run --rm -v leaveword_data:/data python:3-alpine python3 -I -c '
import sqlite3
c = sqlite3.connect("file:/data/leaveword.db?mode=ro", uri=True)
print(c.execute("pragma integrity_check").fetchone()[0], c.execute("pragma user_version").fetchone()[0])'
```

It prints `ok` and the schema version. The messages and addresses are in this file, so look only at what you
need. To change something, stop the server first and give the files back to user 65532 afterwards, as
under restore. Take a backup before.

## Version

`docker compose exec leaveword leaveword version` prints it, the log shows it at the start, and the
dashboard shows it at the bottom to whoever is signed in. `/health` does not show it, and nobody who is
not signed in can read it: a version that anyone can see tells attackers which weaknesses to try. Say it
when you report a problem. An image that was not built from a version tag says `dev` (or `edge`).

## Update

`LEAVEWORD_VERSION` chooses the release. Without it the Compose files use the line `0.4`, which takes every
`0.4.x`. A new minor version, which can change things before `1.0.0`, comes only when the files say so.

```sh
git pull                       # the Compose files and the documentation
docker compose pull            # the newest 0.4.x
docker compose up -d
```

To stay on one version until you decide otherwise, put `LEAVEWORD_VERSION=0.4.1` into `.env` (in `deploy/`
for the Traefik file) or in front of the command. The dashboard shows the version at the bottom.

Make a backup first. The database is migrated when the server starts, an older version refuses a
newer database, and there is no way back. The [changelog](../CHANGELOG.md) lists what you have to do
when updating.

## Build from the source

To run what is in a checkout, or a version that has no image, add `compose.build.yaml`. It replaces the
image by one that is built here and named `leaveword:local`, so a pull never overwrites it:

```sh
git fetch --tags
git checkout v0.4.1              # the version you want, not the main branch
VERSION=0.4.1 docker compose -f compose.yaml -f compose.build.yaml up -d --build
```

`VERSION` is what the dashboard shows at the bottom. Without it the program says `dev`. The main branch is
the work in progress, not a release. Use the same two `-f` files for every later command of this project.
