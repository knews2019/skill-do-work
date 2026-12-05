# REQ-819 hand-back

Route B. Branch `worktree-agent-REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot` is clean at `89908293` (base `282f5811`).

## Commits

- `c22e415c` [REQ-819] RED: prove mixed-width repair ID collisions
- `89908293` [REQ-819] GREEN: reject held repair numbers and drop the reservation snapshot

## Files

- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` — checked that the create branch uses the shared held-number helper with the existing finding code and guard order.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` — checked that the fixture reaches the create branch with a canonical reservation path and requires every holding path in sorted order.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` — checked that the field, type, parser, fill, and sort are gone and that directory exclusions and stray-path evidence are preserved.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` — checked the nested stray path, direct-file exclusion, and separation from collision evidence.
- `docs/product-requirements/core-cli.md` — checked the discovery exception and removed the ordering requirement and proof for the deleted projection.

## Scope changes

None. The five paths match the declared scope and have no overlap with REQ-818. Kanban board prime rules did not apply.

## Red-green evidence

`TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` failed at `c22e415c` with a nil refusal for repair `REQ-0005`. At GREEN it passed by requiring `DEFER-GATE-REPAIR-COLLISION` with all three paths, including `do-work/archive/REQ-005-x.md`. The base-tree probe also exited 1 because the named test was absent.

## Verification

- Pre-flight probe passed on main at `7984e1c7` with five named tests. The classifier reports `preflight` with `ADVANCE-GATE-INPUT-REQUIRED`. The diff from the gate revision `79ebd4c1` outside `do-work/` contains only release files and the CLI lessons file.
- Pre-flight was not recorded. The coordinator records it from ROOT against the green gate at `79ebd4c1` (exit 0, 188 s) and appends the Pre-Flight section. Exact command:

  ```bash
  bash skills/do-work/tools/do-work-cli.sh --repo-root /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 --format json advance REQ-819 --request-path do-work/working/REQ-819-defer-gate-held-ids-and-dead-reservation-snapshot.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-05-173116/REQ-819-preflight-probe.sh
  ```

- GREEN probe passed. Run it from the candidate tree using the absolute path to this run’s `REQ-819-probe.sh`.
- `go test -count=1 ./internal/publication/... ./internal/repositorymodel/...` passed (33.440 s, 0.683 s).
- `go build ./...` and `go vet ./...` passed with Go 1.27.4. `gofmt -l` was empty for all edited Go files. `git diff 282f5811 --check` passed.
- `git grep` found neither reservation snapshot symbol under `skills/`. Both probe scripts passed `bash -n` and the quiet-grep scanner. The tracked-file quiet-grep audit passed.
- The integrator owns the repository gate.

## Decisions

- **D-01.** Route B accounts for the discovery check. Both publication writers now use the same held-number helper.
- **D-02.** Discovery continues to enter the reservations directory so doctor can report nested REQ-shaped stray files. Direct files remain excluded from discovery records. Collision evidence is built from lifecycle REQs. Publication continues checking markers through its own reader.
- **D-03.** The collision test uses the canonical marker spelling with a wider repair ID and fixtures for filename-only and frontmatter-only holds.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Reject Repair IDs Already Held at Another Digit Width**

What changes for an installed copy — `defer-gate` refuses a new repair when an existing REQ filename or frontmatter ID holds the same number. The collision names every holding path.

## Proposed lesson

- Before removing a snapshot projection, trace the traversal it enabled. The reservation markers had no reader, but the same directory walk still exposed nested stray REQ files to doctor.
