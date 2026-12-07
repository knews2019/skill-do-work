---
id: REQ-850
title: 'Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides'
status: claimed
route: C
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
write_set: [CLAUDE.md, docs/product-requirements/work-pipeline.md, _dev/tests/instruction-reading-volume.py, _dev/tests/shipped-package-reference-contract.sh, skills/do-work/SKILL.md, skills/do-work/actions/fan-out-reference.md, skills/do-work/actions/worktree-isolation-reference.md, skills/do-work/actions/work.md, skills/do-work/actions/work-selection-reference.md, skills/do-work/actions/work-reference.md, skills/do-work/actions/work-exploration-reference.md, skills/do-work/actions/work-implementation-reference.md, skills/do-work/actions/work-testing-reference.md, skills/do-work/actions/work-review-reference.md, skills/do-work/actions/work-finalization-reference.md, skills/do-work/actions/status.md, skills/do-work/actions/cleanup.md, skills/do-work/actions/capture.md, skills/do-work/actions/capture-reference.md, skills/do-work/actions/review-work.md, skills/do-work/actions/run-simple-reqs.md, skills/do-work/actions/session-handoff.md, skills/do-work/crew-members/background-agents.md, skills/do-work/crew-members/clear-questions.md, skills/do-work/docs/work-guide.md, skills/do-work/docs/standing-preferences.md, skills/do-work/docs/status-guide.md, skills/do-work-knowledge/crew-members/background-agents.md, skills/do-work-knowledge/crew-members/clear-questions.md, skills/do-work-toolbox/crew-members/background-agents.md, skills/do-work-toolbox/crew-members/clear-questions.md, skills/do-work-board/actions/board.md, skills/do-work-board/docs/board-guide.md, skills/do-work-board/tools/queue-kanban/activity_correlation.go, skills/do-work-board/tools/queue-kanban/model.go, skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go, _dev/coordinated-runs/DISPATCH-PROMPTS.md, _dev/coordinated-runs/INTEGRATOR-GUIDE.md, _dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md, _dev/coordinated-runs/PREDISPATCH-GUIDE.md, _dev/coordinated-runs/helpers/add-lesson.py, _dev/coordinated-runs/helpers/dw.sh, _dev/coordinated-runs/helpers/gate.sh, _dev/coordinated-runs/helpers/heavy.sh, _dev/coordinated-runs/helpers/insert-section.py, _dev/coordinated-runs/helpers/pau.py, _dev/coordinated-runs/helpers/prep-payloads.py, _dev/coordinated-runs/helpers/set-estimate.py, skills/do-work/actions/run-with-recovery.md, skills/do-work/tools/do-work-cli/lessons-do-work-cli.md, skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md]
batch: delete-parallel-modes
claimed_at: 2026-12-07T21:02:47Z
planning_at: 2026-12-07T21:05:24Z
dispatch_at: 2026-12-07T21:03:15Z
builder_handback_at: 2026-12-07T21:18:04Z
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
- [x] **[PLAN]:** Keep worktree isolation as the serial default; move live and resumed hand-back timing into existing Step 6; remove obsolete routing, guidance, and citations; verify the retained merge and restart flow and both documentation contracts.
- [x] **[APPLY]:** Removed the guides and parallel instructions, moved the serial rules and Step 6 timing into their current references, and repaired the live citations. All 52 paths, counting both sides of the rename, match the declared scope.
- [x] **[UNIFY]:** Reviewed all 52 scoped paths and checked both documentation contracts, the serial interruption walk, focused Go tests, shell audit and formatting. The hand-back lists each path reviewed, the tests, and the verification retry.

## Full Context

See `do-work/user-requests/UR-234/input.md` for complete verbatim input.

## Triage

**Route C — Full Pipeline.** The deletion crosses routing, worktree restart instructions, sibling documentation and comments, and two maintainer contracts. Plan the retained serial workflow before changing its entry points.

## Plan

1. Delete the coordinator guides and helpers. Rename the isolation reference, keeping the per-request branch and merge protocol, serial run artifacts, and mid-run user messages. Move timing into the existing Step 6 branches for live return and late discovery.
2. Remove the obsolete arguments and integration shape from the action router, procedure, handoff, companion docs, and downstream citations. Keep queue continuation and review contracts and the board’s display-only overlaps.
3. Narrow the reading-volume replay exceptions to the affected baseline lines and update the section-citation fixture. Run both contracts, the stale-reference sweep, the serial interruption walk, and the focused Go suites for the comment-only packages.

*Validated against the request’s six acceptance checks. The captured estimate is already frozen; the lifecycle classifier advanced to planning without recalculation.*

## Exploration

