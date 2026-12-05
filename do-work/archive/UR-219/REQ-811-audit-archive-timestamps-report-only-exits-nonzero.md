---
id: REQ-811
title: 'audit-archive-timestamps report-only run exits non-zero when a value cannot be repaired'
status: completed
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
integration_at: 2026-12-05T11:30:56Z
review_at: 2026-12-05T11:39:52Z
commit: e2aab52af32f32d83d2612ef0fe8afe0ef708d0c
heavy_verified_at: 2026-12-05T11:40:06Z
heavy_verified_revision: e2aab52af32f32d83d2612ef0fe8afe0ef708d0c
kb_status: pending
completed_at: 2026-12-05T11:40:22Z
release_at: 2026-12-05T11:40:22Z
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
- [x] **[PLAN]:** Narrow the report-only archive override in runTimestampCommand with hasActionableTimestampRefusal, the predicate --fix already uses (D-01); lock it in with a new Go test file and a shell case on the blameless fixture (D-03); drop the REQ-811 Known gap line in core-cli.md (D-04). (from the builder hand-back)
- [x] **[APPLY]:** commands.go +2 -1 (one condition plus a comment in runTimestampCommand); audit_timestamps_test.go created; audit-archive-timestamps.sh +11 (blameless report-only case); core-cli.md Known gap line removed, Proof line names the new case and test. RED f285344d, GREEN 0f35f722. (from the builder hand-back)
- [x] **[UNIFY]:** go test -count=1 ./internal/corehelpers/... ok; heavy command matrix test PASS; gofmt -l and go vet clean; shell case file 12 cases, 0 failures; quiet-grep-pipeline-audit passed; GREEN probe passed. No debug artifacts in the diff. (from the builder hand-back)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** One condition in the report-only branch of `runTimestampCommand` (`skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go`), one new Go test file, one new shell case and one doc line. The REQ names the function and the fixture; the reads needed are the timestamp command, its text renderer and the existing shell cases. No design choice needs a Planning step.

**Planning:** Not required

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

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified): in `runTimestampCommand`, the report-only archive override sets outcome `success` only when no repair is planned and `hasActionableTimestampRefusal(findings)` is false. One comment line explains the rule.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` (created): `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp` checks a clean committed archive ends `success`, and an untracked archived REQ with a future `created_at` prints `FAILED to repair`, plans no repair, ends `findings` and keeps its bytes.
- `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` (modified): new case `audit-archive-timestamps blameless report-only case` runs the report-only audit on the blameless fixture and asserts a non-zero exit, the `FAILED to repair` line and unchanged bytes.
- `docs/product-requirements/core-cli.md` (modified): the REQ-811 Known gap line is removed; the Proof line names the new shell case and Go test.

**What was done:** A report-only `audit-archive-timestamps` run now exits 1 when it prints `FAILED to repair`, the same as `--fix`. The printed text is unchanged, a clean archive and a permanently refused value still exit 0.

## Decisions

(from the builder hand-back; moved here from after Triage so the sections follow the classifier's order)

- **D-01 (DECIDE & STATE, plan)** — The fix keeps the report-only archive branch's override and narrows it: the outcome becomes success only when no repair is planned and no finding is an actionable refusal (`hasActionableTimestampRefusal`). The text output is built before the outcome is set, so the printed text cannot change. Value: one condition, the same predicate the `--fix` path already uses. Risk: none known; a permanent (non-actionable) refusal keeps exit 0, as the core-cli rule says.
- **D-02 (DECIDE & STATE, plan)** — The `--dry-run` report-only path is out of scope: the REQ names a run with no `--fix` and no `--dry-run`, and the dry-run JSON path already reports findings from its own condition.
- **D-03 (DECIDE & STATE, plan)** — The lock-in is two tests. A Go test, `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`, in a new file `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` (a new file so REQ-810's edits near the same package cannot conflict): an untracked archived REQ with a future `created_at` gives outcome `findings` and text holding `FAILED to repair`, and a committed clean archive gives outcome `success`. The shell case the REQ names, `audit-archive-timestamps blameless report-only case`, in `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh`, runs the report-only audit on the same blameless fixture and asserts a non-zero exit and the `FAILED to repair` line. The GREEN probe names the Go test only; the shell case runs in the repository gate.
- **D-04 (DECIDE & STATE, plan)** — The doc edit: `docs/product-requirements/core-cli.md` drops the REQ-811 Known gap line and adds the new shell case to the rule's Proof line. Six other Known gap lines remain (REQ-809, REQ-810, REQ-812 to REQ-815), so the `core-cli` row of `docs/product-requirements/areas.md` stays `not covered`. The doc is outside the captured write set, so the write set gains it and the new test file.

- **D-05 (DECIDE & STATE, plan)** — Pre-flight is not recorded. The repository gate the brief names ran at `b21dae95` and ended `GATE-EXIT=1` twice (106 s and 111 s, a `queue-kanban` package failure, unrelated to this REQ). The brief says to record no pre-flight then and to finish the build; the coordinator records it once a green gate exists. The focused pre-flight probe `do-work/runs/work-2026-12-05-103058/REQ-811-preflight-probe.sh` passes at `010bab90`.
- **D-06 (DECIDE & STATE, plan)** — The pre-flight probe names only TestDryRunSurfacesDoNotMutateBaselineDownloadOrTimestamps. The text/JSON command matrix test is heavy-only and skips without `DO_WORK_HEAVY_TESTS=1`, and a skip is not a pass.
- **D-07 (DECIDE & STATE, build)** — The new shell case reuses the blameless fixture of the case above it: the `--fix` run leaves that file untracked and byte-identical, which the case above already asserts. Its header reads `# audit-archive-timestamps blameless report-only case:`, so the case counter counts it (12 cases in the file).

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Gate records:** `advance --diff-range 0ed49035..e2aab52a` returned outcome `success` at phase `qualify` with no findings: no debug artifacts, no scope drift, P-A-U boxes ticked.

