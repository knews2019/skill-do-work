---
id: REQ-856
title: '[impact-negligible] Addendum: delete the unreachable serial-remainder branch from queue selection'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-236/input.md` for complete verbatim input.
