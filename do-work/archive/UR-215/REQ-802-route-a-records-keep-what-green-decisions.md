---
id: REQ-802
title: 'Route A REQ records keep only What, the GREEN check and Decisions as authored prose'
status: completed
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
write_set: [skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/optional_lessons_test.go, skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go, skills/do-work/actions/work.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/work-implementation-reference.md, skills/do-work/actions/capture-reference.md, skills/do-work/docs/work-guide.md, _dev/coordinated-runs/PREDISPATCH-GUIDE.md, skills/do-work/actions/sample-archived-req.md, _dev/tests/instruction-reading-volume.py]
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
integration_at: 2026-12-04T19:19:57Z
review_at: 2026-12-04T19:43:34Z
remediation_at: 2026-12-04T19:43:49Z
re_review_at: 2026-12-04T19:43:49Z
heavy_verified_at: 2026-12-04T19:43:50Z
heavy_verified_revision: ec5b4dbda49dc567178370c622fc89d149049ee5
kb_status: pending
commit: ec5b4dbda49dc567178370c622fc89d149049ee5
completed_at: 2026-12-04T19:44:31Z
release_at: 2026-12-04T19:44:31Z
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
- [x] **[PLAN]:** Route A drops Triage, Plan and Orientation in advance; Route A review evidence is review_at or ## Review; prose states the Route A record set once in work.md (from the builder hand-back).
- [x] **[APPLY]:** Commits 1e19e7cc (RED, tests only) and 1f616a11 (GREEN); two files added beyond Scope: sample-archived-req.md and instruction-reading-volume.py (from the builder hand-back).
- [x] **[UNIFY]:** go test lifecycleadvance/requestmodel/requeststate ok, go vet and gofmt clean, instruction-reading-volume.py, contract-regressions.sh, action-shell-blocks.sh and shipped-package-reference-contract.sh exit 0 (from the builder hand-back).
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

**Files I will touch (added during build, accepted at qualification):**
- `skills/do-work/actions/sample-archived-req.md` (modify) — mirrors the two template lines the build dropped
- `_dev/tests/instruction-reading-volume.py` (modify) — the preservation replay needs an allow entry for the five reworded original work.md lines
- `skills/do-work/actions/review-work.md` (modify) — review fix: Route A pointer on Append to REQ File
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modify) — review fix: annotate the Advance phase table
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (modify) — UR-215 restatement sweep: Route A pointers
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (modify) — UR-215 restatement sweep: pointer to the route rules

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
## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/optional_lessons_test.go` (modified)
- `skills/do-work/actions/work.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/actions/work-selection-reference.md` (modified)
- `skills/do-work/actions/work-review-reference.md` (modified)
- `skills/do-work/actions/work-implementation-reference.md` (modified)
- `skills/do-work/actions/capture-reference.md` (modified)
- `skills/do-work/actions/sample-archived-req.md` (modified)
- `skills/do-work/docs/work-guide.md` (modified)
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (modified)
- `_dev/tests/instruction-reading-volume.py` (modified)
- `skills/do-work/actions/review-work.md` (modified, review fix F3)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified, review fix F8: annotation)
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (modified, review fix F4)
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (modified, review fix F8)

**What was done:** `advance` no longer asks a Route A record for Triage, Plan or Orientation, and it accepts the `review_at` stamp as Route A review evidence; the action prose states the Route A record set once in work.md (Request Files as Living Logs) and the other files point to it. A new Go test walks a short Route A record from implementation to a finalized archive (from the builder hand-back).

## Decisions

(recorded before dispatch; the builder hand-back confirms D-01 to D-06 and adds none)
- **D-01** (DECIDE & STATE): Route A drops the `## Triage`, `## Plan` and `## Orientation` requirements in `advance`; the `route:` field is the triage record and the Decision Brief uses the REQ title. Records that still carry these sections stay valid.
- **D-02** (DECIDE & STATE): Route A review evidence is the `review_at` stamp or a `## Review` section. A clean pass writes only the stamp; a review with findings or a failed acceptance still writes `## Review`, because the findings must live somewhere.
- **D-03** (DECIDE & STATE): The P-A-U checkboxes stay: qualify reads them (`QUALIFY-PAU-UNCHECKED` is an error). Route A ticks them without added text.
- **D-04** (DECIDE & STATE): Capture shrinks for `effort-mechanical` only: such a REQ uses the Simple template. Capture cannot know the route, and `effort-mechanical` is its closest signal.
- **D-05** (DECIDE & STATE): Test names fixed for the probe: new `TestAdvanceWalksShortRouteARecordToFinalization`; updated `TestAdvanceCommandPhaseMatrix` and `TestAdvanceAllowsOnlyRouteAToOmitLessons`.
- **D-06** (DECIDE & STATE): Triage chose Route B (about ten files over the classifier and the work-action prose). Route B itself keeps Triage and the Plan skip note; shrinking Route B records is out of scope.

## Discovered Tasks

