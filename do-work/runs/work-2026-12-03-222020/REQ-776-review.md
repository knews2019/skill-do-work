## Review: REQ-776 (retire command removes old covered archived URs)

**Approve** — The retire and show commands, area-map parser, lookup writers, and action docs deliver REQ-776 (retire command) and UR-202 (retire finished requests behind a baseline) section C2 cleanly, with zero critical issues.
Route C | `543dfab7..1c9c7380` (`0a0c31ba` RED, `a1331559` GREEN, merged at `1c9c7380`)

### What's built
- `do-work-cli retire [--older-than Nd] [--dry-run] [--commit]` plans eligible archived UR removals by default; `--commit` writes `do-work/archive/retired.md`, removes the files, rewrites relative doc links outside `do-work/`, and commits once.
- `do-work-cli show <REQ-N|UR-N>` prints a live record from disk or a retired record byte-for-byte from Git via its lookup line.
- `repositorymodel.ParseAreaMap` implements the `baseline.md` area-map contract; `skills/do-work/actions/retire.md` wires into `SKILL.md`, `help.md`, and `_dev/tests/staged-skills-contract.sh`.

### Decisions / risks for you
- **D-11 (in-place fresh recheck)** and **D-17 (absolute URL links untouched)** were accepted in D-19; both are reversible.
- **D-23 (reference-style Markdown links `[label]: path` and angle-bracket targets)** are neither rewritten nor held, matching existing `cleanup`.
- **D-26 (dirty doc rewrite target)** is not a planner hold; `retire --dry-run` may list a UR as eligible that `--commit` refuses at transaction preflight (`RETIRE-TRANSACTION-FAILED`).

### Named Checks
(Go paths below are under `skills/do-work/tools/do-work-cli/internal/` unless noted.)

**(a) Entry-path sweep — PASS**
- Only `handleRetire` (`cleanup/retire_commands.go:29-49`) runs `buildRetirePlan` (`cleanup/retire_plan.go:74-125`) and calls `commitRetirePlan` (`cleanup/retire_apply.go:42-130`) when `options.commit && len(plan.eligible) > 0` (`:45-48`).
- Inside `gittransaction.ExecuteTransaction` (`cleanup/retire_apply.go:52-89`), mutate first re-runs `buildRetirePlan` on a fresh read (`:56`) and rejects drift via `plan.differenceFrom(fresh)` (`:61-63`) before `writeRetiredList` (`:64`), `os.Remove` (`:76`), or `atomicfile.ReplaceExisting` (`:84`). Empty dirs are removed only after commit succeeds (`:91, 118-120`).
- No finding's `NextArgv` contains `--commit`: plan/hold/eligible use `retireDryRunArgv` (`retire_plan.go:40, 266`; `retire_commands.go:108, 130`), refusals use `git status --short`, `baseline-areas`, or `help` (`retire_plan.go:129, 163`; `retire_commands.go:33`; `retire_apply.go:100`), `RETIRE-COMMITTED` uses `git show --stat` (`retire_apply.go:128`), and `show` uses `git cat-file blob` or `git status --short` (`retire_commands.go:141, 205`). `--commit` appears only in `RETIRE-PLAN`'s `AutomationStopReason` (`retire_commands.go:128`).
- Bare `retire` defaults `commit = false` (`retire_commands.go:52, 45-47`), pinned at `cleanup/retire_test.go:209, 237-241`.

**(b) REQ-778 (archive readers treat retired ids as resolved) seams — PASS**
- Cancelled member in live `depends_on`: `cleanup/retire_plan.go:403-413` scans `queue/` and `working/` with `retireSameID` and holds with `RETIRE-HELD-CANCELLED-DEPENDENCY` (`retire_test.go:402-406`).
- Loose archive-root REQs (`do-work/archive/REQ-*.md`): collected at `retire_plan.go:347-352, 371-372`, checked for tracking/dirt/HEAD (`:440-457`), formatted into `retired.md` and link map (`:597, 621-626`), and deleted in the same commit (`retire_test.go:253, 267, 281, 291, 317`).
- `addendum_to` follow-up of a failed original: `retire_plan.go:414-421` scans all REQs with `retireSameID` and holds with `RETIRE-HELD-FAILED-ORIGINAL` (`retire_test.go:407-411`).
- No retired line while its file exists, and rollback on any delete failure: `cleanup/retire_apply.go:52-89` wraps `writeRetiredList`, all `os.Remove` calls, link rewrites, `verifyRetiredList`, and exact-path commit in one `ExecuteTransaction`; any error restores deleted files and removes/restores `retired.md` (`retire_test.go:516-546`).

