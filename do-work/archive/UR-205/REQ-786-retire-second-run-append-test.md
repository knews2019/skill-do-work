---
id: REQ-786
title: 'Test pins that a second retire run appends to retired.md'
status: completed
created_at: 2026-12-04T09:01:00Z
user_request: UR-205
related: [REQ-784, REQ-785]
batch: ur-202-run-followups
domain: testing
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-04T09:13:10Z
route: B
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-04T09:15:32Z
  basis:
    - Route B
    - 1-file write set
    - 6 acceptance criteria
dispatch_at: 2026-12-04T09:20:15Z
builder_handback_at: 2026-12-04T09:23:59Z
integration_at: 2026-12-04T09:24:10Z
review_at: 2026-12-04T09:30:34Z
kb_status: pending
heavy_verified_at: 2026-12-04T09:35:09Z
heavy_verified_revision: 2a7bb6ca831260d601a574291373a793651557ec
commit: 2a7bb6ca831260d601a574291373a793651557ec
completed_at: 2026-12-04T09:35:24Z
---
# Test Pins That a Second Retire Run Appends to retired.md

## What

Add a test where a second `retire --commit` run appends a new batch to an existing `do-work/archive/retired.md`. It pins that every earlier record stays byte for byte, one new batch heading with its lines is appended, and `ParseRetiredRecords` reads the union. Test only, unless the test finds a bug.

## Context

- Verified in code: `planChanges` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` reads the existing file, sets `plan.retiredExisted`, and appends one heading from `FormatRetiredBatchHeading` plus the new lines. `writeRetiredList` in `retire_apply.go` takes the `ReplaceExisting` branch when the file existed, and `retire_commands.go` reports the change kind `append` instead of `create`.
- Every commit test in `internal/cleanup/retire_test.go` starts without `retired.md`. The only test that writes one first (`TestRetireHoldsURForEveryUnsafeCondition`) checks a hold, not an append. The rollback test (`TestRetireCommitRollsBackWhenAnyDeleteFails`) checks only that a newly created file is removed.
- `ParseRetiredRecords` (`internal/repositorymodel/retired_records.go`) already has a unit test with two batch headings. The gap is the writer end to end.
- Source: review finding M2 of REQ-776 (the retire command that removes old covered archived URs), `do-work/runs/work-2026-12-03-222020/REQ-776-integration-report.md` and `REQ-776-review.md`. Archived REQ: `do-work/archive/UR-202/REQ-776-retire-command-removes-old-covered-archived-urs.md`.
- Impact: the test adds no behavior, but the path it guards is user-visible. If a second run lost or changed earlier lines, the id allocators that read `retired.md` could reuse a retired id. The review rated the finding `impact-user-visible` for that reason.

## Detailed Requirements

- A test runs `retire --commit` against a repository whose `do-work/archive/retired.md` already holds an earlier batch, for example by running retire twice on two old URs.
- After the second run, the earlier file bytes are an exact prefix of the new file: every earlier record kept byte for byte.
- Exactly one new batch heading is appended, followed by the new run's lines.
- `ParseRetiredRecords` on the result returns every earlier id and every new id, and each id's lookup carries the commit of its own batch.
- The command reports the change kind `append` for `retired.md`.
- Review M2 also names rollback: when a second run fails after planning (a delete fails), the pre-existing `retired.md` is left byte for byte as it was.
- If any assertion fails on current code, fix the defect in this REQ and record it.

## Red-Green Proof

**RED prompt/case:** `grep -n "retired.md" skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` shows that the only pre-written `retired.md` (line 396) feeds a hold case, so no commit test starts with an existing `retired.md`.
**Why RED now:** the append branch and its rollback run in no test, so a change that overwrote or reordered earlier lines would pass every test.
**GREEN when:** the new test passes, and a mutation that drops the earlier bytes (for example writing only the new batch) makes it fail. Name the test in the REQ.
**Validation:** Inferred during capture

## Constraints

- One focused test (with the rollback case as a subtest or a second small test). No decorative assertions.
- Reuse the existing retire test helpers in `retire_test.go`.

## Dependencies

None.

## Builder Guidance

- Decision recorded at capture (D-3): the rollback case is included because review M2 names it in the same finding line. It uses the same fixture and costs one more assertion block.
- `tdd: false` because the test is expected to pass on current code. The mutation check is the proof that the test can fail.

## Full Context

See `do-work/user-requests/UR-205/input.md` for complete verbatim input.

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear and the REQ names the one test file, but the fixture for a second run and the delete-failure hook had to be found in `retire_test.go` and `retire_apply.go`, and a failing assertion would move the fix into `retire_plan.go` or `retire_apply.go`. Route B gives that possible spread a declared scope and a pre-flight baseline (D-01).

**Planning:** Not required

## Open Questions

- [~] Route A (names one file) or Route B? → **D-01**: Builder chose: Route B. Reasoning: the decision flow reads "names specific files" as Route A, but the REQ allows a production fix if an assertion fails, so the scope fence and the pre-flight baseline are worth the small cost. Value: scope drift into production code is measured at review. Risk: a few minutes of extra evidence; fully reversible.
- [~] One test with subtests, or two tests? → **D-02**: Builder chose: two top-level tests sharing one fixture helper: `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` and `TestRetireSecondCommitRollbackKeepsExistingRetiredList`. Reasoning: each pins a different failure (a writer that rewrites earlier bytes; a rollback that loses the earlier file), and separate names let the probe assert a PASS line for each. Value: a failure names its own case. Risk: none; the names are fixed for the builder and the probe.
- [~] Which mutation proves the prefix assertion is not decorative? → **D-03**: Builder chose: put the new batch before the earlier bytes (prepend) in `planChanges`. Reasoning: dropping the earlier bytes is already caught inside the transaction by `verifyRetiredList` (the run rolls back), so that mutation proves nothing about the new test; a reorder keeps every id and lookup and passes `verifyRetiredList`, so only the byte-prefix assertion catches it. The builder runs both mutations, records both failures, and reverts. Value: the proof targets the assertion this REQ adds. Risk: none; the mutation is never committed.
- [~] Release? → **D-04**: Builder chose: test-only change, so REQ-786 is a no-release member unless the builder fixes a production defect. Reasoning: an installed copy changes only when shipped code changes. Value: no empty patch version. Risk: if a defect fix lands, the integrator must release it; the hand-back says which case happened.
- [~] Is the rollback check vacuous if the failure happens before the list is written? → **D-05**: Builder chose: the delete hook records, at the failing delete, that `retired.md` on disk is already longer than the first run's bytes, and the test asserts it. Reasoning: without it, a failure that fires before `writeRetiredList` would leave the file untouched and the byte check would pass for the wrong reason. Value: the rollback assertion proves a real undo. Risk: none; one boolean.
- [~] RED commit first? → **D-06**: Builder chose: one commit holding both tests, because `tdd: false` and the tests pass on current code; a failing RED commit would need a committed mutation. The red evidence is the three mutation runs (prepend, drop earlier bytes, skip the tracked restore), each failing its own test, recorded in the hand-back and reverted before commit. Value: no broken production code in history. Risk: none.

- [~] Classifier reads backticked Go identifiers as paths → **D-08**: Integrator chose: remove the backticks around the helper and test names in `## Implementation Summary` and in the Scope line, change nothing else. Value: qualify and scope-drift judge the real file. Risk: none; formatting only.

