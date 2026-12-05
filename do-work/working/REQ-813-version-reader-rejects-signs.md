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
write_set: [skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go, skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives_test.go, docs/product-requirements/core-cli.md]
route: A
estimate:
  p50_active_minutes: 10
  confidence: medium
  calculated_at: 2026-12-05T10:34:00Z
  basis:
    - Route A
    - 3-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-05T10:31:42Z
dispatch_at: 2026-12-05T10:32:48Z
builder_handback_at: 2026-12-05T10:36:47Z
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

## Decisions
The REQ has no open questions. The choices capture left open are fixed here so the builder and the GREEN probe agree.

- **D-01 (DECIDE & STATE, triage)** — Route A: the REQ names the function, the cause (`strconv.Atoi` accepts a sign), the test that gains rows, and the doc line to update. No pre-flight (Route A records none). Value: no exploration for a located one-function fix. Risk: none; triage is advisory.
- **D-02 (DECIDE & STATE, lessons)** — The capture-time drop of `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` stands. It is still over the budget, and `slugged: partial` allows no targeted form, so the existing `## Required Lessons — Dropped for Budget` section stays as the current drop and `required_lessons` stays omitted.
- **D-03 (DECIDE & STATE, plan)** — In `ParseSemanticVersion` (`skills/do-work/tools/do-work-cli/internal/sharedprimitives/shared_primitives.go`), each part is checked byte by byte for ASCII `0`-`9` before it is converted. `strconv.Atoi` stays only for the number and its overflow refusal. The now-unreachable negative check goes. The doc comment names "no sign" beside "digits only".
- **D-04 (DECIDE & STATE, plan)** — The lock-in is the four rows the REQ names (`+1.0.0`, `+01.0.0`, `-0.0.0`, `1.+0.0`) added to the refused list of the existing test TestParseSemanticVersionAcceptsBareThreePartVersionsOnly. No new test function. The GREEN probe `do-work/runs/work-2026-12-05-103058/REQ-813-probe.sh` runs that test and the two comparator tests by name and requires a PASS line for each. At base it passes, because the new rows are not there yet; RED is the RED commit's test run.
- **D-05 (DECIDE & STATE, scope)** — `docs/product-requirements/core-cli.md` joins `write_set`, because the REQ's third requirement edits it. The builder deletes the REQ-813 Known gap line under `### Versions compare strictly`, since the code then meets the rule. Other Known gap lines remain (REQ-809 to REQ-812, REQ-814, REQ-815), so the `core-cli` row of `docs/product-requirements/areas.md` stays `not covered` and that file is not touched.

<!-- D-XX counter: last used D-05. Next decision: D-06. -->
