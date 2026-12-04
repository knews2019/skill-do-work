---
id: REQ-794
title: '[impact-rule-change] Lessons-index Tokens become rough estimates; link refusal retry becomes neutral'
status: claimed
created_at: 2026-12-04T13:43:28Z
user_request: UR-210
domain: backend
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
route: B
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-04T13:48:20Z
  basis:
    - Route B
    - 18-file write set
    - 2 subsystems involved
    - 7 acceptance criteria
write_set: [skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go, skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go, skills/do-work/tools/do-work-cli/internal/publication/answer_test.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go, skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go, do-work/lessons-index.md, skills/do-work/actions/capture-reference.md, skills/do-work/actions/review-work.md, skills/do-work/crew-members/general.md, skills/do-work-toolbox/crew-members/general.md, skills/do-work-toolbox/actions/prime.md]
claimed_at: 2026-12-04T13:45:11Z
dispatch_at: 2026-12-04T13:52:11Z
builder_handback_at: 2026-12-04T14:00:39Z
---
# Lessons-Index Tokens Become Rough Estimates; Link Refusal Retry Becomes Neutral

## What

Make every `Tokens` value in `do-work/lessons-index.md` a rough order-of-magnitude estimate (`100`, `1,000`, `10,000`) and delete the code and prose that keep it exact after each edit. In the same REQ, replace REQ-793's (link refusals name the command to run again) caller-named retry plumbing with one neutral sentence. This is a deletion REQ: the expected diff is a net deletion.

## Why

The maintainer's answer to the UR-209 review question was option O1. The follow-up message refines it: "Remove requirements and code that refresh the count after small edits. Review the audit threshold, lesson-selection budget, documentation, and tests so they consistently treat these numbers as rough estimates. Keep the solution simple and avoid adding new machinery to maintain precision." Exact counts needed a refresher in every writer, and each new writer reopened the same bug (F1: cleanup's link rewrite skips the refresh, the bug REQ-792 fixed for retire). Rough values make the whole class of bug disappear.

## Detailed Requirements

1. **Delete the exact Tokens refresh machinery** (all paths under `skills/do-work/tools/do-work-cli/`):
   - `markdownlinks.RefreshLessonsIndexTokens` and the `LessonsIndexPath` constant (`internal/markdownlinks/move_rewrites.go:19-20, 104-152`), and the call in `PlanMoveRewrites` (`move_rewrites.go:87-93`). Update the `PlanMoveRewrites` and `DocumentRewrite` doc comments (lines 22-23, 41-49) and the matching `DocumentRewrite` comment in `internal/requeststate/state_types.go:92`, which still say "or the lessons-index row of such a document".
   - Retire's caller: `(*retirePlan).planLessonsIndexRefresh` and its call (`internal/cleanup/retire_plan.go:127-156`), the `RETIRE-LESSONS-INDEX-BLOCKED` refusal it builds, and the `refresh-lessons-tokens` change kind (`internal/cleanup/retire_commands.go:123-126`).
   - The `planned lessons-index tokens refresh for rewritten satellites` change label (`internal/requeststate/state_plan.go:465-467`).
   - There is no separate dirty-index refusal to delete. A dirty `do-work/lessons-index.md` was refused only because the refresh made it a rewrite target. The link scan lists tracked Markdown with `:(exclude)do-work/**` (`move_rewrites.go:54`), so once the refresh is gone no move ever rewrites the index.