<!-- D-XX counter: last used D-08. Next decision: D-09. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Code at main HEAD `f692b31f` (paths under `skills/do-work/tools/do-work-cli/`):

- `internal/cleanup/retire_plan.go:629-645` (`planChanges`): reads the existing list, sets `plan.retiredExisted`, copies the earlier bytes, adds a missing final newline, then appends `"\n" + FormatRetiredBatchHeading(batchCommit, now) + "\n\n"` and the new lines. An empty or missing file starts from `retiredListHeader` (`retire_plan.go:31`).
- `internal/cleanup/retire_apply.go:162-182` (`writeRetiredList`): the append branch calls `recorder.RecordTouched` and `atomicfile.ReplaceExisting`; the create branch uses `CreateExclusiveAt`.
- `internal/cleanup/retire_apply.go:189-216` (`verifyRetiredList`): inside the transaction it parses the written list and requires exactly the old ids plus the new ones, each new id with its path and this batch's commit. So a writer that drops the earlier bytes already rolls back; only a writer that keeps every id but reorders or rewrites earlier bytes would commit. That is why D-03 picks the prepend mutation.
- `internal/cleanup/retire_apply.go:27-32`: test hooks `beforeRetireDelete` (fail a chosen delete) and `afterRetirePlan`.
- `internal/cleanup/retire_commands.go:116-120`: the change kind for the list is `append` when `plan.retiredExisted`, else `create`.
- `internal/repositorymodel/retired_records.go:45-90` (`ParseRetiredRecords`): each id's lookup commit is the commit token of the nearest `## ` heading above its line; `FormatRetiredBatchHeading` at `:134`.
- `internal/gittransaction/git_transaction.go:1221` (`restoreTrackedFromHead`): rollback restores a tracked target from HEAD. That is what keeps the earlier list byte for byte on a failed second run.
- Test helpers to reuse, `internal/cleanup/retire_test.go`: `retireBaseFixture` (:60, one eligible UR-001), `runRetireCLI` (:97), `retireFindingsFor` (:112), `retireCodes` (:126), `retireTreeBytes` (:146), `requireSameTree` (:172), `requireEmptyIndex` (:188); shared helpers in `cleanup_plan_test.go:228-262` (`cleanupRepository`, `writeCleanupFile`, `commitCleanupFixture`, `runCleanupGit`). The rollback pattern to copy is `TestRetireCommitRollsBackWhenAnyDeleteFails` (`retire_test.go:520`).

