# Integration brief draft — REQ-838

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
Run: work-2026-12-07-133239
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239
REQ: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-838-keep-task-records-eligible-for-finalization.md
UR: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/user-requests/UR-229/input.md
Handback: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-838-handback.md
Progress log: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-133239/REQ-838-progress.log
Private scratch: /tmp/work-2026-12-07-133239/integrate-REQ-838
Held dispatch instant: 2026-12-07T13:33:12Z
Route: A; no preflight.
Release: patch, through canonical finalization only. Both requests close their UR when completed.
Commit trailer: Co-authored-by: Codex <noreply@openai.com>
Run policy: absent.
Members: REQ-838 credential-related task record finalization; REQ-840 calendar retired count. No dependencies/shared production files expected. No set-asides or mid-run changes.

Read _dev/coordinated-runs/INTEGRATOR-GUIDE.md and relevant action sections in full. Enter only read-only advance REQ-838; never recover/claim/checkpoint/Step10. Main coordinator will not write during your ownership. Retain the tool-created builder branch/path from handback; use ordinary merge with queue guard and exact base..merge range. Do not invent worktree-agent path or create a child checkout.

Run full gate in prepared detached diagnostic checkout /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/.git/work-run-work-2026-12-07-133239/drain-head at latest merge; full-gate.lock in RUN. Use canonical gate argv: bash _dev/tests/maintainer-verify.sh, with inherited environment PATH prefixed /Library/Developer/CommandLineTools/usr/bin, GOFLAGS=-p=2, GIT_CONFIG_NOSYSTEM=1, GIT_CONFIG_GLOBAL=/dev/null. These are known machine setup needed by prior passing gates. Keep argv identical in record-green-gate and advance. Helpers gate.sh/heavy.sh available; inspect them before use and verify actual result, not only helper exit. Browser lane uses actual /Applications/Google Chrome.app/Contents/MacOS/Google Chrome. No skipped required heavy lanes.

Canonical action work-heavy-testing-reference.md takes precedence over helper prose: if another ready implementation is waiting, land/review this request and hold selected heavy lanes; hand back at hold for coordinator serial next integration. At queue exhaustion a delegated drain/finalization agent drains union and finalizes held records. If no other ready implementation remains, drain/finalize current REQ. Do not restart the same held integration from scratch.

Independent review is authorized: exactly one reviewer from a different model family, supplied via a new T3 delegate_task (read-only shared checkout). Call capabilities first in your thread. Prefer Gemini Neon high for Sol build; Sol high for Gemini build. No fallback on provider failure without reporting. No additional workers. Review entry paths, anti-bloat, RED/GREEN commits, original UR and requirements. Route A concise review but acceptance must be real. Keep coordinator informed through report file and progress log.

Do not wait20min merely because macOS load average exceeds5: check for overlapping full gate/contending build processes and disk; if none run the gate and record load. Never kill unrelated processes. Commands may run asynchronously but you must collect their completion before final reply.

No actual retirement, no pushes, no inbox changes. Original untracked evidence preserved under .git/preserved-run-evidence; leave it alone. Do not widen review findings into unrequested refactors; fix concrete regressions, report-only noncritical unrelated issues.

Specific review: strict root and REQ basename boundaries, both rename/copy origin protection, actual-secret unread/unstaged behavior, second task finalizes while unrelated valid record remains dirty, manual fallback parity, audit extractor. If updating a current rule baseline, use work-pipeline or the mapped existing home; do not duplicate it.

## Concrete handback and ordering

Builder: gpt-6.2-sol high. Operative branch `t3/credential-task-finalization`; worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-cc4a840c-2eb9ddedb176f99b`. RED12c0f39ea1751b413c2822101e5ddf217662cebf; GREEN3e3b6d41870d69cba5b0d83333a295509a8178a0. Six-file manifest in handback. No other member integrated yet; REQ-840 follows. This is UR-229 only member, but NOT wave last successful integration.

Coordinator already stamped builder_handback_at and recorded builder-work once; do not record duplicate builder wait. Handback fully covers original scope; two one-line doc edits remove stale hidden-file restatements. Independently judge the hidden .env rule fix against stated real-secret requirements. A separate content-preparation ordering finding is reported: verify classification, do not silently omit it or expand scope unless critical.

Required head after your first pass: merged, qualified, project gate passed, independently reviewed, commit and Heavy Verification Plan recorded; if heavy lanes selected hold at that boundary, since REQ-840 is still runnable. Write integration report identifying held phase and all exact refs; preserve worktree for potential corrections. Finalization/drain later delegated. If planner selects no heavy lanes, finalize as guide.
