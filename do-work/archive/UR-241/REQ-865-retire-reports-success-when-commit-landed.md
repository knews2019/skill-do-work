---
id: REQ-865
title: 'Addendum: retire reports success when its commit landed'
status: completed-with-issues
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
review_at: 2026-12-10T16:17:58Z
remediation_at: 2026-12-10T16:17:58Z
re_review_at: 2026-12-10T16:17:58Z
kb_status: pending
commit: df4058cd9e3019ffae554aa89774397184c9fc87
heavy_verified_at: 2026-12-10T16:24:14Z
heavy_verified_revision: df4058cd9e3019ffae554aa89774397184c9fc87
completed_at: 2026-12-10T16:24:25Z
release_at: 2026-12-10T16:24:25Z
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

## Testing

**Focused tests:** `bash do-work/runs/work-2026-12-10-150622/REQ-865-probe.sh` runs the seven tests this request added or changed (about 3 s). It passed in the test-gate probe at `df4058cd`. The builder also ran the whole `internal/cleanup` package green after each round. Red-green record: the named tests failed before each change and pass after it. A first probe over the whole `Retire|Cleanup|Committed` set (about 36 s) timed out in the probe runner, so the probe names this request's tests only.

**Repository gate:** `bash _dev/tests/maintainer-verify.sh` at `df4058cd` (the fix merge), from the detached drain-head checkout: exit 0, 137 s, first try.

## Review

**Overall: 50% (Sol)** | 2026-12-10T16:17:58Z

Reviewer, blind: `gpt-6.2-sol` (effort high) REQUEST-CHANGES. A `gemini-4-carbon` review was started and then cancelled at the maintainer's request (Gemini weekly quota at 3%), so Sol took Carbon's place under the run prompt. Full report: `do-work/runs/work-2026-12-10-150622/REQ-865-review-sol.md`.

| Dimension | Sol |
|-----------|-----|
| Requirements | 67% |
| Code Quality | 60% |
| Test Adequacy | 65% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Fail |

**Parent decision under the Blocking bar:** F1 and F2 block. F1 is wrong behaviour: a change reported `applied` while the file stayed in place. F2 is an unmet requirement: `cleanup --commit` exited 1 when its only finding was the new warning. F3 to F6 are below the bar and stay report only with Sol's ratings kept.

**Important findings:**
- F1: retire and cleanup label a change `applied` after a landed commit even when the commit omitted it — impact-user-visible. Blocking; one fix round. Fix check: the restored-source cases are fixed; one cleanup case remains (a hook that drops the archive copy from the commit still reports `applied move`, `cleanup_apply.go:268`). Left open after the allowed fix round, so the request ends `completed-with-issues`.
- F2: `cleanup --commit` returned `findings`, exit 1, on a lone `CLEANUP-COMMIT-WARNING` — impact-user-visible. Blocking; fixed (fix check passed through the CLI handler).

**Minor findings:**
- F3: retire put `git revert <sha>` in `next_argv`, which renders as `next:` — impact-user-visible → report only
- F4: `actions/retire.md`, `actions/cleanup.md`, `docs/cleanup-guide.md` and `docs/product-requirements/core-cli.md` do not tell the reporter to surface the commit warning — impact-rule-change → report only
- F5: unidentified cleanup labels the move `rollback incomplete` and suggests another dry run (pre-existing) — impact-user-visible → report only
- F6: weak test assertions (`len(Evidence) > 0`, no `git reflog` argv check, loops that pass on an empty list) — impact-negligible → report only

**Acceptance:** Partial — the named GREEN cases pass, F2 is fixed through the CLI, and the restored-source F1 cases are fixed; the dropped-destination cleanup case of F1 remains.
**Restatement sweep:** F3 and F4 list the restatements of the old outcome.
**Suggested testing:** a cleanup fixture whose pre-commit hook unstages the archive copy, asserting the move is not labelled `applied`.
**Follow-ups created:** None (F1 remainder is impact-user-visible, kept visible in this Review for the maintainer to capture; F3 to F6 report only)

**Fix check (2026-12-10T16:17:58Z):** `gpt-6.2-sol` (effort high), blind, range `e9f6fbf9..df4058cd`: VERDICT NOT-FIXED for one remaining F1 case; F2 fixed (`do-work/runs/work-2026-12-10-150622/REQ-865-recheck-sol.md`).

*Reviewed by review-work action (gpt-6.2-sol), Blocking bar applied by the coordinator*

## Remediation

**Attempt 1 (first build):** `claude-sonnet-5-5` (high), commit `7f169370`, merged `0db2aeec..e72d9a85`. Sol review: REQUEST-CHANGES with two blocking findings (F1 `applied` label without a verified postcondition, F2 cleanup CLI exit 1 on a lone warning).

**Attempt 2 (one fix round):** the same Sonnet builder thread in the same worktree, commit `ebb46f3f`, re-merged `e9f6fbf9..df4058cd` (cumulative range `0db2aeec..df4058cd`, with REQ-866 merged after it). F2 fixed; F1 fixed for restored sources but not for a move whose archive copy a hook drops from the commit. Result: one blocking finding remains after the allowed fix round, so the request completes as `completed-with-issues`.

## Heavy Verification Plan

- **Base revision:** `0db2aeec868e30ab32bda63c277cd8df6ba31630`
- **Target revision:** `df4058cd9e3019ffae554aa89774397184c9fc87`
- **Planned per merge commit and unioned:** the cumulative range also holds run-artifact commits, so each REQ-865 merge was planned on its own first-parent range: `0db2aeec..e72d9a85` and `e9f6fbf9..df4058cd`. Both select the same four lanes.
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: the changed Go files match subtree `skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: the changed Go files match subtree `skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: the changed Go files match subtree `skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: the changed Go files match subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `df4058cd9e3019ffae554aa89774397184c9fc87`
- **Execution revision:** `df4058cd9e3019ffae554aa89774397184c9fc87` (detached drain-head checkout, 2026-12-10)
- `do-work-cli-integrations`: exit 0, 94 s, executed, not skipped
- `staged-skills`: exit 0, 37 s, executed, not skipped
- `updater`: exit 0, 79 s, executed, not skipped
- `installer`: exit 0, 41 s, executed, not skipped

## Lessons Learned

**What worked:** Sol reproduced both blocking defects through the built CLI with a real pre-commit hook, not only through unit calls, so the fix round had exact reproductions to aim at.
**What didn't:** The first build treated a known commit id as proof that every planned change landed. The fix checked postconditions on disk, but a hook can still drop the archive copy from the commit while the file stays on disk, so one cleanup case stayed open after the allowed fix round.
**Worth knowing:** After a commit whose path check failed, the only proof that a change landed is the commit tree itself. Check the deletion or move against the commit (`git cat-file -e <sha>:<path>` for a destination, its absence for a source), not against the worktree.

## Orientation

`retire --commit` (`internal/cleanup/retire_apply.go`) and `cleanup --commit` (`internal/cleanup/cleanup_apply.go`, outcome kept by `cleanup_commands.go`) report `success` with one warning finding (`RETIRE-COMMIT-WARNING`, `CLEANUP-COMMIT-WARNING`) when their commit landed with a known id but a post-commit check failed. The warning carries the reason and `git revert <sha>`. A change is labelled `applied` only when its postcondition holds; a commit with no known id still reports `committed_state_risk`. Known gap: a cleanup move whose archive copy a hook dropped from the commit is still labelled `applied` (see Review F1).
