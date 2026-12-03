## Review: REQ-771

**Approve** — the code does what the REQ asks, and every new test fails on the old code and passes on the new code. Some user-facing text still explains `outside_scope` and `--fan-out` the old way.
Route B | merge range `7df91f73..d033620b` (builder commits `4afd785f` RED, `671b3fd1` GREEN, `f2dea356` reading-volume allowance)

### What's built
- Queue-mode `advance` sets one `fixedScope` value at parse time. That value picks the selector, decides the fresh-selection refusal and ends the continuation. `--wave` and `--simple` runs now freeze only what their filter selected, and they reach `done`.
- `dispatchOrder` puts repository-gate repairs first in every run shape. A fresh `UR-` run folds in another UR's repair by the same rule a replay uses. Selection holds a `gate_deferred` parent that a `REQ-` token names. `holdDeferredParents`, `FoldedGateRepairs`, `gateRepairsByDeferredParent`, the `--dispatch-bound`/`--frozen-member` parsing, the `continuation` field, the dead guard and `appendQueueFailure` are all gone. Non-test Go: net −99 lines.
- Still missing: the sweep left three restatements of the old rules. The worst one is the exit-summary reason for `outside_scope` (F1 below).

### Decisions / risks for you
- **D-02 changes what `do-work run --fan-out` covers. This was accepted in the REQ, but here is its visible effect.** Before, an untargeted `--fan-out` run froze requests that waited on a dependency and claimed them once they were ready. Now it freezes only the requests that are ready at the first selection. A scratch probe confirmed this. With queue A plus B (`depends_on: [A]`), `advance --fan-out 2` claims A. The replay after A finishes says `stop_reason: done` with `outside_scope: [REQ-B]`. The plain serial loop would have built B in the same run.
  - Value: one rule ("a targeting token owns what it names"), which removes the `--wave`/`--simple` freeze bug.
  - Risk: an untargeted `--fan-out` run now ends after the first ready layer. The user has to start `do-work run --fan-out` again for each dependency layer, and the exit summary gives the wrong reason (F1).
- D-03/D-14: the plain serial loop now commits a `blocked-archive-collision` hold on any colliding queue record. The input did not name this change, but the orchestrator accepted it, it can be reversed, and it matches the documented status.

### Findings

**Important:**
- F1 · `skills/do-work/actions/work-reference.md:432` (row 10 of the composed exit summary) still says an `outside_scope` request is "ready; entered the queue after this run fixed its members". After D-02 and D-10, `outside_scope` also holds requests that were in the queue at the start but waited on a dependency, and the ready repair of a deferred parent that is not a run member. The same framing restates the old contract in `skills/do-work/docs/work-guide.md:156` ("A REQ you capture while it runs waits for the next run"; "`--fan-out` picks *how many at once*"), `skills/do-work/actions/work-selection-reference.md:70` ("It changes *how many* of the selected set run at once, never *which*"), `skills/do-work/actions/work-selection-reference.md:96` ("A REQ captured mid-run appears in `queue_advance.outside_scope`") and `skills/do-work/actions/fan-out-reference.md:118` ("`--fan-out` changes only how many run at once, never which"). After `do-work run --fan-out` over a dependency chain, the user is told the dependent "entered the queue after" the run, which is false. Fix: reword the row-10 reason to "ready; not a member of this run's first selection". In the four restatements, say that an untargeted `--fan-out` run covers only the requests that are ready at its first selection, and that its dependents wait for the next run. — impact-user-visible → report only

