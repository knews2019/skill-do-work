#!/usr/bin/env bash
# The checked strings hold literal backticks, not expansions.
# shellcheck disable=SC2016
# REQ-787 GREEN probe: the blocking-question rule has one home (work-selection-reference.md Step 3.5),
# the coordinator shape points to it, and the Intent failure row applies only when no defensible
# choice exists. Checks whichever tree it runs in. At base ca059dfd it fails 11 of its 15 checks.
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
actions_dir="$repo_root/skills/do-work/actions"
fan_out_file="$actions_dir/fan-out-reference.md"
selection_file="$actions_dir/work-selection-reference.md"
work_reference_file="$actions_dir/work-reference.md"
failure_count=0
check_count=0

fail_check() {
  printf 'FAIL: %s\n' "$1"
  failure_count=$((failure_count + 1))
}

require_substring() {
  # $1 label, $2 haystack, $3 fixed string
  check_count=$((check_count + 1))
  if ! grep -qF -- "$3" <<<"$2"; then
    fail_check "$1 is missing: $3"
  fi
}

# 1. The restated rule is gone from fan-out-reference.md.
fan_out_text="$(cat "$fan_out_file")"
check_count=$((check_count + 1))
if grep -qF 'never a wait' <<<"$fan_out_text"; then
  fail_check "fan-out-reference.md still restates the rule ('never a wait')"
fi

# 2. The coordinator-shape paragraph holds a pointer to Step 3.5.
coordinator_line="$(grep -F 'Under `--coordinate` this shape is mandatory.' <<<"$fan_out_text" || true)"
check_count=$((check_count + 1))
if [ -z "$coordinator_line" ]; then
  fail_check "coordinator-shape paragraph not found in fan-out-reference.md"
fi
require_substring "coordinator-shape pointer" "$coordinator_line" 'never holds a claim'
require_substring "coordinator-shape pointer" "$coordinator_line" '`actions/work-selection-reference.md` Step 3.5'

# 3. Step 3.5 (heading to the next ### heading) covers build and integration questions and says
#    finish on the default, open the Confirm follow-up, never hold a claim, Intent only otherwise.
step_text="$(awk '/^### Step 3\.5: /{inside=1; print; next} inside && /^### /{exit} inside{print}' "$selection_file")"
check_count=$((check_count + 1))
if [ -z "$step_text" ]; then
  fail_check "Step 3.5 heading not found in work-selection-reference.md"
fi
require_substring "Step 3.5" "$step_text" 'during the build or the integration'
require_substring "Step 3.5" "$step_text" 'the REQ finishes on that default'
require_substring "Step 3.5" "$step_text" 'Step 8 opens the Confirm follow-up'
require_substring "Step 3.5" "$step_text" '**Builder-Decided Follow-up Template (Step 8)**'
require_substring "Step 3.5" "$step_text" 'never holds a claim'
require_substring "Step 3.5" "$step_text" 'no defensible choice exists'
require_substring "Step 3.5" "$step_text" '**Failure Classification (Step 8)**'

# 4. The Intent row names the condition and keeps its recovery cell.
intent_row="$(grep -F '| **Intent** |' "$work_reference_file" || true)"
check_count=$((check_count + 1))
if [ -z "$intent_row" ]; then
  fail_check "Intent row not found in work-reference.md"
fi
require_substring "Intent row" "$intent_row" 'no defensible choice exists'
require_substring "Intent row" "$intent_row" 'Archive original as `failed` with `error_type: intent`.'

if [ "$failure_count" -ne 0 ]; then
  printf 'REQ-787 probe FAIL (%d of %d checks failed)\n' "$failure_count" "$check_count"
  exit 1
fi
printf 'REQ-787 probe PASS (%d checks)\n' "$check_count"
