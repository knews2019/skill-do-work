---
id: REQ-782
title: 'claim holds a gate-deferred parent behind its repair, and the board reads hidden edits by the cleanup rule'
status: claimed
created_at: 2026-12-03T22:20:00Z
user_request: UR-203
related: [REQ-771, REQ-772]
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-kanban-board.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go, skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go, skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/verify_test.go]
claimed_at: 2026-12-03T23:00:48Z
dispatch_at: 2026-12-03T23:10:30Z
builder_handback_at: 2026-12-03T23:17:14Z
route: B
estimate:
  p50_active_minutes: 30
  confidence: medium
  basis:
  - Route B
  - 7-file write set
  - 1 new files
  - 2 subsystems involved
  - 6 acceptance criteria
  calculated_at: 2026-12-03T23:03:29Z
---
# Claim Holds a Gate-Deferred Parent Behind Its Repair, and the Board Reads Hidden Edits by the Cleanup Rule

## What

Two entry points still carry their own copy of a rule that UR-200 (simplifying queue-mode advance and cleanup) made shared. Make each one use the shared rule, so the copy disappears:

1. The standalone `claim` command lets `--provenance explicit-req` claim a `gate_deferred` parent whose repair is not done. `do-work run` selection already holds such a parent (REQ-771 (one scope rule for queue-mode advance), D-08: `dependenciesBinding := !explicit || gate_deferred`).
2. The Kanban board's dirt check (`worktreeHasUncommittedWork` in `skills/do-work-board/tools/queue-kanban/verify.go`) reads only `git status --porcelain`. It misses skip-worktree and assume-unchanged files, so the board can call a builder checkout clean while cleanup Pass 5 asks for consent (REQ-772 (cleanup decides hidden edits by index flag)).

## Detailed Requirements

- `claim` with `--provenance explicit-req` on a `gate_deferred` parent with an unmet dependency refuses with `CLAIM-DEPENDENCY-FAILED`, the same as a default claim. An explicit claim of a parent that is not gate-deferred keeps today's bypass (REQ-770 D-07 still holds).
- `claim` and selection decide "does this claim bind dependencies?" with one shared expression or function, not two copies.
- The board's dirt answer for a linked worktree matches cleanup's flag rule: a present or deleted file flagged assume-unchanged (`h`) or skip-worktree (`S`) counts as uncommitted work. A missing skip-worktree entry in a sparse checkout is not dirt.
- The board and the CLI are separate Go modules, so the board cannot import `internal/cleanup`. The builder picks how the board gets the one rule (for example calling the CLI, or a shared package both modules can import) and records the choice as a decision. A second hand-written copy of the flag rule needs a written reason and a test that fails when the two copies disagree.

## Constraints

- Fix by removing the copied rule, not by adding a third copy that happens to agree.
- Findings of the same family at other sites stay report only. This request closes the two named entry points and nothing wider. Review stays bounded to these two entry points.
- Keep `worktreeHasUncommittedWork`'s contract: an unanswered probe returns an error, never "clean".
- The board's owned worktree links stay not-dirt.
- Follow `_dev/primes/prime-kanban-board.md` for board versioning and build outputs.

## Red-Green Proof

- RED: a fixture REQ with `gate_deferred` and an unmet `depends_on` on its repair. `claim REQ-X --provenance explicit-req` succeeds today. GREEN: it refuses with `CLAIM-DEPENDENCY-FAILED`, and the REQ stays in `do-work/queue/`.
- RED: a linked builder worktree with `git update-index --assume-unchanged a.txt` and an edit to `a.txt`. The board's verify report calls the worktree clean today. GREEN: the report names the worktree as holding uncommitted work.
- Control: an explicit claim of a non-deferred parent with an unmet dependency still succeeds.
- Validation: Inferred during capture.

## Prior Implementation

- REQ-771 (one scope rule for queue-mode advance), archived at `do-work/archive/UR-200/`, release 0.335.4. Its D-08 made selection hold an explicitly named gate-deferred parent. Its Discovered Tasks recorded the `claim` gap as report only.
- REQ-772 (cleanup decides hidden edits by index flag), archived at `do-work/archive/UR-200/`, release 0.335.5. It added `cleanup.WorktreeDirtyPaths` (`internal/cleanup/worktree_lifecycle.go`) and shared it with the handoff survey. Its Discovered Tasks recorded the board's `verify.go` reader as report only.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (27553 tokens, `slugged: partial`): matches `guard-on-one-entry-path`, `cross-module-fact-handoff` and `canonical-worktree-cleanup`. The partial satellite is ineligible for a targeted frontmatter entry.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (9045 tokens, `slugged: partial`): matches `paired-predicate-drift` and `unknown-reads-as-clean`. The partial satellite is ineligible for a targeted frontmatter entry.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the maintainer chose "One combined request" for the two report-only leftovers of UR-200; see UR-203.*

## Triage

**Route: B** - Medium

**Reasoning:** Both regressions have clear acceptance criteria. The shared claim predicate and the board's module boundary need exploration before the builder can make the targeted changes.

**Planning:** Not required

## Decisions

