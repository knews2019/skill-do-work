# Review: REQ-795

**Approve** — REQ-795 (simplifying the feedback-triage remedy rule) states the rule once in the user's exact words, removes "never the mechanism" and duplicate copies, keeps short reminders where asked, shortens the file, and leaves the cleanup tests untouched.
Route A | `c465da5d` (`89219b05..c465da5d`, 1 file, +3/-6, 199 -> 196 lines)

## What's built

- `skills/do-work-toolbox/actions/validate-feedback.md:91` carries the single statement of the Accept remedy rule in the user's verbatim words from UR-211 (simplifying the feedback-triage remedy wording).
- The duplicate other-modes paragraph (with its fixed-membership example) and the duplicate Verification Checklist item are deleted.
- The Step 6 Accept option (`validate-feedback.md:103`) points back to Step 5, and the Output Format `Remedy (if Accept)` line (`validate-feedback.md:136`) keeps a short conditional reminder.

## Named Checks (a)–(f)

- **(a) Single statement and "never the mechanism" gone — PASS.** `skills/do-work-toolbox/actions/validate-feedback.md:91` reads verbatim: `State the remedy in one line: describe the condition it applies to and the safe outcome; when there is reason to think another mode or configuration shares the condition, check and name it.` `git grep -n -i "never the mechanism" skills/` returns only `skills/do-work/CHANGELOG.md:148` (historical 0.335.11 note for REQ-774, expected). Zero live hits in shipped actions, docs, or crew members.
- **(b) Other mentions removed or shortened without contradiction — PASS.** The separate "**Accept also checks other modes and configurations.**" paragraph (including the fixed-membership example) and the Verification Checklist restatement are deleted. Step 6 (`validate-feedback.md:103`) reads `Accept: capture as a REQ with remedy <one line, as Step 5 states it>`. Output Format (`validate-feedback.md:136`) reads `[one line: condition and safe outcome, plus any other mode or configuration found to share it]`. Step 7 (`validate-feedback.md:113`, "plus the remedy"), Rules (`:169`), and Red Flags (`:184`) do not restate or contradict the rule.
- **(c) No unconditional requirement to name other modes — PASS.** `each other mode` has 0 hits in `skills/`. The only remaining mentions of other modes or configurations in `validate-feedback.md` are conditional: `when there is reason to think another mode or configuration shares the condition, check and name it` (`:91`) and `plus any other mode or configuration found to share it` (`:136`).
- **(d) Shorter file and entry-path sweep — PASS.** `validate-feedback.md` drops from 199 lines (`89219b05`) to 196 lines (`c465da5d`, +3/-6). Every entry path found by grepping `skills/` for `validate-feedback`, `triage feedback`, `safe outcome`, and `other mode` was checked and none restates REQ-774's (earlier feedback-triage remedy wording) rule:
  - `skills/do-work/SKILL.md:36` and `skills/do-work-toolbox/SKILL.md:4,18` — routing triggers only.
  - `skills/do-work/actions/help.md:44` and `skills/do-work-toolbox/actions/help.md:8` — command index lines only.
  - `skills/do-work/actions/capture.md:119` and `skills/do-work/actions/capture-reference.md:42,55` — explicit-promotion admission for `validate-feedback --capture` accepted findings; no remedy wording rule.
  - `skills/do-work-toolbox/actions/maintainability-audit.md:3,124,132,149,170`, `skills/do-work-toolbox/actions/maintainability-audit-reference.md:88,96,114,147,162`, and `skills/do-work-toolbox/docs/maintainability-audit-guide.md:12` — upstream finding generator (`- Remedy: [one line]` is input format, not triage's Accept rule).
  - `skills/do-work-toolbox/actions/journey-qa.md:111` — cites `validate-feedback.md` only for capture-handoff style.
  - `skills/do-work-toolbox/actions/source-audit.md:16` — "Do NOT use when" pointer only.
  - `anti-slop.md:3` and `prompt-injection.md:3` across `skills/do-work/crew-members/`, `skills/do-work-toolbox/crew-members/`, and `skills/do-work-knowledge/crew-members/` — illustrative JIT caller lists only.
  - Unrelated `other mode` / `other model` hits (`skills/do-work-board/SKILL.md:28`, `background-agents.md`, `ai-report.md`, `prime-agy-usage.md`, `economics-saas-repricing-exposure.md`) do not describe feedback triage.
- **(e) Anti-bloat — PASS.** 0 unrequested helpers, 0 new options, 0 new files, 0 decorative tests. Diff touches only `skills/do-work-toolbox/actions/validate-feedback.md` (+3/-6).
- **(f) REQ-773 cleanup tests byte-identical — PASS.** `git diff 89219b05 c465da5d -- skills/do-work/tools/do-work-cli/internal/cleanup/` is empty (exit 0). Both named tests exist unchanged: `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` (`cleanup_git_test.go:752`) and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` (`worktree_lifecycle_test.go:363`).

## Restatement Sweep (UR-211 final integration)

- UR-211 (simplifying the feedback-triage remedy wording) has one member: REQ-795.
- Grepped shipped files (`skills/`), `skills/do-work-toolbox/docs/`, `README.md`, and `_dev/primes/` (excluding `do-work/` archives and `CHANGELOG.md` history) for `safe outcome`, `never the mechanism`, `other mode or configuration`, `condition it applies to`, `each other mode`, `Remedy (if Accept)`, and `remedy in one line`.
- Only live hits: `skills/do-work-toolbox/actions/validate-feedback.md:91` and `:136` (both updated by this diff).
- Checked `_dev/primes/lessons-action-files.md` (including `condition-preserving-prose-extraction` at lines 76–77 and `REQ-692` at line 74): zero sentences restate REQ-774's remedy rule and none are now wrong.

## Findings & Verification

- **Findings:** None.
- **Decisions traceability:** Pre-dispatch decisions D-01..D-07 in REQ-795 match the diff verbatim; builder hand-back (`do-work/runs/work-2026-12-04-134512/REQ-795-handback.md`) records no extra decisions.
- **Checks run (read-only):** `bash do-work/runs/work-2026-12-04-134512/REQ-795-probe.sh` (13/13 PASS), `bash _dev/tests/shipped-package-reference-contract.sh` (PASS), `git diff --check 89219b05 c465da5d` (clean).
- **Unassessed delivery stages:** Deployment (consumer skill install/update) and Live acceptance (running `do-work-toolbox validate-feedback` on real findings after release to confirm single-line remedies without forced other-mode text).

## Review

**Overall: 100%** | 2026-12-04T14:20:45Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A (prose-only change; 13/13 grep probe and package-reference contract pass) |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation and integration stages exercised (line-by-line diff audit, 13/13 REQ-795 GREEN probe, shipped-package-reference contract, entry-path and restatement sweeps, cleanup-test diff check); deployment and live acceptance unassessed.
**Restatement sweep:** redefined the feedback-triage Accept remedy rule in `skills/do-work-toolbox/actions/validate-feedback.md` (stated once in Step 5, removed "never the mechanism" and unconditional other-mode naming); 0 stale restatements found across shipped prose, toolbox docs, and `_dev/primes/`.
**Suggested testing:** 2 items (Deployment: confirm updated `validate-feedback.md` ships cleanly on install/update; Live acceptance: triage one sample finding without shared modes and confirm the Accept remedy stays one line with no forced other-mode clause).
**Follow-ups created:** None (0 findings)
**Verdict:** Approve

*Reviewed by review-work action*
