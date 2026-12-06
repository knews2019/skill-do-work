#!/usr/bin/env bash
# REQ-823 GREEN probe: Step 4 of skills/do-work/actions/retire.md runs the
# project's own test command once after the commit, reports missing-removed-path
# failures with the exact `git revert <commit>` command and asks the user via
# the ask-user tool whether to revert, reports unrelated failures as-is without
# suggesting revert, and never names a repository-specific test command.
# Expected to fail at base (461befda).
set -euo pipefail
top=$(git rev-parse --show-toplevel)
cd "$top"
fail() { printf 'FAIL: %s\n' "$1" >&2; exit 1; }

step4=$(awk '/^### Step 4: Commit/{inside=1; next} /^### Step 5:/{inside=0} inside' skills/do-work/actions/retire.md)
[ -n "$step4" ] || fail "Step 4: Commit section not found in skills/do-work/actions/retire.md"

grep -qiF -- "project's own test command" <<<"$step4" || fail "Step 4 does not tell the agent to run the project's own test command"
grep -qi -- 'once' <<<"$step4" || fail "Step 4 does not specify running the test command once"
grep -qi -- 'removed path' <<<"$step4" || fail "Step 4 does not key the revert prompt on a missing removed path"
grep -qF -- 'git revert <commit>' <<<"$step4" || fail "Step 4 does not name the exact git revert <commit> command"
grep -qi -- 'ask-user tool' <<<"$step4" || fail "Step 4 does not route the revert question through the ask-user tool"
grep -qi -- 'unrelated' <<<"$step4" || fail "Step 4 does not distinguish unrelated test failures from missing removed paths"

for repo_cmd in 'maintainer-verify' 'go test' 'just '; do
  if grep -qiF -- "$repo_cmd" <<<"$step4"; then
    fail "Step 4 must not name a repository-specific test command: $repo_cmd"
  fi
done

echo "PASS: REQ-823 retire.md Step 4 runs project tests once after commit and asks before reverting on missing removed path"