- `skills/do-work/actions/fan-out-reference.md:7` owns serial isolation and merge. Its sections at lines 107, 132, 189, and 209 are the deletion targets; the Run directory and Mid-Run Messages sections serve serial run artifacts and messages.
- `skills/do-work/actions/work-implementation-reference.md:25` already reconciles the active evaluation attempt before the hand-back test. Preserve that order and the merge at line 54.
- `skills/do-work/actions/work-selection-reference.md:92` and `skills/do-work/actions/work-finalization-reference.md:21` own current scope and continuation replay. `skills/do-work/actions/session-handoff.md:40` retains REQ-849’s checkout survey.
- `skills/do-work/actions/work-reference.md:328` owns the serial retry, and line 365 owns late gate attribution. `skills/do-work-board/tools/queue-kanban/model.go:2030` derives display-only overlap.
- `_dev/tests/instruction-reading-volume.py:134` replays the baseline against current procedures. `_dev/tests/shipped-package-reference-contract.sh:1000` pins arrow-chain parsing.
- Consulted the release link lesson by family. Historical action-file lessons exceed the mechanical budget; relevant archive lessons from REQ-849, REQ-846, REQ-845, REQ-833, REQ-802, REQ-803, and REQ-787 informed the plan.

## Scope

**Files I will touch:**
- `CLAUDE.md` — remove obsolete instruction or update its retained citation
- `docs/product-requirements/work-pipeline.md` — remove obsolete instruction or update its retained citation
- `_dev/tests/instruction-reading-volume.py` — update the existing documentation contract
- `_dev/tests/shipped-package-reference-contract.sh` — update the existing documentation contract
- `skills/do-work/SKILL.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/fan-out-reference.md` — delete obsolete instruction machinery
- `skills/do-work/actions/worktree-isolation-reference.md` — retain the serial branch, merge and cleanup reference
- `skills/do-work/actions/work.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-selection-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-exploration-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-implementation-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-testing-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-review-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/work-finalization-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/status.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/cleanup.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/capture.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/capture-reference.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/review-work.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/run-simple-reqs.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/actions/session-handoff.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/crew-members/background-agents.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/crew-members/clear-questions.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/docs/work-guide.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/docs/standing-preferences.md` — remove obsolete instruction or update its retained citation
- `skills/do-work/docs/status-guide.md` — remove the retired lock example and preserve ordinary run-local process reporting
- `skills/do-work-knowledge/crew-members/background-agents.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-knowledge/crew-members/clear-questions.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-toolbox/crew-members/background-agents.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-toolbox/crew-members/clear-questions.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-board/actions/board.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-board/docs/board-guide.md` — remove obsolete instruction or update its retained citation
- `skills/do-work-board/tools/queue-kanban/activity_correlation.go` — remove obsolete instruction or update its retained citation
- `skills/do-work-board/tools/queue-kanban/model.go` — remove obsolete instruction or update its retained citation
- `skills/do-work-board/tools/queue-kanban/verify.go` — remove obsolete instruction or update its retained citation
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` — remove obsolete instruction or update its retained citation
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` — delete obsolete instruction machinery
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` — delete obsolete instruction machinery
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` — delete obsolete instruction machinery
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/add-lesson.py` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/dw.sh` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/gate.sh` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/heavy.sh` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/insert-section.py` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/pau.py` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/prep-payloads.py` — delete obsolete instruction machinery
- `_dev/coordinated-runs/helpers/set-estimate.py` — delete obsolete instruction machinery
- `skills/do-work/actions/run-with-recovery.md` — repoint input validation and usage to the current selection reference
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — repair the live cleanup citation while keeping the historical lesson
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — point the display-only overlap lesson at its retained contract

**Acceptance criteria:**
- [x] Obsolete guides, helpers, routing options, and four reference sections are gone.
- [x] Worktree isolation, one releaser, and merge-through-cleanup flow remain.
- [x] Session handoff retains the survey, queue constraints, and durable restart prompt.
- [x] Late hand-back discovery goes directly to merge and adds no builder timing; live return uses this attempt’s accepted start.
- [x] Live-source sweep finds no old paths or option instructions, with CLI removal tracked by REQ-851.
- [x] Shipped-reference and reading-volume contracts pass.

## Pre-Flight

**Git:** The focused baseline ran in the main checkout during REQ-842 integration. The serialized advance observed `79d00558635b5270538a5d8ba33a87ded3b32f32`; concurrent main-tree changes are outside this checkout’s implementation.
**Tests baseline:** Six focused worktree, activity, and board tests passed. The pre-flight gate was satisfied and recorded the test baseline under lock. The cached full-gate record did not match the observed revision, so there is no matched full-gate baseline revision.
**Dependencies:** Go and Bash were available and the focused probes launched.

*Checked by work action (plan-and-build agent)*

## Decisions

- **D-01 (DECIDE & STATE)** — Retain and test existing action contracts. The reading-volume replay will name exact lines of its pinned revision for the obsolete rules and the already-landed retry and stopped-lane wording changes.
- **D-02 (DECIDE & STATE)** — Retain the core cross-checkout gate evidence path when a gate actually ran in a detached worktree. Remove the dispatch-mode requirement and keep the evidence tied to the latest merge.
- **D-03 (DECIDE & STATE)** — The shipped citation checker requires repairing live references from recovery and shipped lessons. Keep the dated incident details.
