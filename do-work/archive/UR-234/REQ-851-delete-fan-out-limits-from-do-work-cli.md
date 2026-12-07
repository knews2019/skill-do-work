---
id: REQ-851
title: 'Delete --fan-out and --active-ceiling parallel limits from do-work-cli'
status: completed
created_at: 2026-12-07T19:37:58Z
user_request: UR-234
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
estimate:
  p50_active_minutes: 55
  confidence: low
  calculated_at: 2026-12-07T19:42:55Z
  basis:
    - Route C
    - 12-file write set
    - 3 subsystems involved
    - 6 acceptance criteria
    - dependency depth 2
    - cross-route regression checks for claim ownership and flag rejection
    - full-suite verification
route: C
planning_at: 2026-12-07T21:32:43Z
write_set:
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_commands.go
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go
  - skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_selection_test.go
  - skills/do-work/tools/do-work-cli/internal/nextselection/next_types_test.go
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go
  - skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go
  - skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go
  - skills/do-work/tools/do-work-cli/lessons-do-work-cli.md
tdd: true
maintenance: false
depends_on: [REQ-850]
related: [REQ-850]
batch: delete-parallel-modes
claimed_at: 2026-12-07T21:29:22Z
dispatch_at: 2026-12-07T21:29:55Z
builder_handback_at: 2026-12-07T21:48:34Z
integration_at: 2026-12-07T21:48:58Z
review_at: 2026-12-07T21:54:51Z
commit: a9b3bfec77ae46b00a4a26f4451796a9b16d610e
kb_status: pending
heavy_verified_at: 2026-12-07T21:55:50Z
heavy_verified_revision: a9b3bfec77ae46b00a4a26f4451796a9b16d610e
completed_at: 2026-12-07T21:55:50Z
release_at: 2026-12-07T21:55:50Z
---
# Delete --fan-out and --active-ceiling Parallel Limits From do-work-cli

## What

Delete the `--fan-out` option from `do-work-cli next` and the `--active-ceiling` / fan-out claim-ceiling machinery from queue-mode `do-work-cli advance` and `resultmodel`, keeping every serial-run selection, continuation, and per-request worktree command intact.

## Why

Once `--fan-out` and `--coordinate` are removed from do-work (REQ-850 (Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides)), the CLI's fan-out flags, `FAN-OUT-LIMIT` exclusions, `--active-ceiling` continuation option, and `QueueAdvanceCapacity` projection only exist for the deleted parallel mode and should be removed with no switch to bring them back.

## Detailed Requirements

The user's words, verbatim:

> Delete do-work's two parallel options, --fan-out (several builders at once) and --coordinate (the main session hands merging to another agent), and everything that only exists for them: the fan-out dispatch, delegated integration, landed hand-back, dispatch timing and wave-end sections of actions/fan-out-reference.md, the fan-out limits in the CLI, and _dev/coordinated-runs/. Keep everything the normal run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases. Move those kept sections into a reference file named for what it holds, since "fan-out" will no longer exist. Keep actions/session-handoff.md, trimming only its --fan-out and --coordinate parts. No switch to bring the parallel options back.

Concrete CLI scope for this REQ:

1. **Remove `--fan-out` from `nextselection` (`skills/do-work/tools/do-work-cli/internal/nextselection/`):**
   - Delete `--fan-out` flag parsing, `FanOutLimit` on `SelectionOptions`, `FAN-OUT-LIMIT` exclusion handling, and `--fan-out` forwarding in generated next/continuation arguments (`next_commands.go`, `next_types.go`, `next_selection.go`, and tests).
   - Passing `--fan-out` to `do-work-cli next` is rejected as an unknown option.
2. **Remove fan-out ceiling machinery from `lifecycleadvance` and `resultmodel` (`skills/do-work/tools/do-work-cli/internal/lifecycleadvance/` and `internal/resultmodel/`):**
   - Delete `--active-ceiling` (`queueActiveCeilingOption`), `activeCeiling`, `QueueAdvanceCapacity` / `Capacity` (and any other fields or findings that exist solely for the `--fan-out` ceiling, such as fan-out capacity wait branches in `queue_commands.go` and `result_model.go`).
   - Passing `--fan-out` or `--active-ceiling` to queue-mode `do-work-cli advance` is rejected as an unknown option.
   - Queue-mode `advance` claims at most one request per pass. Preserve saved `--run-member` continuations, including how `--continuous` admits new eligible work.
   - Keep `QUEUE-UNFINISHED-CLAIMS-FIRST` for fresh, untargeted fixed-scope selections (such as `--wave` or `--simple`) when this checkout owns unfinished claims. Plain serial selection, explicit REQ or UR targets, `--continuous`, and replay of saved members bypass this particular refusal. A claim owned by another checkout does not trigger it.
