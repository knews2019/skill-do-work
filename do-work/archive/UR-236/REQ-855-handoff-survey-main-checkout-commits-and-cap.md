---
id: REQ-855
title: 'Addendum: handoff survey checks the main checkout''s own commits and caps each commit list'
status: completed
created_at: 2026-12-08T09:57:41Z
user_request: UR-236
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
addendum_to: REQ-849
related: [REQ-856, REQ-857]
batch: review-fixes-2026-12-08
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-08T09:59:25Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-08T09:59:05Z
dispatch_at: 2026-12-08T09:59:47Z
builder_handback_at: 2026-12-08T10:02:15Z
integration_at: 2026-12-08T10:02:24Z
review_at: 2026-12-08T10:05:54Z
commit: 76717fa5dfbd9a45edf010c1db522c0e37ffc2f9
heavy_verified_at: 2026-12-08T10:29:13Z
heavy_verified_revision: e6808492f41d1181f23b05fff4c6618cd346b860
completed_at: 2026-12-08T10:29:31Z
release_at: 2026-12-08T10:29:31Z
---
# Addendum: Handoff Survey Checks the Main Checkout's Own Commits and Caps Each Commit List

## What

Fix two bugs a code review found in the handoff survey (`handoff-state-survey`, the command `do-work handoff` runs). The survey must report the main checkout's own unmerged commits the same way it reports a linked worktree's, and it must cap each commit list so a long branch cannot flood the output.

## Prior Implementation

REQ-849 (rename the handoff action to session-handoff and survey every linked worktree's commits) was released as 0.341.1. Code commits: `988f838c` and the later fix `24cf8c8a`, which made the 15 recent commits come from the integration branch instead of the current checkout. The survey lives in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go`, tests in `handoff_test.go`, and the action in `skills/do-work/actions/session-handoff.md`. Read the current code, not this summary.

## Detailed Requirements

The user chose this fix from a code review on 2026-12-08 (option "Handoff survey bugs"):

> Survey the main checkout's own commits like the linked worktrees, and list at most 20 commits per worktree with the full count.

Review findings behind it, verified against the code:

- **B1, main checkout commits are invisible.** `handoff.go:66-70` runs `surveyLinkedWorktreeCommits` for linked worktrees only. `handoff.go:95-99` gives the main checkout a header and its status, but no commit check. Since `24cf8c8a`, the 15 recent commits come from the integration branch, so commits on a feature branch checked out in the main checkout appear nowhere. The version before REQ-849 listed them as recent commits.
- **B2, commit lists have no limit.** `surveyLinkedWorktreeCommits` (`handoff.go:152`, the `git log` at `:165`) lists every commit in the range. A reviewer fixture with a 60-commit orphan branch in a linked worktree printed 34 KB. Around 100 commits passes an agent's tool-output limit, and the main checkout's dirty files, which print last, are cut off.

### Capturer's notes, not the user's words

- The reviewer suggested the simpler shape for B1: survey the main checkout with the same per-worktree function as the linked ones, which deletes the special case at `handoff.go:95-99`. The builder chooses; the result must be one rule for every checkout.
- Linked worktrees still print before the 15 recent commits and the main checkout's dirty files (REQ-849's ordering requirement). Where the main checkout's commit findings print is the builder's choice, as long as nothing in that ordering requirement breaks.
- For B2, keep the full count exact (for example `git rev-list --count`) and say in the output how many were listed, so a reader knows the list is cut.
- Update `skills/do-work/actions/session-handoff.md` Step 2/3 only where its text no longer matches.

## Constraints

- No new command, file or flag. The change stays inside `handoff.go`, its tests and the action text.
- Do not scan outside `git worktree list` (unchanged from REQ-849).

## Red-Green Proof

**RED prompt/case:** Two fixtures in `handoff_test.go`. One: the main checkout is on `feature/x` with 2 commits not on `main`. Two: a linked worktree with 25 commits not on the integration branch.
**Why RED now:** The first prints no ahead count and no commit for the main checkout. The second lists all 25 commits.
**GREEN when:** The first reports the main checkout as 2 commits ahead and lists both. The second reports 25 ahead, lists 20, and says 20 of 25 are listed. The existing REQ-849 tests still pass.
**Validation:** Inferred during capture. A reproduction script from the review is at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/70a564d3-aa4a-40be-8192-53666202fc66/scratchpad/exp1.sh` (scratchpad, may be gone).

## Finding Provenance

Code review of REQ-849 on 2026-12-08, findings F1 and F2 (important). Full report at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/70a564d3-aa4a-40be-8192-53666202fc66/scratchpad/review-req-849.md` (scratchpad, may be gone). The finding text needed for the build is quoted above.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches git calls from a survey command and fixed-size output for an agent reader. It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.

## Decisions

