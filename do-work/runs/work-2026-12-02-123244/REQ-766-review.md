# Review: REQ-766 (exit-summary rows for work outside a run and for unfinished claims, and a periodic-check test)

**Approve (Pass)**: the two rows, the stop-reason routing, the corrected sentence and the test are all there, and the test is proven red on the old code. Four wording defects in the new prose are worth fixing before the release, none blocks it.
Route A | merge range `de218d55..ab71d636` (builder commit `7292f540`) | independent reviewer, quick scan, review only

## What's built

- The Composed Exit Summary in `skills/do-work/actions/work-reference.md` now routes all six stop reasons of queue-mode `advance`. Row 10 lists ready requests that were not members of the run. Row 11 lists unfinished claims when a session stops before its run has ended.
- The sentence that said only a committed claim continues the loop now names both continuing paths (the addendum from the REQ-765 review).
- One Go test replays a run's continuation through the states a coordinator's periodic check meets.

## Decisions / risks for you

- None that needs a decision. F1 to F4 are short text fixes in one section. Fixing them before the release costs less than a later text-only release.

## How I checked (facts I ran versus facts I only read)

**Ran:**

- R1. The new test in the repository: `go test ./internal/lifecycleadvance/ -count=1 -run 'PeriodicCheck'` passes (exit 0, 1.93s).
- R2. Red proof. I copied `skills/do-work/tools/do-work-cli` to my scratch directory and replaced **both** `queue_commands.go` and `result_model.go` with the versions from `539af142` (release 0.334.0). The old `result_model.go` compiles with the test, so I kept both old files. The test fails at `run_scope_capacity_test.go:752` with `last build running: the run was reported finished with claims still in do-work/working/: [REQ-773]`. This is the helper's check at line 718, hit on the tick at line 752.
- R3. Three mutations of the current `queue_commands.go` in the scratch copy, each run against the focused run-scope test set:
  - every replay admits new queue work: the new test fails at line 739. Two older tests also fail (`TestFixedScopeRunLeavesNewlyCapturedRequestQueued`, `TestFixedScopeReclaimsReturnedMemberAndItsGateRepair`).
  - the fresh-selection refusal is removed: the new test fails at line 760. `TestFreshFanOutSelectionRefusesOverUnfinishedClaims` also fails.
  - the ceiling is ignored: the new test fails at line 727. Seven older tests also fail.
  - on the old `539af142` code, six older tests fail next to the new one.
- R4. Probes through the built CLI in the scratch copy (throwaway test file, deleted):
  - P1. Serial loop (no `--fan-out`, no token), three pending requests: every pass claims one and returns an **empty** continuation and an empty `outside_scope`. The pass on the empty queue reports `nothing-selected`.
  - P2. Serial loop over a queue that holds only a dependency cycle: `scope-complete`, empty continuation, nothing claimed.
  - P3. `--fan-out 2` with REQ-812 depending on REQ-811: both are frozen as members, and REQ-812 is claimed after REQ-811 finishes.
  - P4. `--fan-out 2` with REQ-842 at `pending-answers` when the run starts: it is frozen as a member, and it is claimed by the replay after it flips to `pending`. It never appears in `outside_scope`.
  - P5. Targeted serial run `UR-820` (two members), a third request captured into the same UR mid-run: the pass that claims the last member returns `outside_scope=[REQ-823]` and an **empty** continuation. A replay of the older continuation returns `scope-complete`.
  - P6. `--fan-out 2`, one member blocked by a missing dependency, a new request captured mid-run: the replay returns `no-claimable-member`, exit status 1, `outside_scope=[REQ-839]`.
- R5. `gofmt -l` empty and `go vet ./internal/lifecycleadvance/` clean on the repository file. `python3 _dev/tests/instruction-reading-volume.py` exit 0. `bash _dev/tests/shipped-package-reference-contract.sh` exit 0. `git diff --check de218d55..ab71d636` clean.
- R6. Table cell count by script: the header and rows 1 to 11 each have six pipes outside code spans, so five cells. The only pipe inside a cell is the escaped one in row 3, which this diff did not touch.