**Minor:**
- F2 · `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:242` still says "The work action consumes typed `gate_deferral` evidence to suppress the parent locally, widen the repair closure across URs". That is the session-state rule Q6 removed. Fix: replace that part of the sentence with "the parent's `depends_on` holds it, and queue-mode `advance` claims the repair first". — impact-negligible → report only
- F3 · `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go:507-508` (comment on `QueueAdvanceResult`) still says options "are retained separately from the dispatch bound so replay can observe, project frozen membership, then bound". A continuation no longer carries a dispatch bound. The fixture at `result_model_test.go:220` and `:231` formats `--dispatch-bound 1`, an argv shape that now fails with `ADVANCE-USAGE`. Fix: reword the comment to "a replay re-observes, projects the members, then claims within the ceiling", and use `--run-member REQ-501` in the fixture. — impact-negligible → report only
- F4 · `next UR-NNN` now lists another UR's repository-gate repair when a gate-deferred member of that UR depends on it. A probe confirmed this: `next UR-310` selects `REQ-511` of UR-510. This follows Q3, because `appendFoldedGateRepairs` is shared, but `## Decisions` records it only for the `advance` replay (D-10), and the input names only `advance`. Fix: add one line to `## Decisions` that the fold applies to `next` as well. — impact-negligible → report only
- F5 · `skills/do-work/actions/restart-with-parallel-handoff.md:76` writes the fixed-scope resume line as `do-work run --fan-out N, resuming this continuation:`, with "N is the number after `--active-ceiling`". After Q1, an untargeted `--wave` run also returns a continuation, and it has no `--active-ceiling`, so N is undefined. A targeted serial run has had the same gap since REQ-770. Fix: drop `--fan-out N` from the line when the continuation has no `--active-ceiling`. — impact-negligible → report only
- F6 · D-03/D-14 (the plain serial loop holds archive collisions) is a behavior change that the UR-200 input does not name. The batch constraint puts such changes out of scope. The change is recorded with a reason and can be reversed, so this is only a traceability note. Fix: none needed if the maintainer keeps D-14. Name it in the changelog entry (the proposed entry already does). — impact-negligible → report only

**Nit:**
- F7 · `skills/do-work/actions/work-selection-reference.md:96` defines the serial loop as "a run with no targeting token, no `--fan-out` and no `--wave`". `do-work run --continuous` alone also keeps a continuation, because `fixedScope` includes `--continuous`. The gap existed before this REQ. Fix: add "and no `--continuous`". — impact-negligible → report only

### Requirements Checklist

