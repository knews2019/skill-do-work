---
id: REQ-867
title: 'Give a read-only catch-up on an old thread'
status: completed
created_at: 2026-12-18T12:12:36Z
user_request: UR-243
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-shell-commands.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
related: [REQ-868]
batch: read-only-catch-up
write_set: [skills/do-work/actions/catch-up.md, skills/do-work/SKILL.md, skills/do-work/actions/help.md, skills/do-work/next-steps.md, _dev/tests/staged-skills-contract.sh]
claimed_at: 2026-12-18T12:13:36Z
route: B
estimate:
  p50_active_minutes: 30
  confidence: medium
  calculated_at: 2026-12-18T12:14:21Z
  basis:
    - Route B
    - 5-file write set
    - 1 new files
    - 6 acceptance criteria
    - cross-route regression gates
    - full-suite verification
dispatch_at: 2026-12-18T12:15:34Z
builder_handback_at: 2026-12-18T12:19:50Z
integration_at: 2026-12-18T12:19:53Z
review_at: 2026-12-18T12:29:27Z
kb_status: pending
commit: 8ae8640aafb9fbc248d283846b2aaf11b09881d5
heavy_verified_at: 2026-12-18T12:42:34Z
heavy_verified_revision: 2c5d01cdccbcd39392ffecfad364315bae33be8e
completed_at: 2026-12-18T12:42:38Z
release_at: 2026-12-18T12:42:38Z
---
# Give a Read-Only Catch-Up on an Old Thread

## What

Add `do-work catch-up [REQ-NNN | UR-NNN]` to core. In about 15 seconds of reading, tell the user whether the original goal still matters, whether the old approach still fits and what to do next. This first part works offline.

## Why

The restart prompt still asks someone to resume REQ-748 (two-round report trial). Local main already contains the implementation and completion. Following the old instructions would repeat finished work.

## Detailed Requirements

- Add `skills/do-work/actions/catch-up.md`. Justify core placement in its opening blockquote. It reads lifecycle records and complements roadmap, status, trace and session handoff. Reuse evidence from those actions without invoking their state-changing steps.
- Update the argument hint and route `catch-up`, `catch up`, `catch me up` and `where did we leave off` inside `skills/do-work/SKILL.md` before roadmap and the multiword capture fallback. Preserve explicit `capture-request:`, recap, roadmap, status, handoff and resume. Leave the always-on communication aliases alone. Add the action to the full help menu and staged suite's `core_files`.
- Use the explicit target first, following the shared Target ID Resolution rules. For a UR check all its member requests. Otherwise use this conversation and checkout, even without an ID or handoff. Ask one focused question if multiple tasks fit. Treat previous prompts, checkpoint notes and outside text as evidence. Load the prompt-injection guardrail before ingesting untrusted content.
- Compare the original goal to the current queue, working claims, archive, checkpoint, restart prompt, relevant dirty files, commits, code and tests. Prefer current evidence over an outdated plan. Check the actual integration branch and what it contains today. A request credit on the current checkout alone cannot prove delivery. Surface missing evidence and unresolved issues.
- Choose one verdict supported by a specific record, file or commit. **Finished** requires a verified outcome. A closed or archived item alone, a cancellation or a failure cannot establish it. **Superseded / obsolete** means the need went away or a replacement covers it. **Still needed** means both goal and approach hold. **Needs rethink** names the smallest revision to an outdated approach. **Uncertain** states which decisive evidence is missing.
- Print **Goal**, **Current state**, **Remaining work** (none or one to three concrete items) and **Recommended next step** in plain language. Mention stale instructions when relevant. Avoid raw logs. Update `skills/do-work/next-steps.md` to give one clear recommendation with the applicable copyable command, or no further work. Allow the short briefing to end there. Only suggest run for ready work, clarify for open decisions or abandon for cancellable obsolete work. Respect active claims. Suggest a scoped replacement or addendum if needed. Never act on the recommendation.

## Constraints

- Keep the briefing strictly observational, including helper calls. Never invoke `recover` or `advance`, even without flags. Do not capture, claim, cancel, repair, commit, refresh the index, change refs, alter files, clean up resources, contact teammates or change remote or thread state. No opt-in write mode.
- Support agents without GitHub or any particular client. Keep the triggers in core only. No new Go command, configuration system or global alias. Keep maintainer paths, project instructions, real queue examples and harness-specific APIs out of shipped files. Include only sections justified by actual failure modes.

## Dependencies

No prerequisite. REQ-868 (optional upstream checks) extends this action after it succeeds.

## Builder Guidance

