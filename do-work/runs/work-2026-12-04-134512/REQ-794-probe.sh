#!/usr/bin/env bash
# REQ-794 GREEN probe: lessons-index Tokens are rough powers of ten with no refresh code, and
# the link refusal is one neutral sentence. Runs the retargeted and edited link tests by name,
# then checks the deleted code surface, the index cells and the prime audit threshold.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
cd "$repo_root/skills/do-work/tools/do-work-cli"

named_tests=(
  TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths
  TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths
  TestURClosureRewritesLinksToMovedRecordsInTheSameCommit
  TestURClosureRefusesWhenALinkingDocumentIsDirty
  TestClarifyAnswerClosingURRewritesLinksToMovedRecords
  TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty
  TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks
)
selection="$(IFS='|'; printf '%s' "${named_tests[*]}")"
if ! output="$(go test -count=1 -v -run "^($selection)$" \
  ./internal/requeststate/ ./internal/publication/ ./internal/finalization/ ./internal/cleanup/ 2>&1)"; then
  printf '%s\n' "$output" >&2
  exit 1
fi
for test_name in "${named_tests[@]}"; do
  if ! grep -q "^--- PASS: $test_name (" <<<"$output"; then
    printf 'Missing PASS for %s\n%s\n' "$test_name" "$output" >&2
    exit 1
  fi
done

cd "$repo_root"
# git grep exits 1 when nothing matches, which is the GREEN state.
if leftovers="$(git grep -n -E 'RefreshLessonsIndexTokens|LessonsIndexPath|RETIRE-LESSONS-INDEX-BLOCKED|RetryCommand|retryCommand|refresh-lessons-tokens|lessons-index tokens refresh|TestDeferGateLinkRefusalNamesTheDeferGateRetry' -- skills/do-work/tools/do-work-cli/internal)"; then
  printf 'Deleted refresh or retry surface is still present:\n%s\n' "$leftovers" >&2
  exit 1
fi
reason_line="$(grep -n 'run the same command again' skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go || true)"
if [ -z "$reason_line" ]; then
  printf 'LINK-REWRITE-BLOCKED reason is not the neutral sentence (no "run the same command again")\n' >&2
  exit 1
fi

# Every Tokens cell of the lessons index is a power of ten (100, 1,000, 10,000, ...).
bad_cells="$(awk -F'|' '
  /^\|/ && tokens_column == 0 { for (cell = 1; cell <= NF; cell++) { name = $cell; gsub(/ /, "", name); if (name == "Tokens") tokens_column = cell }; next }
  /^\|/ && tokens_column > 0 && $0 !~ /^\| *-/ { value = $tokens_column; gsub(/ /, "", value); if (value !~ /^(1|10|100)(,000)*$/) print FNR ": " value }
' do-work/lessons-index.md)"
if [ -n "$bad_cells" ]; then
  printf 'lessons-index Tokens cells that are not a power of ten:\n%s\n' "$bad_cells" >&2
  exit 1
fi
if grep -n -e '25% drift' -e '(>25%)' skills/do-work-toolbox/actions/prime.md; then
  printf 'prime.md still flags 25%% drift; LESSONS-INDEX-ESTIMATE-DRIFT must flag only a factor-of-ten miss\n' >&2
  exit 1
fi

printf 'REQ-794 GREEN PASS (%s named tests, deletion surface, index cells, audit threshold)\n' "${#named_tests[@]}"
