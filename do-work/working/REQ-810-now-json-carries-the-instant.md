---
id: REQ-810
title: 'do-work-cli now carries the instant in JSON output too'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go]
claimed_at: 2026-12-05T10:31:00Z
---
# Do-work-cli Now Carries the Instant in JSON Output too
## What
`do-work-cli --format json now` returns outcome `success` with no time in it, because `now` sets only exact text output, which JSON does not render (`internal/corehelpers/commands.go`, near line 74). Make the JSON result carry the same instant the text form prints.
## Requirements
- `--format json now` carries the instant (`YYYY-MM-DDTHH:MM:SSZ`, UTC, whole seconds) in one stable, named place of the JSON result. Pick the smallest change that keeps the result model's rule that text and JSON render one result.
- `--format text now` output stays byte-for-byte the same: the instant and one newline.
- A lock-in test runs `now` in both formats and asserts the JSON value equals the text value parsed from the same call shape, and that `now` with an argument still fails with `HELPER-USAGE`.
- When this REQ completes, update the Known gap line of the rule `### `now` prints the current UTC instant` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
A command that succeeds with an empty answer misleads a JSON caller. The owner ruled on 2026-12-05 to fix it.
## Red-Green Proof
**RED prompt/case:** In `commands_test.go`, run `now` through the runtime with `--format json`.
**Why RED now:** The JSON has no field holding the instant.
**GREEN when:** The JSON carries the instant, and the text output is unchanged.
**Validation:** Checked during the core-cli baseline on 2026-12-05.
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
