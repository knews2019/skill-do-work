## Review: REQ-800 (qualify and scope-drift backticked-token path rule)

**Approve** — One shared path predicate replaces the copied split loops, passes every Go and contract test, and shrinks `checks.go` by 14 lines.
Route B | `66dbb44b..9e99861d` (RED `d0e0fc88`, GREEN `fe350cd4`)

### What's built
- `backtickedTokenIsPath` (`skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:755-761`) accepts a backticked token only when it contains `/`, ends in `\.[a-z][a-z0-9]*$`, or names an existing non-directory entry at the repository root.
- `backtickedPathsOnLine` (`checks.go:763-775`) runs that predicate once; `scopeDeclaredPaths`, `allBacktickedPaths`, and `qualificationSummaryEntries` all call it, and `AssociateProjectPaths` (`inventory.go:312`) passes `repositoryRoot`.
- The unused `firstBacktickedPaths` reader and its two unit tests are deleted; two new handler-level tests (`TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile`, `TestScopeDriftIgnoresBacktickedIdentifiersInScope`) pin the rule.

### Decisions / risks for you
- Residual risk from D-01 (documented by builder): lowercase selectors like `entry.path` still read as paths, and an extensionless root file that is not on disk yet (new or already deleted) is not checked.
- Two new edge cases in `os.Lstat` (`checks.go:759-760`, both report only): case-insensitive filesystems (macOS/Windows) match prose tokens like `version` against root `VERSION`, and `os.Lstat` accepts a root symlink to a directory inside a linked worktree.
- Two stale backtick-trap lines remain in `_dev/coordinated-runs/` (left by REQ-799 D-07/D-11 for REQ-800 finalization); delete both at finalization.

