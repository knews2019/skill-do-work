## Review: REQ-786 (second-run retire append and rollback test)

**Approve** — Both tests pin every requirement for appending to and rolling back `do-work/archive/retired.md`, reuse existing helpers, and fail under targeted mutations.
Route B | `2a7bb6ca` (`e7d77a71..2a7bb6ca`)

### What's built
- Added `retireSecondRunFixture`, `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes`, and `TestRetireSecondCommitRollbackKeepsExistingRetiredList` to `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (+100 lines, no new imports, no production edits).
- Closes review finding M2 of REQ-776 (the retire command), captured as F4 in UR-205 (UR-202 run follow-ups).

### Decisions / risks for you
- **D-07 (`appendedBeforeFailure` hook check):** Inside `beforeRetireDelete`, the rollback test checks `len(onDisk) > len(firstList)` before injecting the delete error (`retire_test.go:693-694`). This is a real pin, not decorative: without it, a failure before `writeRetiredList` would leave `retired.md` untouched and make rollback pass vacuously (D-05). Under mutation M2 (dropping earlier bytes), the rewritten list matches `firstList`'s length, so the hook fails the rollback test too. That extra catch is harmless and documented in D-07.

### Findings
**Important:** None
**Minor:** None
**Nit:** None

### Requirements Checklist
- [x] Second `retire --commit` on existing `retired.md` (`retire_test.go:621-645`).
- [x] Earlier bytes stay an exact prefix (`retire_test.go:662-664`).
- [x] Exactly one new batch heading appended, followed by new lines (`retire_test.go:665-669` + `ParseRetiredRecords` attributing new ids to `secondBatch`).
- [x] `ParseRetiredRecords` returns the union with each id carrying its own batch commit (`retire_test.go:670-678`).
- [x] Change kind `append` reported for `retired.md` (`retire_test.go:649-657`).
- [x] Failed second run leaves pre-existing `retired.md` byte for byte (`retire_test.go:684-716`).
- [x] Mutation proof and named tests in REQ-786 (M1, M2, M3 verified).

### Helper Reuse & Anti-Bloat
- **Helpers reused:** `retireBaseFixture`, `commitCleanupFixture`, `runCleanupGit`, `runRetireCLI`, `retireFindingsFor`, `retireCodes`, `writeCleanupFile`, `retireInput`, `retireRequest`, `retireTreeBytes`, `requireSameTree`, `requireEmptyIndex`, `beforeRetireDelete`. Zero decorative assertions.
- **Anti-bloat (items not named by REQ-786):** 0 files, 0 options, 0 tests, 0 production helpers. The 1 new test helper (`retireSecondRunFixture`, 18 lines) is shared by both tests and declared in REQ-786 Scope and D-02.

### Entry-Path Sweep (`do-work/archive/retired.md` writers)
Repo-wide grep confirms `writeRetiredList` (`retire_apply.go:162`) is the sole writer; all other CLI, Kanban board, and action references are read-only.
1. Create branch (`!plan.retiredExisted`, `CreateExclusiveAt`, kind `create`) — **covered** by `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks` (`retire_test.go:248`).
2. Append branch (`plan.retiredExisted`, `ReplaceExisting`, kind `append`) — **covered now** by `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` (`retire_test.go:643`).
3. `planChanges` empty-existing and missing-newline sub-branches (`retire_plan.go:637-643`) — **not covered** (low-risk edge cases outside REQ-786).
4. Rollback of newly created `retired.md` (`git_transaction.go:1138-1175`) — **covered** by `TestRetireCommitRollsBackWhenAnyDeleteFails` (`retire_test.go:520`).
5. Rollback of tracked pre-existing `retired.md` (`restoreTrackedFromHead`, `git_transaction.go:1136,1221`) — **covered now** by `TestRetireSecondCommitRollbackKeepsExistingRetiredList` (`retire_test.go:684`).
6. Post-write verification rollback (`verifyRetiredList`, `retire_apply.go:88,188`) — **exercised** on every `--commit` run (triggered by M2).

### Acceptance Testing
**Result: Pass** (Implementation and Integration verified locally; no deployment/live stage for a test-only change)
- `go test -count=1 -v -run 'Retire' ./internal/cleanup/`: 13/13 pass (6.77s); `go vet` and `gofmt` clean.
- Overlay mutations (no repo edits): M1 (prepend batch, `retire_plan.go:644`) fails append test (`:663`); M3 (skip `restoreTrackedFromHead`, `git_transaction.go:1221`) fails rollback test (`:709,711`).

### Suggested Additional Testing
- Edge case: `retire --commit` when pre-existing `retired.md` lacks a trailing newline (`retire_plan.go:641-643`) or is empty/whitespace-only (`retire_plan.go:637-639`).

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All 6 requirements, rollback, and mutation proof delivered |
| Code Quality | 100% | Reuses helpers, no new imports, vet/fmt clean |
| Test Adequacy | 100% | Append and rollback pinned; M1/M2/M3 fail target tests |
| Scope | 100% | 1 declared test file only; D-07 documented |
| Risk | None | Test-only change |
| Acceptance | Pass | Implementation and Integration verified locally |

### Follow-ups created
- None (0 findings report only)

## Review

**Overall: 100%** | 2026-12-04T09:27:12Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation and Integration verified (13/13 retire tests pass; M1 prepend and M3 skip-restore overlays fail their target tests).
**Restatement sweep:** nothing redefined
**Suggested testing:** 1 item
**Follow-ups created:** None (0 findings report only)

*Reviewed by review-work action*
