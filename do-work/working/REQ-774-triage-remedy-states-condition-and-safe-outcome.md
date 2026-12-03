---
id: REQ-774
title: '[impact-rule-change] Triage remedies state the condition they apply to and the safe outcome'
status: claimed
created_at: 2026-12-03T21:47:58Z
user_request: UR-201
related: [REQ-773]
domain: general
prime_files: [_dev/primes/prime-action-files.md]
impact: impact-rule-change
effort_estimate: effort-mechanical
tdd: false
maintenance: false
claimed_at: 2026-12-03T23:08:47Z
---
# Triage Remedies State Their Condition and Safe Outcome

## What

When `do-work-toolbox validate-feedback` accepts a finding, its remedy states the condition the fix applies to and the safe outcome. It does not prescribe a mechanism. The triage also checks other modes or configurations when there is reason to think they share that condition.

## Why

The retrospective of UR-199 (seven accepted findings from an external review of cleanup and queue-mode `advance`, 2026-12-03) traced three follow-up bugs to how its remedies were written:

- REQ-769's F1 remedy prescribed a mechanism: compare a flagged file with the index. The builder used `git hash-object`, which brought three new failures. UR-200 replaced it with the conservative rule: a present flagged file is dirt.
- REQ-770 named "a targeted run" where the condition was "membership is fixed". `--simple` and `--wave` runs share that condition and were missed.
- REQ-770 scoped F5 to the mode the reviewer tried (a replay). A fresh `UR-` run shares the condition and was missed.

## Requirements

Verbatim rule from the user:

> ```
> When describing a remedy, state the condition it applies to and the safe outcome. Check other relevant modes or configurations when there is reason to think they share that condition.
> ```

- The **Accept** verdict in `skills/do-work-toolbox/actions/validate-feedback.md` Step 5 ("State the remedy in one line") and the `Remedy (if Accept)` line of its Output Format ask for the condition and the safe outcome.
- The same step asks the triage to check other modes or configurations that may share the condition, when there is reason to think so. It names the ones that do in the finding.
- The rule is written as a condition. Any examples are marked illustrative.

## Constraints

- Delete before you add. If an existing sentence already says part of this, sharpen it instead of adding one beside it.
- Keep the one-line remedy: condition plus safe outcome still fits one line.
- Other homes, for example `skills/do-work-toolbox/actions/code-review.md` or capture's requirement wording, are the builder's call. Change one only if it writes remedies the same way.
- This changes shipped files, so it carries a version and a changelog entry.

## Red-Green Proof

**RED prompt/case:** Read `skills/do-work-toolbox/actions/validate-feedback.md` Step 5 and the Output Format.

**Why RED now:** The Accept verdict says only "State the remedy in one line", and the Output Format says `[one-line fix]`. Neither asks for the condition, the safe outcome, or a check of modes that share the condition.

**GREEN when:** The Accept verdict and the Output Format remedy line in `validate-feedback.md` ask for the condition and the safe outcome. Step 5 asks for the check of modes or configurations that may share the condition. `grep -n "safe outcome" skills/do-work-toolbox/actions/validate-feedback.md` finds both places.

**Validation:** Inferred during capture.

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 8851 tokens, over the budget, and the satellite is `slugged: partial`, so no targeted entry is legal. It matches because the request changes an action file's rule; family `condition-preserving-prose-extraction` is the closest.

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-201/input.md` for complete verbatim input.

*Source: do-work capture-request (line 2 of the input)*