### Named checks (a)-(f)
- **(a) Path forms and archive scan:** Pass. The rule accepts relative paths (`skills/x/y.go`, `docs/NOTES`), dotted names (`.gitattributes`, `.gitignore`, `go.mod`, `CHANGELOG.md`), and existing extensionless root files (`VERSION`, `justfile`), while rejecting Go identifiers (`RetryCommand`, `renderThing`), capitalized selectors (`os.Lstat`, `path.Match`, `sync.Once`), calls (`x.Run()`), versions (`0.335.28`), flags (`--dry-run`), finding codes, absent root names (`LICENSE`), and root folders (`build`). Scanning all 775 archived REQs under `do-work/archive/` found 0 real paths dropped on `## Scope` bullets (all 25 distinct accepted no-slash tokens are real files except 1 lowercase selector `viewState.view`; all 104 single-word dropped tokens are headings, flags, CSS classes, constants, finding codes, or Go selectors) and 0 real first-position paths dropped on `## Implementation Summary` bullets (only `` `gofmt -l .` `` in REQ-051, a command).
- **(b) One shared predicate, no second copy:** Pass in `corehelpers`. `git grep -n "Backtick"` and `git grep -n '"`"'` across `skills/do-work/tools/do-work-cli/internal/` show `backtickedTokenIsPath` (`checks.go:755`) is called only at `checks.go:770` inside `backtickedPathsOnLine`, which serves every Scope and Summary reader in `corehelpers` (`scopeDeclaredPaths`, `allBacktickedPaths`, `qualificationSummaryEntries`). Outside `corehelpers`, two older Summary readers remain: `internal/doctor/doctor_scan.go:505-543` (`implementationPaths`, reads only the leading `- \`<path>\`` token so prose identifiers never fool it) and `internal/finalization/finalization_discovery.go:1576-1603` (`implementationSummaryPaths`, splits every Summary line on backticks, used only for legacy crash recovery and intersected against actual dirty git paths at `:170`).
- **(c) Entry-path sweep:** Pass (see full caller list below). Every `qualify`, `scope-drift`, `advance` gate, `associate-files`, and protected-inventory path passes `executionContext.RepositoryRoot` (or `repositoryRoot`) into `backtickedPathsOnLine` -> `backtickedTokenIsPath`.
- **(d) Root-file edge cases and worktree root:** Partial (two Minor report-only findings). `.` and `..` stat directories so `!info.IsDir()` rejects them. Absolute paths (`/etc/passwd`) and space-bearing tokens containing `/` or a lowercase extension (`go test ./...`, `bash _dev/tests/contract-regressions.sh`) hit rule 1 or rule 2 before `os.Lstat` (same behavior as before REQ-800; space-only tokens without `/` or extension are rejected). Worktree root: `commandruntime/command_runtime.go:113-162` sets `RepositoryRoot` from `--repo-root` or `os.Getwd()`, so running inside a worktree root or with `--repo-root <worktree>` checks that worktree's root, and running with `--repo-root <main>` checks main. Two real `os.Lstat` traps exist: (1) on macOS/Windows case-insensitive filesystems, `os.Lstat("version")` matches `VERSION` and `os.Lstat("Justfile")` matches `justfile` (verified live on this repo; `Justfile` occurred in REQ-196 Summary line 92); (2) `os.Lstat` does not follow symlinks, so a root symlink to a directory (such as `node_modules` created by `worktree new` in `worktree_lifecycle.go:504-515`) returns `!info.IsDir() == true` in a linked worktree even though it is a directory in main.
- **(e) Deleted `firstBacktickedPaths` had no production caller:** Pass. `git grep -n "firstBacktickedPaths" 66dbb44b -- skills/do-work/tools/do-work-cli/` returns only its definition (`checks.go:761`) and its two deleted unit tests (`checks_test.go:14`, `:35`). Zero production callers.
- **(f) Anti-bloat:** Pass. 0 unrequested helpers, options, files, or decorative tests. Added only `pathFileExtension` and `backtickedTokenIsPath` (required by REQ), modified only the 3 declared Scope files (`checks.go` 36+/50- = net -14 lines; `checks_test.go` 80+/20-; `inventory.go` 1+/1-), and added only the 2 tests named in D-04 (folding the plan's third test into the table test).
- **Named tests at `9e99861d`:** Confirmed. `TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile` (`checks_test.go:28`) and `TestScopeDriftIgnoresBacktickedIdentifiersInScope` (`checks_test.go:81`) exist and pass (`go test -count=1 -v ./internal/corehelpers/ -run ...`, `bash do-work/runs/work-2026-12-04-145905/REQ-800-probe.sh`: 2 tests passed). RED `d0e0fc88` committed only `checks_test.go` before GREEN `fe350cd4`.

### Entry-Path Sweep
1. `do-work-cli qualify` (`corehelpers/checks.go:262,289,323`): passes `executionContext.RepositoryRoot` to `allBacktickedPaths` and `qualificationSummaryEntries` -> `backtickedPathsOnLine` -> `backtickedTokenIsPath`.
2. `do-work-cli scope-drift` (`corehelpers/checks.go:142,151,152`): passes `executionContext.RepositoryRoot` to `scopeDeclaredPaths` and `allBacktickedPaths` -> `backtickedPathsOnLine` -> `backtickedTokenIsPath`.
3. Compatibility shims (`skills/do-work/tools/checks/qualify.sh`, `scope-drift.sh`): exec `do-work-cli.sh` with `--format text qualify|scope-drift`; `RepositoryRoot` comes from `--repo-root` or cwd.
4. `do-work-cli advance` evidence gates (`internal/lifecycleadvance/evidence_gates.go:70,72,80`): `composeCoreGate` invokes `CommandQualify` and `CommandScopeDrift` with `executionContext` (`RepositoryRoot` preserved) during both `qualify` and `test-gate` phases.
5. `do-work-cli associate-files` / `handleAssociate` (`corehelpers/inventory.go:179,213`), `handleProtectedInventory` (`inventory.go:469`), and `checks/associate-files.sh`: call `AssociateProjectPaths(executionContext.RepositoryRoot, candidates)` -> `allBacktickedPaths(repositoryRoot, ...)` (`inventory.go:312`).
6. `internal/finalization` (`finalization_discovery.go:370,1576`): does not call `corehelpers`; uses `implementationSummaryPaths` only for legacy crash-recovery discovery, intersected against dirty git paths (`:170`).
7. `internal/doctor` (`doctor_scan.go:287,417,483,505`): does not call `corehelpers`; uses `implementationPaths`, which reads only the leading `- \`<path>\`` token per bullet.
8. `internal/repairvalidation` (`already_green.go:202-205`): checks exact equality against the fixed no-op summary string; does not parse backticked tokens.

### Restatement Sweep (UR-214 wave end: REQ-798, REQ-799, REQ-800)
Scanned shipped prose (`skills/`), primes (`_dev/primes/`), and `_dev/coordinated-runs/` (exempting `CHANGELOG.md` and `do-work/archive/`). Note: archived REQ-798 (report-only findings default to "fix none") had no `Restatement sweep:` line, and REQ-799 (one shared coordinator guide folder) recorded `not run (not the last UR-214 integration)`, so both are swept directly here and listed as unread on the Append line per `review-work.md` Step 6.
1. **Report-only findings offering (REQ-798):** 0 stale sentences. Canonical rule lives at `skills/do-work/actions/review-work.md:349`; all other mentions in `skills/` and `_dev/` describe routing (`→ report only`, critical-only auto-queue, explicit `do-work capture`) or defer to Step 10.
2. **Per-run guide copies vs `_dev/coordinated-runs/` (REQ-799):** 0 stale sentences. `CLAUDE.md:27` and `_dev/coordinated-runs/DISPATCH-PROMPTS.md:3` state the shared-folder rule; nothing under `skills/` or `_dev/primes/` asks to copy guides or helpers into run folders.
3. **Every backticked token read as a path (REQ-800):** 0 stale sentences in `skills/` or `_dev/primes/`. **2 stale sentences in `_dev/coordinated-runs/`** (deliberately kept by REQ-799 D-07/D-11 until REQ-800 lands):
   - `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:37`: `"The qualify check reads every backticked token in Scope and Implementation Summary as a path: keep Go identifiers, flags and field names out of backticks there."`
   - `_dev/coordinated-runs/PREDISPATCH-GUIDE.md:17`: `"every backticked token in a "Files I will touch" bullet is read as a path, so keep commands and flags out of backticks there;"` (keep the second clause requiring real paths to be backticked).

### Findings

**Important:**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:37`: stale restatement says qualify reads every backticked token in Scope and Implementation Summary as a path; delete this sentence at REQ-800 finalization (outside REQ-800 Scope, tracked in Discovered Tasks and REQ-799 D-07) — `impact-rule-change` -> report only
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md:17`: stale restatement says every backticked token in a "Files I will touch" bullet is read as a path; remove the first clause and keep the bare-path warning at REQ-800 finalization (outside REQ-800 Scope, tracked in Discovered Tasks and REQ-799 D-07) — `impact-rule-change` -> report only

**Minor:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:759`: `os.Lstat(filepath.Join(repositoryRoot, token))` is case-insensitive on macOS/Windows, so prose tokens like `version` or `Justfile` match root `VERSION` or `justfile` (verified live on this machine; `Justfile` occurred in REQ-196 Summary line 92) and trigger `QUALIFY-PATH-NOT-IN-DIFF` or `SCOPE-UNDECLARED-TOUCH` on macOS while passing on Linux — `impact-user-visible` -> report only
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:759-760`: `os.Lstat` does not follow symlinks, so a root symlink to a directory (for example `node_modules` linked by `worktree new` in `worktree_lifecycle.go:504-515`) returns `!info.IsDir() == true` inside a linked worktree while being rejected as a directory in main — `impact-user-visible` -> report only
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:756`: rule 1 (`strings.Contains(token, "/")`) and rule 2 (`pathFileExtension`) accept backticked shell commands with spaces when they contain `/` or end in a lowercase extension (8 archived Summary bullets, e.g. `` `go test ./...` ``); unchanged from before REQ-800 — `impact-negligible` -> report only

**Nit:**
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go:1576-1603`: `implementationSummaryPaths` keeps a separate backtick split loop outside `corehelpers`, used only for legacy recovery and intersected against dirty git paths (`:170`) — `impact-negligible` -> report only

### Requirements Checklist
- [x] One predicate decides path-ness for every extractor in `checks.go` — delivered (`checks.go:755-775`)
- [x] `backtickedPathsOnLine`, `allBacktickedPaths`, `qualificationSummaryEntries`, and `scopeDeclaredPaths` share the predicate, and `inventory.go:312` passes `repositoryRoot` — delivered
- [x] Non-path-only lines still trigger existing "no backticked paths" results; unmatched-backtick refusals and error texts stay byte-identical — delivered
- [x] Unused `firstBacktickedPaths` and its two tests deleted — delivered (`checks.go`, `checks_test.go`)
- [x] Chosen extension/root-file definition recorded as D-01 and pinned for `VERSION`, `os.Lstat`, `0.335.28`, and the mixed bullet — delivered (`checks_test.go:28-103`)
- [x] `checks.go` net smaller (-14 lines) — delivered

### Acceptance Testing
**Result: Pass** (Implementation and Integration stages exercised)
- `go test -count=1 -v ./internal/corehelpers/ -run "TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile|TestScopeDriftIgnoresBacktickedIdentifiersInScope"`: PASS (both tests).
- `go test -count=1 ./...` from `skills/do-work/tools/do-work-cli`: PASS across all 30 packages.
- `bash do-work/runs/work-2026-12-04-145905/REQ-800-probe.sh`: exit 0 (`REQ-800 GREEN probe: 2 tests passed`).
- `bash _dev/tests/contracts/core-checks.sh`: exit 0 (`core-checks contract probes passed.`).
- Archive corpus check across 775 archived REQs: 0 real paths dropped.

### Suggested Additional Testing
- **Deployment (unassessed):** after release finalization, confirm the installed copy rebuilds `do-work-cli` cleanly and picks up the new predicate.
- **Live acceptance (unassessed):** run `advance` / `qualify` / `scope-drift` on a real REQ whose Scope and Implementation Summary bullets include Go identifiers and flags in backticks on macOS.
- **Edge case:** test a bullet containing lowercase `` `version` `` in a repo with root `VERSION` on macOS, and a linked worktree with a root directory symlink such as `node_modules`.

### Scores (on the record — not the headline)
**Overall: 96%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-800 requirements, D-01 to D-04, and net-smaller constraint met |
| Code Quality | 90% | Clean, 14 lines smaller in `checks.go`; two `os.Lstat` edge cases (macOS case folding, dir symlinks) |
| Test Adequacy | 95% | True RED-before-GREEN, single-rule isolation per row, full Go + contract suites pass |
| Scope | 100% | Exact 3 declared files, 0 bloat; restatement hits are outside Scope |
| Risk | Low | Narrow residual risks (case-insensitive root match, dir symlink in worktree, lowercase selectors) |
| Acceptance | Pass | Implementation and Integration verified |

### Follow-ups created
- None (6 findings report only)

## Review

**Overall: 96%** | 2026-12-04T15:56:32Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 90% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md:37`: stale restatement says qualify reads every backticked token in Scope and Implementation Summary as a path (delete at REQ-800 finalization per REQ-799 D-07) — `impact-rule-change` -> report only
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md:17`: stale restatement says every backticked token in a "Files I will touch" bullet is read as a path (remove first clause at REQ-800 finalization per REQ-799 D-07) — `impact-rule-change` -> report only

**Minor findings:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:759`: `os.Lstat` matches root files case-insensitively on macOS/Windows, so backticked `version` or `Justfile` counts as a path when `VERSION` or `justfile` exists at root — `impact-user-visible` -> report only
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:759-760`: `os.Lstat` does not follow symlinks, so a root directory symlink in a linked worktree (`node_modules` from `worktree new`) returns `!info.IsDir() == true` and reads as a file path — `impact-user-visible` -> report only
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go:756`: backticked commands with spaces containing `/` or a lowercase extension still match rules 1–2 (pre-existing) — `impact-negligible` -> report only
- (Nit) `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go:1576-1603`: `implementationSummaryPaths` keeps a separate backtick split loop outside `corehelpers`, bounded by dirty-path intersection — `impact-negligible` -> report only

**Acceptance:** Pass — Implementation and Integration verified (`go test -count=1 ./...` across 30 packages, `REQ-800-probe.sh`, `core-checks.sh`, and 775-REQ archive scan pass; Deployment and Live acceptance unassessed)
**Restatement sweep:** redefined backticked-token path rule in `corehelpers/checks.go` (`unread for the sweep: REQ-798, REQ-799`; swept all three UR-214 rules directly, found 2 stale lines in `_dev/coordinated-runs/` for REQ-800 and 0 for REQ-798/REQ-799)
**Suggested testing:** 3 items
**Follow-ups created:** None (6 findings report only)
**Verdict:** Approve

*Reviewed by review-work action*
