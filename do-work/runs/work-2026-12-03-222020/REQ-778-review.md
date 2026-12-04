# Review: REQ-778 (Archive Readers Treat a Retired Id as Resolved)

**Approve with follow-ups** — All nine planned archive readers (R1–R9) and the live board cache resolve retired IDs and fail closed when `retired.md` is unreadable, but the independent entry-path sweep found one important missed reader in Pass 4 stale-run cleanup (`cleanup_stale_runs.go`, F1) that should be fixed before REQ-776 (the retire command) ships.
Route B | `b9ce73cd..835ac687` (`835ac687` on `main`)

## What's built

- Both Go modules add whole-token `HasID` on REQ-777's (id allocator) parsed retired records, pinned by byte-identical shared fixtures.
- The CLI dependency graph, cleanup Pass 1 and Pass 2, the board model, board `verify`, generated board data, live board cache (`serve.go`), and the board JavaScript client treat a retired ID as resolved when no on-disk file exists, and fail closed when `do-work/archive/retired.md` cannot be read.
- Calendar, Durations, and Timeline help text state that retired requests are outside those views.
- Missing piece: Pass 4 stale-run evaluation (`cleanup_stale_runs.go`, shipped in REQ-781 to sweep old run directories) and periodic-check link resolution (`periodic_check.go`) still look only at on-disk request files.

## Decisions / risks for you

- **F1 (important, fix recommended before REQ-776, the retire command, ships):** Once REQ-776 removes old archived URs, Pass 4 (`do-work cleanup --sweep-stale-runs`) will permanently hold every old unconsumed run directory whose `manifest.md` names a retired REQ. Fixing it now takes a small change in `cleanup_stale_runs.go` and one clause in `cleanup.md`.
- **D-20 (from builder hand-back, already ruled report-only by coordinator):** Browser JSON arrays use JavaScript numbers (`parseInt`), which lose precision above `Number.MAX_SAFE_INTEGER`. Go keeps exact `int` values; real REQ/UR numbers do not reach that range.

## Findings

### F1 — Important (`impact-user-visible`, fix before REQ-776 ships)

