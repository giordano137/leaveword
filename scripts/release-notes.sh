#!/bin/sh
# Prints the changelog section of one version, for the page of a release on GitHub.
#   sh scripts/release-notes.sh 0.4.1
# Fails if the version has no section, so that a release cannot go out without its notes.
set -eu
version="${1:?usage: release-notes.sh VERSION, for example 0.4.1}"
cd "$(git rev-parse --show-toplevel)"
notes=$(awk -v v="$version" '
  /^## / { if (on) exit; on = (index($0, "## " v " (") == 1); next }
  on { print }
' CHANGELOG.md)
# Without the empty lines around it, so a section that has no text is noticed.
if [ -z "$(printf '%s' "$notes" | tr -d '[:space:]')" ]; then
  echo "CHANGELOG.md has no section for $version" >&2
  exit 1
fi
printf '%s\n' "$notes" | sed -e '/./,$!d'
