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
write_set: [skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan_test.go, skills/do-work-board/tools/queue-kanban/verify.go]
claimed_at: 2026-12-03T23:00:48Z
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

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (27553 tokens, `slugged: partial`): matches `guard-on-one-entry-path`, `cross-module-fact-handoff` and `canonical-worktree-cleanup`. It is over the 2000-token budget and no targeted entry is legal for a partially slugged satellite. Read those family bullets by hand.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the maintainer chose "One combined request" for the two report-only leftovers of UR-200; see UR-203.*
