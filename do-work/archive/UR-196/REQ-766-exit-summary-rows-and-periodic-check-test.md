---
id: REQ-766
title: 'Exit summary rows for outside-scope and capacity pause, and a periodic-check test'
status: completed
created_at: 2026-12-02T12:29:01Z
user_request: UR-196
depends_on: [REQ-765]
related: [REQ-765]
batch: fan-out-run-scope-repair
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-02T13:17:29Z
  basis:
    - Route A
    - 2-file write set
    - 2 subsystems involved
    - 3 acceptance criteria
claimed_at: 2026-12-02T13:16:28Z
route: A
dispatch_at: 2026-12-02T13:17:31Z
builder_handback_at: 2026-12-02T13:19:32Z
integration_at: 2026-12-02T13:22:09Z
review_at: 2026-12-02T13:46:29Z
commit: 81200b6897056c9ddf656666ee67fe70fe8d5bd5
heavy_verified_at: 2026-12-02T13:46:57Z
heavy_verified_revision: 81200b6897056c9ddf656666ee67fe70fe8d5bd5
kb_status: pending
completed_at: 2026-12-02T13:47:14Z
release_at: 2026-12-02T13:47:14Z
---

# Exit summary rows for outside-scope and capacity pause, and a periodic-check test

## What

Add rows to the composed exit summary for requests left outside a run's scope and for a capacity pause, and add a test for the coordinator's periodic check.

## Detailed Requirements

- The Composed Exit Summary (Step 1) in `skills/do-work/actions/work-reference.md` gains a row that lists `queue_advance.outside_scope` (requests that are ready but were not members of the run), and a row for a run that stopped on `stop_reason: capacity-paused`, naming the unfinished claims.
- The rows cover every stop reason that exists after REQ-765, including the one REQ-765 adds for members still in flight.
- A test covers the coordinator's periodic check: it replays the run's continuation in the states the check can meet (builds still running, a freed slot, a request captured mid-run) and asserts that nothing outside the run is claimed and that a run with builds in flight is not reported as finished.

## Constraints

- Runs after REQ-765.
- Do not build with `do-work run --coordinate --fan-out`; use the serial run.

## Dependencies

Depends on REQ-765: the rows and the test use the stop reason that REQ-765 introduces.

## Builder Guidance

The exit-summary rows are instruction text; the periodic check itself is instruction text in `skills/do-work/actions/fan-out-reference.md`, not code. Where the test lives is the builder's choice.

## Open Questions