2. **REQ-789's (closing finalization names and accepts dirty link documents) acceptance stays.** `finalization_prepare.go:148` passes `commitPathPreimageDigests(repositoryRoot, manifest.CommitPaths)` for every commit_paths entry. It is not index-specific, and linking documents still need it: a lesson satellite with an uncommitted lesson edit at UR closure is the REQ-785 (UR closure rewrites links to moved records) case. Keep the code; retarget its two tests (Requirement 6).
3. **Every Tokens reader, and how each changes.** The capture-time search found no Go validator, `_dev/tests/*.sh` check, finalization guard or release guard that reads a `Tokens` value. Searched: `contract-regressions.sh`, `audit-lockins.sh`, `contracts/core-checks.sh`, `shipped-package-reference-contract.sh`, `instruction-reading-volume.py`, and all of `internal/`. The builder re-runs that search before editing. The readers and writers found:
   - `do-work/lessons-index.md` header (line 3) says "`tokens` is `ceil(bytes / 4)`: run `wc -c` …". Rewrite it to the rounding rule below and "change it only when the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT`".
   - `skills/do-work/actions/capture-reference.md` → **Required Lessons Budget Contract** (lines 71-80). A bare entry's cost is the row's `tokens` value: say it is a rough power-of-ten estimate. Keep `REQUIRED_LESSONS_TOKEN_BUDGET = 2000` (decision D-03). The targeted `path#family-slug` cost stays measured at selection time (decision D-04).
   - `skills/do-work/actions/work.md:80-82` claim-time consult cites the contract and restates no number: no change expected; confirm.
   - `skills/do-work/actions/review-work.md:329` (the lesson writer) says "`tokens: N`, computed as `wc -c` bytes divided by four and rounded up". Change it to the nearest power of ten, written once when the row is created, and refreshed only when the audit flags it.
   - `skills/do-work/crew-members/general.md:24` and its shipped twin `skills/do-work-toolbox/crew-members/general.md:22` say "the writer refreshes that satellite's row … including … a mechanical size estimate". Keep the row refresh for families and coverage; change the size part to "a rough order-of-magnitude size, changed only when the audit flags it". Edit both copies identically.
   - `skills/do-work-toolbox/actions/prime.md:253` is the existing audit: `LESSONS-INDEX-ESTIMATE-DRIFT` at more than 25% drift. Replace the threshold with the order-of-magnitude check (decision D-02), and update the report example at line 362 (`indexed 400, recomputed 600 (>25%)`). No new audit or tool is needed, because one already exists. Line 297 cites `ceil(bytes / 4)` from the budget contract for instruction-volume estimates; it stays valid because the targeted cost keeps that formula.
   - `skills/do-work-knowledge/actions/baseline.md:84` commits "any refreshed lessons-index row": still true for family edits; no change expected.
4. **Rewrite the current index values once** to the rounding rule (D-01). Today's rows and their new values: `lessons-action-files.md` 9155 → `10,000`; `lessons-kanban-board.md` 7615 → `10,000`; `lessons-releases.md` 1097 → `1,000`; `lessons-shell-commands.md` 9341 → `10,000`; `lessons-do-kanban.md` 9315 → `10,000`; `lessons-do-work-cli.md` 30204 → `10,000`; `lessons-do-work-update.md` 847 → `1,000`. Re-measure at build time in case a satellite changed.
5. **Replace REQ-793's caller-named retry plumbing:**
   - Remove `StateOptions.RetryCommand` (`internal/requeststate/state_types.go:66-67`), the `retryCommand` fallback in `planLinkRewrites` (`internal/requeststate/state_plan.go:498-502`), the `commandName` parameter of `PlanMoveRewrites` and its doc lines, the `string(plan.Operation)` argument in `internal/publication/publication_manifest.go:232`, and the `RetryCommand: "finalize"` literals in `internal/finalization/finalization_prepare.go:146` and `internal/finalization/finalization_apply.go:275`.
   - The `LINK-REWRITE-BLOCKED` reason (`move_rewrites.go:99`) becomes one neutral sentence with no command name, for example: "a move would rewrite links in documents that have uncommitted changes; commit or restore them, then run the same command again".
   - REQ-789's count pin (its decision D-10, `finalization_closure_links_test.go:256-273`) keeps working: the neutral sentence holds "commit or restore" but not "finalize again", so only the outer finalize line (`finalization_commands.go:351`) matches both. Keep the pin.
   - F5 (advance/recover refusals name the inner command) disappears: no command is named any more.
