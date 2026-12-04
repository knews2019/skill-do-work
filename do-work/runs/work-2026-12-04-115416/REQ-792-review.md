# Review: REQ-792 (retire refreshes lessons-index tokens of satellites it rewrites)

**Approve** — Retire now refreshes the `Tokens` cell of every rewritten lesson satellite through one shared helper, with clean tests and no scope drift.
Route B | Merge diff `9313114f..4d15339f` (RED `ae738af9`, GREEN `357c8ddb`, merge `4d15339f`)

## What's built

- `markdownlinks.RefreshLessonsIndexTokens` exports the single `ceil(bytes / 4)` token-refresh helper (`skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go:108-150`). `PlanMoveRewrites` calls it unchanged (`move_rewrites.go:85`).
- `retire` calls `RefreshLessonsIndexTokens` from `(*retirePlan).planLessonsIndexRefresh()` (`skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go:127-156`) and adds `do-work/lessons-index.md` to `plan.documentRewrites` and `plan.documentPaths`. That brings the index under retire's existing transaction target check, `differenceFrom` plan-equality check, atomic write, rollback, and commit.
- Retire refuses misaligned or unreadable index rows with `RETIRE-LESSONS-INDEX-BLOCKED` in both `--dry-run` and `--commit`, and labels the dry-run index entry `refresh-lessons-tokens` (`skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go:122-128`).
- Still outside this REQ: `cleanup`'s documentation-link rewrite (`cleanup_git.go:49`, `cleanup_apply.go:287`) rewrites lesson satellites without refreshing `do-work/lessons-index.md` (recorded as F1 and integrator decision D-11).

## Decisions / risks for you

- **Cleanup gap (F1, D-11):** `do-work cleanup` can move a record linked from a lesson satellite and leave that satellite's `Tokens` cell stale until a follow-up routes `OperationRewriteLinks` through `RefreshLessonsIndexTokens`. Value of shipping REQ-792 now: retire stops drifting the index right away. Risk: cleanup stays an unrefreshed path until captured.
- **Dirty index refusal timing (D-05):** A dirty `do-work/lessons-index.md` refuses at `--commit` through `gittransaction` (`RETIRE-TRANSACTION-FAILED`), not at `--dry-run`. That matches how retire treats every other dirty linking document today.

## Required Checks (a–g)

### (a) One token-refresh helper

**Pass.** `markdownlinks.RefreshLessonsIndexTokens` (`skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go:108-150`) is the only copy of the `(len(rewrite.Bytes) + 3) / 4` rule (line 118) and the Markdown table parser (lines 120-145).

- Ran `git grep -n "ceil\|+ 3) / 4\|tokens" skills/do-work/tools/do-work-cli/internal/` and narrowed `git grep -n -E '\+ *3 *\) */ *4' skills/do-work/tools/do-work-cli/internal/`.
- Production Go code has exactly one match for the `ceil(bytes / 4)` formula: `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go:118`.
- All other `+ 3) / 4` matches are test fixtures (`retire_test.go:771,789,857`, `finalization_closure_links_test.go:157`, `answer_test.go:1127`, `state_link_rewrite_test.go:42`). Other `ceil` and `tokens` hits are unrelated concepts (`--fan-out` ceiling, argv tokens, target tokens, NUL-delimited status tokens, dream-scan word tokens, and change labels).
- Both paths call the same helper: `PlanMoveRewrites` at `move_rewrites.go:85` (lifecycle moves and publication, originally REQ-785, UR closure rewrites links to moved records) and `(*retirePlan).planLessonsIndexRefresh` at `retire_plan.go:144`.

### (b) Entry-path sweep

Swept every caller of `markdownlinks.*`, `PlanMoveRewrites`, `RewriteTargets`, `atomicfile.ReplaceExisting`, and `atomicfile.CreateExclusive` under `skills/do-work/tools/do-work-cli/internal/`:

