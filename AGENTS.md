# Working on leaveword

For AI coding assistants, and for people who want the short version. [CONTRIBUTING.md](CONTRIBUTING.md)
has the rules for pull requests, [docs/adr/](docs/adr/) the reasons behind the structure.

## What it is

A self-hosted form for feedback, ideas, wishes and questions about website content. No account for
readers, email optional. One Go server with SQLite serves a Web Component, a Svelte dashboard and two
APIs.

```
server/     Go. internal/: httpapi (public), adminapi (dashboard), auth, storage (+ sqlite, storagetest),
            forms, design, submission, webhook, dashboardui and widgetjs (embed the built front ends)
widget/     TypeScript, one custom element, no runtime dependencies
dashboard/  Svelte 5 and Vite, no SvelteKit. Talks to the admin API only
docs/       api.md, admin-api.md, self-hosting.md, webhooks.md, adr/, decisions/
deploy/     compose for Traefik
```

## Build and test

Only pnpm. Build the widget and the dashboard first, the server embeds what they build.

```sh
(cd widget    && pnpm install && pnpm run check && pnpm run test && pnpm run build)
(cd dashboard && pnpm install && pnpm run check && pnpm run test && pnpm run build)
(cd server    && gofmt -l . && go vet ./... && go test -race ./...)
```

`pnpm run dev` in `dashboard/` shows every screen with made-up data and needs no server. The checks
above are what CI runs, run them before you say a change works. A passing test is not a look at the
screen: for widget or dashboard changes, say which browser you used.

## Rules that are easy to break

- **Storage:** everything the server keeps goes through the `storage.Store` interface. A new method is
  added to the interface and to `storagetest`, which every database has to pass. Schema changes are new
  numbered steps in `server/internal/storage/sqlite/`. A released step is never edited.
- **Deleting:** every function that deletes data ends with `erase`, so the text also leaves the log of the
  database.
- **Admin API:** a new route needs a rule in the table that `TestWhoMayCallWhat` runs over every kind of
  caller. The test fails for a route nobody decided about.
- **Recent sign-in:** a handler that asks for one checks it before it changes anything. The dashboard
  confirms in place and sends the same request again, so a request that was refused has to have changed
  nothing. `TestAStaleRequestChangesNothing` holds that, a new route of this kind goes into it.
- **Sign-in:** everything that does not check out, at a sign-in, with a key or when confirming, gets the
  same answer, so nothing shows which part was wrong. A key alone only signs in when its account allows it, and with proof that the
  person was there.
- **Public API and widget:** other people's pages embed them, so what they rely on stays compatible: the
  API ([ADR 0008](docs/adr/0008-api-and-versions.md)), the element, its attributes and its `--lw-*` CSS
  variables.
- **No tracking:** no IP addresses stored, no cookies for readers, no third-party requests, no scripts
  from elsewhere. The dashboard runs under a strict Content Security Policy: do not loosen it to make
  something work.
- **Webhook:** the address is set by the operator only, never from the dashboard, and a message never
  carries what a reader wrote ([ADR 0021](docs/adr/0021-webhook.md)).
- **Dependencies:** check version and licence before you add one, and say why it is needed. Nothing is added
  because other projects have it. A new Go module needs its licence in `THIRD_PARTY_NOTICES.md`: read it, add
  it to `scripts/third-party-notices.sh` and run the script. A test fails until that is done.

## Not in scope

A form builder with custom fields, project management in the dashboard (boards, assignees, priorities),
analytics. The dashboard is for a form's messages and settings. Read the
[product decisions](docs/decisions/) before proposing one of these.

## Commits and branches

Conventional Commits in English, small, one change each, a fix together with its test. Scopes: `server`,
`widget`, `dashboard`, `deploy`, `api`. Work on a branch, open a pull request, merge by rebase. No
`Co-Authored-By` or "generated with" lines in commits or pull request texts. Run `sh scripts/setup-git.sh`
once per clone to enable the hooks.

## Be honest about what you did not check

Say in the pull request what you ran and what you did not: a browser you did not open, a database you did
not try, a library whose licence you did not read. Do not set or change the licence, that is the owner's
decision.
