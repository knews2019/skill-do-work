# Review: REQ-770 (queue-mode advance targeted replay, cross-UR gate repair admission, repair claim order, and estimate totals)

**Approve** — All four accepted findings from UR-199 (external review of release 0.335.1) are fixed cleanly, pass all regression and package tests, respect every constraint, and add minimal code. The wave-end restatement sweep found two stale prose sentences (one Important, one Minor, both report only).
Route B | `93f5fc0c` (diff `c3abb81e..93f5fc0c`; wave `717822e4..93f5fc0c`)

### What's built
- Targeted serial runs (`REQ-` or `UR-` tokens without `--fan-out`) keep their continuation past their last claim so a later replay waits during the build and ends on `done` (`queue_commands.go:324`).
- On replay, `UR-` target expansions evaluate and rank queued `repository_gate_repair: true` requests that a gate-deferred member depends on, even when another UR owns the repair (`queue_commands.go:62-64, 489-503`; `next_types.go:43`; `next_targets.go:77, 126-152`).
- The claim loop walks ready open members in selector priority order while keeping saved membership and excluded-member positions unchanged (`queue_commands.go:192, 511-528`).
- `holdDeferredParents` recounts `TotalEstimatedMinutes` and `UnknownEstimateCount` from retained selected records (`queue_commands.go:475-482`), and *Run scope* documents all four behaviors (`work-selection-reference.md:96`).

### Decisions / risks for you
- **Stale restatement in `work-reference.md:400`:** *Continuation and reporting* still says only a `--fan-out` run's replayed continuation resumes deferred parents, omitting targeted runs without `--fan-out`. Fixable as a one-line edit before or after release; reported below.
- **Pre-existing `--wave` / `--simple` serial nuance:** Runs using `--wave N` or `--simple` without `--fan-out` and without target tokens still clear their continuation on the last claim because `serialLastClaim` keys on `len(options.selection.TargetTokens) == 0`. That matches REQ-770's explicit remedy and leaves existing behavior unchanged.

### Findings

**Critical:** None.

**Important:**
- `skills/do-work/actions/work-reference.md:400` — **Important (restatement sweep).** *Continuation and reporting* states: `"the replayed continuation of a --fan-out run claims them again, and the serial loop selects them afresh."` After REQ-770 (F4 and F5), a targeted `UR-` run without `--fan-out` also keeps its continuation past its last claim and resumes deferred parents via its replayed continuation. That sentence omits targeted non-`--fan-out` runs and can mislead an agent into issuing a fresh selection (which admits outside-scope work). Suggested fix: change to `"a run's replayed continuation claims them again, and the untargeted serial loop selects them afresh"` (or `"the replayed continuation of a --fan-out or targeted run claims them again"`). — `impact-rule-change` → report only

**Minor:**
- `skills/do-work/actions/work-exploration-reference.md:47` — **Minor (restatement sweep).** *Pre-Build Evidence Judgment* (Ordinary parent) states unconditionally: `"Add its repair_id to this session's runnable repair closure even when the repair belongs to another UR, add its parent_id to session-local suppression even when explicitly targeted, recompute selection, and continue."` This mirrors the pre-REQ-770 sentence at `work-reference.md:334` that REQ-770 qualified with a pointer to *Run scope*. Without that pointer, line 47 omits the explicit-`REQ-` repair boundary and says `"recompute selection"` rather than selecting by the run's scope (replaying the continuation). Suggested fix: add a pointer to `actions/work-selection-reference.md` Step 1 → *Run scope* matching `work-reference.md:334` and `:360`. — `impact-rule-change` → report only

**Nit:** None.

### 1. Review Evidence Reproductions vs. Tests

RED-before-GREEN is confirmed in git history: `2ae8f44e` added failing tests only, `34b21c13` added the implementation plus guard rows D-07 and D-08, and `7466a35c` added the D-10 filter guard test.