**Read only (not run):** `handleQueueAdvance` and its helpers in `queue_commands.go`, the `QueueStop` constants in `result_model.go:538-545`, `work-selection-reference.md:71-98`, `work-finalization-reference.md:21-23`, `fan-out-reference.md:122-124,165,179`, `restart-with-parallel-handoff.md:76-77`, `_dev/primes/prime-action-files.md`, the REQ file and the hand-back. I did not run `maintainer-verify.sh` or the whole Go suite, as instructed.

## Answers to the review questions

**A. Prose correctness.**

- `outside_scope` (row 10). The field exists (`result_model.go:530`) and is filled on every pass by `readyRequestsOutsideScope` (`queue_commands.go:76`, `:537-549`): the selected (ready) requests that are not frozen members. It can be non-empty only on a **replay of a run without `--continuous`** that is `--fan-out` or targeted. A first selection freezes everything it selects, a `--continuous` replay admits everything it selects (`queue_commands.go:66-68`), and the serial loop never replays (P1). The refusal result always carries `[]` (`queue_commands.go:410`). The trigger cell is correct. The note and the remedy are not exact: see F1.
- Row 11 spellings. All three exist exactly: `capacity-paused`, `members-in-flight`, `unfinished-claims` (`result_model.go:539,540,544`). The ids are where the row says: `queue_advance.capacity.owned_unfinished` (`queue_commands.go:239`, also on the `QUEUE-CAPACITY-PAUSED` finding), the `affected_ids` of `QUEUE-MEMBERS-IN-FLIGHT` (`queue_commands.go:258-259`), and the `affected_ids` of `QUEUE-UNFINISHED-CLAIMS-FIRST` (`queue_commands.go:397,402`). The refusal also carries `capacity.owned_unfinished`.
- Completeness. `result_model.go` defines six stop reasons and the lead paragraph routes all six: `scope-complete` (own headline), `nothing-selected` and `no-claimable-member` (queue-state headline), and the three of row 11. None is unrouted. Nothing mechanical keeps this true: see F5.
- Contradictions with the other three files. None on the main paths. Two edge states disagree: `no-claimable-member` with ready work outside the run (F2), and the recovery set-aside exception (F3).
- "From its run manifest". The shipped instructions do record the continuation there for a `--fan-out` run: `fan-out-reference.md:124` ("the orchestrator copies the latest `continuation_argv` into the run manifest") and the `manifest.md` row at `fan-out-reference.md:179`. `restart-with-parallel-handoff.md:76` names two places: "the run manifest or the last queue-mode `advance` result". A run directory is mandatory only under fan-out, so a targeted run without `--fan-out` may have no manifest: see F4.
- "The serial loop". It reads correctly. The untargeted serial loop never returns a non-empty continuation (P1), which matches `work-selection-reference.md:96` ("has no continuation"). It does return a stop reason on a pass that claims nothing (`nothing-selected` in P1, `scope-complete` in P2), and the words "A run with a continuation" keep P2 away from the new headline, which is right. The run that returns a continuation without `--fan-out` is the **targeted** serial run, and that one is not routed: see F2, second part.

**B. Table integrity.** Pass (R6).

**C. Test quality.** Every assertion fails on some broken code (R2, R3), none is vacuous. The test repeats failures that older tests already pin: see F6.

**D. Requirements coverage.** All delivered: see the checklist.

**E. Instruction-file rules.** Cross-references use the same-package local path form. No shipped file cites a maintainer file. The stop-reason names are a hand-kept list in four files: see F5.

## Findings

No Important finding. No finding is `impact-critical`.

**Minor:**

- **F1. Row 10 tells the user that a run builds only requests "that were ready when it started". That is false.** Severity: Minor. Marking: **should fix** (best before the release, one phrase). `skills/do-work/actions/work-reference.md:432`, remedy cell, and the field cell "captured or made ready after this run fixed its members". Evidence, ran: a request that is in the queue but not ready at the first selection is frozen as a member and is built later (P3: dependency not met; P4: `pending-answers`). `freezeQueueMembers` freezes excluded requests too for a `--fan-out` or targeted run (`queue_commands.go:647-681`). So membership is "in the queue, or among the named targets, at the first selection", not "ready at the start". A request "made ready" later is normally a member, not outside. The agent prints this cell as written. Suggested fix: field cell `ready; entered the queue after this run fixed its members`; remedy `Nothing is wrong with them: a run builds only the requests its first selection took. Run do-work run to build them. …`. The older sentence at `work-selection-reference.md:71` ("work that becomes ready after the run's first selection") has the same slip and was not changed by this diff. — impact-user-visible → report only

