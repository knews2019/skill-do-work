# REQ-767 review: member ids only, two stop values, fewer tests

**Verdict:** Accept. No blocker. Two should-fix findings (both are missing tests, not wrong code) and three notes.
**Score:** 88%
**Range reviewed:** `12c05bd6..c2fab5a4` (builder commits `bf7b3917` and `121222eb`), 9 files, 266 lines added, 415 removed.
**Reviewer:** independent session, one round, calibrated depth.

## Big picture

The code does what the request asks. A continuation now names members by id (`--run-member <id>`), each pass reads a member's state from the folders, and `stop_reason` is `wait` or `done`. I found no state where the new rule claims a member twice, ends a run while builds run, exceeds the ceiling, or loses a member from the result. A continuation written by the real 0.334.2 binary replays correctly in the new binary for a serial targeted run, a `--continuous` run and a UR fan-out run.

The weak point is test coverage of the one rule that replaced the `consumed` flag. That rule can be removed from the code and every test still passes.

Words used below:
- **open member**: a member with a record in `do-work/queue/` whose status is not `blocked-archive-collision` or `blocked-dependency-cycle`. Only an open member is examined by a pass.
- **held member**: a member whose queue record has one of those two statuses.
- **mutation check**: I changed one line in a scratch copy of the merged code and ran the whole `lifecycleadvance` test package. If the package still passes, no test pins that line.

## How I checked

- Read the request, the hand-back and the full diff.
- Ran `bash do-work/runs/work-2026-12-02-141517/REQ-767-focused-test.sh`: both packages `ok`.
- Extracted the pre-change tree (`git archive 12c05bd6`) into the scratchpad and built the old binary.
- Wrote a temporary `zz_review_probe_test.go` with 12 scenarios and ran it against the new code and the old code. Deleted it afterwards.
- Ran old-binary first passes and replayed their continuations with the new binary (the real upgrade path).
- Ran 9 mutation checks on a scratch copy of the merged tree (never on the repository).

## Findings

### F1. should-fix: no test pins the status rule that replaced the `consumed` flag (reproduced)

