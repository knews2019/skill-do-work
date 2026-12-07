## Review: REQ-842 (retiring archived requests by age without coverage checks)

**Approve** — REQ-842 removes the coverage gate, area-map check, and recommendation builder cleanly across all retirement entry paths with zero blockers.
Route C | `80673d6232fff84c16211f896c22cfbf6a069d68` (branch `t3/retire-by-age-without-coverage-check`, range `3d1190ce46005a894ea9598d5fde7aeeb8c46c83..80673d6232fff84c16211f896c22cfbf6a069d68`)

### What's built
- `do-work retire` now decides eligibility for parent request groups and standalone requests by terminal status, completion age, hold folder, ownership, identity, dependency, committed-state, and asset-link checks only.
- Coverage checks (`RETIRE-HELD-NOT-COVERED`), area-mapping holds (`RETIRE-HELD-UNMAPPED`), area-map refusals (`RETIRE-AREA-MAP-MISSING`, `RETIRE-AREA-MAP-INVALID`), preview recommendations (`RETIRE-NEXT-STEP`, `RETIRE-NEXT-NONE`), and the Go area-map parser (`area_map.go`, `area_map_test.go`, `retire_next_steps.go`) are deleted with no opt-in flag for the old behavior.
- Shipped actions (`retire.md`, `help.md`, `baseline.md`), product requirement docs (`core-cli.md`, `areas.md`, `knowledge-base.md`, `work-pipeline.md`), and the installed-consumer probe (`archive-consumer-behavior.py`, `archive-consumer-walkthrough.md`) match the new age-only contract.

### Decisions / risks for you
- None for merge approval. Branch review only: the integrator must confirm the merge into `main` introduces no unreviewed changes and run the full maintainer gate.

### Findings

**Blockers (`impact-critical`):**
- None.

**Important:**
- None.

**Minor (all report-only):**
- **F1** — Stale area-map parser claim in `skills/do-work-knowledge/actions/baseline.md:25` (and `:50`): line 25 still states `"Other suite tools parse both tables, so keep their shape exact."` and line 50 keeps the `**Parse contract.**` for stripping backticks. Reproducible check: `area_map.go` was deleted in `80673d62`, and `git grep -n 'areas\.md' -- '*.go' '*.sh' '*.py' '*.js'` shows no remaining suite tool parses `docs/product-requirements/areas.md` (`baseline-areas` in `internal/knowledgecommands/baseline_areas.go` reads only REQ frontmatter). Does not break any runtime path, because `baseline <area>` still uses those tables as human/agent prose guidance. — `impact-user-visible` → report only
- **F2** — Stale retirement comment in `_dev/tests/staged-skills-contract.sh:1078-1080`: the comment above `"docs/product-requirements/"` still reads `"because the retire command matches those cells byte for byte against prime_files values."` `retire` no longer reads `areas.md`; the allowlist entry itself is still needed for `skills/do-work-knowledge/actions/baseline.md:32`. — `impact-negligible` → report only
- **F3** — Dropped package-justification sentence in `skills/do-work/actions/retire.md:3`: the edited description blockquote removed `"It belongs in core because it removes the archive's own work items, beside actions/cleanup.md, and it runs the core CLI."` `_dev/primes/prime-action-files.md:9-11` expects an action's description blockquote (or an ADR) to state why it belongs in its package. — `impact-negligible` → report only

**Nit:**
- None.

### Requirements Checklist (UR-231 and REQ-842)

UR-231 (retire archived requests by age only and delete the coverage check) contains only REQ-842.

