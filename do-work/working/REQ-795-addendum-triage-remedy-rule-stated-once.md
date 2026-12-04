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
route: A
claimed_at: 2026-12-04T13:52:38Z
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-04T13:54:41Z
  basis:
    - Route A
    - 1-file write set
    - 4 acceptance criteria
dispatch_at: 2026-12-04T13:56:46Z
builder_handback_at: 2026-12-04T14:17:15Z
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

Claim-time consult (2026-12-04, pre-dispatch): the index row is unchanged (9155 tokens, `slugged: partial`), so the drop stands and `required_lessons` stays absent. The pre-dispatch agent read the two `condition-preserving-prose-extraction` bullets by hand (REQ-509, REQ-653) and carried their point into the builder brief: search for every copy of a rule before compressing, and compare each shortened line with its original for a dropped condition.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-211/input.md` for complete verbatim input.

*Source: do-work capture-request (paragraph 1 of the input)*

---

## Triage

**Route: A** - Simple

**Reasoning:** One prose file owns the rule, `skills/do-work-toolbox/actions/validate-feedback.md`, and the change only deletes or shortens five existing lines in it. No code, no test and no new section; the parent REQ-774 took the same route for the same file.

**Planning:** Not required

**Restatement sweep:** `grep -rn "safe outcome|never the mechanism|other mode or configuration"` over the repository outside `do-work/` and `CHANGELOG.md` finds only `validate-feedback.md`, at lines 91, 95, 105, 138 and 198 (main `7e583656`). No test, prime or doc pins the wording (`grep` over `*.go`, `*.sh` and `*.tsv` finds no copy). Step 7's "plus the remedy" carries the remedy without restating the rule, so it stays.

## Decisions

The REQ has no Open Questions. The builder's choices the capturer left open are fixed here, so the GREEN probe can check exact text.

- **D-01 (DECIDE & STATE, pre-dispatch)** — The single statement is the Step 5 Accept bullet, in the user's words: `- **Accept** — valid finding worth implementing. State the remedy in one line: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it.` Value: the rule reads exactly as the user wrote it, in the one place a verdict is defined. Risk: none; it is prose and reversible.
- **D-02 (DECIDE & STATE, pre-dispatch)** — Delete the whole "**Accept also checks other modes and configurations.**" paragraph (line 95 and its blank line), including the fixed-membership example. Reasoning: D-01 now carries the check, and the example explains a case the rule already states plainly. Value: about 2 lines shorter and no second statement. Risk: a reader loses one concrete case; restoring it is one line.
- **D-03 (DECIDE & STATE, pre-dispatch)** — The Step 6 Accept option becomes a short pointer: `- **Accept: capture as a REQ with remedy <one line, as Step 5 states it>**` with its Value and Risk text unchanged. Reasoning: a Discuss item answered Accept still writes its remedy under the same rule (REQ-774 D-02), and a pointer keeps that without a copy. Value: no restatement. Risk: none.
- **D-04 (DECIDE & STATE, pre-dispatch)** — The Output Format line keeps a short reminder, as the user asked: `- **Remedy (if Accept):** [one line: condition and safe outcome, plus any other mode or configuration found to share it]`. "found to" keeps the other-modes part conditional. Value: the report writer sees the shape where it writes. Risk: none.
- **D-05 (DECIDE & STATE, pre-dispatch)** — Delete the Verification Checklist item `Every Accept remedy is one line that states its condition ...` (line 198). Reasoning: it restates D-01 and the Output Format reminder; the other checklist items check structure, not wording. Value: one fewer copy, and the file gets shorter. Risk: a checklist-only reader no longer re-checks the remedy shape; the Output Format line still shows it.
- **D-06 (DECIDE & STATE, pre-dispatch)** — The GREEN probe is grep-only (under 1 s) and does not run `_dev/tests/contract-regressions.sh` (REQ-774 D-04: too close to the 30 s probe limit under load). The builder runs it as a verification step. Value: a probe that fails only on a real miss. Risk: none; the integrator's gate runs the contract suite anyway.
- **D-07 (DECIDE & STATE, pre-dispatch)** — The REQ-773 cleanup tests named in Constraints stay byte-identical; the builder's write set is `validate-feedback.md` only. The builder's hand-back shows `git diff --stat` naming only that file. The probe does not diff the two test files against a base, because the sibling REQ-794 may change other parts of `internal/cleanup/` and merge first; it only checks that both test functions still exist.

<!-- D-XX counter: last used D-07. Next decision: D-08. -->

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*
