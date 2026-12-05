---
id: REQ-813
title: 'The strict version reader rejects a plus or minus sign'
status: claimed
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go, skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go]
claimed_at: 2026-12-05T10:31:42Z
---
# The Strict Version Reader Rejects a Plus or Minus Sign
## What
`ParseSemanticVersion` (`internal/sharedprimitives/shared_primitives.go`, near line 86) says "digits only" but uses `strconv.Atoi`, which accepts a sign. `+1.0.0`, `+01.0.0` and `-0.0.0` parse as valid versions. Make every part digits only.
## Requirements
- Each of the three parts must be one or more ASCII digits, with no leading zero on a multi-digit part. A `+` or `-` anywhere is refused.
- `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly` gains rows for `+1.0.0`, `+01.0.0`, `-0.0.0` and `1.+0.0`, all refused.
- When this REQ completes, update the Known gap line of the rule `### Versions compare strictly` in `docs/product-requirements/core-cli.md`. If no Known gap line remains in that file, set the `core-cli` row of `docs/product-requirements/areas.md` to `covered`.
## Why
The reader's own comment promises digits only, and version comparisons decide install and release steps. The owner ruled on 2026-12-05 to fix the code.
## Red-Green Proof
**RED prompt/case:** Add `+1.0.0` to the refused rows of `TestParseSemanticVersionAcceptsBareThreePartVersionsOnly`.
**Why RED now:** `strconv.Atoi("+1")` returns 1, so the version parses.
**GREEN when:** Every signed row is refused and every existing row keeps its answer.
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
