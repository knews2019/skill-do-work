#!/usr/bin/env bash
# GREEN probe for REQ-779: the Lessons-Capture Phase carries the conditional rule-baseline step.
# Fails at base (the sentence does not exist yet). Under 30 s: two greps, then three contract scripts.
set -euo pipefail
root=$(git rev-parse --show-toplevel)
file="$root/skills/do-work/actions/work-review-reference.md"

# The phase body: from its heading to the next "### Step" heading (or end of file).
phase=$(awk '/^### Step 7\.5: Lessons-Capture Phase/{on=1; next} on && /^### Step /{exit} on{print}' "$file")

for needle in \
  '**Rule baseline.**' \
  'no `<project-root>/docs/product-requirements/` folder' \
  'in its one home' \
  '../../do-work-knowledge/actions/baseline.md' \
  'never a rule in force'; do
  if ! grep -qF -- "$needle" <<<"$phase"; then
    echo "FAIL: Lessons-Capture Phase lacks: $needle" >&2
    exit 1
  fi
done

# Order: the new paragraph sits before the knowledge-base handoff paragraph.
rule_line=$(grep -nF -- '**Rule baseline.**' <<<"$phase" | head -n 1 | cut -d: -f1)
kb_line=$(grep -nF -- '**Knowledge-base handoff.**' <<<"$phase" | head -n 1 | cut -d: -f1)
if [ -z "$rule_line" ] || [ -z "$kb_line" ] || [ "$rule_line" -ge "$kb_line" ]; then
  echo "FAIL: Rule baseline paragraph is not before the Knowledge-base handoff paragraph" >&2
  exit 1
fi

# The cited path resolves from the edited file.
if [ ! -f "$(dirname "$file")/../../do-work-knowledge/actions/baseline.md" ]; then
  echo "FAIL: cited baseline action path does not resolve" >&2
  exit 1
fi

# The edited file is budgeted by the reading-volume audit; both contract scripts stay green.
(cd "$root" && python3 _dev/tests/instruction-reading-volume.py >/dev/null)
(cd "$root" && bash _dev/tests/shipped-package-reference-contract.sh >/dev/null)
(cd "$root" && bash _dev/tests/contract-regressions.sh >/dev/null)
echo "PASS: REQ-779 rule-baseline step present and contracts green"
