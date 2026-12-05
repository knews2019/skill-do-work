## Review: REQ-814 (capture refuses held REQ numbers)

**Approve** — `BuildCapturePlan` refuses held/retired numbers before writes; tests pass; 0 bloat; 2 noncritical findings. Route B | `22a161b1..42a4beec`.

### Checks
1. **ENTRY-PATH SWEEP:** *Now check:* `capture-files` (`publication_commands.go:69`) & `answer` `override_capture` (`answer.go:411`, sole other `BuildCapturePlan` caller) — queue/working/archive (flat & UR), filename/frontmatter id, any width, retired/unreadable retired list, markers; addenda mint new ids (checked); folds edit existing files (`capture_files.go:166-181`, `defer_gate.go:102-146`, allowed). *Already check:* `queue-kanban next-req` (`allocate.go:46-104`, `walk.go:113`) & unused `ReserveNextRequestID` (`repository_model.go:426-472`, deleted by REQ-816, dead-code removal). *Gap:* `defer-gate` create (`defer_gate.go:147-176`) checks retired (int), unreadable retired & markers, but REQ files only by exact `RequestsByID` (`:151`), missing width/filename holds (F2).
2. **(a)-(e):** (a) Pass: `DiscoverRepository` + `heldRequestPaths` (`capture_files.go:138-147,220-233`) refuse `CAPTURE-COLLISION` naming holding path/`retired.md` before writes. (b) Pass: `addendum_to` & `Folds` allowed. (c) Pass: `RetiredReadError` refuses `CAPTURE-INSPECTION-FAILED` (`:142-144`). (d) Pass: 1 snapshot if `len(capture.Requests)>0` (`:94-101`); 0 cost without new REQs. (e) Pass: 0 refs to `FindRepositoryRoot`/`ReserveNextRequestID`.
3. **ANTI-BLOAT:** 0 extra files (3/3), 0 options, 0 decorative tests (4 D-05), 2 helpers (`captureNumberSnapshot`, `heldRequestPaths`, 24 lines).
4. **Tests (`42a4beec`):** `go test -count=1 -run 'TestCapture' ./internal/publication/` PASS (0.73s; 4 claimed + 5 existing); package PASS (21.5s).

## Review

**Overall: 93%** | 2026-12-05T12:35:00Z | Verdict: Approve

| Dimension | Score |
|---|---|
| Requirements | 88% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:**
- **F1** (`docs/product-requirements/areas.md:10`, noncritical): Last `core-cli.md` gap gone (REQ-815, stage-exact-deletion, merged; REQ-816 skips `areas.md`), yet `core-cli` stays `not covered`, so `retire` (`retire_plan.go:402`) holds URs. Fix: set `covered` — impact-user-visible -> report only
- **F2** (`defer_gate.go:151`, noncritical): Create checks exact `RequestsByID`, so other widths (`REQ-0005` vs `REQ-005`) or filename-only holds bypass `DEFER-GATE-REPAIR-COLLISION` (`core-cli.md:583`). Fix: reuse `heldRequestPaths` + test — impact-rule-change -> report only

**Minor findings:** None
**Acceptance:** Pass — Implementation & Integration (`TestCapture` + `publication`).
**Restatement sweep:** `core-cli.md:585` updated; `areas.md:10` stale (F1); `core-cli.md:583` overstates repair (F2).
**Suggested testing:** 2 (flat archive; `override_capture`).
**Follow-ups created:** None (2 findings report only)
*Reviewed by review-work action*