6. **Tests: removed versus kept.** Every kept or retargeted test names the real failure it pins.
   - Remove `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` (`internal/cleanup/retire_test.go:736-880`, four subtests) and its helpers `retireLessonsIndex` and `retireIndexRow` plus the `retireIndexPath` constant, if nothing else uses them. Every subtest pins the deleted refresh. `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks` (`retire_test.go:250`) already pins "retire repoints links in the retire commit"; confirm it covers a lesson-satellite link before deleting.
   - `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit` (`internal/requeststate/state_link_rewrite_test.go:59`) and `TestClarifyAnswerClosingURRewritesLinksToMovedRecords` (`internal/publication/answer_test.go:1141`): keep them; they pin the REQ-785 link-rewrite failure. Drop only their lessons-index fixture and token assertions (`lessonsIndexFixture`, `clarifyLessonsIndex`, and the "tokens not refreshed" checks).
   - `TestClosingFinalizationAcceptsADirtyLessonsIndexListedInCommitPaths` and `TestClosingFinalizationNamesADirtyLessonsIndexNotInCommitPaths` (`finalization_closure_links_test.go:183, 212`): keep them, retargeted so the dirty document is the linking document (`docs/lessons.md`) instead of the index. They pin REQ-789's real failure: prepare refused a dirty linking document listed in commit_paths, and its refusal dropped the paths. Rename them to say "linking document", and drop `lessonsIndexHeader`, `lessonsIndexRow`, `lessonsIndexCallerRow` and `seedLessonsIndexClosure` when unused. Without the retarget, the "names" test breaks (no refusal) and the "accepts" test passes vacuously.
   - Remove REQ-793's caller-name assertions: "run the complete command again" (`state_link_rewrite_test.go:111`), "run the answer command again" (`answer_test.go:1207`), and "the finalize command" (`finalization_closure_links_test.go:263-265`). Delete `TestDeferGateLinkRefusalNamesTheDeferGateRetry` (`answer_test.go:1225`): with one constant sentence, a per-caller test pins nothing. Keep one assertion that the refusal names no command the caller does not have (the existing "no `transition`" check in the finalization pin). That pins REQ-788 review F1: the defer gate's refusal told the user to run "the transition", which the defer gate does not have.
   - The two dirty-document refusal tests (`TestURClosureRefusesWhenALinkingDocumentIsDirty`, `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty`) stay; they pin "a dirty linking document refuses before any write".
7. **F2, F3, F4 get no work.** F1 (cleanup skips the refresh) and F6 (`retire.md` Step 4 does not mention the refresh) disappear because no command refreshes tokens any more. `retire.md` has no token prose today, so it needs no edit.
8. **Release note.** The CHANGELOG entry says: lessons-index `Tokens` is now a rough order-of-magnitude estimate (nearest power of ten). No command rewrites it after an edit; the prime audit flags a row only when it is off by a factor of ten. The `RETIRE-LESSONS-INDEX-BLOCKED` refusal and the `refresh-lessons-tokens` change kind are gone, and `LINK-REWRITE-BLOCKED` now says "run the same command again" instead of naming a command. Old CHANGELOG entries and lesson bullets that describe the refresh are history and stay unchanged.

## Capture Decisions