(from the builder hand-back)
- Command-written sections now make up most of a Route A record: `## Timing`, `## Qualification` and the heavy-verification pair are 35 lines on REQ-798 (report-only findings default to "fix none"). Shortening their writers in code is the next step toward the "roughly half" target. → report only

## Qualification

Typed qualification at range `477ea9a5..8feb29a7` (14 files, +79 −45; after the review fixes `477ea9a5..ec5b4dbd`, 18 files, +116 −50, re-qualified): `qualify` satisfied, `scope-drift` satisfied after the two build-time files were declared in Scope under their own "Files I will touch (added during build …)" list. No debug artifacts in the diff.

Requirement trace against the diff:
- Route A skips Triage, Plan and Orientation: `advance_commands.go` adds `record.RouteValue != "A"` to those three checks only; the Route B/C branches are unchanged, and the old matrix rows for Routes B and C are untouched.
- Route A review evidence: `routeAReviewed` accepts a non-empty `review_at` for Route A; without it the classifier stops at "agent judgment: review" naming the `review_at` field. Routes B and C still need `## Review`.
- Old records stay valid: the renamed matrix row "route A record with the old Triage and Plan sections" still reaches implementation.
- Walk test: `TestAdvanceWalksShortRouteARecordToFinalization` walks What, Red-Green Proof and Decisions plus the command-written sections to `finalize` and archives.
- Prose: `work.md` states the Route A record set once (Request Files as Living Logs); `work-review-reference.md` points to it. The Plan Skip Note is Route B only; the Triage template drops its `**Planning:**` line (no program reads it; grep finds readers only in test fixtures).
- RED confirmed by re-run: an export of `1e19e7cc` fails the three named tests for the stated reason: the walk test stops at "agent judgment: triage and open questions" where implementation was expected.

Scope: 12 declared files touched; 2 added (`sample-archived-req.md` mirrors the dropped template lines; `instruction-reading-volume.py` needed an allow entry for the reworded work.md lines). Both accepted.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `8feb29a7` in the run's detached checkout; focused probe `bash do-work/runs/work-2026-12-04-180923/REQ-802-probe.sh`
**Result:** ✓ Repository gate exit 0, 155 s, first run at `8feb29a7` (load 2.1 at start). After the review fixes: exit 0, 162 s at `ec5b4dbd`, green recorded with `record-green-gate`. Probe passes all three named tests at both merges.

**Red-green validation:** (re-run by the integrator on an export of RED `1e19e7cc`)
- `TestAdvanceWalksShortRouteARecordToFinalization`: ✗ before (stops at "agent judgment: triage and open questions") → ✓ after
- `TestAdvanceCommandPhaseMatrix/route_A_needs_estimate_without_a_Triage_section`: ✗ before → ✓ after
- `TestAdvanceAllowsOnlyRouteAToOmitLessons/A/orientation=false`: ✗ before → ✓ after

**New tests added:**
- `TestAdvanceWalksShortRouteARecordToFinalization` (`finalization_gate_test.go`)
- `TestAdvanceCommandPhaseMatrix/route_A_review_stamp_older_than_the_re-claim` (review fix F1): ✗ with the freshness check disabled → ✓ with it

**Existing tests updated (cross-REQ impact):**
- `advance_commands_test.go`: the Route A planning-skip row is deleted (Route A has no Plan), the estimate row drops its Triage body, and the old-record row is renamed to pin that old Triage and Plan sections stay valid.
- `optional_lessons_test.go`: Route A finalizes without Orientation.

**Heavy verification plan:**
- Range: `477ea9a5881a5e7e67f503c1fbe35ff2039ed6bf`..`8feb29a7f13df6cc571672e3847b8a8596fe2776`, re-planned at `477ea9a5`..`ec5b4dbda49dc567178370c622fc89d149049ee5` after the review fixes (same six lanes)
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — `_dev/tests/instruction-reading-volume.py` matched subtree `_dev/tests`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — same reason
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `_dev/tests` and the four `lifecycleadvance` files matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — every changed file matched subtree `skills` or `_dev/tests`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — `_dev/tests` and the do-work-cli subtree
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — `_dev/tests` and the do-work-cli subtree

## Review

**Reviewed:** 2026-12-04T19:43:34Z · **Reviewer:** Gemini 4 Neon (high) via `delegate_task` (builder was Claude) · Route B standard review · range `477ea9a5..8feb29a7`; full report `do-work/runs/work-2026-12-04-180923/REQ-802-review.md`

**Verdict: Approve with follow-ups, 73%.** The Route A record shortening works end to end and Routes B and C keep every check. The reviewer found one real bypass and four stale instructions; the integrator fixed all five on the builder branch and re-merged (`ec5b4dbd`), then re-ran the gate and all six heavy lanes green. The integrator re-reviewed that delta itself.