Prototype (pre-dispatch, through `go test -overlay`, no repository write): the two tests named in D-02 pass at HEAD in about 0.8 s each. Mutation checks, each applied alone:
- prepend the new batch before the earlier bytes (`retire_plan.go:644`): only `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` fails ("earlier bytes are not a prefix"); every existing retire test passes.
- start from `retiredListHeader` instead of the earlier bytes (`retire_plan.go:640`): the append test fails (the transaction rolls back through `verifyRetiredList`).
- skip the rollback restore of a tracked `retired.md` (`git_transaction.go:1221`): only `TestRetireSecondCommitRollbackKeepsExistingRetiredList` fails; the existing rollback test passes.

So no defect was found, and the change stays test-only (D-04). The rollback test also asserts inside the hook that the list already holds the new batch when the delete fails (D-05), so its final byte check is not vacuous.

Seam: REQ-785 (one shared link rewriter, moved out of `internal/cleanup/`) moves `rewriteMarkdownTargets`, which `planChanges` calls. These tests write no document links and call no rewriter directly, so they do not depend on its location.

Lessons read: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` families `assertion-passes-when-feature-is-dead` (REQ-770: mutation-check each rule; REQ-776: retire hold table) and `smoke-vs-characterization` (REQ-583: keep the mutation applied while writing the test). The satellite is `slugged: partial` and over budget, so `required_lessons` stays empty and the drop below stands.

*Generated by pre-dispatch agent (exploration done inline; no subagents in this run)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — add retireSecondRunFixture and the two tests named in D-02

**Files I will NOT touch:** `retire_plan.go`, `retire_apply.go`, `retire_commands.go`, `internal/repositorymodel/`, `internal/gittransaction/` (no defect found; a production fix becomes a scope change recorded in the hand-back), `cleanup_git.go` (REQ-785 moves the link rewriter), release files.

**Acceptance criteria (restated from REQ):**
- [ ] A test runs `retire --commit` against a repository whose `do-work/archive/retired.md` already holds an earlier batch.
- [ ] After the second run, the earlier file bytes are an exact prefix of the new file.
- [ ] Exactly one new batch heading is appended, followed by the new run's lines.
- [ ] `ParseRetiredRecords` returns every earlier and every new id, and each id's lookup carries the commit of its own batch.
- [ ] The command reports the change kind `append` for `retired.md`.
- [ ] When a second run fails after planning (a delete fails), the pre-existing `retired.md` stays byte for byte.
- [ ] A mutation that drops or reorders the earlier bytes makes the new test fail; the tests are named in the REQ.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches `assertion-passes-when-feature-is-dead` and `smoke-vs-characterization`.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Use the brief's pre-dispatch test code as-is (D-02 names), append it at the end of `retire_test.go`, add a leading failure-naming comment to each test, then prove each assertion live with the three D-03 mutations before committing.
- [x] **[APPLY]:** Appended the helper and two tests. No imports needed. No production file changed.
- [x] **[UNIFY]:** `git diff --stat main...HEAD` lists only `retire_test.go`. Read the diff: no debug output, no leftover mutation markers (every mutation was reverted with `git checkout --` and `git status --short` checked each time). `gofmt`, `go vet`, `git diff --check` and the quiet-grep audit are clean. (From the builder hand-back.)

*Source: F4 (no test covers a second retire run appending to retired.md), quoted in UR-205*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `f692b31f` (main HEAD, the UR-205 claim commit); only the three claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-091316/REQ-786-preflight-probe.sh`: 5 existing retire tests, 4.5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (183s) at `f692b31f`, run by the coordinator from `.git/work-run-2026-12-04-091316/drain-head`, stage reuse off
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified) — appended the fixture helper retireSecondRunFixture and the tests TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes and TestRetireSecondCommitRollbackKeepsExistingRetiredList (+100 lines, no imports added)

