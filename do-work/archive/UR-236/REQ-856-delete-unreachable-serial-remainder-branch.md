---
id: REQ-856
title: '[impact-negligible] Addendum: delete the unreachable serial-remainder branch from queue selection'
status: completed
created_at: 2026-12-08T09:57:41Z
user_request: UR-236
domain: general
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
impact: impact-negligible
effort_estimate: effort-mechanical
tdd: false
maintenance: false
addendum_to: REQ-851
related: [REQ-855, REQ-857]
batch: review-fixes-2026-12-08
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-08T10:06:26Z
  basis:
    - trivial short-circuit
claimed_at: 2026-12-08T10:06:15Z
dispatch_at: 2026-12-08T10:06:27Z
builder_handback_at: 2026-12-08T10:09:03Z
integration_at: 2026-12-08T10:09:04Z
review_at: 2026-12-08T10:13:10Z
commit: 92ca2496d8c0d58cb3e5bbfb08034c64add795dd
heavy_verified_at: 2026-12-08T10:29:13Z
heavy_verified_revision: e6808492f41d1181f23b05fff4c6618cd346b860
completed_at: 2026-12-08T10:29:47Z
release_at: 2026-12-08T10:29:47Z
---
# Addendum: Delete the Unreachable Serial-Remainder Branch From Queue Selection

## What

Delete code REQ-851 added that can never run: the `serialRemainder` plumbing in the command-line queue selection. Behaviour does not change.

## Prior Implementation

REQ-851 (delete the `--fan-out` and `--active-ceiling` limits from the command-line tool) was released as 0.342.0, code commit `4c7f0c37`. It added `nextselection.KeepFirstSelection` (`internal/nextselection/next_selection.go:91-93`), which narrows a plain pass to its first ready request and returns the rest, and passed that remainder as `serialRemainder` into `freezeQueueMembers` (`internal/lifecycleadvance/queue_commands.go:60-66`, `:540`, the loop at `:563-568`) to hold archive duplicates found in it.

## Detailed Requirements

The user chose this from a code review on 2026-12-08 (option "Delete dead serial branch"):

> Remove the serialRemainder branch that can never run in the command-line queue code.

Why it can never run (review finding F1, verified by the reviewer): a queue record with an archived duplicate has two records for its id, `dependencygraph.BuildGraph` marks that id ambiguous, and an untargeted selection excludes it as `DEPENDENCY-AMBIGUOUS` before the ready tail. The existing exclusion loop already holds it. With the remainder loop replaced by a no-op, the whole `lifecycleadvance` package still passed.

### Capturer's notes, not the user's words

- Reviewer's suggested shape: restore the two-way choice in `selectQueueAdvance` (`Select` when the scope is not fixed, else `SelectUnbounded`), delete `serialRemainder`, the fourth parameter of `freezeQueueMembers` and the remainder loop, and make `KeepFirstSelection` unexported with no return value, or delete it if nothing else needs it.
- Trim or delete `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` line 7, which records the dead branch instead of removing it, and refresh the lessons index token count if the satellite changes.
- Before deleting, confirm the unreachability claim in the current code. If the builder finds a path that does reach the loop, stop and record it in `## Decisions` instead of deleting.

## Red-Green Proof

**RED prompt/case:** `grep -n serialRemainder skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` finds the variable and its loop.
**Why RED now:** The plumbing exists.
**GREEN when:** The grep finds nothing, `go test ./internal/lifecycleadvance/ ./internal/nextselection/` passes unchanged (including `TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim`), and `go vet` is clean.
**Validation:** Inferred during capture.

## Finding Provenance

Code review of REQ-851 on 2026-12-08, finding F1 (nit, simplification). Full report at `/private/tmp/claude-501/-Users-t2-Desktop-e1-experimental-repos-skill-do-work2/70a564d3-aa4a-40be-8192-53666202fc66/scratchpad/review-req-851.md` (scratchpad, may be gone).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 10,000 tokens, `slugged: partial`; matches selection branches that no record can reach (family assertion-passes-when-feature-is-dead). It exceeds the 2,000-token budget, and a partial satellite cannot be selected by family.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.

