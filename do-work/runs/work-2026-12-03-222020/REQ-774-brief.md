# Builder brief for REQ-774 (triage remedies state their condition and safe outcome)

Route A: one prose file, no code. You build it in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases.

- Operative name and branch: `worktree-agent-REQ-774-triage-remedy-states-condition-and-safe-outcome`. Worktree: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-774-triage-remedy-states-condition-and-safe-outcome`. The coordinator creates it from main HEAD right before dispatch; you do not create it.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-774-triage-remedy-states-condition-and-safe-outcome.md`. Its What, Requirements, Constraints, Red-Green Proof and Open Questions (D-01 to D-03) are the contract. The verbatim source is `do-work/user-requests/UR-201/input.md` (line 2 of the input); read it for intent.
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-progress.log`.
- Keep those two files out of the index and your commits. They are your only writable main-tree paths. Never edit `CHANGELOG.md`, `VERSION`, any other `do-work/` path, or anything under `/Users/t2/.claude/`.

## Read first

1. `CLAUDE.md` and, under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`.
2. `_dev/primes/prime-action-files.md`.
3. `skills/do-work-toolbox/actions/validate-feedback.md` in full (196 lines).

## What to change

One file: `skills/do-work-toolbox/actions/validate-feedback.md`. It is the only action that receives a finding and writes its remedy. Delete before you add: sharpen the existing sentences, keep the remedy one line, and write the rule as a condition. Mark any example illustrative. Make exactly these edits (the wording below is the target; small improvements are fine if the probe still passes):

1. **Step 5, Accept bullet.** Replace `State the remedy in one line.` with: `State the remedy in one line: the condition it applies to and the safe outcome when that condition holds, never the mechanism that gets there.`
2. **Step 5, new short paragraph** after the four verdict bullets and before `For a surface-adding remedy`: `**Accept also checks the sibling modes.** The reviewer tried one mode or configuration. When there is reason to think another mode or configuration shares the remedy's condition, check it and name it on the Remedy line.` Then one example, marked: `(Illustrative: a flaw found on a replayed run, where the condition is "membership is fixed", also holds on every other run with fixed membership.)`
3. **Step 6, Accept option.** `remedy <one line>` becomes `remedy <one line: condition and safe outcome>` (D-02: a Discuss item answered Accept is a second writer of remedies).
4. **Output Format.** `- **Remedy (if Accept):** [one-line fix]` becomes `- **Remedy (if Accept):** [one line: the condition it applies to and the safe outcome; each other mode or configuration that shares the condition]`.
5. **Verification Checklist.** Add one line: `- [ ] Every Accept remedy is one line that states its condition and safe outcome and names each other mode or configuration sharing the condition.`

Do not touch `skills/do-work-toolbox/actions/code-review.md` or any other generator (D-01), Accept-only scope stays (D-03), and do not add a section, a table or a second example. Step 7 (capture payload) carries the remedy unchanged and needs no edit.

## Verify in the worktree

1. The probe: `bash do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh` does not exist inside your worktree. Run it by its main-tree path from the worktree root: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-774-probe.sh`. It checks whichever tree it runs in through `git rev-parse --show-toplevel`. At base it fails on all eight checks (expected, the RED proof); after your edit it passes all eight, in under 1 second.
2. `grep -n "safe outcome" skills/do-work-toolbox/actions/validate-feedback.md` finds the four places (the REQ's GREEN check).
3. From the worktree root: `bash _dev/tests/contract-regressions.sh` (about 22 s on a quiet machine; rerun once if the 30-second per-file budget fails under load and record both runs) and `git diff --check`. `python3 _dev/tests/instruction-reading-volume.py` is not needed: `validate-feedback.md` is not in its walkthroughs.
4. Reread the whole edited action once for the five restatement places and for one-word-for-one-thing (`condition`, `safe outcome`, `remedy`; do not drift to `fix`, `result` or `precondition`).
5. The repository gate `_dev/tests/maintainer-verify.sh` belongs to the orchestrator: do not run it.

There is no code, so there is no RED commit of failing tests: the probe is the RED proof. Record its base-failing run in `## Red-green evidence` (run it once before your edit).

## Commit

One commit by exact path (`git add skills/do-work-toolbox/actions/validate-feedback.md`, never `-A`). Subject starts with `[REQ-774]`, for example `[REQ-774] validate-feedback: remedy states its condition and safe outcome`. End the message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-04 onward) and continue.

## Integration seams

- `skills/do-work-toolbox/actions/validate-feedback.md`: no sibling in this run edits it (REQ-773, REQ-779, REQ-777, REQ-781, REQ-782 checked at pre-dispatch). No merge conflict is expected.
- Release files (`VERSION`, `skills/do-work/CHANGELOG.md`): shared by every REQ in the run. Integrators run serially and each picks its own patch version; you write neither.
- REQ-773 (UR-201's other REQ) edits `internal/cleanup/` Go code and two reference actions; REQ-779 edits `skills/do-work/actions/work-review-reference.md`. Neither shares a file with you.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — the probe at base (8 FAIL) and after the edit (8 PASS).
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the branch diff).
- `## Decisions` — D-04 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — what you saw; expected `none`.
- `## Proposed CHANGELOG entry` — a descriptive title (for example "Feedback triage remedies state their condition and safe outcome") and a short "What changes for an installed copy" line: after the next update, `validate-feedback` writes each accepted remedy as the condition it applies to plus the safe outcome, and names other modes that share the condition.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.