- [~] The coordinator's periodic check is a rule for the agent, not a command. What should "a coordinator periodic-check test" exercise? → **D-01**: Builder chose: the Recommended option, one Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation through the states a periodic check can meet. Reasoning: the replay is the only part of the check a program can run, and the two real failures it pins both happened there (a check that widened the run in 0.334.0, and a check that would have ended it during the builds). No contract check on the wording of the fan-out reference: a grep on prose fails on any honest rewording and passes on a wrong rule that keeps the words. Value: the test fails if a later change lets a periodic replay claim outside the run or report the end during a build. Risk: if the prose in the fan-out reference is later changed to tell the agent to run a fresh selection at a check, no test notices; the command still refuses that call while claims are unfinished. Reversible: a contract check can be added later.
  Recommended: a Go test in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` that replays the continuation in each state the check can meet, because that is the only part a program can run.
  Also: add a contract check in `_dev/tests/` that `fan-out-reference.md` still says the check replays the continuation and never runs a fresh selection; or both.

<!-- D-XX counter: last used D-09. Next decision: D-10. -->

## Red-Green Proof

**RED prompt/case:** Read the Composed Exit Summary rows in `skills/do-work/actions/work-reference.md` and search them for `outside_scope` and `capacity-paused`.
**Why RED now:** Neither term appears in that table at `539af142`, so a run that leaves requests outside its scope, or stops on a full ceiling, has no prescribed line in its exit summary.
**GREEN when:** Both rows exist and name the result fields they read, and the periodic-check test passes.
**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 25701 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes `do-work-cli` queue code; its newest bullet, family `per-call-counter-for-a-standing-limit`, records the 0.334.0 change this REQ repairs.

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Two rows, one headline and two corrected sentences in the exit summary; one sequence test with the existing helpers.
- [x] **[APPLY]:** Two files changed, as planned.
- [x] **[UNIFY]:** Checked the two files with git diff --stat on the merge range; the table keeps one header and rows 10 and 11 have five cells each; gofmt -l empty, go vet clean, git diff --check clean, no debug output.

## Addendum (2026-12-02)

The independent review of REQ-765 (the four fan-out run scope fixes) added one item for this REQ, because it sits in the section this REQ already edits:

- `skills/do-work/actions/work-reference.md`, Composed Exit Summary (Step 1), says "the only path that continues is one whose typed queue result contains a committed claim". That is no longer true: a pass that reports `capacity-paused` or `members-in-flight` claims nothing and the run continues. Correct that sentence together with the new rows.
- The stop reason REQ-765 added is `members-in-flight`, with the finding `QUEUE-MEMBERS-IN-FLIGHT`. It names the claims the run waits for: its own members still being built, and any claim of this checkout that an unclaimed member depends on.

Source: `do-work/runs/work-2026-12-02-123244/REQ-765-review.md`, finding F5.

## Full Context

See `do-work/user-requests/UR-196/input.md` for complete verbatim input.

*Source: do-work capture-request: fix F1 to F4 from the 0.334.0 code review of queue_commands.go as one REQ, and add exit-summary rows for outside_scope and capacity pause plus a coordinator periodic-check test as a second REQ*

## Triage

**Route: A** - Simple

**Reasoning:** Two known places: the Composed Exit Summary table in the work reference gets rows and one corrected sentence, and the run-scope test file gets one test that uses its existing helpers. No pattern has to be found and no production code changes. The capture-time estimate of substantive effort came from the open question, which is now decided.

**Planning:** Not required

## Plan

**Planning not required** - Route A: direct implementation.

*Skipped by work action*

## Decisions

- D-01: see Open Questions. The periodic-check test is one Go test that replays the continuation, with no contract check on the prose.
- D-02 DECIDE & STATE: one row (row 11) covers the three stop reasons that name unfinished claims: `capacity-paused`, `members-in-flight` and `unfinished-claims`. The reader's action is the same for all three: continue a claim, then replay the continuation. The trigger cell says where each reason keeps its ids.
- D-03 DECIDE & STATE: row 11 renders only when the session stops before the run has ended. A pass with one of these stop reasons is a wait in the loop, so in a normal run the row never appears.
- D-04 DECIDE & STATE: a finished run gets a headline of its own, `This run's requests are finished.`. The existing headlines all describe an empty or blocked queue, and a finished fixed-scope run can leave ready work in the queue (row 10). The first version keyed it on `scope-complete`; D-06 replaced that key.
- D-05 DECIDE & STATE: the test lives in `run_scope_capacity_test.go` beside the tests whose helpers it uses. It repeats single states that other tests cover, on purpose: its subject is the sequence a periodic check walks.
- D-06 DECIDE & STATE (after the review): the finished headline is keyed on where the run's members are, not on a stop reason or a run type. A run that returned a continuation leads with it when none of its members is left in `do-work/queue/` or `do-work/working/`. The review showed that a stop-reason key is false for a targeted run without `--fan-out` (it ends with no stop reason) and that a last-pass key is true before the last build is done. The section now routes every stop reason by three conditions: the finished rule, the wait rule of row 11, and "every other exit" with a neutral fallback headline, `This run has nothing more it can claim.`.
- D-07 DECIDE & STATE (after the review): a claim that recovery set aside belongs to row 9 alone. Row 11 does not render for it, so one request never gets two remedies.
- D-08 DECIDE & STATE (after the review): one phrase in `skills/do-work/actions/work-selection-reference.md` changed too, outside the two files of the plan. The `--continuous` bullet said "work that becomes ready after the run's first selection"; the code admits work that enters the queue after it. Row 10 states the same fact, so both were corrected together.
- D-09 DECIDE & STATE: no follow-up REQ for D-01. The choice is where a test lives, it changes nothing a user sees, and it is reversible. It is reported in the run's hand-back.

## Discovered Tasks

- A member that `no-claimable-member` leaves behind because its queue file is damaged (`INVALID-REQUEST`, `REQUEST-SNAPSHOT-STALE`) has no row in the Composed Exit Summary. Rows 2 to 5 cover the other reasons a request stays behind. impact-negligible → report only

