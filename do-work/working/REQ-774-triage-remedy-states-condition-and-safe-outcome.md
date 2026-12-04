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
dispatch_at: 2026-12-03T23:13:30Z
builder_handback_at: 2026-12-03T23:15:35Z
route: A
write_set:
- skills/do-work-toolbox/actions/validate-feedback.md
estimate:
  p50_active_minutes: 10
  confidence: high
  calculated_at: 2026-12-03T23:10:26Z
  basis:
    - Route A
    - 1-file write set
    - 3 acceptance criteria
integration_at: 2026-12-04T00:45:15Z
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

---

## Triage

**Route: A** - Simple

**Reasoning:** One prose file owns the rule, `skills/do-work-toolbox/actions/validate-feedback.md`. The change is a few small wording edits in it, with no code, no new tests and no new section. The REQ names its own check: one grep for `safe outcome`.

**Planning:** Not required

**Restatement sweep:** `grep -rniE "remedy|one-line fix"` over `skills/` and `_dev/primes/` finds one action that writes an adjudicated remedy, `skills/do-work-toolbox/actions/validate-feedback.md`. It writes it in five places: Step 5 Accept bullet, Step 6 Accept option, the Output Format line, the Verification Checklist, and the Step 7 capture payload (which carries the remedy unchanged). The `remedy` words in `actions/status.md`, `actions/forensics.md` and `actions/work-reference.md` are typed CLI fields, not triage output. Route A has no `## Scope` section (the classifier refuses one); the file list is in the builder brief.

## Open Questions

- [~] Are `skills/do-work-toolbox/actions/code-review.md` and the other finding generators homes of the same rule? → **D-01**: Pre-dispatch chose: no, leave them. Reasoning: they *produce* findings in table columns (`Recommendation`, `{specific fix}`); `validate-feedback.md` is the only action that *receives* a finding and adjudicates its remedy, and the three UR-199 failures all came from that triage. Changing four table cells in a generator adds words with no incident behind them (the REQ says change another home only if it writes remedies the same way). ESCALATE-tier? No: reversible, DECIDE & STATE.
- [~] Does the Step 6 Discuss option `remedy <one line>` need the same words? → **D-02**: Pre-dispatch chose: yes, point it at Step 5 (`<one line: condition and safe outcome>`). Reasoning: a Discuss item answered Accept becomes a REQ with a remedy written on that line, so leaving it out would be a second writer of remedies under the old rule (family `alternate-writer-contract-drift`, `_dev/primes/prime-action-files.md` Traps). Reversible, DECIDE & STATE.
- [~] Should the sibling-mode check also cover Already done / Push back verdicts? → **D-03**: Pre-dispatch chose: no, Accept only. Reasoning: the user's rule is about describing a remedy; only Accept (and Discuss answered Accept) carries one. Reversible, DECIDE & STATE.
- [~] Should the GREEN probe also run `_dev/tests/contract-regressions.sh`? → **D-04**: Pre-dispatch chose: no. Reasoning: it took 22 s on a loaded machine, too close to the 30 s probe limit, and a probe that fails only under load would stall the integrator for nothing. The probe is grep-only (under 1 s, eight checks); the builder runs `contract-regressions.sh` as a verification step and the integrator's gate runs it anyway. Reversible, DECIDE & STATE.

## Decisions

D-01 to D-04 are recorded under `## Open Questions` above. The builder hand-back records no decisions (from the builder hand-back).

- **D-05 (DECIDE & STATE, integrator)** — No `builder-work` timing event. The builder's span ended at the hand-back (`builder_handback_at` 2026-12-03T23:15:35Z); `record-timing-event` ends a span when it is called, so recording it at integration (00:45Z) would add about 90 minutes of queue wait. Value: honest timing. Risk: the builder's wall time shows only in the frontmatter stamps.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->

## Plan

**Planning not required** - Route A: Direct implementation

*Skipped by work action*

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Read `CLAUDE.md`, `skills/do-work/crew-members/{general,coding-guardrails,communication-style}.md`, `_dev/primes/prime-action-files.md`, `do-work/user-requests/UR-201/input.md`, the REQ-774 contract, and `skills/do-work-toolbox/actions/validate-feedback.md`. Planned 5 targeted edits in `validate-feedback.md` only, preserving one-line remedy length and D-01 through D-03 boundaries. Ran RED probe at base (8 FAIL). (from the builder hand-back)
- [x] **[APPLY]:** Applied the 5 prose edits to `skills/do-work-toolbox/actions/validate-feedback.md` in the assigned worktree, removing `[one-line fix]` rather than appending beside it. (from the builder hand-back)
- [x] **[UNIFY]:** Checked `git diff --stat` (1 file changed, 6 insertions(+), 3 deletions(-)), `git diff`, `git diff --check`, GREEN probe (8 PASS), `grep -n "safe outcome"` (4 matches), full reread of `validate-feedback.md`, and `_dev/tests/contract-regressions.sh` (exit 0). No unintended files or debug artifacts. Committed by exact path as `0e2a3b55`. (from the builder hand-back)

## Full Context

See `do-work/user-requests/UR-201/input.md` for complete verbatim input.

*Source: do-work capture-request (line 2 of the input)*

## Implementation Summary

**Files changed:**
- `skills/do-work-toolbox/actions/validate-feedback.md` (modified)

**What was done:** Five places in `validate-feedback.md` now ask for a remedy as its condition and safe outcome. Step 5's Accept bullet asks for "the condition it applies to and the safe outcome when that condition holds, never the mechanism". A new short Step 5 paragraph tells Accept to check other modes or configurations that share the condition and name them on the Remedy line, with one example marked `Illustrative:`. The Step 6 Discuss option's `remedy <one line>` now reads `<one line: condition and safe outcome>` (D-02). The Output Format replaces `[one-line fix]` with the condition, safe outcome and sharing modes. The Verification Checklist gains one item for the same rule.

Builder: Gemini 4 Neon (high), T3 delegate. One commit `0e2a3b55`, merged as `1f07df2e`.

## Discovered Tasks

none (from the builder hand-back)

## Qualification

**Gate records:** `advance --diff-range 78b76478..1f07df2e` → `qualify` satisfied, no findings (no debug artifacts; Route A has no declared `## Scope`). `git diff --stat 78b76478..1f07df2e`: the one write-set file, `skills/do-work-toolbox/actions/validate-feedback.md`, +6/-3; no `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged file):**
- Accept verdict and Output Format ask for the condition and the safe outcome: Step 5 Accept bullet (`validate-feedback.md:91`) and the `Remedy (if Accept)` line (`:138`). `grep -n "safe outcome"` finds both, plus the Step 6 option (`:105`) and the checklist item (`:198`).
- The same step asks for the check of other modes or configurations that may share the condition, "when there is reason to think" so, and names them on the Remedy line (`:95`). The Output Format line carries them (`:138`).
- Written as a condition, with the one example marked `Illustrative:` (`:95`).
- Constraints: the old Accept sentence is sharpened in place and `[one-line fix]` is replaced, not kept beside the new text. The remedy stays one line. Step 7's capture payload (`:115`) carries the remedy unchanged, so it inherits the rule. D-01 (generators untouched) and D-03 (Accept only) hold in the diff; D-02 is applied at `:105`.

**Scope:** declared write set = touched set (1 file).
