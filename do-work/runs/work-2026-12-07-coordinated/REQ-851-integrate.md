# REQ-851 integration brief

ROOT: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2
RUN: /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-07-coordinated
Run: work-2026-12-07-coordinated
Request: do-work/working/REQ-851-delete-fan-out-limits-from-do-work-cli.md
UR: UR-234, closes when 851 finalizes; 850 is complete.
Branch: t3/implement-req-851-serial-workflow
Worktree: /Users/t2/.t3/worktrees/skill-do-work2/t3-a8b0eaf2-149cf926ba9a495c
Builder base: ef52adf19a55a0ae1c39a67eb2e25b61bf8fd546
RED: 64e6706a5752c08843b2058171dd38be1b4b4264
GREEN: 4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662
Builder: gpt-6.2-sol high
Route: C, tdd true
Scratch: /tmp/do-work-coordinated-20261207/integrate-REQ-851
Release: minor 0.342.0 from 0.341.3, re-read live version. Removing accepted CLI flags and result fields is a breaking change below 1.0 per suite-releases.md.
Trailer: Co-authored-by: Do-Work Agent <do-work@local>

Read current skills/do-work/SKILL.md, actions/work.md and phase references from implementation merge through finalization. Use worktree-isolation-reference.md for merge contract; deleted coordinated guides stay deleted. User explicitly delegates integration to you while main coordinates. Do not select or claim another request. Main coordinator pauses ROOT writes during your task. No other builder runs.

Read own REQ first, then full handback. Commit exact own plan/run artifacts below first pre; leave shared baseline dirt unless canonical transaction owns it. Check empty index, own stage paths, builder three-dot do-work queue guard; capture first pre once, no-ff merge with any seams inside merge, latest merge literal. Preserve actual PAU proof, write Implementation Summary, Decisions and qualification with real diff. Handback already predates integration: skip builder gap timing, preserve existing stamps. Need focused GREEN probe: builder supplied only preflight-probe; create own RUN/REQ-851-probe.sh from exact named GREEN proof with real passed/test-count assertions and under30s, or pass exact test argv after advance --. Never substitute baseline probe as GREEN evidence.

Independent Gemini reviewer is running read-only on builder checkout. Report will be /tmp/do-work-coordinated-20261207/REQ-851-independent-review.md; coordinator relays completion. Proceed merge/gates while it reviews; do not mutate/delete its checkout before it finishes. Copy completed report to RUN/REQ-851-review.md, assess findings, verify merge contains no unreviewed changes, append Review and exact tested tip. No duplicate reviewer unless substantive fixes. New targeted review must be new delegate_task; no other subagents. If review report is absent after other required work, report dependency, no polling loop. Small required fixes are yours on builder branch, then remerge/reverify; preserve first pre.

Pinned gate checkout: ROOT/.git/work-run-work-2026-12-07-coordinated/drain-head. Use realpath TMPDIR explicitly owned t2:staff (check group and correct it before gate), external duration/log files. Run actual bash _dev/tests/maintainer-verify.sh unpiped at latest merge; measure with canonical run-timed-command; only record-green-gate after exit0 in exact tested checkout with matching argv. Consume via advance with implementation hash and focused GREEN command. Hold full-gate.lock while descendants run; release after all finish. On failure isolate failed part before one permitted full retry.

Plan heavy with plan-heavy-verification --base-revision PRE --target-revision MERGE, field heavy_verification.selected_lanes. Execute selected lanes via run-heavy-verification --manifest _dev/tests/heavy-lanes.json with --lane per id from pinned checkout, browser /Applications/Google Chrome.app/Contents/MacOS/Google Chrome. No skipped lane treated as pass. Persist true execution revision and results. Then Lessons/Orientation, commit pointer, heavy evidence, fold timing and canonical finalization auto-manifest with release payloads (all mirrors), archive/close UR234. Release edits belong to canonical transaction. Run postfinal contracts.

CLI cutover: after merge old --active-ceiling is rejected. Any continuation used later must be: advance --continuous --run-member REQ-842 --run-member REQ-849 --run-member REQ-850 --run-member REQ-851. You do not execute queue loop; coordinator will.

No push, force removal or deletion of other worktrees. Clean only this merged builder branch/checkout after reviewer done. Keep current gate checkout for coordinator end-of-run cleanup. Write RUN/REQ-851-integration-report.md with release, exact firstpre/merge/final commit, review disposition, gates, archive path, cleanup and precise remaining dirt. Lesson satellite skills/do-work/tools/do-work-cli/lessons-do-work-cli.md if proposed lesson is warranted. Raw advance JSON from builder is evidence: preserve in scratch or declared run artifacts, avoid unattributed leftovers. Finish through canonical cleanup_complete.
