---
id: REQ-816
title: '[impact-negligible] Delete the unused upward root search and core REQ allocator'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go]
claimed_at: 2026-12-05T10:52:35Z
---
# Delete the Unused Upward Root Search and Core REQ Allocator
## What
Two tested functions in `internal/repositorymodel/repository_model.go` have no production caller: `FindRepositoryRoot` (near lines 130-152, an upward search for the project root) and `ReserveNextRequestID` (near lines 425-472, a REQ number allocator). Delete both with their tests and any helper only they use.
## Requirements
- Confirm with `grep -rn` across `skills/` that nothing outside tests calls either function, then delete them, their tests, and helpers left unused (`go vet ./...` stays clean).
- Commands keep using `--repo-root` or the current folder as the root (rule `### The repository root is the given path or the current folder`), and `capture-files` stays the only core writer of reservation markers.
- Do not edit `CHANGELOG.md` history. If a current doc or lessons line describes either function as live, correct that line.
## Why
Code that looks like a feature but has no caller misleads readers and the baseline. The owner ruled on 2026-12-05 to delete both.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-mechanical`: a focused change in the named files.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*
