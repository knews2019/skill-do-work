---
id: REQ-851
title: 'Delete --fan-out and --active-ceiling parallel limits from do-work-cli'
status: pending
created_at: 2026-12-07T19:37:58Z
user_request: UR-234
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
depends_on: [REQ-850]
related: [REQ-850]
batch: delete-parallel-modes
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
   - Queue-mode `advance` claims at most one request per pass (the normal serial default), while preserving fixed-scope `--run-member` continuations for targeted `REQ`/`UR`, `--wave`, `--simple`, and `--continuous` serial runs, as well as refusing a fresh selection while this checkout still holds an unfinished claim.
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

**RED prompt/case:** Two Go tests in `skills/do-work/tools/do-work-cli/`:
1. Calling `do-work-cli next --fan-out 2` in `internal/nextselection/`.
2. Calling queue-mode `do-work-cli advance --active-ceiling 2` (or `--fan-out 2`) in `internal/lifecycleadvance/`.
Plus a plain-text search of `skills/do-work/tools/do-work-cli/` for `--fan-out`, `--active-ceiling`, `FanOutLimit`, `FAN-OUT-LIMIT`, and `QueueAdvanceCapacity`.

**Why RED now:** Today `next_commands.go:55` accepts `--fan-out`, `next_selection.go:91` emits `FAN-OUT-LIMIT`, and `queue_commands.go:27` accepts `--active-ceiling` and populates `QueueAdvanceCapacity`.

**GREEN when:**
- `next --fan-out 2` and queue-mode `advance --active-ceiling 2` / `advance --fan-out 2` both return a usage refusal/failure rejecting the unknown flag.
- Serial `next` and queue-mode `advance` tests (unscoped serial, targeted `REQ`/`UR`, `--wave`, `--simple`, `--continuous`, `--skip-impact-negligible`) and all `worktree` lifecycle tests pass.
- Plain-text search of `skills/do-work/tools/do-work-cli/` finds zero matches for `--fan-out`, `--active-ceiling`, `FanOutLimit`, `FAN-OUT-LIMIT`, and `QueueAdvanceCapacity` (outside historical lesson prose if any).
- Proven by `go test ./...` in `skills/do-work/tools/do-work-cli/`.

**Validation:** Inferred during capture (directly from the user's requirement to delete the fan-out limits in the CLI with no switch to bring them back).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches frozen target projection and fan-out bounds, structured evidence projection, and its owning prime governs `do-work-cli`. Exceeds the 2,000-token budget; targeted selection is unavailable for partial satellites.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-234/input.md` for complete verbatim input.