## Implementation Summary

**What was done:** The Composed Exit Summary (Step 1 of the work reference) now reads the stop reason of a run that has a continuation. Row 10 lists the ready requests that were not members of the run (`queue_advance.outside_scope`). Row 11 is for a session that stops while the run still waits on unfinished claims: it covers `capacity-paused`, `members-in-flight` and `unfinished-claims`, lists the claims, and gives the saved continuation as the way back in. A run whose members are all finished gets its own headline, and an exit that no queue-state headline describes gets a neutral one. The sentence that said only a committed claim continues the loop is corrected. The `--continuous` bullet in the selection reference says which later work joins a run: work that enters the queue, not work that becomes ready. One new test walks a coordinator's periodic replay through its states and asserts that the replay never claims outside the run and never reports the end while a build is running.

**Files changed:**
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified, one phrase)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified)

**Merge range:** `de218d55..81200b68`, three merges of one branch (builder commits `7292f540` rows and test, `c548ccd4` review fixes, `99fbfa85` re-check fixes; merges `ab71d636`, `e8e53b1a`, `81200b68`)

*Written by the orchestrator from the builder hand-back (`do-work/runs/work-2026-12-02-123244/REQ-766-handback.md`)*

## Qualification

**Range:** `de218d55..81200b68` (three merges of the REQ branch: `ab71d636`, `e8e53b1a`, `81200b68`)
**Mechanical gates:** qualify ✓ satisfied on the first merge and again on the range through the second merge. Route A declares no write set, so there is no scope-drift check; the diff touches the two files the hand-back names and one phrase in the selection reference (Decision D-08).

**Requirement trace (orchestrator, read against the diff):**
- Row for `queue_advance.outside_scope`: row 10 of the Composed Exit Summary in `skills/do-work/actions/work-reference.md`, with the field as its trigger.
- Row for a run stopped on `capacity-paused`, naming the unfinished claims: row 11. Its trigger cell names `queue_advance.capacity.owned_unfinished` for `capacity-paused` and the place of the ids for the other two reasons.
- Every stop reason that exists after REQ-765 (the four fan-out run scope fixes): the opening paragraph routes all six by three conditions (Decision D-06). A run whose members have all left the queue and the working folder leads with the finished headline, which covers `scope-complete`. The three reasons that name unfinished claims (`capacity-paused`, `members-in-flight`, `unfinished-claims`) are a wait, and row 11 when the session stops anyway. Every other exit, which covers `nothing-selected`, `no-claimable-member` and a reason added later, leads with a queue-state headline or the neutral fallback.
- Periodic-check test: `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` replays the continuation with builds running, after a capture mid-run, after a freed slot and during the last build, and asserts each time that nothing outside the run was claimed and that the run was not reported as finished.
- Addendum: the sentence "the only path that continues is one whose typed queue result contains a committed claim" is replaced by one that names both continuing paths.

**Live flow:** the test drives the built CLI binary through `advance` and its continuation, the same call a coordinator makes at a check. The rows are instruction text; their reader is the agent that composes the exit summary.

**Judgment on the qualification warnings:** none reported.

