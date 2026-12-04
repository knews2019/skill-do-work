---
id: REQ-795
title: '[impact-rule-change] Addendum: feedback-triage remedy rule stated once, without "never the mechanism"'
status: claimed
created_at: 2026-12-04T13:49:22Z
user_request: UR-211
addendum_to: REQ-774
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-04T13:52:38Z
---
# Addendum: Feedback-Triage Remedy Rule Stated Once

## What

Simplify the remedy rule that REQ-774 added to `skills/do-work-toolbox/actions/validate-feedback.md`. This narrows and corrects REQ-774. The rule is stated once, in the user's words, without "never the mechanism", and the repeated copies go away.

## Prior Implementation

REQ-774 (triage remedies state their condition and safe outcome) shipped in 0.335.11, commits `1f07df2e`, `63092703`, `a53ad1c0` and `55ef5c60`. It edited only `validate-feedback.md`, and the rule now appears in five places:

- **Step 5 Accept verdict:** "State the remedy in one line: the condition it applies to and the safe outcome when that condition holds, never the mechanism that gets there."
- **A new Step 5 paragraph,** "**Accept also checks other modes and configurations.**", with an illustrative example about fixed membership.
- **The Step 6 Accept option:** `<one line: condition, safe outcome, and each other mode or configuration that shares the condition>`.
- **The Output Format line:** `Remedy (if Accept): [one line: the condition it applies to and the safe outcome; each other mode or configuration that shares the condition]`.
- **A Verification Checklist item** restating the same rule.

## Requirements

The user's rule, verbatim:

> ```
> State the remedy rule once: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it. Remove the restriction “never the mechanism” and unnecessary repetition, while keeping any short reminders needed in the output format.
> ```

- `validate-feedback.md` states the rule once: the condition the remedy applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check it and name it.
- "never the mechanism" is gone.
- Other places that restate the rule are removed or cut to a short reminder. The Output Format's `Remedy (if Accept)` line keeps a short reminder.
- Nothing requires naming other modes when there is no reason to think one shares the condition.

**Capturer's notes, not the user's words:**
- The Step 6 Accept option and the Verification Checklist item are the likely repeats. Whether each one is deleted or kept as a short reminder is the builder's call.
- The illustrative fixed-membership example may stay only if it still earns its place once the rule is a single statement.

## Constraints

- Delete before you add. The file should end up shorter than it is now.
- Do not change the REQ-773 cleanup tests (`TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` in `cleanup_git_test.go` and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` in `worktree_lifecycle_test.go`). The user asked to keep them, including the relative-paths subtest and the fallback subtest for older Git.
- This changes a shipped file, so it carries a version and a changelog entry.

## Red-Green Proof

**RED prompt/case:** Run `grep -n -i "never the mechanism\|each other mode" skills/do-work-toolbox/actions/validate-feedback.md`.

**Why RED now:** It matches the Accept verdict (line 91), the Step 6 option (line 105) and the Output Format line (line 138). The checklist item and the separate paragraph restate the same rule.

**GREEN when:** The grep finds nothing. The rule is stated once, and other mentions are at most a short reminder. The file has fewer lines than before.

**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — over the 2000-token budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes an action file's rule; family `condition-preserving-prose-extraction` is the closest.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-211/input.md` for complete verbatim input.

*Source: do-work capture-request (paragraph 1 of the input)*