## Decisions

- **D-01** (DECIDE & STATE): The unreachability claim holds, so the branch was deleted. The remainder existed only when the scope is not fixed, which means no targets, so every candidate passes the dependency check; `BuildGraph` marks an id with an archive twin ambiguous, and selection excludes it as `DEPENDENCY-AMBIGUOUS` before the ready tail.
- **D-02** (DECIDE & STATE): `keepFirstSelection` stays as a private helper, because `Select` still uses it for `next` and for the plain advance pass.
- **D-03** (DECIDE & STATE): The `assertion-passes-when-feature-is-dead` lesson stays; only its last sentence changed, to say REQ-856 deleted the unreachable check. Its rule still applies. The satellite's power-of-ten token estimate is unchanged, so the lessons index needs no edit.

## Implementation Summary

**Files changed**

- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (modified). `selectQueueAdvance` again picks `Select` for a plain pass and `SelectUnbounded` for a fixed scope; `serialRemainder`, the fourth parameter of `freezeQueueMembers` and the remainder loop are deleted.
- `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (modified). `KeepFirstSelection` became the private `keepFirstSelection` with no return value.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified). The last sentence of the `assertion-passes-when-feature-is-dead` lesson now records the deletion.

**What was done**

Deleted the unreachable serial-remainder plumbing REQ-851 added; behaviour is unchanged. Builder commit `af06b4ea`, merged in `92ca2496`.

## Qualification

- **Mechanical gate:** `advance --diff-range abd05f5f..92ca2496` returned `qualify satisfied` with no findings.
- **Judgment:** The diff only deletes code. `selectQueueAdvance` picks `Select` or `SelectUnbounded` by `fixedScope`, as before REQ-851. `freezeQueueMembers` lost its remainder loop and fourth parameter; both callers were updated. No new behaviour, no debug output, no leftover references to `serialRemainder` (checked with grep).
- **Requirement trace:** the unreachable branch is gone (requirement 1); `keepFirstSelection` is private (requirement 2); the lessons bullet records the deletion (requirement 3).

## Testing

**Tests run:** `bash _dev/tests/maintainer-verify.sh` in the main checkout at `92ca2496`. `advance REQ-856` ran `do-work/runs/work-2026-12-08-review-fixes/REQ-856-probe.sh` (`go test -run 'TestPlainAdvance|TestNext|TestSelect'` over `lifecycleadvance` and `nextselection`) against the merge.

**Result:** The full gate exited 0 in 126s (448 board Go tests and 1,174 CLI Go tests). The focused probe passed. `advance` returned satisfied probe and green-gate records.

**Regression evidence:** This is a deletion with no behaviour change, so no new test was written. The existing selection and plain-advance tests cover both selector paths and still pass.

**Heavy verification plan:**

- Range: `abd05f5f..92ca2496`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched the skills/do-work/tools/do-work-cli subtree).

*Verified by work action*

## Heavy Verification Plan

- Base: `abd05f5fb99ad0c23e439aa1a95b3b0e4d16e193`
- Target: `92ca2496d8c0d58cb3e5bbfb08034c64add795dd`
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` (changed paths matched the skills/do-work/tools/do-work-cli subtree).
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` (changed paths matched the skills/do-work/tools/do-work-cli subtree).

## Heavy Verification Result

- Target revision: `92ca2496d8c0d58cb3e5bbfb08034c64add795dd`
- Execution revision: `e6808492f41d1181f23b05fff4c6618cd346b860` (one drain at the integration tip for all three UR-236 requests, from a detached checkout)
- `do-work-cli-integrations`: green, exit 0, 80s, executed
- `staged-skills`: green, exit 0, 35s, executed (rerun after a fresh-checkout duration-log header fix)
- `updater`: green, exit 0, 69s, executed (rerun after the same fix)
- `installer`: green, exit 0, 34s, executed (rerun after the same fix)

## Timing

Observed 2026-12-08T10:06:27Z to 2026-12-08T10:09:03Z: 2m 36s total, 2m 36s attributed across 1 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 2m 36s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 36s, outcome success.