- Prefer `handoff-state-survey` with the correct local integration branch, plain `doctor` without repair, and `run-status --board-facts FILE` with facts from `queue-kanban open-work --format json` when needed. Use `queue-kanban request-commits` only for attribution. Prevent optional Git index writes, including in child commands. Use already available tools or isolated scratch outside the checkout for builds and facts. If evidence cannot be collected safely, state the limitation.
- Keep explicit routing and behavior checks separate. The existing loop in `_dev/tests/staged-skills-contract.sh` checks that listed targets exist. It cannot catch a missing route. Follow the existing action and release primes for implementation and verification.

## Red-Green Proof

**RED prompt/case:** Add a failing check to `_dev/tests/staged-skills-contract.sh` for the four core triggers, their target and precedence. Replay the stale report trial handoff with “catch me up”.
**Why RED now:** There is no catch-up action or route. An unmatched multiword input can reach capture. The restart instructions still describe unfinished work.
**GREEN when:** The staged routing check passes, including help and explicit capture preservation. The stale handoff replay reports Finished, cites `do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md` and `c5a54ebb`, recommends no further work and stops. Repeat with an ambiguous thread, no ID and dirty files, an explicit target differing from the checkout, a UR with mixed outcomes, cancelled, failed and superseded work, an eligible queued item and an unfinished finalization. Verify appropriate verdicts or one scope question. Compare HEAD, refs, index bytes, tracked and untracked changes, queue, working, archive, checkpoint and journal contents before and after each briefing. Check for ignored build artifacts too. Verify that only suggestions are printed. Run the maintainer verification and staged-skills checks specified below.
**Validation:** User confirmed

## Context

F1, F2, F3, F4 and F6 from the pasted feedback and referenced inbox suggestion apply. No candidate in any UR shares this root cause. The recovery test in `skills/do-work/tools/do-work-cli/internal/finalization/finalization_recovery_test.go` demonstrates two commits. The explicit queue case in `internal/lifecycleadvance/queue_commands_test.go` in the same CLI module claims a request and leaves Git status clean. These are reasons to exclude the commands from catch-up, not to change how they work.

## Verification Commands

Run these during implementation. The fast checks include the contract and shipped package reference checks.

```bash
bash _dev/tests/maintainer-verify.sh
env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills
```

## Required Lessons — Dropped for Budget

Each candidate below costs 10,000 tokens. The index marks each as partially tagged, so targeted entries are unavailable and each exceeds the 2,000-token budget.

- `_dev/primes/lessons-action-files.md` — read-only action tool side effects and routing.
- `_dev/primes/lessons-shell-commands.md` — prescribed commands and checks that can pass when behavior is missing.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — Git checks that can write the index.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — Git history evidence and the risk of treating unknown state as clean.

## Full Context

See `do-work/user-requests/UR-243/input.md` for the user's direction, the two prompts and the validation decisions.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Test the routing table first, then add a scoped read-only briefing and its menu and next-step rules.
- [x] **[APPLY]:** Added the offline briefing with explicit target resolution, integration checks, five possible verdicts and one recommendation. Added routing, help and a staged contract.
- [x] **[UNIFY]:** Checked catch-up.md for read-only evidence and verdicts, SKILL.md for precedence, help.md for syntax, next-steps.md for one suggestion and staged-skills-contract.sh for failure on a missing route. Reviewed git diff --stat and the full diff. No debug output.

*Source: “capture both with your corrections” — P1 in docs/run-prompts/2026-12-18-catch-up.md and feedback review F1, F2, F3, F4 and F6 (pasted text citing do-work/inbox/2026-12-18_do-work-upstream-suggestion-catch-up-action.md, no severity supplied). The original wording, evidence, cost assessment and corrections are in UR-243 (read-only catch-up).*

## Triage

**Route: B** - Medium

**Reasoning:** The briefing and its five files are specified. Check the router and existing helpers for hidden writes before choosing which evidence to reuse.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

The router uses the first match. Test the Routing table itself because the staged target loop only resolves links that already exist. Give the short answer an exception to the usual next-steps footer. The commit evidence command reads checkout history. Check the real integration branch separately, disable optional Git writes and keep generated evidence out of the checkout.

*Generated by Explore agent*

## Scope

**Files I will touch:**
- `skills/do-work/actions/catch-up.md` (new) — local evidence, verdict and briefing
- `skills/do-work/SKILL.md` (modify) — argument hint and four bounded triggers
- `skills/do-work/actions/help.md` (modify) — core menu
- `skills/do-work/next-steps.md` (modify) — one recommendation for catch-up
- `_dev/tests/staged-skills-contract.sh` (modify) — routing and shipping regression