- **D-01 (rounding rule, DECIDE & STATE)** — Write `Tokens` as `10^round(log10(ceil(bytes / 4)))`: the nearest power of ten on a log scale. The boundaries sit at about 316, 3,162 and 31,623. Write it with thousands separators, as the user did (`1,000`, `10,000`). Nothing in code parses the cell after the deletion, so the separator costs nothing.
- **D-02 (audit threshold, DECIDE & STATE)** — `LESSONS-INDEX-ESTIMATE-DRIFT` fires only when the recomputed `ceil(bytes / 4)` is at least ten times the indexed value, or at most a tenth of it. The fix rewrites the row to D-01's value. Why a full factor of ten and not "rounds to a different power of ten": `lessons-do-work-cli.md` sits at 30,204, just under the 31,623 boundary, so a "rounds differently" rule would flag it after a few new bullets. The follow-up message says the count must never need a refresh after a small edit. After a D-01 rewrite, a row is within about 3.16× of its true size, so the audit can fire again only after roughly threefold growth or shrinkage. The audit strips thousands separators before comparing. Old exact integers in consumer projects stay within a factor of ten, so they never flag and need no migration.
- **D-03 (budget, DECIDE & STATE)** — Keep `REQUIRED_LESSONS_TOKEN_BUDGET = 2000`, rule unchanged. Every current row selects the same way under D-01 values: the two `1,000` rows fit together (2,000 ≤ 2,000), as 1,097 + 847 did, and every `10,000` row was already over budget bare (all are 7,615 or more today). No new limit or rule is needed.
- **D-04 (targeted entry cost, DECIDE & STATE)** — The `path#family-slug` cost stays the measured `ceil(bytes / 4)` of the matching bullet lines. It is computed at selection time and stored nowhere, so it needs no upkeep. Rounding it would only make the budget less accurate.
- **D-05 (one sentence, DECIDE & STATE)** — The neutral reason sentence lives once in `move_rewrites.go`. The outer finalize hint (`finalization_commands.go:351`, "then run finalize again") stays, because finalize owns that line and it names the command the user actually ran.
- **D-06 (maintenance flag)** — `maintenance: true`, because the REQ removes refresh instructions from the skill's own actions and crew members, beside the code deletion.
- **D-07 (proof form)** — `tdd: false`. This is a deletion REQ; its GREEN names the exact deletion surface and the kept tests, per the finding-origin proof rule.

## Red-Green Proof

**RED prompt/case:** `grep -rn "RefreshLessonsIndexTokens\|RETIRE-LESSONS-INDEX-BLOCKED\|RetryCommand\|refresh-lessons-tokens\|lessons-index tokens refresh" skills/do-work/tools/do-work-cli/internal` finds hits today. `do-work/lessons-index.md` holds exact integers (9155, 30204, …). `skills/do-work-toolbox/actions/prime.md:253` flags 25% drift.
**Why RED now:** Every writer of a lesson satellite must refresh an exact count, and each new writer reopens the stale-count bug (F1). The link refusal carries per-caller retry plumbing (F5).
**GREEN when:** The grep above returns nothing. Every index `Tokens` cell is a power of ten. The prime audit flags only a factor-of-ten miss. `PlanMoveRewrites` takes no command name, and `LINK-REWRITE-BLOCKED` reads one neutral sentence. `go test ./...` in `skills/do-work/tools/do-work-cli` passes with the kept and retargeted tests from Requirement 6, and REQ-789's count pin still finds exactly one line holding "commit or restore" and "finalize again". `git diff --stat` shows more deletions than insertions.
**Validation:** Inferred during capture

## Constraints

- One REQ only. Keep it simple: no new tool, script, validator or check to keep `Tokens` precise.
- No new audit: change the threshold of the existing `LESSONS-INDEX-ESTIMATE-DRIFT` check in `prime.md`.
- Edit both `crew-members/general.md` copies identically.
- Do not edit archived REQs, CHANGELOG history, or existing lesson bullets that describe the refresh. They are history.

## Builder Guidance

Certainty is high: capture verified every path and line in this file on 2026-12-04 at `f36e80e8`. Line numbers may drift; re-find each target by name. The builder may choose test names and helper cleanup, and may keep a retire link-rewrite assertion if no other retire test covers it. The builder must keep the decisions D-01 to D-04 unless the code shows one is wrong. If one is wrong, record the challenge and the new choice in this file.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 30204 tokens, `slugged: partial` (bare only), over the 2000 budget. Match: the REQ edits `markdownlinks`, `cleanup`, `requeststate` and `finalization`; families `guard-on-one-entry-path` (REQ-792) and `opaque-evidence-projection` (REQ-789).
- `_dev/primes/lessons-action-files.md` — 9155 tokens, `slugged: partial` (bare only), over the 2000 budget. Match: the REQ changes the Required Lessons Budget Contract; family `budgeted-context-routing`.

## Full Context

See `do-work/user-requests/UR-210/input.md` for the complete verbatim input.

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fixed and the capture named every target, but the deletion crosses five Go packages and six prose files, and the test retargets need the real fixtures read first. No design choice is open beyond the D-XX records below.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Pre-Dispatch Decisions