**Requirement trace (diff `0ed49035..e2aab52a`, 4 files, +68 -3):**
- Report-only run ends `findings` and exits 1 on an actionable refusal even with no plan, same text: `commands.go` `runTimestampCommand` now sets `success` only when `len(plans) == 0 && !hasActionableTimestampRefusal(findings)`. Before the override, `successResult(nil, findings)` already gives `findings` for a non-info refusal, so the run keeps that outcome. The text is built from `timestampCompatibilityText` before the outcome is set and does not read it, so the text is unchanged. The `--dry-run` path (D-02) is untouched.
- A clean archive still exits 0: no refusal, no plan, so the override still sets `success`; the Go test asserts it and the existing `clean-archive case` still covers the shell path.
- Lock-in shell case on the blameless fixture with a non-zero exit: `audit-archive-timestamps blameless report-only case` in `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh`.
- Known gap line: removed from `docs/product-requirements/core-cli.md`; other Known gap lines remain for open UR-219 members, so `docs/product-requirements/areas.md` stays untouched, as the REQ says.

**Scope:** declared 4 files in `## Scope` and `write_set`; touched the same 4. No VERSION or CHANGELOG hunks on the branch.

**TDD:** RED `f285344d` re-run by the integrator from a `git archive`: `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp` fails with `report-only run printed FAILED to repair but ended with outcome "success"`, the stated reason.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `e2aab52a` (run's detached checkout, via `_dev/coordinated-runs/helpers/gate.sh`), then `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-811-probe.sh`.
**Result:** ✓ Repository gate exit 0 (147 s, 1-minute load 3.0 at start, one run). Probe passed: `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp` PASS. Green-gate record written for `e2aab52a`; `scope-drift`, `run-blocked-check` and `green-gate` records satisfied.

**Red-green validation:**
- `corehelpers` `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`: ✗ at RED `f285344d` (`report-only run printed FAILED to repair but ended with outcome "success"`, re-run by the integrator from a `git archive` of that commit) → ✓ at GREEN `0f35f722` and at the merge.
- Shell case `audit-archive-timestamps blameless report-only case`: ✗ at RED (`exited zero on an unrepairable defect`, `12 cases, 1 failure`) → ✓ at GREEN (`12 cases, 0 failures`), from the builder hand-back. At the merge it runs inside the `staged-skills` heavy lane (`staged-skills-contract.sh` → `prescribed-shell-scripts-behavior.sh` under `DO_WORK_MAINTAINER_TIER=heavy`).

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`
- `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` `audit-archive-timestamps blameless report-only case`

**Heavy verification plan:**
- Range: `0ed49035762fa4e19c1466e0a82217d6b866320e..e2aab52af32f32d83d2612ef0fe8afe0ef708d0c`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — `audit-archive-timestamps.sh` matched subtree `_dev/tests`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — `audit-archive-timestamps.sh` matched subtree `_dev/tests`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — the shell case file matched `_dev/tests`; `commands.go` and `audit_timestamps_test.go` matched `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same three files matched `_dev/tests` and `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched `_dev/tests` and `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched `_dev/tests` and `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 97%** | 2026-12-05T11:39:52Z | Verdict: Approve

Reviewer: Gemini 4 Neon (Antigravity, `delegate_task`, thought level high), another model family than the Claude builder; standard Route B review of `0ed49035..e2aab52a`. Full report: `do-work/runs/work-2026-12-05-103058/REQ-811-review.md`.

| Dimension | Score |
|---|---|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 90% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Entry-path sweep:** `runTimestampCommand` has two callers: `handleAuditTimestamps` (archive scope, the changed path) and `handleRepairTimestamps` (active scope, always `apply=true`, unchanged). `hasActionableTimestampRefusal` is read at the new report-only check and at the two `--fix` checks, on the same `findings` slice. Changed, as intended: report-only `audit-archive-timestamps` in text and JSON, and `scripts/audit-archive-timestamps.sh` without `--fix`. Unchanged: `--fix`, `--dry-run`, `repair-req-timestamps` and its launcher, `doctor` / blanked-REQ scan and `session-start` (they reach the planner, not this outcome).
**Checks asked for by name:** (a) the report-only path prints `FAILED to repair` under exactly the `hasActionableTimestampRefusal` condition (with no applied findings on that path), and `--fix` code is untouched; (b) a non-blame permanent refusal and a clean archive still exit 0 (Go test and shell `clean-archive` / `voiced-refusal` cases); (c) the predicate means the same on both paths; (d) REQ-810's `handleNow` `UTCInstant` change and this REQ's change both survive in `commands.go` at `e2aab52a`, no conflict markers (integrator also grepped: none).
**Anti-bloat count:** 0 (no helper, option, file or test the REQ did not name; the new test file is in `write_set`, D-03).
**Important findings:** None
**Minor findings:**
- **F1** (`audit_timestamps_test.go:15-54`, noncritical): the Go test does not assert the permanent-refusal exit 0 or `--format json`. Integrator check: the permanent refusal is pinned by the shell `voiced-refusal case`, and JSON reads the same `Outcome` field. → report only.
- **F2** (`commands.go:806,844`, nit, pre-existing): the actionable-refusal substring match runs over evidence that includes the raw field value. Integrator check: true, and the same match drives the printed text, so text and exit code still agree. → report only.
**Integrator verification of the hand-back:** RED `f285344d` re-run from a `git archive` fails for the stated reason; the test passes at the merge (probe through `advance`); the shell case runs in the `staged-skills` heavy lane, exit 0.
**Follow-ups created:** None (2 findings report only)
*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `0ed49035762fa4e19c1466e0a82217d6b866320e`
- Target: `e2aab52af32f32d83d2612ef0fe8afe0ef708d0c`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` matched subtree `_dev/tests`
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — the same file matched subtree `_dev/tests`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `_dev/tests` and `skills/do-work/tools/do-work-cli` subtrees
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — `_dev/tests` and `skills` subtrees
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — `_dev/tests` and `skills/do-work/tools/do-work-cli` subtrees
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — `_dev/tests` and `skills/do-work/tools/do-work-cli` subtrees

## Heavy Verification Result

- Target: `e2aab52af32f32d83d2612ef0fe8afe0ef708d0c`; execution revision `e2aab52af32f32d83d2612ef0fe8afe0ef708d0c` (run's detached checkout, `_dev/coordinated-runs/helpers/heavy.sh`, `QUEUE_KANBAN_BROWSER` set), no findings.
- `queue-kanban-javascript`: executed, exit 0, 7 s
- `queue-kanban-browser`: executed, exit 0, 80 s
- `do-work-cli-integrations`: executed, exit 0, 76 s
- `staged-skills`: executed, exit 0, 33 s (runs `prescribed-shell-scripts-behavior.sh`, which holds the new `audit-archive-timestamps blameless report-only case`)
- `updater`: executed, exit 0, 71 s
- `installer`: executed, exit 0, 31 s

## Lessons Learned

- **What worked:** reusing the predicate the `--fix` path already had (`hasActionableTimestampRefusal`) made the fix one condition, and the text and the exit code now come from the same test.
- **What didn't:** nothing in the build; the builder could not record pre-flight because the base gate was red on an unrelated failure, and the coordinator recorded it later.
- **Worth knowing:** none beyond the hand-back; the builder proposed no lesson and the review found none.

## Orientation

`do-work-cli` `corehelpers`: `runTimestampCommand` owns the outcome of both timestamp commands; the printed text comes from `timestampCompatibilityText`, and a report-only archive run's exit code now follows the same actionable-refusal test that prints `FAILED to repair`.

## Timing

Observed 2026-12-05T10:32:47Z to 2026-12-05T11:39:52Z: 1h 07m 05s total, 1h 39m 23s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 57m 51s | 1 |
| planning | 13m 45s | 1 |
| exploration-preflight | 11m 34s | 1 |
| verification-gate | 8m 01s | 2 |
| review | 7m 44s | 1 |
| handback-merge | 28s | 1 |

Slowest stage: builder-work / builder worktree build, 57m 51s, outcome success.
