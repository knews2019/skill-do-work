---
id: REQ-802
title: 'Route A REQ records keep only What, the GREEN check and Decisions as authored prose'
status: claimed
created_at: 2026-12-04T18:07:51Z
user_request: UR-215
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-801, REQ-803]
batch: run-5-prose-reduction
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/optional_lessons_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go, skills/do-work/actions/work.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/work-implementation-reference.md, skills/do-work/actions/capture-reference.md, skills/do-work/docs/work-guide.md, _dev/coordinated-runs/PREDISPATCH-GUIDE.md]
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-04T18:12:30Z
  basis:
    - Route B
    - 11-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
claimed_at: 2026-12-04T18:09:23Z
dispatch_at: 2026-12-04T18:09:40Z
route: B
builder_handback_at: 2026-12-04T19:19:42Z
---
# Route A REQ Records Keep Only What, the GREEN Check and Decisions
## What
A Route A REQ record (the simple route: no exploration, no plan) carries only three authored parts: What, the GREEN check, and Decisions. Every other section is either dropped or reduced to the minimum a program reads, so the record shrinks without breaking finalization, archive readers or the board.
## Why
Records dwarf small changes: REQ-798 (report-only findings default to "fix none") changed 1 line in a 193-line record, and REQ-795 (triage remedy rule stated once) changed 3 lines in a 230-line record.
## Capture Decisions
The literal reading ("only these three sections") breaks the CLI today. Verified on 2026-12-04:
- **`advance` requires these sections for Route A** (`internal/lifecycleadvance/advance_commands.go`, `classifyWorkingAdvance`): `## Triage`, `## Plan` (the "planning not required" note), `## Implementation Summary`, `## Qualification`, `## Testing`, `## Review`, `## Orientation`. `## Lessons Learned` is already optional for Route A. Frontmatter `route` and `estimate.p50_active_minutes` are also required. Section order comes from `CanonicalSectionOrder` in `internal/requestmodel/visible_sections.go`.
- **Other program readers:** `finalization_discovery.go` and `doctor/doctor_scan.go` read backticked paths from `## Implementation Summary`; `repairvalidation/already_green.go` reads `## Qualification`; `recovery_commands.go` reads the `## Heavy Verification Plan` heading; `lifecycletiming` writes `## Timing`; `state_apply.go` strips the generated headings on takeover. The board reads frontmatter only (`durations.go` uses the `*_at` fields), and renders the AI Execution State checkboxes as plain text.
- **Pure prose, no program reader found:** AI Execution State (P-A-U Loop), Lessons Learned and Orientation for Route A, an empty Discovered Tasks, and the capture template's Builder Guidance, Dependencies, Constraints and Full Context. `## Qualification`, `## Testing` and `## Timing` are written by commands, so their length is set in code.
- **Meaning of "keep only" in this REQ:** the agent authors only What, Red-Green Proof (the GREEN line) and Decisions. For each required section, the builder either removes the requirement for Route A in `advance` (preferred, it deletes), or reduces it to a one-line, command-written marker or a frontmatter field. Implementation Summary keeps its file list, because finalization reads it.
- Capture cannot know the route (triage sets it), but it knows `effort_estimate`. The builder decides whether the capture templates also shrink for `effort-mechanical` REQs (REQ-798 carried the full Complex template for a 1-line change).
- The builder sweeps archive readers (review-work, forensics, present-work, ai-report and others that read REQ sections) so none depends on a dropped Route A section.
## Red-Green Proof
**RED prompt/case:** Walk a Route A fixture REQ with `advance` from claim to finalize, authoring only What, Red-Green Proof and Decisions plus the Implementation Summary file list.
**Why RED now:** `advance` stops at "agent judgment: triage and open questions", then asks for Plan, Review and Orientation, so the agent must write those sections.
**GREEN when:** a Go test in `internal/lifecycleadvance` walks that fixture to the `finalize` phase and finalizes it; `work.md` / `work-reference.md` state the Route A record set once; the next real Route A record is roughly half the size of REQ-798's for a change of the same size; the board renders it. The diff deletes more lines than it adds.
**Validation:** Inferred during capture
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: (A2) Route A REQs keep only What, GREEN check and Decisions*
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial` so no targeted form — matched on families `lifecycle-section-evidence` and `status-as-phase-marker` (the `advance` section checks).
- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial` — matched because the REQ changes pipeline sections and their downstream readers.
## Full Context
See `do-work/user-requests/UR-215/input.md`.

## Triage

**Route: B** - Medium

**Reasoning:** One classifier branch in `advance` plus the Route A prose it enforces, spread over about ten files in two subsystems (the CLI lifecycle classifier and the work-action prose); the readers of each dropped section must be checked first, so exploration is needed but no plan agent.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Required-lessons consult: no `required_lessons` entries; the two dropped satellites were read by family (`lifecycle-section-evidence`, `status-as-phase-marker`). REQ-503's lesson applies: a classifier change must keep route exceptions and must not let a later section stand in for a missing earlier one.