**Named checks:** (a) only Route A lost Triage, Plan and Orientation: pass. (b) no finalization without a review: partial, fixed by F1. (c) old records stay valid: pass. (d) Route A set stated once: partial, fixed by F2-F4. (e) D-04 drops no section a later step reads: pass (every reader treats the Complex sections as optional; no Go reader).
**Entry-path sweep:** 8 entry paths into `classifyWorkingAdvance` checked (advance projection, estimate, qualify, test gate, finalization manifest, finalize projection, queue mode, checkpoint); queue mode and checkpoint do not reach it.
**Anti-bloat:** 0 unnamed helpers or options; the one new test is the walk test the GREEN line requires.

**Findings and dispositions (verified against the code):**
- F1 (Important, fixed): a `review_at` kept through `recover --take-over` let a re-claimed Route A attempt skip its review (the reviewer reproduced it with the built CLI). `advance` now accepts Route A's `review_at` only when it is not older than `status_changed_at` (a re-claim writes it; `review_at` is append-only, so the re-claimed attempt writes `## Review`). New matrix row `route A review stamp older than the re-claim`.
- F2, F3 (Important, fixed): `work-review-reference.md` (Pass ≥ 75% line) and `review-work.md` (Append to REQ File) now point to `actions/work.md` → Request Files as Living Logs for Route A.
- F4 (Important, fixed, UR-215 sweep): `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` sections 6 and 7 point to the same home for Route A.
- F5 (Important, fixed): `_dev/tests/instruction-reading-volume.py` failed at the merge on REQ-803's shortened Restatement sweep line; it now has an allow entry for that line and for the F2 line. The repository gate does not run this script.
- F6 (Minor): the Triage template still shows `[A/B/C]`; harmless now that only Routes B and C write the section → report only
- F7 (Minor): `work-guide.md` restates the Route A Review rule in one parenthesis; it agrees with work.md → report only
- F8 (Minor, fixed): `PLAN-AND-BUILD-GUIDE.md` line 7 became a pointer to PREDISPATCH-GUIDE's route rules; the Advance phase table in `lessons-do-work-cli.md` is history, so it got a one-line annotation instead.
- F9 (Minor): the diff is net positive (+79 −45 before fixes), so the GREEN line "deletes more lines than it adds" is not met; the walk test is most of the growth, and the deletion lands in every future record → report only
- F10 (Nit): work.md's Route A paragraph does not repeat D-03 (P-A-U boxes ticked with no text); work-implementation-reference.md owns that → report only

**Restatement Sweep (UR-215, siblings REQ-801 and REQ-803):** REQ-801: no `make-manifests`, `NO_RELEASE` or placeholder-payload mention left in shipped prose, `_dev/coordinated-runs/` or primes. REQ-802: fixed as F2-F4 and F8. REQ-803: no prose tells a reviewer to reword a restated rule.

## Heavy Verification Plan

- Base: `477ea9a5881a5e7e67f503c1fbe35ff2039ed6bf`
- Target: `ec5b4dbda49dc567178370c622fc89d149049ee5`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — changed files under `_dev/tests`, `skills` or `skills/do-work/tools/do-work-cli` matched this lane's subtree

## Heavy Verification Result

- Target: `ec5b4dbda49dc567178370c622fc89d149049ee5`; execution revision `ec5b4dbda49dc567178370c622fc89d149049ee5` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set)
- `queue-kanban-javascript`: executed, exit 0, 7 s
- `queue-kanban-browser`: executed, exit 0, 86 s
- `do-work-cli-integrations`: executed, exit 0, 84 s
- `staged-skills`: executed, exit 0, 33 s
- `updater`: executed, exit 0, 72 s
- `installer`: executed, exit 0, 33 s
- The same six lanes also ran green at the first merge `8feb29a7` (7, 81, 77, 37, 74, 35 s).

## Lessons Learned

**What worked:**
- Moving the "a review ran" fact to the existing `review_at` stamp kept the classifier's guard: a Route A record without the stamp and without `## Review` still stops at "agent judgment: review".
- One walk test (`TestAdvanceWalksShortRouteARecordToFinalization`) pins the whole short record from implementation to archive, so each dropped section is proven unnecessary in one place.

**What didn't work:**
- Scope missed two files the prose change reaches: the sample record mirrors the templates, and the preservation replay in `_dev/tests/instruction-reading-volume.py` fails on any reworded original work.md line. Both were declared at qualification.

**Worth knowing:**
- A section that only proves a step happened can move to a frontmatter stamp instead of losing its check.

## Orientation

Now a simple (Route A) REQ finishes with only What, the GREEN check, Decisions and command-written sections; the rule lives in the `advance` lifecycle classifier (do-work-cli `lifecycleadvance`) and is stated once in work.md → Request Files as Living Logs.

## Timing

Observed 2026-12-04T18:09:40Z to 2026-12-04T19:43:11Z: 1h 33m 31s total, 1h 46m 53s attributed across 9 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 1h 15m 57s | 2 |
| verification-gate | 16m 14s | 4 |
| review | 12m 42s | 1 |
| planning | 1m 44s | 1 |
| handback-merge | 16s | 1 |

Slowest stage: builder-work / builder worktree build, 1h 10m 03s, outcome success.