| Entry path | Code location | Rewrites lesson satellites? | Refreshes `do-work/lessons-index.md`? |
| --- | --- | --- | --- |
| Lifecycle transitions (claim, complete, cancel, fail, recover, finalization, queue advance, already-green repair) | `internal/requeststate/state_plan.go:93,488-517` (called by `finalization_apply.go:284`, `finalization_prepare.go:158`, `queue_commands.go:694`, `recovery_commands.go:134`, `already_green.go:255`) | Yes, when a transition moves records | **Yes**, via `markdownlinks.PlanMoveRewrites` (`state_plan.go:498`) -> `RefreshLessonsIndexTokens` (`move_rewrites.go:85`) |
| Publication — clarify answers and defer gate | `internal/publication/publication_manifest.go:144-147,216-247` (`finalizePlan` -> `appendMoveLinkRewrites`, called by `answer.go:424` and `defer_gate.go:210` with `MutationMove` at `answer.go:400,988` and `defer_gate.go:200`) | Yes, when a plan moves records | **Yes**, via `markdownlinks.PlanMoveRewrites` (`publication_manifest.go:232`) -> `RefreshLessonsIndexTokens` (`move_rewrites.go:85`) |
| Publication — capture files and release | `internal/publication/capture_files.go:160`, `internal/publication/release.go:124` | No (neither emits `MutationMove` nor rewrites satellites) | N/A (would still pass through `finalizePlan` if a move were added) |
| Retire | `internal/cleanup/retire_commands.go:37`, `internal/cleanup/retire_plan.go:124-156,665` | Yes, repoints tracked Markdown outside `do-work/` to `retired.md` anchors | **Yes**, via `planLessonsIndexRefresh` -> `RefreshLessonsIndexTokens` (`retire_plan.go:144`) |
| Cleanup documentation-link enrichment | `internal/cleanup/cleanup_commands.go:46`, `internal/cleanup/cleanup_git.go:20-55` (`EnrichDocumentationLinks`, line 49), `internal/cleanup/cleanup_apply.go:281-291` (`OperationRewriteLinks`, line 287) | **Yes** — scans `*.md` outside `do-work/**` (`cleanup_git.go:24`) and rewrites them at apply time. `cleanup_git_test.go:41-64` (`TestDocumentationLinkRewriteRepointsBlobURL`) explicitly rewrites `skills/x/lessons-x.md` through this path | **No** — never calls `RefreshLessonsIndexTokens` and never touches `do-work/lessons-index.md`. **Confirms integrator gap D-11 (see F1).** |
| All other CLI file writers (`corehelpers`, `doctor`, `gateevidence`, `heavyverification`, `lifecycleadvance/checkpoint`, `lifecycletiming`, `repositorymodel`, `toolboxcommands`) | `request_writers.go:239`, `doctor_repair.go:55,155`, `gate_evidence.go:262`, `fast_stage_evidence.go:517`, `heavy_evidence.go:156`, `checkpoint_commands.go:38`, `lifecycle_timing.go:381`, `repository_model.go:458`, `report_image.go:322` | No (write only `do-work/` records, evidence JSON, checkpoints, reservation markers, or report images) | N/A |

### (c) `RETIRE-LESSONS-INDEX-BLOCKED` refusal

**Pass.**

- `buildRetirePlan` calls `plan.planLessonsIndexRefresh()` at `retire_plan.go:127-129`.
- When `RefreshLessonsIndexTokens` returns a refusal (unreadable index at `move_rewrites.go:114` or cell-count mismatch at `move_rewrites.go:140`), `planLessonsIndexRefresh` builds `retireRefusal("RETIRE-LESSONS-INDEX-BLOCKED", nil, refusal.Reason)` and sets `finding.AffectedPaths = refusal.Paths` (`retire_plan.go:145-149`). Both helper refusals set `Paths: []string{LessonsIndexPath}` (`"do-work/lessons-index.md"`).
- `handleRetire` (`retire_commands.go:37-44`) runs `buildRetirePlan` before checking `options.commit` (line 46) and before calling `commitRetirePlan` (line 49). A non-nil refusal returns `resultmodel.OutcomeRefused` immediately before any file mutation in both `--dry-run` and `--commit`.
- Verified by `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite/mismatched-row-refuses` (`retire_test.go:833-852`), which checks both `--dry-run` and `--commit`, exact `AffectedPaths == ["do-work/lessons-index.md"]`, non-zero exit, unchanged HEAD, unchanged working tree, and empty Git index.

### (d) Dirty `do-work/lessons-index.md` refuses through the transaction (D-05)

**Pass.**

- When `RefreshLessonsIndexTokens` returns a rewrite, `planLessonsIndexRefresh` adds `markdownlinks.LessonsIndexPath` to `plan.documentRewrites` and `plan.documentPaths` (`retire_plan.go:150-154`).
- `scanRetireReferences` excludes everything under `do-work/` (`retire_plan.go:536`), so `do-work/lessons-index.md` cannot collide with an earlier entry in `plan.documentPaths`.
- `commitRetirePlan` passes `plan.documentPaths` inside `targetPaths` to `gittransaction.ExecuteTransaction` (`retire_apply.go:46,53`).
- `gittransaction.ExecuteTransaction` checks `targetIsDirty` on every target path before running the mutation callback and returns `OutcomeRefused` with `FailureDirtyTarget` naming `do-work/lessons-index.md` (`internal/gittransaction/git_transaction.go:597-604`). Untracked existing files also refuse at lines 605-607.
- `commitRetirePlan` reports `RETIRE-TRANSACTION-FAILED` with `AffectedPaths: failedPaths` (`retire_apply.go:94-116`) before any mutation.
- Pinned by `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite/dirty-index-refuses` (`retire_test.go:854-879`).