*Qualified by work action*

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-02-123244/REQ-766-focused-test.sh` (the run-scope tests in `internal/lifecycleadvance`, with the new sequence test), run by `advance` as the focused probe; `go vet` and `go test ./internal/lifecycleadvance/ -count=1` on the builder branch before the first merge; `bash _dev/tests/shipped-package-reference-contract.sh` and `python3 _dev/tests/instruction-reading-volume.py` after each prose change; `bash _dev/tests/maintainer-verify.sh` from a detached checkout at each merge revision.
**Result:** ✓ Focused probe green. Repository gate exit 0 at each of the three merges, each on its first run: `ab71d636` (160s), `e8e53b1a` (153s), `81200b68` (147s). Both Go stages reported EXECUTING, not REUSED.

**Red-green validation (traced to the Red-Green Proof):**
- Rows: `grep -c 'outside_scope\|capacity-paused' skills/do-work/actions/work-reference.md` was 0 at `5a53bfa7` (release 0.334.1) ✗ → both terms are in the Composed Exit Summary table at `81200b68`, each with the result field it reads ✓.
- Periodic-check test: `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` ✓ on the current code. ✗ with `queue_commands.go` from `539af142` (release 0.334.0): `last build running: the run was reported finished with claims still in do-work/working/: [REQ-773]`. The builder and the independent reviewer each ran this red proof.
- The reviewer also ran three mutations of the current queue code (a replay that admits new work, no refusal of a fresh selection, no ceiling): the new test failed each time, and so did at least one older test.

**New tests added:**
- `TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild` in `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go`. It pins the sequence a coordinator's periodic check walks. It adds no failure class that an older test does not also catch (review finding F6); the REQ asked for it as one named place for that sequence.

**Heavy verification plan:**
- Planned once per merge commit, because the range between the merges holds run-artifact commits: `de218d55da1feac27c7e7b58402d17106eb3198d..ab71d636d11f1cb0ddc24f4be436b249ca4c8bc3` selects four lanes; `ad9d24de069c5181aee8d1dcbbbd7a7be0d4f29b..e8e53b1ad04117b5d3e4edff462d7e18e6386dfc` and `e8e53b1ad04117b5d3e4edff462d7e18e6386dfc..81200b6897056c9ddf656666ee67fe70fe8d5bd5` select `staged-skills` only. No uncertain coverage.
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`

*Verified by work action*

## Review

**Overall: 94%** | 2026-12-02T13:46:29Z

| Dimension | Score |
|-----------|-------|
| Requirements | 97% |
| Code Quality | 93% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

Reviewed range: `de218d55..81200b68`. One independent reviewer read it three times: the first review of `de218d55..ab71d636` scored 89%, the re-check of `ad9d24de..e8e53b1a` scored 93%, and the second re-check of builder commit `99fbfa85` scored 94%. Acceptance was Pass each time. The codes below are review findings. Full text and probe output: `do-work/runs/work-2026-12-02-123244/REQ-766-review.md`.

**Important findings:** none.

**Minor findings (each with its recorded impact token):**
- F1 Row 10 said a run builds only the requests that were ready when it started. The first selection takes every request in the queue, ready or not. FIXED: the row and the `--continuous` bullet in the selection reference say "entered the queue after" — impact-user-visible → report only
- F2 Two exit states had no true headline: `no-claimable-member` with ready work outside the run, and a targeted run without `--fan-out`, which ends with no stop reason. FIXED: the finished headline is keyed on where the members are, and a neutral fallback covers the rest (Decision D-06) — impact-user-visible → report only
- F3 Row 11 and the set-aside exception gave one request two remedies. FIXED: a claim that recovery set aside belongs to row 9 alone (Decision D-07) — impact-user-visible → report only
- F4 Row 11's remedy was not a line a person can type. FIXED: it gives the resume form of `actions/restart-with-parallel-handoff.md`, both sources of the continuation, and the fallback of naming the REQs — impact-user-visible → report only
- F5 The stop-reason names are kept by hand in four instruction files, and no test ties them to the `QueueStop` constants. PARTLY FIXED: the section now routes by condition, so a reason added later falls under "every other exit". The names themselves are still hand-kept. STILL OPEN — impact-negligible → report only
- F6 The new test pins no failure that an older test does not also pin. NOT CHANGED: the REQ asked for the test, and no assertion is vacuous — impact-negligible → report only
- F7, F8 (nits) One test comment claims more than its assertion proves, and one check pins a rule the test header does not name. NOT CHANGED — impact-negligible → report only
- F9 (nit, older than this diff) The pointer `actions/work.md` Step 1 → "Targeted mode" in the judgment paragraph matches no heading. STILL OPEN — impact-negligible → report only
- R1 (re-check) The finished headline could lead while the last member was still being built. FIXED by D-06 — impact-user-visible → report only
- R2 (re-check) The first fallback headline said requests were left when none was. FIXED: `This run has nothing more it can claim.` — impact-user-visible → report only
- R3 (re-check) `N` in the resume line was not explained. FIXED: it is the number after `--active-ceiling`, and a continuation without one drops `--fan-out N` — impact-user-visible → report only
- R4 (nit) The first wording left out a `--wave` run. FIXED as a side effect of D-06 — impact-negligible → report only
- S1 (second re-check) Decision D-04 and the Qualification trace in this file still described the first headline mapping. FIXED in this file: D-06 added, trace rewritten — impact-negligible → report only
- S2 (nit) "Finished" in the headline also covers a member that failed or was cancelled; no row of the table lists a failed member, the hand-back does. NOT CHANGED — impact-negligible → report only

