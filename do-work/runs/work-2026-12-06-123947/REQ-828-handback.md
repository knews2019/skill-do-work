# REQ-828 hand-back

Route B, UR-224. Builder branch `t3/defer-gate-discovery` started at `8efb897c`.

## Commits

- RED `e7cb8f52f0474ab98bc011b7be262841f4897b00` reproduces both committed duplicates.
- GREEN `16a138f8b145194b5115f7fd1f5d9a4b0a539e3d` records unreadable request directories and refuses issuance.

## Files

Under `skills/do-work/tools/do-work-cli/internal/`:

- `repositorymodel/repository_model.go` collects repository-relative paths from walk errors in the same sections that populate the request list.
- `publication/capture_files.go` checks the scan before issuing any captured request number.
- `publication/defer_gate.go` checks the scan in the fresh repair branch.
- `publication/publication_commands_test.go` runs both registered handlers with JSON manifests and `--commit`.

The proposed working REQ, both probe scripts, compiled CLI cases and test logs are in `/tmp/work-2026-12-06-123947/828/`.

## Scope changes

None.

## Red-green evidence

Each fixture committed an earlier REQ-901, made its archive folder mode 000 and verified that directory listing failed with a permission error. Before the fix each command committed a duplicate request and reservation. After the fix each returned its inspection failure and named `do-work/archive/UR-100`. The assertions checked all new destination paths, HEAD and clean index and working-tree state, including the parent and checkpoint.

## Verification

- Focused baseline and private advance preflight passed. The coordinator's gate at `28fc4bec` passed in 146 seconds. Only release metadata, board lessons and queue records changed before the builder base. Preflight evidence is in scratch for installation by the coordinator.
- The GREEN probe passed both named subtests under an ordinary user. A privileged user who can read a mode-000 directory will skip the test, and the focused probe requires explicit PASS lines.
- Fresh full package suites passed for `internal/publication` (25.786 s) and `internal/repositorymodel` (0.657 s).
- Compiled CLI checks passed seven cases. Both commands exited 1 for the unreadable archive child and the unreadable archive root, reported the exact folder and preserved state. Both exited 0 with an unreadable unrelated run directory. Folding a committed existing repair with an unreadable archive child succeeded.
- The quiet-grep audit and diff whitespace check passed.

## P-A-U

Planned against the existing walk, reproduced both committed duplicates, then verified the corrected commands and their controls.

## Decisions

Discovery retains skipped directory paths alongside its existing warnings. The planners consult those paths only when issuing numbers. An ordinary existing-repair fold continues to use its existing authority checks.

## Discovered Tasks

None.

## Integration seams

The discovery snapshot has one new slice. Existing warnings and retired-list evidence remain available to other consumers. The code changes are confined to discovery and publication.

## Proposed CHANGELOG entry

**Request publication reports unreadable request directories.** Capture and gate-repair creation now report the folder that prevented a complete number check and stop before creating a request or reserving its number.

## Proposed lesson

- A request number can appear free in a partial directory walk. Carry scan completeness from the traversal into every operation that issues a number.

## Lessons read

CLI prime and the CLI lessons on traversal-backed projections and guarding shared entry paths.
