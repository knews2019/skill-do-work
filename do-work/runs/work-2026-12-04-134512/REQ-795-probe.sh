#!/usr/bin/env bash
# GREEN probe for REQ-795: validate-feedback.md states the triage remedy rule once, in the
# user's words (D-01), without "never the mechanism"; other places keep at most a short
# reminder (D-03, D-04) and the file is shorter than at main 7e583656 (199 lines).
# Fails at base by design. Grep only, under 1 s, checks whichever tree it runs in.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
file="$root/skills/do-work-toolbox/actions/validate-feedback.md"
content="$(<"$file")"
failed=0
passes=0

pass() { printf 'PASS: %s\n' "$1"; passes=$((passes + 1)); }
fail() { printf 'FAIL: %s\n' "$1"; failed=1; }

# Lines of the file that contain a fixed string (0 when absent).
count_lines() { grep -cF -- "$1" <<<"$content" || true; }

expect_once() {
  local label="$1" fixed_text="$2" found
  found="$(count_lines "$fixed_text")"
  if [ "$found" -eq 1 ]; then pass "$label"; else fail "$label (want 1 line, found $found: $fixed_text)"; fi
}

expect_absent() {
  local label="$1" fixed_text="$2" found
  found="$(grep -ciF -- "$fixed_text" <<<"$content" || true)"
  if [ "$found" -eq 0 ]; then pass "$label"; else fail "$label (still present on $found line(s): $fixed_text)"; fi
}

# D-01: the single statement, in the user's words, on the Step 5 Accept bullet.
expect_once "D-01 Step 5 Accept bullet states the rule once" \
  "- **Accept** — valid finding worth implementing. State the remedy in one line: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it."
expect_once "D-01 the conditional other-mode clause appears on one line only" \
  "when there is reason to think another mode or configuration shares the condition, check and name it"

# Removed wording.
expect_absent "\"never the mechanism\" is gone" "never the mechanism"
expect_absent "\"each other mode\" is gone" "each other mode"
expect_absent "D-02 separate other-modes paragraph is gone" "Accept also checks other modes"
expect_absent "D-02 fixed-membership example is gone" "membership is fixed"
expect_absent "D-05 checklist restatement is gone" "Every Accept remedy is one line"

# D-03 and D-04: short reminders.
expect_once "D-03 Step 6 Accept option points at Step 5" \
  "- **Accept: capture as a REQ with remedy <one line, as Step 5 states it>** — Value: the work is queued now with its evidence. Risk: the open trade-off is built as written."
expect_once "D-04 Output Format keeps a short reminder" \
  "- **Remedy (if Accept):** [one line: condition and safe outcome, plus any other mode or configuration found to share it]"

# Only Step 5 and the Output Format reminder mention the safe outcome.
safe_outcome_lines="$(count_lines "safe outcome")"
if [ "$safe_outcome_lines" -eq 2 ]; then
  pass "\"safe outcome\" appears on exactly 2 lines (Step 5, Output Format)"
else
  fail "\"safe outcome\" appears on $safe_outcome_lines lines, want 2"
fi

# Delete before you add: shorter than the 199 lines at main 7e583656.
line_count="$(wc -l <"$file" | tr -d ' ')"
if [ "$line_count" -lt 199 ]; then
  pass "file has $line_count lines, fewer than 199"
else
  fail "file has $line_count lines, want fewer than 199"
fi

# D-07: the REQ-773 cleanup tests still exist (the user asked to keep them).
cleanup_dir="$root/skills/do-work/tools/do-work-cli/internal/cleanup"
cleanup_git_tests="$(<"$cleanup_dir/cleanup_git_test.go")"
lifecycle_tests="$(<"$cleanup_dir/worktree_lifecycle_test.go")"
if grep -qF -- "func TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers(" <<<"$cleanup_git_tests"; then
  pass "D-07 TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers kept"
else
  fail "D-07 TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers missing"
fi
if grep -qF -- "func TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord(" <<<"$lifecycle_tests"; then
  pass "D-07 TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord kept"
else
  fail "D-07 TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord missing"
fi

if [ "$failed" -ne 0 ]; then
  printf 'REQ-795 probe FAIL\n'
  exit 1
fi
printf 'REQ-795 probe PASS (%s required PASS checks)\n' "$passes"
