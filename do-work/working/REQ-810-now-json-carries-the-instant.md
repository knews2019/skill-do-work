---
id: REQ-810
title: 'do-work-cli now carries the instant in JSON output too'
status: claimed
route: B
created_at: 2026-12-05T10:19:49Z
user_request: UR-219
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-mechanical
write_set: [skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go, skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go, skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-05T10:34:54Z
  basis:
    - Route B
    - 4-file write set
    - 4 acceptance criteria
claimed_at: 2026-12-05T10:31:00Z
dispatch_at: 2026-12-05T10:32:46Z
builder_handback_at: 2026-12-05T11:06:46Z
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

## Triage

**Route B** — The fix is focused. The choice of JSON field requires checking the shared result contract.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- The handler in `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go:70` already formats one UTC timestamp and returns the exact text. Set both result fields from that timestamp.
- The result model in `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go:761` omits compatibility text from JSON. Add a dedicated optional UTC instant field. The protocol payload carries hook bytes, per `docs/product-requirements/core-cli.md:89`.
- The runtime in `skills/do-work/tools/do-work-cli/internal/commandruntime/command_runtime.go:36` drives command lookup, option parsing, rendering and exit codes. The registration test in `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go:15` supplies the existing baseline.
- D-01: JSON uses the top-level `utc_instant` string, with no trailing newline. Text adds exactly one newline to the same value.
- D-02: The GREEN probe selects `TestNowRendersSameUTCInstantInTextAndJSON` and `TestNowRejectsArguments`. The rendering test reuses one clock observation so a second boundary cannot make it flaky.
- D-03: Update the rule, proof and gap for this command in the product requirements. Other Known gap entries still govern the area's coverage.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified) — attach the UTC instant to the command result.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` (modified) — lock in both renderings and the usage refusal.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified) — declare the optional JSON field.
- `docs/product-requirements/core-cli.md` (modified) — document the JSON field and proof and remove this command's gap.

**Acceptance criteria (restated from REQ):**

- [ ] JSON carries the UTC instant at whole-second precision.
- [ ] Text emits that same instant followed by exactly one newline.
- [ ] An argument returns exit code 2 with the HELPER-USAGE finding.
- [ ] The corresponding product rule names its proof and resolved gap.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `e8563231` (main HEAD, REQ-813's finalization); only the claimed working files, `do-work/working/baseline.json` and the run directory are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-05-103058/REQ-810-preflight-probe.sh`, run by `advance` pre-flight); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (163s) at `7af5aff0` (the UR-219 standalone test fix merge, run by the REQ-813 integrator). Since then only release files (`skills/do-work/CHANGELOG.md`, `skills/do-work/VERSION`, `skills/do-work/actions/version.md`) and `do-work/` records changed; no code. The base gate at `b21dae95` had been red on the pre-existing browser-lane timeout this fix repairs, so the builder could not record pre-flight
**Dependencies:** ✓ None added

*Checked by work action (coordinator, after the builder's hand-back)*
