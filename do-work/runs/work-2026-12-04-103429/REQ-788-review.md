# Review: REQ-788 (clarify answers and the defer gate rewrite links to moved records)

**Approve** — Clarify answers, UR closure, and the defer gate now rewrite links to moved records through one shared planner, with focused tests and no scope drift.
Route B | `01bb42a0..2d7254c1` (`72ea2cc3` RED, `c26470a6` GREEN, merged at `2d7254c1`)

### What's built
- Moved `PlanMoveRewrites`, `lessonsIndexRefresh`, `DocumentRewrite`, `LessonsIndexPath`, and `LinkRewriteBlockedCode` into `internal/markdownlinks/move_rewrites.go` behind a caller dirt callback.
- Rewired `requeststate/state_plan.go` to call it, aliased `DocumentRewrite` in `state_types.go`, and hooked `publication/publication_manifest.go` (`finalizePlan` -> `appendMoveLinkRewrites`) for every plan with a `MutationMove`.

### Decisions / risks for you
- Builder D-08 keeps `"the transition … run the transition again"` on publication refusals (F1). No blocking risks.

### Named Checks (paths under `skills/do-work/tools/do-work-cli/internal/`)

**(a) Entry-path sweep**
- Clarify/stakeholder REQ archive (`publication/answer.go:400`): `MutationMove` -> `finalizePlan` (`:424`) -> `appendMoveLinkRewrites` -> `markdownlinks.PlanMoveRewrites`.
- Clarify UR closure (`publication/answer.go:988`): `appendUserRequestClosure` adds `MutationMove` per UR file -> `finalizePlan` -> `PlanMoveRewrites`.
- Defer gate parent requeue (`publication/defer_gate.go:200`): `MutationMove` -> `finalizePlan` (`:210`) -> `PlanMoveRewrites`.
- Request-state transitions (`requeststate/state_plan.go:58-95`): `claim`, `recover`, `complete`, `cancel`, `fail` call `planLinkRewrites` (`:488`) -> `PlanMoveRewrites` (`:498`); `state_apply.go:66,81` runs only `StatePlan` moves.
- Finalization (`finalization/finalization_prepare.go:116`, `finalization_apply.go:280`): uses `requeststate.BuildPlan` -> `PlanMoveRewrites`. Release plans have no moves and pass `finalizePlan`; `finalization_prepare.go:296` only images generic moves.
- Cleanup (`cleanup/cleanup_commands.go:46`, `cleanup_git.go:20,49`, `cleanup_apply.go:287`): calls `EnrichDocumentationLinks` and `markdownlinks.RewriteTargets` per `OperationMove` group (out of scope).
- Retire (`cleanup/retire_plan.go:637`): calls `markdownlinks.RewriteTargets` (retire's stale lessons-index tokens are excluded by REQ-788 constraints).
- Single planner (`git grep -n "func Plan.*Rewrite\|func planLinkRewrites"`): two Go hits only — `markdownlinks/move_rewrites.go:48` (`PlanMoveRewrites`) and its thin wrapper `requeststate/state_plan.go:488` (`planLinkRewrites`). No second planner.

**(b) Caller dirt rules and non-moving cost**
- `requeststate` (`state_plan.go:498-511`): blocks `existingDirtyTrackedPaths` unless `preimageProvenDirtyPaths` proves bytes via `AcceptedPreimageDigests`. Matches REQ-785 (lifecycle move link rewrites) and preserves the REQ-789 (finalization `commit_paths` dirt) seam.
- `publication` (`publication_manifest.go:232-238`): uses `classifyGatePreimages` (dirty vs `HEAD`; untracked files like an untracked `do-work/lessons-index.md` are allowed); any error blocks all paths. Right because finalization never replays answer or defer-gate plans. See F2.
- Non-moving plans: `appendMoveLinkRewrites` collects only `MutationMove` entries; `PlanMoveRewrites` returns `nil, nil` at line 49 when `len(moveMap) == 0`. `capture-files`, `release`, and non-terminal `answer` plans do zero git or file I/O.

**(c) Dirty-document refusal and `defer_gate.go:215-222`**
- Dirty linking documents refuse `LINK-REWRITE-BLOCKED` in `finalizePlan` before `ApplyPlan` starts `gittransaction` or writes files; `refusalResult` (`publication_commands.go:457`) copies `Refusal.Paths` to `AffectedPaths`.
- `defer_gate.go:215-222` cannot admit a dirty linking document: (1) `finalizePlan` runs at line 210 and line 211 returns on `plan.Refusal != nil` before line 214; (2) `preimagePaths` holds only `parentPath`, `checkpointPath`, and optional `repairPath`, all validated under `do-work/` (`:244-252`), disjoint from tracked Markdown outside `do-work/` and `do-work/lessons-index.md`. Line 223 appends to `ExistingUntrackedTargetPaths`, preserving `AllowUntracked` for an untracked lessons index.

**(d) Builder D-08 (`"the transition"` wording)**
- `markdownlinks/move_rewrites.go:97` keeps `"the transition moves a file … run the transition again"` for clarify and defer-gate refusals. Mildly awkward, not misleading: `LINK-REWRITE-BLOCKED`, `affected_paths`, `"commit or restore them"`, and `next_argv` state the exact action (F1).

**(e) Per-move cost on publication commands**
- Acceptable. The +1.4 s package delta (22.3 s to 23.7 s; 29.4 s full run here) includes the two new happy-path tests running `ApplyPlan` + commits (~1.45 s focused) plus two fast git calls (`ls-files`, `remote get-url` or `rev-parse`) per moving plan. Live CLI cost is tens of milliseconds; non-moving plans pay nothing (see F3).

**(f) Anti-bloat audit**
- Unrequested files: 0 (exact 6/6 match with `## Scope`).
- Unrequested options/types: 0 (`RewriteRefusal` is a minimal 2-field return type; `DocumentRewrite`, `LessonsIndexPath`, `lessonsIndexRefresh` moved from `requeststate`).
- Unlisted production helpers: 1 (`appendMoveLinkRewrites`, `publication_manifest.go:216`, 32 lines), keeping `finalizePlan` concise.
- Unlisted test helpers: 4 in `answer_test.go` (`clarifyClosureRequestPath`, `seedClarifyClosureLinkFixture`, `clarifyLessonsIndex`, `clarifyClosureAnswerPlan`), each shared across both clarify tests.
- Decorative tests: 0 (exact 3/3 tests named in `## Scope` and D-06).

### Findings
**Important:** None.
**Minor:**
- **F1** (`markdownlinks/move_rewrites.go:97`): keeps `"the transition … run the transition again"` wording on `answer`/`defer-gate` refusals (D-08); awkward, not misleading — `impact-user-visible` → report only.
- **F2** (`publication/publication_manifest.go:233`, `defer_gate.go:521`): `classifyGatePreimages` runs `git diff --quiet HEAD` (worktree vs `HEAD`), so a staged-then-reverted linking doc bypasses plan-time `LINK-REWRITE-BLOCKED`; `gittransaction` still refuses before any write (`GIT-DIRTY-TARGET`/`GIT-DIRTY-INDEX`) — `impact-negligible` → report only.
**Nit:**
- **F3** (`publication/publication_manifest.go:233,244`): discards `classifyGatePreimages`'s `untracked` slice and re-runs `gitPathTracked` per rewrite — `impact-negligible` → report only.

### Requirements Checklist
- [x] Move condition in `finalizePlan` covers every moving publication plan
- [x] One shared planner called from `requeststate` and `publication`, no copied scan
- [x] Rewrites and lessons index join as `MutationReplace` with `ExpectedBytes` in one commit
- [x] Dirty/unreadable linking doc refuses `LINK-REWRITE-BLOCKED` before writes, naming `affected_paths`
- [x] Record bodies under `do-work/` never edited; scope constraints honored

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- RED-before-GREEN commits (`72ea2cc3` -> `c26470a6`) and `git diff --check 01bb42a0..2d7254c1` clean.
- `go test -count=1`: 3 new `publication` tests (2.23s), 2 REQ-785 `requeststate` tests (1.50s), `TestFinalizationCommitCarriesClosureLinkRewrites` (2.11s), and full `./internal/markdownlinks/` (0.75s), `./internal/requeststate/` (13.07s), `./internal/publication/` (29.38s) — all PASS.

### Suggested Additional Testing
- **Unassessed stages:** Deployment and live acceptance (covered by release and consumer install).
- **Edge cases:** Dirty linking doc refusing `BuildDeferGatePlan` (`LINK-REWRITE-BLOCKED`); publication rewriting an untracked `do-work/lessons-index.md`.

### Follow-ups created
None (3 findings report only)

## Review

**Overall: 96%** | 2026-12-04T10:54:35Z | **Verdict:** Approve

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None

**Minor findings:**
- F1 (`markdownlinks/move_rewrites.go:97`): keeps `"the transition … run the transition again"` wording on clarify/defer-gate refusals (D-08) — `impact-user-visible` → report only
- F2 (`publication/publication_manifest.go:233`, `defer_gate.go:521`): `classifyGatePreimages` checks worktree vs `HEAD`, so a staged-then-reverted linking doc falls back to `gittransaction`'s dirty refusal — `impact-negligible` → report only
- F3 (Nit, `publication/publication_manifest.go:233,244`): discards `classifyGatePreimages`'s `untracked` slice and re-runs `gitPathTracked` per rewrite — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and integration verified (`markdownlinks`, `requeststate`, `publication` packages and `finalization` closure-rewrite test all pass).
**Restatement sweep:** nothing redefined
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