- **D-01** (DECIDE & STATE) Put `DependenciesBinding(explicit bool) bool` on the existing typed `requestmodel.RequestRecord`. Both validators already consume that record. Move REQ-771's `!explicit || record.GateDeferredValue == "true"` into the method and keep each caller's provenance comparison and findings local.
- **D-02** (DECIDE & STATE) Use a board twin of the flag predicate pinned by a byte-identical Git fixture matrix in both modules, following REQ-777. Cleanup owns the rule. The board's standalone binary supports arbitrary consumer repositories and can run without an installed CLI launcher. A CLI subprocess would add a runtime and version dependency, and a shared import would change how the separately shipped Go modules build. The parity probe requires both modules to pass the same fixtures and rejects differing fixture bytes.
- **D-03** (DECIDE & STATE) Follow cleanup's exact split: present `h`, `S` or `s` is dirt even when unchanged, missing `h` is dirt, and missing `S` or `s` is a sparse gap. Match the Git tag case and use `Lstat`. Keep the existing status/owned-link path and only consult flags before answering clean. A failed index read returns an error naming the read and checkout.
- **D-04** (DECIDE & STATE) Fix the GREEN probe names now: `TestClaimExplicitGateDeferredParentWaitsForRepair`, `TestWorktreeDirtyPathsMatchesHiddenFlagFixture`, `TestVerifyMatchesHiddenFlagFixture` and `TestVerifyReportsUnreadableWorktreeIndexFlags`.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Read against main `07599cda`.

- `skills/do-work/tools/do-work-cli/internal/requeststate/state_commands.go:17–39` registers the command and leads to its planner. `internal/requeststate/state_plan.go:116–138` gates on provenance alone, so a deferred explicit claim skips graph validation. `internal/nextselection/next_selection.go:245–248,285–305` evaluates REQ-771 D-08 before the existing dependency exclusion switch. Both already operate on `internal/requestmodel/request_model.go:34,83,328`'s normalized `RequestRecord`. Move the binding predicate there and retain both diagnostic paths.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go:517–574` owns the worktree reader. `WorktreeDirtyPaths` filters owned links and wraps the status plus `ls-files -v -z` decision that the handoff survey already calls. The board's `skills/do-work-board/tools/queue-kanban/verify.go:1097–1146` can answer clean after status alone. Its classifier at `verify.go:1231–1239` already propagates an unanswered read and selects the uncommitted-work category when dirty.
- Test seams are `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go:65` for the established explicit control, `internal/requeststate/state_apply_test.go:21–39` for the claim command fixture, `internal/lifecycleadvance/run_scope_capacity_test.go:1246` for the existing selection hold, and `internal/cleanup/worktree_lifecycle_test.go:21–76,290–345` for real linked fixtures. Board `verify_test.go:862,936,1074` demonstrates dirty, clean and unanswered finished-worktree outcomes.
- The board prime documents direct binary use against arbitrary consumer roots at `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md:27`. Both modules build independently. D-02 preserves this contract and the board's counted write surfaces.
- Consulted the lessons index. Read the relevant bullets manually from both dropped satellites. The primary lessons are to share the claim predicate at the typed record, pin the portable board's rule against the canonical reader, and distinguish an unanswered worktree probe from a clean one. Read the archived Lessons Learned for REQ-505, REQ-658, REQ-693, REQ-771 and REQ-772. The claim test exercises the real handler, the Scope uses backticked paths, and the board test reaches the finished merged worktree classification with real Git flags.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (modify) — own the dependency binding predicate.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modify) — replace the selector's inline predicate.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (modify) — use the same predicate before claim dependency validation.
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go` (modify) — exercise the explicit deferred claim refusal and controls.
- `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go` (new) — run the shared Git fixture against the canonical reader.
- `skills/do-work-board/tools/queue-kanban/verify.go` (modify) — consult hidden flags before returning clean.
- `skills/do-work-board/tools/queue-kanban/verify_test.go` (modify) — pin board reporting, shared flag fixtures and unreadable index results.

**Files I will NOT touch:** Cleanup production code, board allocator and rendering files, dependency graph, and release files.

**Acceptance criteria (restated from REQ):**

- [ ] An explicit claim of a deferred parent held by an unmet repair returns `CLAIM-DEPENDENCY-FAILED` and leaves the parent queued.
- [ ] The default claim remains gated. Explicit non-deferred claims retain the bypass, and a deferred parent becomes claimable after its repair is satisfied.
- [ ] Selection and claim read one typed dependency-binding predicate.
- [ ] The board reports flagged hidden edits and deletions as uncommitted work, with the cleanup sparse-gap control.
- [ ] Owned links on their own stay clean. An unreadable probe stays unknown and is never offered as mechanically fixable.
- [ ] The focused parity probe checks byte-identical fixtures and requires both actual readers to pass them.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `3c16a3f6` (main HEAD; includes the REQ-777 merge `57c4ac71`, which its integrator is gating now); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-782-preflight-probe.sh`: ten existing claim, cleanup and board tests); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (164s) at `792bc570` (REQ-775's final merge), from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off). HEAD moved after that gate by REQ-775's finalization, run records and REQ-777's merge; REQ-777's integrator gates that revision itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*
