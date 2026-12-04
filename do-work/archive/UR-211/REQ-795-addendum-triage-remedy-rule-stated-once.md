---
id: REQ-795
title: '[impact-rule-change] Addendum: feedback-triage remedy rule stated once, without "never the mechanism"'
status: completed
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
integration_at: 2026-12-04T14:17:29Z
commit: c465da5d4676b3f1086a1e371db674eaf1094ee4
review_at: 2026-12-04T14:22:33Z
kb_status: pending
heavy_verified_at: 2026-12-04T14:22:33Z
heavy_verified_revision: c465da5d4676b3f1086a1e371db674eaf1094ee4
completed_at: 2026-12-04T14:22:53Z
release_at: 2026-12-04T14:22:53Z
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

- [x] **[PLAN]:** Apply the brief's five table rows (D-01..D-05) in one prose commit; nothing else. (from the builder hand-back)
- [x] **[APPLY]:** One Python replace pass, each old string asserted to occur exactly once, then committed by exact path. (from the builder hand-back)
- [x] **[UNIFY]:** `git diff --stat main...HEAD` showed one file, `skills/do-work-toolbox/actions/validate-feedback.md`, 3 insertions and 6 deletions. The diff was read line by line against D-01..D-05; Step 7 "plus the remedy", the Rules section and the REQ-773 cleanup tests are untouched. The deleted paragraph's only rule survives in the D-01 bullet. (from the builder hand-back)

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

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/validate-feedback.md` (modified)

**What was done:** The remedy rule is stated once, in the user's words, on the Step 5 Accept bullet: describe the condition and the safe outcome, and check and name another mode or configuration only when there is reason to think it shares the condition. "never the mechanism" is gone. The separate other-modes paragraph and its fixed-membership example are deleted, and so is the Verification Checklist item that restated the rule. The Step 6 Accept option now points back to Step 5, and the Output Format Remedy line keeps a short reminder. The file goes from 199 to 196 lines (3 insertions, 6 deletions). Builder commit 89b4abda, merged as c465da5d.

## Decisions (from the builder hand-back)

none (D-01..D-07 from pre-dispatch were applied as written; no open choice arose).

## Discovered Tasks

*(from the builder hand-back)*

none

## Qualification

**Gate records:** `advance --diff-range 89219b05..c465da5d` returned success: qualify satisfied (P-A-U ticked, no debug artifacts). Route A, so there is no declared Scope to compare.

**Requirement trace (diff 89219b05..c465da5d, 1 file, 3 insertions, 6 deletions):**
- R1 the rule is stated once: the Step 5 Accept bullet carries the user's sentence (condition, safe outcome, conditional check of another mode or configuration). Met.
- R2 "never the mechanism" is gone: `git grep -i "never the mechanism"` over `skills/` at the merge finds nothing. Met.
- R3 other copies removed or cut to a short reminder: the other-modes paragraph and the checklist item are deleted; the Step 6 option points back to Step 5; the Output Format Remedy line keeps a short reminder. Met.
- R4 nothing requires naming other modes without a reason: the only other-mode wording left is the conditional Step 5 clause and the Output Format's "found to share it". Met.
- Constraints: the file is shorter (199 to 196 lines); the REQ-773 cleanup tests are untouched (the range names only `skills/do-work-toolbox/actions/validate-feedback.md`); the version and changelog come at finalization.

**Scope comparison:** Route A, no Scope list. The brief's write set was `skills/do-work-toolbox/actions/validate-feedback.md` only, and the range touches only that file. CHANGELOG and VERSION untouched by the branch.

## Testing

**Tests run:** repository gate `bash _dev/tests/maintainer-verify.sh` at merge c465da5d in the detached run checkout (stage reuse off), exit 0, 171 s, first run, 1-minute load 3.55 at start. Slowest test file per Go module: do-work-cli report_second_opinion_test.go 21.97 s, queue-kanban strict_behavior_regression_test.go 23.63 s; none over the 30 s budget. The REQ probe `do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh` (13 grep checks) passed through `advance`, which recorded the green gate.
**Result:** pass.
**Red-green validation (tdd: false, prose REQ):** from the hand-back, the probe at base 7e583656 exited 1 with 11 FAIL lines (the two D-07 test-function checks passed by design); at the builder tip 89b4abda and at the merge it passes 13/13.
**New/updated tests:** none. The REQ-773 cleanup tests are untouched (D-07).
**Heavy verification plan:** range 89219b0589070f16ede304d9ab90e2b05fcf74bd..c465da5d4676b3f1086a1e371db674eaf1094ee4; one lane, staged-skills (`env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`; reason: validate-feedback.md matched subtree skills).

## Review

**Overall: 100%** | 2026-12-04T14:22:33Z

Reviewer: Gemini 4 Neon (high thought level) through a T3 delegate, Route A quick scan, read-only; full report in `do-work/runs/work-2026-12-04-134512/REQ-795-review.md`.

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A (prose only; 13/13 grep probe) |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Named checks:** (a) the rule is stated once, on the Step 5 Accept bullet, in the user's words; "never the mechanism" has no live hit under skills/, only CHANGELOG history; (b) the paragraph, example and checklist item are deleted, the Step 6 option points to Step 5 and the Output Format keeps a short conditional reminder, none contradicts the rule; (c) all remaining other-mode wording is conditional; (d) the file is shorter (199 to 196) and the entry-path sweep over skills/ finds no other action restating REQ-774's rule; (e) anti-bloat: no unrequested helper, option, file or test; (f) the REQ-773 cleanup tests are byte-identical across the range.

**Important findings:** None
**Minor findings:** None
**Rejected findings:** None
**Acceptance:** Pass. Deployment and live acceptance (a real triage of a finding with no shared mode) unassessed.
**Restatement sweep (UR-211):** the reviewer and the integrator each grepped the whole tree outside do-work/ and CHANGELOG files for "safe outcome", "never the mechanism", "other mode or configuration", "condition it applies to" and "each other mode", plus remedy mentions in _dev/primes/, toolbox docs and docs/. The only hits are validate-feedback.md lines 91 and 136, both correct. No stale restatement.
**Follow-ups created:** None
**Verdict:** Approve

## Heavy Verification Plan

Base 89219b0589070f16ede304d9ab90e2b05fcf74bd, target c465da5d4676b3f1086a1e371db674eaf1094ee4.
- staged-skills: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — skills/do-work-toolbox/actions/validate-feedback.md matched subtree skills

## Heavy Verification Result

Target c465da5d4676b3f1086a1e371db674eaf1094ee4, execution revision c465da5d4676b3f1086a1e371db674eaf1094ee4, no lane skipped.
- staged-skills: executed, exit 0, 37 s

## Lessons Learned

**What worked:** pre-dispatch fixed the exact replacement text for all five places (D-01..D-05), so the build was one mechanical pass and the probe could check exact lines.
**What didn't:** nothing; none beyond the hand-back, which proposed no lesson.
**Worth knowing:** a rule that was stated five times collapsed to one statement plus two short pointers with no meaning lost; the deleted paragraph's only rule already lived in the user's sentence.

## Orientation

`skills/do-work-toolbox/actions/validate-feedback.md` states the Accept remedy rule once, on the Step 5 Accept bullet; Step 6 and the Output Format point back to it.

## Timing

Observed 2026-12-04T13:54:53Z to 2026-12-04T14:22:09Z: 27m 16s total, 29m 17s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 20m 31s | 1 |
| verification-gate | 3m 54s | 2 |
| review | 3m 19s | 1 |
| planning | 1m 25s | 1 |
| handback-merge | 8s | 1 |

Slowest stage: builder-work / builder worktree build, 20m 31s, outcome success.
Slowest command: verification-gate / repository gate, 3m 12s, exit 0, .
