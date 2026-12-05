# REQ-818 hand-back (browser probes check for a browser before they build their page)

Route B. Branch `worktree-agent-REQ-818-browser-probes-check-browser-first`, tip `fa4faea7`, base `282f5811`. Pre-flight not recorded by this agent (brief, D-05).

## Commits

- `fa4faea7` [REQ-818] browser probes look up the browser before they build their page (tdd: false, so no RED commit)

## Files

All under `skills/do-work-board/tools/queue-kanban/`, test files only:
- `browser_probe_test.go`: lookup first in 3 probes; new TestBrowserProbesLookUpTheBrowserFirst and its helper startsWithBrowserLookup (go/ast scan, vacuity guard).
- `timeline_browser_probe_test.go`: lookup first in 15 probes.
- `durations_browser_probe_test.go`: lookup first in 5 probes.
- `clipboard_browser_probe_test.go`, `user_request_clipboard_browser_probe_test.go`, `user_request_progress_browser_probe_test.go`: lookup first in 1 probe each.
- `strict_behavior_regression_test.go`: comment only; the 120 s child timeout stays (D-04).

## Scope changes

The captured `write_set` named only `browser_probe_test.go`. The fix touches the six probe files plus the regression test comment (D-01); `write_set` and `## Scope` in the REQ list all seven. No non-test file changed.

## Red-green evidence

Strict browser entry point, no browser on `PATH` (compiled test binary, env as TestLegacyStrictEntryPointsRejectZeroProbes sets it), from the package folder:
- Base `282f5811`, load 4.4: wall 24 s, child 23.36 s. Ten timeline probes skipped in 2.18 to 2.58 s each, plus two subtest parents at 2.26 s and 2.61 s; all others 0.00 s. 52 SKIP lines.
- Tip `fa4faea7`, load 9.8: wall under 1 s, child 0.01 s. All 39 probes skip at 0.00 s (39 SKIP lines; subtests no longer start).
- Pre-flight probe at main `7984e1c7`: TestLegacyStrictEntryPointsRejectZeroProbes/browser 36.68 s (over the old 30 s child limit). GREEN probe at tip: the same subtest 0.01 s.
- Mutation: removing the lookup from TestBrowserBehaviorTimelineRowListIsOneTabStop makes TestBrowserProbesLookUpTheBrowserFirst fail with its file:line; restored.

## Verification

- `bash do-work/runs/work-2026-12-05-173116/REQ-818-probe.sh` at tip: exit 0 (TestBrowserProbesLookUpTheBrowserFirst 0.02 s, RejectZeroProbes JavaScript 2.55 s, browser 0.01 s). At base: exit 1 (test absent).
- Full strict browser lane at tip, `QUEUE_KANBAN_BROWSER=/Applications/Google Chrome.app/Contents/MacOS/Google Chrome` (Google Chrome 158.0.8127.108), load 8.3: `go test -count=1 -run '^TestMaintainerStrictBrowserBehaviorLane$'` PASS in 90.85 s; 39 of 39 probes PASS, no SKIP, no FAIL.
- TestLegacyStrictEntryPointsExecuteProbes with `QUEUE_KANBAN_BROWSER_PROBES=on QUEUE_KANBAN_JAVASCRIPT_PROBES=on` and the same browser: PASS (JavaScript 7.60 s, browser 100.61 s).
- Ordinary suite `go test -count=1 .` in the package: ok, 45.3 s. `go vet .` clean, `gofmt -l .` empty.
- `bash _dev/tests/quiet-grep-pipeline-audit.sh`: exit 0 (tracked files); the two untracked probes were checked by hand (no `| grep -q`, no process substitution).
- Board prime rules: versioning applies (no own changelog; a release, if any, is the integrator's call, and this is test-only); parser lock-step not touched; no build outputs.

## Decisions

D-01 to D-07 are in the REQ. The ones the integrator must know: D-01 lookup at the top of each probe, helpers unchanged; D-02 new source-scan test outside the `^TestBrowserBehavior` pattern; D-04 the 120 s child timeout stays.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Browser test probes skip at once when no browser is installed** — Each queue-kanban browser probe now looks up a browser before it builds its page, and a source check keeps that order for new probes. What changes for an installed copy: nothing at run time; the board's test suite skips its browser probes in about 0 s instead of about 2 s each on a machine with no browser.

## Proposed lesson

- [family: fixed-wait-under-parallel-load] A skipped test can still cost seconds: anything it does before its skip check runs on every machine that skips it, and a skip looks the same in the output whether it took 0 s or 2.5 s. Put the availability check first, and hold the order with a source check, since no runtime result shows it.
