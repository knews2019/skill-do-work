---
id: REQ-850
title: 'Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides'
status: claimed
created_at: 2026-12-07T19:37:58Z
user_request: UR-234
domain: general
prime_files: [_dev/primes/prime-action-files.md]
required_lessons: ['_dev/primes/lessons-releases.md#canonical-link-outlives-its-target']
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 65
  confidence: low
  calculated_at: 2026-12-07T19:42:55Z
  basis:
    - Route C
    - 28-file write set
    - 2 subsystems involved
    - 6 acceptance criteria
    - dependency depth 1
    - cross-route regression checks including serial restart
tdd: false
maintenance: true
depends_on: [REQ-849]
related: [REQ-851]
batch: delete-parallel-modes
claimed_at: 2026-12-07T21:02:47Z
dispatch_at: 2026-12-07T21:03:15Z
---
# Delete --fan-out and --coordinate From Shipped Actions, Docs, and Coordinated-Runs Guides

## What

Delete do-work's two parallel build options (`--fan-out` and `--coordinate`) from all shipped instructions, routing, docs, and `_dev/coordinated-runs/`, replace `actions/fan-out-reference.md` with a reference file named for the kept per-request worktree isolation and merge contract, and trim the `--fan-out` and `--coordinate` parts out of `actions/session-handoff.md`.

## Why

Parallel builder orchestration (`--fan-out`) and delegated coordinator runs (`--coordinate`) add heavy instruction and maintenance overhead while being rarely used compared to serial runs, and separate-checkout concurrency is handled directly by running checkouts under the "claim anywhere, one releaser" contract. Per-request branch/worktree isolation, post-merge re-verification, and cleanup stay for every serial run.

## Detailed Requirements

The user's words, verbatim:

> Delete do-work's two parallel options, --fan-out (several builders at once) and --coordinate (the main session hands merging to another agent), and everything that only exists for them: the fan-out dispatch, delegated integration, landed hand-back, dispatch timing and wave-end sections of actions/fan-out-reference.md, the fan-out limits in the CLI, and _dev/coordinated-runs/. Keep everything the normal run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases. Move those kept sections into a reference file named for what it holds, since "fan-out" will no longer exist. Keep actions/session-handoff.md, trimming only its --fan-out and --coordinate parts. No switch to bring the parallel options back.

Concrete scope for this REQ (instructions, guides, references, and maintainer doc/link tests; CLI Go flags live in REQ-851 (Delete --fan-out and --active-ceiling parallel limits from do-work-cli)):

1. **Delete `_dev/coordinated-runs/`** completely (guides and helper scripts) and remove its pointer in `CLAUDE.md`.
2. **Replace `skills/do-work/actions/fan-out-reference.md`** with a clearly named reference file for what it holds (two words minimum, for example `skills/do-work/actions/worktree-dispatch-reference.md` or `skills/do-work/actions/worktree-isolation-reference.md`).
   - **Delete** the old sections `Fan-Out Dispatch`, `Delegated integration — the coordinator shape`, `Landed hand-back and dispatch timing`, and `Restatement sweep and wave-end set-aside`.
   - Preserve the serial restart and timing rules at their existing use site in `actions/work-implementation-reference.md` Step 6. When the builder's hand-back file already exists, resume at the merge even if the run manifest still lists the builder as working. Keep existing timestamps. Record builder time once when the work arrives, using the accepted dispatch time for that attempt. A later session that discovers the file skips that timing event.
   - **Keep** everything the normal serial run uses: per-REQ branch/worktree isolation (`Worktree Dispatch Mode`, isolation ladder, builder tree, claim conflicts between checkouts, naming, operative name, where worktrees live, state stays home, sole integrator, merge never rebase, when to merge and merge range, hold both endpoints, post-merge verification before finalization, happy-path and crash-path cleanup, run directory/briefs/hand-backs as used by serial builders, and mid-run messages).
3. **Keep `skills/do-work/actions/session-handoff.md`**, trimming only its `--fan-out` and `--coordinate` parts (such as the automatic `--coordinate` context-threshold handoff trigger, Step 0's coordinator `full-gate.lock` carve-out, `--fan-out N` / `--active-ceiling` / `--coordinate` resume lines in Step 4, and Step 5's concurrency/parallelism analysis). Keep the rest of session handoff intact.
4. **Remove `--fan-out` and `--coordinate` across the rest of the shipped suite and live specs/comments:**
   - Remove `--fan-out` and `--coordinate` from `skills/do-work/SKILL.md` (`argument-hint` and routing triggers such as `drive the queue`, `use the main session as a coordinator`, `run --coordinate`).
   - Remove `--fan-out`, `--coordinate`, auto-wave/delegated-integration prose, and `--active-ceiling` references from `skills/do-work/actions/work.md`, `actions/work-selection-reference.md`, `actions/work-reference.md`, `actions/work-implementation-reference.md`, `actions/work-review-reference.md`, `actions/work-finalization-reference.md`, `actions/status.md`, `actions/cleanup.md`, `actions/capture.md`, `actions/capture-reference.md`, `actions/review-work.md`, `actions/run-simple-reqs.md`, `crew-members/background-agents.md`, `crew-members/clear-questions.md`, `docs/work-guide.md`, `docs/standing-preferences.md`, sibling skill crew-members/docs, and `docs/product-requirements/work-pipeline.md`. Search the whole repo at build time outside changelogs, historical `docs/kb/` snapshots, and archived `do-work/` records so no live shipped reference to `fan-out-reference.md`, `--fan-out`, `--coordinate`, or `_dev/coordinated-runs/` survives.
   - Update code comments that cite `actions/fan-out-reference.md` (for example in `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` and `skills/do-work-board/tools/queue-kanban/`) to point to the new worktree reference file name and drop fan-out-only phrasing.