| Finding | REQ Review Evidence state | Test (`run_scope_capacity_test.go`) | Exact match & assertions |
|---|---|---|---|
| **F4** | UR with 2 pending members; `advance UR-001` claims first with continuation; replay claims second and returned empty continuation + no `stop_reason` | `TestTargetedSerialContinuationReachesDone` (`:848-907`, subtests `REQ tokens`, `UR token`) | Reproduces exact state. Asserts non-empty `ContinuationArgv` on last claim (`REQ-602`), `StopReason == "wait"` + `QUEUE-MEMBERS-IN-FLIGHT` while in flight, `StopReason == "done"` + empty continuation after finish, late UR member `REQ-609` stays in `OutsideScope` (`QUEUE-OUTSIDE-RUN-SCOPE`), and untargeted serial tail keeps empty continuation. |
| **F5** | `REQ-021` in `UR-020`, pending repair `REQ-028` (`repository_gate_repair: true`) in `UR-099`; `advance UR-020 --fan-out 1` claims `REQ-021`; returned `gate_deferred: true`, `depends_on: [REQ-028]`; replay dropped repair and said `done` | `TestTargetedURReplayAdmitsFoldedGateRepair` (`:912-976`, 3 subtests) + `TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember` (`:1080-1100`, D-10) | `ready repair` reproduces exact state: asserts `FrozenMembers == [REQ-621, REQ-628]`, `REQ-629` (same foreign UR) stays queued, `Claimed == [REQ-628]`, `StopReason != "done"`. `repair behind its own dependency` asserts blocked repair joins `FrozenMembers`, stays queued, and reports `DEPENDENCIES-UNMET` on `REQ-628`. `parent named by its own REQ token` (D-07) pins mixed `UR-620 REQ-621` explicit precedence. D-10 test pins that undeferred `REQ-651` does not pull foreign repair `REQ-658`. |
| **F6** | `REQ-011` and `REQ-012` in one UR; `advance --fan-out 1` claims `REQ-011`; returned `gate_deferred: true`, `depends_on: [REQ-018]`; repair `REQ-018` added; replay had `selected: [REQ-018, REQ-012]` but claimed `REQ-012` | `TestReplayClaimsGateRepairBeforeOrdinaryMember` (`:981-1012`) | Reproduces exact state (`REQ-631`, `REQ-632`, `REQ-638` in `UR-630`). Asserts `selected == [REQ-638, REQ-632]`, `Claimed == [REQ-638]`, `FrozenMembers == [REQ-631, REQ-632, REQ-638]` unchanged, and working folder holds only `REQ-638`. |
| **F9** | `REQ-031` (30m estimate), explicitly named, claimed, returned `gate_deferred: true`, `depends_on: [REQ-038]`; replay returned empty `selected` and `total_estimated_minutes: 30` | `TestDeferredParentsDoNotCountInSelectionEstimates` (`:1017-1075`, subtests `known estimate`, `unknown estimate`, `retained sibling`) | Reproduces exact state for known (30m) and unknown estimates; asserts both totals become 0 when `Selected` is empty. `retained sibling` (D-08) verifies recounting (`10`, not `0` or `40`) when `REQ-642` (10m) stays selected. |

**Cross-REQ test updates verified (D-03):**
- `explicit_continuation_test.go:30-33`: `TestExplicitQueueContinuationSurvivesFirstTargetLeavingQueue` still asserts `REQ-802` is claimed while `REQ-801` is unfinished (preserving the F7 push-back constraint) and flips only the continuation emptiness check.
- `queue_commands_test.go:135-150`: `TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation` keeps all claim and `ur-expanded` provenance checks, flips the `REQ-833` last-claim continuation check, and adds the `wait` and final `done` passes.

### 2. Code Correctness & Constraints

- **`serialLastClaim` (`queue_commands.go:324`):** Adding `len(options.selection.TargetTokens) == 0` preserves continuations for all `REQ-` and `UR-` runs without `--fan-out` and leaves the untargeted serial loop unchanged.
- **`gateRepairsByDeferredParent` (`queue_commands.go:489-503`):** Called only when `options.continuation` is true (`:62-64`), scans only frozen `options.members`, requires both `GateDeferredValue == "true"` on the open queue parent and `RepositoryGateRepairValue == "true"` on the queued dependency. Non-member requests cannot inject foreign repairs. Existing `gateRepairsForMembers` (`:552-574`) stays untouched (D-06).
- **`appendFoldedGateRepairs` (`next_targets.go:126-152`):** Invoked inside the `UR-` branch (`:77`) right before `sort.SliceStable`. Early-returns when `len(repairsByParent) == 0` so `next` and fresh `advance` incur zero work. Uses a 3-index slice (`parents := members[:len(members):len(members)]`) so appends cannot mutate or re-iterate `parents`. Deduplicates via `inExpansion`, respects `explicitNumbers` on both the parent (`:137`) and the emitted loop (`:106`), and evaluates the repair with `ProvenanceUserRequest` so its own `depends_on`, `assigned_to`, `--simple`, `--wave`, `--skip-impact-negligible`, and collision checks apply normally.
- **`dispatchOrder` (`queue_commands.go:511-528`):** No panic risk. `members` is duplicate-free by construction (`parseQueueAdvanceOptions:679-685`, `freezeQueueMembers:704`, `admitQueueMembers:577`); `openPaths` is a subset of `members` (`:83-88`); `selected` is duplicate-free (`indexByID` in `resolveTargets`, `node.IsAmbiguous` in `evaluateCandidate`). Every `isRanked` key appears once in `members`, so `ranked[0], ranked[1:]` pops once per ready open member without underflow, preserving excluded-member positions (REQ-768 blocker reporting) and saved `FrozenMembers` order.
- **`holdDeferredParents` recount (`queue_commands.go:475-482`):** Zeroes and recounts `TotalEstimatedMinutes` and `UnknownEstimateCount` identically to `next_selection.go:94-100`. Checked `resultmodel.SelectionSummary` (`result_model.go:267-279`): no other field derives from `Selected`.
- **Constraints:** No lock or lease added; capacity check unchanged (F2); no-ceiling reading of `--dispatch-bound 1` without `--active-ceiling` preserved (F7); `REQ-`-targeted runs keep their repair boundary; no new CLI flag, stop value, or finding code; version and changelog deferred to integrator finalization (D-05).

