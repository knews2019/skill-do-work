---
id: REQ-811
title: 'audit-archive-timestamps report-only run exits non-zero when a value cannot be repaired'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go, _dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 15
  confidence: medium
  calculated_at: 2026-12-05T10:34:24Z
  basis:
    - Route B
    - 4-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:31:00Z
dispatch_at: 2026-12-05T10:32:47Z
builder_handback_at: 2026-12-05T11:30:30Z
---
# Audit-archive-timestamps Report-only Run Exits Non-zero When a Value Cannot Be Repaired
## What
Without `--fix`, `audit-archive-timestamps` prints `FAILED to repair` for a stamp Git blame cannot source, yet exits 0 when no repair is planned (`internal/corehelpers/commands.go`, near lines 705-718). The same archive under `--fix` exits 1. Make the report-only run exit 1 in that case too.
## Requirements
- A report-only run (no `--fix`, no `--dry-run`) ends with outcome `findings` and exit 1 whenever any finding is an actionable timestamp refusal (`hasActionableTimestampRefusal`), even when no repair is planned. Its printed text stays the same.
- A clean archive still exits 0.
- A lock-in shell case in `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` runs the report-only audit on the blameless fixture and asserts a non-zero exit.
- When this REQ completes, update the Known gap line of the rule `### audit-archive-timestamps reports first and fixes on request` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The shell case comment says report-only exits non-zero "so a caller can gate on findings". A caller that gates on the exit code today misses an unrepairable stamp. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Run the report-only audit on the blameless fixture in `audit-archive-timestamps.sh`.
**Why RED now:** It prints `FAILED to repair` and exits 0.
**GREEN when:** It exits 1 with the same text, and a clean archive exits 0.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** One condition in the report-only branch of `runTimestampCommand` (`skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go`), one new Go test file, one new shell case and one doc line. The REQ names the function and the fixture; the reads needed are the timestamp command, its text renderer and the existing shell cases. No design choice needs a Planning step.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — The fix keeps the report-only archive branch's override and narrows it: the outcome becomes success only when no repair is planned and no finding is an actionable refusal (`hasActionableTimestampRefusal`). The text output is built before the outcome is set, so the printed text cannot change. Value: one condition, the same predicate the `--fix` path already uses. Risk: none known; a permanent (non-actionable) refusal keeps exit 0, as the core-cli rule says.
- **D-02 (DECIDE & STATE, plan)** — The `--dry-run` report-only path is out of scope: the REQ names a run with no `--fix` and no `--dry-run`, and the dry-run JSON path already reports findings from its own condition.
- **D-03 (DECIDE & STATE, plan)** — The lock-in is two tests. A Go test, `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`, in a new file `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` (a new file so REQ-810's edits near the same package cannot conflict): an untracked archived REQ with a future `created_at` gives outcome `findings` and text holding `FAILED to repair`, and a committed clean archive gives outcome `success`. The shell case the REQ names, `audit-archive-timestamps blameless report-only case`, in `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh`, runs the report-only audit on the same blameless fixture and asserts a non-zero exit and the `FAILED to repair` line. The GREEN probe names the Go test only; the shell case runs in the repository gate.
- **D-04 (DECIDE & STATE, plan)** — The doc edit: `docs/product-requirements/core-cli.md` drops the REQ-811 Known gap line and adds the new shell case to the rule's Proof line. Six other Known gap lines remain (REQ-809, REQ-810, REQ-812 to REQ-815), so the `core-cli` row of `docs/product-requirements/areas.md` stays `not covered`. The doc is outside the captured write set, so the write set gains it and the new test file.

- **D-05 (DECIDE & STATE, plan)** — Pre-flight is not recorded. The repository gate the brief names ran at `b21dae95` and ended `GATE-EXIT=1` twice (106 s and 111 s, a `queue-kanban` package failure, unrelated to this REQ). The brief says to record no pre-flight then and to finish the build; the coordinator records it once a green gate exists. The focused pre-flight probe `do-work/runs/work-2026-12-05-103058/REQ-811-preflight-probe.sh` passes at `010bab90`.
- **D-06 (DECIDE & STATE, plan)** — The pre-flight probe names only TestDryRunSurfacesDoNotMutateBaselineDownloadOrTimestamps. The text/JSON command matrix test is heavy-only and skips without `DO_WORK_HEAVY_TESTS=1`, and a skip is not a pass.
- **D-07 (DECIDE & STATE, build)** — The new shell case reuses the blameless fixture of the case above it: the `--fix` run leaves that file untracked and byte-identical, which the case above already asserts. Its header reads `# audit-archive-timestamps blameless report-only case:`, so the case counter counts it (12 cases in the file).

<!-- D-XX counter: last used D-07. Next decision: D-08. -->


## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Checked at main HEAD `010bab90`. Go paths are in `skills/do-work/tools/do-work-cli/internal/` unless named in full.

**Required lessons consult.** `required_lessons` is absent; `do-work/lessons-index.md` matches only `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, which stays dropped for budget (the section above). Its timestamp entries (REQ-434: an unsupported stamp stays diagnosis-only) concern the repair planner, which this REQ does not change.

**Command code (`corehelpers/commands.go`).**
- `:671-685` `handleAuditTimestamps` parses `--fix` and `--dry-run`, then calls `runTimestampCommand`.
- `:687-740` `runTimestampCommand`. The report-only branch is `:702-718`: `successResult(nil, findings)`, a `TIMESTAMP-REPAIR-PENDING` finding per plan, outcome `findings` when plans exist, then for a non-dry run the text and `:713-715` the override that sets outcome `success` for the archive scope whenever no plan exists. That override is the defect: it ignores an actionable refusal (D-01).
- `:733-739` the `--fix` path already sets `findings` when `hasActionableTimestampRefusal(findings)` holds.
- `:770-834` `timestampCompatibilityText` prints `FAILED to repair` for a `TIMESTAMP-REPAIR-REFUSED` finding whose evidence names `git blame` or `could not derive`; the text does not read the outcome, so it stays the same.
- `:836-847` `hasActionableTimestampRefusal`, the predicate the fix reuses.

**Refusal source.** `doctor/doctor_timestamps.go:249` returns "git blame could not derive the field's source instant" for an uncommitted file; `:60` `BuildTimestampPlanForScope` turns it into the refusal finding.

**Tests.** `corehelpers/git_helpers_test.go:68` `newGitFixture` (a committed repository) and `:85` `testContext`; `corehelpers/commands_test.go:127` shows a direct handler call on a timestamp fixture. `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh:89-106` is the blameless case under `--fix`; the new report-only case goes right after it on its own fixture. `_dev/tests/prescribed-shell-case-count.sh` counts case headers from the files, so a new header needs no count edit.

**Doc.** `docs/product-requirements/core-cli.md:795` is the REQ-811 Known gap line; `:793` the rule's Proof line.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modify) — the report-only archive outcome also checks for an actionable refusal
- `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` (create) — the Go lock-in test
- `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` (modify) — the blameless report-only shell case
- `docs/product-requirements/core-cli.md` (modify) — drop the REQ-811 Known gap line, name the new shell case in the Proof line

**Files I will NOT touch:** the timestamp planner under `skills/do-work/tools/do-work-cli/internal/doctor/`, the launcher scripts, `docs/product-requirements/areas.md` (other Known gap lines remain), `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] A report-only run on an archive with an unrepairable stamp ends with outcome findings and exit 1, with the same text.
- [ ] A clean archive still exits 0.
- [ ] A shell case runs the report-only audit on the blameless fixture and asserts a non-zero exit.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `e8563231` (main HEAD, REQ-813's finalization); only the claimed working files, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-103058/REQ-811-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (163s) at `7af5aff0` (the UR-219 standalone test fix merge, run by the REQ-813 integrator). Since then only release files (`skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code. The base gate at `b21dae95` had been red on the pre-existing browser-lane timeout this fix repairs, so the builder could not record pre-flight
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*
