---
id: REQ-827
title: 'Replace the entire multiline summary'
status: claimed
created_at: 2026-12-06T12:19:15Z
user_request: UR-224
addendum_to: REQ-659
related: [REQ-826, REQ-828]
batch: core-cli-review-follow-ups
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
suggested_spec: bug-fix
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
dispatch_at: 2026-12-06T13:32:28Z
claimed_at: 2026-12-06T13:31:57Z
---

# Replace the entire multiline summary

## What

When `frontmatter set` replaces a multiline scalar with one line, replace the full old value using the block boundaries the parser already records.

## Prior Implementation

REQ-659 (`8a33190c`) added `frontmatter set` in `internal/corehelpers/request_writers.go`. It delegates the edit to `SetScalar` in `internal/requestmodel/request_model.go`, where the parser already records the end of the old block.

## Red-Green Proof

**RED prompt/case:** Write a literal-block summary followed by another field. Run `frontmatter set` to change the summary to `new`, then read the saved file with a YAML reader.

**Why RED now:** The command reports success, but leaves the old indented text beneath the new value. The YAML reader includes it in the summary.

**GREEN when:** The YAML reader returns exactly `new`. The neighboring field remains intact.

**Validation:** The maintainer specified this regression check in the capture request.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` covers stored-format writers and their readers. Its 10,000-token entry exceeds the budget and is only partially indexed by family.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** Locate the relevant code and regression test.
- [ ] **[APPLY]:** Reproduce the failure, then make the correction.
- [ ] **[UNIFY]:** Run the regression and review the diff.

*Source: `do-work/user-requests/UR-224/input.md`.*