- **F2. Two exit states have no headline that is true.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:416`. (a) The lead sends `no-claimable-member` to "the headline that matches the actual queue state". In P6 (ran) the pass reports `no-claimable-member` with `outside_scope=[REQ-839]`: a ready pending request exists, so none of the four headlines is true, and row 10 right below will say that ready requests exist. D-04 gave `scope-complete` its own headline for exactly this reason. (b) A targeted run without `--fan-out` ends its continuation on the pass that claims its last member (P5, and `queue_commands.go:292-295`). At its exit it has no stop reason, and it is not "the serial loop" as `work-selection-reference.md:96` defines it, so the lead gives it no headline. Suggested fix: add a headline for `no-claimable-member`, for example `This run cannot continue — N of its requests cannot be claimed.`, and let `This run's requests are finished.` also lead a targeted run whose last pass returned an empty continuation. — impact-user-visible → report only

- **F3. Row 11 and the recovery set-aside exception say different things.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:433` and `:435`, and the lead at `:416`. Read only. `work-selection-reference.md:98` says `members-in-flight` is never the end of the run, with one exception: when recovery set aside every claim it names, go to Step 10's exit. So in that case the run does end. Row 11 renders in that case under the heading `This run has not ended`, and its remedy says `Continue a claim with do-work run REQ-NNN`, while row 9 lists the same requests with the recovery verb (`do-work run-with-recovery` or `do-work cleanup`). The reader gets two remedies for one request. The lead also says such a stop reason "is not an exit at all", and no headline is prescribed when row 11 does render. Suggested fix: take "every named claim set aside by recovery" out of row 11's render condition and say that row 9 covers it, or add to row 11's remedy `A claim also listed under "set aside by recovery" follows that section's remedy.` Also say that row 11's heading is the headline when it renders. — impact-user-visible → report only

- **F4. Row 11's remedy is not something the user can type, and "from its run manifest" is right only for a fan-out run.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:433`, remedy cell. Read only, plus the test fact that a targeted run without `--fan-out` can report `members-in-flight` (`run_scope_capacity_test.go:684-687`). The run manifest holds the continuation only where a run directory exists, which is mandatory under fan-out only (`fan-out-reference.md:124,169,179`). The shipped resume form for a person is `do-work run --fan-out N, resuming this continuation:` followed by the argv (`restart-with-parallel-handoff.md:76`), and the same file names "the run manifest or the last queue-mode `advance` result" as the source. For `unfinished-claims` the result's own continuation is empty (`queue_commands.go:412`), so "waits and replays" in the closing sentence (`:437`) fits only when a saved continuation exists; `work-selection-reference.md:98` also allows naming the targets. Suggested fix: remedy `… then resume the run: do-work run --fan-out N, resuming this continuation: <the latest continuation_argv, from the run manifest or the last advance result>. With no saved continuation, name the REQs.` — impact-user-visible → report only

- **F5. The stop-reason names are a closed, hand-kept list with no fallback.** Severity: Minor. Marking: **report only**. `skills/do-work/actions/work-reference.md:416,433`. Ran: a search of `_dev/`, `docs/` and `skills/` finds the stop reasons only in four action files, the changelog and the CLI lessons file; no test ties the prose to the `QueueStop` constants. Row 11 is keyed on a condition ("names unfinished claims"), which is the right shape, but the lead names `nothing-selected` and `no-claimable-member` with no rule for a reason added later. The wait-and-replay rule is also stated three times in this one section (`:416`, `:435`, `:437`) on top of its home in `work-selection-reference.md:98`. Suggested fix: one clause, "any other stop reason leads with the queue-state headline", and keep one of the three restatements. — impact-negligible → report only

