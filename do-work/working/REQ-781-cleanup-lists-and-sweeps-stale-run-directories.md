---
id: REQ-781
title: 'Cleanup lists and sweeps stale run directories'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-778, REQ-779, REQ-780]
batch: retire-behind-baseline
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/*.go, skills/do-work/actions/cleanup.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-03T22:42:07Z
---
# Cleanup Lists and Sweeps Stale Run Directories

## What

Cleanup Pass 4 also reports each stale run directory under `do-work/runs/` with its size, and deletes stale ones only when the user passes an explicit flag. A run directory is stale when no REQ in `queue/` or `working/` names it, every REQ it names is terminal, no live session holds it, and nothing in it changed for 14 days.

## Why

Pass 4 sweeps only a run whose manifest status is exactly `consumed` (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:180`). `manifestStatus` (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:337-344`) keeps the whole value after the colon, so `Status: consumed  # REQ-625 integrated…` never matches. In this repo, 67 run directories exist, 14 say consumed with a note, and `cleanup --dry-run` sweeps none. Runs whose session ended without the stamp stay forever (`skills/do-work/actions/cleanup.md:126`). The consumer repo has 35 run directories holding 5.2 GB; one is 4.1 GB.

## Detailed Requirements

- Stale condition: no REQ in `do-work/queue/` or `do-work/working/` names the run directory; every REQ the run names is terminal; no live session holds it (reuse the suite's existing live-session evidence, the same source the checkout-lease and run-ownership checks read); nothing in it changed for 14 days.
- No stale runs: Pass 4's output is unchanged from today.
- Default (automatic cleanup): report only. List each stale run with its size and the reason it qualifies.
- Deletion happens only with an explicit flag (name chosen by the builder) given by the user, never in the automatic end-of-loop cleanup.
- Untracked scratch has no git recovery: revalidate the condition and the file inventory immediately before deleting, as Pass 4 already does for consumed runs (`skills/do-work/actions/cleanup.md:130`).
- The existing exact-`consumed` sweep keeps working as today.
- Update Pass 4's prose in `skills/do-work/actions/cleanup.md` to state the stale condition and the flag.

## Constraints

- Work items are still never deleted by cleanup; run scratch is not a work item.
- Tracked deliverables under `do-work/deliverables/` are out of scope (dropped at triage: git keeps them).
- Do not grow the status parser to accept free-form trailing notes; the stale condition makes the manifest wording irrelevant.

## Builder Guidance

Time alone is not authorization: the 14-day age is one of four conditions, never sufficient alone. When live-session evidence cannot be read, treat the run as held. Name the run-to-REQ link by the condition "a REQ id written in the run directory's manifest", and say in the action what happens to a run with no manifest.

## Red-Green Proof

**RED prompt/case:** A fixture with four run directories, each unchanged for 20 days: run A names only an archived completed REQ; run B names a REQ in `do-work/queue/`; run C names an archived REQ and has `Status: consumed  # note`; run D names only an archived completed REQ but is held by a live session. Run `cleanup --dry-run`.
**Why RED now:** Pass 4 reports nothing sweepable for any of them.
**GREEN when:** A and C are listed as stale with their sizes; B and D are kept, each with its reason. With the explicit flag, A and C are deleted and B and D stay. Without the flag, nothing is deleted. A fixture with no stale runs gives the same Pass 4 output as today. Proven by Go tests in `internal/cleanup` (names chosen by the builder).
**Verify repair (2026-12-03):** added the input's "no live session holds it" condition, run D, and the unchanged-output case.
**Validation:** Inferred during capture

## Finding Provenance

Finding 8, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C8, run scratch and deliverables** (`actions/cleanup.md:125-126`): retire unconsumed run directories and old deliverables with proof that the run ended."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:180`; `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:337-344`; this repo: 67 run directories, 14 consumed-with-note, 0 swept by `cleanup --dry-run`.
- **Surface-cost:** Earned — incident: 67 unswept run directories here and 5.2 GB in the consumer; cost: one predicate in the existing Pass 4; test: the fixture above.
- **Verdict:** Accept, narrowed (cleanup Pass 4 instead of `retire --runs`; deliverables dropped).
- **Remedy:** when a run directory is stale, cleanup lists it with its size, and deletes it only with an explicit flag.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "cleanup classifiers" (families `time-is-not-authorization`, `ignored-path-is-expendable`).
- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "changing cleanup action prose".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C8 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*
