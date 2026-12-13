# Contributing

Thank you for looking. leaveword is early: please open an issue before a larger change, so that the
work fits and is not done twice. Security problems go the way described in [SECURITY.md](SECURITY.md),
not into an issue. Everyone taking part follows the [code of conduct](CODE_OF_CONDUCT.md).

## Licence

leaveword is under the Apache License 2.0 ([LICENSE](LICENSE)). A contribution is under the same
licence, as section 5 of it says, unless you state otherwise when you send it.

## Build and test

You need Go (the version in `server/go.mod`), a C compiler, Node 26 and pnpm (the version in the
`package.json` files). Only pnpm is used.

```sh
# widget and dashboard first, the server embeds what they build
(cd widget    && pnpm install && pnpm run check && pnpm run test && pnpm run build)
(cd dashboard && pnpm install && pnpm run check && pnpm run test && pnpm run build)
(cd server    && gofmt -l . && go vet ./... && go test -race ./...)
```

`pnpm run dev` in `dashboard/` shows every screen with made-up data, without a server.

Added or changed a dependency? Run `sh scripts/third-party-notices.sh` (after `pnpm install` in
`dashboard/`). It writes `THIRD_PARTY_NOTICES.md`, which goes into the image, and a test fails when a Go
module is missing from it.

Once per clone, enable the hooks:

```sh
sh scripts/setup-git.sh
```

## What the project will not do

Read [the architecture records](docs/adr/) and [product decisions](docs/decisions/) before proposing one of these: tracking readers or storing their
addresses, third-party scripts or requests, a form builder with custom fields, project management in
the dashboard.

## Where decisions go

- **`docs/adr/`, architecture decision records:** a decision that shapes the structure, a quality such
  as security or privacy, the dependencies, the interfaces or the way the system is built. Written
  before it is implemented. Test: *would structure, security, data or interfaces be different had we
  decided otherwise?* If not, it is not an ADR.
- **`docs/decisions/`, product decisions:** how something behaves or looks, where the reason is worth
  keeping.
- **Neither:** small things. The pull request says why.

## Commits

[Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):
`<type>(<scope>): <summary>`, imperative, lower case first word, no full stop, 50 characters if
possible and 72 at most. A body explains why, wrapped at 72.

- **Types:** `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `revert`
- **Scopes:** `server`, `widget`, `dashboard`, `deploy`, `api`; none for the whole repository
- **Breaking:** `!` before the colon
- One change per commit, a fix together with its test
- No `Co-Authored-By`, "generated with" or similar line

## Branches and pull requests

- Work on a short-lived branch `<type>/<short-description>`. Nothing is committed to `main` directly.
- Open a pull request and let the checks pass. Merging is by rebase, or squash with the pull request
  title as message. No merge commits.
- Every commit on `main` builds and passes the tests.

## Releases

A release is a pull request that turns `Unreleased` in `CHANGELOG.md` into the version and its date and
sets the version in the README and in `docs/self-hosting.md`, then a tag `vX.Y.Z` on the merge. The tag
builds the image for `linux/amd64` and `linux/arm64`, publishes it on `ghcr.io` and creates the release on
GitHub with the changelog section of that version as its notes. Without that section the release fails,
see `scripts/release-notes.sh`.

## Working with AI

Using AI to help write a pull request, including the actual code, is fine here. Much of this project was built that way. No disclosure is required, there is no "explain every line" gate, and nobody gets a hard time for using the tools they have.

So this is not a warning. It is what is actually looked at in a review, written down so you know it before you spend the effort.

- **You are the director, the AI is the worker.** It executes, the design is yours. A model has no need of its own, and architecture is the answer to a problem somebody actually *has*: "I needed this, it was missing, so it had to look like this". That problem is yours. A model can build a shape, but it cannot tell you why that shape is right for a requirement it never had. So the question about a pull request is never "did you type this yourself", it is "what does this make possible, and why in this form".
- **Syntax is not the bar, the decision is.** You do not need to produce Go, TypeScript or Svelte from memory to contribute here. You do need to know what *capability* changed, not the diff line by line: does it store something new about a reader, does the widget or the dashboard now contact a third party, does it change who may see or delete submissions, does it change what is already embedded in other people's pages (the public API, the element or its CSS variables). If it changes what a reader sends, what an operator has to trust, and what stays compatible, be ready to say why this way and not another.
- **Green is not the same as right.** A test that passes with and without your fix has tested nothing: put the bug back, see the test go red, fix it again, see it go green. Nobody expects a perfect test, but cover the case you wrote the fix for. The tests do not draw anything: for a change to the widget or the dashboard, say in which browser and on which device you looked, light and dark. An AI will happily write "works as expected" about code it never ran.
- **Check the rules, do not assume them.** A model often adds a convenient library, a crash reporter or a permission without being asked, because that is what most projects do. Read your own diff for `go.mod`, the two `package.json` files, the Content Security Policies and the database migrations and anything that touches the network before you open the pull request.

Letting a second model review the diff is a decent way to catch a missed edge case, and worth doing. It cannot answer the question of *fit*, though: it has the same blind spot as the first one, no stake in the project and no idea what it is for. That part stays with you.

If a contribution does not fit as it is, that is a conversation, not a wall. Say what you were after, you will hear what does not fit and why, and there is often another way to help or a version that does fit.