### 3. Wave-End Restatement Sweep (`717822e4..93f5fc0c`)

This is the wave's last successful integration. REQ-769 (cleanup Pass 5 fixes) recorded `Restatement sweep: not run (not the wave's last integration; REQ-770 runs it)` in its archived review (`REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md:324`), so both REQs were swept across `skills/do-work/actions/`, `skills/do-work/docs/`, `skills/do-work/SKILL.md`, and `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`.

**REQ-770 rules (run scope, targeted continuation to `done`, folded cross-UR repair admission, explicit-REQ boundary, repair claim order, estimate totals):**
- `skills/do-work/actions/work-selection-reference.md:94, 96, 98` — **True.** Canonical *Run scope* updated in this diff to cover all four fixes.
- `skills/do-work/actions/work-reference.md:334` — **True.** Updated in this diff to point repair-closure admission and the `REQ-` boundary to *Run scope*.
- `skills/do-work/actions/work-reference.md:400` (*Continuation and reporting*) — **Stale/incomplete (Important finding above).** Attributes replayed-continuation parent resumption only to `--fan-out` runs, omitting targeted non-`--fan-out` runs.
- `skills/do-work/actions/work-exploration-reference.md:47` (*Pre-Build Evidence Judgment*) — **Stale/incomplete (Minor finding above).** States cross-UR repair closure unconditionally and says `"recompute selection"` without pointing to *Run scope*.
- `skills/do-work/actions/work-finalization-reference.md:23` (Step 10) — **True.** Delegates to *Run scope*; F4 brings targeted runs into alignment with `"Only a done pass ends the run"`.
- `skills/do-work/actions/work-reference.md:360, 416` — **True.** Both delegate to *Run scope* and cover any run that returned a continuation.
- `skills/do-work/actions/fan-out-reference.md:122, 124, 165` — **True.** Scoped to `--fan-out` / `--coordinate` and delegate to *Run scope*.
- `skills/do-work/actions/work.md:45` — **True.** Scoped to `--fan-out [N]` and delegates to *Run scope*.
- `skills/do-work/actions/restart-with-parallel-handoff.md:76` — **True** for parallel handoff (`--fan-out N`), though its `--active-ceiling` parenthetical assumes a `--fan-out` continuation.
- `skills/do-work/docs/work-guide.md:114, 122, 156` — **True.** Line 114 already names `"a --fan-out or targeted run"`.

**REQ-769 rules (cleanup Pass 5: hidden tracked edits in `worktreeDirtyPaths`, invoking checkout request state, offline locked worktrees):**
- `skills/do-work/actions/cleanup.md:16, 128, 132-140, 284, 288, 290, 305, 316, 330` — **True.** Already required a clean checkout, protecting primary/invoking/locked checkouts, and forbidding automatic removal of an active `working/` lane; REQ-769 made the CLI honor those rules.
- `skills/do-work/docs/cleanup-guide.md:28-29, 56` — **True.** Matches updated Pass 5 behavior.
- `skills/do-work/actions/fan-out-reference.md:53, 101, 105` — **True.** `worktree status`, `worktree cleanup`, and Crash Recovery vs. Pass 5 statements stay true under the shared `worktreeDirtyPaths` reader.
- `skills/do-work/actions/restart-with-parallel-handoff.md:66, 129` — **True.**
- `skills/do-work/CHANGELOG.md:15-21` — **True.** Accurately records 0.335.2 fixes and the mode-only known limit.

### 4. Anti-Bloat Audit

- **New files:** 0 (exact 8 Scope files touched).
- **New CLI flags, stop values, finding codes, or continuation tokens:** 0.
- **New options/fields not named by REQ:** 1 internal struct field (`SelectionOptions.FoldedGateRepairs` in `next_types.go:43`, required by D-01, unset by CLI flags and `next`).
- **New production helpers not named by REQ:** 3 (`gateRepairsByDeferredParent`, `dispatchOrder` in `queue_commands.go`; `appendFoldedGateRepairs` in `next_targets.go`) — all single-purpose, two-word-plus grepable names (`coding-guardrails.md` § 5 compliant).
- **New test helpers/fields:** 2 struct fields on `runScopeResult` (`Selected`, `SelectionSummary`) and 2 small test helpers (`runScopeReturnToQueue`, `runScopeFindingNames`), each reused 5 times.
- **Decorative tests:** 0 (all 5 new tests and guard rows pin concrete failures or mutations).

### Requirements Checklist
- [x] F4: targeted serial run keeps continuation through last claim, waits in flight, ends `done` with empty continuation — delivered
- [x] F4: untargeted serial loop unchanged — delivered
- [x] F4: run rules updated in *Run scope* (Step 10 stays true) — delivered (minor restatement gap in `work-reference.md:400`)
- [x] F5: folded cross-UR repair joins targeted `UR-` run (ready claimed, blocked reported with blocker) — delivered
- [x] F5: run does not report `done` while admitted repair is runnable — delivered
- [x] F6: claims follow selector priority order inside fixed membership, preserving blockers — delivered
- [x] F9: `total_estimated_minutes` and `unknown_estimate_count` follow retained `selected` list — delivered

### Acceptance Testing

**Result: Pass (Implementation, Integration)**
- Ran `go test -count=1 ./internal/lifecycleadvance/... ./internal/nextselection/...`: both packages PASS (55.7s and 2.9s).
- Ran `go vet ./internal/lifecycleadvance/... ./internal/nextselection/...`: exit 0.
- Ran `gofmt -l ./internal/lifecycleadvance/ ./internal/nextselection/`: clean (no output).
- Ran all 7 targeted new and updated tests with `-v -count=1`: all PASS (7.5s).

### Suggested Additional Testing
- **Unassessed delivery stages:** Deployment and Live acceptance (integrator version bump, changelog mirror, heavy verification lanes, and installed CLI copy).
- **Edge case:** Add a committed test for a targeted serial `UR-` run (no `--fan-out`) whose sole member is gate-deferred behind a foreign-UR repair (currently exercised only in the builder's deleted scratch test; shares the `options.continuation` path).

### Scores (on the record — not the headline)

**Overall: 96%**

| Dimension | Score | Notes |
|---|---|---|
| Requirements | 95% | All four CLI fixes and *Run scope* delivered; `work-reference.md:400` in a declared file missed targeted non-`--fan-out` replay |
| Code Quality | 95% | Idiomatic, minimal, panic-free, well-commented Go |
| Test Adequacy | 95% | All 4 reproductions + D-07/D-08/D-10 pinned; RED-before-GREEN verified |
| Scope | 100% | Exact 8 declared files, zero drift, all decisions D-01..D-10 recorded |
| Risk | Low | Internal option unset outside replay; `next` and constraints unchanged |
| Acceptance | Pass | Implementation and Integration verified locally; Deployment/Live unassessed |

### Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 96%** | 2026-12-03T17:37:39Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- `skills/do-work/actions/work-reference.md:400` (*Continuation and reporting*) still states that only a `--fan-out` run's replayed continuation resumes deferred parents, omitting targeted non-`--fan-out` runs; update to cover both `--fan-out` and targeted runs — `impact-rule-change` → report only

**Minor findings:**
- `skills/do-work/actions/work-exploration-reference.md:47` (*Pre-Build Evidence Judgment*) states cross-UR repair closure unconditionally and says `"recompute selection"` without pointing to `actions/work-selection-reference.md` Step 1 → *Run scope*; add that pointer to match `work-reference.md:334` and `:360` — `impact-rule-change` → report only

**Acceptance:** Pass — Implementation and Integration verified via `go test -count=1`, `go vet`, and `gofmt -l` on `internal/lifecycleadvance` and `internal/nextselection` (Deployment and Live acceptance unassessed)
**Restatement sweep:** redefined targeted serial continuation lifetime to `done`, cross-UR folded gate-repair admission in `UR-` runs, selector-order dispatch inside fixed membership, and deferred-parent estimate recounting; unread for the sweep: REQ-769 (review skipped sweep as non-wave-end; its Pass 5 rules were verified clean across shipped docs above)
**Suggested testing:** 2 items
**Follow-ups created:** None (2 findings report only)
**Verdict:** Approve

*Reviewed by review-work action*
