## Commits

- RED `d909f8894caddbdd4c813df60115b21ebc74ebd7`
- GREEN `dee04dcb308e4be97b768ed20ff774063e650b95`
- Assigned branch `t3/fix-retirement-calibration` in `/Users/t2/.t3/worktrees/skill-do-work2/t3-9ab1ac43-f18f781059199797`.

## Files

- Modified `skills/do-work-board/tools/queue-kanban/durations_test.go`.
- Canonical ROOT evidence is in the claimed REQ, the pre-flight section and JSON, and both focused probes. The pre-flight advance also recorded the shared red baseline.

## Scope changes

None. The board prime applies to release bookkeeping for the integrator. The patch changes only a Go test file. Parser behavior, render behavior, and build artifacts were outside the write set.

## Red-green evidence

The RED test using the live board reported 22 completions and 19.8750 minutes for August 15. The GREEN test uses the timestamp and status inputs from both historical days in `e504db45`. It asserts 25 August 15 completions and an independently known 19.65-minute median, and checks July 31's two completions, one retained sample, idle-gap exclusion, 2.5167-minute ruled median, and 328.8667-minute unruled median.

## Verification

- Pre-flight recorded. The repository gate at `461befda` exited 1 in 84s and 1 on retry in 58s with the intake fingerprint. The advance focused baseline also exited 1 twice and recorded the red baseline. Carry these statuses into the final Testing section.
- `bash REQ-829-probe.sh` passed both named tests in the assigned worktree.
- Board module `go test -count=1 ./...` passed in 44.274s.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh` and `git diff --check` passed.
- Final repository gate belongs to the coordinator. Keep REQ-821 gated until it passes.

## Decisions

D-01. Freeze the original calibrated dates' inputs in the test. The live smoke compares aggregation with the measurable tickets in that checkout, so archive size and membership can change.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Keep board duration calibration tests stable across archive retirement.** Board test runs verify the original calibration figures from a fixed historical sample. Installed board behavior is unchanged.

## Proposed lesson

- When pinning historical statistics, freeze the inputs as well as the expected numbers. Exercise current archive reads with expectations derived from the current corpus.
