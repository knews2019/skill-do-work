---
id: REQ-810
title: 'do-work-cli now carries the instant in JSON output too'
status: completed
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
integration_at: 2026-12-05T11:07:01Z
kb_status: pending
review_at: 2026-12-05T11:12:36Z
heavy_verified_at: 2026-12-05T11:16:30Z
heavy_verified_revision: dbeb079313313dc2258ceaf82bba924899a627ec
commit: dbeb079313313dc2258ceaf82bba924899a627ec
completed_at: 2026-12-05T11:16:44Z
release_at: 2026-12-05T11:16:44Z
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
- [x] **[PLAN]:** Traced the handler, runtime and result contract (from the builder hand-back).
- [x] **[APPLY]:** Made the four scoped edits (from the builder hand-back).
- [x] **[UNIFY]:** Reviewed all four files for behavior, proof, scope and debug artifacts; go vet, the package suites and git diff --check passed (from the builder hand-back).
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

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (modified): `handleNow` formats one clock reading into `instant` and sets both `UTCInstant` and `ExactTextOutput` (`instant` plus one newline) from it.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified): `CommandResult` gains the optional `UTCInstant` field, JSON `utc_instant,omitempty`.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` (modified): new `TestNowRendersSameUTCInstantInTextAndJSON` and `TestNowRejectsArguments`.
- `docs/product-requirements/core-cli.md` (modified): the `now` rule names the top-level `utc_instant` string, the Proof line names the two tests, and the REQ-810 Known gap line is removed.

**What was done:** `do-work-cli --format json now` now returns the whole-second UTC instant in the top-level `utc_instant` string, taken from the same clock reading the text form prints. Text output is unchanged, and an argument still exits 2 with `HELPER-USAGE`.

## Decisions

(from the builder hand-back)

- D-01. Use the top-level `utc_instant` string. Its value has no newline. Text adds one newline to that same value.
- D-02. The probe names the two runtime tests. The parity test replays the same observed command result through the text runtime to avoid a second-boundary race.
- D-03. Remove the resolved REQ-810 gap and cite the tests in the product rule. Other open gaps still govern the area row.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Range:** `21cc9a79..dbeb0793` (`git diff --stat`: 4 files, +64 -5). `advance --diff-range 21cc9a79..dbeb0793` reported the qualify and scope-drift gates satisfied with no findings.

**Requirement trace (checked against the real files at the merge):**
- JSON carries the instant in one stable, named place: `corehelpers/commands.go` `handleNow` sets `UTCInstant: instant`, and `resultmodel/result_model.go` declares it as top-level `utc_instant` (`omitempty`, so no other command's JSON changes). The value is `time.Now().UTC().Truncate(time.Second).Format("2006-01-02T15:04:05Z")`, so it is UTC with whole seconds. One result now serves both renderings, which keeps the result model's one-result rule.
- Text output byte-for-byte the same: `ExactTextOutput` is still that formatted instant plus `"\n"`, built from the same `instant` variable.
- Lock-in test: `TestNowRendersSameUTCInstantInTextAndJSON` runs `now` through `commandruntime` in JSON, then replays that observed result in text, parses the text instant and asserts the JSON `utc_instant` equals it and the text ends in exactly one newline. `TestNowRejectsArguments` asserts exit 2 and `HELPER-USAGE` for `now unexpected`.
- Known gap: the REQ-810 line is removed from `docs/product-requirements/core-cli.md` and the Proof line names both tests. Other UR-219 Known gap lines remain, so `docs/product-requirements/areas.md` stays untouched (correct per the requirement).

**Readers of `now`:** `git grep` finds no script or action prose that parses `now --format json`; callers use the text form (`do-work-cli now`), which is unchanged. No schema or golden file lists `CommandResult` fields.

**Scope:** declared `write_set` (4 files) equals the touched files. No debug output, no `CHANGELOG.md` or `VERSION` hunks. The merge auto-merged `core-cli.md` beside REQ-813's and REQ-809's earlier Known gap removals; no conflict markers in any file.

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` at `dbeb0793` (run's detached checkout, via `_dev/coordinated-runs/helpers/gate.sh`), then `advance --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-05-103058/REQ-810-probe.sh`.
**Result:** ✓ Repository gate exit 0 (203 s, 1-minute load 5.1 at start, one run). Probe passed: `TestNowRendersSameUTCInstantInTextAndJSON` and `TestNowRejectsArguments` PASS. Green-gate record written for `dbeb0793`.

**Red-green validation:**
- `corehelpers` `TestNowRendersSameUTCInstantInTextAndJSON`: ✗ at RED `c8d762f6` (`JSON now returned outcome "success" and utc_instant ""`, re-run by the integrator from a `git archive` of that commit) → ✓ at GREEN `51843cd9` and at the merge.
- `corehelpers` `TestNowRejectsArguments`: ✓ at RED and GREEN (lock-in of existing behavior: exit 2, `HELPER-USAGE`).

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/corehelpers/commands_test.go` `TestNowRendersSameUTCInstantInTextAndJSON`, `TestNowRejectsArguments`

**Heavy verification plan:**
- Range: `21cc9a79ceb0d01a9628a1348313f3d34e32a98a..dbeb079313313dc2258ceaf82bba924899a627ec`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `commands.go`, `commands_test.go` and `result_model.go` matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same three files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

*Verified by work action*

## Review

**Overall: 98%** | 2026-12-05T11:11:10Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:** None. Nit: `corehelpers/commands_test.go:30-67` parity test wraps the handler map and replays through the runtime, where one `handleNow` call rendered twice would prove the same thing — impact-negligible → report only
**Acceptance:** Pass — implementation and integration stages: built binary and launcher print the same instant in text (`instant\n`) and JSON (`utc_instant`), `now extra` exits 2 with `HELPER-USAGE`, full module `go test ./...` exit 0, RED reproduced at `c8d762f6`
**Restatement sweep:** redefined the JSON shape of `now` (new top-level `utc_instant`); restatements checked: `docs/product-requirements/core-cli.md:186` (updated), `core-cli.md:90` exact-text rule (still agrees), `skills/do-work/actions/work-reference.md:71` and `skills/do-work-board/tools/queue-kanban/verify.go:818` (text form, unchanged); `core-cli.md:816` is the historical owner-answer record and stays
**Suggested testing:** 1 items
**Follow-ups created:** None (1 findings report only)

**Reviewer:** Claude (native Agent tool, general-purpose, foreground, session model; the builder was OpenAI Codex). Full report: `do-work/runs/work-2026-12-05-103058/REQ-810-review.md`. Integrator check: the nit F1 is style only (the current test also exercises the runtime), kept as report only. Entry-path sweep and checks (a)-(e) are in the full report; all passed.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base: `21cc9a79ceb0d01a9628a1348313f3d34e32a98a`
- Target: `dbeb079313313dc2258ceaf82bba924899a627ec`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — `commands.go`, `commands_test.go` and `result_model.go` matched subtree `skills/do-work/tools/do-work-cli`
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — the same three files matched subtree `skills`
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — matched subtree `skills/do-work/tools/do-work-cli`
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — matched subtree `skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- Target: `dbeb079313313dc2258ceaf82bba924899a627ec`; execution revision: `dbeb079313313dc2258ceaf82bba924899a627ec` (run's detached checkout, via `_dev/coordinated-runs/helpers/heavy.sh`)
- `do-work-cli-integrations`: executed, exit 0, 93 s
- `staged-skills`: executed, exit 0, 37 s
- `updater`: executed, exit 0, 76 s
- `installer`: executed, exit 0, 32 s

## Lessons Learned

- **What worked:** setting both `UTCInstant` and `ExactTextOutput` from one formatted value made "same instant in text and JSON" true by construction, and an `omitempty` field kept every other command's JSON unchanged.
- **What didn't:** nothing beyond the hand-back.
- **Worth knowing:** a test that compares two renderings of a clock reading must render one captured result twice; two separate `now` calls can straddle a second boundary.

## Orientation

`internal/corehelpers/` holds the small utility commands (`now`, `frontmatter`, timestamp audits); `internal/resultmodel/` `CommandResult` is the one result both text and JSON render, so a value a JSON caller needs must be a typed field there, not only `ExactTextOutput`.

## Timing

Observed 2026-12-05T10:32:46Z to 2026-12-05T11:16:30Z: 43m 44s total, 49m 56s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 34m 00s | 1 |
| verification-gate | 8m 31s | 2 |
| review | 4m 15s | 1 |
| exploration-preflight | 1m 32s | 1 |
| planning | 1m 26s | 1 |
| handback-merge | 12s | 1 |

Slowest stage: builder-work / builder worktree build, 34m 00s, outcome success.
Slowest command: verification-gate / repository gate, 4m 19s, exit 0, .
