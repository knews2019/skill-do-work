# REQ-850 hand-back

Route C. The serial isolation and hand-back instructions are in place, the parallel guides and helpers are gone, and the focused verification passed. The implementation is ready for the integrator.

## Commits

- `274f46df8f75831bd6a17fb3232855da2eb10edd` — [REQ-850] Remove parallel run instructions.
- Branch `t3/delete-parallel-doc-instructions`. Worktree `/Users/t2/.t3/worktrees/skill-do-work2/t3-670649b4-8f856a739a879b72`. Base `5d7c22adc0d09dd373bf6006382f2bdf75eaf9e9`. Builder worktree clean at hand-back.

## Files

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

## Scope changes

Fixed live references found in the status guide, recovery action, and board and CLI lessons. The declared Scope and `write_set` were updated before those edits. The diff matches all 52 declared paths, counting both sides of the rename. The four Go files change comments only. REQ-851 owns the executable CLI flag deletion.

## Red-green evidence

The base had the obsolete guides, reference and live routes. The pre-change search captured their matches, and the GREEN probe refused the base at the removed-directory check. This maintenance request uses the existing contracts and a serial procedure walkthrough.

- The shipped reference contract resolved source and installed citations. The final sweep found no live old paths, option instructions, delegated integration, wave-end routing or capacity findings outside the CLI files reserved for REQ-851. Dated lessons, archived records and historical surfaces were kept.
- Walked a `working` manifest row whose exact hand-back path survived a stop before merge. Step 6 reconciles the active evaluation attempt first, then reaches merge with 0 dispatches and 0 new builder-work rows. Existing stamps are preserved. An absent hand-back stamp is filled once, including when the prior session stopped before recording timing.
- Walked a live retry with first dispatch T1 and accepted attempt T2. It retains T1, holds T2 and records the fresh hand-back once before merge with T2 as its start. Dispatch rejected before acceptance adds no stamp. A later discovery never replays timing.
- Traced the three-dot queue guard before the no-ff merge, seams inside the merge, first pre and latest merge hash through qualification and review, integration stamp after merge, merged-state verification before typed finalization, and cleanup gated on clean merged state.

## Verification

- Serialized main-tree pre-flight recorded through canonical `advance REQ-850` at `79d00558635b5270538a5d8ba33a87ded3b32f32`. All six focused tests passed. The existing full-gate record at `3838e82c6a1d91866ff1f57a3bf865bb5492ddb8` was stale for that revision, so there is no matched full-gate baseline revision.
- `bash _dev/tests/shipped-package-reference-contract.sh` and `python3 _dev/tests/instruction-reading-volume.py` passed. The combined run probe passed in 2.7 seconds. The reference contract’s initial run exposed stale citations that were fixed and rechecked.
- The focused CLI worktree tests passed in 6.1 seconds. The full cleanup package reached its 40-second test budget in a stale-run transaction test, then passed in 53.6 seconds with a 90-second budget.
- The CLI timing package, handoff survey tests, and append-only stamp test passed. The focused board activity, overlap and verify tests passed in 16.4 seconds.
- The quiet-grep audit, Bash syntax checks, `gofmt -l` and `git diff --check` passed. No debug or build artifacts are present. All implementation checks ran in the T3 checkout. Logs and the detailed restart walkthrough are in private scratch at `/tmp/do-work-coordinated-20261207/build-REQ-850`.
- Board prime applied. The schema/parser and overlap behavior remain aligned, no board assets or build outputs changed, and the suite version and release notes belong to integration.

## P-A-U

- [x] **[PLAN]** Route C plan, exploration, scope mirror and serialized pre-flight are recorded in the request.
- [x] **[APPLY]** Implementation and both contract updates committed on the prepared branch.
- [x] **[UNIFY]** Reviewed the diff and the per-file checks above. Verified scoped evidence, retained paths and headings, comment-only Go changes, and a clean builder checkout.

## Decisions

- Preserved the exact baseline replay outside enumerated affected lines. The pinned baseline was already stale on five lines changed by the ordinary pre-flight, stopped-lane and retry requests, so those exact lines were accounted for too.
- Kept the gate evidence contract when verification actually runs in a detached worktree. The accepted evidence remains tied to the latest request merge and the exact gate argv.
- Kept the recovery and simple-run actions pointed at the selection reference’s live Input section. Repointed current references in the shipped lessons and preserved their incident history.

## Discovered Tasks

None. The remaining executable CLI work is already queued as REQ-851.

## Integration seams

The read-only three-way preview against main `79d00558635b5270538a5d8ba33a87ded3b32f32` found one common implementation path, `docs/product-requirements/work-pipeline.md`. REQ-842’s intro and retirement hunks are disjoint from this request’s continuation hunk and previewed without conflict.

For this run’s guide cutover, the prepared report records the direct wrapper replacement for the deleted helpers. Keep the existing run artifacts and use `skills/do-work/tools/do-work-cli.sh` with the intended repository root. Read the current integration procedure before merging the guide deletion. The repository gate, merged-result evidence, finalization and release are integrator-owned.

## Proposed CHANGELOG entry

**Serial worktree instructions**

An installed copy routes each request through an isolated branch or worktree and a verified hand-back merge. Work can resume from a completed hand-back without rerunning the builder or adding timing for the gap between sessions.

## Proposed lesson

- When deleting a dispatch mode, walk both a fresh builder return and a hand-back discovered after a restart. Only the live return has an end time suitable for recording builder work.

## Lessons read

- The required release lesson family `canonical-link-outlives-its-target` informed both incoming and in-file reference checks.
- Consulted relevant action-file and shell-command lesson passages and the archived lessons for REQ-849, REQ-846, REQ-845, REQ-833, REQ-802, REQ-803 and REQ-787. The indexed broad action-file satellite was dropped from the mandatory claim-time set under the existing budget.
