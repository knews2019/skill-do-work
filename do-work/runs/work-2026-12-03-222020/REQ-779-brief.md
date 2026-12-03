# Builder brief for REQ-779 (a REQ that changes a rule edits its baseline home at close)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases. This is Route A: one prose edit in one file, no code, no tests (`tdd: false`), no pre-flight.

- Operative name and branch: `worktree-agent-REQ-779-rule-change-edits-baseline-home-at-close`. Worktree path: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-779-rule-change-edits-baseline-home-at-close`. The coordinator creates it from main HEAD right before dispatch. Do not create it.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-779-rule-change-edits-baseline-home-at-close.md`. Its Detailed Requirements, Constraints, Red-Green Proof and `## Pre-Dispatch Notes` (exact text to insert, placement, decisions D-01 to D-05) are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C5).
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-779-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-779-progress.log`.
- Keep those two files out of the index and your commits. They are your only writable main-tree paths. Up to three builders run in parallel; never touch another REQ's files.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`.
2. `_dev/primes/prime-action-files.md` (editing an action file).
3. `skills/do-work/actions/work-review-reference.md` from line 42 (`### Step 7.5: Lessons-Capture Phase`) to the end, and `skills/do-work-knowledge/actions/baseline.md` (the one-home rule and the `docs/product-requirements/` layout; REQ-775 shipped it in 0.335.6).

## What to build

Edit one file: `skills/do-work/actions/work-review-reference.md`. In `### Step 7.5: Lessons-Capture Phase`, insert one new paragraph after the paragraph that ends "...skip this and clear the pending list." and before the paragraph that starts `**Knowledge-base handoff.**`. Use the text in the REQ's `## Pre-Dispatch Notes` ("Text to insert"). You may tighten wording, but keep every condition:

1. The step is skipped silently when the project has no `<project-root>/docs/product-requirements/` folder. Write the folder with the `<project-root>/` prefix: a bare backticked `docs/product-requirements/` fails `bash _dev/tests/shipped-package-reference-contract.sh` ("same-package citation does not resolve"). Cite the action by its literal relative path `../../do-work-knowledge/actions/baseline.md`.
2. When this REQ changed a rule in force, the rule is edited in its one home there, in the same commit as the change.
3. A feature area with no requirements file yet is reported in the hand-back, and no file is written.
4. A rule edit made after the implementation commit is listed for finalization with the lesson paths (D-01).
5. Lessons files carry debugging and implementation experience only, never a rule in force.

Do not add a step number, a frontmatter field, a CLI check or a test. Do not edit `skills/do-work/actions/work.md` (line 108 is a pointer only), `kb-lessons-handoff.md`, `review-work.md`, `VERSION`, any changelog, any lessons file, or any `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited. A needed file outside this one goes under `## Scope changes` with its reason.

## Verify in the worktree

1. Run the GREEN probe from the worktree root: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-779-probe.sh`. It checks the tree it runs in (`git rev-parse --show-toplevel`), so it is RED at base (expected) and must be GREEN after your edit. It runs `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/shipped-package-reference-contract.sh` and `bash _dev/tests/contract-regressions.sh` (about 25 s together). Rerun a 30-second per-file budget failure once under load and record both runs.
2. Run `git diff --check`.
3. Walk the Red-Green Proof by hand in your hand-back: read the new paragraph as the closing agent for (a) a project with `docs/product-requirements/auth.md` holding "Sessions expire after 30 minutes" and a REQ that changes it to 60 (the paragraph names the edit), (b) a project without the folder (the paragraph says skip silently), (c) a REQ whose area has no requirements file (the paragraph says report it, write none). Quote the sentence for each case.
4. Never run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it).

Commit by exact path, one commit: `[REQ-779] ...`. A prose-only REQ has no RED commit (`tdd: false`). Each message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-06 onward) and continue.

## Integration seams

- `skills/do-work/actions/work-review-reference.md` is edited by this REQ only in this wave. REQ-774 (triage remedy wording, also prose) edits triage text, most likely `skills/do-work/actions/work-selection-reference.md`; it does not touch the Lessons-Capture Phase. If both touch one file, the integrator merges by hunk.
- No Go code, no `internal/` package, no shared model file. REQ-777, REQ-781 and REQ-773 edit Go code and do not touch this file.
- Release: the integrator writes `VERSION` and the changelog. Skill prose changes ship, so expect a patch bump after 0.335.6 (REQ-775's release); the integrator picks the number at finalization.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — probe RED at base, GREEN after; the three-case manual walk.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the diff).
- `## Decisions` — D-06 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — files shared with a sibling, or `none`.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph (for example: a closing agent now edits a changed rule in its `docs/product-requirements/` file in the same commit, and skips the step where that folder does not exist).
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.
