# Review: REQ-768 (three fixes in queue-mode `advance` from the 0.335.0 code review)

**Approve** — the three fixes work in the built CLI, and no pass I probed reports a wrong stop reason or claims at a full ceiling. **Overall: 94%.**
Route A | merge range `a6f4e805..f733b38b` (builder commits `92034ec0` tests, `51280c3b` fix)

One finding is worth fixing before the release: two other instruction files still describe a pass with no claim as either `wait` or `done` (F1). The other four findings are small.

## What is built

- A pass that stopped on a refusal (a hold, an unblock or a claim was refused) now has no `stop_reason`. Before, it said `done` while its member was still ready.
- A pass at a full ceiling (no free slot, so the pass may claim nothing) now reports the blocker of each member that selection excluded. It still claims nothing.
- A new test claims an explicitly named request with an unmet dependency on a replay.
- Step 1 of `skills/do-work/actions/work-selection-reference.md` has one sentence for the pass with no claim and no stop reason.

## Decisions I was asked to judge

- **D-01 (the blocker report past the bound applies at a bound of zero only): right.** I built the wider reading in the scratch copy. It fails exactly the two tests the builder named, because a pass that claims its one member would also report every sibling behind it and exit 1. The Constraints forbid that. The narrow rule still closes the defect: every pass that claims nothing now walks all its members (states P2, P4, P5 below), and only a pass that claims nothing can end a run. A pass that claims up to a bound above zero is never the end of the run, so the member behind the bound is named on a later pass. I see no better third option. One that reports past the bound without changing the outcome would need a new kind of finding, and the Constraints forbid a new finding code.
- **D-02 (a failed repository re-read in the hold loop also stops the claim loop): right.** Before, the claim loop ran with the hold check unfinished for the members behind the failure, so a member with an archive collision could be claimed. Stopping is the safer and simpler rule. I could not produce a failed re-read in the built CLI, so this is judged from the code only.
- D-03 (two cases in the refused-pass test) and D-04 (one comment in `result_model.go`) are sound and recorded.

## How I checked

All probes and mutations ran in a scratch copy of the tree at `f733b38b`. The repository working tree was not changed, other than this file.

1. Read the request, the user input (UR-198, the capture of the three fixes), the hand-back, the full diff, and `handleQueueAdvance` in full.
2. Built two binaries in scratch: the old code (`a6f4e805`) and the merged code (`f733b38b`). Ran 14 states against both with one script. The states that matter:

| State | Old binary | Merged binary |
| --- | --- | --- |
| P1 dirty ready member, `advance --fan-out 2` (review evidence F1) | exit 1, `refused`, stop `done` | exit 1, `refused`, stop empty, continuation kept |
| P1b archive collision plus dirt (refused hold) | stop `done` | stop empty |
| P1c the same dirt in the serial loop (no `--fan-out`) | stop `done` | stop empty |
| P1d blocked member whose check passes, plus dirt (refused unblock) | stop `done` | stop empty |
| P2 blocked member, ceiling filled by another claim (review evidence F3) | exit 0, `success`, stop `done`, no finding | exit 1, stop `done`, one `BLOCKED` finding for the member, nothing claimed; a second replay gives the same answer |
| P3 named member with unmet dependency on a replay (review evidence F2) | claimed, `explicit-req` | claimed, `explicit-req` |
| P4 full ceiling, one claimable member and one blocked member | exit 0, stop `wait`, `QUEUE-CAPACITY-PAUSED` | exit 1, stop `wait`, `BLOCKED` once plus `QUEUE-CAPACITY-PAUSED` |
| P5 `--fan-out 2`, both slots in use, third member depends on the first | exit 0, stop `wait`, `QUEUE-MEMBERS-IN-FLIGHT` | exit 1, stop `wait`, `DEPENDENCIES-UNMET` plus `QUEUE-MEMBERS-IN-FLIGHT` |
| P5b the same with `--fan-out 3` (ceiling not full) | exit 1, stop `wait`, both findings | the same as old |
| P6 one member in flight, the other member's claim refused | stop `wait`, `GIT-DIRTY-TARGET` plus `QUEUE-MEMBERS-IN-FLIGHT` | stop empty, `GIT-DIRTY-TARGET` only |
| P7 full ceiling, the claimable member has dirt | exit 0, stop `wait`, no claim attempt | the same as old |
| P9 last member finished | stop `done`, empty continuation | the same as old |
| P10 fresh untargeted `--fan-out` over an unfinished claim | stop `wait`, `QUEUE-UNFINISHED-CLAIMS-FIRST` | the same as old |

3. Ran the focused test script in the repository: both packages `ok`.
4. Ran `go test ./internal/lifecycleadvance/ ./internal/resultmodel/ -count=1`, `gofmt -l` and `go vet` in scratch: all clean.
5. Ran the three new tests against the old code in scratch. `TestRefusedPassReportsNoStopReason` (both cases) and `TestBlockedMemberIsReportedAtFullCeiling` fail there with `stop="done"`. The provenance test passes there, as the request expects. I did not repeat the builder's six mutation checks.
6. Ran four mutations of my own in scratch (see F2 and D-01).
7. Swept `skills/**` for other text that states what a pass with no claim means (`stop_reason`, the three `QUEUE-` codes, the phrases around `wait` and `done`), and for shell that reads the exit status of queue-mode `advance`. No shell does.

