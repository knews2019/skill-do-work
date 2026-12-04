# Review: REQ-793 (link refusal names caller retry and stakeholder-answers wording)

**Approve** — `PlanMoveRewrites` names each caller's retry command, `stakeholder-answers.md` Step 7 says "planned targets", and all checks pass.
Route B | Merge `b7b7dab6` (`aec36e3a..b7b7dab6`)

## Findings

Go paths are under `skills/do-work/tools/do-work-cli/`.

- **F1 (noncritical, Minor)** — `internal/lifecycleadvance/queue_commands.go:234`, `internal/lifecycleadvance/recovery_commands.go:125`, `internal/finalization/finalization_apply.go:275`. `advance` claim and `recover` keep empty `RetryCommand` (D-06), printing `"the claim command"` and `"the recover-claim command"`; `recover-finalization` (`finalization_commands.go:95,112`) prints `"the finalize command"`. All three are real CLI commands, but name the inner command instead of the outer wrapper. Holds and unblock never move a file (check (d)). Disposition: `impact-negligible` → report only.
- **F2 (noncritical, Important)** — `skills/do-work/actions/cleanup.md:135,139` (Restatement Sweep, REQ-791: stale-run sweep deletes mixed runs). Line 139 still says mixed stale runs stay refused. Line 135 says a run that `"became tracked stays whole"`, omitting dirty-tracked holds at listing time, bidirectional split checks, and `git restore` recovery on post-transaction refusal. Disposition: `impact-user-visible` → report only (not REQ-793 scope drift).
- **F3 (noncritical, Important)** — `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:252` (Restatement Sweep, REQ-791). Still says `"Entirely untracked Pass 4 run scratch is the sole non-rollback deletion"` and that stale runs rerun full eligibility right before removal. After REQ-791, untracked files in mixed stale runs are also non-rollback; full eligibility runs before the Git transaction and remaining inventory right before untracked removal. Disposition: `impact-rule-change` → report only (not REQ-793 scope drift).
- **F4 (noncritical, Minor)** — `skills/do-work/docs/cleanup-guide.md:26` (Restatement Sweep, REQ-791). Says `"Mixed or durable dirty targets remain refused."` right above stale runs (`:28`) without scoping to consumed runs. Disposition: `impact-negligible` → report only (not REQ-793 scope drift).
- **F5 (noncritical, Minor)** — `skills/do-work/actions/retire.md:38` (Restatement Sweep, REQ-792: retire refreshes lessons-index tokens). Step 4 omits that retire also refreshes rewritten satellites' `Tokens` cells in `do-work/lessons-index.md` in the same commit (`RETIRE-LESSONS-INDEX-BLOCKED` on a malformed row). Omission, not contradiction. Disposition: `impact-negligible` → report only (not REQ-793 scope drift).

## Named Checks (a)–(h)