Readers of each Route A section, at main `a67a3d44`:
- `## Triage`: only `classifyWorkingAdvance` (`skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go:148`); the route itself is the `route:` field. Drop for Route A.
- `## Plan` (skip note): only `advance_commands.go:177`. Drop for Route A.
- `## Implementation Summary`: qualify (`internal/corehelpers/checks.go:289`), finalization (`internal/finalization/finalization_discovery.go:1585`), doctor (`internal/doctor/doctor_scan.go:509`). Keep.
- `## Qualification` / `## Testing`: written by `advance`; `internal/repairvalidation/already_green.go:207` reads Qualification. Keep (command-written).
- `## Review`: only `advance_commands.go:245`; the fact that review ran is already stamped as `review_at` (`actions/work-review-reference.md` Step 7). Route A moves that fact to frontmatter: `review_at` or a `## Review` section satisfies it.
- `## Orientation`: only `advance_commands.go:259` and the Decision Brief prose (`actions/work-reference.md:788`). Drop for Route A; the brief uses the REQ title.
- `## Lessons Learned`: already optional for Route A (`advance_commands.go:252`).
- AI Execution State (P-A-U): qualify reads the checkboxes (`checks.go:356-363`, `QUALIFY-PAU-UNCHECKED` is an error). Keep the boxes; Route A ticks them without added text.
- Board (`skills/do-work-board/tools/queue-kanban/durations.go:267`) reads frontmatter stamps only; takeover strip (`internal/requeststate/state_apply.go:1003`) removes absent headings as a no-op. Both work on short and full records.

Tests that pin the old Route A rule: `advance_commands_test.go:99` (Route A planning skip) and `optional_lessons_test.go:44` (Route A wants Orientation).

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modify) — Route A skips Triage, Plan and Orientation; review evidence is `review_at` or `## Review`
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modify) — Route A matrix rows
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/optional_lessons_test.go` (modify) — Route A no longer waits for Orientation
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go` (modify) — short Route A record walks to finalize and finalizes
- `skills/do-work/actions/work.md` (modify) — Route A record set stated once
- `skills/do-work/actions/work-reference.md` (modify) — Triage, Plan skip and Decision Brief for Route A
- `skills/do-work/actions/work-selection-reference.md` (modify) — Triage section Routes B/C
- `skills/do-work/actions/work-review-reference.md` (modify) — Route A Review and Orientation
- `skills/do-work/actions/work-implementation-reference.md` (modify) — Route A P-A-U boxes
- `skills/do-work/actions/capture-reference.md` (modify) — `effort-mechanical` uses the Simple template
- `skills/do-work/docs/work-guide.md` (modify) — section list
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (modify) — Route A writes no Triage or Plan

**Acceptance:**
1. `TestAdvanceWalksShortRouteARecordToFinalization` passes: a Route A record with only What, Red-Green Proof, Decisions, Implementation Summary, Qualification, Testing and `review_at` reaches `finalize` and archives.
2. Routes B and C keep every current requirement (existing matrix rows unchanged).
3. `work.md` states the Route A record set once; other files point to it.
4. Net deletion across the diff.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `dd03a70d` (main HEAD, the UR-215 claim and run-manifest commits); only the claimed working files, `do-work/working/baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-04-180923/REQ-802-preflight-probe.sh`: 4 existing lifecycleadvance tests, about 7s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (141s) at `4e2403a4` (REQ-797's review-fix re-merge, run by its integrator). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), one CLI lesson and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (plan-and-build agent)*
## Decisions
- **D-01** (DECIDE & STATE): Route A drops the `## Triage`, `## Plan` and `## Orientation` requirements in `advance`; the `route:` field is the triage record and the Decision Brief uses the REQ title. Records that still carry these sections stay valid.
- **D-02** (DECIDE & STATE): Route A review evidence is the `review_at` stamp or a `## Review` section. A clean pass writes only the stamp; a review with findings or a failed acceptance still writes `## Review`, because the findings must live somewhere.
- **D-03** (DECIDE & STATE): The P-A-U checkboxes stay: qualify reads them (`QUALIFY-PAU-UNCHECKED` is an error). Route A ticks them without added text.
- **D-04** (DECIDE & STATE): Capture shrinks for `effort-mechanical` only: such a REQ uses the Simple template. Capture cannot know the route, and `effort-mechanical` is its closest signal.
- **D-05** (DECIDE & STATE): Test names fixed for the probe: new `TestAdvanceWalksShortRouteARecordToFinalization`; updated `TestAdvanceCommandPhaseMatrix` and `TestAdvanceAllowsOnlyRouteAToOmitLessons`.
- **D-06** (DECIDE & STATE): Triage chose Route B (about ten files over the classifier and the work-action prose). Route B itself keeps Triage and the Plan skip note; shrinking Route B records is out of scope.