- [x] Delete `RETIRE-HELD-NOT-COVERED` and `RETIRE-HELD-UNMAPPED` for parent groups and standalone REQs — delivered (`retire_plan.go:388-433`, shared `evaluateRetireMembers`).
- [x] No opt-in flag, option, or setting for the old behavior (`--require-covered` absent) — delivered (`retire_commands.go:51-79` accepts only `--dry-run`, `--commit`, `--older-than <N>d`; zero matches for `require-covered`).
- [x] Missing or invalid `docs/product-requirements/areas.md` no longer refuses planning (`RETIRE-AREA-MAP-MISSING` and `RETIRE-AREA-MAP-INVALID` deleted) — delivered (`retire_plan.go` deleted `readRetireAreaMap`; proven by `TestRetireDryRunIgnoresMissingOrInvalidAreaMap`).
- [x] Remove baseline and assignment recommendations from previews (`RETIRE-NEXT-STEP`, `RETIRE-NEXT-NONE`, `areas=` evidence) — delivered (`retire_next_steps.go` deleted; `retire_commands.go:45,109-110`).
- [x] Keep all other holds unchanged for parent groups and standalone REQs — delivered (all 13 remaining `RETIRE-HELD-*` codes preserved in `retire_plan.go`).
- [x] Keep `do-work/archive/retired.md`, `do-work show`, ID allocators, plan-then-ask flow, `--commit`-only deletion, fresh-plan recheck, rollback, and `git revert` unchanged — delivered (`retire_commands.go`, `retire_apply.go`, `skills/do-work/actions/retire.md:36-48`, `archive-consumer-behavior.py`).
- [x] Keep `docs/product-requirements/areas.md` tables intact for `do-work-knowledge baseline` — delivered (only 2 obsolete retirement sentences removed from prose; both tables intact).
- [x] Delete unused Go area-map reader and its tests, leaving no dangling callers — delivered (`area_map.go` and `area_map_test.go` deleted; `go build ./...` passes).
- [x] Leave out inbox-report items excluded by UR-231 (`--require-covered`, `created_at` fallback for memberless URs, `baseline` reading retired REQs, separate-commit `covered` step) — delivered (none added; memberless URs still hold with `RETIRE-HELD-NO-COMPLETION-TIME` at `retire_plan.go:358-360`).
- [x] Update shipped instructions, product requirement docs, and installed-consumer test/walkthrough — delivered (16 files match `write_set` and `## Scope`; cross-REQ changes to REQ-776 (original retire command) and REQ-835 (standalone retirement) are documented in REQ-842).

### Entry-Path, Hold Preservation, Caller, and Removal Audit

- **Entry paths verified:**
  1. **Parent groups (`--dry-run` and bare `retire`):** `handleRetire` → `buildRetirePlan` → `evaluateRetireCandidate` → `evaluateRetireMembers` → `planResult` (covered by `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder`, `TestRetireDryRunIgnoresMissingOrInvalidAreaMap`).
  2. **Standalone REQs (`--dry-run` and bare `retire`):** `listRetireCandidates` (`singleRecord: true`) → `evaluateRetireCandidate` → `evaluateRetireMembers` → `holdUncommittedCandidate` → `planResult` (covered by `TestRetireStandaloneDryRunIgnoresCoverage`, `TestRetireStandaloneSharesMemberSafeguards`, `TestRetireStandaloneNeverEscapesParentOwnership`).
  3. **Commit path (`--commit`):** `handleRetire` → `commitRetirePlan` → `gittransaction.ExecuteTransaction` → fresh `buildRetirePlan` + `differenceFrom` → `writeRetiredList` → delete → rewrite links → `verifyRetiredList` (covered by `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`, `TestRetireStandaloneDryRunIgnoresCoverage`, `TestRetireStandaloneTransactionGuards`, `TestRetireAgeHoldPreventsPlanningAndCommit`).
  4. **Installed launcher (`.claude/skills/do-work/tools/do-work-cli.sh`):** Verified end-to-end via `_dev/tests/archive-consumer-behavior.py` in a freshly installed consumer project (retires uncovered standalone `REQ-920`, parent `UR-101` + `REQ-910`, and standalone `REQ-990`; preserves holds on `REQ-930`, `REQ-940`, `REQ-950`, `UR-110`, `UR-111`; recovers exact bytes via `show`; allocates `991` via installed `queue-kanban`; restores exact tree via `git revert`).
- **Preserved holds (all 13 verified in `retire_plan.go`):** `RETIRE-HELD-IN-HOLD-FOLDER` (:102), `RETIRE-HELD-UR-RECORD` (:219, :341, :346, :348, :350), `RETIRE-HELD-MEMBER-ELSEWHERE` (:254, :372, :379), `RETIRE-HELD-ALREADY-RETIRED` (:355, :403), `RETIRE-HELD-NO-COMPLETION-TIME` (:359, :406), `RETIRE-HELD-MEMBER-NOT-ARCHIVED` (:375), `RETIRE-HELD-MEMBER-OPEN` (:397), `RETIRE-HELD-ID-COLLISION` (:400), `RETIRE-HELD-CANCELLED-DEPENDENCY` (:416), `RETIRE-HELD-FAILED-ORIGINAL` (:424), `RETIRE-HELD-TOO-RECENT` (:431), `RETIRE-HELD-UNCOMMITTED` (:446, :454, :459, :472, :477), `RETIRE-HELD-ASSET-LINK` (:592). Refusals (`RETIRE-DISCOVERY-FAILED`, `RETIRE-INPUT-UNREADABLE`, `RETIRE-REFERENCE-SCAN-FAILED`, `RETIRE-PLAN-CHANGED`, `RETIRE-TRANSACTION-FAILED`, `RETIRE-USAGE`) and advisory warning (`RETIRE-WARN-CODE-REFERENCE`) remain intact.
- **Approval behavior:** `retire_commands.go:45` returns without deleting unless `--commit` is passed; `requireNoDeletingNextArgv` confirms no finding's `next_argv` contains `--commit`; `skills/do-work/actions/retire.md:38,57` keeps the ask-user gate and unattended stop rule.
- **Deleted dependency reader callers:** `AreaMap`, `AreaMapRelativePath`, `ParseAreaMap`, `AreasForRequest`, `UnlistedPrimes`, `AreaRequirements`, `AreaState`, `nextStepFindings`, `retire_next_steps.go`, `area_map.go` — zero callers remain anywhere in the repo (`git grep` empty; `go build ./...` passes).
- **Removal search (whole builder checkout outside `do-work/` and `*CHANGELOG*`):**
  - `RETIRE-HELD-NOT-COVERED`: 0 matches
  - `RETIRE-HELD-UNMAPPED`: 0 matches
  - `RETIRE-AREA-MAP-MISSING`: 0 matches
  - `RETIRE-AREA-MAP-INVALID`: 0 matches
  - `require-covered`: 0 matches
  - `RETIRE-NEXT-STEP`: 0 matches
  - `RETIRE-NEXT-NONE`: 0 matches
  - Deleted/renamed test names (`TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason`, `TestRetireStandalonePreviewCommitAndRecovery`, `TestRetirePreviewRanksNextSteps`, `TestRetirePreviewWithOnlyAnAgeHold`, `TestRetirePreviewGroupsOverlappingGuidesAndUncitedItems`, `TestRetirePreviewCountsAliasedUserRequestOnce`, `TestRetireRefusesUnreadableInputsAndInvalidAreaMap`, `TestParseAreaMap`): 0 matches

