# Builder brief for REQ-780 (cleanup routes removing old requests to retire)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases. This is Route A: three small prose edits in two files, no code, no tests (`tdd: false`), no pre-flight.

- Operative name and branch: `worktree-agent-REQ-780-cleanup-routes-removing-old-requests-to-retire`. Worktree path: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-780-cleanup-routes-removing-old-requests-to-retire`. The coordinator creates it from main HEAD right before dispatch. Do not create it.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-780-cleanup-routes-removing-old-requests-to-retire.md`. Its `## Pre-Dispatch Notes` (the three edits, exact wording, and decisions D-01 to D-04) are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C7 of the upstream suggestion; the REQ calls it C6 in the run table).
- Write your hand-back to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-handback.md`.
- Before and after any command you expect to take over a minute, append a `<UTC> <phase> <command>` line to `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-progress.log`.
- Keep those two files out of the index and your commits. They are your only writable main-tree paths. Up to three builders run in parallel; never touch another REQ's files.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`.
2. `_dev/primes/prime-action-files.md` (editing an action file).
3. `skills/do-work/actions/retire.md` (what the action is and which phrases trigger it) and, in `_dev/primes/lessons-action-files.md`, only the bullets tagged `[family: alternate-writer-contract-drift]`.

## What to build

Find each edit by its text, not by line number (the REQ's line numbers are stale: REQ-781, 0.335.8, rewrote two of the sentences).

1. `skills/do-work/actions/cleanup.md`, `## When to Use`, the **Do NOT use when** bullet that starts `- User wants to *delete* or discard work`. Keep REQ-781's wording (the `--sweep-stale-runs` exception) byte for byte. After the last words "...which is why it asks first." append one sentence: `To remove old finished work items from the working tree, route to `actions/retire.md`; it is the one action that removes work items.`
2. `skills/do-work/actions/cleanup.md`, `## What This Action Does NOT Do`, the first bullet `- Delete work items — ...`. Keep its text (including the `--sweep-stale-runs` clause). At the end of the bullet append: ` Removing old finished work items is the separate `actions/retire.md` action.`
3. `skills/do-work/SKILL.md`, the existing routing row that ends `` `./actions/retire.md` ``. Add the trigger words `delete old requests` and `remove old requests`, each in backticks, between `retire old requests` and `show a retired REQ`. Do not add a second row. Do not touch the `cleanup` row or the argument hint.

Leave alone: the Pass 4 sentence "...still only ever moved, never deleted" (it is true for Pass 4), `skills/do-work/actions/help.md`, `skills/do-work/actions/retire.md`, `skills/do-work/docs/cleanup-guide.md`, `VERSION`, every changelog, every lessons file, every `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited. A needed file outside the two above goes under `## Scope changes` with its reason. Cite the action as `actions/retire.md` in `cleanup.md` (the same form that file already uses for `actions/forensics.md`); if `bash _dev/tests/shipped-package-reference-contract.sh` rejects it, switch to the literal relative path `retire.md` and record the change as D-05.

## Verify in the worktree

1. Run the GREEN probe from the worktree root: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh`. It checks the tree it runs in (`git rev-parse --show-toplevel`), so it is RED at base (expected: it fails at "cleanup.md delete bullet lacks: actions/retire.md") and must print `PASS: REQ-780 retire routing present and contracts green` after your edits. It runs three contract scripts and takes about 25 s. A 30-second per-file budget failure under load is rerun once; record both runs.
2. Run `git diff --check`.
3. Walk the Red-Green Proof by hand in your hand-back: for the prompt "delete old finished requests", quote the `SKILL.md` row words that match and the cleanup When to Use sentence that now names `actions/retire.md`.
4. Never run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it).

Commit by exact path, one commit: `[REQ-780] ...` (no RED commit; `tdd: false`). The message ends with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`. Never push, merge or touch `/Users/t2/.claude/`. Record any open choice as a decision (D-05 onward) and continue.

## Integration seams

- `skills/do-work/actions/cleanup.md` is also edited by REQ-781 (stale-run sweep; already released as 0.335.8, so no open overlap) and, in this wave, by no one else. REQ-773 edits Go code in `internal/cleanup/` only. REQ-783 edits Go test files only.
- `skills/do-work/SKILL.md`: only this REQ edits it in this wave.
- Release: the integrator writes `VERSION` and the changelog. Skill prose ships, so expect a patch bump after 0.335.14; the integrator picks the number.

## Hand-back headings

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — probe RED at base, GREEN after; the by-hand walk.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in the diff).
- `## Decisions` — D-05 onward, each with its reason; mark DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — files shared with a sibling, or `none`.
- `## Proposed CHANGELOG entry` — a descriptive title and a short "What changes for an installed copy" paragraph (for example: cleanup's text and the router now send "delete old requests" to the retire action).
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.