- **F6. The new test pins no failure that an older test does not already pin.** Severity: Minor. Marking: **report only**. `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go:700-771`. Ran (R2, R3): for the old code and for each of three mutations, at least one older test fails together with the new one. The REQ asked for this test and D-05 records that the overlap is on purpose: its subject is the sequence a check walks. Its one new state is "a free slot, a ready request outside the run, and a build still running" (line 752). No change needed. — impact-negligible → report only

**Nit:**

- **F7. One test comment claims more than its assertion proves.** Marking: **report only**. `run_scope_capacity_test.go:741-747`. "A freed slot is filled from the run's own members, never from the capture": frozen members are examined before any admitted request, so a replay that wrongly admitted REQ-779 would still claim REQ-773 here. The tick at line 752 is the one that proves "never from the capture" (a free slot and zero claims). Read only. — impact-negligible → report only
- **F8. The HEAD check at lines 724-731 pins a true rule that is not one of the two failures the test names.** Marking: **report only**. A capacity-paused pass writes nothing; the header comment could say so. Read only. — impact-negligible → report only
- **F9. Already there before this diff: `actions/work.md` Step 1 → "Targeted mode" does not exist.** Marking: **report only**. `skills/do-work/actions/work-reference.md:435` (unchanged words in an edited paragraph). Ran: no match for "Targeted mode" in `work.md` or `work-selection-reference.md`. — impact-negligible → report only

## Requirements Checklist

- [x] A row lists `queue_advance.outside_scope` (ready requests that were not members of the run): delivered, row 10 (`work-reference.md:432`). Wording slip: F1.
- [x] A row for a run stopped on `capacity-paused`, naming the unfinished claims: delivered, row 11 (`work-reference.md:433`).
- [x] The rows cover every stop reason that exists after REQ-765 (the four fan-out run scope fixes), including `members-in-flight`: delivered. All six are routed. Two edge states get a wrong or missing headline (F2), and the set-aside exception reads two ways (F3).
- [x] A test replays the continuation with builds running, after a freed slot and after a capture mid-run, and asserts that nothing outside the run is claimed and that the run is not reported finished: delivered and proven red (R2).
- [x] Addendum: the sentence "the only path that continues is one whose typed queue result contains a committed claim" is corrected: delivered (`work-reference.md:437`).
- [x] Addendum: `members-in-flight` and its finding `QUEUE-MEMBERS-IN-FLIGHT` are used: delivered (row 11 trigger).
- [x] Constraint "do not build with `--coordinate --fan-out`": met, the run manifest shows a serial targeted run.
- [x] Implementation Summary claims match the diff: two files, nothing else.

## Acceptance Testing

**Result: Pass** — stages covered: Implementation and Integration (the merged test run through the built CLI, the red proof, mutations and probes). Deployment and Live acceptance: not assessed. The rows are instruction text; I could check them against the code and the other reference files, but not by running an agent through an exit.

## Suggested Additional Testing

- After the release, read one real exit summary of a `--fan-out` run that left a captured request in the queue, and check that row 10 renders once and reads true.

## Scores (on the record, not the headline)

**Overall: 89%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 92% | Every bullet delivered; stop-reason coverage has two weak edge states (F2, F3) |
| Code Quality | 78% | One user-facing sentence is false (F1); three more wording defects (F2 to F4) |
| Test Adequacy | 88% | Red-proved, every assertion bites; adds a sequence, no new failure class (F6) |
| Scope | 100% | Two files, decisions D-02 to D-05 recorded, nothing extra |
| Risk | Low | Text and one test; no production code changed |
| Acceptance | Pass | Implementation and Integration stages |

## Follow-ups created

None (9 findings report only). I created nothing and changed no file except this one.

## Proposed `## Review` block for the REQ file (not written by me)