### Anti-Bloat Count

Range `3d1190ce46005a894ea9598d5fde7aeeb8c46c83..80673d6232fff84c16211f896c22cfbf6a069d68`:
- **Total:** 16 files changed, +127 / -758 lines (**net -631 lines**). 3 files deleted, 0 files added.
- **Production Go (`retire_plan.go`, `retire_commands.go`, `retire_next_steps.go`, `area_map.go`):** +10 / -409 lines (**net -399 lines**). 0 new types, functions, flags, warnings, or result codes.
- **Tests (`retire_test.go`, `retire_standalone_test.go`, `area_map_test.go`, `archive-consumer-behavior.py`):** +88 / -317 lines (**net -229 lines**). 1 new 17-line test (`TestRetireDryRunIgnoresMissingOrInvalidAreaMap`); 4 obsolete next-step tests and all area-map parser tests deleted.
- **Docs and actions (8 Markdown files):** +29 / -32 lines (**net -3 lines**).

### Final UR-231 Requirement Restatement Sweep

UR-231 has only one REQ (REQ-842). Elements redefined by this diff:
1. `do-work retire` eligibility contract (no coverage or area-mapping holds; no opt-in switch).
2. `do-work retire` refusal contract (missing or invalid `areas.md` is no longer a refusal).
3. `do-work retire` preview output contract (no `areas=` evidence on `RETIRE-ELIGIBLE`, no `RETIRE-NEXT-STEP` / `RETIRE-NEXT-NONE` findings).
4. `docs/product-requirements/areas.md` consumer contract (Go parser `area_map.go` deleted; no CLI tool parses `areas.md`).

