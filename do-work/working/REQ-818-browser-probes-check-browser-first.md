---
id: REQ-818
title: 'Browser probes check for a browser before they build their page'
status: claimed
created_at: 2026-12-05T17:29:11Z
user_request: UR-221
domain: testing
prime_files: [_dev/primes/prime-kanban-board.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
write_set: [skills/do-work-board/tools/queue-kanban/browser_probe_test.go]
claimed_at: 2026-12-05T17:31:07Z
---
# Browser Probes Check for a Browser Before They Build Their Page

## What

The maintainer's words, verbatim: "capture F5 as one REQ". F5, as the run hand-back stated it: browser test probes build their page from the live repository before they check whether a browser exists. That makes the test suite slow under load.

Every queue-kanban browser probe must find out first that no browser is available and skip, before it does the costly work of building its page.

## Why

`TestLegacyStrictEntryPointsRejectZeroProbes/browser` (`skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go`) runs the strict browser lane in a child process with no browser on `PATH`. Every probe in that child skips, but each one first builds its page from the live repository, which took 2 to 2.7 s per probe on a loaded machine. The child's 30 s timeout broke twice in the base gate of run work-2026-12-05-103058 (1-minute load 26 and 11), so the repository gate went red on work that had nothing to do with the board. The standalone test fix `d17009ca` raised that child timeout to 120 s. That treats the symptom; this REQ removes the cause.

## Prior Implementation

- `lookupBrowserForBehaviorProbe` (`skills/do-work-board/tools/queue-kanban/browser_probe_test.go:69`) finds the browser or skips the test.
- `runBrowserBehaviorProbe`, `runBrowserBehaviorProbeWithFlags`, `runBrowserBehaviorProbeInDirectory` and `startTrustedInputBrowserSessionAtFragment` (`browser_probe_test.go:98`, `:111`, `:124`, `:243`) call it, but they take the page HTML as an argument, so every caller has already built the page by then.
- At capture there were 39 `TestBrowserBehavior*` probes and 48 calls to those helpers. About ten test files already call `lookupBrowserForBehaviorProbe(t)` at the top of a probe (for example `blocked_badge_browser_probe_test.go:15`, `completion_contrast_browser_test.go:14`), which is the order this REQ asks for.
- Measured on 2026-12-05: run from a scratch folder, the same probes skip in 0.00 s; run against the live repository they took 2 to 2.7 s each before skipping.

## Detailed Requirements

- "capture F5 as one REQ" (the maintainer's words; F5 is quoted in What).

Capturer's notes, not the user's words:

- The condition is the rule: no browser probe builds its page, reads the live repository or starts a server before it knows a browser is available. Prefer one change in the shared helpers (for example, the helpers take a function that builds the page and call it only after the lookup) over editing every probe, if that stays simple.
- Keep `lookupBrowserForBehaviorProbe`'s skip and strict-lane counting exactly as they are: the strict lane must still count each probe that ran, and must still refuse when zero ran.
- Whether to lower the `d17009ca` child timeout back to 30 s is the builder's decision; record it.

## Constraints

- Test-only change under `skills/do-work-board/tools/queue-kanban/`. Follow `_dev/primes/prime-kanban-board.md` for whether a board version bump is needed for test-only edits.
- `TestLegacyStrictEntryPointsRejectZeroProbes` and `TestLegacyStrictEntryPointsExecuteProbes` keep passing.
- Every probe still runs and passes on a machine with a browser (`QUEUE_KANBAN_BROWSER` set); a skip is not a pass.

## Dependencies

None.

## Red-Green Proof

**RED prompt/case:** From `skills/do-work-board/tools/queue-kanban`, run the strict browser entry point the way the zero-probe test does, with no browser on `PATH`: `PATH=$(mktemp -d) go test -count=1 -run '^TestMaintainerStrictBrowserBehaviorLane$' -v .` (with the same probe-mode and marker variables `TestLegacyStrictEntryPointsRejectZeroProbes` sets), and record the wall time and the per-probe skip times.
**Why RED now:** each probe builds its page before it skips, so the run costs about 2 s per probe and grows with machine load.
**GREEN when:** the same run's probes each skip in about 0.0 s and the whole child finishes in a few seconds; `TestLegacyStrictEntryPointsRejectZeroProbes/browser` passes; and with a browser available, the full browser lane still runs every probe and passes.
**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget

- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. It matches queue-kanban testing and browser behavior.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — over budget and `slugged: partial`. Its family `fixed-wait-under-parallel-load` matches the timeout symptom.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-221/input.md` for complete verbatim input.

*Source: do-work capture from the run work-2026-12-05-103058 hand-back (F5).*