```markdown
## Review

**Overall: 89%** | 2026-12-02T13:29:28Z

| Dimension | Score |
|-----------|-------|
| Requirements | 92% |
| Code Quality | 78% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** F1 row 10 says a run builds only requests ready at its start, which is false (members are everything the first selection took) — impact-user-visible → report only. F2 no true headline for `no-claimable-member` with ready work outside the run, and none for a targeted serial run that finished — impact-user-visible → report only. F3 row 11 and the recovery set-aside exception disagree (heading, remedy, two rows for one request) — impact-user-visible → report only. F4 row 11's remedy is not typable and names the run manifest, which only a fan-out run must have — impact-user-visible → report only. F5 stop-reason names are a closed hand-kept list with no fallback and no test — impact-negligible → report only. F6 the new test pins no failure an older test does not pin — impact-negligible → report only.
**Acceptance:** Pass — stages covered: Implementation and Integration (focused Go test, red proof on `539af142`, three mutations, six CLI probes). Deployment and Live acceptance: unassessed.
**Restatement sweep:** nothing redefined (two new rows and one corrected sentence; no other file restates the exit-summary headings or the corrected sentence)
**Suggested testing:** 1 item
**Follow-ups created:** None (9 findings report only)

*Reviewed by review-work action*
```

## Re-check

**Approve (Pass), 93%**: the fix resolves F1 and F3 and the two states of F2 that I named. F4 is partly resolved. The new headline rules pick a false line in three rare end states (R1, R2), and the resume form leaves `N` unexplained (R3). All three are one-clause fixes and none blocks the release.

Range re-checked: `ad9d24de..e8e53b1a` (builder commit `c548ccd4`), two files: `skills/do-work/actions/work-reference.md` and `skills/do-work/actions/work-selection-reference.md:71`. The Go code and the test did not change in this range (`git diff --quiet ad9d24de e8e53b1a -- skills/do-work/tools` is quiet).

### What I ran this time

- C1. `python3 _dev/tests/instruction-reading-volume.py` exit 0. `bash _dev/tests/shipped-package-reference-contract.sh` exit 0. `git diff --check ad9d24de..e8e53b1a` exit 0. `go test ./internal/lifecycleadvance/ -count=1 -run 'PeriodicCheck'` ok.
- C2. Table cell count by script: the header (`work-reference.md:420`) and rows 9, 10 and 11 (`:431-433`) each have six pipes outside code spans, so five cells. Rows 10 and 11 hold no pipe inside a cell. Row 11's remedy cell now ends with plain guidance after the code span, which is the same shape as row 9's remedy cell.
- C3. New probes through the built CLI, in a scratch copy that I deleted afterwards:
  - PA. Targeted run with `--continuous` and no `--fan-out` (`UR-860 --continuous`, one member, one other ready request REQ-869 outside the targets). The first pass claims the member and returns a **non-empty** continuation. The replay after the member finished reports `nothing-selected`, empty continuation, `outside_scope=[]`.
  - PB. `--wave 0` with no `--fan-out` and no token: the first pass returns a continuation with two frozen members. The replay claims the last member and returns an empty continuation.
  - PC. `--wave 0 --fan-out 2`: same members, and the continuation carries `--active-ceiling 2`.
  - PD. Targeted run with two `REQ-` tokens and no `--fan-out`: the pass that claims the last member returns `stop_reason` empty and an empty continuation. The continuation holds `--dispatch-bound 1` and **no** `--active-ceiling`. An older continuation replayed during the last build reports `members-in-flight`.
- Read only: the new text against `work-selection-reference.md:74,96,98`, `work-finalization-reference.md:23`, `fan-out-reference.md:122,124,165` and `restart-with-parallel-handoff.md:76-77`.

### Status of the first findings

- **F1: resolved.** Row 10's field text (`work-reference.md:432`) and remedy are now true against the code: a request in `outside_scope` is one the first selection did not take, and a first selection takes every request in the queue (or among the targets), ready or not (first review, P3 and P4). `work-selection-reference.md:71` now agrees. No leftover copy of the old phrases in `skills/` or `docs/` (searched).
- **F2: resolved for both states I named, with two new edge states.** `no-claimable-member` with ready work outside the run now gets the fallback headline, which is true there. A targeted run without `--fan-out` that claimed its last member now gets `This run's requests are finished.`. New: R1 and R2.
- **F3: resolved.** Row 11 no longer renders for a claim that recovery set aside, row 9 alone carries it, and row 11's heading is the headline when it renders (`work-reference.md:435`). One small point, no change needed: the new sentence says the run has ended "when recovery set aside every claim the stop reason names" and cites Step 1. `work-selection-reference.md:98` states that exception for `members-in-flight` only. `work-finalization-reference.md:23` applies it to `capacity-paused` as well, so the files agree in effect.
- **F4: partly resolved.** The remedy is now the typable form of `restart-with-parallel-handoff.md:76`, it names both sources of the continuation, and it has the fallback of naming the REQs. The closing sentence (`:437`) now points to the selection reference. Open: R3.
- **F5 (report only): the missing fallback is resolved.** "Every other exit" plus the fallback headline routes any stop reason added later. The names are still a hand-kept list in four files with no test.
- F6 to F9: unchanged, report only, as agreed.

