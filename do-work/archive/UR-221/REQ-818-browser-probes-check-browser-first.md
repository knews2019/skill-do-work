---
id: REQ-818
title: 'Browser probes check for a browser before they build their page'
status: completed
created_at: 2026-12-05T17:29:11Z
user_request: UR-221
domain: testing
prime_files: [_dev/primes/prime-kanban-board.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: false
maintenance: false
route: B
write_set: [skills/do-work-board/tools/queue-kanban/browser_probe_test.go, skills/do-work-board/tools/queue-kanban/timeline_browser_probe_test.go, skills/do-work-board/tools/queue-kanban/durations_browser_probe_test.go, skills/do-work-board/tools/queue-kanban/clipboard_browser_probe_test.go, skills/do-work-board/tools/queue-kanban/user_request_clipboard_browser_probe_test.go, skills/do-work-board/tools/queue-kanban/user_request_progress_browser_probe_test.go, skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-05T17:34:13Z
  basis:
    - Route B
    - 7-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T17:31:07Z
dispatch_at: 2026-12-05T17:31:19Z
builder_handback_at: 2026-12-05T17:51:03Z
integration_at: 2026-12-05T17:51:19Z
review_at: 2026-12-05T17:57:03Z
heavy_verified_at: 2026-12-05T17:57:03Z
heavy_verified_revision: 1e6f36f765973fd7ef6ca8a4327dbc8b32056405
kb_status: pending
commit: 1e6f36f765973fd7ef6ca8a4327dbc8b32056405
completed_at: 2026-12-05T17:57:19Z
release_at: 2026-12-05T17:57:19Z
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
- [x] **[PLAN]:** Lookup first in each of the 26 probes that build before it (D-01), helpers unchanged (D-03), a go/ast source check holds the order (D-02), the 120 s child timeout stays with a corrected comment (D-04).
- [x] **[APPLY]:** Commit fa4faea7: one lookupBrowserForBehaviorProbe(t) line at the top of 26 probes in six test files, TestBrowserProbesLookUpTheBrowserFirst plus startsWithBrowserLookup in browser_probe_test.go, comment-only change in strict_behavior_regression_test.go. Test files only.
- [x] **[UNIFY]:** Checked all seven files in the diff; go vet . clean, gofmt -l . empty, go test -count=1 . ok (45.3 s), strict browser lane 39 of 39 PASS with Chrome 158, quiet-grep audit exit 0; no debug artifacts.

## Full Context

See `do-work/user-requests/UR-221/input.md` for complete verbatim input.

*Source: do-work capture from the run work-2026-12-05-103058 hand-back (F5).*

## Triage

**Route: B** - Exploration-guided

**Reasoning:** The REQ names the helper file and the condition, but the fix spreads over the probes that build their page before any lookup: 26 of 39 `TestBrowserBehavior*` probes in six test files. The work is test-only and stays inside `skills/do-work-board/tools/queue-kanban/`. One design choice (helper change against a per-probe guard) is settled below as a decision, so no Planning step is needed.

**Planning:** Not required

## Decisions

- **D-01 (DECIDE & STATE, plan)** — Each probe calls `lookupBrowserForBehaviorProbe(t)` as its first statement; the shared helpers keep their signatures. The capturer preferred one helper change "if that stays simple", and it does not: most of the 15 timeline probes build a live site directory, then read `index.html` from it, then edit the page, and only then call a helper; the helper would need both a lazy directory and a lazy page, which turns 48 call sites into closures. A one-line lookup at the top of the 26 probes that lack it is the order ten probe files already use. Value: a small, readable diff that removes the cause. Risk: the order is a convention per probe; D-02 makes it checked.
- **D-02 (DECIDE & STATE, plan)** — A new fast test, TestBrowserProbesLookUpTheBrowserFirst in `skills/do-work-board/tools/queue-kanban/browser_probe_test.go`, parses the package's test files and fails when a `TestBrowserBehavior*` function does not start with that lookup call, or when it finds no probes at all. It pins the real failure of this REQ: a new probe that builds a page from the live repository before the lookup brings back the 2 s per skipped probe, which shows only as a gate timeout under load. Its name does not start with `TestBrowserBehavior`, so the strict browser lane does not select it, and it runs in the ordinary suite with no browser.
- **D-03 (DECIDE & STATE, plan)** — `lookupBrowserForBehaviorProbe` and the helpers stay unchanged. The helpers keep their own lookup, so a probe calls it twice; the lookup only reads the environment and `PATH`, and counting stays in `startTrustedInputBrowserSessionAtFragment`, so the strict lane still counts each probe that ran and refuses when zero ran.
- **D-04 (DECIDE & STATE, plan)** — The child timeout of `TestLegacyStrictEntryPointsRejectZeroProbes` stays at 120 s (from `d17009ca`). The timeout is a ceiling, not a cost: a lower one makes nothing faster and brings back a timing failure under heavy load. Only its comment changes, because it says the child still builds each page before it skips, which is false after this REQ.
- **D-05 (DECIDE & STATE, plan)** — Pre-flight is not recorded by this agent; the brief overrides PLAN-AND-BUILD-GUIDE step 7. The coordinator records it with `do-work/runs/work-2026-12-05-173116/REQ-818-preflight-probe.sh` against the green gate at `79ebd4c1`.
- **D-06 (DECIDE & STATE, plan)** — The GREEN probe `do-work/runs/work-2026-12-05-173116/REQ-818-probe.sh` names TestBrowserProbesLookUpTheBrowserFirst and TestLegacyStrictEntryPointsRejectZeroProbes (both subtests). At base it fails, because the new test does not exist.
- **D-07 (DECIDE & STATE, plan)** — tdd is false, so there is no RED commit. The before-and-after proof is the timing of the strict browser entry point with no browser on `PATH`. Base `282f5811`, 1-minute load 4.4: wall 24 s, child 23.36 s, ten timeline probes skipped in 2.18 to 2.58 s each (plus the parent of two subtests at 2.26 s and 2.61 s), every other probe in 0.00 s.

- **D-08 (DECIDE & STATE, integration)** — Patch release 0.335.52. The seven changed files are `_test.go` files under `skills/do-work-board/`, which ship (none is export-ignored), and `_dev/primes/prime-releases.md` makes any commit that changes shipped files under `skills/` a release; `_dev/primes/prime-kanban-board.md` folds the board's versioning into the skill version. The standalone test fix d17009ca shipped without a version, but that was a plain commit outside a REQ finalization. No lesson is recorded: the integrator brief allows one only when the review finds it, and the review did not.

<!-- D-XX counter: last used D-08. Next decision: D-09. -->

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

Checked at main HEAD `7984e1c7`; `skills/do-work-board/tools/queue-kanban/` is unchanged since the worktree base `282f5811`. Go paths are in `skills/do-work-board/tools/queue-kanban/` unless named in full.

**Required lessons consult.** `required_lessons` is absent. `do-work/lessons-index.md` matches `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (testing, browser behavior), `_dev/primes/lessons-kanban-board.md` (timeline behavior; family `probe-reads-live-queue`) and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (family `fixed-wait-under-parallel-load`). All three cost about 10,000 tokens with `slugged: partial`, so they stay dropped for budget (the section above). From the index rows read: REQ-252 held a convention with a vacuity-guarded AST test (the shape of D-02), and REQ-682 says browser probes skip silently without their switch, so the probe asserts PASS lines.

**The lookup and the counter (`browser_probe_test.go`).**
- `:69` `lookupBrowserForBehaviorProbe` skips unless `QUEUE_KANBAN_BROWSER_PROBES=on`, then tries `QUEUE_KANBAN_BROWSER`, then the well-known names on `PATH`, else skips. It only reads the environment and `PATH`. Unchanged (D-03).
- `:98`, `:111`, `:124` the probe helpers take `pageHTML`; `:243` `startTrustedInputBrowserSessionAtFragment` calls the lookup and `:301` adds to `browserBehaviorProbeCount` just before the engine starts. Unchanged.

**Probes that build before the lookup (26 of 39).** Base run with no browser on `PATH` (D-07): only these spend time before the skip, and the slow ones are the live-repository builds.
- `timeline_browser_probe_test.go`: all 15 probes. `:62`, `:518`, `:1050` start with `generateLiveSite` (cached by `liveIndexOnce`, so only the first costs); `:628`, `:900`, `:1327`, `:1598`, `:2585`, `:3216`, `:3422`, `:3604`, `:3872` start with `generateLiveSiteInDir` (`generate_test.go:342`, a full `buildBoard` of the live repository, 2.2 to 2.6 s each); `:1832`, `:2031`, `:2397` start with `generateLiveSiteInDirAtRangeEnd` (`:1804`, a small fixture tree).
- `durations_browser_probe_test.go`: 5 probes build fixture boards or `generateDurationsMarkActivationSite` first.
- `browser_probe_test.go`: TestBrowserBehaviorMarkLabelTextExtent, TestBrowserBehaviorDrawerTicketTitlesAndGlossary and TestBrowserBehaviorProbeResultKeepsLiteralText build inline pages first.
- `clipboard_browser_probe_test.go`, `user_request_clipboard_browser_probe_test.go`, `user_request_progress_browser_probe_test.go`: one probe each, fixture first.
- The other 13 probes (`activity_scroll_browser_probe_test.go`, `blocked_badge_browser_probe_test.go`, `citations_test.go`, `completion_contrast_browser_test.go`, `generate_test.go`, `page_fragment_browser_probe_test.go`, `priority_browser_probe_test.go`, `timeline_scroll_browser_probe_test.go`, `topbar_overflow_browser_probe_test.go`) already start with `lookupBrowserForBehaviorProbe(t)`.

**Strict lane tests.**
- `strict_behavior_test.go:17` TestMaintainerStrictBrowserBehaviorLane runs `^TestBrowserBehavior` in a child with the probe switch on and the strict marker set.
- `strict_behavior_regression_test.go:10` TestLegacyStrictEntryPointsRejectZeroProbes runs that entry point with an empty `PATH`; `:20-23` its comment and 120 s timeout come from `d17009ca` (D-04). `:38` TestLegacyStrictEntryPointsExecuteProbes is heavy-only.

*Generated by plan-and-build agent (direct reads; no subagent)*

## Scope

**Files I will touch:**
- `skills/do-work-board/tools/queue-kanban/browser_probe_test.go` (modify) — the lookup first in its three probes, and the new source-scan test TestBrowserProbesLookUpTheBrowserFirst
- `skills/do-work-board/tools/queue-kanban/timeline_browser_probe_test.go` (modify) — the lookup first in all 15 timeline probes
- `skills/do-work-board/tools/queue-kanban/durations_browser_probe_test.go` (modify) — the lookup first in its 5 probes
- `skills/do-work-board/tools/queue-kanban/clipboard_browser_probe_test.go` (modify) — the lookup first in its probe
- `skills/do-work-board/tools/queue-kanban/user_request_clipboard_browser_probe_test.go` (modify) — the lookup first in its probe
- `skills/do-work-board/tools/queue-kanban/user_request_progress_browser_probe_test.go` (modify) — the lookup first in its probe
- `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go` (modify) — the zero-probe child comment no longer says each probe builds its page first; the timeout stays 120 s

**Files I will NOT touch:** `skills/do-work-board/tools/queue-kanban/strict_behavior_test.go` (the strict lane and its counting), `skills/do-work-board/tools/queue-kanban/generate_test.go` (its probes already look up first; the site builders stay shared with non-browser tests), any non-test Go file or `skills/do-work-board/tools/queue-kanban/web/` asset, `VERSION` and changelogs (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [x] With no browser on `PATH`, every probe in the strict browser lane skips in about 0.0 s and the child finishes in a few seconds.
- [x] TestLegacyStrictEntryPointsRejectZeroProbes and TestLegacyStrictEntryPointsExecuteProbes keep passing.
- [x] With a browser set in `QUEUE_KANBAN_BROWSER`, the full browser lane runs every probe and passes.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `f304f794` (main HEAD, after REQ-819's finalization and its report commit); only the claimed working file, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-173116/REQ-818-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (185s) at `8e69bc00` (REQ-819's merge, run by its integrator). Since then only release files (`CHANGELOG.md`, `VERSION`, `skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`), the lessons file `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` and `do-work/` records changed; no code
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*

## Implementation Summary

**Files changed:**
- `skills/do-work-board/tools/queue-kanban/browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/timeline_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/durations_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/clipboard_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/user_request_clipboard_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/user_request_progress_browser_probe_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go` (modified)

**What was done:** The 26 browser probes that built their page before they looked for a browser now call `lookupBrowserForBehaviorProbe(t)` as their first statement, so with no browser they skip in about 0 s instead of 2 to 2.7 s each. A new ordinary-suite test, `TestBrowserProbesLookUpTheBrowserFirst`, parses the package's test files and fails when a `TestBrowserBehavior*` function does not start with that call, or when it finds no probes. The zero-probe child keeps its 120 s timeout; only its comment changed. No non-test file changed.

The builder hand-back's Decisions D-01 to D-07 are the `## Decisions` section above with the same content, so they are not copied a second time.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

`advance --diff-range e5ebaa16..1e6f36f7`: the qualify and scope-drift gate records are both satisfied, with no debug-artifact findings.

Requirement trace against the diff (7 files, 88 insertions, 3 deletions, all `_test.go`):
- **No probe builds, reads the live repository or starts a server before the lookup.** Satisfied. 39 `TestBrowserBehavior*` functions exist in 15 test files; the 26 that lacked it now start with `lookupBrowserForBehaviorProbe(t)` (3 in `browser_probe_test.go`, 15 in `timeline_browser_probe_test.go`, 5 in `durations_browser_probe_test.go`, 1 each in the clipboard, user-request clipboard and user-request progress files). Every file that calls a probe helper is one of these 15 files, so no other test reaches the helpers with a pre-built page.
- **The lookup and strict-lane counting stay exactly as they were.** Satisfied. `lookupBrowserForBehaviorProbe`, the helpers, `startTrustedInputBrowserSessionAtFragment` and `strict_behavior_test.go` are not in the diff.
- **The child timeout decision is recorded.** Satisfied. D-04 keeps 120 s; the diff changes only the comment above it.
- **Held order.** `TestBrowserProbesLookUpTheBrowserFirst` (new, ordinary suite) parses `*_test.go` and fails on a probe whose first statement is not the bare lookup call, or when it finds zero probes.

Scope: the REQ's `## Scope` and `write_set` name the same seven files the diff touches; nothing outside them changed. No non-test file, no `web/` asset, no VERSION or changelog.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at the merge `1e6f36f7` (run's detached checkout, 1-minute load 3.3 at start): exit 0, 139 s. Green-gate record written by `advance`.
- GREEN probe `do-work/runs/work-2026-12-05-173116/REQ-818-probe.sh` (run by `advance`): passed. It requires PASS lines for `TestBrowserProbesLookUpTheBrowserFirst` and for both subtests of `TestLegacyStrictEntryPointsRejectZeroProbes`.
- Builder, at tip `fa4faea7` (from the hand-back): `go test -count=1 .` ok 45.3 s; `go vet .` clean; `gofmt -l .` empty; strict browser lane with Chrome 158 in `QUEUE_KANBAN_BROWSER`: 39 of 39 probes PASS, no SKIP; `TestLegacyStrictEntryPointsExecuteProbes` with both probe switches on: PASS.

**Result:** pass.

**Red-green validation (tdd: false, timing proof):** The no-browser strict browser child took 23.36 s at base `282f5811` (ten timeline probes skipped after 2.18 to 2.58 s each) and 0.01 s at tip, per the hand-back. Re-run once by the integrator at the merge: `TestLegacyStrictEntryPointsRejectZeroProbes/browser` PASS in 0.01 s at 1-minute load 8.2. Mutation (hand-back): removing the lookup from `TestBrowserBehaviorTimelineRowListIsOneTabStop` makes the new source check fail with that file and line.

**New/updated tests:**
- `skills/do-work-board/tools/queue-kanban/browser_probe_test.go` (from REQ-818): new `TestBrowserProbesLookUpTheBrowserFirst` holds the lookup-first order for every `TestBrowserBehavior*` probe.
- Six probe files (from REQ-818): one lookup line at the top of 26 probes; probe behavior with a browser is unchanged.
- `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go` (from REQ-818): comment only; the 120 s timeout stays (D-04).

**Heavy verification plan:** range `e5ebaa1684b68d13f7ecd5206563ceec7415b70d..1e6f36f765973fd7ef6ca8a4327dbc8b32056405`; selected lanes:
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`; reason: the seven changed files match subtree `skills/do-work-board/tools/queue-kanban`.
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`; reason: the same subtree match.

## Review

**Overall: 96%** | 2026-12-05T17:57:03Z

Reviewer: Gemini 4 Neon (thought level high) through T3 `delegate_task` on the Antigravity provider, one standard Route B review of `e5ebaa16..1e6f36f7`; the builder was Claude. Full report: `do-work/runs/work-2026-12-05-173116/REQ-818-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Pass (96% ≥ 75%).

**Named checks:** (a) all 39 `TestBrowserBehavior*` probes start with the lookup, and no other test calls the probe helpers; (b) strict-lane counting code is untouched; (c) `TestBrowserProbesLookUpTheBrowserFirst` stays: a mutation in a /tmp copy made it fail with the file and line, and nothing else sees the order; (d) see F1; entry-path sweep over `go test .`, the strict browser lane, both legacy strict-entry tests, `_dev/tests/maintainer-verify.sh` fast and heavy tiers and `_dev/tests/heavy-lanes.json`: clean; anti-bloat count 2 (the new test and its helper), both asked for by D-02.

**Important findings:** None

**Minor findings (verified by the integrator against the merge):**
- F1 `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go:20-22`: the comment sits in a loop over the JavaScript and browser lanes, and its "Every probe looks up its browser first and skips in about 0 s" fits only the browser lane (the JavaScript child took 2.46 s). The timeout claim and "the assertion is the rejection, not speed" are true for both. Verified; impact-negligible → report only
- F2 `skills/do-work-board/tools/queue-kanban/browser_probe_test.go:139-153`: `startsWithBrowserLookup` accepts only the bare call as statement 0, so a probe that starts with `t.Parallel()` or captures the lookup result fails the check. Verified. The failure message names the fix, and no probe uses either form today. impact-negligible → report only

**Acceptance:** Pass. The reviewer did not run the live browser lane because the gate was running; the integrator's heavy drain ran it (39 probes, see Heavy Verification Result).
**Restatement sweep:** UR-221 holds F5 (this REQ) and F3+F4 (REQ-819, defer-gate held-id refusal and removal of the unused reservation snapshot); nothing in the input is uncovered and nothing was redefined.
**Hand-back check:** the claimed tests and probe scripts exist and pass at the merge.
**Follow-ups created:** None (2 findings report only)

## Heavy Verification Plan

- Base `e5ebaa1684b68d13f7ecd5206563ceec7415b70d`, target `1e6f36f765973fd7ef6ca8a4327dbc8b32056405`.
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`; reasons: the seven changed files match subtree `skills/do-work-board/tools/queue-kanban`.
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`; reasons: the same subtree match.

## Heavy Verification Result

- Target `1e6f36f765973fd7ef6ca8a4327dbc8b32056405`, execution revision `1e6f36f765973fd7ef6ca8a4327dbc8b32056405` (run's detached checkout, `QUEUE_KANBAN_BROWSER` set to Google Chrome).
- `queue-kanban-javascript`: executed, exit 0, 7 s (81 tests).
- `queue-kanban-browser`: executed, exit 0, 78 s; strict mode, 39 tests ran, no lane skip.

## Lessons Learned

- **What worked:** a lookup line at the top of each probe, held by a source check, removed the cost without changing any helper signature or the strict-lane counting.
- **What didn't:** the first fix for the symptom (d17009ca, a longer child timeout) hid the cause; a skipped test reads the same in the output whether it took 0 s or 2.5 s.
- **Worth knowing:** work done before a skip check runs on every machine that skips. Put the availability check first, and hold the order with a source check, since no runtime result shows it.

## Orientation

Queue-kanban browser probes (`skills/do-work-board/tools/queue-kanban/*browser*_test.go`) each start with `lookupBrowserForBehaviorProbe(t)`; `TestBrowserProbesLookUpTheBrowserFirst` in `browser_probe_test.go` enforces that for every `TestBrowserBehavior*` function.

## Timing

Observed 2026-12-05T17:31:19Z to 2026-12-05T17:57:03Z: 25m 44s total, 33m 54s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 19m 44s | 1 |
| review | 5m 01s | 1 |
| planning | 4m 56s | 1 |
| verification-gate | 4m 02s | 2 |
| handback-merge | 11s | 1 |

Slowest stage: builder-work / builder worktree build, 19m 44s, outcome success.
