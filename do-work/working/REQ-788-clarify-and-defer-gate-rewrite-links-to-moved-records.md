---
id: REQ-788
title: 'Clarify answers and the defer gate rewrite links to the records they move'
status: claimed
created_at: 2026-12-04T10:30:02Z
user_request: UR-207
related: [REQ-789]
batch: req-785-link-rewrite-gaps
domain: backend
suggested_spec: bug-fix
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md#canonical-link-outlives-its-target]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
write_set: [skills/do-work/tools/do-work-cli/internal/publication/answer.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go, skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go, skills/do-work/tools/do-work-cli/internal/markdownlinks/markdown_links.go, skills/do-work/tools/do-work-cli/internal/publication/answer_test.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go]
claimed_at: 2026-12-04T10:34:29Z
---
# Clarify Answers and the Defer Gate Rewrite Links to the Records They Move

## What
REQ-785 (lifecycle moves rewrite links to the moved records, 0.335.18) made every request-state move repoint links in the same commit. Three movers in the publication package still move tracked `do-work/` records without that rewrite, so a tracked document that links a moved record keeps a dead link. Every code path that moves a tracked record must plan the same link rewrite, through one shared planner.

## Context
Verified at capture against `main` at `e34cd856`:

- `skills/do-work/tools/do-work-cli/internal/publication/answer.go:400`: a clarify answer that finishes a REQ moves it to its archive path (`MutationMove`, request path to destination path).
- `skills/do-work/tools/do-work-cli/internal/publication/answer.go:988`: `appendUserRequestClosure` moves every file of `do-work/user-requests/UR-NNN/` to `do-work/archive/UR-NNN/` when the answer closes the UR.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go:200`: the defer gate moves the parent REQ from `do-work/working/` back to `do-work/queue/`.
- None of the three calls `markdownlinks`. A search for `MutationMove`, `os.Rename` and `git mv` across `skills/*/tools` found no other mover of a tracked record: request-state moves already go through `planLinkRewrites` (`internal/requeststate/state_plan.go:493`), and cleanup and retire already call `markdownlinks.RewriteTargets`. Other `os.Rename` calls are atomic temp-file replaces, not record moves.
- The full lifecycle behavior lives in `planLinkRewrites` (`state_plan.go:493-565`): list tracked `*.md` outside `do-work/`, rewrite relative and first-party blob links with `markdownlinks.RewriteTargets`, refresh the `do-work/lessons-index.md` Tokens cell of each rewritten satellite, and refuse `LINK-REWRITE-BLOCKED` naming each dirty or unreadable document. The publication package does not import `requeststate`, and `requeststate` does not import `publication`, so either can host a shared planner without an import cycle.

## Detailed Requirements
- Key the rule on the condition "the plan moves a tracked file", not on a list of commands. Any publication plan that holds a `MutationMove` plans the link rewrite from its moves, the same way `planLinkRewrites` builds its move map.
- Use one planner. Lift the document scan, rewrite, lessons-index refresh and dirty check out of `requeststate` into one shared function (for example in `internal/markdownlinks` or a small sibling), and call it from request-state planning and from publication planning. Do not copy the scan into the publication package.
- Each rewritten document and the refreshed index join the publication plan as replace mutations with their expected bytes, so the answer or defer-gate commit carries them in the same commit as the move.
- A dirty or unreadable document that needs the rewrite refuses `LINK-REWRITE-BLOCKED` before any write, and the refusal names each such path (publication refusals already carry `Paths` into the finding's `affected_paths` at `publication_commands.go:457`).
- Record bodies under `do-work/` are never edited, the same exclusion `planLinkRewrites` uses.

## Constraints
- Do not widen scope to retire's stale lessons-index tokens (REQ-785 builder note D-04). The maintainer did not select that finding.
- REQ-789 (closing finalization names, and accepts, dirt it will commit) depends on this REQ, because both work on the shared link-rewrite planner.

## Red-Green Proof
**RED prompt/case:** In a temporary Git repository, commit `docs/notes.md` linking `../do-work/user-requests/UR-001/input.md` and a queued REQ, then publish a clarify answer that archives the last REQ and closes UR-001. Separately, commit a document linking a `do-work/working/REQ-NNN-*.md` parent and run the defer gate.
**Why RED now:** the publication plans hold only the moves, so `docs/notes.md` still links the old paths after the commit.
**GREEN when:** new tests in `internal/publication/answer_test.go` and `internal/publication/defer_gate_test.go` show the document rewritten to `do-work/archive/UR-001/...` (and to the queue path for the defer gate) inside the same plan and commit, a dirty linking document refuses `LINK-REWRITE-BLOCKED` with its path in `affected_paths` and changes nothing, and a search finds one link-rewrite planner called from both packages.
**Validation:** Inferred during capture

## Builder Guidance
- Capture decision (one planner): the maintainer's guidance asks for "one rewriter". `RewriteTargets` is already the one rewriter, so the remaining duplication risk is the planner around it. Capture reads the intent as one planner.
- Capture decision (ordering): `capture-reference.md` says shared files alone never imply `depends_on`. The coordinator explicitly asked to chain REQs that touch the same files, which counts as an explicitly requested serial order. This REQ goes first because REQ-789 builds on the planner this REQ moves.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 28933 tokens, `slugged: partial` so it cannot be narrowed — matched family `guard-on-one-entry-path` (a rule added on one entry path and missed on another, the exact shape of this gap).
- `_dev/primes/lessons-shell-commands.md` — 9341 tokens, `slugged: partial` — matched family `guard-on-one-entry-path`.

## Full Context
See `do-work/user-requests/UR-207/input.md` for complete verbatim input. Source evidence: `do-work/runs/work-2026-12-04-091316/REQ-785-review.md` (F1) and `do-work/archive/UR-205/REQ-785-ur-closure-rewrites-links-to-moved-records.md` (`## Review`, F1).

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: F1: clarify's UR closure and defer-gate (`internal/publication/answer.go:400,988`, `defer_gate.go:200`) move records without the rewriter.*