### New findings

- **R1. `This run's requests are finished.` can be chosen while the last member is not finished.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:416`, the arm "claimed the last member and returned an empty continuation". That arm is true at the moment of the last claim, before the build. Ran (PD, and P5 of the first review): the pass has an empty `stop_reason` and an empty continuation, so no later pass corrects it and row 11's trigger (a stop reason that names unfinished claims) cannot fire. Three states then get the finished headline falsely: the session stops during the last build; the last member's gate deferral puts it back in the queue (`work-selection-reference.md:96`: "the run ends with both in the queue"); recovery set the last member aside (row 9 lists it as still claimed). Read only for the last two. The words "that finished" guard against this only if the reader does not take the text after the colon as the definition. Suggested fix: `…or claimed the last member, returned an empty continuation, and that member has since left do-work/working/ and is not back in the queue.` — impact-user-visible → report only

- **R2. The fallback headline says requests are left when none is.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:416`, `The rest of this run's requests cannot be claimed.` The text picks it whenever no queue-state headline is true. Ran (PA): a targeted `--continuous` run that built everything ends on `nothing-selected`, not on `scope-complete`, and its last claim returned a non-empty continuation, so neither arm of the finished headline applies. With any ready request outside its targets, no queue-state headline is true, and the fallback then tells the user that the rest of the run's requests cannot be claimed. Nothing is left. Suggested fix, smallest: make the fallback neutral, for example `This run has nothing more it can claim.`, which is true in every state that reaches it. — impact-user-visible → report only

- **R3. `N` in the resume form is not explained, and a targeted run without `--fan-out` has no value for it.** Severity: Minor. Marking: **should fix**. `skills/do-work/actions/work-reference.md:433`, remedy cell. The paragraph above the table (`:418`) defines `N` as "the count" for headings, so an agent may write the number of unfinished claims after `--fan-out`. `restart-with-parallel-handoff.md:76` defines it: the number after `--active-ceiling` in the continuation. Ran (PD, PA): the continuation of a targeted run without `--fan-out` has no `--active-ceiling`, and such a run can reach row 11 (`members-in-flight` in PD). Writing `--fan-out N` there would also change the run's mode. The handoff file has the same gap, and it was there before this diff. Suggested fix: add to the guidance after the code span `N is the number after --active-ceiling in the continuation; when it has none, the run had no --fan-out: write do-work run, resuming this continuation: … (forms: actions/restart-with-parallel-handoff.md Step 4)`. — impact-user-visible → report only

- **R4 (nit). The finished headline names "a `--fan-out` or targeted run", but a `--wave N` run without either also has a fixed scope and a continuation.** Marking: **report only**. `skills/do-work/actions/work-reference.md:416`. Ran (PB). The words follow `work-selection-reference.md:96`, which has the same narrowing and was not changed here. A finished `--wave` run falls to the queue-state headlines, which are normally true, so nothing false is printed in the common case. — impact-negligible → report only

### Answers to the three re-check questions

1. F1 resolved, F2 resolved with R1 and R2 as new edge states, F3 resolved, F4 partly resolved (R3). I found no new disagreement with `work-selection-reference.md` Step 1, `work-finalization-reference.md` Step 10, `fan-out-reference.md` or `restart-with-parallel-handoff.md` beyond R3.
2. The finished headline is never chosen for the serial loop or for a `--continuous` run: the serial loop is not a `--fan-out` or targeted run, and a `--continuous` run never reports `scope-complete` and never empties its continuation on a claim (PA; `queue_commands.go:268,292`). It can be chosen falsely for a targeted run without `--fan-out` whose last member is left unfinished (R1). The fallback is chosen only when no queue-state headline is true, so the two never compete; it is false for a finished targeted `--continuous` run (R2). `N` is not explained (R3).
3. Table integrity and all three checks pass (C1, C2).

