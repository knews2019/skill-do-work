---
id: REQ-851
title: 'Delete --fan-out and --active-ceiling parallel limits from do-work-cli'
status: claimed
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
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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

**Files I will touch**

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

- [ ] All three captured flag forms exit 2 and identify the exact unknown token before changing queue or Git state.
- [ ] Each queue pass commits at most one claim and handles archive-collision and dependency-cycle holds before dispatch.
- [ ] Plain and targeted selection, wave, simple, skip-impact, saved members, continuous admission, repair priority, and stop reasons retain serial behavior.
- [ ] Fresh untargeted wave/simple refusal preserves checkout ownership and symlink equivalence. The serial, targeted, continuous, saved-member and foreign-claim paths remain usable.
- [ ] Recovery and per-request worktree regression tests pass. Live output and code contain no retired fields or findings.
- [ ] Focused Go, the complete CLI module, vet, formatting and deletion checks pass.

## Pre-Flight

- **Git** — Existing main-tree queue and run records are outside the builder diff. All source edits use the prepared T3 worktree based on `ef52adf1`.
- **Tests baseline** — Canonical `advance` bound the executed preflight to this REQ and recorded a launched, exit-zero baseline for `bash do-work/runs/work-2026-12-07-coordinated/REQ-851-preflight-probe.sh` under the run lock. The selector, queue lifecycle, and worktree fixtures passed.
- **Dependencies** — The standard-library CLI built and ran with the installed Go toolchain.
- **Repository gate lookup** — The earlier green did not match this revision. The ordinary-REQ lookup was satisfied and execution is deferred to integration.