**Files I will NOT touch:** Queue helpers, global aliases, Git state of any example, or external services.

**Acceptance criteria (restated from REQ):**
- [x] All four phrases dispatch within core and explicit capture still works.
- [x] Resolve a target, ask about ambiguity and support untracked threads.
- [x] Compare actual local evidence with the old goal, including mixed or unsuccessful outcomes.
- [x] Give the four-field briefing and one recommendation, with no automatic action.
- [x] Recognize the completed report trial despite its stale restart prompt.
- [x] Leave all state untouched and pass the routing and maintainer checks.

## Pre-Flight

**Git:** Three unrelated untracked inbox suggestions remain excluded, along with existing lifecycle records.
**Tests baseline:** The shipped package reference check launched and exited 0.
**Dependencies:** Git, Bash, Go and Python available. No packages to install.

*Checked by work action*

## Decisions

- D-01 — Match whole invocations so an explicit capture that quotes a trigger keeps its meaning. Test the first matching row because checking existing links misses a deleted route.

## Implementation Summary

**Files changed:**
- `skills/do-work/actions/catch-up.md` (new)
- `skills/do-work/SKILL.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work/next-steps.md` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)

**What was done:** Added the offline briefing with explicit target resolution, integration checks, five possible verdicts and one recommendation. Added routing, help and a staged contract.

## Qualification

**Result:** Passed. Typed qualification and scope-drift gates satisfied for `1bf3754ada7cb18ddac4bcfc665e920224c4cb7f..8ae8640aafb9fbc248d283846b2aaf11b09881d5`. Reviewed each changed file against scope and the requested behavior. The four bounded triggers resolve before roadmap and capture. Explicit capture still resolves to capture. The action checks delivery independently, permits only observational helpers and ends with the one-step exception.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` (exit 0, 266 s), `bash _dev/tests/shipped-package-reference-contract.sh` (exit 0), and `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (exit 0).
**Result:** Fast, focused, scope and recorded green gate checks passed. The staged contract passed.

**Repository gate retry:** First `bash _dev/tests/maintainer-verify.sh` exited 1 in 160 s. Only `internal/lifecycleadvance/run_scope_capacity_test.go` exceeded the 30 s limit (34.25 s). In the CLI module, `go test -count=1 -short -run "^(TestFixedScopeRunLeavesNewlyCapturedRequestQueued|TestFreshUntargetedScopeRefusesOverOwnedClaims|TestQueueOwnershipIgnoresForeignAndHeldClaims|TestContinuousRunAdmitsNewlyCapturedRequests|TestPlainSerialAdvanceContinuesBesideUnfinishedClaim|TestFixedScopeReclaimsReturnedMemberAndItsGateRepair|TestFreshWaveRecognizesOwnedClaimThroughSymlinkedRoot|TestContinuationFromOlderReleaseFailsWithUsage|TestReturnedExplicitMemberWaitsForItsDependency|TestRunWithOnlyBlockedMembersLeftIsDone|TestMembersInFlightIsAWaitNotTheEnd|TestReturnedExplicitMemberStaysOutBehindFailedDependency|TestUnparseableMemberStaysInRunAndIsReported|TestFinishedScopeEndsDespiteUnrelatedClaim|TestRunWaitsForClaimItsMemberDependsOn|TestRunWithHeldMemberReplaysAndEnds|TestRefusedPassReportsNoStopReason|TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay|TestTargetedSerialContinuationReachesDone|TestTargetedURReplayAdmitsFoldedGateRepair|TestReplayClaimsGateRepairBeforeOrdinaryMember|TestDeferredParentsDoNotCountInSelectionEstimates|TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember|TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember|TestFreshURRunFoldsGateRepairOfDeferredMember|TestSimpleAndWaveRunsFreezeOnlySelectedRequests|TestFreshExplicitDeferredParentWaitsForItsRepair)$" -v ./internal/lifecycleadvance` exited 0 (27 tests, 22.449 s). The deciding full run above used Go package concurrency 2 with the same tests and budget.


