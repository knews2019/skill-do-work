---
id: REQ-850
title: 'Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides'
status: completed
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
integration_at: 2026-12-07T21:18:11Z
review_at: 2026-12-07T21:23:51Z
kb_status: pending
commit: 761b8b8b48c07d588b666ca5f68f93bee1c3db1b
heavy_verified_at: 2026-12-07T21:28:04Z
heavy_verified_revision: 761b8b8b48c07d588b666ca5f68f93bee1c3db1b
completed_at: 2026-12-07T21:28:04Z
release_at: 2026-12-07T21:28:04Z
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

## Implementation Summary

**Files changed:**
- `CLAUDE.md` (modified) — removed the maintainer run-guide pointer.
- `_dev/coordinated-runs/DISPATCH-PROMPTS.md` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/INTEGRATOR-GUIDE.md` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/PLAN-AND-BUILD-GUIDE.md` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/PREDISPATCH-GUIDE.md` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/add-lesson.py` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/dw.sh` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/gate.sh` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/heavy.sh` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/insert-section.py` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/pau.py` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/prep-payloads.py` (deleted) — retired maintainer run machinery.
- `_dev/coordinated-runs/helpers/set-estimate.py` (deleted) — retired maintainer run machinery.
- `_dev/tests/instruction-reading-volume.py` (modified) — kept exact replay with narrowly scoped pinned-line allowances.
- `_dev/tests/shipped-package-reference-contract.sh` (modified) — kept the section-chain parser fixture with surviving headings.
- `docs/product-requirements/work-pipeline.md` (modified) — documented scoped continuation and serial recovery.
- `skills/do-work-board/actions/board.md` (modified) — confirmed overlap remains display-only.
- `skills/do-work-board/docs/board-guide.md` (modified) — removed the obsolete scheduling gloss.
- `skills/do-work-board/tools/queue-kanban/activity_correlation.go` (modified) — verified comment-only update.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (modified) — repointed the live annotation contract.
- `skills/do-work-board/tools/queue-kanban/model.go` (modified) — verified comment-only update.
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified) — verified comment-only update.
- `skills/do-work-knowledge/crew-members/background-agents.md` (modified) — kept general background work and repointed serial isolation.
- `skills/do-work-knowledge/crew-members/clear-questions.md` (modified) — kept durable answers and general background findings.
- `skills/do-work-toolbox/crew-members/background-agents.md` (modified) — kept general background work and repointed serial isolation.
- `skills/do-work-toolbox/crew-members/clear-questions.md` (modified) — kept durable answers and general background findings.
- `skills/do-work/SKILL.md` (modified) — removed obsolete command hints and triggers.
- `skills/do-work/actions/capture-reference.md` (modified) — kept the board-only meaning of write_set.
- `skills/do-work/actions/capture.md` (modified) — repointed mid-run routing.
- `skills/do-work/actions/cleanup.md` (modified) — checked terminal-state and run artifact cleanup wording.
- `skills/do-work/actions/fan-out-reference.md` (deleted) — removed the former reference path and obsolete sections.
- `skills/do-work/actions/review-work.md` (modified) — kept the ordinary restatement sweep and merge-aware diff.
- `skills/do-work/actions/run-simple-reqs.md` (modified) — kept selector filtering and handed off explicit REQ IDs.
- `skills/do-work/actions/run-with-recovery.md` (modified) — repointed argument validation to the owning selection procedure.
- `skills/do-work/actions/session-handoff.md` (modified) — checked retained survey, queue state, restart ordering and two-section prompt.
- `skills/do-work/actions/status.md` (modified) — kept generic process-owned lock advice.
- `skills/do-work/actions/work-exploration-reference.md` (modified) — kept the display-only scope mirror.
- `skills/do-work/actions/work-finalization-reference.md` (modified) — kept scoped replay and typed run exit.
- `skills/do-work/actions/work-implementation-reference.md` (modified) — walked Step 6 late discovery, live timing and merge ordering.
- `skills/do-work/actions/work-reference.md` (modified) — checked one releaser, display-only write set, late attribution and hand-back readers.
- `skills/do-work/actions/work-review-reference.md` (modified) — kept the per-REQ merge range in review.
- `skills/do-work/actions/work-selection-reference.md` (modified) — checked serial selection, continued scope, typed wait and review inputs.
- `skills/do-work/actions/work-testing-reference.md` (modified) — kept the gate retry and verified-result attribution.
- `skills/do-work/actions/work.md` (modified) — kept serial routing, worktree isolation and mid-run handling.
- `skills/do-work/actions/worktree-isolation-reference.md` (new) — kept isolation, merge range, both cleanup paths, run artifacts and messages.
- `skills/do-work/crew-members/background-agents.md` (modified) — kept general background work and repointed serial isolation.
- `skills/do-work/crew-members/clear-questions.md` (modified) — kept durable answers and general background findings.
- `skills/do-work/docs/standing-preferences.md` (modified) — removed the obsolete coordinator entry.
- `skills/do-work/docs/status-guide.md` (modified) — aligned generic lock advice with the status action.
- `skills/do-work/docs/work-guide.md` (modified) — kept cross-checkout ownership, depth scoping and impact filtering.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` (modified) — verified comment-only update.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified) — repointed the live cleanup citation.

**What was done:** Removed the parallel runner guides and shipped instructions. Moved serial isolation, merge and restart rules to their current references and updated both documentation contracts.

## Decisions

- **D-01 (DECIDE & STATE)** — Retain and test existing action contracts. The reading-volume replay will name exact lines of its pinned revision for the obsolete rules and the already-landed retry and stopped-lane wording changes.
- **D-02 (DECIDE & STATE)** — Retain the core cross-checkout gate evidence path when a gate actually ran in a detached worktree. Remove the dispatch-mode requirement and keep the evidence tied to the latest merge.
- **D-03 (DECIDE & STATE)** — The shipped citation checker requires repairing live references from recovery and shipped lessons. Keep the dated incident details.

*(From the builder hand-back.)*

- Preserved the exact baseline replay outside enumerated affected lines. The pinned baseline was already stale on five lines changed by the ordinary pre-flight, stopped-lane and retry requests, so those exact lines were accounted for too.
- Kept the gate evidence contract when verification actually runs in a detached worktree. The accepted evidence remains tied to the latest request merge and the exact gate argv.
- Kept the recovery and simple-run actions pointed at the selection reference’s live Input section. Repointed current references in the shipped lessons and preserved their incident history.

## Discovered Tasks

*(From the builder hand-back.)*

None. The remaining executable CLI work is already queued as REQ-851.

## Qualification

- Canonical qualification and scope comparison returned satisfied for `ec1b3491c4b1ab0b5bc4b83fe9e560bd4a4c0f2b..761b8b8b48c07d588b666ca5f68f93bee1c3db1b`. The deletion advisory refers to Git’s detected rename from `fan-out-reference.md` to `worktree-isolation-reference.md`. The old path is absent, the new path exists, and the 52 paths obtained with rename detection disabled exactly match both Scope and `write_set`.
- The maintainer guides, helpers, router hints, four retired sections, and live cross-references were removed or updated. The retained isolation reference covers the sole release owner, the pre-merge queue guard, both range endpoints, merged-result verification, both cleanup paths, and mid-run messaging. The board keeps overlap display-only, and the four Go diffs are comments. Executable compatibility flags belong to REQ-851.
- Walked Step 6 from a still-working manifest row with a surviving hand-back. Evaluation attempts reconcile first, the exact receipt advances directly to merge, and a late discovery adds zero dispatches and zero builder timing events. Present stamps survive. A live return uses the accepted attempt time T2 exactly once while preserving the original dispatch stamp T1. A rejected launch adds no stamp. This integration used the late-receipt path.
- Session handoff retains the checkout survey, durable queue constraints and direct continuations, authorized continuous replay, and committed two-section restart prompt. Both documentation contracts retain their parser and baseline replay checks. The merge matches the builder patch under stable patch ID `b677069c435276970a825eedc6eac561bd3c2423`, and the earlier retirement changes in the work-pipeline requirements remain present. `git diff --check` passed.

## Testing

**Repository gate.** `bash _dev/tests/maintainer-verify.sh` exited 0 in 119s at `761b8b8b48c07d588b666ca5f68f93bee1c3db1b` in the detached gate checkout. Contract regressions, 448 board Go tests and 1,173 CLI Go tests passed within their file budgets. The canonical CLI recorded the direct green result from that checkout and `advance` consumed an exact revision and argv match.

**Gate retry.** The first full run exited 1 in 42s. The isolated `go test -count=1 -run '^TestWriteFileAtomicallyPreservesCompleteMode$' -v ./...` also exited 1 in the board module. Both used a temporary directory that inherited group `wheel`, and the setgid fixture reported mode 0640 instead of 2640. The isolated run returned 0 after assigning the scratch directory to `staff`. The identical full command then passed at the same revision.

**Focused probe.** `advance` ran `REQ-850-probe.sh` against the merged integration checkout with exit 0. It verified that the retired directory and reference were absent, retained isolation headings and session handoff were present, and both documentation contracts passed. The old directory and old reference exist at the builder base, so the removal probe rejects the base at its initial check.

**Existing tests updated.** The reading-volume contract limits its pinned-line exceptions to intentional changes. The shipped-package reference contract still tests chained heading references and now uses a retained heading pair.

**Heavy verification plan**

- Base revision `ec1b3491c4b1ab0b5bc4b83fe9e560bd4a4c0f2b`
- Target revision `761b8b8b48c07d588b666ca5f68f93bee1c3db1b`

The planner selected all lanes because its coverage map did not classify the eight deleted maintainer helper scripts.

- `queue-kanban-javascript` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`.
- `queue-kanban-browser` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`.
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`.

