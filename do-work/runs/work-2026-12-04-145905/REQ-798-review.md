## Review: REQ-798 (report-only findings default to "fix none" and offer "remove the rule" on a third caller)

**Approve** — The two new sentences in `skills/do-work/actions/review-work.md:349` meet every requirement in REQ-798 and UR-214 (YAGNI fixes from the 2026-12-04 retrospective), keep routing unchanged, stay at 513 lines, and conflict with no other shipped file.
Route A | `45a6c549..682f64f0` (builder commit `794cac66`)

### What's built
- `skills/do-work/actions/review-work.md:349` (Step 10) now tells agents to recommend `"fix none"` when offering report-only findings to the maintainer as a choice, and to also offer `"remove the rule that causes it"` when those findings come from one small rule that has already spread into a third caller.
- The next sentence in that same paragraph now opens with `"If the maintainer still decides"` so it reads cleanly after the new default.

### Decisions / risks for you
- None. Builder decisions D-01 through D-04 are recorded in the REQ and hand-back, and the proposed changelog entry is ready for finalization.

### Findings

**Important:**
- None

**Minor:**
- None

**Nit:**
- None

### Route A Review Checks

**(a) Single home, condition wording, unchanged routing**
- Stated once: `git grep -n -i "fix none" skills/` returned one line (`skills/do-work/actions/review-work.md:349`). `git grep -n -i "remove the rule" skills/` returned that same line only.
- Condition wording, no closed example list: line 349 states two plain conditions (`"When you offer report-only findings to the maintainer as a choice"` and `"When they come from one small rule that has already spread into a third caller"`). It omits the illustrative REQ-785 to REQ-794 chain.
- Routing unchanged: `skills/do-work/actions/review-work.md:340-347` and `351-392` were not touched. `impact-critical` findings still auto-queue (`:347`, `:351`, `:392`). Every noncritical finding still stays in the report and `## Review`, ends with `→ report only`, and mutates no REQ, sweep, `pending-answers` item, or prose backlog (`:347`). Explicit `do-work capture` with the quoted finding line remains the only promotion path (`:349`).

**(b) Shipped-file conflict grep**
- Ran `git -C /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 grep -n -i "report-only\|report only\|fix none" skills/` (76 matches). Also grepped `offer.*finding|findings.*choice|fix.*finding|capture.*finding` and `fix none|remove the rule|offer to capture|recommended option` across `skills/`.
- Result: no other shipped file states a conflicting default for offering report-only findings to the maintainer. Every match outside `review-work.md:349` either defers to `review-work.md` Step 10, states `→ report only` routing and `do-work capture` promotion, or governs a different command's flags/modes (`stray-check.md`, `periodic-check.md`, `quick-wins.md`, `validate-feedback.md`, `cleanup.md`, `ui-review.md`).

**(c) Plain wording and file length**
- Wording: two short active-voice sentences (18 words and 22 words) in plain English, plus a two-word transition update (`"If a maintainer later decides"` to `"If the maintainer still decides"`).
- Line count: `skills/do-work/actions/review-work.md` is **513 lines before (`45a6c549`)** and **513 lines after (`682f64f0`)**. Diff stat: `1 file changed, 1 insertion(+), 1 deletion(-)`. The file did not grow.

**(d) Entry-path sweep (by name)**
- `skills/do-work/actions/review-work.md:349` — canonical home for standalone (`SKILL.md:39`) and orchestrated review; directly updated.
- `skills/do-work/actions/work-review-reference.md:9, 15, 22, 28, 34` — orchestrated Step 7 review; dispatches `review-work.md` and applies Step 10 to every finding. Inherits without conflict.
- `skills/do-work/actions/ai-evaluation-loop-reference.md:41, 69` — selected `sol-loop`/`council` review; runs `review-work.md` evidence-only and routes remaining findings once through Step 10. Inherits without conflict.
- `skills/do-work-toolbox/actions/code-review.md:212, 293, 295` — standalone codebase review; judges findings via `../../do-work/actions/review-work.md` Step 10 (`:212`, `:293`) and states the `do-work capture` promotion rule (`:295`). Inherits without conflict.
- `skills/do-work/actions/work-finalization-reference.md:12` and `skills/do-work/actions/work-reference.md:666-683` — Step 8 Discovered Tasks Classification; defers to `actions/review-work.md` Step 10 (`work-reference.md:677`) and states `→ report only` plus `do-work capture` promotion (`:679`, `:681`) with no choice default. Inherits without conflict.
- `skills/do-work/crew-members/general.md:45` and `skills/do-work-toolbox/crew-members/general.md:43` — Discovered-Tasks Contract; marks noncritical items `→ report only` and mentions `do-work capture`. Feeds Step 8 above with no conflict.
- `skills/do-work/actions/capture-reference.md:32-34, 42, 53` and `skills/do-work/actions/capture.md:119` — Fold-First Rule and capture intake; govern explicit `do-work capture` promotions only and never offer report-only findings as a choice. No conflict.
- `skills/do-work/actions/work-reference.md:766-792` (Decision Brief) and `skills/do-work/crew-members/clear-questions.md:29` — Decision Brief renders ESCALATE/HANDLED decisions rather than report-only findings. `clear-questions.md` has no findings rule, and its rule to put the recommended option first aligns with Step 10's `"fix none"` default. No conflict.
- `skills/do-work/docs/review-work-guide.md:57`, `skills/do-work/docs/work-guide.md:55, 192`, `skills/do-work/docs/standing-preferences.md:11, 25`, and `skills/do-work/next-steps.md:23` — guides and next-step hints describing `→ report only` and `do-work capture` promotion; none offers a choice menu or conflicting default.
- Distinct toolbox actions checked for conflict: `skills/do-work-toolbox/actions/stray-check.md:26, 74, 79, 84` (dry-run default does not offer fixes; fix prompt runs only on explicit `--fix`), `skills/do-work-toolbox/actions/periodic-check.md:11, 43, 55` (`--report-only` finishes without capture or prompts), `skills/do-work-toolbox/actions/quick-wins.md:5, 168-175` (read-only report with static capture hint), `skills/do-work-toolbox/actions/validate-feedback.md:5, 101-106` (external feedback triage, not report-only review findings), `skills/do-work-toolbox/actions/ui-review.md:210, 277-288` (standalone High/Medium/Low UI severity scale, optional capture only if user wants to act, skips on decline or silence). None conflicts with Step 10.

