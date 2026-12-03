---
id: REQ-777
title: '[impact-rule-change] Id allocators never reuse a retired REQ or UR id'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/*_test.go, skills/do-work-board/tools/queue-kanban/allocate.go, skills/do-work-board/tools/queue-kanban/*_test.go, skills/do-work/actions/capture.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-03T22:42:06Z
---
# Id Allocators Never Reuse a Retired REQ or UR Id

## What

Both REQ id allocators, and the UR id rule, also take the highest number from `do-work/archive/retired.md`, so removing the files that hold the highest ids never lets a new capture repeat an old id.

## Why

`ReserveNextRequestID` (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411`) takes the highest number from `snapshot.RequestFiles` and reservation markers only. `nextRequestNumber` (`skills/do-work-board/tools/queue-kanban/allocate.go:25-29`) does the same. Reservation markers are removed once their REQ is committed (`skills/do-work/actions/capture.md:79`), so they do not keep the high id. The UR rule (`skills/do-work/actions/capture.md:81`) reads only `user-requests/` and `archive/`. Once REQ-776 (retire command) removes archived files, the next id can repeat a retired one.

## Detailed Requirements

- Define the `retired.md` line grammar and one shared parser for it. REQ-778 (archive readers) and REQ-776 (retire command) reuse this parser.
- `ReserveNextRequestID` reads the highest REQ number in `retired.md` too.
- The board's `nextRequestNumber` reads it too.
- The UR id rule reads the highest UR number in `retired.md` too, wherever UR ids are allocated or proposed.
- Update the allocation prose in `skills/do-work/actions/capture.md:81` to name `retired.md` as a source.
- An absent `retired.md` changes nothing.

## Constraints

- Shipping order: this REQ and REQ-778 ship before REQ-776, so no id is retired while an allocator ignores it.
- Keep one parser; the CLI and the board must not drift (two implementations of one rule already exist).

## Dependencies

None. REQ-778 depends on this REQ for the shared parser.

## Builder Guidance

The board is a separate Go module; check `_dev/primes/prime-kanban-board.md` for how it may share code with the CLI before choosing where the parser lives. If sharing is not possible, pin both parsers to one fixture.

## Red-Green Proof

**RED prompt/case:** In a fixture, write a `retired.md` that lists REQ-050 and UR-020, with no REQ file above REQ-010 and no UR above UR-005 left on disk. Reserve a REQ id from the CLI and from the board allocator, and propose a UR id.
**Why RED now:** Both allocators return REQ-011; the UR rule returns UR-006.
**GREEN when:** Both allocators return REQ-051 and the UR id is UR-021. Proven by Go tests in `internal/repositorymodel` and in `queue-kanban` (names chosen by the builder).
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 3, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C3, both id allocators** (`tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411`, `skills/do-work-board/tools/queue-kanban/allocate.go:25-29`): take the highest id from the retired-id lookup file too."
- **Original severity:** none given.
- **Evidence:** both functions read only REQ files and reservation markers; markers are removed after commit (`skills/do-work/actions/capture.md:79`); UR rule at `skills/do-work/actions/capture.md:81`.
- **Surface-cost:** N/A (direct fix of the gap REQ-776 opens).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when `retired.md` exists, every REQ and UR id source includes its highest number.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "repositorymodel allocator".
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9045 tokens, `slugged: partial` — matches "board allocator" (family `paired-predicate-drift`).
- `_dev/primes/lessons-kanban-board.md` — 7493 tokens, `slugged: partial` — matches "queue-kanban parsing".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C3 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*
