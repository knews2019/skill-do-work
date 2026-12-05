---
id: REQ-814
title: 'capture-files refuses a REQ number an existing REQ or the retired list holds'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/publication/capture_files.go, skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go, docs/product-requirements/core-cli.md]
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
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

<!-- D-XX counter: last used D-08. Next decision: D-09. -->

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

**Files I will NOT touch:** `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go`, `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (REQ-816 edits it), `docs/product-requirements/areas.md` (other Known gap lines remain), `VERSION` and changelogs (the integrator writes the release).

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