What I found unchanged: the claim order (the loop order is the same, and at a bound above zero the stop condition is the same as before), no claim at a bound of zero, each blocker reported once, and the existing tests (the diff only adds tests).

## Findings

### F1. Two other instruction files still give a pass with no claim only two outcomes — should-fix

- **Where:** `skills/do-work/actions/work-reference.md` line 436, and `skills/do-work/actions/work-finalization-reference.md` line 23.
- **Evidence:** `work-reference.md` says: "Two paths continue instead of rendering: a typed queue result that contains a committed claim, and a `wait` pass". Read alone, that sends a refused pass (no claim, no stop reason) to "render the composed summary, then stop". `work-finalization-reference.md` says to loop while the pass claims, that a `wait` pass is not the end, and what to do on `done`. It has no rule for the pass the CLI now returns in states P1, P6 and P8. Before this change the refused pass said `done`, so these texts covered every pass. Now the CLI returns a state they do not name. `fan-out-reference.md` lines 122 and 165 speak only of `wait` and stay true.
- **Risk:** an agent that follows the finalization text after an integration, and gets a refused pass, has no rule there and may run the session-end checkpoint and exit. Step 1 of the selection reference has the right rule, so the risk is a reader who does not go back to it.
- **Impact:** impact-rule-change → report only
- **Smallest fix:** key both places on the condition, not on a count. In `work-reference.md` line 436: "A pass continues instead of rendering when it holds a committed claim, or when it does not report `done`: a `wait` pass and a pass with no stop reason both follow `actions/work-selection-reference.md` Step 1." In `work-finalization-reference.md` line 23, after the `wait` sentence: "A pass with no claim and no stop reason was refused: follow Step 1."

### F2. Three rules in the diff survive a mutation — should-fix (small)

