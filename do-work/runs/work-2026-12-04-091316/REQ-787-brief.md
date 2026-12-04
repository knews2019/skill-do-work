# Builder brief for REQ-787 — the blocking-question rule points to Step 3.5 so a claim never waits on a person

Build in the assigned worktree. The integrator merges, runs the repository gate, reviews and releases. This is a prose-only change to three shipped action files (Route A, `maintenance: true`). There is no Go code and no Go test.

- Operative name and branch — `worktree-agent-REQ-787-blocking-question-rule-points-to-step-3-5`.
- Worktree — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-787-blocking-question-rule-points-to-step-3-5`. The coordinator creates it from main HEAD immediately before dispatch. Do not create it yourself.
- Read the current request, including D-01–D-06, at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-787-blocking-question-rule-points-to-step-3-5.md`. The verbatim source is `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/user-requests/UR-206/input.md`.
- Hand-back — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-787-handback.md`.
- Progress log — `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-787-progress.log`. Append a `<UTC> <phase> <command>` line before and after each command expected to run for more than a minute.
- The hand-back and progress log are your two writable main-tree paths. Keep them out of the index and out of your commits.
- You may be any model. Everything here needs only plain shell, git and file edits.

## Read first

1. `CLAUDE.md`, `_dev/primes/prime-action-files.md`, and `skills/do-work/crew-members/{general,coding-guardrails,maintenance,communication-style,anti-slop}.md`. This is a maintenance REQ: delete or narrow before you add, and add nothing beyond the one Step 3.5 paragraph.
2. The three passages you change, found by text (line numbers are from base `ca059dfd` and can move):
   - `skills/do-work/actions/fan-out-reference.md` about line 136: the paragraph that starts "Under `--coordinate` this shape is mandatory."
   - `skills/do-work/actions/work-selection-reference.md` about lines 112–140: `### Step 3.5: Open Questions — Best Judgment, Not a Gate` through its last paragraph.
   - `skills/do-work/actions/work-reference.md` about line 705: the Failure Classification row that starts `| **Intent** |`. Also read `## Builder-Decided Follow-up Template (Step 8)` (about line 577) so the pointer names what it really does.
3. Lessons (dropped from `required_lessons` for budget, D-06; read these bullets only): in `_dev/primes/lessons-action-files.md`, the bullets tagged `[family: restated-mechanism-unchecked]` (REQ-689 is where the line-136 sentence came from) and `[family: condition-preserving-prose-extraction]`. Use them to check that each cited heading exists with its full text, and that no reason clause is lost.

## The change — one commit

`tdd: false` (D-01), so there is no RED test commit. The GREEN probe below is the proof. Run it once in the worktree **before** editing and save the output: it must fail 11 of its 15 checks.

Make exactly these three edits (D-02, D-03, D-04). The probe pins the quoted phrases, so keep them verbatim.

1. **`work-selection-reference.md` Step 3.5 (D-02).** Insert this paragraph, with one blank line on each side, directly after the heading line `### Step 3.5: Open Questions — Best Judgment, Not a Gate` and before the paragraph that starts "After triage, scan the REQ". Do not rename the heading and do not change any existing line in the step. `_dev/tests/instruction-reading-volume.py` replays the original `work.md` lines against the current files, so an existing line you reword counts as lost.

   > **Any question only the user can answer follows this step**, whether it comes from capture's Open Questions or arises during the build or the integration. When the question has a defensible default, the REQ finishes on that default: record it as an ESCALATE D-XX with Value and Risk, and Step 8 opens the Confirm follow-up (`actions/work-reference.md` → **Builder-Decided Follow-up Template (Step 8)**). A REQ never holds a claim while it waits for a person. Only when no defensible choice exists does the REQ fail as Intent (`actions/work-reference.md` → **Failure Classification (Step 8)**).

2. **`fan-out-reference.md` coordinator shape (D-03).** In the paragraph that starts "Under `--coordinate` this shape is mandatory.", replace the sentence `A blocking question becomes a \`pending-answers\` follow-up, never a wait.` with:

   > A question only the user can answer never holds a claim: `actions/work-selection-reference.md` Step 3.5.

   Leave the rest of the paragraph unchanged. After the edit, `grep -n 'never a wait' skills/do-work/actions/fan-out-reference.md` prints nothing.

3. **`work-reference.md` Intent row (D-04).** Change only the Symptoms cell of the `| **Intent** |` row. The Recovery cell stays byte for byte. The row becomes:

   > `| **Intent** | Requirements are ambiguous or contradictory and no defensible choice exists, so the builder couldn't determine what to build. A question with a defensible default is not an Intent failure (\`actions/work-selection-reference.md\` Step 3.5) | Create a follow-up REQ with \`status: pending-answers\` containing the specific ambiguities as Open Questions. Archive original as \`failed\` with \`error_type: intent\`. |`

   (The outer backticks above are for display only. Write the row as ordinary table Markdown, with the inner backticks as they are in the file today.)