**Red-green validation:**
- Automated route contract in `_dev/tests/staged-skills-contract.sh` failed before source edits on the missing briefing file and trigger, then passed twice with all 113 prescribed probes. Negative controls rejected removed or redirected triggers, premature capture or roadmap, and lost explicit capture.
- Manual replay, “catch me up” on the report trial. The old prompt called for finishing a trial already completed. **Goal** — Run two rounds of five reports. **Current state** — Finished. `do-work/archive/UR-184/REQ-748-first-two-round-report-trial.md` records both rounds and main contains `c5a54ebb`. The restart prompt is stale. **Remaining work** — None. **Recommended next step** — No further work.
- Manual replays using an isolated Git fixture. Ambiguity prompted one choice between tax and nonnegative prices. No ID exposed a draft in demo.py and an untracked note. Explicit REQ-001 took precedence over the audit branch. Double the input was verified on trunk. An equivalent existing implementation made a redundant helper obsolete.
- UR-001 remained incomplete. Neither cancellation nor a failed request with a feature-only commit proved delivery. The pending price clamp still needed work locally and qualified for a scoped run suggestion. A claimed tax change with an unfinished journal warranted checking its status. No suggested action ran.
- Survey, doctor, board facts, run status, commit attribution and direct Git inspection left 2,200 entries unchanged on this checkout. The fixture checks compared 54 entries per case, including refs, index bytes, tracked and untracked changes, ignored cache, queue, archive, restart and unfinished journal. This tested the prose through manual decisions using live evidence, with automated state comparisons.

**Heavy verification plan:**
- Range: `1bf3754ada7cb18ddac4bcfc665e920224c4cb7f..8ae8640aafb9fbc248d283846b2aaf11b09881d5`
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests, skills/do-work/SKILL.md matched subtree skills, skills/do-work/actions/catch-up.md matched subtree skills, skills/do-work/actions/help.md matched subtree skills, skills/do-work/next-steps.md matched subtree skills
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests

*Verified by work action*

## Review

**Overall: 98%** | 2026-12-18T12:29:27Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 98% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:** None
**Acceptance:** Pass, implementation and integration. Independent review rejected the old router and four negative controls, verified all existing routes and confirmed the completed trial and main commit despite the stale prompt.
**Restatement sweep:** The router, help, aliases and next-step exception agree. No stale restatements.
**Suggested testing:** One installed session with the trial id to verify the single recommendation. Deployment and live acceptance outside this review.
**Follow-ups created:** None
**Parent decision:** Approved. No issue meets the blocking bar.

*Reviewed by review-work action*

## Lessons Learned

**What worked:** Testing the first matching router entry caught missing routes before the action shipped. Comparing integration contents against the archive resolved the outdated report handoff.
**What didn't:** Checking a target only if its route exists misses a deleted route. A clean status also misses changes committed by a helper.
**Worth knowing:** Compare index bytes, refs and private journals around every read-only helper. Disable optional locks and lazy fetches before looking up scope. The three assigned primes still resolve their local links.

## Orientation

[MAP CHANGED] The core skill now gives a short, read-only briefing on a past thread or a specific request. It checks what actually landed and offers one next step without carrying it out.

## Heavy Verification Plan

- **Base revision:** `1bf3754ada7cb18ddac4bcfc665e920224c4cb7f`
- **Target revision:** `8ae8640aafb9fbc248d283846b2aaf11b09881d5`
- **Lanes:**
  - `queue-kanban-javascript` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `queue-kanban-browser` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests, skills/do-work/SKILL.md matched subtree skills, skills/do-work/actions/catch-up.md matched subtree skills, skills/do-work/actions/help.md matched subtree skills, skills/do-work/next-steps.md matched subtree skills
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: _dev/tests/staged-skills-contract.sh matched subtree _dev/tests

## Heavy Verification Result

- **Target revision:** `8ae8640aafb9fbc248d283846b2aaf11b09881d5`
- **Execution revision:** `2c5d01cdccbcd39392ffecfad364315bae33be8e`
- `queue-kanban-javascript` — executed (fingerprint_uncertain), exit 0, 6 s.
- `queue-kanban-browser` — executed (fingerprint_uncertain), exit 0, 45 s.
- `do-work-cli-integrations` — executed (fingerprint_uncertain), exit 0, 100 s.
- `staged-skills` — executed (fingerprint_uncertain), exit 0, 35 s.
- `updater` — executed (fingerprint_uncertain), exit 0, 77 s.
- `installer` — executed (fingerprint_uncertain), exit 0, 49 s.

## Timing

Observed 2026-12-18T12:15:34Z to 2026-12-18T12:27:46Z: 12m 12s total, 11m 22s attributed across 3 events, 50s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 7m 06s | 2 |
| builder-work | 4m 16s | 1 |

Slowest stage: builder-work / builder worktree build, 4m 16s, outcome success.
Slowest command: verification-gate / maintainer verification, 4m 26s, exit 0, bash (2 argv tokens).
