#!/usr/bin/env bash
# A release made by hand can bump the version line and forget the changelog
# entry, or write the entry and forget the bump. `do-work-cli release` writes
# both, so this only has to check that the two still agree.
set -euo pipefail

repo_root="${1:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)}"

current_version="$(sed -n 's/^\*\*Current version\*\*: //p' "$repo_root/skills/do-work/actions/version.md")"
newest_entry_version="$(sed -n '/^## [0-9]/{s/^## \([0-9][0-9.]*\).*/\1/p;q;}' "$repo_root/CHANGELOG.md")"

if [ -z "$current_version" ] || [ "$current_version" != "$newest_entry_version" ]; then
  printf 'FAIL: the version line says "%s" but the newest CHANGELOG.md entry says "%s".\n' \
    "$current_version" "$newest_entry_version" >&2
  exit 1
fi
printf 'Release version contract passed (%s).\n' "$current_version"