**What was done:** Two tests now run `retire --commit` a second time against an existing `retired.md`: one pins that the earlier bytes stay an exact prefix, one batch heading is appended, the change kind is `append`, and each id's lookup carries its own batch commit; the other pins that a delete failure in the second run restores the tracked list byte for byte. No production file changed and no defect was found, so the change stays test-only (D-04).

Merged at `2a7bb6ca` (range `e7d77a71..2a7bb6ca`) from branch `worktree-agent-REQ-786-retire-second-run-append-test`, builder tip `47ef7cb7`.

## Decisions

(from the builder hand-back)

- D-07 — Keep the D-05 hook length check as written even though it makes mutation 2 fail both tests, not only the append test. Value: the rollback test also catches a writer that loses earlier bytes before the failure point. Risk: none for correctness; the brief's "expected" table for mutation 2 is off by one extra failing test, recorded here so the integrator is not surprised.

## Discovered Tasks

(from the builder hand-back)

none

## Qualification

**Gate records:** `advance REQ-786 --diff-range e7d77a71..2a7bb6ca` reports `qualify` satisfied and `scope-drift` satisfied. The first two calls refused (`QUALIFY-CLAIMED-PATH-MISSING`, `SCOPE-UNDECLARED-TOUCH`, `SCOPE-DECLARED-NOT-TOUCHED`) because the classifier read backticked Go identifiers (the helper and test names) as paths; I removed those backticks in the Implementation Summary and the Scope line and changed nothing else (D-08).

**Requirement trace against `retire_test.go` at `2a7bb6ca`:**
- Second run against an existing `retired.md`: retireSecondRunFixture runs `retire --commit` on UR-001, then commits an old covered UR-002, so the second run takes the append branch.
- Earlier bytes are an exact prefix: `strings.HasPrefix(secondList, firstList)` in the append test.
- Exactly one new batch heading with the new lines: the appended text must start with `"\n" + FormatRetiredBatchHeading(secondBatch, retireTestNow) + "\n\n"` and hold exactly one `"\n## "`.
- `ParseRetiredRecords` union with per-batch commits: `IDKeys()` must equal `REQ-1,REQ-2,UR-1,UR-2`, and `Lookup` of UR-001/REQ-001 must carry the first batch commit and UR-002/REQ-002 the second.
- Change kind `append`: the `retired.md` entry of `result.Changes` must have kind `append`.
- Rollback byte for byte: the rollback test fails the second delete, asserts `RETIRE-TRANSACTION-FAILED` and a non-zero exit, then that `retired.md` equals the first list, the whole tree is unchanged, HEAD did not move and the index is empty. The in-hook check (D-05) proves the list already held the new batch at the failure, so the byte check is not vacuous.
- Mutation proof: I re-ran M1 (prepend the new batch, `retire_plan.go:644`) in the builder worktree: only TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes failed (`retire_test.go:663: earlier bytes are not a prefix`); the other 12 retire and retired-id tests passed. Reverted; the worktree status is clean.

**Scope:** declared `retire_test.go` only; touched `retire_test.go` only (+100 lines). No production file, no debug output, no CHANGELOG or VERSION hunks.

*Qualified by integrator*

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `2a7bb6ca` in the detached drain-head checkout (stage reuse off, 1-minute load 4.96 at start); then `advance REQ-786 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-04-091316/REQ-786-probe.sh`
**Result:** ✓ Gate exit 0 in 182 s, first run, no retry. The probe asserts PASS for both new tests; `advance` recorded the green gate (`green-gate` satisfied).

**Red-green validation:** *(tdd: false; the tests pass on current code, so the red evidence is mutation runs)*
- TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes: ✗ under M1 (prepend the new batch, `retire_plan.go:644`), re-run by the integrator in the builder worktree: `retire_test.go:663: earlier bytes are not a prefix`, the other 12 retire and retired-id tests passed → ✓ without the mutation. Worktree clean after revert.
- TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes and TestRetireSecondCommitRollbackKeepsExistingRetiredList: ✗ under M2 (start from the header, drop earlier bytes, `retire_plan.go:640`) → ✓ (builder run, hand-back).
- TestRetireSecondCommitRollbackKeepsExistingRetiredList: ✗ under M3 (skip `restoreTrackedFromHead` for `retired.md`, `git_transaction.go:1221`) → ✓ (builder run; the reviewer repeated M1 and M3 through `go test -overlay`).