### Scores after the fix

**Overall: 93%** — verdict **Pass (Approve)**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 95% | Every bullet delivered; headline routing has rare false edges (R1, R2) |
| Code Quality | 88% | F1 and F3 fixed; three one-clause defects left (R1 to R3) |
| Test Adequacy | 88% | Unchanged |
| Scope | 100% | The fix stayed in the section plus the one phrase it had to align |
| Risk | Low | Text only |
| Acceptance | Pass | Implementation and Integration stages |

### Updated proposed `## Review` block for the REQ file (not written by me)

```markdown
## Review

**Overall: 93%** | 2026-12-02T13:35:54Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 88% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** First review F1 (row 10 wording) and F3 (row 11 against the recovery set-aside exception): fixed in `c548ccd4`. F2 (missing headlines): fixed for the two named states. F4 (row 11 remedy): partly fixed. Open after the re-check: R1 `This run's requests are finished.` can be chosen while the last member of a targeted run without `--fan-out` is unfinished — impact-user-visible → report only. R2 the fallback headline says requests are left for a finished targeted `--continuous` run — impact-user-visible → report only. R3 `N` in row 11's resume form is not explained and has no value for a run without `--fan-out` — impact-user-visible → report only. F5 stop-reason names are a hand-kept list with no test — impact-negligible → report only. F6 the new test pins no failure an older test does not pin — impact-negligible → report only.
**Acceptance:** Pass — stages covered: Implementation and Integration (focused Go test, red proof on `539af142`, three mutations, ten CLI probes across both passes). Deployment and Live acceptance: unassessed.
**Restatement sweep:** nothing redefined (two new rows, new headlines and one corrected sentence; the one restatement of the membership rule, `work-selection-reference.md:71`, was aligned in the fix)
**Suggested testing:** 1 item
**Follow-ups created:** None (9 open findings report only: R1 to R4 and F5 to F9)