- **(a) Planner owns sentence; callers pass command — PASS.** `git grep -n "PlanMoveRewrites("` returns only the definition (`internal/markdownlinks/move_rewrites.go:50`) and two callers: `internal/publication/publication_manifest.go:232` (`string(plan.Operation)`) and `internal/requeststate/state_plan.go:502` (`retryCommand`, defaulting to `string(plan.Options.Transition)`). `go vet ./...` clean. `git grep -n "run the transition again"` has zero shipped hits outside exempt CHANGELOG history (`CHANGELOG.md:70`, `skills/do-work/CHANGELOG.md:70`), archived/run records, and a past-tense test comment (`internal/publication/answer_test.go:1223`).
- **(b) Only the `Reason` string changed — PASS.** `internal/markdownlinks/move_rewrites.go:17,51-102` keeps `LinkRewriteBlockedCode`, scan, `RefreshLessonsIndexTokens`, `blockingDirtyPaths(rewritePaths)`, and `Paths: blocked`. Cannot-list (`:60`) and cannot-read (`:78`) reasons and both dirt callbacks (`state_plan.go:502-515`, `publication_manifest.go:232-238`) are unchanged.
- **(c) Finalization `RetryCommand: "finalize"` & REQ-789 pin — PASS.** Both literals set `RetryCommand: "finalize"` (`finalization_prepare.go:146`, `finalization_apply.go:275`). Composed evidence on dirty `do-work/lessons-index.md`: (1) `finalization_prepare.go:44` emits `"lifecycle plan refused: LINK-REWRITE-BLOCKED: the finalize command moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the finalize command again"` (matches `LINK-REWRITE-BLOCKED` and `"the finalize command"`, no `"transition"`, lacks `"finalize again"` because `"command "` sits between them); (2) `finalization_commands.go:350-351` emits `"commit or restore each named path, or list it in commit_paths (finalize --auto-manifest --extra-path), then run finalize again: do-work/lessons-index.md"` (sole match for both `"commit or restore"` and `"finalize again"`). Counts `innerCode == 1`, `nextStep == 1` hold (`finalization_closure_links_test.go:251-274`).
- **(d) Builder's report-only gap (`lifecycleadvance`) — PASS (report-only; holds unreachable).** In `state_plan.go:53-74`, `DestinationPath` starts as `SourcePath`; only `TransitionClaim` (`:59`), `TransitionRecover` (`:61`), `TransitionComplete`/`TransitionCancel` (`:63-71`), and `TransitionFail` (`:72`) plan moves. `TransitionHoldArchiveCollision`, `TransitionHoldDependencyCycle`, and `TransitionUnblock` are absent, so `moveMap` (`state_plan.go:488-495`) is empty and `PlanMoveRewrites` (`move_rewrites.go:51-53`) returns `nil, nil`. `"the hold-archive-collision command"` can never appear. `advance` claim (`queue_commands.go:234`) and `recover` (`recovery_commands.go:125`) move the REQ and show `"the claim command"` / `"the recover-claim command"` (real CLI commands; F1).
- **(e) ENTRY-PATH SWEEP — PASS.**

| Entry path | Caller (`file:line`) | Moves? | Shown command | Real runnable retry? |
| --- | --- | --- | --- | --- |
| CLI `claim`/`recover-claim`/`complete`/`fail`/`cancel` | `requeststate/state_commands.go:19,41` | Yes (except archive/hash-only) | Own transition | Yes |
| CLI `unblock` | `requeststate/state_commands.go:19,41` | No | Unreachable | N/A |
| `advance` hold / unblock | `lifecycleadvance/queue_commands.go:160,216` | No | Unreachable | N/A |
| `advance` claim | `lifecycleadvance/queue_commands.go:234` | Yes | `claim` | Real CLI; inner of `advance` (F1) |
| `recover` | `lifecycleadvance/recovery_commands.go:125` | Yes | `recover-claim` | Real CLI; inner of `recover` (F1) |
| `advance REQ --manifest` | `lifecycleadvance/finalization_gate.go:35` | Yes | `finalize` | Yes |
| `validate-already-green-repair` | `repairvalidation/already_green.go:255` | Yes (dry-run) | Hidden (`Findings` dropped) | N/A |
| `answer` / `defer-gate` | `publication/publication_manifest.go:232` (`answer.go:400,988`, `defer_gate.go:200`) | Yes | `answer` / `defer-gate` | Yes |
| `capture-files` / `release` | `publication/publication_manifest.go:232` | No today | Unreachable | Yes if move added |
| `finalize` prepare / apply-resume | `finalization_prepare.go:146`, `finalization_apply.go:275` | Yes | `finalize` | Yes |
| `recover-finalization` | `finalization_commands.go:95,112` → `finalization_apply.go:275` | Yes | `finalize` | Real CLI; inner of `recover-finalization` (F1) |

- **(f) RED/GREEN — PASS.** `git show --stat 21f37ad5` touched only the 3 test files (39 insertions). At HEAD `b7b7dab6`, all 4 named tests pass (`publication` 1.16s, `requeststate` 0.43s, `finalization` 1.38s), `internal/markdownlinks` passes (0.91s), `go vet ./...` and `gofmt -l` clean.
- **(g) `stakeholder-answers.md` Step 7 — PASS.** Only line 88 changed (`"declared paths"` → `"planned targets"`). True: `appendMoveLinkRewrites` (`publication_manifest.go:242-245`) adds link rewrites and index refreshes to `plan.TargetPaths`.
- **(h) ANTI-BLOAT — PASS (0 unnamed additions).** 0 unnamed helpers, options (`RetryCommand` D-06, `commandName` D-04), files (10/10 Scope files, 58+/11-), or decorative tests (D-08).

## Restatement Sweep (UR-209 Wave End)

