---
id: REQ-865
title: 'Addendum: retire reports success when its commit landed'
status: claimed
created_at: 2026-12-10T15:52:26Z
user_request: UR-241
addendum_to: REQ-852
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go]
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-10T15:56:34Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-10T15:56:15Z
route: A
---
# Addendum: Retire Reports Success When Its Commit Landed
## What
When the retire commit landed and Git named its commit id, `retire --commit` reports success, even if a check after the commit flagged something. Today it reports `committed_state_risk` with `RETIRE-TRANSACTION-FAILED` and leaves empty archive folders behind. This extends REQ-852 (retire and exact-path commits take only their own files), which fixed only the stop-reason text.
## Prior Implementation
REQ-852 (commit aeea6e84, review fixes REQ-861 and REQ-862) made both commit helpers run `git commit --only -- <paths>`. After the commit, `commitStagedPaths` in `skills/do-work/tools/do-work-cli/internal/gittransaction/exact_commit.go:115-152` identifies the commit by reflog action. It returns `committedRisk(result, reason, sha)` with the commit id set when HEAD moved after the commit (`:131`), the committed paths cannot be read or differ from the exact paths (`:134-140`), the owned index resync fails (`:141`), or post-commit verify fails (`:144`). `git_transaction.go:697` does the same when the worktree check after the commit fails. REQ-852 changed `retire_apply.go:108-110` so the stop reason says "the retire commit landed" and names `git revert <sha>`. The outcome and finding code stayed the failure ones.
## Requirements
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go:91`: when `transaction.CommitSHA` is set, report outcome `success` with the `RETIRE-COMMITTED` finding, and run `removeEmptyRetiredDirectories` and the "applied" relabel exactly as the clean path does.
- In that case, add one warning-severity finding that carries the post-commit reason (`transaction.Failure.Reason`) and `git revert <sha>`.
- Keep `committed_state_risk` only when the commit is unidentified (`CommitSHA` empty). The existing `git reflog` stop reason for that case stays.
- Apply the same rule to `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go:184`: a landed commit with a known id reports success and a warning, not an error that "did not complete".
## Red-Green Proof
**RED prompt/case:** `TestRetireReportsRevertWhenCommitVerificationFails` (`retire_test.go:618`): a pre-commit hook stages `extra.txt`, so the commit lands with a foreign path.
**Why RED now:** The outcome is `committed_state_risk`, the only finding is `RETIRE-TRANSACTION-FAILED`, and the empty archive folders remain.
**GREEN when:** The same fixture yields outcome `success`, a `RETIRE-COMMITTED` finding with the commit id, one warning finding naming the reason and `git revert <sha>`, and no empty retired folders. `TestRetireOmitsRevertForUnknownCommit` (`retire_test.go:601`) still yields `committed_state_risk`. A matching cleanup test pins the same split.
**Validation:** Inferred during capture.
## Constraints
- Unchanged: retire eligibility, the lookup-line format, `show`, the plan-then-ask flow, link rewriting, rollback on failure, and the refusal when a rewritten document is dirty.
- Do not change the shared helpers in `gittransaction`. The rule lives in the two callers.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000; matched families `guard-on-one-entry-path` (cleanup shares the condition) and `destructive-next-argv` (the revert command); the satellite is `slugged: partial`, so only the bare form is legal and it exceeds the 2,000 budget.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Builder read the request and both callers, wrote the failing tests first, then changed the two callers only (hand-back `do-work/runs/work-2026-12-10-150622/REQ-865-handback.md`).
- [x] **[APPLY]:** Commit `7f169370`, only the four write_set files; `internal/gittransaction` untouched.
- [x] **[UNIFY]:** `git diff --stat main...HEAD` 4 files +57/-29; every file re-read; `go build`, `go vet ./internal/cleanup/`, `gofmt -l internal/cleanup` clean; `go test -p 1 ./internal/cleanup/` ok.
*Source: Finding F5, source: user (validate-feedback on do-work/inbox/2026-12-07_do-work-upstream-suggestion-retire-commit-only-its-paths-and-fast-scan.md) — "report success when the retire commit landed". Severity: none given. Surface-cost: N/A.*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply_test.go` (modified)

**What was done:** when the retire or cleanup commit landed and its id is known, both now report `success` plus one warning finding (`RETIRE-COMMIT-WARNING`, `CLEANUP-COMMIT-WARNING`) that carries the post-commit reason and `git revert <sha>`. Retire also removes the emptied archive folders and relabels the changes "applied", as on the clean path. `committed_state_risk` stays only for a commit with no known id. The shared `gittransaction` helpers are unchanged. Builder decisions (hand-back D-01 to D-06): `TestRetireRevertAfterForeignCommit` also flips to success because the own commit id is still known; cleanup's end rule ignores this one warning when choosing `findings`; the old cleanup test pinning the risk outcome is replaced; cleanup's unknown-id side has no test (retire pins it). Builder: `claude-sonnet-5-5` (effort high), hand-back `do-work/runs/work-2026-12-10-150622/REQ-865-handback.md`, merge range `0db2aeec..e72d9a85`.

## Qualification

Passed — qualify record satisfied for merge range `0db2aeec..e72d9a85`. Route A: no Scope comparison.