- **D-01** (DECIDE & STATE): One function, `surveyWorktree`, now surveys every checkout: header, commits ahead, then status. The main-checkout special case is gone. The main checkout still prints last, so linked worktrees still come before the 15 recent commits and the main checkout's dirty files. `surveyLinkedWorktreeCommits` became `surveyWorktreeCommits`. Reasoning: one rule for every checkout, the simpler shape the review suggested.
- **D-02** (DECIDE & STATE): The exact count comes from the full `git log` that already ran; only the findings are cut to the newest 20. No separate `git rev-list --count` call. Reasoning: one git call and one error path; reading a handoff-sized range into memory is cheap. The ahead finding's next command still lists every commit.
- **D-03** (DECIDE & STATE): `listed=N` is added only when a checkout is ahead. A checkout at `ahead=0`, including a main checkout on the integration branch, keeps its old evidence. Reasoning: no new noise in the common case.

## Implementation Summary

**Files changed**

- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go` (modified). One per-checkout survey for the main checkout and every linked worktree; commit lists capped at the newest 20 with the exact `ahead=` count and `listed=` evidence.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go` (modified). Added `TestHandoffSurveyReportsMainCheckoutUnmergedCommits` and `TestHandoffSurveyCapsEachCommitListAndKeepsTheFullCount`.
- `skills/do-work/actions/session-handoff.md` (modified). Step 2 and one phrase of Step 3 now describe the per-checkout survey and the 20-commit cap.

**What was done**

The handoff survey now reports the main checkout's unmerged commits the same way as a linked worktree's, and lists at most 20 commits per checkout with the full count. Builder commits `552ac0a9` (RED) and `4ee0a040` (GREEN), merged in `76717fa5`.

## Qualification

The `qualify` gate passed at `1c754647..76717fa5`. The range touches exactly the three files the request names: `handoff.go`, `handoff_test.go` and `session-handoff.md`. The diff is substantive and traces to both findings.

- B1: `surveyWorktree` is now the one survey for every checkout, and the main checkout calls it at the end of `handleHandoffSurvey`. The special case that gave the main checkout only a header and status is gone, so a feature branch checked out in the main checkout reports `HANDOFF-WORKTREE-AHEAD` and its commits.
- B2: `handoffCommitListLimit = 20` cuts the commit findings to the newest 20 after the exact count is taken from the full `git log`; the ahead finding carries `listed=` and its next command lists every commit.
- Ordering from REQ-849 holds: linked worktrees, then the `worktree-agent-*` checks, then the 15 recent commits, then the main checkout last.
- `session-handoff.md` Step 2 and Step 3 describe the per-checkout survey and the cap. The three progress boxes are ticked from the builder's hand-back.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` in the main checkout at `76717fa5`. `advance REQ-855` ran `do-work/runs/work-2026-12-08-review-fixes/REQ-855-probe.sh` (`go test -run TestHandoffSurvey ./internal/corehelpers/`) against the merge.

**Result:** The full gate exited 0 in 128s (448 board Go tests and 1,174 CLI Go tests). The focused probe passed. `advance` returned satisfied probe and green-gate records.

**Red-green validation:**

- `TestHandoffSurveyReportsMainCheckoutUnmergedCommits` (RED case 1, main checkout on `feature/x` with 2 commits not on `main`) failed at `552ac0a9` with `main checkout ahead evidence=[], want ahead=2` and no commits. It passed at `4ee0a040`.
- `TestHandoffSurveyCapsEachCommitListAndKeepsTheFullCount` (RED case 2, linked worktree 25 commits ahead) failed at `552ac0a9` with all 25 commits listed and no `listed=20`. It passed at `4ee0a040`.
- The six REQ-849 survey tests still pass.

**New tests added:** the two tests above, in `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff_test.go`.

**Heavy verification plan:**

- Range: `1c754647..76717fa5`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched subtree skills/do-work/tools/do-work-cli).

*Verified by work action*

## Heavy Verification Plan

- Base: `1c7546471a047467a4628d436c65cd8c7f1ce616`
- Target: `76717fa5dfbd9a45edf010c1db522c0e37ffc2f9`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched subtree skills).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched subtree skills/do-work/tools/do-work-cli).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched subtree skills/do-work/tools/do-work-cli).

## Heavy Verification Result

- Target revision: `76717fa5dfbd9a45edf010c1db522c0e37ffc2f9`
- Execution revision: `e6808492f41d1181f23b05fff4c6618cd346b860` (one drain at the integration tip for all three UR-236 requests, from a detached checkout)
- `do-work-cli-integrations`: green, exit 0, 80s, executed
- `staged-skills`: green, exit 0, 35s, executed (rerun after a fresh-checkout duration-log header fix)
- `updater`: green, exit 0, 69s, executed (rerun after the same fix)
- `installer`: green, exit 0, 34s, executed (rerun after the same fix)

## Timing

Observed 2026-12-08T09:59:47Z to 2026-12-08T10:02:15Z: 2m 28s total, 2m 28s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 2m 28s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 28s, outcome success.