Do not edit the three-attempt stop sentence in `work-reference.md` ("use `pending-answers` only when progress genuinely requires a user decision"), D-05. Do not touch any other file. If you find a fourth copy of the rule while reading, report it under `## Discovered Tasks`; do not fix it.

Commit the three files by exact path (`git add skills/do-work/actions/fan-out-reference.md skills/do-work/actions/work-selection-reference.md skills/do-work/actions/work-reference.md`, never `git add -A`). The subject starts with `[REQ-787]`, for example `[REQ-787] blocking questions finish on their default: Step 3.5 is the one home, the coordinator shape points to it, Intent needs no defensible choice`. End the message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Keep the branch local.

## Verify in the worktree

1. Run `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh` with the worktree as the current directory. It must print `REQ-787 probe PASS (15 checks)` in under a second. Record the output from before the edit (11 of 15 failed) and after it.
2. At the worktree root, run `bash _dev/tests/shipped-package-reference-contract.sh` (proves the two `→ **heading**` citations resolve), `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/action-shell-blocks.sh`, and `git diff --check main...HEAD`. A 30-second per-file budget that fails once under load is rerun once, and both runs are recorded.
3. Read the branch diff. Confirm `git diff --stat main...HEAD` lists exactly the three action files, and `git status --short` is clean after the commit.
4. Never run `_dev/tests/maintainer-verify.sh`: the integrator runs the repository gate. Up to three builders share this run.

Write only the three Scope files and the two main-tree notes above. A builder never edits `CHANGELOG.md`, `VERSION`, or any `do-work/` path other than its hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited. Record any open choice as D-07 onward and continue unattended. Never ask a question.

## Hand-back headings

- `## Commits` — hash and subject.
- `## Files` — exact paths and what changed in each.
- `## Scope changes` — explain each, or write `none`.
- `## Red-green evidence` — the probe output before the edit (11 of 15 failed) and after it (15 PASS).
- `## Verification` — commands, results, runtimes and any rerun.
- `## P-A-U` — PLAN, APPLY, UNIFY, including the exact branch diff checks.
- `## Decisions` — D-07 onward, as DECIDE & STATE, or ESCALATE with Value and Risk.
- `## Discovered Tasks` — outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — a descriptive title (for example "A question only the user can answer no longer holds a claim") and a short "What changes for an installed copy" paragraph: coordinators and integrators finish a REQ on its defensible default and open a Confirm follow-up instead of holding the claim; Intent failure is only for the no-defensible-choice case.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — the exact bullets used.

## Integration seams

| Seam | What to report |
| --- | --- |
| REQ-784 (release guard reads every merge of a REQ) adds one sentence to `work-reference.md` → **Commit & Metadata-Commit Procedure (Step 9)** and one flag to `work-finalization-reference.md` step 5. Your edit is in `work-reference.md` → **Failure Classification (Step 8)**, far from it. | State that you located the Intent row by its text, and whether the merge with REQ-784's sentence (if it is on main when your worktree is created) was clean. |
| REQ-785 (lifecycle moves rewrite links) may touch `work-finalization-reference.md` in its sweep. You do not touch that file. | Confirm `work-finalization-reference.md` is not in your diff. |
| REQ-786 (retire second-run append test) is tests only in `internal/cleanup/`. | None expected; write `none`. |

## Notes for the integrator

- Route A, no pre-flight. There is no Go baseline to record.
- Run the GREEN probe via `-- --probe-file do-work/runs/work-2026-12-04-091316/REQ-787-probe.sh`. At base `ca059dfd` it fails 11 of 15 checks in 0.05 s. On a scratch copy with the D-02–D-04 text applied it prints `REQ-787 probe PASS (15 checks)`. It passed `shellcheck` and the quiet-grep scanner (`_dev/tests/quiet-grep-pipeline-scanner.sh`, sourced directly because the audit scans tracked files only).
- This REQ ships prose in three action files, so it is a release (patch). The integrator picks the version and writes the root changelog, its installed mirror and version metadata.
- Main moved to REQ-784's merge `42198437` during pre-dispatch. That merge changed one line each in `work-reference.md` (Step 9 procedure) and `work-finalization-reference.md` (step 5); the Intent row is untouched and still at line 705, and the probe still fails 11 of 15 there.
- `_dev/tests/instruction-reading-volume.py` (a manual report script, not in the gate) now fails its line-preservation replay at `42198437`: REQ-784's new `--earlier-merge-hash` flag rewrote the replayed `work-finalization-reference.md` step 5 line. It passed that replay at `ca059dfd`. REQ-787 keeps every existing Step 3.5 line, so it adds no new missing line.

Return the branch tip, the probe results before and after, verification, and any decision the integrator needs to resolve.