- **Location:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go:205-229` and `skills/do-work/actions/cleanup.md:128`
- **Failure scenario:** A repo has an unconsumed run directory under `do-work/runs/` that has not changed for 14+ days. Its `manifest.md` names `REQ-010`. Later, REQ-776 (the retire command) retires `REQ-010` into `do-work/archive/retired.md` and deletes the archived file. When the user runs `do-work cleanup --dry-run` or `do-work cleanup --sweep-stale-runs`, `staleRunHoldReason` builds a local `requestsByID` map from `snapshot.RequestFiles`, sees `len(files) == 0`, and returns `"REQ-010 was not found in queue, working or archive"`. The run directory is permanently held (`CLEANUP-STALE-RUN-HELD`) and can never be swept.
- **Suggested fix:** In `staleRunHoldReason` (`cleanup_stale_runs.go:205-229`), when `!collidingIDs[requestID] && len(files) == 0 && snapshot.IsRetiredID(requestID)`, check `snapshot.CheckpointClaimsByID[requestID]` (keeping the live-claim guard), then append `requestID + " retired"` to `summaries` and continue. Update `skills/do-work/actions/cleanup.md:128` to allow a retired ID from a readable `retired.md` when no on-disk record exists. Add a test in `retired_cleanup_test.go` covering readable `retired.md`, unreadable `retired.md`, and a live checkpoint claim.
- **Note:** Should be fixed now before REQ-776 (the retire command) lands, because REQ-778's stated constraint is that no retired ID is read as missing once retirement starts.

### F2 — Noncritical (`impact-user-visible` → report only)

- **Location:** `skills/do-work/tools/do-work-cli/internal/toolboxcommands/periodic_check.go:641-706`
- **Failure scenario:** A periodic-check finding persists from an earlier run with `RepairRequest: "REQ-010"`. While `REQ-010` is archived on disk as `completed`, `periodicResolveLinks` sets `finding.CaptureAction = "verify-resolution"`. After `REQ-010` is retired, `periodicRequestStatus` walks `queue/`, `working/`, and `archive/` directly without reading `retired.md`, sees zero files, and returns `"repair request is absent or ambiguous: REQ-010"`. `periodicResolveLinks` then falls back to `CaptureAction = "defer"` instead of `"verify-resolution"`.
- **Suggested fix:** In `periodicResolveLinks` (leaving the explicit `link` subcommand on its named-file check per D-09), distinguish "zero on-disk files" from read/symlink/ambiguity errors; when zero files exist and `snapshot.IsRetiredID(finding.RepairRequest)` is true, set `CaptureAction = "verify-resolution"`. → report only

### F3 — Noncritical (`impact-negligible` → report only)

- **Location:** `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:124-132`, `skills/do-work-board/tools/queue-kanban/model.go:1892-1896`, `skills/do-work-board/tools/queue-kanban/verify.go:739,1076,1698`, `skills/do-work-board/tools/queue-kanban/web/board-core.js:314-318`
- **Failure scenario:** Decision D-01 says an on-disk file always wins over a stale line in `retired.md`. Decision D-02 makes `HasID` and `isRetiredTicketId` match by number (`REQ-10` equals `REQ-010`). However, the on-disk maps (`graph.NodesByID`, `board.RequestsById`, `requestsById`) key by exact string (`"REQ-010"`). If a live `pending` file `REQ-010` sits on disk, `retired.md` has a stale `- REQ-010` line, and a dependent writes an unpadded `depends_on: [REQ-10]`, the exact-string map misses and the numeric retired check returns true. That lets the stale retired line override the live pending file.
- **Suggested fix:** Require the numeric ID to be absent from on-disk request records before `IsRetiredID` / `isRetiredId` returns true, or normalize numeric padding consistently across both lookups. Requires two simultaneous defects (stale retired line + non-canonical unpadded dependency), so low priority. → report only

---

## Explicit Review Checks

### (a) Entry-Path Sweep

#### Planned Readers (R1–R9 from REQ-778)

| # | Reader | Implementation | Test(s) verified | Verdict |
| --- | --- | --- | --- | --- |
| R1 | CLI dependency graph | `internal/dependencygraph/dependency_graph.go:131-132,267` | `TestBuildGraphResolvesRetiredDependency`, `TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable`, `TestBuildGraphJudgesLiveRecordBeforeRetiredLine`, `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired`, `TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired` | Changed, passes |
| R2 | CLI cleanup Pass 1 capture array | `internal/cleanup/cleanup_plan.go:93`, `actions/cleanup.md:72` | `TestCleanupPlanStaysSilentForRetiredCaptureID` | Changed, passes |
| R3 | CLI cleanup Pass 2 UR lookup | `internal/cleanup/cleanup_plan.go:124-126`, `actions/cleanup.md:85` | `TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest` | Changed, passes |
| R4 | Board dependency annotation | `model.go:549-556,1894-1896` | `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning`, `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable` | Changed, passes |
| R5 | Board verify: checkpoint ghost | `verify.go:739` | `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs` | Changed, passes |
| R6 | Board verify: worktree leftover | `verify.go:1076-1077` | `TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled` | Changed, passes |
| R7 | Board verify: calibration log row | `verify.go:1698-1700` | `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs` | Changed, passes |
| R8 | Board client: status, drawer mentions, Copy | `web/board.js:19-20`, `web/board-core.js:303-318`, `web/board-detail.js:69-73,189-191,252`, `web/board-clipboard.js:219-221`, `generate.go:87-88,792-795`, `serve.go:356-366` | `TestGeneratedBoardDataCarriesRetiredNumbers` (incl. `live_cache`), `TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning` | Changed, passes |
| R9 | Board help text | `web/template.html:323,336,394` | `TestTemplateStatesRetentionWindowInHistoryViews` | Changed, passes |

#### Independent Search Across Both Go Modules and Board JavaScript

| Path / Symbol | What it does | Verdict |
| --- | --- | --- |
| `internal/dependencygraph/dependency_graph.go:131-136,267` (`BuildGraph`, `MissingTargets`, `UnmetDependencies`, `dependencyDepth`) | Core CLI dependency resolution | **Changed** (R1) |
| `internal/nextselection/next_selection.go:125-139,290-300,522` (`Select`, `queueDependencyDepth`) | Reads `graph.NodesByID[id].MissingTargets` and `UnmetDependencies` | **Changed via R1** (verified by `retired_selection_test.go`) |
| `internal/nextselection/next_commands.go:31` | Calls `dependencygraph.BuildGraph` | **Changed via R1** |
| `internal/requeststate/state_plan.go:131-138` (`validateTransition`), `state_commands.go:37` | Claim dependency gate reads `graph.NodesByID` | **Changed via R1** (verified by `retired_claim_test.go`) |
| `internal/lifecycleadvance/queue_commands.go:64,379,606,694` | Queue-mode advance calls `BuildGraph` and reads `node.UnmetDependencies` | **Changed via R1** |
| `internal/finalization/finalization_prepare.go:116`, `finalization_apply.go:280`, `lifecycleadvance/recovery_commands.go:134`, `repairvalidation/already_green.go:255` | State-plan callers passing `dependencygraph.BuildGraph(snapshot)` | **Changed via R1** |
| `internal/cleanup/cleanup_plan.go:93,124,202` (`requestIDExists`, Pass 1, Pass 2) | Capture-array cross-check and loose archive REQ consolidation | **Changed** (R2, R3) |
| `internal/cleanup/cleanup_stale_runs.go:205-229` (`staleRunHoldReason`) | Pass 4 stale-run evaluator builds local `requestsByID` and holds with `"was not found in queue, working or archive"` | **Missed — Finding F1** |
| `internal/toolboxcommands/periodic_check.go:641-706` (`periodicResolveLinks`, `periodicRequestStatus`) | Walks `queue/`, `working/`, `archive/` for a finding's `RepairRequest`; returns absent error for retired REQ | **Missed — Finding F2** |
| `internal/cleanup/cleanup_git.go:264-273,361-397` (`worktreeRequestState`) | Returns `"absent"` when no REQ file exists; `"absent"` already allows removal like `"settled"` | **Correctly unchanged** |
| `internal/doctor/doctor_scan.go:256-344,425-444` | Never builds dependency graph; no missing-id finding; `FAILED-WITHOUT-FOLLOW-UP` reads `addendum_to` in reverse (REQ-776 seam, D-08) | **Correctly unchanged** (pinned by `retired_doctor_test.go`) |
| `internal/nextselection/next_targets.go:54-56,100-102` | Explicit `next REQ-N` / `next UR-N` looks in `queue/` only | **Correctly unchanged** (D-09) |
| `internal/nextselection/next_targets.go:128-151`, `queue_commands.go:484-505` | Gate-repair folding inspects queued repairs only | **Correctly unchanged** |
| `internal/lifecycleadvance/advance_commands.go:51`, `requeststate/state_targets.go:18`, `cleanup/worktree_lifecycle.go:154`, `runstatus/run_status.go:462-473` | Named-file commands (`advance`, `claim`, `worktree new`, `run-status` file lookup) | **Correctly unchanged** (D-09) |
| `internal/runstatus/run_status.go:257-262,353` | Copies `UnmetDependencies` from board `open-work` JSON | **Changed via R4** |
| `internal/publication/answer.go:339-377`, `requeststate/state_plan.go:263-280` | Active UR closure writers; require an existing active or archived UR directory | **Correctly unchanged** |
| `internal/publication/defer_gate.go:151-158` | Checks `snapshot.RequestsByID[gate.RepairID]` for reservation collision and checks `snapshot.RetiredReadError` | **Correctly unchanged** |
| `internal/knowledgecommands/baseline_areas.go:38` | Scans existing request files only | **Correctly unchanged** |
| `queue-kanban/model.go:549-556,1892-1902` (`annotateDependencyState`) | Board dependency readiness and dangling warnings | **Changed** (R4) |
| `queue-kanban/model.go:1031-1046` (`linkRequestsToUserRequests`) | Synthesizes UR grouping node if a live REQ points at an absent UR; emits no warning | **Correctly unchanged** (D-17) |
| `queue-kanban/model.go:1833-1851` (`buildDependencyGraph`) | `DependencyEdge.Resolved` is never read anywhere (only `len(Edges)` prints in `main.go:138`) | **Correctly unchanged** |
| `queue-kanban/open_work.go:189,226` | Emits `ticket.UnmetDependencies` from board model | **Changed via R4** |
| `queue-kanban/timeline.go:463-525` | Projects queue chain using `ticket.UnmetDependencies` | **Changed via R4** |
| `queue-kanban/verify.go:739,1076,1698` | Checkpoint ghost, worktree pipeline state, calibration log | **Changed** (R5, R6, R7) |
| `queue-kanban/verify.go:906-940` (`appendArchivedUserRequestLiveMemberFindings`) | Skips `!memberFound` silently | **Correctly unchanged** |
| `queue-kanban/testing_api.go:201-206` | Testing status write endpoint returns 404 when not in `board.RequestsById` | **Correctly unchanged** (D-09) |
| `queue-kanban/citations.go:461-468,504-520` | Unresolved non-ambiguous body mentions emit `kind: ""` for client handling; `CitedTicketIds` skips empty resolved IDs | **Correctly unchanged** (D-11) |
| `queue-kanban/generate.go:87-88,792-795`, `serve.go:356-366` | Payload retired arrays and live cache invalidation | **Changed** (R8, D-18) |
| `web/board.js:19-20`, `web/board-core.js:303-320`, `web/board-detail.js:69-73,189-191,252`, `web/board-clipboard.js:218-221` | Client retired check, status label, drawer mentions, Copy appendix | **Changed** (R8) |
| `web/board-cards.js:363-374`, `web/board-detail.js:428-443` | Card dependency chips and drawer Depends-on list read `unmetDependencies` and `describeRequestStatus` | **Changed via R4 + R8** |
| `web/board-detail.js:455-467` (`makeTicketLinkList`), `board-filters.js`, `board-timeline.js`, `board-durations.js`, `board-calendar.js`, `board-activity.js`, `board-testing.js`, `board-user-request-summary.js` | Render plain text for non-card IDs or iterate existing cards only; none flags missing IDs | **Correctly unchanged** |

### (b) Unreadable `retired.md` Fails Closed (D-03)

All five surfaces fail closed (never "clean" or "met"):

1. **CLI `IsRetiredID`** (`internal/repositorymodel/retired_records.go:93-95`): requires `snapshot != nil && snapshot.RetiredReadError == "" && snapshot.Retired.HasID(id)`. `DiscoverRepository` sets `RetiredReadError` on an unreadable file, symlink, directory, or unreadable `do-work/` or `do-work/archive/` (`repository_model.go:187-190,201-208`). Tested in `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` and `TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable`.
2. **Board `isRetiredId`** (`model.go:440-442`): requires `board.RetiredReadError == "" && board.Retired.HasID(...)`. `buildBoard` (`model.go:549-556`) calls `readRetiredRecords` once; on error (unreadable, symlink, directory, or unreadable `archive/`), leaves `board.Retired` empty, stores `RetiredReadError`, adds one board warning naming `do-work/archive/retired.md` and saying retired IDs count as missing until readable, and still renders. All four board Go readers (`model.go:1894`, `verify.go:739,1076,1698`) call `board.isRetiredId`. Tested in `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable`.
3. **`generate.go` arrays** (`generate.go:792-795`): populates `RetiredRequestNumbers` and `RetiredUserRequestNumbers` only when `board.RetiredReadError == ""`; both fields carry `omitempty` and are omitted on error. Tested in `TestGeneratedBoardDataCarriesRetiredNumbers`.
4. **`serve.go` live cache** (`serve.go:356-366`): fingerprints `retired.md` mtime and `os.FileMode` via `os.Lstat`, and requires `liveServer.cachedBoard.RetiredReadError == ""`, `(retiredStatErr == nil || os.IsNotExist(retiredStatErr))`, and `cachedRetiredMode == retiredMode` for a cache hit. Mode swaps (regular file to directory, symlink, or chmod 000) and parent-dir errors force a rebuild; failed reads never stay cached. Tested in `TestGeneratedBoardDataCarriesRetiredNumbers/live_cache`.
5. **JavaScript client** (`web/board.js:19-20`, `web/board-core.js:303-320`, `web/board-detail.js:189-191`, `web/board-clipboard.js:218-221`): omitted JSON fields default to `[]`, so `isRetiredTicketId` returns `false`, `describeRequestStatus` returns `"not in tree"`, drawer mentions render `.ticket-missing`, and Copy says `"not found in this queue"`.

### (c) On-Disk File Always Wins Over a Retired Line (D-01)

Verified in every changed reader:
- **R1 CLI graph** (`dependency_graph.go:127-132`): checks `ambiguousIDs[dependencyID] && !duplicateSatisfied` first, then `dependencyNode == nil && snapshot.IsRetiredID(dependencyID)`. Both live pending and ambiguous on-disk records win over `retired.md` (pinned by `TestBuildGraphJudgesLiveRecordBeforeRetiredLine`).
- **R2 & R3 CLI cleanup** (`cleanup_plan.go:93,123-126`): checks `!requestIDExists` and `!exists` before `snapshot.IsRetiredID`.
- **R4–R7 Board Go readers** (`model.go:1893-1896`, `verify.go:739,1074-1077,1696-1700`): check `board.RequestsById` before `board.isRetiredId`. Live records win (pinned by `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning` and `TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled`).
- **R8 Board JS client** (`board-core.js:314-318`, `board-detail.js:166-192`, `board-clipboard.js:218-221`): checks on-disk record and ambiguity (`!request && !resolveTicketMention && !isAmbiguousTicketMention`, `if (ticketTarget)` then `!isAmbiguousTicketMention`, and `if (!referencedTicket.kind)` where Go skips ambiguous mentions) before `isRetiredTicketId`.
- **One narrow edge case (F3, noncritical):** exact-string map lookup vs numeric `HasID` if a dependent uses an unpadded ID (`REQ-10`) while a live `REQ-010` exists on disk alongside a stale retired line.

### (d) Named-File Commands Keep "Not Found" (D-09)

All six checked and confirmed unchanged:
1. `next REQ-N`: `internal/nextselection/next_targets.go:54-56` -> `TARGET-NOT-FOUND`.
2. Per-REQ `advance`: `internal/lifecycleadvance/advance_commands.go:51` -> falls through to queue advance -> `TARGET-NOT-FOUND`.
3. `claim` target: `internal/requeststate/state_targets.go:18-25` -> `REQUEST-NOT-FOUND`.
4. `worktree new`: `internal/cleanup/worktree_lifecycle.go:154-162` -> `WORKTREE-REQUEST-NOT-UNIQUE` (0 request files).
5. `run-status` rows: `internal/runstatus/run_status.go:462-473` (`openRequestFile`) -> `nil`, and `open-work` only lists live open columns.
6. Board testing API: `testing_api.go:201-206` -> HTTP 404 `"is not a REQ in the current do-work tree"`.

### (e) Anti-Bloat Audit

- **New options / flags / env vars:** 0.
- **Files beyond initial 22-file Scope:** 4 files (`serve.go`, `citations_test.go`, `javascript_behavior_a_test.go`, `javascript_behavior_c_test.go`), all accepted in D-22; each fixes a real defect (live cache staleness, or `ReferenceError` in existing isolated JS probes).
- **Production helpers not explicitly named in REQ:** 2 small justified helpers:
  1. `(*Board).isRetiredId` (`model.go:440`) — 1-line package helper mirroring CLI `IsRetiredID`, shared by 4 callers across `model.go` and `verify.go`.
  2. `makeRetiredTicketMention` (`web/board-detail.js:69`) — 5-line helper mirroring existing `makeMissingTicketMention` directly above it.
- **Test helpers not explicitly named in REQ:** 4 small local helpers (`writeRetiredGraphFixture`, `retiredGraphFixture`, `loadRetiredBoardFixture`, `emptyRetiredTicketProbe`).
- **Tests not explicitly named in D-14:** 1 subtest (`TestGeneratedBoardDataCarriesRetiredNumbers/live_cache`), pinning the real `serve.go` cache bug (D-18).
- **Decorative tests:** 0. All 18 D-14 tests exist with exact names and meaningful assertions.

---

## Requirements Checklist

- [x] `depends_on`, `related`, `addendum_to` naming a retired ID counts as resolved — delivered (R1, R4, R8)
- [x] Next-selection selects a pending REQ whose only dependency is retired — delivered (R1 + `retired_selection_test.go`)
- [x] Cleanup Pass 1 missing-capture warning stays silent for retired ID — delivered (R2 + `retired_cleanup_test.go`; plus Pass 2 R3)
- [x] Doctor stays silent for retired IDs — delivered (D-08 lock-in test `retired_doctor_test.go`)
- [x] Board renders with retired IDs absent, no warning for references, retention note in Durations/Calendar/Timeline — delivered (R4–R9 + `serve.go`)
- [x] Uses REQ-777's shared `retired.md` parser — delivered (both modules reuse existing parser; both fixture blocks byte-identical)
- [x] Terminal-resolved status set unchanged — delivered
- [ ] Builder Guidance condition ("every reader that resolves a REQ or UR id to a file or status") — partially delivered (missed `cleanup_stale_runs.go` F1 and `periodic_check.go` F2)

## Acceptance Testing

**Result: Partial** (Implementation and Integration stages exercised locally; Deployment and Live acceptance unassessed.)

Commands run at `835ac687`:
- `cd skills/do-work/tools/do-work-cli && go test -count=1 ./internal/repositorymodel/ ./internal/dependencygraph/ ./internal/nextselection/ ./internal/requeststate/ ./internal/cleanup/ ./internal/doctor/` — **PASS** (all 6 packages ok).
- `cd skills/do-work/tools/do-work-cli && go test -count=1 ./internal/lifecycleadvance/ ./internal/runstatus/ ./internal/repairvalidation/` — **PASS** (all 3 dependent caller packages ok).
- `cd skills/do-work-board/tools/queue-kanban && QUEUE_KANBAN_JAVASCRIPT_PROBES=on go test -count=1 -run 'Retired|JavaScriptBehavior|TicketMention' .` — **PASS** (12.512s).
- `bash do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh` — **PASS** (`REQ-778 probe PASS (10 CLI tests, 8 board tests, both fixture blocks identical)`).
- `cd skills/do-work-board/tools/queue-kanban && go test -count=1 -run 'TestDanglingDependency|TestOpenWork|TestTimeline|TestVerify.*Checkpoint|TestVerify.*Calibration|TestClassifyRequestPipelineState|TestBoardJavaScriptAssemblyStructure' .` — **PASS** (3.407s).
- `git diff --check b9ce73cd..835ac687` — **PASS** (clean).

## Suggested Additional Testing

- **Live acceptance (unassessed):** Open the served board (`queue-kanban serve`) against a fixture with `retired.md` and confirm retired dependency chips, drawer `Depends on` status (`retired`), plain body mentions (no red underline), Copy appendix text, and the retention note on Calendar, Durations, and Timeline.
- **Deployment (unassessed):** Rebuild installed `do-work-cli` and `queue-kanban` binaries after release and verify `do-work cleanup --sweep-stale-runs` once F1 is patched.
- **Edge case:** Verify `cleanup --dry-run` with an unreadable `do-work/archive/retired.md` still reports `CLEANUP-CAPTURE-ID-MISSING` and `CLEANUP-UR-NOT-FOUND`, and `verify` with an unreadable `retired.md` still reports checkpoint/worktree/calibration findings.

## Scores (on the record — not the headline)

**Overall: 80%** (average 90% minus 10-point Partial Acceptance penalty)

| Dimension | Score | Notes |
| --- | --- | --- |
| Requirements | 85% | All R1–R9 delivered; missed Pass 4 stale-run reader (F1) and periodic-check reader (F2) under condition sweep |
| Code Quality | 92% | Clean, surgical, fail-closed Go and JS; exact fixture parity; minor numeric-vs-string edge case (F3) |
| Test Adequacy | 88% | All 18 D-14 tests + `live_cache` pass with verified RED-before-GREEN; no test yet for F1 |
| Scope | 95% | 22 planned + 4 justified D-22 additions, zero bloat, all P-A-U boxes checked |
| Risk | Low | F1 fails safe by holding runs; D-01 and D-03 fail closed everywhere changed |
| Acceptance | Partial | Implementation + Integration tests pass for R1–R9, but F1 leaves Pass 4 stale-run reader unresolved |

## Follow-ups created

None (read-only review; 1 important finding F1 recommended for fix before REQ-776 ships, 2 noncritical findings F2–F3 report only)

---

## Review

**Overall: 80%** | 2026-12-04T00:27:58Z

| Dimension | Score |
| --- | --- |
| Requirements | 85% |
| Code Quality | 92% |
| Test Adequacy | 88% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1: `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go:205-229` (`staleRunHoldReason`) and `skills/do-work/actions/cleanup.md:128` still look only at on-disk request files and hold stale run directories with `"was not found in queue, working or archive"` when a manifest's REQ is retired — impact-user-visible → report only (recommended fix before REQ-776 ships)

**Minor findings:**
- F2: `skills/do-work/tools/do-work-cli/internal/toolboxcommands/periodic_check.go:641-706` (`periodicResolveLinks` / `periodicRequestStatus`) walks only `queue/`, `working/`, and `archive/` without `retired.md`, falling back to `defer` instead of `verify-resolution` for a retired repair REQ — impact-user-visible → report only
- F3: `dependency_graph.go:124-132`, `model.go:1892-1896`, `verify.go:739,1076,1698`, and `web/board-core.js:314-318` combine exact-string on-disk map lookup with numeric `HasID`, so an unpadded dependency (`REQ-10`) could hit a stale retired `- REQ-010` line despite a live `REQ-010` on disk — impact-negligible → report only

**Acceptance:** Partial — Implementation and Integration tests pass across R1–R9 and live cache at `835ac687`, but F1 leaves Pass 4 stale-run cleanup unresolved; Deployment and Live acceptance unassessed.
**Restatement sweep:** skipped (not the wave's last successful integration)
**Suggested testing:** 3 items
**Follow-ups created:** None (3 findings report only; F1 recommended for fix before REQ-776 ships)

*Reviewed by review-work action*