Sweep across `skills/`, `docs/`, `_dev/`, `README.md`, and Go sources (excluding `do-work/`, `*CHANGELOG*`, historical dated `docs/run-prompts/`, and historical `lessons-*.md`):
- Aligned: `skills/do-work/actions/retire.md`, `skills/do-work/actions/help.md`, `skills/do-work/SKILL.md`, `skills/do-work/actions/cleanup.md`, `skills/do-work/docs/cleanup-guide.md`, `skills/do-work-knowledge/actions/baseline.md:52`, `docs/product-requirements/areas.md`, `docs/product-requirements/core-cli.md`, `docs/product-requirements/knowledge-base.md`, `docs/product-requirements/work-pipeline.md`, `_dev/tests/archive-consumer-behavior.py`, `_dev/tests/archive-consumer-walkthrough.md`.
- Historical records verified unaffected: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:199` (REQ-776 lesson about `TestRetireHoldsURForEveryUnsafeCondition` still holds: that test retains all 16 subtests and never held the two deleted coverage codes); `docs/run-prompts/2026-12-06-retire-follow-ups.md:61` (dated historical prompt).
- Stale restatements found: **F1** (`skills/do-work-knowledge/actions/baseline.md:25,50`) and **F2** (`_dev/tests/staged-skills-contract.sh:1078-1080`), both Minor report-only.

### Acceptance Testing

**Result: Pass** (Implementation stage verified in builder checkout via RED/GREEN tests, Go packages, `go vet`, `go build`, and installed-launcher consumer probe; Integration on merged `main` and full maintainer gate remain for the integrator.)

- **RED verification (extracted `c7d1ac3a5e546df7173559841915781c59ac2c67` to external scratch via `git archive`):** All 3 proof tests failed for the expected old-behavior reasons (`exit 1`):
  - `TestRetireStandaloneDryRunIgnoresCoverage` failed because `REQ-901` received `RETIRE-HELD-NOT-COVERED` and `RETIRE-NEXT-STEP`.
  - `TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder` failed because `UR-002` received `RETIRE-HELD-NOT-COVERED`, `UR-005` received `RETIRE-HELD-UNMAPPED`, and preview emitted two `RETIRE-NEXT-STEP` findings.
  - `TestRetireDryRunIgnoresMissingOrInvalidAreaMap` failed `/missing` with `RETIRE-AREA-MAP-MISSING` and `/invalid` with `RETIRE-AREA-MAP-INVALID`.
- **GREEN focused proof tests (`80673d62`):** `go test -count=1 -v ./internal/cleanup -run '^(TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder|TestRetireStandaloneDryRunIgnoresCoverage|TestRetireDryRunIgnoresMissingOrInvalidAreaMap)$'` — **PASS** (`1.117s`).
- **Affected Go suites (`80673d62`, staff-owned realpath `TMPDIR`):** `go test -count=1 ./internal/cleanup ./internal/repositorymodel ./internal/knowledgecommands` — **PASS** (`38.968s`, `1.270s`, `9.393s`).
- **Build, vet, diff, syntax:** `go build ./...`, `go vet ./internal/cleanup ./internal/repositorymodel ./internal/knowledgecommands ./cmd/do-work-cli`, `git diff --check`, and Python AST parse on `_dev/tests/archive-consumer-behavior.py` — all **PASS**.
- **Installed-launcher end-to-end probe:** `DO_WORK_MAINTAINER_TIER=heavy python3 _dev/tests/archive-consumer-behavior.py` against a fresh archive built from the builder checkout — **PASS** (`7.10s`).
- **Builder checkout integrity:** `git status --short` clean; HEAD unchanged at `80673d6232fff84c16211f896c22cfbf6a069d68`.

### Suggested Additional Testing

- **Integration (unassessed):** After serial merge into `main` alongside REQ-849, confirm the merge diff introduces no unreviewed changes and run the full maintainer gate (including heavy-tier `install-suite-behavior.sh`, `contract-regressions.sh`, `staged-skills-contract.sh`, and `shipped-package-reference-contract.sh`).
- **Deployment / Live acceptance (unassessed):** After release and consumer update, run `do-work retire --dry-run` in a real consumer repo with `not covered` or missing `areas.md` to confirm old finished requests report `RETIRE-ELIGIBLE` and the agent asks before `--commit`.

### Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All UR-231 and REQ-842 requirements and exclusions met |
| Code Quality | 92% | Clean -631 line deletion; 3 Minor report-only doc/comment findings (F1–F3) |
| Test Adequacy | 100% | Genuine RED-before-GREEN proof verified on `c7d1ac3a` → `80673d62` plus installed consumer probe |
| Scope | 100% | Exact 16-file match with `write_set` and `## Scope`; all P-A-U boxes `[x]` |
| Risk | Low | Branch review only; full maintainer gate reserved for integrator |
| Acceptance | Pass | Implementation stage verified in builder checkout including installed launcher |

### Follow-ups created
- None (3 findings report only)

---

## Review

**Overall: 98%** | 2026-12-07T20:50:55Z

Reviewed branch tip: `80673d6232fff84c16211f896c22cfbf6a069d68` (`t3/retire-by-age-without-coverage-check`, base `3d1190ce46005a894ea9598d5fde7aeeb8c46c83`).

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1: `skills/do-work-knowledge/actions/baseline.md:25,50` still states other suite tools parse both tables in `areas.md` after `area_map.go` was deleted — `impact-user-visible` → report only
- F2: `_dev/tests/staged-skills-contract.sh:1078-1080` comment still cites `retire` matching area-map cells against `prime_files` — `impact-negligible` → report only
- F3: `skills/do-work/actions/retire.md:3` dropped the package-justification sentence expected by `_dev/primes/prime-action-files.md:9-11` — `impact-negligible` → report only

**Acceptance:** Pass — Implementation stage verified on builder tip `80673d6232fff84c16211f896c22cfbf6a069d68` (RED `c7d1ac3a` failure proof, GREEN focused tests, cleanup/repositorymodel/knowledgecommands suites, `go vet`, `go build ./...`, and installed-launcher consumer probe); Integration on merged `main` and full maintainer gate remain for the integrator.
**Restatement sweep:** redefined `do-work retire` eligibility, refusal, and preview contracts plus removal of the Go `areas.md` parser (final UR-231 sweep; 2 stale restatements reported as F1 and F2).
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