Verified against main HEAD `3c14b15d` on 2026-12-04. Every capture path, line and satellite size matched (sizes: 9155, 7615, 1097, 9341, 9315, 30204, 847). D-01 to D-07 stand unchanged.

- **D-08 (capture verified, no disagreement)** — No `_dev/tests/*.sh`, `.py`, or Go code outside the five named packages reads a `Tokens` value or the index. A dirty linking document stays a rewrite target, so the auto-manifest draft (`finalization_auto_manifest.go:183`, commit_paths = `--extra-path` only) still refuses a dirty `docs/lessons.md` that is not listed. The retargeted "names" test therefore refuses for the same reason the index test did.
- **D-09 (defer-gate test deletion is safe)** — `TestDeferGateLinkRefusalNamesTheDeferGateRetry` is deleted as the REQ says. Defer-gate link coverage stays in `TestDeferGateRewritesLinksToTheRequeuedParent` (`internal/publication/defer_gate_test.go:904`), and REQ-788 F1 ("no `transition`") stays pinned in the finalization count pin and in the two kept dirty-document tests, which keep their "no `transition`" check.
- **D-10 (retire coverage)** — `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks` (`retire_test.go:250`) repoints `docs/guide.md`. The rewrite logic does not treat lesson satellites differently, so it covers the satellite case. Delete the whole lessons-index block (`retire_test.go:720-880`) with its constants; drop the `strconv` import if nothing else uses it.
- **D-11 (capture-reference wording)** — `capture-reference.md:78` says the targeted cost uses "the same formula the index uses". After D-01 the index rounds, so the builder rewrites that clause to say the index rounds the same count to a power of ten. The formula `ceil(bytes / 4)` stays (D-04), so `prime.md:297` stays valid.
- **D-12 (REQ-793 lesson reversal)** — REQ-793's lesson said a shared planner that owns a refusal sentence must take the caller's name. A neutral sentence that names no command removes that need. The lesson stays as history (Constraints); the builder's proposed lesson may say so.
- **D-13 (neutral sentence text)** — Use exactly: `a move would rewrite links in documents that have uncommitted changes; commit or restore them, then run the same command again`. It holds "commit or restore", not "finalize again" and not "transition", so REQ-789's count pin keeps exactly one matching line.
- **D-14 (test names, fixed for the probe)** — Retargeted finalization tests: `TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths` and `TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths`. Kept unchanged by name: `TestURClosureRewritesLinksToMovedRecordsInTheSameCommit`, `TestURClosureRefusesWhenALinkingDocumentIsDirty`, `TestClarifyAnswerClosingURRewritesLinksToMovedRecords`, `TestClarifyAnswerRefusesWhenALinkingDocumentIsDirty`, `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`, `TestDeferGateRewritesLinksToTheRequeuedParent`.

- **D-15 (builder writes the lessons index)** — `do-work/lessons-index.md` is tracked project content and the subject of this REQ, not queue state, so the builder edits it on its branch as the one named exception to the no-`do-work/` builder rule. The integrator's run helper `add-lesson.py` already leaves Tokens alone, so its lesson append cannot undo the rounding.

<!-- D-XX counter: last used D-15. Next decision: D-16. -->

## Exploration

Checked at main HEAD `3c14b15d`. Every capture pointer still holds; paths below are under `skills/do-work/tools/do-work-cli/` unless they start at the repository root.

