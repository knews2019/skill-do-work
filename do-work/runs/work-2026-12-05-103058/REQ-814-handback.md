# REQ-814 hand-back (capture-files refuses a REQ number a record holds)

Route B. Branch `worktree-agent-REQ-814-capture-refuses-numbers-held-by-records`, tip `7fdb3549c68c37f6e4414dfdbeb8ca1f81832081`, based on `b126b7c8`.

## Commits
- `4b989454` [REQ-814] RED: capture must refuse a number a REQ file or the retired list holds (tests only)
- `7fdb3549` [REQ-814] GREEN: capture-files refuses a REQ number a record holds

## Files
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` — new `captureNumberSnapshot` and `heldRequestPaths`; `BuildCapturePlan` reads one snapshot when the manifest has new REQs and, right after the reservation-marker check, refuses `CAPTURE-COLLISION` for a number held by a REQ file (any folder, any width, filename or frontmatter id) or listed in `do-work/archive/retired.md`, and `CAPTURE-INSPECTION-FAILED` for an unreadable retired list.
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go` — four lock-in tests (names below).
- `docs/product-requirements/core-cli.md` — REQ-814 Known gap line removed; the rule's Proof line names the four new tests.

## Scope changes
- `docs/product-requirements/core-cli.md` joined the write set (the REQ asks for the Known gap edit). Already recorded in the REQ `write_set` and `## Scope`.
- `docs/product-requirements/areas.md` unchanged: Known gap lines for REQ-809, REQ-810, REQ-811, REQ-812 and REQ-815 remain on this branch's base.

## Red-green evidence
- RED at `4b989454`: `go test -count=1 -run '^(TestCaptureRefusesNumberHeldByRequestWithoutMarker|TestCaptureRefusesRetiredRequestNumber|TestCaptureRefusesWhenRetiredListUnreadable|TestCaptureAllowsAddendumAndFoldForHeldNumber)$' ./internal/publication/` — three tests FAIL with `Refusal` nil (all three subtests of the held-file test, the retired test, the unreadable-list test); TestCaptureAllowsAddendumAndFoldForHeldNumber passes by design (over-refusal guard, D-08).
- GREEN at `7fdb3549`: `bash do-work/runs/work-2026-12-05-103058/REQ-814-probe.sh` → `REQ-814 probe: 4 tests passed`.

## Verification
- `go test -count=1 ./internal/publication/...` → `ok` (20.8 s), from `skills/do-work/tools/do-work-cli` in the worktree.
- `go vet ./internal/publication/` clean; `gofmt -l internal/publication/` empty.
- `go test -count=1 -run 'AreaMap|ProductRequirement' ./internal/repositorymodel/` → ok (doc edit sanity).
- No shell case or other Go package runs `capture-files` (`git grep -l capture-files -- '*_test.go' '*.sh'` lists only `internal/publication`).
- `bash _dev/tests/quiet-grep-pipeline-audit.sh` passed; both untracked probes use here-strings, no `| grep -q`, no process substitution.
- Pre-flight probe `REQ-814-preflight-probe.sh` passed at main `17dd008b` (4 existing capture tests).
- Repository gate not run (the integrator runs it). Kanban prime: not applicable, no board files touched.

## Decisions
D-01..D-08 are in the REQ `## Decisions`. The integrator should know:
- D-02: the new check sits after the marker check, so a marker collision keeps its paths.
- D-03: an absent `do-work/` skips the check (bootstrap capture still works); a non-folder `do-work` is left to the existing `CAPTURE-TOPOLOGY-UNSAFE` refusal; any other discovery error refuses `CAPTURE-INSPECTION-FAILED` with path `do-work`.
- D-07: pre-flight was not recorded by this agent. Argv for the coordinator:
  `bash skills/do-work/tools/do-work-cli.sh --repo-root /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 --format json advance REQ-814 --request-path do-work/working/REQ-814-capture-refuses-numbers-held-by-records.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-05-103058/REQ-814-preflight-probe.sh`

## Discovered Tasks
- none

## Proposed CHANGELOG entry
**Capture refuses a REQ number that a record still holds.** `capture-files` now refuses a new REQ whose number an existing REQ file holds (in queue, working or archive, at any digit width, by filename or frontmatter id) or that `do-work/archive/retired.md` lists, even after the reservation marker is reaped; an unreadable retired list refuses too. What changes for an installed copy: a capture manifest that reuses a committed or retired number now stops with `CAPTURE-COLLISION` (or `CAPTURE-INSPECTION-FAILED`) and writes nothing; addenda and folds are unaffected.

## Proposed lesson
- none (the fix copies the `defer-gate` check; REQ-777 already records the retired-id rule).

## Integration seams
- `docs/product-requirements/core-cli.md`: REQ-811, REQ-812, REQ-815 each drop their own Known gap line; expect a trivial adjacent-line conflict only if a sibling edits lines 585-590.
- `internal/repositorymodel/repository_model.go`: REQ-816 deletes FindRepositoryRoot and ReserveNextRequestID there. This REQ uses only DiscoverRepository, RepositorySnapshot fields and RetiredRecords.HasRequest, none of which REQ-816 removes.