3. **Keep everything the normal serial run and multi-checkout contract use:**
   - Keep `do-work-cli worktree new|status|merge|cleanup` intact.
   - Keep targeted `REQ`/`UR` selection, `--wave`, `--simple`, `--continuous`, `--skip-impact-negligible`, `recover`, and the "claim anywhere, one releaser" ownership checks intact.
4. **Update/delete tests** in `skills/do-work/tools/do-work-cli/` that pin `--fan-out`, `FAN-OUT-LIMIT`, `--active-ceiling`, or `QueueAdvanceCapacity` (for example in `next_commands_test.go`, `next_selection_test.go`, `next_types_test.go`, `queue_commands_test.go`, and `run_scope_capacity_test.go`), replacing them with focused tests pinning rejection of the deleted flags and continued serial behavior.

## Constraints

- Keep everything the normal serial run uses: each request built on its own branch or worktree, merged back, re-checked after the merge, and cleaned up; and the rule that any checkout may claim and build while only one releases.
- No opt-in flag, option, or switch to bring `--fan-out` or `--active-ceiling` back.
- Do not break `--wave`, `--simple`, `--continuous`, `--skip-impact-negligible`, or targeted `REQ`/`UR` serial runs.

## Dependencies

- Depends on `REQ-850` (Delete --fan-out and --coordinate from shipped actions, docs, and coordinated-runs guides), so shipped actions stop passing `--fan-out` and `--active-ceiling` before the CLI rejects them.

## Builder Guidance

- This is a deletion. Prefer removing code, fields, exclusion codes, and fan-out-only tests over adding fallback branches or compatibility shims.
- Check `resultmodel.QueueAdvanceResult` and its text/JSON formatters for any fan-out-only fields (such as `Capacity` and `DispatchBound` if nothing outside fan-out reads it) and keep the remaining serial fields clean.

## Red-Green Proof

**RED prompt/case:** In a test repository with an eligible REQ-001, exercise three inputs separately: `next --fan-out 2`, queue-mode `advance --fan-out 2`, and `advance --run-member REQ-001 --active-ceiling 2`. Supply the member so the last case is a valid continuation under the old parser. In each case assert a usage error identifying the supplied flag as unrecognized.

**Why RED now:** Today `next_commands.go:55` accepts `--fan-out`, `next_selection.go:91` emits `FAN-OUT-LIMIT`, and `queue_commands.go:27` accepts `--active-ceiling` and populates `QueueAdvanceCapacity`.

**GREEN when:**
- Each of the three calls reports the specific flag as unrecognized. An unrelated usage error, including a missing member, fails the test.
- With eligible work and an unfinished claim owned by the current checkout, fresh untargeted `--wave` and `--simple` selections return `QUEUE-UNFINISHED-CLAIMS-FIRST`. Plain serial, targeted, continuous, and saved-member cases follow their existing selection rules. With the unfinished claim owned by a different checkout, this checkout can claim another eligible request.
- Serial `next` and queue-mode `advance` tests (unscoped serial, targeted `REQ`/`UR`, `--wave`, `--simple`, `--continuous`, `--skip-impact-negligible`) and all `worktree` lifecycle tests pass.
- Search `skills/do-work/tools/do-work-cli/` for `--fan-out`, `--active-ceiling`, `FanOutLimit`, `FAN-OUT-LIMIT`, and `QueueAdvanceCapacity`, excluding historical lesson prose. The only permitted hits are the two flag names in tests that check their rejection.
- Proven by `go test ./...` in `skills/do-work/tools/do-work-cli/`.