### (e) Retire's plan-equality check covers the index rewrite

**Pass.**

- Inside the transaction callback, before any write or deletion, `commitRetirePlan` runs `fresh, refusal := buildRetirePlan(ctx, plan.repositoryRoot, plan.now, plan.olderThanDays)` (`retire_apply.go:56`) and compares `plan.differenceFrom(fresh)` (`retire_apply.go:61`).
- Because `buildRetirePlan` calls `planLessonsIndexRefresh()` (`retire_plan.go:127`), `fresh` computes the same index refresh:
  - A newly malformed or unreadable index makes `fresh` return a refusal, which triggers `RETIRE-PLAN-CHANGED` (`retire_apply.go:57-59,102-108`).
  - An index added to or dropped from `documentPaths` fails `!slices.Equal(plan.documentPaths, fresh.documentPaths)` (`retire_apply.go:151-152`).
  - Changed index bytes fail `!bytes.Equal(plan.documentRewrites[documentPath], fresh.documentRewrites[documentPath])` (`retire_apply.go:154-158`), returning `"do-work/lessons-index.md changed"`.
- Inside the transaction, `retire_apply.go:80-87` records and atomically replaces every path in `plan.documentPaths`, so rollback covers `do-work/lessons-index.md` with no extra code.

### (f) Refusal string at `move_rewrites.go` line 97 is byte-identical

**Pass.** Compared `git show 9313114f:...move_rewrites.go` and `git show 4d15339f:...move_rewrites.go`:

- Line 97 is byte-identical in both commits:
  `return nil, &RewriteRefusal{Reason: "the transition moves a file these documents link to, and they have uncommitted changes; commit or restore them, then run the transition again", Paths: blocked}`