*Reviewed by review-work action*
```

## Re-check 2

**Approve (Pass), 94%**: R1, R2 and R3 are resolved, R4 is resolved as a side effect, and I found no new false statement in the shipped text. One record in the REQ file is now out of date (S1). This is my final read of the prose.

Change re-checked: builder commit `99fbfa85`, merged at `81200b68`. One file, `skills/do-work/actions/work-reference.md`, lines 416 and 433.

### What I ran

- `python3 _dev/tests/instruction-reading-volume.py` exit 0. `bash _dev/tests/shipped-package-reference-contract.sh` exit 0. `git diff --check e8e53b1a..81200b68` exit 0.
- Table cell count by script: the header (`:420`) and rows 10 and 11 (`:432`, `:433`) each have six pipes outside code spans, so five cells. No pipe inside a cell, and every code span is closed.
- No new CLI probe. Every state below is judged against probes already recorded above (P1, P2, P4 and P5 of the first review, PA to PD of the re-check) and against `queue_commands.go` as read.

### Status

- **R1: resolved.** The finished headline now reads the members' location, not the last pass. A member still being built, back in the queue, set aside by recovery, held for heavy lanes or held by the archive-collision guard is in `do-work/queue/` or `do-work/working/`, so the headline stays off in each of those states.
- **R2: resolved.** `This run has nothing more it can claim.` is true in every state that reaches it, including the finished targeted `--continuous` run of probe PA (which now gets the finished headline anyway) and a targeted run stopped during its last build.
- **R3: resolved.** The guidance in row 11 defines this `N` as the number after `--active-ceiling` and drops `--fan-out N` when the continuation has none. This matches `restart-with-parallel-handoff.md:76` and the code, which writes `--active-ceiling` only for a run with a ceiling (`queue_commands.go:702-704`). The form without `--fan-out` is allowed by `work-selection-reference.md:74`.
- **R4: resolved.** "A run that returned a continuation" covers a `--wave N` run (PB) and a `--continuous` run (PA), and leaves out the serial loop, which never returns one (P1, and P2 for the cycle-only queue).

### Answers to question 2

- **True by rule but false in fact: I found no such state.** A member is always in the queue, in `do-work/working/` or in the archive, so "none is left in the first two" means every member reached a terminal state.
- **A member that failed or was cancelled and archived:** the rule picks the finished headline. "Finished" is true in the plain sense, and the headline does not claim success. See S2.
- **A member claimed by another writer label:** it sits in `do-work/working/`, so the rule keeps the finished headline off although the command reports `scope-complete` (a foreign claim is not counted, `queue_commands.go:310-318`). The session then leads with a queue-state headline or the neutral fallback. Both are true. The rule is the more careful of the two, and nothing false is printed.
- **Order against the queue-state headlines:** clear. The finished rule comes first, and the next rule starts with "Every other exit", so an untargeted `--fan-out` run that emptied the queue leads with the finished headline and nothing competes.
- **A frozen member that never became claimable** (for example one still at `pending-answers`, P4): it is left in the queue, so the headline is off and the matching row lists it. This is more exact than the first version.

### New findings

- **S1. The REQ file still describes the first headline mapping.** Severity: Minor. Marking: **should fix** (a record, not shipped text; fix it before the REQ is archived). `do-work/working/REQ-766-exit-summary-rows-and-periodic-check-test.md:116` (D-04: "`scope-complete` gets a headline of its own") and `:143` (Qualification: "the opening paragraph of the section maps all six. `scope-complete` has its own headline, `nothing-selected` and `no-claimable-member` use the queue-state headlines"). Ran: `scope-complete` and `nothing-selected` no longer appear by name anywhere in `work-reference.md`. The section now routes them by condition: the finished rule, the wait rule of row 11, and "every other exit". The requirement "the rows cover every stop reason" is still met, because every stop reason falls under one of the three conditions. Suggested fix: add one decision line (D-06) that says the headline is keyed on where the members are, and update the Qualification bullet to the three conditions. — impact-negligible → report only

- **S2 (nit). "Finished" also covers a member that failed or was cancelled.** Marking: **report only**. `skills/do-work/actions/work-reference.md:416`. Read only. No row of the table lists a failed member, so the exit summary alone does not show the failure; the end-of-run hand-back (`actions/work.md` Progress Reporting) is where it is reported. No change needed. — impact-negligible → report only

### Final scores

**Overall: 94%** — verdict **Pass (Approve)**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 97% | Every bullet delivered; stop reasons are routed by condition |
| Code Quality | 93% | No false statement found in the shipped text; the REQ record lags (S1) |
| Test Adequacy | 88% | Unchanged: red-proved, adds a sequence and no new failure class (F6) |
| Scope | 100% | Both fixes stayed in the section |
| Risk | Low | Text and one test |
| Acceptance | Pass | Implementation and Integration stages; Deployment and Live acceptance unassessed |

### Final proposed `## Review` block for the REQ file (not written by me)

```markdown
## Review

**Overall: 94%** | 2026-12-02T13:38:45Z

| Dimension | Score |
|-----------|-------|
| Requirements | 97% |
| Code Quality | 93% |
| Test Adequacy | 88% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** F1 to F4 of the first review and R1 to R4 of the re-check are fixed in `c548ccd4` and `99fbfa85`. Open: S1 the REQ's D-04 and Qualification trace describe the first headline mapping — impact-negligible → report only. F5 stop-reason names are a hand-kept list with no test — impact-negligible → report only. F6 the new test pins no failure an older test does not pin — impact-negligible → report only.
**Acceptance:** Pass — stages covered: Implementation and Integration (focused Go test, red proof on `539af142`, three mutations, ten CLI probes). Deployment and Live acceptance: unassessed.
**Restatement sweep:** nothing redefined (two new rows, new headlines and one corrected sentence; the one restatement of the membership rule, `work-selection-reference.md:71`, was aligned in `c548ccd4`)
**Suggested testing:** 1 item
**Follow-ups created:** None (7 open findings report only: S1, S2 and F5 to F9)

*Reviewed by review-work action*
```