**Validation:** Inferred during capture (directly from the user's requirement to delete the fan-out limits in the CLI with no switch to bring them back).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches frozen target projection and fan-out bounds, structured evidence projection, and its owning prime governs `do-work-cli`. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Prove exact flag rejection first, delete capacity machinery, then verify serial selection, claims and holds against the declared scope.
- [x] **[APPLY]:** Tests-only RED `64e6706a5752c08843b2058171dd38be1b4b4264` preceded GREEN `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662`. All 12 touched paths match the declared scope.
- [x] **[UNIFY]:** The builder reviewed each path listed in Implementation Summary, ran Go vet and gofmt, and checked its committed diff and clean checkout. Integration independently checked the full merge diff and its scope.

## Full Context

See `do-work/user-requests/UR-234/input.md` for complete verbatim input.

---

## Triage

**Route C — Complex.** The CLI removal crosses selector, queue lifecycle, and typed output. Plan the selection and ownership contracts together and verify them across entry points. No open questions.

The captured P50 of 55 active minutes remains frozen at low confidence. Canonical `advance REQ-851` identified this request and advanced directly to planning with the stored estimate. Its basis covers Route C, twelve files, three subsystems, six acceptance criteria, dependency depth two, cross-route checks, and full Go verification.

## Plan

1. Add three tests that reach the registered CLI commands with an eligible request. Require exit 2, the command's usage code, the exact unknown token, and unchanged queue and Git state. Commit those tests after observing RED.
2. Remove both parsers' parallel flags and the associated selection exclusions, queue capacity logic, continuation tokens, and text and JSON fields. Keep the one-record plain selector. Preserve lower-ranked archive holds using the complete ready projection while building the serial pass, then expose only the first ready selection. Stop dispatch after its first successful claim. Keep genuine exclusions, holds, unblock and claim transactions, and owned-claim wait and refusal rules.
3. Adapt fixtures to the retained serial inputs and verify scope, worktree and recovery behavior. Use `queue_advance.claimed` identity, path and provenance for committed claims, `frozen_members` and `continuation_argv` for replay, and `stop_reason`, findings, and phases for no-claim passes. Run the exact RED cases again, focused packages, the complete Go module, vet, gofmt, and the deletion sweep.

Plan validation covered the four detailed requirement groups and the captured proof. The coordinator owns integration and finalization.

## Exploration

- `next` parses before repository discovery. Its shared target-token validator reports unrecognized arguments and is already used by queue-mode `advance`. The working/archive and checkpoint handlers are separate and do not need changes.
- `nextselection` already ranks ready records and provides the full projection through `SelectUnbounded`. Plain `next` and plain queue advance previously emitted synthetic exclusions for the ready tail. Queue membership used those exclusions to find archive collisions. An ordinary ready request followed by a lower-ranked archive duplicate exposes that dependency.
- `lifecycleadvance` owns holds, exact-path unblock/claim mutations, frozen membership, repair priority and owned-claim waits. Its transaction and ownership helpers, provenance, fixed-scope contract and gate-repair admission carry forward. The in-flight set stays independent of removed capacity output.
- The CLI lesson satellite is a partial index entry that exceeds the claim-time budget. Its full text is a separate touch-conditional read under the CLI prime. The existing collision and projection lessons apply directly.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands.go` (modify) — remove parallel option parsing and its simple-mode conflict.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modify) — remove selection limits and synthetic evidence while preserving the serial projection.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` (modify) — drop the retired selector field.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modify) — remove capacity and stop after one committed claim while preserving holds and replay.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modify) — drop parallel fields and their text rendering.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` (modify) — prove exact next rejection and public selector behavior.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection_test.go` (modify) — retain ordering and probe evidence with serial projections.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types_test.go` (modify) — retain supported option parsing coverage.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modify) — prove queue rejection, archive holds, one claim and pass evidence.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modify) — retain serial continuation, repair, ownership and stopped-pass coverage.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modify) — align result fixtures and assertions with serial output.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modify) — update the live package routing entry.

**Acceptance criteria**

- [x] All three captured flag forms exit 2 and identify the exact unknown token before changing queue or Git state.
- [x] Each queue pass commits at most one claim and handles archive-collision and dependency-cycle holds before dispatch.
- [x] Plain and targeted selection, wave, simple, skip-impact, saved members, continuous admission, repair priority, and stop reasons retain serial behavior.
- [x] Fresh untargeted wave/simple refusal preserves checkout ownership and symlink equivalence. The serial, targeted, continuous, saved-member and foreign-claim paths remain usable.
- [x] Recovery and per-request worktree regression tests pass. Live output and code contain no retired fields or findings.
- [x] Focused Go, the complete CLI module, vet, formatting and deletion checks pass.

## Pre-Flight

- **Git** — Existing main-tree queue and run records are outside the builder diff. All source edits use the prepared T3 worktree based on `ef52adf1`.
- **Tests baseline** — Canonical `advance` bound the executed preflight to this REQ and recorded a launched, exit-zero baseline for `bash do-work/runs/work-2026-12-07-coordinated/REQ-851-preflight-probe.sh` under the run lock. The selector, queue lifecycle, and worktree fixtures passed.
- **Dependencies** — The standard-library CLI built and ran with the installed Go toolchain.
- **Repository gate lookup** — The earlier green did not match this revision. The ordinary-REQ lookup was satisfied and execution is deferred to integration.

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands.go` (modified) — Removes the retired grammar and its simple-mode conflict. Unknown tokens use the existing validator.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified) — Removes synthetic exclusions and argv forwarding. Plain selection reports the first ranked record and its estimate, while the full projection remains available.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types.go` (modified) — Removes the retired option field.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified) — Removes capacity logic, stops dispatch after one committed claim, and holds lower-ranked archive duplicates. Fixed scope, blocked-probe evidence, ownership, repair ordering and typed stops continue to drive the serial path.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (modified) — Removes capacity and dispatch-bound fields and their text output.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_commands_test.go` (modified) — Checks plain ranking and genuine exclusions through the CLI and keeps the full wave priority proof.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection_test.go` (modified) — Exercises serial projections, priority, probe evidence, explicit and UR targeting, and targeted dependency closure with supported options.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_types_test.go` (modified) — Checks the surviving wave, simple and skip-impact grammar.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands_test.go` (modified) — Adds three exact usage proofs and a lower-ranked archive collision proof. Checks one claim per wave pass, skip-impact targeting and serial partial progress.
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/run_scope_capacity_test.go` (modified) — Adapts the fixtures to serial passes. Keeps saved membership, continuous admission, repair priority, malformed members, stop reasons, foreign and held claims, and symlink-equivalent ownership covered.
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified) — Verifies the surviving typed queue state in text and JSON.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified) — Updates the current selector routing line.

