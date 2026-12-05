#!/usr/bin/env bash
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work/tools/do-work-cli"

output="$(go test -count=1 -v -run '^TestParseDocumentAcceptsFoldedBlockScalar$' ./internal/requestmodel/ 2>&1)" || { echo "$output"; exit 1; }
grep -q -- '--- PASS: TestParseDocumentAcceptsFoldedBlockScalar ' <<<"$output" || { echo "$output"; exit 1; }

output="$(go test -count=1 -v -run '^TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax$/^0123$' ./internal/corehelpers/ 2>&1)" || { echo "$output"; exit 1; }
grep -q -- '--- PASS: TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax/0123 ' <<<"$output" || { echo "$output"; exit 1; }
echo 'REQ-820 probe passed'
