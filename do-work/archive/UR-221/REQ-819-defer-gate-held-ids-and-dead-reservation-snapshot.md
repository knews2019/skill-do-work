---
id: REQ-819
title: 'defer-gate refuses a repair id held at any digit width, and the unused reservation snapshot goes'
status: completed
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
integration_at: 2026-12-05T17:38:20Z
review_at: 2026-12-05T17:47:42Z
commit: 8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102
heavy_verified_at: 2026-12-05T17:48:03Z
heavy_verified_revision: 8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102
kb_status: pending
completed_at: 2026-12-05T17:48:45Z
release_at: 2026-12-05T17:48:45Z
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

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modified)
- `docs/product-requirements/core-cli.md` (modified)

**What was done:** `defer-gate` create mode now calls the shared `heldRequestPaths` helper, so a repair number held by any REQ filename or frontmatter id at any digit width is refused with DEFER-GATE-REPAIR-COLLISION naming every holding path. The discovery walk no longer builds or sorts `ReservationFiles`; it still enters `do-work/.req-reservations/` so nested REQ-named files stay stray-path evidence, and `core-cli.md` now says so.

The builder hand-back's Decisions D-01 to D-03 restate the `## Decisions` section above with the same content, so they are not copied a second time.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Gate records:** `advance --diff-range d3d5892c..8e69bc00` reported `qualify` satisfied and `scope-drift` satisfied, with no findings.

**Requirement trace (diff `d3d5892c..8e69bc00`, 5 files, +38/-42):**
- F3, refuse a repair number held at any width: `defer_gate.go:151` now calls `heldRequestPaths(snapshot, gate.RepairID)` (`capture_files.go`, the REQ-814 helper) and refuses DEFER-GATE-REPAIR-COLLISION with every holding path, sorted. The helper compares numbers parsed from both the filename id and the frontmatter id. No second matcher was added.
- F3, codes and order: the finding code and message are unchanged, and the check keeps its place before the retired-list, reservation and destination checks. Fold mode (`matchingGateRepairs`) is untouched.
- F3, RED case: `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` holds `do-work/archive/REQ-005-x.md`, a frontmatter-only hold `REQ-00005` and a filename-only hold `REQ-000005-…`, and asks for repair `REQ-0005`. It expects all three paths.
- F4, delete the projection: `ReservationFile`, `RepositorySnapshot.ReservationFiles`, the fill, the sort, `reservationNumberPattern` and `requestNumberFromReservationName` are gone from `repository_model.go`. `git grep` finds no reader under `skills/`, `docs/` or `_dev/`. The board tool's own `requestNumberFromReservationName` in `skills/do-work-board/tools/queue-kanban/allocate.go` is a separate module with its own marker read, not a reader of the snapshot.
- F4, what the walk still reads (D-02): the walk still enters `do-work/.req-reservations/`; direct files there return early, and a REQ-named file in a nested folder becomes a stray path. The updated `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts` pins both and checks that neither produces a collision entry.
- F4, `core-cli.md`: line 107 now describes the narrower exception, and the ordering rule at line 132 no longer mentions reservation markers. Its Proof line drops the reservation-order test reference.

