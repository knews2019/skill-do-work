---
id: REQ-819
title: 'defer-gate refuses a repair id held at any digit width, and the unused reservation snapshot goes'
status: claimed
created_at: 2026-12-05T17:29:11Z
user_request: UR-221
domain: backend
route: B
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-05T17:33:17Z
  basis:
    - Route B
    - 5-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-05T17:31:08Z
dispatch_at: 2026-12-05T17:31:19Z
builder_handback_at: 2026-12-05T17:37:59Z
---
# defer-gate Refuses a Repair Id Held at Any Digit Width, and the Unused Reservation Snapshot Goes

## What

The maintainer's words, verbatim: "F3 + F4 as one small REQ". As the run hand-back stated them:

- F3: `defer-gate` refuses a repair id that is already held only when it matches exactly (`defer_gate.go:151`). So `REQ-0005` passes when `REQ-005` is held. The core-cli rule says repairs are covered too.
- F4: `RepositorySnapshot.ReservationFiles` and the `ReservationFile` type have no reader left after REQ-816. Removing them also means editing two lines of `core-cli.md`.

## Why

F3: `docs/product-requirements/core-cli.md:583` says a number that an existing REQ file holds "in any folder, by filename or frontmatter id" is refused for "the capture or the new repair". REQ-814 (0.335.49) made `capture-files` follow that rule; `defer-gate` still checks only `snapshot.RequestsByID[gate.RepairID]`, so a repair can be minted under a number another REQ already holds at a different digit width. Two REQs with one number break every reader keyed on the number.

F4: REQ-816 (0.335.50) deleted `ReserveNextRequestID`, the only production reader of the snapshot's reservation list. `capture-files` and `defer-gate` read markers through their own code (`readReservationMarker`), so the discovery walk now collects and sorts data nobody reads.

## Prior Implementation

- `heldRequestPaths` and `captureNumberSnapshot` (`internal/publication/capture_files.go:207`, `:220`, REQ-814) return every REQ file whose filename id or frontmatter id holds a number at any width. They are in the same package as `defer-gate`.
- `defer_gate.go` create mode (around line 151) refuses DEFER-GATE-REPAIR-COLLISION for an exact-id match, then checks the retired list and markers.
- `ReservationFile` (`internal/repositorymodel/repository_model.go:79`), `RepositorySnapshot.ReservationFiles` (`:116`), filled at `:201` and sorted at `:323`. `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` (`repository_model_test.go:48`) asserts on it.
- `docs/product-requirements/core-cli.md:107` ("whose markers are always read") and `:132` ("Reservation markers are ordered by number") describe the discovery walk's marker handling, and their Proof lines name that test.

## Review Evidence

- F3 · REQ-814 integration review (Gemini 4 Neon, 93%) · verified in code by the REQ-814 integrator: `defer_gate.go:151` matches only by exact id.
- F4 · REQ-816 integration review (Claude, 95%, finding F1 Minor) · verified in code by the REQ-816 integrator: no production reader of `ReservationFiles` or `ReservationFile` remains.

## Detailed Requirements

- "F3 + F4 as one small REQ" (the maintainer's words; F3 and F4 are quoted in What).

Capturer's notes, not the user's words:

- F3: reuse `heldRequestPaths` in `defer-gate` create mode, so both writers share one rule; refuse DEFER-GATE-REPAIR-COLLISION naming every holding path. Keep the existing order of checks unless a test shows it must change.
- F4: delete the field, the type, the fill and the sort, and the test assertions that read them. Before deleting, check that the discovery walk still reads `do-work/.req-reservations/` for anything else (stray-path or collision evidence); if it does not, change `core-cli.md` lines 107 and 132 so they no longer promise the walk reads or orders markers, and fix their Proof lines.

## Constraints

- Fix F3 by sharing the existing helper, not by adding a second held-id matcher.
- Finding codes and exit codes of `defer-gate` stay the same.
- Shipped files change, so the integrator writes a version and a changelog entry.

## Dependencies

None.

## Red-Green Proof

**RED prompt/case:** A repository holding `do-work/archive/REQ-005-x.md` (id `REQ-005`). Run `defer-gate` in create mode with repair id `REQ-0005`.
**Why RED now:** create mode checks only the exact id `REQ-0005`, finds nothing, and plans the repair.
**GREEN when:** a Go test in `internal/publication/defer_gate_test.go` runs that case and asserts DEFER-GATE-REPAIR-COLLISION naming `do-work/archive/REQ-005-x.md`; the test fails before the change. For F4, `go build ./...` and `go test ./internal/repositorymodel/...` pass with `ReservationFile` and `ReservationFiles` gone (`git grep -n ReservationFiles -- skills/` finds nothing).
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its families `guard-on-one-entry-path` and `existence-is-not-identity` match F3.

## Triage

**Route B**

The held-ID fix has a known shared helper. The snapshot removal requires checking which discovery evidence still depends on the reservations directory.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:151` looks up the literal repair ID and returns the first match. The existing snapshot is sufficient for the width-agnostic lookup at `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go:220`.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:193` allows the reservations directory through the hidden-folder filter. Its direct files exit through the reservation branch at line 199. Deeper REQ-shaped files reach the stray-path branch at line 243, which doctor reads at `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan.go:76`. Collision entries are built only from lifecycle REQ files.
- The capture-time lessons drop still applies. The matching satellite is above budget and has partial family coverage. The CLI prime's shared-authority and collision-fixture rules apply here.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (modify) — share the numeric held-path check in create mode.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modify) — prove mixed-width collisions and every holding path.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modify) — remove reservation marker projection and keep stray-path discovery.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modify) — retire marker projection assertions and pin stray-path behavior.
- `docs/product-requirements/core-cli.md` (modify) — update discovery and ordering rules and their proof references.

**Acceptance criteria (restated from REQ):**

- [ ] Creating a repair refuses any number held by a discovered REQ filename or frontmatter ID, regardless of digit width.
- [ ] The existing collision code and exit behavior apply, with every holding path in the finding.
- [ ] The snapshot omits reservation markers while discovery retains nested stray-path evidence.
- [ ] The CLI builds and both affected packages pass their tests.

## Decisions

- **D-01.** Use Route B because removal of the projection requires discovery and caller analysis. Reuse the capture helper at the existing create-mode check.
- **D-02.** Keep traversal into `do-work/.req-reservations/` for nested stray paths and retain the direct-file exclusion. Collision collection uses only lifecycle REQs. Remove marker parsing and sorting from discovery, and document the narrower exception.
- **D-03.** The RED/GREEN probe runs `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth`. Use the canonical marker path for repair ID REQ-0005 so manifest validation reaches the collision check. The fixture includes the reported archive case and separate filename-only and frontmatter-only holds.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Reuse the capture held-number helper in defer-gate create mode. Drop reservation projection and keep the discovery behavior described in D-02.
- [x] **[APPLY]:** RED commit c22e415c and GREEN commit 89908293 implement the five-file scope.
- [x] **[UNIFY]:** Reviewed all five paths against scope and checked the diff, Go formatting, build, vet, and both affected packages. See the run hand-back for the per-file checks.

## Full Context

See `do-work/user-requests/UR-221/input.md` for complete verbatim input.

*Source: do-work capture from the run work-2026-12-05-103058 hand-back (F3, F4).*

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `7984e1c7` (main HEAD, this run's manifest commit); only the claimed working files and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-173116/REQ-819-preflight-probe.sh`, five existing tests, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (188s) at `79ebd4c1` (REQ-816's merge, run by its integrator in run work-2026-12-05-103058). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), the lessons file `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*
