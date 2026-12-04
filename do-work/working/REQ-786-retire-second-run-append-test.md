---
id: REQ-786
title: 'Test pins that a second retire run appends to retired.md'
status: claimed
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

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28513 tokens, `slugged: partial`. Matches `assertion-passes-when-feature-is-dead` and `smoke-vs-characterization`.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: F4 (no test covers a second retire run appending to retired.md), quoted in UR-205*
