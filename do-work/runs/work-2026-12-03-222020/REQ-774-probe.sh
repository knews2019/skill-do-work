#!/usr/bin/env bash
# GREEN probe for REQ-774: validate-feedback.md asks for the condition and the safe outcome
# at every place a remedy is written, and for the sibling-mode check. Fails at base by design.
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
file="$root/skills/do-work-toolbox/actions/validate-feedback.md"
content="$(<"$file")"
failed=0

expect() {
  local label="$1" fixed_text="$2"
  if grep -qF -- "$fixed_text" <<<"$content"; then
    printf 'PASS: %s\n' "$label"
  else
    printf 'FAIL: %s (missing: %s)\n' "$label" "$fixed_text"
    failed=1
  fi
}

expect "Step 5 Accept asks for condition and safe outcome" "State the remedy in one line: the condition it applies to and the safe outcome"
expect "Step 5 asks for the sibling-mode check" "another mode or configuration shares the remedy's condition"
expect "Step 5 marks its example illustrative" "Illustrative:"
expect "Output Format remedy line" "**Remedy (if Accept):** [one line: the condition it applies to and the safe outcome"
expect "Step 6 Accept option" "remedy <one line: condition, safe outcome, and each other mode or configuration that shares the condition>"
expect "Verification Checklist item" "states its condition and safe outcome"

# The old wording must be gone, not left beside the new one.
if grep -qF -- "[one-line fix]" <<<"$content"; then
  printf 'FAIL: old Output Format wording [one-line fix] still present\n'
  failed=1
else
  printf 'PASS: old Output Format wording removed\n'
fi

safe_outcome_lines="$(grep -c 'safe outcome' "$file" || true)"
if [ "$safe_outcome_lines" -ge 4 ]; then
  printf 'PASS: "safe outcome" appears on %s lines\n' "$safe_outcome_lines"
else
  printf 'FAIL: "safe outcome" appears on %s lines, want at least 4\n' "$safe_outcome_lines"
  failed=1
fi

exit "$failed"