## Review

**Approve (98%)** | 2026-12-07T21:23:51Z

Independent Gemini review inspected builder tip `274f46df8f75831bd6a17fb3232855da2eb10edd`. The integrator compared both patches with rename detection disabled and verified the merged edits match exactly, with hunk offsets and blob IDs excluded. The merge retains the earlier retirement changes in the work-pipeline requirements. The reviewer checked all 27 incoming references, the baseline exceptions, the serial entry paths and restart timing, and the comment-only Go diffs. The pinned gate and focused probe complete the review’s requested integration checks.

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

- `skills/do-work/actions/session-handoff.md:86` jumps from Step 4 to Step 6 after the parallelism section was removed. Verified the gap and found no live cross-reference that depends on the number. `impact-negligible` → report only

**Follow-ups created.** None (1 finding report only).

## Heavy Verification Plan

- Base revision `ec1b3491c4b1ab0b5bc4b83fe9e560bd4a4c0f2b`
- Target revision `761b8b8b48c07d588b666ca5f68f93bee1c3db1b`

The planner selected all lanes because its coverage map did not classify the eight deleted maintainer helper scripts.

- `queue-kanban-javascript` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`.
- `queue-kanban-browser` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`.
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`.

## Heavy Verification Result

- Target revision `761b8b8b48c07d588b666ca5f68f93bee1c3db1b`
- Execution revision `761b8b8b48c07d588b666ca5f68f93bee1c3db1b`

- `queue-kanban-javascript` executed, exit 0, 5s.
- `queue-kanban-browser` executed, exit 0, 43s.
- `do-work-cli-integrations` executed, exit 0, 82s.
- `staged-skills` executed, exit 0, 31s.
- `updater` executed, exit 0, 69s.
- `installer` executed, exit 0, 34s.

## Lessons Learned

**What worked.** The preserved hand-back took integration directly to merge. The original dispatch stamp survived and no builder timing event was recorded for the wait.

**What did not work.** Creating scratch under the existing temporary parent inherited its `wheel` group. A staff-group scratch directory restored the setgid test, and the full gate passed on retry.

**Worth knowing.** A hand-back proves the build returned. The live return supplies the observed end instant needed to measure builder time.

## Orientation

[MAP CHANGED] The serial worktree lifecycle now lives in `worktree-isolation-reference.md`. Step 6 of the implementation reference owns both resumed and live hand-backs, and `session-handoff` preserves the worktree survey and queue continuation.

## Timing

Observed 2026-12-07T21:03:57Z to 2026-12-07T21:27:44Z: 23m 47s total, 13m 21s attributed across 6 events, 10m 26s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 6m 46s | 2 |
| exploration-preflight | 4m 21s | 1 |
| planning | 2m 06s | 1 |
| handback-merge | 8s | 1 |
| review | 0s | 1 |

Slowest stage: exploration-preflight / map references and record focused preflight, 4m 21s, outcome success.
Slowest command: verification-gate / heavy drain, 4m 29s, exit 0, .
