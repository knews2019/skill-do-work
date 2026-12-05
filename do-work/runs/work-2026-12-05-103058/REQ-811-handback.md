# REQ-811 hand-back (audit-archive-timestamps report-only run exits non-zero when a value cannot be repaired)

Route B. Branch `worktree-agent-REQ-811-audit-archive-timestamps-report-only-exits-nonzero`, tip `0f35f722`, base `010bab90`.

## Commits
- `f285344d` [REQ-811] RED: report-only archive audit must fail on an unrepairable stamp (two test files only)
- `0f35f722` [REQ-811] GREEN: report-only archive audit exits 1 on an unrepairable stamp

## Files
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified, +2 -1). Only function changed: `runTimestampCommand`, the report-only archive override (`len(plans) == 0` now also needs `!hasActionableTimestampRefusal(findings)`). REQ-810 also edits this file; this hunk sits in `runTimestampCommand` only.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/audit_timestamps_test.go` (created): `TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp`.
- `_dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` (modified, +11): new case `audit-archive-timestamps blameless report-only case`.
- `docs/product-requirements/core-cli.md` (modified): the REQ-811 Known gap line is removed; the rule's Proof line names the new shell case and Go test.

## Scope changes
- The write set gained `audit_timestamps_test.go` (new file, so it cannot conflict with REQ-810) and `docs/product-requirements/core-cli.md` (the REQ's own doc requirement). Both are in `## Scope` and `write_set`.
- `docs/product-requirements/areas.md` is not changed: six other Known gap lines remain (REQ-809, REQ-810, REQ-812 to REQ-815). The coordinator's note says the last UR-219 member to remove a Known gap line sets the `core-cli` row to `covered`.

## Red-green evidence
- RED at `f285344d`: `go test -count=1 -v -run '^TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp$' ./internal/corehelpers/` → FAIL `report-only run printed FAILED to repair but ended with outcome "success"`. `DO_WORK_MAINTAINER_TIER=heavy bash _dev/tests/prescribed-shell-cases/audit-archive-timestamps.sh` → `FAIL: audit-archive-timestamps blameless report-only case exited zero on an unrepairable defect`, `12 cases, 1 failure`.
- GREEN at `0f35f722`: the Go test PASS; the shell file `12 cases, 0 failures` (the voiced-refusal case, a permanent refusal, still exits 0; the clean-archive case still exits 0).

## Verification
- `go test -count=1 ./internal/corehelpers/...` ok (8.0 s).
- `DO_WORK_HEAVY_TESTS=1 go test -run '^TestAllSeventeenPublicCommandsRunInTextAndJSONWithStableStatusAndNoDryRunEffects$' ./internal/corehelpers/` PASS (2.5 s).
- `gofmt -l internal/corehelpers/` empty; `go vet ./internal/corehelpers/` clean.
- GREEN probe `bash do-work/runs/work-2026-12-05-103058/REQ-811-probe.sh` in the worktree: `REQ-811 probe: 1 test passed`.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh` passed (189 tracked shell files). Both REQ-811 probes use here-strings, no `| grep -q`.
- Not run: `_dev/tests/maintainer-verify.sh` (the integrator runs it).
- Pre-flight NOT recorded: the base gate at `b21dae95` ended `GATE-EXIT=1` twice (`base-gate-run1.log` 111 s, `base-gate-run2.log` 106 s, `queue-kanban` package failure). The brief's `base-gate.log` was never written; I read the two run logs. The focused pre-flight probe passes at `010bab90`. Exact argv for the coordinator once a gate is green: `bash skills/do-work/tools/do-work-cli.sh --repo-root /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 --format json advance REQ-811 --request-path do-work/working/REQ-811-audit-archive-timestamps-report-only-exits-nonzero.md --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- bash do-work/runs/work-2026-12-05-103058/REQ-811-preflight-probe.sh`

## Decisions
- D-01: narrow the existing override with the predicate the `--fix` path already uses; text unchanged.
- D-02: the `--dry-run` report-only path is out of scope.
- D-03: lock-in is a Go test in a new file plus the shell case; the probe names the Go test only.
- D-04: doc edit; `areas.md` stays `not covered`.
- D-05: pre-flight not recorded (gate exit 1).
- D-06: pre-flight probe names one test (the matrix test is heavy-only).
- D-07: the shell case reuses the blameless fixture.

## Discovered Tasks
- None.

## Proposed CHANGELOG entry
**audit-archive-timestamps report-only run exits 1 on a stamp it cannot repair.** What changes for an installed copy: running `audit-archive-timestamps` without `--fix` now exits 1 when it prints `FAILED to repair` for a stamp Git blame cannot source, the same as `--fix`, so a caller that gates on the exit code sees it. The printed text is unchanged, a clean archive still exits 0, and a permanently refused value still exits 0.

## Proposed lesson
- none
