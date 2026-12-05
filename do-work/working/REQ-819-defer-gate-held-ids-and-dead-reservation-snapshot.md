---
id: REQ-819
title: 'defer-gate refuses a repair id held at any digit width, and the unused reservation snapshot goes'
status: claimed
created_at: 2026-12-05T17:29:11Z
user_request: UR-221
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-mechanical
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go, docs/product-requirements/core-cli.md]
claimed_at: 2026-12-05T17:31:08Z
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

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-221/input.md` for complete verbatim input.

*Source: do-work capture from the run work-2026-12-05-103058 hand-back (F3, F4).*
