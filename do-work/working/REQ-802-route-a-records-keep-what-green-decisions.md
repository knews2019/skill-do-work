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
claimed_at: 2026-12-04T18:09:23Z
dispatch_at: 2026-12-04T18:09:40Z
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
