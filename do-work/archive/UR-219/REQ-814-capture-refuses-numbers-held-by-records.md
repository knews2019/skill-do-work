---
id: REQ-814
title: 'capture-files refuses a REQ number an existing REQ or the retired list holds'
status: completed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/publication/capture_files.go, skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go, docs/product-requirements/core-cli.md, docs/product-requirements/areas.md]
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-05T10:55:05Z
  basis:
    - Route B
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-05T10:52:34Z
dispatch_at: 2026-12-05T10:52:54Z
builder_handback_at: 2026-12-05T12:25:55Z
integration_at: 2026-12-05T12:26:12Z
review_at: 2026-12-05T12:46:24Z
heavy_verified_at: 2026-12-05T12:46:41Z
heavy_verified_revision: 7e4e843bce5f0fe17f59c361d2a70d8b6686e560
kb_status: pending
commit: 7e4e843bce5f0fe17f59c361d2a70d8b6686e560
completed_at: 2026-12-05T12:46:55Z
release_at: 2026-12-05T12:46:55Z
---
# Capture-files Refuses a REQ Number an Existing REQ or the Retired List Holds
## What
`capture-files` checks only reservation markers and its own exact destination paths (`internal/publication/capture_files.go`, near lines 120-126 and 161-170). Once the reaper removes a committed REQ's marker, a manifest can capture the same number again under another slug, and a retired number is never checked. Make capture refuse any number another record holds, the way `defer-gate` does (`internal/publication/defer_gate.go`, near lines 150-161).
## Requirements
- Before any write, `capture-files` refuses with `CAPTURE-COLLISION` when the snapshot already has a REQ file with the same number (any folder, any digit width, by filename or frontmatter id), or when `do-work/archive/retired.md` lists the number. An unreadable retired list refuses with `CAPTURE-INSPECTION-FAILED`.
- A capture that adds an addendum or fold to an existing REQ (not a new id) is not refused by this check.
- Lock-in tests: a manifest reusing the number of a committed REQ whose marker is gone is refused with nothing written, and a manifest using a retired number is refused.
- When this REQ completes, update the Known gap line of the rule `### Any spelling of a number blocks a new capture or repair` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A number any record still claims must never be issued twice (kanban-board rule `### The next number is one past every number in use`). Duplicate ids corrupt dependencies and history. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** In `capture_files_test.go`, commit a REQ-005 file with no reservation marker, then capture a new REQ-005 with another slug.
**Why RED now:** The capture succeeds, because only markers and exact paths are checked.
**GREEN when:** The capture refuses with `CAPTURE-COLLISION` and writes nothing, and the retired-number case refuses too.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-substantive`: several refusal cases and a writer change.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Route B from the Exploration and Scope sections: one held-number check in BuildCapturePlan, copied from the defer-gate create branch, right after the reservation-marker check (D-01..D-03); four lock-in tests (D-05); drop the REQ-814 Known gap line (D-06). (from the builder hand-back)
- [x] **[APPLY]:** RED 4b989454 added the four tests; GREEN 7fdb3549 added captureNumberSnapshot and heldRequestPaths in capture_files.go and edited docs/product-requirements/core-cli.md. Only the three planned files changed. (from the builder hand-back)
- [x] **[UNIFY]:** go test -count=1 ./internal/publication/... ok; go vet and gofmt -l clean on internal/publication; AreaMap/ProductRequirement repositorymodel tests ok; quiet-grep-pipeline-audit passed; diff reviewed per file: capture_files.go (check placement, no debug output), capture_files_test.go (four named tests), core-cli.md (one gap line removed, Proof line extended). (from the builder hand-back)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** One new check in `BuildCapturePlan` (`skills/do-work/tools/do-work-cli/internal/publication/capture_files.go`), copied from the create branch of `defer-gate`, plus lock-in tests in the same package and one doc line. The REQ names the function and the model to copy; the reads needed are the capture planner, the defer-gate check and the repository snapshot. No design choice needs a Planning step.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — The check reads one repository snapshot (repositorymodel.DiscoverRepository), taken once before the REQ loop and only when the manifest has new REQs. For each new REQ it refuses `CAPTURE-COLLISION` when any snapshot REQ file holds the same number by its filename id or its frontmatter id. Numbers are compared as integers after the permissive `REQ-` prefix parse, so any digit width matches. A retired number refuses `CAPTURE-COLLISION` with the path `do-work/archive/retired.md`, and an unreadable retired list refuses `CAPTURE-INSPECTION-FAILED` with the same path. Value: the same rule and codes shape that `defer-gate` already uses. Risk: one full tree walk per capture; the walk is the one every other command already pays.
- **D-02 (DECIDE & STATE, plan)** — The check runs inside the REQ loop right after the existing reservation-marker check, so the marker finding keeps its paths and its earlier position. The refusal names every holding file (`do-work/` plus its relative path), sorted, as the paths.
- **D-03 (DECIDE & STATE, plan)** — When `do-work/` does not exist, nothing can hold a number, so the check is skipped (the bootstrap capture keeps working). When `do-work` exists but is not a real folder, the check is skipped too, because the existing topology check refuses that capture with `CAPTURE-TOPOLOGY-UNSAFE`. Any other discovery error refuses `CAPTURE-INSPECTION-FAILED`.
- **D-04 (DECIDE & STATE, plan)** — An addendum or fold is not refused: an addendum is a new REQ with its own new number that only names the old one in addendum_to, and a fold is a replace of an existing file, which the new check never reads. A test pins both.
- **D-05 (DECIDE & STATE, plan)** — The lock-in tests, in `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go`, with these exact names: TestCaptureRefusesNumberHeldByRequestWithoutMarker (subtests: an archived file, a working file with a four-digit filename, and a file whose frontmatter id alone holds the number; each refuses `CAPTURE-COLLISION` naming the holding file, and `ApplyPlan` writes neither the new REQ nor its marker), TestCaptureRefusesRetiredRequestNumber, TestCaptureRefusesWhenRetiredListUnreadable, and TestCaptureAllowsAddendumAndFoldForHeldNumber. The GREEN probe names exactly these four.
- **D-06 (DECIDE & STATE, plan)** — The doc edit: `docs/product-requirements/core-cli.md` drops the REQ-814 Known gap line and adds the new tests to the rule's Proof line. Other Known gap lines remain (REQ-815 at least), so the `core-cli` row of `docs/product-requirements/areas.md` stays as it is. The doc is outside the captured write set, so the write set gains it.
- **D-07 (DECIDE & STATE, plan)** — Pre-flight is not recorded by this agent: the dispatch brief says the coordinator records it against a green integrator gate. The focused pre-flight probe `do-work/runs/work-2026-12-05-103058/REQ-814-preflight-probe.sh` names the existing capture collision tests.

- **D-08 (DECIDE & STATE, build)** — TestCaptureAllowsAddendumAndFoldForHeldNumber passes at the RED commit by design: it guards against over-refusal, so it is green before and after the fix. The other three tests fail at RED because the capture is accepted (`Refusal` is nil).

- **D-09 (DECIDE & STATE, integration)** — The integrator set the `core-cli` row of `docs/product-requirements/areas.md` to `covered` as a review fix (commit `8bbb6397` on the builder branch, re-merged at `7e4e843b`). D-06 assumed other Known gap lines would remain, and the integrator brief said REQ-816 sets the row. At the merge, `docs/product-requirements/core-cli.md` holds no Known gap line and its Pending questions section says "None open", and REQ-816's hand-back leaves `areas.md` untouched. So this REQ's own last requirement applies, and nobody else would apply it. Value: the area map matches its file, and `retire` stops holding URs on a stale row. Risk: none beyond a one-cell doc edit; REQ-816 finds the row already `covered`. The write set gains `areas.md`.

<!-- D-XX counter: last used D-09. Next decision: D-10. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Checked at main HEAD `17dd008b` (the REQ-809 integration; nothing under `internal/publication/` or `internal/repositorymodel/` changed since `b126b7c8`). Go paths are in `skills/do-work/tools/do-work-cli/internal/` unless named in full.

**Required lessons consult.** `required_lessons` is absent; the dropped `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` was searched for capture, reservation and retired entries. REQ-777 (allocators never reuse retired ids) is the rule this REQ extends to capture: read retired numbers only through `repositorymodel.ParseRetiredRecords`, never a second parser. REQ-485 (exact-basename authority): a marker name is never trimmed; this REQ reads REQ-file identity from the snapshot, which already owns that rule, and adds no new name parser.

**Capture planner (`publication/capture_files.go`).**
- `:24-131` `BuildCapturePlan`; the REQ loop is `:94-131`. `:115-119` checks the reservation path spelling, `:120-126` refuses `CAPTURE-COLLISION` for an existing marker of any width. The new check goes right after `:126` (D-02).
- `:144-159` folds are replaces of existing files; the new check never reads them (D-04).
- `:164-172` the exact-destination check that remains.
- `:173-176` the topology check that refuses a symlinked `do-work` (D-03).

**Model to copy (`publication/defer_gate.go`).** `:23` `retiredRecordsPath` constant (same package, reused). `:83` `repositorymodel.DiscoverRepository`. `:151-161` the create-branch checks: a REQ file holding the id, an unreadable retired list (`snapshot.RetiredReadError`), and `snapshot.Retired.HasRequest(number)`.

**Snapshot (`repositorymodel/repository_model.go`).** `:110-128` `RepositorySnapshot` (RequestFiles, Retired, RetiredReadError). `:163-165` a missing `do-work` returns ErrRepositoryNotFound, `:166-168` a non-folder returns an error (D-03). `:276-283` REQ files are loaded from queue, working and archive at any depth. `:561` FilenameID is the filename number in the stored `REQ-%03d` form; `TypedRecord.RequestID` is the raw frontmatter id. `publication/reservations.go:34` `publicationReservationNumber` parses `REQ-` plus digits at any width, which covers both.

**Retired list (`repositorymodel/retired_records.go`).** `:45` `ParseRetiredRecords`; `:172` `HasRequest(number)`.

**Tests.** `publication/capture_files_test.go:477-524` fixtures `writeFixture`, `canonicalURFixture`, `canonicalREQFixture`, `bytesReplace`; `:437-460` the create-position collision test, whose queue case now refuses earlier with the same code. `publication/defer_gate_test.go:82-95` the retired-number and unreadable-list fixtures to mirror. `publication/publication_commands.go:138` `ApplyPlan` returns the refusal before any write.

**Doc.** `docs/product-requirements/core-cli.md:589` is the REQ-814 Known gap line; `:588` the rule's Proof line.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` (modify) — refuse a new REQ number that a REQ file or the retired list holds
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go` (modify) — the four lock-in tests
- `docs/product-requirements/core-cli.md` (modify) — drop the REQ-814 Known gap line, name the new tests in the Proof line

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go`, `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (REQ-816 edits it), `docs/product-requirements/areas.md` (other Known gap lines remain; superseded by D-09 at integration), `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] Before any write, capture refuses `CAPTURE-COLLISION` when a REQ file in any folder holds the number at any width, by filename or frontmatter id, or when `do-work/archive/retired.md` lists it; an unreadable retired list refuses `CAPTURE-INSPECTION-FAILED`.
- [ ] An addendum or fold to an existing REQ is not refused by this check.
- [ ] Lock-in tests: a reused number of a committed REQ whose marker is gone is refused with nothing written, and a retired number is refused.
- [ ] The REQ-814 Known gap line in `docs/product-requirements/core-cli.md` is removed.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `029cbd4e` (main HEAD, REQ-809's finalization); only the claimed working files, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-103058/REQ-814-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (171s) at `17dd008b` (REQ-809's merge, run by its integrator). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/areas.md` (modified, review fix by the integrator, D-09)

**What was done:** `capture-files` now reads one repository snapshot when the manifest has new REQs and, right after the reservation-marker check, refuses `CAPTURE-COLLISION` for a number that any REQ file holds (any folder, any digit width, filename or frontmatter id) or that `do-work/archive/retired.md` lists, and `CAPTURE-INSPECTION-FAILED` when the retired list cannot be read. Four lock-in tests pin the three refusals and the addendum and fold pass-through, and the core-cli rule loses its REQ-814 Known gap line. Merged at `42a4beec` from builder branch tip `7fdb3549` (RED `4b989454`, GREEN `7fdb3549`).

## Discovered Tasks

- none (from the builder hand-back)
- (from the review, F2) `defer-gate` create (`skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:151`) refuses a held repair id only by exact id in `RequestsByID`, so another digit width or a filename-only hold passes, while the core-cli rule "Any spelling of a number blocks a new capture or repair" covers repairs too. Fix shape: reuse `heldRequestPaths` plus one test. → report only

## Qualification

**Gate records:** `advance REQ-814 --diff-range 22a161b1..42a4beec` reported `qualify` and `scope-drift` both satisfied, with no finding.

**Diff:** `git diff 22a161b1..42a4beec --stat` touches exactly the three Scope files: `capture_files.go` (+54), `capture_files_test.go` (+75), `docs/product-requirements/core-cli.md` (+1 −2). No debug output, no stray files.

**Requirement trace (read in the merged files):**
- Refuse `CAPTURE-COLLISION` before any write when a REQ file holds the number: `BuildCapturePlan` takes one snapshot through `captureNumberSnapshot` only when the manifest has new REQs, and `heldRequestPaths` compares each snapshot REQ file's filename id and frontmatter id as integers, so any folder (queue, working, archive flat or UR folder) and any digit width match. The refusal is a plan refusal, so `ApplyPlan` writes nothing; the held-file test checks the new REQ, its marker and the UR file stay absent. ✓
- Refuse when `do-work/archive/retired.md` lists the number: `numberSnapshot.Retired.HasRequest`, the same parser `defer-gate` uses. ✓
- An unreadable retired list refuses `CAPTURE-INSPECTION-FAILED`: `numberSnapshot.RetiredReadError` is checked before the retired lookup. A malformed REQ file elsewhere in the tree stays a snapshot warning, not a refusal (`DiscoverRepository` records it and continues). ✓
- An addendum or fold is not refused: an addendum is a new id that only names the held one in `addendum_to`; a fold is a replace mutation the new check never reads. `TestCaptureAllowsAddendumAndFoldForHeldNumber` pins both. ✓
- Lock-in tests: `TestCaptureRefusesNumberHeldByRequestWithoutMarker` (three subtests), `TestCaptureRefusesRetiredRequestNumber`, `TestCaptureRefusesWhenRetiredListUnreadable`, `TestCaptureAllowsAddendumAndFoldForHeldNumber`. The integrator re-ran them at RED `4b989454`: the first three fail with `Refusal` nil, the fourth passes by design (D-08). ✓
- Known gap line: the REQ-814 line in `docs/product-requirements/core-cli.md` is gone and the rule's Proof line names the four tests. No Known gap line remains in that file at the merge. ✓ (at `42a4beec`) — then the review found the `core-cli` area row still `not covered`; the integrator set it to `covered` (D-09, re-merge `7e4e843b`). ✓

**Scope comparison:** declared write set = touched set (three files). `internal/repositorymodel/` is read only (`DiscoverRepository`, `RepositorySnapshot`, `Retired.HasRequest`), and REQ-816's deletion of the unused root search and allocator there removes none of these.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` (repository gate, run by `_dev/coordinated-runs/helpers/gate.sh` in the run's detached checkout at merge `42a4beec6e4b6c7d1f9dc5e20628df3f7eee9c2d`), then `advance REQ-814 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-814-probe.sh`
**Result:** ✓ Gate exit 0 in 154 s at `42a4beec` (1-minute load 3.5 at start); after the review fix, gate exit 0 in 150 s at `7e4e843bce5f0fe17f59c361d2a70d8b6686e560` (load 2.8), recorded with `record-green-gate`, probe re-run green; probe `REQ-814 probe: 4 tests passed`; `advance` recorded green-gate, scope-drift and run-blocked-check as satisfied.

**Red-green validation:**
- `TestCaptureRefusesNumberHeldByRequestWithoutMarker` (three subtests): ✗ at RED `4b989454` (`held number was not refused: (*publication.Refusal)(nil)`) → ✓ at merge
- `TestCaptureRefusesRetiredRequestNumber`: ✗ at RED (`retired number was not refused`) → ✓ at merge
- `TestCaptureRefusesWhenRetiredListUnreadable`: ✗ at RED (`unreadable retired list did not refuse`) → ✓ at merge
- `TestCaptureAllowsAddendumAndFoldForHeldNumber`: ✓ at RED and at merge by design (over-refusal guard, D-08)
- The integrator re-ran the RED commit in a temporary detached worktree; the results match the hand-back.

**New tests added:**
- The four tests above, in `skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go`

**Existing tests updated (cross-REQ impact):** none

**Heavy verification plan:**
- Range: `22a161b1624441f0212d5ffcf74054f4761e2f58..42a4beec6e4b6c7d1f9dc5e20628df3f7eee9c2d`; re-planned for `22a161b1624441f0212d5ffcf74054f4761e2f58..7e4e843bce5f0fe17f59c361d2a70d8b6686e560` after the review fix, same four lanes (`areas.md` adds no lane)
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `capture_files.go` and its test matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same files matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Reviewer:** Gemini 4 Neon (thought level high) through T3 `delegate_task`, a different model family from the Claude builder; standard Route B review per `skills/do-work/actions/review-work.md` (orchestrated). Full report: `do-work/runs/work-2026-12-05-103058/REQ-814-review.md`.

**Overall: 93%** | 2026-12-05T12:46:24Z | Verdict: Approve

| Dimension | Score |
|---|---|
| Requirements | 88% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Pass |

**Entry-path sweep (reviewer):** `BuildCapturePlan` has two callers, `capture-files` (`publication_commands.go`) and the `answer` override capture (`answer.go`); both now get the check. `queue-kanban next-req` already skips held and retired numbers. `ReserveNextRequestID` is unused (REQ-816 deletes it). `defer-gate` create checks the retired list, markers and exact ids only (F2). Brief checks (a)-(e) all pass: nothing in this change uses `FindRepositoryRoot` or `ReserveNextRequestID`; the snapshot is taken only when the manifest has new REQs.

**Anti-bloat count:** 0 extra files, 0 options, 0 decorative tests; 2 helpers (`captureNumberSnapshot`, `heldRequestPaths`), both needed by the check.

**Findings and disposition (verified by the integrator against the code):**
- **F1** (`docs/product-requirements/areas.md:10`): the `core-cli` row stayed `not covered` although `core-cli.md` has no Known gap line and no open question left. Confirmed: this is the REQ's own last requirement. **Fixed** on the builder branch (`8bbb6397`), re-merged at `7e4e843b` with the same pre `22a161b1`, gate and heavy lanes re-run green (D-09).
- **F2** (`skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:151`): `defer-gate` create looks up REQ files by exact id in `RequestsByID`, so another digit width or a filename-only hold is not refused, while the core-cli rule "Any spelling of a number blocks a new capture or repair" covers repairs too. Confirmed by reading the code; outside this REQ's write set and requirement. -> report only (Discovered Tasks).

**Hand-back check:** the four claimed tests exist and pass at the merge (probe green twice); the RED commit `4b989454` fails the three refusal tests for the stated reason (`Refusal` nil), re-run by the integrator.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `22a161b1624441f0212d5ffcf74054f4761e2f58`
- Target: `7e4e843bce5f0fe17f59c361d2a70d8b6686e560` (first planned at `42a4beec6e4b6c7d1f9dc5e20628df3f7eee9c2d`; the review fix adds only `docs/product-requirements/areas.md`, which selects no extra lane)
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `capture_files.go` and `capture_files_test.go` matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same files matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `7e4e843bce5f0fe17f59c361d2a70d8b6686e560`; execution revision `7e4e843bce5f0fe17f59c361d2a70d8b6686e560` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set by `_dev/coordinated-runs/helpers/heavy.sh`)
- do-work-cli-integrations: executed, exit 0, 88 s
- staged-skills: executed, exit 0, 33 s
- updater: executed, exit 0, 72 s
- installer: executed, exit 0, 32 s
- No lane skipped; `HEAVY-EXIT=0`, no findings. The same four lanes also passed at the first merge `42a4beec` (79 s, 33 s, 72 s, 31 s).