**(e) Anti-bloat count**
- Extra helpers: `0`
- Extra options or flags: `0`
- Extra files: `0` (`45a6c549..682f64f0` touches only `skills/do-work/actions/review-work.md`, matching `write_set`)
- Extra sections, steps, finding codes, or checklist rows: `0`
- Decorative tests: `0` (note: `do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh` is ephemeral run-directory scratch committed in `1a388144` before `45a6c549`, outside the reviewed implementation diff)

### Requirements Checklist

- [x] State once that report-only findings offered as a choice recommend `"fix none"` — delivered (`skills/do-work/actions/review-work.md:349`)
- [x] State the third-caller condition to also offer `"remove the rule that causes it"` — delivered (`skills/do-work/actions/review-work.md:349`)
- [x] Place in `skills/do-work/actions/review-work.md` Step 10 (line 349) with no other file restating it — delivered (1 file changed, 1 grep match under `skills/`)
- [x] Keep routing unchanged (`impact-critical` auto-queues; noncritical ends `→ report only` and mints nothing) — delivered (`skills/do-work/actions/review-work.md:347, 351, 392`)
- [x] Add no new step, section, finding code, or checklist row; keep file length non-increasing — delivered (513 lines before and after)
- [x] Satisfy Red-Green Proof grep — delivered (`grep -n -i 'fix none' skills/do-work/actions/review-work.md skills/do-work/crew-members/clear-questions.md` prints one line containing `"fix none"`, `"remove the rule"`, and `"third caller"`)
- [x] P-A-U checkboxes in REQ-798 (`[PLAN]`, `[APPLY]`, `[UNIFY]`) all marked `[x]` — verified (`do-work/working/REQ-798-report-only-findings-default-fix-none.md:71-73`)

### Acceptance Testing

**Result: Pass** (Implementation stage verified)
- Checked `git diff 45a6c549..682f64f0` and `git diff e725151d..794cac66`: identical single-line change in `skills/do-work/actions/review-work.md:349`.
- Ran REQ-798's Red-Green Proof grep (`grep -n -i 'fix none' skills/do-work/actions/review-work.md skills/do-work/crew-members/clear-questions.md`): returned one line (`skills/do-work/actions/review-work.md:349`) matching all required terms.
- Ran `bash do-work/runs/work-2026-12-04-145905/REQ-798-probe.sh`: exited 0 (`PASS REQ-798 fix-none default stated once in review-work.md Step 10 (line 349)`).
- Did not run the repository test gate per review instructions (builder hand-back records `audit-lockins.sh`, `shipped-package-reference-contract.sh`, and `contract-regressions.sh` exiting 0 in the worktree).

### Suggested Additional Testing

- **Integration (unassessed in this review):** Run the repo test gate (`_dev/tests/audit-lockins.sh`, `_dev/tests/shipped-package-reference-contract.sh`, `_dev/tests/contract-regressions.sh`) on the merged tree after finalization updates the changelog and version mirrors.
- **Live acceptance (unassessed):** In a future review with noncritical findings, confirm the agent presents `"fix none"` first as recommended and includes `"remove the rule that causes it"` when a small rule reaches a third caller.

### Scores (on the record — not the headline)

**Overall: 100%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | Every REQ-798 and UR-214 (item 1) requirement delivered |
| Code Quality | 100% | Plain wording, 513 lines unchanged, clean transition into capture sentence |
| Test Adequacy | N/A | `tdd: false` prose rule; Red-Green Proof grep and probe pass |
| Scope | 100% | Exact `write_set` match, 0 bloat, D-01..D-04 documented |
| Risk | None | Routing unchanged; all entry paths inherit Step 10 cleanly |
| Acceptance | Pass | Implementation verified (diff, line count, Red-Green Proof grep, probe, entry-path sweep) |

### Follow-ups created
- None (0 findings)

---

## Review

**Overall: 100%** | 2026-12-04T15:32:27Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | N/A |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Verdict:** Approve

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:** None
**Acceptance:** Pass — Implementation stage verified (diff `45a6c549..682f64f0`, 513-line parity, Red-Green Proof grep, `REQ-798-probe.sh` exit 0, and `skills/` entry-path sweep); Integration test gate excluded by review brief and Live acceptance unassessed.
**Restatement sweep:** redefined offering report-only findings default in `skills/do-work/actions/review-work.md` Step 10 — 0 stale restatements across `skills/`.
**Suggested testing:** 2 items
**Follow-ups created:** None (0 findings)

*Reviewed by review-work action*
