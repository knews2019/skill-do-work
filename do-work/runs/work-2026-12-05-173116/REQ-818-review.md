# Review: REQ-818 (browser probes check for a browser before building a page)

**Approve** — All 39 browser probes check for a browser first and skip in 0.01 s without one. Route B | `1e6f36f7` (`e5ebaa16..1e6f36f7`, 7 `_test.go` files under `skills/do-work-board/tools/queue-kanban/`, +88/-3).

## Named checks

- **(a) Lookup first — Pass.** All 39 `TestBrowserBehavior*` tests (15 files) call `lookupBrowserForBehaviorProbe(t)` on line 1 (26 added, 13 existing). Grep confirms no other test drives Chrome or calls the probe helpers.
- **(b) Strict-lane counting — Pass.** `strict_behavior_test.go`, the lookup, `startTrustedInputBrowserSessionAtFragment`, and `TestMain` did not change. `TestStrictProbeGuard` (0.00 s) and `TestLegacyStrictEntryPointsRejectZeroProbes/browser` (0.01 s) pass.
- **(c) `TestBrowserProbesLookUpTheBrowserFirst` — Stay (F2).** Under D-01, lookup-first is a per-probe rule; a slow skip passes runtime tests until load exceeds 120 s. A `/tmp` mutation proved removing one lookup fails in 0.01 s (`timeline_browser_probe_test.go:3434:1`), with a vacuity guard (`probeCount == 0`). Pins a real failure; keep it.
- **(d) Timeout comment (`strict_behavior_regression_test.go:20-22`) — Fail (F1).** Wrong for the `JavaScript` subtest in the same loop.
- **(e) Entry-path sweep — Pass.** Checked 6 paths: `go test .` (line-1 skip; AST test 0.03 s); `TestMaintainerStrictBrowserBehaviorLane` (`^TestBrowserBehavior` excludes AST test); `TestLegacyStrictEntryPointsRejectZeroProbes` (`/browser` 0.01 s, `/JavaScript` 2.46 s); `TestLegacyStrictEntryPointsExecuteProbes` (heavy-only, unchanged); `maintainer-verify.sh:731-753` and `test-efficiency-baseline.sh:145` (fast tier runs AST + zero-probe checks); `maintainer-verify.sh:761-774,854-864` and `heavy-lanes.json:16` (`queue-kanban-browser` runs `^TestBrowserBehavior`).
- **(f) Anti-bloat — 2.** `TestBrowserProbesLookUpTheBrowserFirst` and `startsWithBrowserLookup` (`browser_probe_test.go:106-153`, 55 lines). No extra files, options, or non-test edits; earned under D-01.
- **(g) Restatement sweep & UR-221 (follow-ups from run work-2026-12-05-103058) — Pass.** Covers F5 (REQ-818) and F3+F4 (REQ-819, defer-gate held-id refusal and dead snapshot removal); F1/F2 dropped. Nothing uncovered; no stale restatement; REQ-819 has no `Restatement sweep:` line (unread).
- **Hand-back check — Confirmed.** Claimed tests and probes exist; focused runs and `/tmp` mutation match. Full suite and Chrome runs skipped due to the active gate.

## Findings

- **F1 (Minor)** — `strict_behavior_regression_test.go:20-22`: Says every probe checks its browser and skips in 0 s; false for `JavaScript` (`node`, 2.46 s). Action: narrow to "Every browser probe..." and note JavaScript builds once. — `impact-negligible → report only`
- **F2 (Minor)** — `browser_probe_test.go:139-153`: `startsWithBrowserLookup` requires statement 0 to be a bare `*ast.ExprStmt`. `/tmp` mutation proved `t.Parallel()` fails it; `:=` capture or helper wrappers fail too. Action: skip leading `t.Parallel()` and allow `AssignStmt` if needed later. — `impact-negligible → report only`

## Suggested testing

1. Live browser stage (unassessed due to active gate): run heavy lane `queue-kanban-browser` with Chrome.

## Review

**Overall: 96%** | 2026-12-05T17:55:17Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Pass (96% ≥ 75%), approve.

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- F1 `skills/do-work-board/tools/queue-kanban/strict_behavior_regression_test.go:20-22`: loop comment overclaims "every probe looks up its browser and skips in 0 s" for the `JavaScript` subtest (`node`, 2.46 s) — impact-negligible → report only
- F2 `skills/do-work-board/tools/queue-kanban/browser_probe_test.go:139-153`: `startsWithBrowserLookup` rejects leading `t.Parallel()`, `:=` return capture, or a helper wrapper — impact-negligible → report only

**Acceptance:** Pass — implementation and local focused integration verified (`TestBrowserProbesLookUpTheBrowserFirst`, `TestStrictProbeGuard`, `TestLegacyStrictEntryPointsRejectZeroProbes/{browser,JavaScript}`, `/tmp` mutations); live browser execution unassessed here due to active machine gate.
**Restatement sweep:** nothing redefined; unread for the sweep: REQ-819
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
