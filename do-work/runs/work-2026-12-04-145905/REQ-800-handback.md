# REQ-800 hand-back (plan-and-build agent)

Route B. Branch `worktree-agent-REQ-800-qualify-backticked-token-path-rule`, tip `fe350cd4`, base `e725151d` (code identical to main `682f64f0` in `internal/corehelpers/`).

## Commits
- `d0e0fc88` [REQ-800] RED: qualify and scope-drift read backticked identifiers as paths
- `fe350cd4` [REQ-800] qualify and scope-drift read a backticked token as a path only when it looks like one

## Files
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks.go` (modified): new `pathFileExtension` and `backtickedTokenIsPath`; `backtickedPathsOnLine` applies the predicate; `allBacktickedPaths` and `qualificationSummaryEntries` call it instead of their own split loops; the three readers take the repository root; `firstBacktickedPaths` deleted. Net 14 lines smaller.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/checks_test.go` (modified): two new tests; the two tests of the deleted reader removed; one existing test passes a root.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified): association passes its repository root.

## Scope changes
- `inventory.go` added to the write set at planning (the reader signature gained a root parameter); recorded in frontmatter and Scope.
- The planned third test (a separate qualify mixed-bullet case) was folded into the table test (D-04 amended). The GREEN probe names the two final tests.
- Whole diff is 117+/71- because of the tests; `checks.go` itself is net smaller.

## Red-green evidence
- RED at `d0e0fc88`: the table test fails with 10 lines "<token> was read as a path" (`RetryCommand`, `renderThing`, `--dry-run`, `os.Lstat`, `path.Match`, `0.335.28`, `x.Run()`, `RETIRE-LESSONS-INDEX-BLOCKED`, `LICENSE`, `build`); the scope-drift test fails with SCOPE-DECLARED-NOT-TOUCHED on REQ-792's identifiers.
- GREEN at `fe350cd4`: `bash do-work/runs/work-2026-12-04-145905/REQ-800-probe.sh` prints "REQ-800 GREEN probe: 2 tests passed".
- Mutations (one per rule, REQ-791 lesson): disabling the slash rule fails on `docs/NOTES`, the extension rule on `missing.go`, the root-file rule on `VERSION` and `justfile`, and the non-directory condition on `build`.

## Verification
- `go test -count=1 ./internal/corehelpers/ ./internal/lifecycleadvance/`: ok (11.0s, 62.3s).
- `go test -count=1 ./internal/finalization/ ./internal/doctor/ ./internal/repairvalidation/ ./internal/requeststate/ ./internal/hookcommands/` (every other package whose tests write an Implementation Summary): all ok.
- gofmt and go vet clean. The repository gate was not run (integrator's job).
- No board change, so `_dev/primes/prime-kanban-board.md` rules did not apply.

## Decisions
D-01 to D-04 are in the REQ. Short form: a token is a path when it contains `/`, ends in `\.[a-z][a-z0-9]*`, or names an existing non-directory entry at the repository root. Accepted: `skills/x/y.go`, `CHANGELOG.md`, `.gitattributes`, `VERSION`, `justfile`. Rejected: Go identifiers, selectors with an uppercase member (`os.Lstat`), calls (`x.Run()`), flags, finding codes, versions (`0.335.28`), absent extensionless names (`LICENSE`), root folders (`build`). Residual risk: a lowercase selector such as `entry.path` still reads as a path, and an extensionless root file claimed new or deleted (absent on disk) is not checked.

## Discovered Tasks
- The backtick trap note in the run guides (`PREDISPATCH-GUIDE.md:18` "every backticked token ... is read as a path", `INTEGRATOR-GUIDE.md:81`) is stale once this ships. `_dev/coordinated-runs/` does not exist on main yet, so per the REQ's Dependencies REQ-799 leaves the note out; nothing for this REQ to delete.

## Proposed CHANGELOG entry
**Qualify and scope-drift ignore Go identifiers and flags in backticks.** The qualify and scope-drift checks read a backticked token on a Scope or Implementation Summary bullet as a file path only when it contains a slash, ends in a file extension, or names an existing file at the repository root (such as `VERSION`). What changes for an installed copy: a REQ that writes a function name, flag, finding code or version in backticks beside its paths no longer gets QUALIFY-CLAIMED-PATH-MISSING, SCOPE-UNDECLARED-TOUCH or SCOPE-DECLARED-NOT-TOUCHED for it.

## Proposed lesson
- [family: closed-enumeration-for-a-condition] REQ-800: **"looks like a path" needs a third test beside slash and extension.** The literal rule counts `os.Lstat` and `0.335.28` (`path.Ext` is ".Lstat", ".28") and drops `VERSION` and `justfile`; a lowercase-led extension plus "exists at the repository root" keeps every path the archive's Scope and Summary bullets used and drops every identifier that caused a refusal. Pinned by `TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile`, one accepted row per rule.