## Lessons Learned

- **What worked:** copying the `defer-gate` create-branch check kept the change to one snapshot and two small helpers; the four tests named in D-05 matched the probe exactly, and the RED commit failed for the stated reason.
- **What didn't:** D-06 decided at plan time that other Known gap lines would remain, so the `areas.md` row would stay. By the merge, the siblings had removed theirs, and the REQ's own conditional requirement applied. The cross-model review caught it (F1, D-09).
- **Worth knowing:** a requirement of the form "if nothing else remains, also do X" must be re-checked at the merge, not at plan time, when sibling REQs of the same UR integrate first. No satellite lesson: this is integration practice, not a do-work-cli rule.

## Orientation

`capture-files` (`internal/publication/capture_files.go`) now shares the held-number rule with `defer-gate`: a new REQ id is refused when a reservation marker, any REQ file in the snapshot, or the retired list holds its number. The core-cli area row is `covered`.

## Timing

Observed 2026-12-05T10:53:30Z to 2026-12-05T12:46:42Z: 1h 53m 12s total, 2h 05m 06s attributed across 9 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 34m 38s | 2 |
| review | 15m 22s | 1 |
| verification-gate | 13m 36s | 4 |
| planning | 1m 20s | 1 |
| handback-merge | 10s | 1 |

Slowest stage: builder-work / builder worktree build, 1h 32m 25s, outcome success.
