# REQ-813 hand-back (the strict version reader rejects a plus or minus sign)

Route A (D-01). No pre-flight recorded: Route A records none, so the base gate log was not needed. Branch `worktree-agent-REQ-813-version-reader-rejects-signs`, tip `0b552300`, base `010bab90`.

## Commits
- `60ee3ac4` [REQ-813] RED: version reader test refuses signed parts
- `0b552300` [REQ-813] GREEN: version reader accepts ASCII digits only

## Files
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go` (modified): ParseSemanticVersion only, plus its doc comment.
- `skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go` (modified): four rows in the refused list of TestParseSemanticVersionAcceptsBareThreePartVersionsOnly.
- `docs/product-requirements/core-cli.md` (modified): the REQ-813 Known gap line under `### Versions compare strictly` is deleted.
- No change to `internal/corehelpers/commands.go`.

## Scope changes
- `docs/product-requirements/core-cli.md` joined `write_set` at plan time (D-05), because the REQ's third requirement edits it. `docs/product-requirements/areas.md` is untouched: six other Known gap lines remain (REQ-809 to REQ-812, REQ-814, REQ-815), so the `core-cli` row stays `not covered`. The last REQ of UR-219 to remove a Known gap line must flip that row.

## Red-green evidence
- RED at `60ee3ac4`: `go test -count=1 -run TestParseSemanticVersionAcceptsBareThreePartVersionsOnly ./internal/sharedprimitives/` failed with `shared_primitives_test.go:100: ParseSemanticVersion("+1.0.0") accepted a version the strict rules reject`, the stated reason (`strconv.Atoi("+1")` returns 1).
- GREEN at `0b552300`: the same test passes with all four new rows (`+1.0.0`, `+01.0.0`, `-0.0.0`, `1.+0.0`) refused and every existing row unchanged.

## Verification
- `go test -count=1 ./internal/sharedprimitives/...`: ok (0.3 s).
- `go test -count=1 ./internal/publication/... ./internal/knowledgecommands/...` (the only other callers of ParseSemanticVersion and CompareSemanticVersions): ok (21 s and 11 s).
- `gofmt -l` and `go vet ./internal/sharedprimitives/`: clean.
- GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh` run in the worktree: `REQ-813 probe: 3 tests passed`. At base it also passes, because the new rows do not exist there (D-04).
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: passed; the untracked probe was checked by hand (no `| grep -q`, no process substitution).
- Repository gate not run (the integrator runs it).
- Prime rules for the Kanban board: none applied, no board file changed.

## Decisions
- D-01 Route A. D-02 lessons drop stands (`lessons-do-work-cli.md` over budget, `slugged: partial`). D-03 byte-by-byte ASCII digit check before strconv.Atoi; Atoi keeps the overflow refusal; the dead negative check is removed. D-04 rows added to the existing test, no new test function; the probe names the reader test and the two comparator tests. D-05 `core-cli.md` in `write_set`, `areas.md` untouched. Full text in the REQ's `## Decisions`.

## Discovered Tasks
- None.

## Proposed CHANGELOG entry
**The Strict Version Reader Refuses a Plus or Minus Sign**: the shared version reader of `do-work-cli` now accepts only ASCII digits in each part of `major.minor.patch`. What changes for an installed copy: a version such as `+1.0.0` or `-0.0.0` is now reported as unreadable instead of being read as `1.0.0` or `0.0.0`, so release and install comparisons can no longer pass on a signed version.

## Proposed lesson
- none