**Required lessons consult.** `_dev/primes/lessons-releases.md` (1,097 tokens) is the only entry that fits the 2,000 budget; read in full. Its `canonical-link-outlives-its-target` REQ-785 bullet describes the dirty-index refusal this REQ removes; it stays as history. No other index row matches under budget. The two drops in `## Required Lessons — Dropped for Budget` stand unchanged. Archived Lessons Learned read: REQ-792 (grep the lowest-level writer's callers, not the planner's, to check a stored-format rule), REQ-793 (a shared planner that owns a refusal sentence took the caller's name; this REQ removes the need, D-12), REQ-789 (its D-10 count pin couples the finalization test to wording; D-13 keeps the count at one).

**Code to delete.**
- `internal/markdownlinks/move_rewrites.go:19-20` `LessonsIndexPath`; `:87-93` the refresh call in `PlanMoveRewrites`; `:104-152` `RefreshLessonsIndexTokens`. The `bytes` and `strconv` imports (`:4`, `:11`) become unused. Doc comments to fix: `:22-23` (`DocumentRewrite`, "or the lessons-index row"), `:41-49` (refresh and `commandName` lines). `:50` signature drops `commandName`; `:99` becomes the D-13 sentence.
- `internal/cleanup/retire_plan.go:127-129` the call and `:133-156` `planLessonsIndexRefresh`; `sort` stays used elsewhere (`:285`, `:478`). `internal/cleanup/retire_commands.go:123-126` the `refresh-lessons-tokens` branch (the loop body keeps `kind := "rewrite-links"` or inlines it); check whether `markdownlinks` stays imported there.
- `internal/requeststate/state_plan.go:465-467` the index label; `:498-502` the `retryCommand` fallback, and the `PlanMoveRewrites` call at `:502` loses that argument. `internal/requeststate/state_types.go:66-67` `RetryCommand`; `:92` doc comment.
- `internal/publication/publication_manifest.go:232` drops `string(plan.Operation)`.
- `internal/finalization/finalization_prepare.go:146` and `internal/finalization/finalization_apply.go:275` drop `RetryCommand: "finalize"`. `finalization_prepare.go:148` (`commitPathPreimageDigests`) stays (Requirement 2).

**Tests.**
- `internal/cleanup/retire_test.go:720-880` (constants, `retireLessonsIndex`, `retireIndexRow`, `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite`) is the file tail; delete it and the `strconv` import (only use at `:734`). D-10 covers retire link coverage.
- `internal/requeststate/state_link_rewrite_test.go:33` fixture line, `:39-43` `lessonsIndexFixture`, `:68` the index path in the committed list, `:81-83` the tokens check, `:111` the retry half of the assertion (keep the "no `transition`" half). `strconv` becomes unused (`:42` only use).
- `internal/publication/answer_test.go:1119` fixture line, `:1125-1128` `clarifyLessonsIndex`, `:1164` the index path, `:1176-1182` the tokens check, `:1206-1209` the retry half (keep "no `transition`"), `:1223-1247` `TestDeferGateLinkRefusalNamesTheDeferGateRetry`. `strconv` stays used (`:553` and others).
- `internal/finalization/finalization_closure_links_test.go:148-273`: retarget per D-14. The fixture `seedClosureLinkFinalization(t, root, "docs/lessons.md", link)` (`:21`) already gives a committed linking document; dirty it with an appended line instead of an index row. The auto-manifest draft takes commit_paths from `--extra-path` only (`finalization_auto_manifest.go:183`), so an unlisted dirty `docs/lessons.md` still refuses `FINALIZATION-PREPARE-REFUSED` naming it (D-08). In `assertNamedLessonsIndexRefusal` (rename to fit), drop the `"the finalize command"` check (`:263-265`) and keep the "no `transition`" check and the count of one for both line kinds. `strconv` becomes unused (`:157` only use).
- Coverage that stays: `TestDeferGateRewritesLinksToTheRequeuedParent` (`internal/publication/defer_gate_test.go:904`), `TestFinalizationCommitCarriesClosureLinkRewrites` (`finalization_closure_links_test.go:74`), `TestReleaseGuardIgnoresClosureLinkRewrites` (`:100`).

**Prose.** `do-work/lessons-index.md:3` header and the seven Tokens cells (`:7-13`). `skills/do-work/actions/capture-reference.md:77` (bare cost: say it is a rough power-of-ten estimate) and `:78` (D-11). `skills/do-work/actions/review-work.md:329` (writer rule). `skills/do-work/crew-members/general.md:24` and `skills/do-work-toolbox/crew-members/general.md:22` (identical edit: "a rough order-of-magnitude size, changed only when the audit flags it"). `skills/do-work-toolbox/actions/prime.md:253` (D-02 rule, strip thousands separators, fix = rewrite to the D-01 value) and `:362` (example, for instance `indexed 1,000, recomputed 12,400 (10x or more)`). Confirmed unchanged: `skills/do-work/actions/work.md:80`, `skills/do-work-knowledge/actions/baseline.md:84`, `skills/do-work-toolbox/actions/prime.md:297`. No `_dev/tests` script, Python tool or doc under `skills/*/docs/` reads a Tokens value or quotes the retry sentence.

*Generated by pre-dispatch agent (direct reads; no Explore subagent, per the run's no-subagent rule)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modify) — delete the refresh and the index path constant, drop the command-name parameter, neutral reason sentence
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — delete the retire index refresh and its call
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — delete the refresh-lessons-tokens change kind
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — delete the lessons-index refresh test and helpers
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — delete the index label and the retry fallback
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (modify) — delete the retry-command option, fix the doc comment
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_link_rewrite_test.go` (modify) — drop the index fixture and the retry assertion
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest.go` (modify) — drop the operation-name argument
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modify) — drop the index fixture and retry assertion, delete the defer-gate retry test
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go` (modify) — drop the retry literal
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go` (modify) — drop the retry literal
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modify) — retarget the two dirty-document tests to the linking document
- `do-work/lessons-index.md` (modify) — rounding-rule header and power-of-ten Tokens cells
- `skills/do-work/actions/capture-reference.md` (modify) — bare cost is a rough estimate; targeted cost wording
- `skills/do-work/actions/review-work.md` (modify) — writer rule: nearest power of ten, refreshed only on the audit
- `skills/do-work/crew-members/general.md` (modify) — rough size, changed only when the audit flags it
- `skills/do-work-toolbox/crew-members/general.md` (modify) — identical edit to the twin
- `skills/do-work-toolbox/actions/prime.md` (modify) — order-of-magnitude drift threshold and report example

