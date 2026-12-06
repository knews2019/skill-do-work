#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
action=skills/do-work/actions/retire.md
step=$(sed -n '/^### Step 2: Report$/,/^### Step 3: Ask$/p' "$action")
grep -q 'RETIRE-WARN-CODE-REFERENCE.*before asking for approval' <<<"$step"
cd skills/do-work/tools/do-work-cli
output=$(go test -count=1 -v -run '^TestRetireDryRunWarnsAboutArchivePathMentions$|^TestRetireHoldsURForEveryUnsafeCondition$/embedded_image$' ./internal/cleanup)
printf '%s\n' "$output"
grep -q '^--- PASS: TestRetireDryRunWarnsAboutArchivePathMentions ' <<<"$output"
grep -q 'PASS: TestRetireHoldsURForEveryUnsafeCondition/embedded_image ' <<<"$output"