**New tests added:**
- TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes and TestRetireSecondCommitRollbackKeepsExistingRetiredList, with the fixture helper retireSecondRunFixture, in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go`

**Heavy verification plan:**
- Range: `e7d77a719626e8a815701ded66cf21ed4184c9c5..2a7bb6ca831260d601a574291373a793651557ec`
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `retire_test.go` matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action (integrator)*

## Review

**Overall: 100%** | 2026-12-04T09:30:34Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Reviewer:** Gemini 4 Neon (thought level high) through a T3 delegate, read-only; full report at `do-work/runs/work-2026-12-04-091316/REQ-786-review.md`. Verdict Approve.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — 13/13 retire tests pass; the M1 prepend and M3 skip-restore overlays fail their target tests.
**Entry-path sweep:** `writeRetiredList` (`retire_apply.go:162`) is the only writer of `retired.md`. Create branch: covered by an existing test. Append branch and tracked-file rollback: covered now by this REQ. Created-file rollback: covered by `TestRetireCommitRollsBackWhenAnyDeleteFails`. `verifyRetiredList` runs on every commit. The empty-file and missing-final-newline sub-branches of `planChanges` (`retire_plan.go:637-643`) have no test → report only.
**Anti-bloat:** 0 files, 0 options, 0 tests beyond the REQ; one shared fixture helper, declared in Scope and D-02.
**D-07 judgment (integrator and reviewer agree):** the in-hook check is a real pin. It proves the list already held the new batch when the delete failed (D-05), so the final byte-for-byte check cannot pass because the failure fired before the write. Its M2 catch is a side effect of the shortened list, not its purpose.
**Integrator verification of the review:** I read both tests at `2a7bb6ca` and re-ran M1 myself (Qualification); the reviewer's line references match the file. Nothing rejected.
**Restatement sweep:** not run (not the wave's last integration)
**Suggested testing:** 1 item — a second run against a `retired.md` that is empty or lacks a final newline → report only
**Follow-ups created:** None

*Reviewed by review-work action (Gemini reviewer), recorded by integrator*

## Heavy Verification Plan

- Base: `e7d77a719626e8a815701ded66cf21ed4184c9c5`
- Target: `2a7bb6ca831260d601a574291373a793651557ec`
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `2a7bb6ca831260d601a574291373a793651557ec`; execution revision `2a7bb6ca831260d601a574291373a793651557ec` (detached drain-head checkout, `QUEUE_KANBAN_BROWSER` set by `heavy.sh`)
- do-work-cli-integrations: executed, exit 0, 121 s
- staged-skills: executed, exit 0, 45 s
- updater: executed, exit 0, 76 s
- installer: executed, exit 0, 36 s
- No lane skipped; no findings.

## Lessons Learned

**What worked:** The pre-dispatch prototype (`go test -overlay`, no repository write) fixed the test code and the mutation plan before dispatch, so the builder only appended it and proved it; build to hand-back took about 3 minutes. Picking the prepend mutation (D-03) targeted the one defect `verifyRetiredList` cannot catch.

**What didn't:** The qualify and scope-drift classifiers read backticked Go identifiers (test and helper names) in the Scope line and the Implementation Summary as file paths and refused three times (D-08). Write identifiers without backticks in those two sections.

**Worth knowing:** A list writer checked only by "the parsed ids match" accepts any reordering; only a byte-prefix check on a second run catches a prepend. In a rollback test, assert inside the failure hook that the write already happened (D-05), or a failure that fires before the write passes the byte check for the wrong reason. Bullet added to `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` under `assertion-passes-when-feature-is-dead`.

## Orientation

`internal/cleanup/retire_*`: `writeRetiredList` is the only writer of `do-work/archive/retired.md` (create or append), and `restoreTrackedFromHead` in `internal/gittransaction` undoes an append on a failed run; `retire_test.go` now covers both branches and both rollbacks.

## Timing

Observed 2026-12-04T09:14:25Z to 2026-12-04T09:35:10Z: 20m 45s total, 22m 59s attributed across 8 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 8m 04s | 2 |
| review | 5m 46s | 1 |
| builder-work | 3m 45s | 1 |
| exploration-preflight | 3m 01s | 1 |
| planning | 2m 12s | 2 |
| handback-merge | 11s | 1 |

Slowest stage: review / Gemini review and integrator verification, 5m 46s, outcome success.