**(c) Round trip — PASS**
- `cleanup/retire_plan.go:613, 623, 644` writes only via `FormatRetiredUserRequestLine`, `FormatRetiredRequestLine`, and `FormatRetiredBatchHeading` (`repositorymodel/retired_records.go:134-169`). `verifyRetiredList` (`cleanup/retire_apply.go:188-217`) parses `retired.md` back with `ParseRetiredRecords` inside the transaction, checking exact `IDKeys()` and `Lookup` path/commit.
- Both marked fixture blocks (`repositorymodel/retired_records_test.go:12-61`) are untouched and match `skills/do-work-board/tools/queue-kanban/retired_records_test.go:8-57`. The board twin (`skills/do-work-board/tools/queue-kanban/retired_records.go:15-41`) uses the identical regex `^- (REQ|UR)-([0-9]+)(?:[ \t]|$)` and reads the same ids (board tests pass).

**(d) All 16 `RETIRE-HELD-*` hold codes tested and fail without the hold — PASS**
- `TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason` (`cleanup/retire_test.go:204-243`) pins 4 single-defect URs (`:212, 225`): `RETIRE-HELD-NOT-COVERED` (`:78, 219, 229-232`), `RETIRE-HELD-TOO-RECENT` (`:79, 220, 604`), `RETIRE-HELD-IN-HOLD-FOLDER` (`:80, 221`), `RETIRE-HELD-UNMAPPED` (`:81, 222`).
- `TestRetireHoldsURForEveryUnsafeCondition` (`cleanup/retire_test.go:365-463`) pins the other 12 codes across 17 subtests, asserting each is `UR-001`'s **only** hold (`:455`) and `UR-001` is not eligible (`:458`): `UR-RECORD` (`:371, 376`), `MEMBER-NOT-ARCHIVED` (`:379`), `MEMBER-OPEN` (`:382`), `MEMBER-ELSEWHERE` (`:385`), `ID-COLLISION` (`:388`), `ALREADY-RETIRED` (`:391`), `NO-COMPLETION-TIME` (`:394, 399`), `CANCELLED-DEPENDENCY` (`:402`), `FAILED-ORIGINAL` (`:407`), `UNCOMMITTED` (`:412, 415, 418`), `ASSET-LINK` (`:425, 429`), `CODE-REFERENCE` (`:433`). Removing any hold fails its test.

**(e) `areas.md` parsing matches `skills/do-work-knowledge/actions/baseline.md` — PASS**
- Both headers match `baseline.md:30, 45` (`repositorymodel/area_map.go:12-13`); tables end at the first non-`|` line (`:58-62, 164`).
- `areaMapCellValue` (`area_map.go:184-190`) trims outer spaces first, strips one pair of backticks, and keeps inner spaces byte-for-byte (D-20, `baseline.md:50`).
- `Archived prime names` is saved raw (`:71-74`), split on commas first, then trimmed and stripped per item (`:97-99`), ignoring literal `none` (`:101`).
- `AreasForRequest` (`:131-154`) matches `baseline.md:52`: empty/blank `prime_files` or any unrowed prime is unmapped unless the request table assigns the exact id.

**(f) Anti-bloat — PASS**
- Undeclared files: **0** (exact 14 Scope files). Unrequested CLI options: **0**. Decorative tests: **0** (exact 13 D-16 tests).
- Exported symbols/seams beyond REQ-776/D-01..D-19: **3**, all earned — `AreaMapRelativePath` (`area_map.go:10`), `RetiredRecords.IDKeys` (`retired_records.go:114`), `afterRetirePlan` (`retire_apply.go:32`).
- Redundant code: **1** unreachable literal append (`retire_plan.go:498-500`, Nit below).

### Findings

**Critical:** None

**Important:** None