**What was done.** Removed the two retired CLI options, synthetic selection exclusions, and queue capacity fields. Each advance pass commits at most one claim while saved membership, repair priority, and archive and dependency holds continue to guide dispatch.

## Decisions

- **D-01 — Keep one-record selection and preserve collision holds.** Plain `advance` projects the first ready request. Review traced queue/archive duplicates through the dependency graph to `DEPENDENCY-AMBIGUOUS` and the existing exclusion-based hold path. The builder's hand-back attributed the hold to the ready tail. `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim` proves the hold and claim order. The ready-tail branch is a report-only review finding.
- **D-02 — Use the existing usage validator.** Both entry points report their own typed usage code. Saved replay retains its current member and filter syntax. The tests pin the current validator’s exact flag name and usage suffix.
- **D-03 — Prove partial progress with one claim.** The retired fixture attempted two claims and refused the second. The surviving partial-result proof reports an earlier blocker and a later successful claim in the same pass.

## Discovered Tasks

None in the builder hand-back.

## Qualification

- Canonical qualification and scope comparison returned satisfied for `14ba9a9b5218000897194536f053f2484a8ef485..a9b3bfec77ae46b00a4a26f4451796a9b16d610e`. The first scope comparison required the parser's colon in the file-list heading. Correcting that heading preserved every declared path. The file list and `write_set` match all 12 changed paths.
- The builder and merge patches compare byte for byte, including full blob IDs. Stable patch ID `e63a8e7198521c84dbe647c8eeedb53b2c92ac0c`. The staged diff and merge range passed `git diff --check`.
- Traced both entry points through the existing unknown-token validator. Plain selection keeps the highest-ranked record and its estimate. Advance examines exclusions for archive collisions before dispatch and stops after the first successful claim. The dependency graph marks a queue/archive duplicate ambiguous, so it reaches the hold through the selector's exclusions. Fixed-scope replay still uses saved IDs, can admit repairs, and admits newly eligible work in continuous mode. Recovery and worktree command implementations are outside the diff.
- The live CLI deletion sweep found only the three rejection cases. Historical lessons retain their incident context.

## Testing

**Repository gate.** `bash _dev/tests/maintainer-verify.sh` passed in 120 seconds at `a9b3bfec77ae46b00a4a26f4451796a9b16d610e` in the detached gate checkout. Contract regressions, 447 board Go tests and 1,170 CLI Go tests passed. The slowest test files were 7.55s and 21.31s respectively. The canonical CLI recorded the direct green and `advance` consumed its exact revision and argv match.

**Gate retry.** The first full run exited 1 in 5 seconds at duration-log initialization. The external log symlink pointed to a missing header file. The isolated `bash _dev/tests/test-duration-log.sh` initialized and validated the external file and returned 0 through the gate path. The identical full command then passed at the same revision. The physical TMPDIR was `/private/tmp/do-work-coordinated-20261207/integrate-REQ-851/tmp`, verified as `t2:staff` with process group `staff` before both attempts.

