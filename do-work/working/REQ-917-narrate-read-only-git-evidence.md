---
id: REQ-917
title: 'Addendum: Narrate verified commits and repository answers'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F3, pasted text, validate-feedback verdict Accept, severity unspecified. do-work capture-request: Capture all three accepted findings F1–F3 from the preceding validate-feedback report.*