- **Where:** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go`, the claim loop of `handleQueueAdvance`; tests in `run_scope_capacity_test.go`.
- **Evidence:** each mutation below left the whole `lifecycleadvance` package green in scratch.
  - M1: a refused unblock does not set `stoppedEarly` (line 230). The built CLI is right today (P1d), but no test fails without the line.
  - M2: the claim loop does not stop on `stoppedEarly` (line 193). After a refused hold the loop would go on and could claim the members behind it. This is the rule D-02 widened.
  - M9: at a bound of zero the loop stops at the first claimable member (`break` in place of `continue`, line 213). A blocked member behind a claimable one would then get no finding on a `wait` pass. The built CLI is right today (P4).
- The three places where a failed repository re-read sets the flag also have no test. There is no cheap way to make a re-read fail in the middle of a pass, so I accept that.
- **Impact:** impact-negligible → report only
- **Smallest fix:** M1: one more row in the table of `TestRefusedPassReportsNoStopReason` (a member with `status: blocked`, `blocked_check: exit 0`, dirt in its file, named on the command line). M2: in the "hold refused" row add a second clean ready member and assert that `do-work/working/` is empty. M9 touches only `wait` passes and can stay as it is.

### F3. The new sentence is true; two small gaps for a reader who knows nothing else — note

- **Where:** `skills/do-work/actions/work-selection-reference.md` line 98, last sentence.
- **Evidence:** every pass I could produce with no claim and no `stop_reason` was a refusal (P1, P1b, P1c, P1d, P6, P8). The cited heading exists (`work-reference.md` line 299) and names "a dirty claim target", so the pointer fits. Two gaps. First, the sentence does not say what comes after the obstacle is cleared. The pass keeps its continuation (the test asserts it), so the answer is "replay the continuation", as the `wait` branch says in words. Second, the word "refused" is also the `outcome` value of a `done` pass that carries a blocker finding (P2 returns `outcome: refused` with `stop_reason: done`). The sentence keys on `stop_reason`, which is correct, so this is only a risk for a reader who keys on `outcome`.
- **Impact:** impact-negligible → report only
- **Smallest fix:** end the sentence with "…, and then replay the continuation."

### F4. A refused pass no longer names the claims in flight — note

- **Where:** `queue_commands.go` line 271 (`&& !stoppedEarly`).
- **Evidence:** in P6 and P8 the old binary said `wait` and listed the member in flight under `QUEUE-MEMBERS-IN-FLIGHT`, next to the refusal. The merged binary gives the refusal only. This is what the request asks for ("the refusal finding is the answer"), so it is not a defect of the build. Under `--fan-out` the ids are still in `queue_advance.capacity.owned_unfinished`. A targeted run without `--fan-out` has no `capacity`, so that pass says nothing about a build in flight.
- **Impact:** impact-negligible → report only
- **Smallest fix:** none in code. If wanted, one clause in the new sentence: "builds in flight still finish and integrate".

### F5. Two routine `wait` passes at a full ceiling now exit 1 — note

- **Where:** `queue_commands.go` lines 193 and 212 to 214.
- **Evidence:** P5 is the common one: a `--fan-out 2` run with both slots in use and a third member that depends on the first. Each replay at a periodic check went from exit 0, `success` to exit 1, `findings`, with a `DEPENDENCIES-UNMET` warning for the waiting member. P4 is the same with a blocked member. The Constraints allow this, and the result now matches the same run at a ceiling that is not full (P5b, unchanged). No shipped shell reads this exit status.
- **Impact:** impact-negligible → report only
- **Smallest fix:** none in code. Say it in the changelog entry: a full-ceiling pass now reports waiting and blocked members, so its exit status can be 1.

## Requirements checklist

- [x] No stop reason on a refused pass — delivered (P1, P1b, P1c, P1d, P6, P8; test fails on the old code).
- [x] `wait` and `done` keep their meaning on every other pass — delivered (P2, P4, P5, P7, P9, P10).
- [x] One sentence in Step 1 of the selection reference — delivered; true (F3).
- [x] A blocked member is reported at a full ceiling, with no claim — delivered at a bound of zero, narrowed by D-01, which I agree with.
- [x] Provenance replay test — delivered; passes on the real code. Its failure under the mutation is taken from the hand-back and not repeated.
- [x] Accepted findings F4 to F6 recorded — delivered in the request file, plus two code comments.
- [x] No new stop value, no new finding code — held.
- [x] Existing tests unchanged — held (the diff only adds tests, and the package passes).
- [x] A damaged queue file is one unavailable member; the fresh untargeted `--fan-out` refusal keeps `wait` — held (existing test passes; P10).
- [ ] Version and changelog entry — not in the merge range. This belongs to finalization, after this review.

P-A-U boxes: all three checked. Decisions D-01 to D-04 cover every choice visible in the diff.

## Acceptance testing

**Result: Pass** (stages covered: implementation and integration, in the built CLI and the package tests).

## Suggested additional testing

- Deployment: unassessed. The version, the changelog entry and the repository gate come at finalization.
- Add the two test rows named in F2 (refused unblock; a clean member behind a refused hold).
- A failed repository re-read in the middle of a pass (D-02) was not exercised. It needs a seam the code does not have, and I do not suggest adding one for this.

## Scores (on the record)

| Dimension | Score | Notes |
| --- | --- | --- |
| Requirements | 100% | Every requirement delivered; one narrowed by a recorded decision that the Constraints force |
| Code Quality | 93% | Small and readable; comments match the code; the bound-of-zero rule sits in two conditions |
| Test Adequacy | 85% | Red-green confirmed; three rules survive a mutation (F2) |
| Scope | 100% | Four files, all declared; decisions recorded |
| Risk | Low | A status contract that instruction files read; two restatements lag (F1) |
| Acceptance | Pass | Implementation and integration stages |

Overall: (100 + 93 + 85 + 100) / 4 = 94%.

### Follow-ups created

None (5 findings report only)

## Review

**Overall: 94%** | TIMESTAMP

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: `actions/work-reference.md` line 436 ("Two paths continue instead of rendering") and `actions/work-finalization-reference.md` line 23 give a pass with no claim only `wait` or `done`; neither names the refused pass with no stop reason that the CLI now returns — impact-rule-change → report only

**Minor findings:**
- F2: three rules in the claim loop survive a mutation with the package green (a refused unblock sets the flag; the claim loop stops after a refused hold; at a bound of zero a blocked member behind a claimable one is reported) — impact-negligible → report only
- F3: the new sentence in `actions/work-selection-reference.md` is true but does not say to replay the continuation after the obstacle is cleared; `outcome: refused` also appears on a `done` pass with a blocker finding — impact-negligible → report only
- F4: a refused pass no longer carries `QUEUE-MEMBERS-IN-FLIGHT`, so it does not name builds in flight (as the request asks; `capacity.owned_unfinished` still lists them under `--fan-out`) — impact-negligible → report only
- F5: a `wait` pass at a full ceiling with a waiting or blocked member now exits 1 (exit 0 before); allowed by the Constraints and equal to the same pass at a ceiling that is not full — impact-negligible → report only

**Acceptance:** Pass — implementation and integration stages: the three review states and eleven more reproduced against the old and the merged CLI in a scratch copy; focused tests and the package pass; deployment (version, changelog, repository gate) unassessed.
**Restatement sweep:** redefined `queue_advance.stop_reason` (empty on a pass a refusal stopped; "a pass with no claim is `wait` or `done`" no longer covers every pass) and the blocker finding of a pass at a full ceiling (reported at a bound of zero, exit status 1); stale restatements in `actions/work-reference.md` line 436 and `actions/work-finalization-reference.md` line 23 (F1); `actions/fan-out-reference.md` lines 122 and 165 agree
**Suggested testing:** 3 items
**Follow-ups created:** None (5 findings report only)

*Reviewed by review-work action*
