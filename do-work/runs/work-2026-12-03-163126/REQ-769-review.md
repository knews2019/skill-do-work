# Review: REQ-769 (cleanup Pass 5 hidden edits, invoking checkout claims, offline locked worktrees)

**Approve** — All three fixes from UR-199 (external review of 0.335.1) work as requested, pass tests, and add zero bloat.
Route B | `4cccab39` (diff `19eb9e1d..4cccab39`)

### What's built
- `worktreeDirtyPaths` hashes present flagged index entries (non-`H` tags from `git ls-files -v -s -z`) via `git hash-object --stdin-paths` and marks content edits dirty.
- `ApplyWorktreeRepairs` reads request state from both the primary checkout and the invoking checkout, protecting a builder lane when either protects it.
- `gitDir` falls back to the common Git directory for any missing path. `cleanupCandidates` skips missing metadata on locked offline checkouts instead of aborting enumeration.

### Decisions / risks for you
- **Mode-only change on a flagged file (D-03, D-10):** Acceptable for REQ-769 (cleanup Pass 5 fixes). File content is unchanged, a future mode check must honor `core.filemode`, and a report-only task exists.

### Findings

**Critical:** None.
**Important:** None.

**Minor:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:470-484` — **Minor.** `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` tests edited flagged files and a deleted sparse file, but not a present unchanged flagged file. Failure scenario: the sparse subtest deletes `tracked.txt`, so `len(flagged)` is 0 and `git hash-object --stdin-paths` never runs in any clean test. A bug that errors or flags all present entries dirty would still pass while retaining clean checkouts. Fix: add a subtest with an unchanged flagged file and assert planned removal — `impact-negligible` → report only.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go:388` — **Minor.** Under D-01, `worktree cleanup` refuses hidden edits with `WORKTREE-DIRTY` and lists the file in `AffectedPaths`, but `NextArgv` runs `git -C <path> status --short`. Failure scenario: that command prints nothing because Git hides flagged edits from `git status`. Fix: suggest `git ls-files -v` when a hidden edit triggers `WORKTREE-DIRTY` — `impact-user-visible` → report only.

### Specific Checks
1. **RED-before-GREEN (F1, F3, F8):** Confirmed against `19eb9e1d` and commits `924a8c68` (tests) then `51a30ebc` (fixes). On `19eb9e1d`, `TestCleanupKeepsCheckoutWithHiddenTrackedEdit` failed because `worktreeDirtyPaths` ran only `git status --porcelain=v1 -z` and deleted both edited checkouts. `TestCleanupReadsRequestStateFromInvokingCheckout` failed because `ApplyWorktreeRepairs` read only `mainRoot` (`settled`) and planned removal of the claimed lane. `TestCleanupPassesOfflineLockedWorktree` failed because `gitDir` checked only `tree.Prunable` and returned `WORKTREE-ENUMERATION-FAILED`.
2. **Sparse and equal-blob controls:** Absent flagged files hit `os.IsNotExist` and stay clean (tested). Present unchanged flagged files match `entry.blob` via `git hash-object --stdin-paths` (verified in code and on `"CLAUDE.md"` against `git ls-files -v -s`), but lack an automated subtest (Minor finding 1).
3. **D-01 callers:** Only `safeCheckout` (plan and recheck), `worktree status`, and `worktree cleanup` call `worktreeDirtyPaths`. `corehelpers/handoff.go` reads only `OwnedWorktreeLinks` and stays green. All callers handle the new answer right, aside from `worktree cleanup`'s `NextArgv` hint (Minor finding 2).
4. **Known gap (mode-only change):** Acceptable for REQ-769. The requirement names content edits, no content is lost, and D-03/D-10 document it.
5. **Correctness details:** `ls-files -v -s -z` splits on NUL and first tab (preserving tabs in paths), skips stage `!= 0`, and fails closed to dirty on non-regular modes or `\n`. C-style quoting (`\`, `"`, `\r`) preserves leading quotes and carriage returns for `hash-object --stdin-paths`. `os.SameFile(nil, ...)` returns `false` on `os.Stat` errors and fails closed via `DiscoverRepository`. State precedence blocks when either checkout is neither `settled` nor `absent`. Moving `attached[tree.Name]++` above `gitDir` keeps an offline locked branch out of unattached candidates even when metadata is missing. `gitDir` `os.Lstat` handles missing locked paths while still reading rebase and bisect markers when metadata exists.
6. **Anti-bloat:** 0 new files, 0 new exported symbols, options, or flags, 0 new package helpers, 0 decorative tests. Added one 4-line local struct (`flaggedEntry`) and the three D-07 tests.

### Acceptance & Suggested Testing
- **Pass (Implementation, Integration):** `go test -count=1 ./internal/cleanup/... ./internal/corehelpers/...` (21.7s, 8.0s), `go vet ./internal/cleanup/...`, `gofmt -l internal/cleanup/`, and `git hash-object --stdin-paths` check all passed.
- **Unassessed:** Deployment and Live acceptance (version bump, changelog mirror, installed CLI).
- **Suggested:** Add an unchanged-flagged-file subtest to `cleanup_git_test.go` and a hidden-edit test to `worktree_lifecycle_test.go`.

## Review

**Overall: 95%** | 2026-12-03T16:56:19Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 85% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:**
- `cleanup_git_test.go:470-484`: missing automated subtest for a present unchanged flagged file — `impact-negligible` → report only
- `worktree_lifecycle.go:388`: `worktree cleanup` `WORKTREE-DIRTY` `NextArgv` runs `git status --short`, which hides flagged edits — `impact-user-visible` → report only

**Acceptance:** Pass — Implementation and Integration verified via `go test`, `go vet`, and `gofmt` (Deployment/Live acceptance unassessed)
**Restatement sweep:** nothing redefined (not wave end, sweep skipped)
**Suggested testing:** 2 items
**Follow-ups created:** None (2 findings report only)
**Verdict:** Approve

*Reviewed by review-work action*
