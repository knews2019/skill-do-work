---
id: REQ-917
title: 'Addendum: Narrate verified commits and repository answers'
status: completed
created_at: 2026-12-26T18:24:29Z
user_request: UR-257
addendum_to: REQ-874
domain: general
prime_files: [_dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
related: [REQ-915, REQ-916]
batch: standalone-narration-follow-ups
write_set: [skills/do-work-toolbox/actions/narrate.md]
claimed_at: 2026-12-26T18:39:12Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:39:14Z
  basis:
    - trivial short-circuit
dispatch_at: 2026-12-26T18:39:14Z
builder_handback_at: 2026-12-26T18:43:58Z
integration_at: 2026-12-26T18:43:59Z
review_at: 2026-12-26T18:46:28Z
commit: aeda7ea7f9e72a00b4ac817f2c37dc8f743203ff
heavy_verified_at: 2026-12-26T19:52:55Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:33Z
release_at: 2026-12-26T19:53:33Z
---
# Addendum: Narrate verified commits and repository answers
## What
Resolve a commit or repository question before the literal fallback. Inspect read-only Git evidence and summarize what it verifies. Preserve the explicit text: override.

## Prior Implementation
REQ-874 (Universal toolbox narration, b62e47c62) added the toolbox route and actions/narrate.md. The action prepares speech for the shared local renderer. Commit a15854b21 preserved explanatory context. This extends that work.

## Requirements
> ```
> 3. Read-only Git/repo narration sources (`skills/do-work-toolbox/actions/narrate.md` Step 1): explicitly list a Git commit or read-only repository question (such as "the last commit" or a commit hash) alongside files, request IDs, and literal text—inspect the read-only Git evidence first and narrate that verified summary without modifying Git or the working tree.
> ```

## Constraints
Keep the renderer and recording speed behavior unchanged. No prerequisite order.

## Context
**Evidence:** Step 1 at narrate.md:30–36 falls through to literal text after files, reports and request IDs. It can read a Git question aloud without answering it.

**Surface-cost:** N/A. Extend existing source selection.

No queued candidate in any UR shares this root cause.

## Red-Green Proof
**RED prompt/case:** Ask for the last commit, a specific commit hash, and “Which files changed in the last commit?” Then use text: the last commit.

**Why RED now:** Step 1 at narrate.md:30–36 falls through to literal text after files, reports and request IDs. It can read a Git question aloud without answering it.

**GREEN when:** Compare the summaries with Git history and the relevant diffs. The forced literal stays literal. Verify HEAD, index and working tree stay unchanged.

**Validation:** Inferred during capture

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens) covers read-only action side effects. Partial coverage prevents selecting individual entries.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F3, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/narrate.md` (modified)

**What was done:** Added one source rule to Step 1 of the narrate action: a Git commit or a read-only question about the repository is answered from Git history and diffs before it is spoken. The text: prefix still reads the words as they are.

## Decisions

- D-01: Treated the explicit `text:` prefix as higher priority than Git source selection, consistent with the existing override.

## Discovered Tasks

- `impact-negligible` The audit lock-in treats the illustrative changelog path in `_dev/primes/prime-releases.md` as a required tracked file, failing the contract run → report only.

## Qualification

Passed. The typed check is satisfied on `864aa69bb..aeda7ea7f`. One text file changed: Step 1 of the narrate action has one new source rule, and the `text:` rule names commits too.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).


**Result:** ✓ All passing

**Red-green validation:** four inputs followed through the instructions: ✗ "the last commit" was read out as three words → ✓ it becomes a spoken summary of that commit. `text: the last commit` is still read out as it stands. No recording was made.

**New tests added:** none, the change is text.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

NOT BLOCKING: three lists of narration sources (`do-work-toolbox/actions/help.md:28`, `README.md:116`, `docs/ai-report-guide.md:38`) do not name Git commits, incomplete but not wrong; the example block has no Git example; `git status` can refresh the index file, so `git --no-optional-locks status` would be the strict form.
All requirements met. The reviewer followed the action by hand for "the last commit", a hash and a question about changed files. HEAD, index and working tree were the same before and after. RISK: Low. ACCEPTANCE: Pass.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `864aa69bb3f464a8fe58ae5ad9a4355c81059a49`
- Target revision: `aeda7ea7f9e72a00b4ac817f2c37dc8f743203ff`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: skills/do-work-toolbox/actions/narrate.md matched subtree skills

## Heavy Verification Result

- **Target revision:** `aeda7ea7f9e72a00b4ac817f2c37dc8f743203ff`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:39:14Z to 2026-12-26T18:44:00Z: 4m 46s total, 4m 46s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 4m 45s | 1 |
| handback-merge | 1s | 1 |

Slowest stage: builder-work / builder worktree build, 4m 45s, outcome success.
