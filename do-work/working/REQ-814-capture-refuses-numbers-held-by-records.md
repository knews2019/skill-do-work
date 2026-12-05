---
id: REQ-814
title: 'capture-files refuses a REQ number an existing REQ or the retired list holds'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
write_set: [skills/do-work/tools/do-work-cli/internal/publication/capture_files.go, skills/do-work/tools/do-work-cli/internal/publication/capture_files_test.go]
claimed_at: 2026-12-05T10:52:34Z
---
# Capture-files Refuses a REQ Number an Existing REQ or the Retired List Holds
## What
`capture-files` checks only reservation markers and its own exact destination paths (`internal/publication/capture_files.go`, near lines 120-126 and 161-170). Once the reaper removes a committed REQ's marker, a manifest can capture the same number again under another slug, and a retired number is never checked. Make capture refuse any number another record holds, the way `defer-gate` does (`internal/publication/defer_gate.go`, near lines 150-161).
## Requirements
- Before any write, `capture-files` refuses with `CAPTURE-COLLISION` when the snapshot already has a REQ file with the same number (any folder, any digit width, by filename or frontmatter id), or when `do-work/archive/retired.md` lists the number. An unreadable retired list refuses with `CAPTURE-INSPECTION-FAILED`.
- A capture that adds an addendum or fold to an existing REQ (not a new id) is not refused by this check.
- Lock-in tests: a manifest reusing the number of a committed REQ whose marker is gone is refused with nothing written, and a manifest using a retired number is refused.
- When this REQ completes, update the Known gap line of the rule `### Any spelling of a number blocks a new capture or repair` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A number any record still claims must never be issued twice (kanban-board rule `### The next number is one past every number in use`). Duplicate ids corrupt dependencies and history. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** In `capture_files_test.go`, commit a REQ-005 file with no reservation marker, then capture a new REQ-005 with another slug.
**Why RED now:** The capture succeeds, because only markers and exact paths are checked.
**GREEN when:** The capture refuses with `CAPTURE-COLLISION` and writes nothing, and the retired-number case refuses too.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — cost 10,000 tokens (over the 2,000 budget; `slugged: partial`, so no targeted form). Matching reason: its index row covers do-work-cli internals, alternate writers and exact-basename authority.

## Capture Decisions
- `effort-substantive`: several refusal cases and a writer change.
- No `depends_on`, no `priority`.
## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)
*Source: see `do-work/user-requests/UR-219/input.md` (owner answers from the core-cli baseline).*