**Where:** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go:461-469` (`openQueueRecord`).

**Evidence:** Mutation check M2 replaced the two hold statuses in `openQueueRecord` with a value that never matches, so a held member counts as open again. The whole package passed (`ok ... 32.8s`). With that mutation the probe shows the real failure:

- First pass of `--fan-out 2` holds REQ-702 (archive collision) and two cycle members, and claims REQ-701. Correct.
- Replay during the build: `exit=1 outcome=findings`, phase `REQ-702:archive-collision-hold:refused`, finding `REQUEST-SNAPSHOT-STALE`.
- Replay after the build finished: `exit=1 outcome=refused stop="done"`, continuation not empty, forever. A refused hold also stops the claim loop, so a run with one held member could claim nothing on any replay.

The merged code is correct here (same probe: `exit=0`, `wait`, then `done` with an empty continuation). But the Builder Guidance asked to "check that a held member is skipped by its status once the flag is gone", and decision D-03 rests on it. `TestAdvanceQueueCommitsNestedArchiveCollisionAndCycleHolds` checks the hold itself and never replays.

**Smallest fix:** add a replay to that test, or one new test of about 15 lines: hold one member and claim another in the first pass, replay during the build (expect `wait`, exit 0, no `REQUEST-SNAPSHOT-STALE`), finish the claim, replay (expect `done` and an empty continuation).

### F2. should-fix: two kept behaviours lost their only test when `TestReplayDuringBuildWaitsInContinuousAndSerialRuns` was deleted (reproduced)

The request ordered the deletion, and the request also says each kept behaviour keeps "a test for each item that has one today". The deleted test was the only pin for two things:

- **F2a. A finished `--continuous` run returns an empty continuation.** Mutation M12 (`if !options.continuous && len(openPaths) == 0 && ...` at `queue_commands.go:303`) passes the whole package. The deleted test asserted this in its `idle` step. The fixed-scope case is still pinned by `TestFixedScopeRunLeavesNewlyCapturedRequestQueued` and `TestFinishedScopeEndsDespiteUnrelatedClaim`.
- **F2b. A stale serial continuation replayed during the last build keeps its continuation.** Mutation M11 (drop `&& len(queueResult.Claimed) > 0` from `serialLastClaim` at `queue_commands.go:302`) passes the whole package. The pass would report `wait` with an empty continuation, so the caller has nothing to replay. The deleted test asserted this in its `stale` step.

The merged code behaves correctly in both cases (probes U1 and U2 below).

**Smallest fix:** do not restore the test. Add about three assertion lines to the end of `TestContinuousRunAdmitsNewlyCapturedRequests` (finish all, replay, expect `done` and an empty continuation), and about four lines to `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` or `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` (replay the first continuation while the last claim is in `do-work/working/`, expect `wait` and a continuation that is not empty).

### F3. note: a held member has no finding and no phase, and the instruction text says it has one (reproduced)

**Where:** `skills/do-work/actions/work-selection-reference.md:98`, last sentence: "report each member still in the queue with the reason in its phase finding".

**Evidence:** probe, three explicit targets in one queue:

| Target status | exit | outcome | phases | findings |
|---|---|---|---|---|
| `pending-answers` | 1 | refused | `selection:refused` | `STATUS-NOT-PENDING` |
| `blocked` | 1 | refused | `selection:refused` | `BLOCKED` |
| `blocked-dependency-cycle` | 0 | success | none | none |

All three report `stop="done"`. The held member appears only in `excluded` (`STATUS-NOT-PENDING`). Exit-summary rows 4 and 5 trigger on the status, so the user still sees it. D-03 in the hand-back declares this for a member held before the run starts. The same is true on every replay after a hold.

This is not a dropped member. It is a sentence that points the reader at a place where the held member is not listed. The same sentence also misses the known open finding R3 of the REQ-765 review (a pass at a full ceiling stops before it reports a blocked member).

**Smallest fix:** one clause in that sentence: "with the reason in its phase finding, or in `excluded` when a hold set it aside".

### F4. note: three behaviour changes that the hand-back does not list (reproduced, each benign or better)

The request says "without changing what a run does for a user". D-03 names one visible change. The probes found three more, all in rare states. I judge none harmful.

- **F4a. A pre-held member no longer blocks the first pass.** `advance REQ-101 REQ-102 --fan-out 2` with REQ-101 already `blocked-archive-collision`: old code refused the whole pass (`REQUEST-SNAPSHOT-STALE`, nothing claimed). New code claims REQ-102. Better.
- **F4b. A claimed member that returns to the queue as `pending-answers` stays in the run.** `recover` writes that status when the REQ has an open question (`requeststate/state_apply.go:581-583`). Old code kept it "consumed": the run ended with `scope-complete`, exit 0, an empty continuation and no finding for it. New code reports it on every pass (exit 1, `selection:refused`), ends with `done`, and keeps the continuation. Better, and now the same as a `blocked` member.
- **F4c. A queue file that reuses the id of a finished member is held by the replay.** Old code ignored it. New code applies the archive-collision hold and commits it (`REQ-301:archive-collision-hold:success`). Any fresh run would do the same.

Also checked: a queue copy of a member that is still in `do-work/working/` is now examined, but selection excludes it (`ALREADY-CLAIMED`). It is reported and not claimed a second time.

**Smallest fix:** name F4a to F4c in the changelog entry, one line each.

### F5. note: wording of the sentence that replaced row 11

**Where:** `skills/do-work/actions/work-reference.md:434`: "**A session that stops before its run has ended does not render this summary.** After a handoff or a user stop on a `wait` pass, follow `actions/restart-with-parallel-handoff.md`".

The pointer is enough in content. Step 4 of the handoff action writes one `advance REQ-NNN` line per claim and the resume line with the full `continuation_argv`, warns against a bare `do-work run --fan-out N`, and covers a lost or empty continuation ("claimed work only"). That is everything the old remedy cell of row 11 held. No shipped file still cites row 11 or the heading `This run has not ended`.

Two small problems in the sentence:
- "After a handoff ... follow the handoff action" is circular. The handoff is that action.
- The first sentence covers every stop before the run ends. The second gives the route only for a stop on a `wait` pass. A session stopped right after a pass that claimed (builders running, `stop_reason` empty) is covered by the first sentence and not by the second.

**Smallest fix:** "A session that stops before its run has ended (a user stop, with builds running or on a `wait` pass) does not render this summary: it follows `actions/restart-with-parallel-handoff.md`, which writes one continue line for each claim and the resume command."

## Answers to the review questions

**Is the code correct?** Yes. For each state where the old flag and the new rule differ I ran old and new side by side:

| State | Old result | New result | Judgment |
|---|---|---|---|
| Member held before the run starts | whole pass refused, continuation never empty | skipped, rest claimed, continuation empties | better (D-03, F4a) |
| Member held in pass 1, then replay | skipped by flag | skipped by status | same |
| Claimed member back in queue as `pending` | reopened, claimed again when a slot is free | same | same (intended) |
| Claimed member back in queue as `pending-answers` | silently closed | reported, continuation kept | better (F4b) |
| Member in `working/` plus a stray queue copy | ignored | reported `ALREADY-CLAIMED`, not claimed | same outcome |
| Finished member plus a new queue file with its id | ignored | held as archive collision | benign (F4c) |
| Two queue files with one id | `DEPENDENCY-AMBIGUOUS`, not claimed | same | same |
| Unknown id in `--run-member` | n/a | `done`, empty continuation | fine |

Ceiling: the claim bound is still computed from the claims in `do-work/working/` before the loop, unchanged. No probe exceeded it.

**Does a 0.334.2 continuation replay?** Yes. Continuations produced by the old binary and replayed by the new one:
- U1, serial targeted (`REQ-501 REQ-502 REQ-503`, bound 1): claims the next member, the last claim empties the continuation, a stale replay during the last builds reports `wait` with a continuation, and after the last finish reports `done` with none. A request captured mid-run stayed queued.
- U2, `--fan-out 2 --continuous`: `wait` with `QUEUE-CAPACITY-PAUSED` at the full ceiling, admits and claims the captured request after a slot frees, `done` and empty at the end.
- U3, `UR-530 --fan-out 2` with one member held and one returned: the held one is skipped, the queued one is claimed, then `wait`.
- An explicit member behind an unmet dependency is still claimed as `explicit-req` on replay and `assigned_to` is cleared, from an old continuation and from a new one (D-02 holds).
- A pre-0.334.0 shape (four-value members, no `--active-ceiling`) still holds the ceiling.
- A cut-short legacy token, a non-id after `--run-member`, and one id in both shapes all return `ADVANCE-USAGE`, exit 2.

**Do the instruction files say what the code does?** Yes, with the two wording points in F3 and F5. Each changed sentence was read against the code. No removed stop value, no `--frozen-member`, and no row 11 reference is left in `skills/` outside the changelog and the dated lesson bullets. No script, test or other suite package reads `frozen_members`, the continuation tokens or `stop_reason`.

**Are the tests honest?** The new and renamed tests each pin a real failure. `TestSavedContinuationFromOlderReleaseStillReplays` uses a hand-written continuation; I compared it with real old-binary output and the shape matches. Gaps: F1 and F2. Two smaller observations, not findings:
- The provenance assertion added to `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` checks the reported value. Passing an empty provenance to the claim transition (mutation M3) passes the whole package. The old code had the same gap, so this is not new.
- `TestLegacyFanOutContinuationKeepsCeiling` now strips `--active-ceiling` from a `--run-member` continuation, a shape no release wrote. It still pins the bound-to-ceiling rule, and the real pre-0.334.0 shape works (probe above).

Mutation checks that tests did catch: removing `serialLastClaim` from the empty-continuation rule, not closing a member after a hold, not closing a member after a claim.

**Is anything too complex, or dead?** No dead code found; `go vet` is clean and every remaining helper has a caller. `openQueueRecord` and `queueRequestForID` are two lookups that differ on purpose (the first also finds a file that lost its id line), and the comments say so. The hand-back's count of deleted helpers is correct.

## Checked and found correct

- `--run-member <id>` is the only member token written; `--frozen-member` with four values still parses and only the id is read.
- `queue_advance.frozen_members` is a list of ids in first-selection order; the result model, its normalizer and its text renderer agree.
- `wait` is set in exactly three places (capacity pause, members in flight, the refusal) and each has its finding; every other pass that claims nothing is `done`.
- The refusal of a fresh untargeted `--fan-out` selection over unfinished claims is kept and tested (D-01).
- The two named tests are gone.
- Fixed scope and `outside_scope`, `--continuous` admission, foreign claims not counted, no end of run during builds, the member behind a failed repair, the damaged member file, the empty continuation of a finished fixed-scope run: each still has a test and each passes.
- The exit-summary table ends at row 10; rows 9 and 10 are cited correctly.
- The diff touches only the nine files in Scope.
- Not in this range, belongs to finalization: the version bump and the changelog entry.

## State of the checkout

The probe file is deleted. `git status --short` shows only this file.
