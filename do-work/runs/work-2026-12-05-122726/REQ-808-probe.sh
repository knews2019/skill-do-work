#!/usr/bin/env bash
# GREEN probe for REQ-808: frontmatter set writes only canonical names and safely quoted values.
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work/tools/do-work-cli"
names='TestFrontmatterSetRefusesAliasNamesAndNonCanonicalValues|TestFrontmatterSetQuotesScalarsYAMLWouldReadAsSyntax|TestFrontmatterSetWritesQuotedScalars'
output="$(go test -count=1 -v -run "$names" ./internal/corehelpers 2>&1)"
for name in ${names//|/ }; do
  grep -q -- "--- PASS: $name " <<<"$output" || { echo "missing PASS: $name"; echo "$output"; exit 1; }
done
echo "probe ok"
