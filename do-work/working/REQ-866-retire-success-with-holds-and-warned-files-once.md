---
id: REQ-866
title: 'Addendum: retire says success when held requests are only notes, and lists each warned file once'
status: claimed
created_at: 2026-12-10T15:59:21Z
user_request: UR-242
addendum_to: REQ-865
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/actions/retire.md]
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-10T16:03:06Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-10T16:02:53Z
route: A
---
# Addendum: Retire Says Success When Held Requests Are Only Notes, and Lists Each Warned File Once
## What
A retire plan that was built, and a retire commit that landed, report `success` even when some candidates are held. Holds and warnings stay as findings. The retire report also lists each file named by a code-reference warning once. This extends REQ-865 (retire reports success when its commit landed), which covers only a check that fails after the commit.
## Requirements
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go:85-88` (`planResult`): a held candidate no longer sets `OutcomeFindings`. Its `RETIRE-HELD-*` findings and every `RETIRE-WARN-CODE-REFERENCE` finding stay in the result. A plan built without a refusal reports `success` (exit 0).
- A `--commit` that lands reports `success` (exit 0) with `RETIRE-COMMITTED`, even when other candidates were held.
- Refusals and failures keep their current outcomes and exit codes.
- `skills/do-work/actions/retire.md` Step 2: replace "Show the files and matched paths from each `RETIRE-WARN-CODE-REFERENCE` finding" with wording that lists each warned file once, with the candidates that name it.
## Red-Green Proof
**RED prompt/case:** `retire --dry-run` on a fixture with one eligible and one held candidate, then `retire --commit` on the same fixture. `retire_test.go:239` currently pins outcome `findings` and exit 1 for a plan with holds.
**Why RED now:** Any hold sets `OutcomeFindings`. `resultmodel.ExitCode` maps `findings` and `refused` both to exit 1, so a normal plan, a landed commit and a refusal look the same to a script.
**GREEN when:** Both runs exit 0 with outcome `success`. The plan still lists the held candidate's `RETIRE-HELD-*` finding. The commit reports `RETIRE-COMMITTED`. A refusal case still exits 1.
**Validation:** Inferred during capture.
## Constraints
- Unchanged: every hold reason, eligibility, the lookup-line format, `show`, the plan-then-ask flow, the one-commit transaction and its undo line.
- No fixed-date option and no change to the baseline area states: the maintainer declined both.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000; matched family `status-as-phase-marker` (an outcome that encodes something other than the result); the satellite is `slugged: partial`, so only the bare form is legal and it exceeds the 2,000 budget.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Builder read the request and `planResult`, wrote the failing tests first (hand-back `do-work/runs/work-2026-12-10-150622/REQ-866-handback.md`).
- [x] **[APPLY]:** Commit `1afd29a5`: the write_set files plus `retire_standalone_test.go` (D-01).
- [x] **[UNIFY]:** `go build`, `go vet ./internal/cleanup/`, `gofmt -l internal/cleanup` clean; `go test -p 1 ./internal/cleanup/ -run 'Retire'` ok; every changed file re-read.
*Source: maintainer's choice "Success fix + one-line warning list" (UR-242), adopting Finding C2 from do-work/inbox/2026-12-10_do-work-upstream-suggestion-retire-commits-the-approved-batch.md — "a held candidate must not turn the outcome into `findings`. A plan that was built, and a commit that landed, report `success`; holds and warnings stay as findings." Severity: none given. Surface-cost: N/A.*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified, outside write_set: two all-held standalone tests pinned the old exit 1; builder D-01, accepted by the coordinator as a direct consequence of the requirement)
- `skills/do-work/actions/retire.md` (modified)

**What was done:** a held candidate no longer sets `OutcomeFindings` in `planResult`, so a retire plan built without a refusal, and a `--commit` that lands, report `success` (exit 0) while every `RETIRE-HELD-*` and `RETIRE-WARN-CODE-REFERENCE` finding stays in the result. Refusals keep exit 1. `retire.md` Step 2 now lists each warned file once, with the candidates that name it. Builder: `gemini-4-neon` (effort high; provider reported `gemini-4-neon-high`), hand-back `do-work/runs/work-2026-12-10-150622/REQ-866-handback.md`, merge range `c1092fe9..c03eb38e` (merged on top of the REQ-865 fix; focused `Retire|Cleanup|Committed` tests pass on the combined tree, 35.6 s).

## Qualification

Passed — qualify record satisfied for merge range `c1092fe9..c03eb38e`. Route A: no Scope comparison. One file outside write_set (`retire_standalone_test.go`, builder D-01) accepted: its two tests pinned the old outcome the request changes.
