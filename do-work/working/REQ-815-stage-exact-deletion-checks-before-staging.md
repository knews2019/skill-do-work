---
id: REQ-815
title: 'stage-exact-deletion checks the path before it stages anything'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
route: A
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go, skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:55:08Z
  basis:
    - Route A
    - 3-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-05T10:52:35Z
dispatch_at: 2026-12-05T10:52:54Z
builder_handback_at: 2026-12-05T12:04:49Z
---
# Stage-exact-deletion Checks the Path Before it Stages Anything
## What
A real `stage-exact-deletion` run calls `git add -u -- <path>` first and checks the result afterwards (`internal/corehelpers/git_helpers.go`, near lines 134-140). When the path is a modified file or a folder, Git stages that content, the command reports `DELETION-STAGE-VERIFY-FAILED`, and the staged content stays. Only `--dry-run` checks first.
## Requirements
- The real run checks `exactWorktreeDeletion` before `git add`. A path that is not one exact unstaged tracked deletion is refused with the index unchanged.
- The real run stages with a command that can only record the deletion of that one path (for example `git rm --cached --quiet -- <path>` under `--literal-pathspecs`), so a race between the check and the stage still cannot stage content.
- Lock-in tests: a modified tracked file and a folder of tracked files are each refused, and `git diff --cached --name-only` stays empty.
- When this REQ completes, update the Known gap line of the rule `### stage-exact-deletion stages one exact deletion` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
`prescribed-shell-primitives.md` calls it cached-metadata-only deletion staging, and `commit.md` says protected paths are never staged by any command. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** In `git_helpers_test.go`, modify a tracked file and run `stage-exact-deletion --path` on it.
**Why RED now:** `git add -u` stages the modification before the check fails.
**GREEN when:** The command refuses and the index is unchanged.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*

## Decisions

- **D-01** Use `TestStageExactDeletionRefusesModifiedFile` and `TestStageExactDeletionRefusesTrackedDirectory` for the focused probe. Each test checks the refusal and the cached diff.
- **D-02** Run the literal worktree deletion check before either mode can stage anything. On a real run, use nonrecursive `git rm --cached` without force, so Git removes only an index entry and retains its staged-content safeguard. Disable the worktree diff's implicit index refresh and keep the existing refusal codes.
- **D-03** Remove the REQ-815 Known gap line from `docs/product-requirements/core-cli.md` as required by the REQ. The capture-time write set listed only the Go files. The coordinator owns the area status.