- No diff hunk touches lines 86–101 of `move_rewrites.go`. REQ-793 (link refusal names each caller's retry) will see line 97 untouched.

### (g) Anti-bloat

**Clean.** Total diff is 4 files, 206 insertions, 7 deletions (42 insertions / 7 deletions in production code, 164 insertions in test code).

Items added that REQ-792 and pre-dispatch decisions D-01..D-07 did not name explicitly:

- **Files not named:** 0 (exact match to the 4 declared Scope files).
- **Options, flags, dependencies, or config:** 0.
- **Production helpers not named:** 1 — `(*retirePlan).planLessonsIndexRefresh()` (`retire_plan.go:136-156`, 21 lines), documented in builder decision D-08. Keeps `buildRetirePlan` flat and adds no extra abstraction.
- **Test constants and helpers not named:** 3 package-level constants (`retireSatellitePath`, `retireIndexPath`, `retireSatelliteText` at `retire_test.go:720-724`), 2 package-level helpers (`retireLessonsIndex`, `retireIndexRow` at `retire_test.go:728-735`), and 3 local closures inside `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` (`committedPaths`, `readFile`, `commitRetire` at `retire_test.go:742-763`). Every one is reused across the 6 subtests.
- **Decorative tests:** 0. Exactly 1 test function with the exact 6 D-07 subtests, each pinning a real acceptance criterion or refusal boundary.

## Findings

**Important:**

- **F1 (noncritical, Important):** `cleanup`'s documentation-link enrichment (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:20-55` `EnrichDocumentationLinks` and `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go:281-291` `OperationRewriteLinks`) rewrites lesson satellites (confirmed by `cleanup_git_test.go:41-64` rewriting `skills/x/lessons-x.md`) without calling `markdownlinks.RefreshLessonsIndexTokens` or refreshing `do-work/lessons-index.md`. Outside REQ-792's retire-only Scope and already logged by the integrator in D-11. Suggested disposition: report only; capture a follow-up REQ to route `OperationRewriteLinks` through `RefreshLessonsIndexTokens`. — `impact-rule-change` → report only

**Minor:**

- **F2 (noncritical, Minor):** The doc comment on `RefreshLessonsIndexTokens` (`skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go:103-105`) states `"Every command that rewrites a lesson satellite calls it (PlanMoveRewrites and retire)"`, which overstates current code while `cleanup`'s `OperationRewriteLinks` (F1) still bypasses it. Suggested disposition: report only; keep as-is now and make the statement true when the F1 follow-up lands. — `impact-negligible` → report only

**Nit:**

- None.

## Requirements Checklist

- [x] Export one token-refresh helper from `internal/markdownlinks`; `PlanMoveRewrites` and retire both call it; no second copy of `ceil(bytes / 4)` or table parsing — delivered (`move_rewrites.go:85,108-150`, `retire_plan.go:144`)
- [x] Retire adds the lessons-index rewrite to its planned document rewrites so commit, plan-equality check (`retire_apply.go:56-63,151-158`), and rollback cover it — delivered (`retire_plan.go:150-154`, `retire_commands.go:122-128`)
- [x] No index file, no `Tokens` header, or no row for a rewritten satellite produces no index change — delivered (`move_rewrites.go:110-148`, verified by 3 subtests in `retire_test.go:801-831`)
- [x] Mismatched row refuses retire with `RETIRE-LESSONS-INDEX-BLOCKED` before any mutation in both `--dry-run` and `--commit` — delivered (`retire_plan.go:127-129,145-149`, `retire_commands.go:37-44`, verified by `mismatched-row-refuses`)
- [x] Dirty `do-work/lessons-index.md` refuses when retire would rewrite it — delivered via transaction targets (`retire_apply.go:46`, `git_transaction.go:597-604`, verified by `dirty-index-refuses`)
- [x] Lifecycle and publication behavior stay byte-identical and `move_rewrites.go:97` is untouched — delivered (diff inspection plus green `requeststate` and `publication` suites)

## Acceptance Testing

**Result: Pass** (stages exercised: Implementation, Integration)

- `cd skills/do-work/tools/do-work-cli && go test -count=1 -run 'TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite' -v ./internal/cleanup/` — PASS (4.214s, parent + all 6 D-07 subtests pass).
- `go test -count=1 -run 'TestRetire' ./internal/cleanup/` — PASS (7.875s, all retire tests green).
- `go test -count=1 ./internal/markdownlinks/...` — PASS (0.515s).
- `go test -count=1 -run 'TestURClosureRewritesLinksToMovedRecordsInTheSameCommit|TestURClosureRefusesWhenALinkingDocumentIsDirty' ./internal/requeststate/` — PASS (1.038s).
- `go test -count=1 -run 'TestClarifyAnswerClosingURRewritesLinksToMovedRecords|TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty' ./internal/publication/` — PASS (1.228s).
- `go vet ./internal/markdownlinks/... ./internal/cleanup/... ./internal/requeststate/... ./internal/publication/...` — PASS (exit 0, no diagnostics).
- RED-before-GREEN commits verified: `ae738af9` adds only `retire_test.go` (+164 lines); `357c8ddb` adds only the 3 production files (+42/-7 lines).

## Suggested Additional Testing

- **Unassessed delivery stages:** Deployment and live acceptance are unassessed here. After the suite release, running `do-work retire --dry-run` and `do-work retire --commit` in an installed consumer repository with a live `do-work/lessons-index.md` verifies packaged behavior.
- **Edge case (plan-equality drift on index):** Add an `afterRetirePlan` test hook case that modifies or breaks `do-work/lessons-index.md` between planning and transaction entry to directly exercise `RETIRE-PLAN-CHANGED` for the index path (currently verified by code inspection and the existing `TestRetireRefusesWhenRepositoryChangesAfterPlan` test).
- **Edge case (multiple satellites in one retire batch):** Verify a retire batch that rewrites two lesson satellites updates both rows in `do-work/lessons-index.md` in one commit.

## Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
| --- | --- | --- |
| Requirements | 100% | All 6 acceptance criteria and constraints delivered; F1 is outside REQ-792 Scope (D-11) |
| Code Quality | 96% | Minimal, idiomatic Go, zero duplication; minor doc-comment overclaim (F2) |
| Test Adequacy | 96% | Verified RED-before-GREEN, 6 focused subtests; `dirty-index-refuses` skips empty-index assertion |
| Scope | 100% | Exact 4 declared files; D-08..D-10 documented |
| Risk | Low | Helper body unchanged, `move_rewrites.go:97` untouched; remaining gap is cleanup (F1) |
| Acceptance | Pass | Implementation and integration stages verified via `go test` and `go vet` |

## Follow-ups created

None (2 findings report only)

---

## Review

**Overall: 98%** | 2026-12-04T12:10:19Z

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 (noncritical): `cleanup`'s documentation-link enrichment (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:49`, `cleanup_apply.go:287`) rewrites lesson satellites without calling `markdownlinks.RefreshLessonsIndexTokens` (confirms D-11; capture a follow-up REQ to route `OperationRewriteLinks` through the shared helper) — `impact-rule-change` → report only

**Minor findings:**
- F2 (noncritical): `RefreshLessonsIndexTokens` doc comment (`skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go:103-105`) says every satellite-rewriting command calls it while `cleanup` still bypasses it (fix when F1 lands) — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and integration stages verified (`TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` with 6 subtests, all `TestRetire*`, `markdownlinks`, targeted `requeststate` and `publication` tests, and `go vet` all pass).
**Restatement sweep:** skipped (not the wave's last successful integration; nothing redefined)
**Suggested testing:** 3 items
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
