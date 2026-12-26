#!/usr/bin/env bash
# Runs the shared Kokoro installer tests. They need Node 22+, and no network, model or Python.
set -euo pipefail

test_directory="$(cd "${BASH_SOURCE[0]%/*}" && pwd)"
if ! node -e 'process.exit(parseInt(process.versions.node) < 22 ? 1 : 0)' 2>/dev/null; then
  printf 'SKIP: Node 22 or newer is unavailable; the shared Kokoro installer tests were not run.\n'
  exit 0
fi
node --test --test-reporter=spec "$test_directory/kokoro-install-behavior.mjs" < /dev/null
