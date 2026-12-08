---
id: REQ-855
title: 'Addendum: handoff survey checks the main checkout''s own commits and caps each commit list'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.
