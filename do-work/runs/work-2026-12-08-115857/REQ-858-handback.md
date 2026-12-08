Branch: worktree-agent-REQ-858-go-test-duration-writer-creates-log-header
Tip commit: 55da5250b6d25833be1ca1d78115f1a9291643ed

## Files

- `_dev/tests/run-go-tests-with-budget.sh` (modified) — ensures parent directory exists and sources `_dev/tests/test-duration-log.sh` in a subshell when duration logging is active (`DO_WORK_TEST_DURATION_LOG`, `DO_WORK_TEST_RUN_ID`, and `DO_WORK_TEST_REPO_ROOT` are non-empty) before Python appends rows.
- `_dev/tests/run-go-tests-with-budget-behavior.sh` (modified) — adds the fresh-duration-log RED/GREEN test case verifying header creation via `_dev/tests/test-duration-log.sh` and single-header append on a second run.

## Tests

Focused tests passed on first try: yes

Commands run:
- `bash _dev/tests/run-go-tests-with-budget-behavior.sh` (before fix, RED) — exited 1.
- `bash _dev/tests/run-go-tests-with-budget-behavior.sh` (after fix, GREEN) — exited 0 (`Go test budget behavior probes passed.`).
- `shellcheck --severity=warning -- _dev/tests/run-go-tests-with-budget.sh _dev/tests/run-go-tests-with-budget-behavior.sh` — exited 0 (no warnings).
- `bash _dev/tests/quiet-grep-pipeline-audit.sh` — exited 0 (`quiet-grep pipeline audit passed (236 tracked shell files, 19 must-flag and 7 must-not-flag shapes).`).
- `grep -rn "test-durations\|DO_WORK_TEST_DURATION_LOG" _dev skills --include='*.sh' --include='*.py'` — exited 0; confirmed all writers:
  - `_dev/tests/test-duration-log.sh`: owns `duration_log_header`, creates the log atomically via `ln` when missing, validates line 1, and appends rows in `record_test_duration`. Used by `_dev/tests/maintainer-verify.sh` (`run_heavy_probe_lane`), `_dev/tests/contract-regressions.sh`, `_dev/tests/probe-batch.sh`, `_dev/tests/test-efficiency-baseline.sh`, and `_dev/tests/test-efficiency-baseline-behavior.sh`.
  - `_dev/tests/run-go-tests-with-budget.sh`: previously appended without creating a header; now sources `_dev/tests/test-duration-log.sh` first so every entry point creates and validates the header.
  - `_dev/tests/fast-stage-reuse-behavior.sh` (line 170): synthetic `$probe_fixture_root/project/do-work/test-durations.tsv` fixture inside `mktemp -d` testing `seal_exclusions` fingerprint exclusion; never writes the repo log or invokes `_dev/tests/test-duration-log.sh`.

Red-green evidence:
- Test: fresh duration log probe in `_dev/tests/run-go-tests-with-budget-behavior.sh`
- Failing output before fix: `FAIL: budget runner created a fresh duration log that failed header check: FAIL: test duration log has an invalid header: /var/folders/2w/kw8sv6rd1z15yjykl787ryph0000gn/T//go-test-budget-behavior.h9zYbb/fresh-test-durations.tsv`
- Passing output after fix: `Go test budget behavior probes passed.`

## Decisions

- D-01: **DECIDE & STATE** — Initialize and validate `DO_WORK_TEST_DURATION_LOG` inside `_dev/tests/run-go-tests-with-budget.sh` by sourcing `_dev/tests/test-duration-log.sh` in a subshell (guarded on `DO_WORK_TEST_DURATION_LOG`, `DO_WORK_TEST_RUN_ID`, and `DO_WORK_TEST_REPO_ROOT` being set), rather than duplicating the header string in Python or creating the header only in `_dev/tests/maintainer-verify.sh`. This covers every entry point (including direct `run-go-tests-with-budget.sh` runs and isolated Go heavy lanes), leaves `_dev/tests/test-duration-log.sh` as the single owner of the header text and atomic `ln` creation, and avoids leaking sourced shell variables into the runner.

## Discovered Tasks

None.

## Lessons read

None.

## Checks

1. Planned the approach (single header owner via `_dev/tests/test-duration-log.sh` sourced from `_dev/tests/run-go-tests-with-budget.sh`) and wrote the RED test before editing production code.
2. Stayed strictly inside `_dev/tests/` scope with no shipped files under `skills/` modified.
3. Ran `git diff --stat main...HEAD` (`2 files changed, 57 insertions(+)`), re-read both changed files in full, verified clean `git status --short`, and confirmed no debug output or unfinished markers remain.