**Focused GREEN.** At the merge, canonical `advance` ran `REQ-851-probe.sh` in 3 seconds. Two named Go tests and all three flag-rejection subtests passed. The probe checks the exact test names and pass count. The preflight probe is the saved baseline.

**Red-green validation.** `go test -count=1 -v -run '^TestQueueCommandsRejectRetiredOptions$' ./internal/lifecycleadvance` failed at `64e6706a5752c08843b2058171dd38be1b4b4264` because all three retired flag forms still returned exit 0. The same assertions passed at `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662` and the merge. Each retired flag form exits 2 with the exact unknown token, the command's usage code, and unchanged queue bytes, HEAD, index and Git status.

**New tests.** `TestQueueCommandsRejectRetiredOptions` covers the CLI entry points. `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim` covers the hold and one-claim boundary together.

**Existing tests updated.** Selector and result-model fixtures use the surviving grammar and output. Queue fixtures preserve targeted and continuous replay, wave and simple selection, one-claim dispatch, repair priority, ownership and stopped-pass evidence.

**Heavy verification plan.**

- Base revision `14ba9a9b5218000897194536f053f2484a8ef485`
- Target revision `a9b3bfec77ae46b00a4a26f4451796a9b16d610e`
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. All 12 changed paths matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.

## Review

**Approve (97%)** | 2026-12-07T21:52:46Z

Independent Gemini reviewed builder tip `4c7f0c37e40e7f1c53aa95a4ee06c77609b1c662`. The 12-file builder patch and merge patch match byte for byte. The integrator traced the five findings against the merge. [Independent review](../runs/work-2026-12-07-coordinated/REQ-851-review.md)

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 93% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings.** None.

**Minor findings.**

- Archive duplicates reach the hold as `DEPENDENCY-AMBIGUOUS` exclusions. The ready-tail collision loop is unreachable in plain advance. D-01 and the lesson record the verified mechanism. `impact-negligible` → report only
- A retired explicit-REQ continuation whose first REQ has left the queue can enter the per-request classifier and exit 1 with a usage finding. The reviewer observed zero writes, consistent with the older retired continuation syntax. `impact-negligible` → report only
- `sameQueueWriter` retains a comment about freeing a slot. `impact-negligible` → report only
- Session handoff jumps from Step 4 to Step 6. `impact-negligible` → report only
- The work guide retains the phrase “dispatch flags” for the surviving selectors. `impact-negligible` → report only

**Acceptance.** Pass. Gemini reran focused package, CLI, and worktree tests on the builder tip. The pinned maintainer gate and GREEN probe passed at the merge.

**Restatement sweep.** Checked the retired flags, synthetic exclusions, capacity and dispatch-bound fields, and single-claim semantics across live consumers.

**Suggested testing.** The integrator owns the merged gate and selected heavy lanes. The coordinator owns the live continuation.

**Follow-ups created.** None (5 findings report only).

## Heavy Verification Plan

- Base revision `14ba9a9b5218000897194536f053f2484a8ef485`
- Target revision `a9b3bfec77ae46b00a4a26f4451796a9b16d610e`
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. All 12 changed paths matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. All 12 changed paths matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

- Target revision `a9b3bfec77ae46b00a4a26f4451796a9b16d610e`
- Execution revision `a9b3bfec77ae46b00a4a26f4451796a9b16d610e`

- `do-work-cli-integrations` executed, exit 0, 88s.
- `staged-skills` executed, exit 0, 44s.
- `updater` executed, exit 0, 84s.
- `installer` executed, exit 0, 47s.

## Lessons Learned

**What worked.** The fixture with a lower-ranked archived duplicate verified that advance still holds the duplicate before it commits the selected claim.

**What did not work.** Pointing the gate's ignored duration-log path to a missing external file prevented the logger's hard-link initialization. Initializing the external log through the duration helper made the symlink usable.

**Worth knowing.** The lower-ranked duplicate fixture proves the hold and claim order. Its duplicate enters the hold as a `DEPENDENCY-AMBIGUOUS` exclusion. Reviewing the dependency graph exposed that the fixture could pass without reaching the ready-tail collision check.

## Orientation

[MAP CHANGED] Queue advance commits one claim per pass. The CLI keeps saved member IDs and continuous admission for resuming a run. Queue selection and result rendering no longer carry parallel limits.

## Timing

Observed 2026-12-07T21:47:15Z to 2026-12-07T21:55:24Z: 8m 09s total, 6m 33s attributed across 4 events, 1m 36s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 6m 33s | 4 |

Slowest command: verification-gate / selected heavy lanes at the merge, 4m 25s, exit 0, .