5. **Update maintainer doc tests** that pin deleted lines or file names (such as `_dev/tests/instruction-reading-volume.py`) and verify `_dev/tests/shipped-package-reference-contract.sh` passes cleanly.

## Constraints

- Keep everything the normal serial run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases.
- Keep `skills/do-work/actions/session-handoff.md`, trimming only its `--fan-out` and `--coordinate` parts.
- No opt-in flag, option, or switch to bring `--fan-out` or `--coordinate` back.
- Leave changelogs, archived `do-work/` records, and historical `docs/kb/` snapshots untouched.
- Do not remove the CLI Go flags `--fan-out` or `--active-ceiling` in this REQ — REQ-851 (Delete --fan-out and --active-ceiling parallel limits from do-work-cli) owns the Go CLI code deletion and tests immediately after this REQ.

## Dependencies

- Depends on `REQ-849` (Rename handoff action to session-handoff and inspect commits in every linked worktree), because this REQ trims `skills/do-work/actions/session-handoff.md`, which REQ-849 creates by renaming `actions/restart-with-parallel-handoff.md`.
- Followed by `REQ-851` (Delete --fan-out and --active-ceiling parallel limits from do-work-cli), which deletes the CLI fan-out flags once shipped instructions stop invoking them.
- Note on other queued/in-flight work (not prerequisites): `REQ-845` (A stopped test command leaves no child process behind and is not reported as a code failure) and `REQ-846` (A red full gate reruns the failing part first) touch coordinator/fan-out prose in `actions/fan-out-reference.md` and the handoff doc; if either has already landed when this REQ runs, delete any `--coordinate`/`--fan-out`-only rules they touched while preserving any general serial-run rules (such as the single red-full-gate rule in `work-reference.md`).

## Builder Guidance

- This is a deletion and simplification (`maintenance: true`). Prefer deleting sections, sentences, and pointers over rewriting them into new rules.
- Choose a clear two-word+ name for the replacement reference file (following `crew-members/coding-guardrails.md` § 5 Naming for Reach) and verify every internal cross-reference (`actions/<new-name>.md` → **Section**) passes `_dev/tests/shipped-package-reference-contract.sh`.
- Check `_dev/tests/instruction-reading-volume.py` carefully: its baseline comparison against `afbc8be3` tracks intentionally reworded/removed lines in `work.md` and `work-selection-reference.md`.

## Red-Green Proof

**RED prompt/case:** Run a repository search across `skills/`, `CLAUDE.md`, `docs/product-requirements/`, and `_dev/` (excluding changelogs, `docs/kb/`, `_dev/experiments/`, `_dev/reports/`, and `do-work/` records) for `--fan-out`, `--coordinate`, `fan-out-reference.md`, and `_dev/coordinated-runs`, plus check that `_dev/coordinated-runs/` and `skills/do-work/actions/fan-out-reference.md` exist today.

**Why RED now:** `_dev/coordinated-runs/` and `skills/do-work/actions/fan-out-reference.md` exist on disk, and `skills/do-work/SKILL.md`, `actions/work.md`, `actions/work-selection-reference.md`, `actions/session-handoff.md` (once renamed), and multiple companion docs actively document `--fan-out` and `--coordinate`.

**GREEN when:**
- `_dev/coordinated-runs/` and `skills/do-work/actions/fan-out-reference.md` are deleted.
- The new worktree reference file under `skills/do-work/actions/` exists and contains the kept per-REQ branch/worktree, merge, post-merge verification, cleanup, and "claim anywhere, one releaser" guidance with none of the deleted parallel-only sections.
- `skills/do-work/actions/session-handoff.md` remains present with its `--fan-out` and `--coordinate` parts removed.
- Walk through a plain run interrupted after the builder wrote its hand-back and before the merge. Following Step 6 with the stale manifest leads directly to merging the existing branch and checking the merged result. It starts no second build and records no builder time for the gap between sessions.
- Plain-text search across `skills/` (excluding Go files owned by REQ-851 and changelogs), `CLAUDE.md`, `docs/product-requirements/`, and `_dev/` (excluding historical `_dev/experiments/`, `_dev/reports/`, and lessons history) finds no live shipped reference to `--fan-out`, `--coordinate`, `fan-out-reference.md`, or `_dev/coordinated-runs/`.
- `_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/instruction-reading-volume.py` pass.

**Validation:** Inferred during capture (directly from the user's deletion scope and kept invariants).

## Required Lessons — Dropped for Budget

- `_dev/primes/lessons-action-files.md` — 10,000 tokens, `slugged: partial`; matches changing action routing, renaming/splitting a shipped action reference, and updating downstream readers. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-234/input.md` for complete verbatim input.
