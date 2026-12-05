#!/usr/bin/env bash
# GREEN probe for REQ-809: the frontmatter reader refuses a folded block value.
set -euo pipefail
root="$(git rev-parse --show-toplevel)"
cd "$root/skills/do-work/tools/do-work-cli"
output="$(go test -count=1 -v -run 'TestParseDocumentRefusesFoldedBlockScalar|TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits' ./internal/requestmodel/ 2>&1)"
for name in TestParseDocumentRefusesFoldedBlockScalar TestLiteralBlockScalarAndUnrelatedCommentsSurviveFieldEdits; do
  grep -q -- "--- PASS: $name " <<<"$output" || { echo "missing PASS: $name"; echo "$output"; exit 1; }
done
echo "probe ok"