**Minor:**
- `cleanup/retire_apply.go:163-168` (`retire_test.go:248-320, 516-546`) — Second-run append path (`plan.retiredExisted == true`, `listKind = "append"` at `retire_commands.go:117-119`, and rollback restoring pre-existing `retired.md`) is untested; all commit tests start without `retired.md`. Small, recommended test addition — `impact-user-visible` -> report only
- `cleanup/retire_plan.go:349, 362` — Member matching uses exact `==` instead of `retireSameID`, unlike `:325` (`input.md`), `:408` (`depends_on`), `:416` (`addendum_to`), and `HasID` (`retired_records.go:182`). A live REQ with `user_request: UR-1` would not hold `UR-001/` even though retiring `UR-001` marks `UR-1` retired. Small, recommended fix at `:349` — `impact-user-visible` -> report only
- `cleanup/retire_plan.go:453-457` — `holdUncommittedCandidate` checks `inventory` against `HEAD` but not the reverse, and `worktreeDirtyPaths` (`worktree_lifecycle.go:545-547`) drops the source of a staged `git mv`. A staged rename of a non-REQ asset out of a UR folder is missed in `--dry-run` (still refused on `--commit` by empty-index preflight) — `impact-negligible` -> report only

**Nit:**
- `cleanup/retire_plan.go:498-500` — Appending `"do-work/"+member.RelativePath` after `path.Base(member.RelativePath)` is unreachable in `:539-543`, because the basename already matches first — `impact-negligible` -> report only

### Requirements Checklist
- [x] Eligibility predicate, area coverage, and unmapped hold — delivered
- [x] `retired.md` lines, relative link repointing outside `do-work/`, deletion, single exact-path commit — delivered
- [x] Fresh eligibility recheck before mutation (D-11, accepted D-19) — delivered
- [x] Asset-link and code-reference holds outside `do-work/` — delivered
- [x] Bare `retire` / `--dry-run` plan and held list, read-only — delivered
- [x] `do-work-cli show <REQ-N|UR-N>` byte-for-byte from Git — delivered
- [x] `actions/retire.md` routed in `SKILL.md`, `help.md`, `staged-skills-contract.sh` — delivered
- [x] Never automatic, live folders untouched, `cleanup` unchanged — delivered

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- `go test -count=1 ./internal/cleanup/ ./internal/repositorymodel/`: exit 0 (29.083s, 1.137s).
- `go test -count=1 -run 'TestParseRetiredRecords|TestRetiredRecordsHasID' .` (board): exit 0 (0.214s).
- Verified `git diff 543dfab7..1c9c7380`, RED-before-GREEN commits (`0a0c31ba` -> `a1331559`), and builder's end-to-end hand walk.

### Suggested Additional Testing
- **Live acceptance (unassessed):** Run `do-work retire --dry-run` and two consecutive `--commit` runs on a consumer repo with `docs/product-requirements/areas.md`, verifying append behavior and `show` across both batches.
- **Edge cases:** Rollback of `retire --commit` over an existing `retired.md`; `--commit` refusal when a doc rewrite target is dirty (D-26).

### Scores (on the record — not the headline)

**Overall: 96%** — Requirements 100%, Code Quality 92%, Test Adequacy 92%, Scope 100%, Risk None, Acceptance Pass.

### Follow-ups created
- None (4 findings report only)

## Review

**Overall: 96%** | 2026-12-04T01:47:00Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:**
None

**Minor findings:**
- `retire_apply.go:163-168` (`retire_test.go:248-320, 516-546`) second-run append path (`plan.retiredExisted == true`) and rollback over an existing `retired.md` are untested — `impact-user-visible` -> report only
- `retire_plan.go:349, 362` member `user_request` check uses exact `==` instead of `retireSameID`, unlike `:325, 408, 416` — `impact-user-visible` -> report only
- `retire_plan.go:453-457` dry-run misses a staged `git mv` of a non-REQ asset out of a UR folder (blocked on `--commit` by empty-index preflight) — `impact-negligible` -> report only
- `retire_plan.go:498-500` (Nit) redundant loose-member full-path literal after basename in `scanRetireReferences` — `impact-negligible` -> report only

**Acceptance:** Pass — Implementation and Integration verified (`go test -count=1 ./internal/cleanup/ ./internal/repositorymodel/` and board retired-parser tests exit 0)
**Restatement sweep:** skipped (not the wave's last integration; new command with no redefined shared contract)
**Suggested testing:** 2 items
**Follow-ups created:** None (4 findings report only)

*Reviewed by review-work action*
