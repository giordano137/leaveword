#!/bin/sh
# Writes THIRD_PARTY_NOTICES.md from what is really built into leaveword: the Go modules of
# the server, the Go standard library, and the parts of Svelte and Vite that the dashboard
# bundle contains. Run it after a dependency was added or changed. A test fails when a Go
# module is missing from the file.
#
# A module whose licence is not in the table below stops the script: read its licence, add it
# to the table, and only then run it again. Nothing is guessed.
set -eu
cd "$(dirname "$0")/.."
out=THIRD_PARTY_NOTICES.md

spdx() {
	case "$1" in
	github.com/fxamacker/cbor/v2 | github.com/go-viper/mapstructure/v2 | github.com/golang-jwt/jwt/v5 | \
	github.com/mattn/go-sqlite3 | github.com/philhofer/fwd | github.com/x448/float16) echo "MIT" ;;
	github.com/tinylib/msgp) echo "MIT, with portions under BSD-3-Clause (The Go Authors)" ;;
	github.com/go-webauthn/webauthn | github.com/go-webauthn/x | github.com/google/uuid | \
	golang.org/x/crypto | golang.org/x/sys) echo "BSD-3-Clause" ;;
	github.com/google/go-tpm) echo "Apache-2.0" ;;
	*) return 1 ;;
	esac
}

licence_file() {
	for f in "$1"/LICENSE "$1"/LICENSE.md "$1"/LICENSE.txt "$1"/COPYING; do
		[ -f "$f" ] && { echo "$f"; return; }
	done
	echo "no licence file in $1" >&2
	exit 1
}

section() { # title, licence name, file
	printf '\n### %s\n\nLicence: %s\n\n```text\n' "$1" "$2"
	cat "$3"
	# A text may end without a newline, and the fence has to start a line.
	printf '\n```\n'
}

{
	cat <<'HEAD'
# Third-party notices

leaveword contains the software below. Each part keeps its own licence, and the licences ask that
their text goes with every copy of the program, so it is reproduced here. It is also in the image
at `/usr/share/doc/leaveword/THIRD_PARTY_NOTICES.md`. The licence of leaveword itself is a separate
matter, see `LICENSE` once it is added.

The file is made by `scripts/third-party-notices.sh` from what is built in, not written by hand. A
test fails when a Go module is missing from it.

Not listed because it is not part of leaveword: the base image (distroless, Debian) carries its own
notices under `/usr/share/doc`, and tools that only build or check the code (the Go compiler's own
tools, Node, pnpm, TypeScript, esbuild, Vitest and so on) are not shipped.

SQLite is built into the server through `go-sqlite3`. It is in the public domain
(<https://sqlite.org/copyright.html>), the wrapper is under the licence shown below.

## Server
HEAD
	# The official distribution has it in GOROOT, Homebrew one directory above.
	goroot=$(cd server && go env GOROOT)
	golicence=""
	for f in "$goroot/LICENSE" "$goroot/../LICENSE"; do
		[ -f "$f" ] && { golicence=$f; break; }
	done
	[ -n "$golicence" ] || { echo "no LICENSE of Go found near $goroot" >&2; exit 1; }
	section "The Go standard library and runtime" "BSD-3-Clause" "$golicence"
	(cd server && go list -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}|{{.Version}}|{{.Dir}}{{end}}{{end}}' ./cmd/leaveword) | sort -u |
		while IFS='|' read -r path version dir; do
			licence=$(spdx "$path") || { echo "licence of $path is not in the table of $0" >&2; exit 1; }
			section "$path $version" "$licence" "$(licence_file "$dir")"
		done
	printf '\n## Dashboard\n\nThe built dashboard contains part of the code of these two. Only the runtime ends up in it, the\ncompilers and other tools around them do not.\n'
	for pkg in svelte vite; do
		dir=dashboard/node_modules/$pkg
		[ -d "$dir" ] || { echo "$dir is missing, run pnpm install in dashboard/" >&2; exit 1; }
		version=$(sed -n 's/^  "version": "\(.*\)",$/\1/p' "$dir/package.json" | head -1)
		section "$pkg $version" "MIT" "$(licence_file "$dir")"
	done
} >"$out.tmp"
mv "$out.tmp" "$out"
echo "wrote $out"