**Files I will NOT touch:** `skills/do-work/actions/work.md`, `skills/do-work/actions/retire.md`, `skills/do-work-knowledge/actions/baseline.md`, `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go`, every `lessons-*.md` satellite, CHANGELOG history, archived REQs, `VERSION` and changelogs (integrator), run helpers under `do-work/runs/`.

**Acceptance criteria (restated from REQ):**
- [ ] The deletion-surface grep (`RefreshLessonsIndexTokens`, `RETIRE-LESSONS-INDEX-BLOCKED`, `RetryCommand`, `refresh-lessons-tokens`, `lessons-index tokens refresh`) over the CLI `internal/` tree returns nothing.
- [ ] Every `Tokens` cell in the lessons index is a power of ten (D-01), and the header states the rounding rule and "change it only when the prime audit flags `LESSONS-INDEX-ESTIMATE-DRIFT`".
- [ ] The prime audit flags only a factor-of-ten miss (D-02); the budget stays 2000 (D-03); the targeted cost stays measured (D-04).
- [ ] `PlanMoveRewrites` takes no command name, and `LINK-REWRITE-BLOCKED` reads the one neutral D-13 sentence.
- [ ] `go test ./...` in the CLI module passes with the kept and retargeted tests; REQ-789's count pin still finds exactly one line holding "commit or restore" and "finalize again", and no line says "transition".
- [ ] Both `general.md` copies carry the identical edit; old CHANGELOG entries and lesson bullets are unchanged.
- [ ] The branch diff deletes more lines than it adds.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: UR-210 — O1 plus the follow-up message: make lessons-index Tokens rough order-of-magnitude estimates, delete the exact refresh, replace REQ-793's retry plumbing with a neutral sentence, drop F2-F4.*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `3c14b15d` (main HEAD, the UR-210 claim and run-folder commits); only the claimed working file, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-134512/REQ-794-preflight-probe.sh`: 13 existing tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (168s) at `b7b7dab6` (REQ-793's merge, run by its integrator). Since that merge only release files, three prose lines from REQ-793's Restatement Sweep, one lesson and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, before dispatch)*