- [x] Q1 one scope rule: delivered. `fixedScope` is set in `parseQueueAdvanceOptions` (`queue_commands.go:593`) and read by the selector choice, the refusal and the continuation end. `freezeQueueMembers` keys on targeting (D-02, the reviewer's note in Q1). The `next_selection.go` default limit is reached through the `Select`/`SelectUnbounded` choice (D-07). `--simple` and `--wave` freeze only selected REQs and reach `done`, as the RED/GREEN test and a probe show.
- [x] F1 repair first: delivered. A stable sort in `dispatchOrder` lifts `PriorityRepositoryGateRepair` records among the ready open members. Blocked members keep their slots.
- [x] Q2: delivered. `holdDeferredParents` is gone, and `dependenciesBinding := !explicit || gate_deferred` (`next_selection.go:248`). The estimate-totals test still passes.
- [x] Q3 (closes F2): delivered. The fold reads `depends_on` plus `gate_deferred` plus `repository_gate_repair` from the snapshot, and `gateRepairsForMembers` requires `gate_deferred`. The REQ-770 D-07 and D-10 tests pass.
- [x] Q4: delivered. Both old shapes fail with `ADVANCE-USAGE`, with no commit and no claim. D-09 sends one old shape to `ADVANCE-GATE-USAGE`. It changes nothing and is recorded.
- [x] Q5: delivered. The guard, the rebuilt struct, the `continuation` field and `appendQueueFailure` are gone, and the grep finds none of them in non-test Go.
- [ ] Q6 prose trim plus sweep: partially delivered. The named sites were trimmed, plus three more. F1, F2 and F3 remain as restatements of the removed or changed rules.
- [x] Constraints: slot filling kept. `openQueueRecord` and `queueRequestForID` are both kept. `TestMixedExplicitAndURTargetsKeepCallerAnchorsAndPriorityEachExpansion` and `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` pass unchanged. No graph-depth tiebreak was added, and no lock or lease. Every new mode check has a D-entry.

### Acceptance Testing

**Result: Pass** (implementation and integration stages, in a detached scratch worktree at `d033620b`, since removed)
- `go test -count=1 ./internal/lifecycleadvance/ ./internal/nextselection/ ./internal/resultmodel/` exited 0 (41s).
- RED check at `4afd785f`: all four new tests fail on the old code, every subtest included.
- `go vet` is clean and `gofmt -l` is empty on both packages. The deletion grep is empty.
- Scratch probes that are not in the suite:
  - (a) An untargeted `--fan-out 2` run over a chain A→B ends `done` with B in `outside_scope`. This confirms the D-02 risk and F1.
  - (b) The plain serial loop holds a colliding record, claims the other one and returns an empty continuation, as D-03/D-14 describe.
  - (c) `next UR-310` selects the foreign repair (F4).
  - (d) In a `--wave 0 --fan-out 1` run whose member is gate-deferred, the replay admits and claims the repair, and the parent is claimed after the repair is archived. No loop and no red-gate claim.
- No run shape was found that loops forever, claims against a red gate, or drops a member without telling anyone.

### Suggested Additional Testing
- Integration: the repository gate `_dev/tests/maintainer-verify.sh` was not run by this review. It is running elsewhere.
- Edge case: replaying a 0.335.3 continuation whose first token is a `REQ-` that is already archived. D-09 was checked only by hand. Confirm the result is a refusal and not a projected success that an agent could read as progress.
- Deployment: unassessed. Install the released CLI and confirm that this run's own saved continuation, re-issued without `--dispatch-bound` (D-15), replays.
- Live acceptance: unassessed. Run `do-work run --fan-out 2` on a queue with a dependency chain and read the exit summary's row-10 wording (F1).

### Scores (on the record — not the headline)

**Overall: 89%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 90% | Q6 sweep partial (F1–F3) |
| Code Quality | 92% | Small, clear deletions; comments state the one rule |
| Test Adequacy | 88% | RED verified; D-04 retargets drop untargeted coverage; D-09 untested |
| Scope | 88% | Four files added with reasons (D-13); D-14 behavior outside the input |
| Risk | Low | D-02 narrows untargeted `--fan-out` coverage (accepted) |
| Acceptance | Pass | Package tests, RED replay and four probes |

### Follow-ups created
None (7 findings report only)

---

Proposed block for the REQ file:

```markdown
## Review

**Overall: 89%** | <TIME>

| Dimension | Score |
|-----------|-------|
| Requirements | 90% |
| Code Quality | 92% |
| Test Adequacy | 88% |
| Scope | 88% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: `skills/do-work/actions/work-reference.md:432` exit-summary row 10 still gives the reason for `outside_scope` as "entered the queue after this run fixed its members". After D-02 and D-10 it also holds dependents that were in the queue at the start and a non-member's repair. The same old framing is in `docs/work-guide.md:156`, `work-selection-reference.md:70`, `:96` and `fan-out-reference.md:118` ("never which"). — impact-user-visible → report only

**Minor findings:** F2 `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:242` still restates session suppression and the repair closure — impact-negligible → report only; F3 `internal/resultmodel/result_model.go:507-508` comment and `result_model_test.go:220,231` fixture still use the dispatch bound — impact-negligible → report only; F4 `next UR-NNN` now folds a foreign repair, but `## Decisions` records it only for the `advance` replay (D-10) — impact-negligible → report only; F5 `skills/do-work/actions/restart-with-parallel-handoff.md:76` resume line assumes every continuation has `--active-ceiling` — impact-negligible → report only; F6 the D-14 serial-loop collision hold is a behavior change the input does not name (recorded) — impact-negligible → report only; F7 (nit) `work-selection-reference.md:96` serial-loop definition omits `--continuous` — impact-negligible → report only
**Acceptance:** Pass — implementation and integration stages: three package suites green, the four RED tests fail at `4afd785f`, and four scratch probes (fan-out chain, serial collision hold, `next UR-` fold, wave-run deferral) behave as recorded
**Restatement sweep:** redefined `fixedScope` (which runs keep a continuation), `--dispatch-bound`/`--frozen-member` removal, session suppression and repair-closure sets removed, untargeted freeze ownership (D-02), `outside_scope` contents, explicit deferred-parent hold; stale: F1, F2, F3, F5
**Suggested testing:** 4 items
**Follow-ups created:** None (7 findings report only)

*Reviewed by review-work action*
```
