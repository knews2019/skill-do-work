# Hand-back: REQ-780 (cleanup routes removing old requests to retire)

## Commits

- `083de29852a66b0d581faa0ff7b51537e4b71e1a` (`083de298`) — `[REQ-780] Route removing old requests from cleanup and SKILL.md to retire`

## Files

- `skills/do-work/actions/cleanup.md`:
  - Line 16 (`## When to Use` → **Do NOT use when** delete bullet): preserved the existing wording (including REQ-781's `--sweep-stale-runs` stale-run sweep exception) byte for byte and appended: `To remove old finished work items from the working tree, route to \`actions/retire.md\`; it is the one action that removes work items.`
  - Line 296 (`## What This Action Does NOT Do` → first bullet): preserved the existing text (including the `--sweep-stale-runs` clause) byte for byte and appended: `Removing old finished work items is the separate \`actions/retire.md\` action.`
- `skills/do-work/SKILL.md`:
  - Line 45 (existing `./actions/retire.md` routing row): added `` `delete old requests` `` and `` `remove old requests` `` between `` `retire old requests` `` and `` `show a retired REQ` ``. No second row added; `cleanup` row and `argument-hint` unchanged.

## Scope changes

none

## Red-green evidence

- **RED at base (`519651a5`)**:
  - Command: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` (from worktree root)
  - Exit code: `1` (runtime: `0.018s`)
  - Output: `FAIL: cleanup.md delete bullet lacks: actions/retire.md`
- **GREEN after edits (committed as `083de298`)**:
  - Command: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` (from worktree root)
  - Exit code: `0` (runtime: `27.277s`, 0 retries)
  - Output: `PASS: REQ-780 retire routing present and contracts green`
- **By-hand Red-Green Proof walk** for prompt `"delete old finished requests"`:
  - `skills/do-work/SKILL.md` line 45 row: `` | `retire`, `retire old requests`, `delete old requests`, `remove old requests`, `show a retired REQ` | `./actions/retire.md` | `` — `"delete old requests"` matches the user's intent to delete old finished requests and routes directly to `./actions/retire.md` rather than `./actions/cleanup.md` (which triggers on `cleanup`, `organize archive`, `fix archive`).
  - `skills/do-work/actions/cleanup.md` line 16 (`## When to Use` → **Do NOT use when**): `To remove old finished work items from the working tree, route to \`actions/retire.md\`; it is the one action that removes work items.` — even if a reader opens `cleanup.md`, its **Do NOT use when** bullet now explicitly names `actions/retire.md` as the one action that removes work items.

## Verification

- `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` (RED at base): exit `1`, `0.018s`, `FAIL: cleanup.md delete bullet lacks: actions/retire.md`, 0 retries.
- `git diff --check` (before commit): exit `0`, no output, `<1s`, 0 retries.
- `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-780-probe.sh` (GREEN after edits; runs grep assertions plus `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/shipped-package-reference-contract.sh`, and `bash _dev/tests/contract-regressions.sh`): exit `0`, `27.277s`, `PASS: REQ-780 retire routing present and contracts green`, 0 retries.
- `git status --short --branch` and `git log -1 --stat` (after commit): clean worktree on `worktree-agent-REQ-780-cleanup-routes-removing-old-requests-to-retire`, 2 files changed (`skills/do-work/SKILL.md`, `skills/do-work/actions/cleanup.md`), 3 insertions, 3 deletions.
- No command exceeded 60s, so `REQ-780-progress.log` required no entries.
- `_dev/tests/maintainer-verify.sh` was not run (reserved for the integrator).

## P-A-U

- **PLAN**: Read `CLAUDE.md`, crew-member rules (`general.md`, `coding-guardrails.md`, `communication-style.md`), `_dev/primes/prime-action-files.md`, `skills/do-work/actions/retire.md`, the `[family: alternate-writer-contract-drift]` bullets in `_dev/primes/lessons-action-files.md`, the REQ contract (`D-01` to `D-04`), the builder brief, and `REQ-780-probe.sh`. Confirmed base probe fails as expected and located all three target lines by text.
- **APPLY**: Applied only the three specified single-line edits in `skills/do-work/actions/cleanup.md` (lines 16 and 296) and `skills/do-work/SKILL.md` (line 45) inside the assigned worktree.
- **UNIFY**: Reviewed full `git diff`, `git diff --stat`, and `git diff --check`. Verified:
  - `skills/do-work/actions/cleanup.md`: REQ-781's `--sweep-stale-runs` text on lines 16 and 296 is unchanged byte for byte; Pass 4's line 137 sentence ("...still only ever moved, never deleted") is untouched; `actions/retire.md` citation passed `shipped-package-reference-contract.sh`.
  - `skills/do-work/SKILL.md`: single `./actions/retire.md` row carries the two new trigger phrases in backticks; `cleanup` row and `argument-hint` are untouched; reading-volume budget and contract regressions passed.
  - No other files modified in the worktree or main checkout.

## Decisions

none (pre-dispatch decisions D-01 to D-04 covered all choices; `actions/retire.md` passed `shipped-package-reference-contract.sh`, so no D-05 switch to `retire.md` was needed)

## Discovered Tasks

none

## Integration seams

- `skills/do-work/actions/cleanup.md`: previously edited by REQ-781 (stale-run sweep, already released as `0.335.8`); no active sibling in this wave edits it.
- `skills/do-work/SKILL.md`: no active sibling in this wave edits it.

## Proposed CHANGELOG entry

### Route "delete old requests" from cleanup and the router to retire

What changes for an installed copy: Asking `do-work` to "delete old requests" or "remove old requests" now routes directly to the `retire` action (`actions/retire.md`) instead of landing on `cleanup`. Both of `cleanup`'s "does not delete work items" bullets now also name `actions/retire.md` as the one action that removes old finished work items from the working tree.

## Proposed lesson

none

## Lessons read

- `_dev/primes/prime-action-files.md` (including Cross-Referencing, Descriptions Are Triggers, and `[family: alternate-writer-contract-drift]` trap)
- `_dev/primes/lessons-action-files.md` — all 16 bullets tagged `[family: alternate-writer-contract-drift]` (lines 53, 57–61, 65–73, 169)
- `skills/do-work/crew-members/general.md`, `coding-guardrails.md`, `communication-style.md`
- `skills/do-work/actions/retire.md`