1. **REQ-791 (stale-run sweep deletes mixed runs):**
   - `skills/do-work/actions/cleanup.md:139` (F2) — suggest: `"Stale runs use one split: tracked files join the Git transaction (stale-run deletion), and untracked files (wholly untracked or mixed) are removed afterward once remaining inventory matches the plan (non-rollback stale-run deletion). Runs with dirty tracked files are held as CLEANUP-STALE-RUN-HELD; mixed Status: consumed and durable dirty groups remain refused."`
   - `skills/do-work/actions/cleanup.md:135` (F2) — suggest: `"A run whose stale conditions, inventory, or tracked/untracked split changed before the transaction stays whole and is refused; a late untracked change afterward refuses those removals and names git restore for deleted tracked files. Other stale runs are still swept."`
   - `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:252` (F3) — suggest: `"Pass 4 untracked run scratch is the sole non-rollback deletion: an entirely untracked Status: consumed run, or untracked files of a stale run (wholly untracked or mixed) swept with --sweep-stale-runs. Revalidate consumed runs right before removal; revalidate stale runs in full before the Git transaction and compare remaining inventory right before untracked removal."`
   - `skills/do-work/docs/cleanup-guide.md:26` (F4) — suggest: `"Mixed consumed runs and durable dirty targets remain refused."`
2. **REQ-792 (retire refreshes lessons-index tokens):** No contradictions in `retire.md`, `do-work/lessons-index.md:1-4`, or `_dev/primes/lessons-releases.md:11`. Omission at `skills/do-work/actions/retire.md:38` (F5) — suggest adding: `"For any rewritten lesson satellite in do-work/lessons-index.md, retire refreshes its Tokens cell in the same commit (or refuses with RETIRE-LESSONS-INDEX-BLOCKED on a malformed row)."` (`move_rewrites.go:105-106` stays tracked by REQ-792 F1/F2, excluded by D-09.)
3. **REQ-793 (refusal and Step 7 wording):** Zero disagreements outside exempt CHANGELOG history and archived records. `skills/do-work/actions/capture.md:216` (`"stages only its declared paths"`) stays true today (no moves, D-09).

## Suggested Additional Testing

- **Unassessed stages:** Deployment (verify installed `do-work-cli` after release) and Live acceptance (trigger a dirty-document refusal on `answer` or `finalize` in a live checkout).
- **End-to-end `defer-gate` CLI refusal** (`Handlers()["defer-gate"]`) and **finalization resume-path wording** (`finalization_apply.go:275`).

## Review

**Overall: 98%** | 2026-12-04T12:35:53Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F2: `skills/do-work/actions/cleanup.md:135,139` still says mixed stale runs are refused and only "became tracked" refuses on revalidation (stale after REQ-791) — impact-user-visible → report only
- F3: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:252` still says "Entirely untracked" Pass 4 run scratch is the sole non-rollback deletion (stale after REQ-791) — impact-rule-change → report only

**Minor findings:**
- F1: `lifecycleadvance` (`queue_commands.go:234`, `recovery_commands.go:125`) and `recover-finalization` (`finalization_apply.go:275`) print inner commands (`claim`, `recover-claim`, `finalize`) instead of outer wrappers; holds/unblock cannot trigger it — impact-negligible → report only
- F4: `skills/do-work/docs/cleanup-guide.md:26` says "Mixed or durable dirty targets remain refused" right above stale runs without scoping to consumed runs — impact-negligible → report only
- F5: `skills/do-work/actions/retire.md:38` omits that retire refreshes `do-work/lessons-index.md` `Tokens` cells in the same commit (after REQ-792) — impact-negligible → report only

**Acceptance:** Pass — Implementation and integration verified at merge `b7b7dab6` (4 named tests, `internal/markdownlinks`, `go vet ./...`, `gofmt`); deployment and live acceptance unassessed.
**Restatement sweep:** redefined `LINK-REWRITE-BLOCKED` dirty-document retry wording and `stakeholder-answers.md` Step 7 target wording (wave-end sweep also checked REQ-791 and REQ-792 per brief: F2–F5 in cleanup/retire docs and CLI lessons; none in REQ-793 wording)
**Suggested testing:** 2 items
**Follow-ups created:** None (5 findings report only)

*Reviewed by review-work action*
