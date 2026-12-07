# Integration brief draft — REQ-840

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
Run: work-2026-12-07-133239
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239
REQ: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-840-calendar-shows-retired-work-item-count.md
UR: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/user-requests/UR-230/input.md
Handback: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-handback.md
Progress log: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-840-progress.log
Private scratch: /tmp/work-2026-12-07-133239/integrate-REQ-840
Held dispatch instant: 2026-12-07T13:33:12Z
Route: A; no preflight.
Release: patch, through canonical finalization only. Both requests close their UR when completed.
Commit trailer: Co-authored-by: Codex <noreply@openai.com>
Run policy: absent.
Members: REQ-838 credential-related task record finalization; REQ-840 calendar retired count. No dependencies/shared production files expected. No set-asides or mid-run changes.

Read _dev/coordinated-runs/INTEGRATOR-GUIDE.md and relevant action sections in full. Enter only read-only advance REQ-840; never recover/claim/checkpoint/Step10. Main coordinator will not write during your ownership. Retain the tool-created builder branch/path from handback; use ordinary merge with queue guard and exact base..merge range. Do not invent worktree-agent path or create a child checkout.

Run full gate in prepared detached diagnostic checkout /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/.git/work-run-work-2026-12-07-133239/drain-head at latest merge; full-gate.lock in RUN. Use canonical gate argv: bash _dev/tests/maintainer-verify.sh, with inherited environment PATH prefixed /Library/Developer/CommandLineTools/usr/bin, GOFLAGS=-p=2, GIT_CONFIG_NOSYSTEM=1, GIT_CONFIG_GLOBAL=/dev/null. These are known machine setup needed by prior passing gates. Keep argv identical in record-green-gate and advance. Helpers gate.sh/heavy.sh available; inspect them before use and verify actual result, not only helper exit. Browser lane uses actual /Applications/Google Chrome.app/Contents/MacOS/Google Chrome. No skipped required heavy lanes.

Canonical action work-heavy-testing-reference.md takes precedence over helper prose: if another ready implementation is waiting, land/review this request and hold selected heavy lanes; hand back at hold for coordinator serial next integration. At queue exhaustion a delegated drain/finalization agent drains union and finalizes held records. If no other ready implementation remains, drain/finalize current REQ. Do not restart the same held integration from scratch.

Independent review is authorized: exactly one reviewer from a different model family, supplied via a new T3 delegate_task (read-only shared checkout). Call capabilities first in your thread. Prefer Gemini Neon high for Sol build; Sol high for Gemini build. No fallback on provider failure without reporting. No additional workers. Review entry paths, anti-bloat, RED/GREEN commits, original UR and requirements. Route A concise review but acceptance must be real. Keep coordinator informed through report file and progress log.

Do not wait20min merely because macOS load average exceeds5: check for overlapping full gate/contending build processes and disk; if none run the gate and record load. Never kill unrelated processes. Commands may run asynchronously but you must collect their completion before final reply.

No actual retirement, no pushes, no inbox changes. Original untracked evidence preserved under .git/preserved-run-evidence; leave it alone. Do not widen review findings into unrequested refactors; fix concrete regressions, report-only noncritical unrelated issues.

Specific review: count REQ IDs not URs; initial and filtered Calendar rendering; missing/empty/unreadable distinction without phantom zero; board refresh; unchanged totals/daily cards. Existing Go boardData lacks explicit error boolean: judge current warnings/error behavior and do not silently assert an unreadable count is zero. Update kanban-board baseline in its one existing rule home if this changes the rule in force. No browser tool UI work requested: automated existing test harness is allowed.

## Concrete handback and ordering

Builder Gemini4Neon high (provider reports gemini-4-neon-high). Operative branch `t3/kanban-retired-count`; worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-7bd290b2-26efdaed9901c8cf`. Base74a9259c; RED1e1c74a3ce038a7899cef276b29955cc780b60e3; GREENf569c4c15a00bed3bd9e236e47a4da186f6b8335. Three-file manifest; two new JavaScript harness tests and render helper. Handback claims +320 test lines for +18 production lines: judge whether existing harness reuse can simplify without losing meaningful coverage, but avoid rewriting merely to shrink a number.

Coordinator recorded builder timing and builder_handback_at already, do not duplicate. Follow original UR screenshot and captured requirements; empty/unreadable both omit count but unreadable warning persists, active filter summary intentionally unchanged. No newer user steering. You must conduct wave-end Restatement Sweep across838/840 once allother members archived or setaside;838 may still be heavyheld, so tell coordinator if trigger not yet holds.

First read REQ-838-integration-report.md for main base/held state before merge. If838 held and your checks/review pass with heavy lanes, also hold and hand back exact plan. A final delegated drain/finalization pass will drain union and finalize both, not repeated separate heavy runs.

## Updated wave at dispatch

REQ-838 is merged at90096f19 and reviewed/held for heavy lanes. REQ-841 critical follow-up now claimed, builds in ownworktree concurrently, allowed ROOT writes only exact handback/progress. All current REQ metadata/probes committed before your dispatch. You are sole mainwriter otherwise. Three members838,840,841. You are NOT finalwaveintegration; no restatementsweep yet. After your review hold selected heavy lanes; do not drain/finalizewhile841builds. Handback mainownership and exactrange when held. Use original840 builderrange plus integrationseams only. Record needed kanbanbaseline rule change for finalization and leaveprojectclean at hold.