**Acceptance:** Pass — stages covered: Implementation and Integration (the merged test through the built CLI, the red proof against the 0.334.0 queue code, three mutations, and CLI probes of the exit states). The rows are instruction text: the reviewer checked them against the code and the other reference files, not by running an agent through an exit. Deployment and Live acceptance: unassessed.
**Restatement sweep:** the wait rule for a stop reason that names unfinished claims now has one home, `skills/do-work/actions/work-selection-reference.md` Step 1; the exit summary points to it. Which later work joins a run ("enters the queue", not "becomes ready") agrees in row 10 and in the `--continuous` bullet. Swept `skills/` and `docs/`: no leftover copy of the old phrases.
**Suggested testing:** 1 item — after a real `--fan-out` run that leaves a captured request in the queue, read its exit summary and check that the outside-this-run section renders once and reads true.
**Follow-ups created:** None (15 findings report only)

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: de218d55da1feac27c7e7b58402d17106eb3198d
- Target revision: 81200b6897056c9ddf656666ee67fe70fe8d5bd5
- Planned once per merge commit (`de218d55da1feac27c7e7b58402d17106eb3198d..ab71d636d11f1cb0ddc24f4be436b249ca4c8bc3`, `ad9d24de069c5181aee8d1dcbbbd7a7be0d4f29b..e8e53b1ad04117b5d3e4edff462d7e18e6386dfc`, `e8e53b1ad04117b5d3e4edff462d7e18e6386dfc..81200b6897056c9ddf656666ee67fe70fe8d5bd5`); the first plan selects four lanes, the other two select `staged-skills` only
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — one changed test file under the do-work-cli subtree
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — three changed files under skills
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the do-work-cli subtree
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the do-work-cli subtree

## Heavy Verification Result

- Target revision: 81200b6897056c9ddf656666ee67fe70fe8d5bd5
- Execution revision: 81200b6897056c9ddf656666ee67fe70fe8d5bd5 (detached checkout)
- do-work-cli-integrations: exit 0, 72s, executed
- staged-skills: exit 0, 36s, executed
- updater: exit 0, 71s, executed
- installer: exit 0, 29s, executed
- The same four lanes also passed at the second merge `e8e53b1ad04117b5d3e4edff462d7e18e6386dfc` (70s, 31s, 68s, 28s).

## Lessons Learned

**What worked:** A short independent review of instruction text against the code. The reviewer ran its own probes through the built CLI and found a sentence that read well and was false: row 10 said a run builds only the requests that were ready when it started.
**What didn't:** The first wording described membership from memory of the design ("ready at the start"). The code freezes every request in the queue at the first selection, ready or not. A summary line that the agent prints as written has to be checked against the command's behaviour, not against the changelog.
**Worth knowing:** `queue_advance.outside_scope` is non-empty only on a replay of a `--fan-out` or targeted run without `--continuous`. A targeted run without `--fan-out` ends with an empty continuation and no stop reason, so the exit summary cannot key its headline on the stop reason alone. A claim that recovery set aside belongs to the set-aside section only.

## Orientation

Now the summary a run prints at its end can say three more true things: which ready requests were not part of the run, which unfinished claims hold a run whose session stops early, and that a fixed-scope run finished. It lives in the Composed Exit Summary of `skills/do-work/actions/work-reference.md`, which reads the stop reason from queue-mode `advance`. The shape of the system did not change.

Prime staleness check: `_dev/primes/prime-action-files.md` and `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` name neither the exit summary rows nor a stop reason; their paths still exist.

## Timing

Observed 2026-12-02T13:17:31Z to 2026-12-02T13:46:29Z: 28m 58s total, 27m 13s attributed across 2 events, 1m 45s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| review | 24m 49s | 1 |
| builder-work | 2m 24s | 1 |

Slowest stage: review / independent review, review fixes and two re-checks, 24m 49s, outcome success.