**Scope:** declared five files, touched the same five files. No other path changed.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at merge `8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102` (run's detached checkout, 1-minute load 7.5 at start), then `advance REQ-819 … --probe-file do-work/runs/work-2026-12-05-173116/REQ-819-probe.sh`
**Result:** ✓ Repository gate exit 0 (185 s); green-gate record written for the merge revision; GREEN probe `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` passed (`BLOCKED-PROBE-SUCCEEDED`)

**Red-green validation:**
- `internal/publication/defer_gate_test.go` `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth`: ✗ at RED `c22e415c` (re-run by the integrator from an exported tree: `refusal = (*publication.Refusal)(nil)`, the stated reason) → ✓ at GREEN `89908293` and at the merge

**New tests added:**
- `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` (`internal/publication/defer_gate_test.go`)

**Existing tests updated (cross-REQ impact):**
- `internal/repositorymodel/repository_model_test.go` `TestDiscoverRepositoryCoversLiveArchiveReservationAndExcludedLayouts`: the marker-count and marker-order assertions went with the deleted projection; it now pins a direct file under `do-work/.req-reservations/` as ignored, a nested REQ-named file there as a stray path, and no collision entries from either (intentional, F4 / D-02)

**Heavy verification plan:**
- Range: d3d5892cd66c731e168fd4299ac5cd4691245cea..8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102
- do-work-cli-integrations: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — CLI Go files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — CLI Go files matched subtree `skills`
- updater: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — CLI Go files matched subtree `skills/do-work/tools/do-work-cli`
- installer: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — CLI Go files matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action (integrator)*

## Review

**Overall: 95%** | 2026-12-05T17:47:42Z

**Reviewer:** Claude, native Agent tool (general-purpose, foreground, no model override), because the builder was OpenAI Codex. Full report: `do-work/runs/work-2026-12-05-173116/REQ-819-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 96% |
| Code Quality | 98% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Pass (95% ≥ 75%), approve.

**Important findings:** None

**Minor findings (each verified by the integrator against the code):**
- F1 `docs/product-requirements/core-cli.md:584`: the Proof line of "Any spelling of a number blocks a new capture or repair" does not name `TestDeferGateCreateRefusesRepairNumberHeldAtAnotherWidth` (grep count 0 at the merge), so the repair half of the rule has no named proof — impact-negligible → report only
- F2 (older than this REQ, the REQ-814 helper) `internal/publication/capture_files.go:220`: `heldRequestPaths` parses ids with `publicationReservationIDPattern` (`^REQ-([0-9]+)$`, `reservations.go:16`), which is case-sensitive, while the snapshot's collision evidence ignores case, so a lowercase frontmatter `id: req-0905` does not block repair `REQ-905` — impact-negligible → report only

**Entry-path sweep:** `capture-files` unchanged; `defer-gate` create mode refuses a held number at any width and names every path; fold mode, the marker, retired-list and destination checks keep their order; the board's `next-req` takes one past the highest number at any width, so it cannot issue a held number. No reader of the deleted projection remains; `doctor` still reports a nested REQ-named file under `do-work/.req-reservations/` as `STRAY-REQUEST`.
**Anti-bloat count:** 0 (no new helper, option or file; one focused test).
**Finding codes and exit codes:** unchanged.
**Hand-back check:** the claimed test exists and passes at the merge; RED `c22e415c` fails it with a nil refusal (integrator re-run).
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action (orchestrated mode)*

## Heavy Verification Plan

- Base: `d3d5892cd66c731e168fd4299ac5cd4691245cea`
- Target: `8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the four CLI Go files matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the four CLI Go files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — the four CLI Go files matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — the four CLI Go files matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target revision: `8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102`
- Execution revision: `8e69bc00ae44ad3a1ed9ef24f7a0ba5be2db4102` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set), `run-heavy-verification` exit 0, no findings
- `do-work-cli-integrations`: executed, exit 0, 77 s
- `staged-skills`: executed, exit 0, 38 s
- `updater`: executed, exit 0, 79 s
- `installer`: executed, exit 0, 33 s

## Lessons Learned

**What worked:** reusing the REQ-814 helper made the fix one call, and the builder checked what else the reservation-folder walk fed before deleting the projection.

**What didn't:** the `core-cli.md` Proof line for the shared held-number rule still names only capture tests (review F1, report only).

**Worth knowing:** before removing a snapshot projection, trace the traversal it enabled. The reservation markers had no reader, but the hidden-folder exception that let the walk read them is also what lets `doctor` see nested stray REQ files under `do-work/.req-reservations/`. Nothing pinned that before this REQ; the updated discovery test does now.

## Orientation

do-work-cli publication and repository model: `defer-gate` and `capture-files` now share one held-number rule (`heldRequestPaths`), and the repository snapshot no longer carries reservation markers; publication reads markers through its own reader.

## Timing

Observed 2026-12-05T17:31:19Z to 2026-12-05T17:47:43Z: 16m 24s total, 21m 45s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 8m 18s | 2 |
| builder-work | 6m 40s | 1 |
| review | 4m 37s | 1 |
| planning | 1m 03s | 1 |
| exploration-preflight | 54s | 1 |
| handback-merge | 13s | 1 |

Slowest stage: builder-work / builder worktree build, 6m 40s, outcome success.
