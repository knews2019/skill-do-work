# Review: REQ-774 (triage remedies state their condition and safe outcome)

**Approve** — the five edits in `validate-feedback.md` read as one rule, match the user's verbatim rule, and no other shipped file restates the old remedy format.

Mode: orchestrated, Route A quick scan. Range: `git diff 78b76478..1f07df2e`, one file, `skills/do-work-toolbox/actions/validate-feedback.md` (+6/-3).

## What was checked

1. **One rule across five places.** Line 91 (Step 5 Accept), line 95 (new sibling-mode paragraph), line 105 (Step 6 Accept option), line 138 (Output Format `Remedy (if Accept)`), line 198 (Verification Checklist). All five use `condition` and `safe outcome` with no drift to `result`, `precondition` or `fix`. `mechanism` appears once, at line 91, as the thing a remedy must not prescribe. The example at line 95 is marked `Illustrative:`. The rule is keyed on a condition ("when there is reason to think"), as the REQ and the user's verbatim rule ask. Two small wording gaps remain, see F1 and F2.
2. **One line still fits.** Line 91 is 193 characters, line 138 is 146 characters, and the template still asks for one line. Step 7 (line 115) carries "the remedy" without restating its shape, so it inherits the new format and does not disagree.
3. **Restatement sweep.** `grep -rniE "one-line fix|remedy in one line|Remedy \(if Accept\)|remedy <one line|one-line remedy|remedy line"` over `skills/**/*.md` (CHANGELOG excluded) finds the remedy format only inside `validate-feedback.md`. Other hits are unrelated: `status.md:67` and `work-reference.md:422` are typed CLI remedy lines, `capture.md:105` uses "one-line fix" as a size example, and `lessons-do-work-cli.md:127` is a refusal-gap lesson. `help.md:8` describes the verb only. `capture.md:119` and `capture-reference.md:42,55` name the handover authority, not the remedy shape. `maintainability-audit-reference.md:96` says "remedy in its own field", a generator rule that D-01 (leave finding generators alone) covers, and it does not disagree. No stale restatement.
4. **Anti-bloat.** No new helper, option, file, section or test. Two additions: the line 95 paragraph, which the REQ names ("The same step asks the triage to check other modes"), and the line 198 checklist item, which the REQ does not name. The checklist item follows the action template, which pairs each rule with a checklist line, so it is not counted as bloat. The old `[one-line fix]` was replaced, not kept beside the new text.
5. **Acceptance.** `bash do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` gives 8 PASS, exit 0 (run 2026-12-04T00:46Z on merged `main`).
6. **Release.** The REQ says this change carries a version and a changelog entry. Neither is in the range, which is expected: finalization writes them. This is not a finding.

## Findings

- **F1 (Minor)** `skills/do-work-toolbox/actions/validate-feedback.md:95`: the bold lead "Accept also checks the **sibling modes**" adds a second name for the thing every other edited line calls "other mode or configuration" (lines 95 body, 138, 198). One word for one thing. A reader may take "sibling modes" for a separate concept. Suggested disposition: change the lead to "**Accept also checks other modes or configurations.**" — impact-negligible → report only
- **F2 (Minor)** `skills/do-work-toolbox/actions/validate-feedback.md:105`: the Step 6 option says `<one line: condition and safe outcome>` but lines 138 and 198 also require each other mode or configuration that shares the condition. A Discuss item has no `Remedy (if Accept)` line, so this option is where its remedy is written, and it does not ask for the sibling-mode check. D-02 deliberately chose this shorter wording, so this is a gap in D-02, not builder drift. Suggested disposition: change it to `<one line: condition, safe outcome, and modes that share it>`, or accept D-02 as is — impact-rule-change → report only
- **F3 (Nit)** `skills/do-work-toolbox/actions/validate-feedback.md:95`: the illustrative example uses do-work's own vocabulary ("replayed run", "membership is fixed"). A consumer who triages feedback on their own project will not know these terms. Suggested disposition: optional, use a generic example (for example "a crash found with one config file also happens with every config that omits the same key") — impact-negligible → report only

## Review

**Overall: 97%** | 2026-12-04T00:46:39Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 92% |
| Test Adequacy | N/A (prose change, Route A; the grep probe is the check) |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Approve

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
1. F1 `skills/do-work-toolbox/actions/validate-feedback.md:95` — the bold lead "sibling modes" is a second name for "other mode or configuration"; rename the lead to match — impact-negligible → report only
2. F2 `skills/do-work-toolbox/actions/validate-feedback.md:105` — the Step 6 Accept option omits the sibling-mode part that lines 138 and 198 require, so a Discuss item answered Accept can skip the check; extend the placeholder or keep D-02 — impact-rule-change → report only

**Nit findings:**
3. F3 `skills/do-work-toolbox/actions/validate-feedback.md:95` — the illustrative example uses do-work-internal terms a consumer will not know; optionally use a generic example — impact-negligible → report only

**Acceptance:** Pass — local grep probe `REQ-774-probe.sh` 8/8 PASS on merged `main`; stages covered: local read and probe only.
**Restatement sweep:** redefined validate-feedback's Accept remedy format (Step 5 Accept bullet, `Remedy (if Accept)` Output Format line); swept `skills/**/*.md` minus CHANGELOG, no stale restatement found.
**Suggested testing:** 0 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
