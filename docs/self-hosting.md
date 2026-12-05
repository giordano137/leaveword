# Self-hosting

quietform is in early development and has no release yet. The image is built from the source.

## Start

```sh
docker compose up -d --build
```

The server listens on `127.0.0.1:8080` of the host. Set `QUIETFORM_PORT` to use another port. Put a
reverse proxy with HTTPS in front of it, because a page served over HTTPS cannot call a server over
plain HTTP.

## Behind Traefik

`deploy/` has a Compose file for a host that already runs Traefik. It opens no port itself.

```sh
cd deploy
cp .env.example .env   # then adjust it
docker compose up -d --build
```

Run the commands below in `deploy/` if you use this file. Volume and network names are the same.

## Create a form

```sh
docker compose exec quietform quietform form add -name "Docs" -origin https://docs.example.org
```

The command prints the ID of the form. `-origin` is the website that may use the form, as scheme and
host. `-origin` and `-role` can be repeated.

Read what was sent:

```sh
docker compose exec quietform quietform list FORM_ID
```

## Design and retention

There is no dashboard on the server yet. Publish a design from a file:

```sh
docker compose exec -T quietform quietform form design FORM_ID < design.json
```

```json
{
  "title": "Good to have you here",
  "lead": "No account needed.",
  "accent": "#243b30",
  "beam": false,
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
docker compose exec quietform quietform form retention FORM_ID 12
```

## Add the form to a page

```html
<script type="module" src="https://feedback.example.org/v1/widget.js"></script>
<quiet-form form="FORM_ID"></quiet-form>
```

The browser requests `widget.js` from your server on every view of a page that includes it.

## Settings

| Variable | Default | |
|---|---|---|
| `TRUSTED_PROXIES` | none | addresses or ranges of your reverse proxies |
| `RATE_LIMIT_MAX` | `20` | submissions per client and window |
| `RATE_LIMIT_WINDOW` | `1h` | |

The `compose.yaml` in the root passes only `TRUSTED_PROXIES` on; add the others under `environment` to
change them. `deploy/compose.yaml` passes all three on.

Behind a reverse proxy every request reaches the server from the address of the proxy. Until that
address is listed in `TRUSTED_PROXIES`, all visitors share one rate limit. A proxy on the Docker
host appears as the gateway of the Compose network:

```sh
docker network inspect quietform_default -f '{{(index .IPAM.Config 0).Gateway}}'
```

The name of the network starts with the name of the Compose project. List only addresses of your
own proxies, because the server believes what they say about the client.

## Sign-in and the second factor

**Not built yet.** This describes how it will work (ADR 0015).

Admins sign in with a password and a passkey or security key. Without any of these, set

```sh
REQUIRE_ADMIN_2FA=false
```

in `.env` and restart with `docker compose up -d`. The password then has to be at least 15
characters long instead of 12, and the dashboard shows a notice. The password is the only protection
of an admin account in that case, so use a password manager. Editors and viewers may always skip the
second factor. To require it again, remove the line.

## Privacy

quietform does not store IP addresses. Other components of your setup, such as a reverse proxy, may
log them.

## Backup and restore

All data is in the volume `data`. Stop the server so that the copy is consistent:

```sh
docker compose stop
docker compose cp quietform:/data/. ./backup/
docker compose start
```

The backup contains the messages and email addresses. Protect it accordingly.

To restore, the files must belong to user 65532, which runs the server. `docker compose cp` into the
container does not do that. With the volume name from `docker volume ls`:

```sh
docker compose stop
docker run --rm -v quietform_data:/data -v "$PWD/backup":/backup:ro debian:trixie-slim sh -c \
  'rm -f /data/quietform.db* && cp /backup/quietform.db* /data/ && chown 65532:65532 /data/quietform.db*'
docker compose start
```

## Update

```sh
git pull
docker compose up -d --build
```

Make a backup first.
