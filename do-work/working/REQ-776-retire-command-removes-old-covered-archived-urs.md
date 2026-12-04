---
id: REQ-776
title: 'Retire command removes old covered archived URs'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-777, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-775, REQ-778]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
claimed_at: 2026-12-04T00:44:06Z
---
# Retire Command Removes Old Covered Archived URs

## What

Add `do-work retire [--older-than 30d] [--dry-run] [--commit]`: a deterministic command, with no model, that removes finished UR folders from `do-work/archive/` when they are old enough and their feature areas are covered by the baseline. Git history keeps every removed file, and `do-work/archive/retired.md` keeps one lookup line per removed id.

## Why

Nothing in the suite removes a finished work item. `skills/do-work/actions/cleanup.md:16` says cleanup "never deletes" work items, and `:128` says URs and REQs are "only ever moved, never deleted". On the consumer repo the archive is 2,639 tracked files in 486 UR folders, the largest tracked folder, and every search returns old REQs that contradict newer ones. The owner cannot delete it by hand, because the id allocator, the board and many doc links read it. The owner: "they are still in git, so you don't need to be too scared of deleting things".

## Detailed Requirements

- A UR is eligible when all of these hold: it sits in `do-work/archive/`; every REQ that names it in `user_request:` is terminally resolved (the Pass 1 closure predicate, `skills/do-work/actions/cleanup.md:54`); its newest `completed_at` is older than the limit; it is not under `archive/hold/`; and every feature area its REQs map to is `covered` in `docs/product-requirements/areas.md`.
- A REQ maps to an area through `prime_files`. A REQ with no usable `prime_files` holds its UR until the area map assigns it.
- For each eligible UR the command:
  1. appends one line per REQ and one for the UR to `do-work/archive/retired.md`, holding the id, the title, the exact path and, for a REQ, the first sentence of its own `## What` section copied by the program, under a batch heading that names one commit containing every listed path;
  2. rewrites each inbound link in tracked files outside `do-work/` so it keeps its label and points at that id's anchor in `retired.md` (reuse the Repoint Documentation Links step, `skills/do-work/actions/cleanup.md:172-189`);
  3. removes the folder with `git rm`;
  4. commits by exact path.
- It works in its own worktree and rechecks eligibility against the integration tip before it integrates (the Pass 5 pattern, `skills/do-work/actions/cleanup.md:134-138`).
- It holds a UR, and reports why, when a tracked file outside `do-work/` embeds one of its assets as an image, or opens one of its files by path in code.
- `--dry-run` prints the full plan and the held list with each reason.
- A new `do-work show REQ-NNN` subcommand (the CLI has none today) prints a retired file from git by its lookup line. The batch commit also serves `git grep <text> <commit> -- do-work/archive` for a search by content.
- A new `actions/retire.md` documents the command, routed from `skills/do-work/SKILL.md`.
- `retire` never runs automatically, never touches `queue/`, `working/`, `user-requests/` or `archive/hold/`, and never rewrites git history.

## Constraints

- No model-written summary per retired REQ; the lookup line plus git history is the whole record. The `## What` sentence is copied, never rewritten.
- Write `retired.md` lines in the grammar REQ-777 (id allocators never reuse a retired id) defines, through its shared parser.
- Untracked files are out of scope here; run scratch is REQ-781's.

## Dependencies

- REQ-775 (baseline action): defines `areas.md`, which the coverage gate reads.
- REQ-778 (archive readers treat a retired id as resolved): must ship first so no retired id ever reads as missing. It depends on REQ-777, so the allocators also ship first.
- REQ-780 (cleanup wording) depends on this REQ.

## Builder Guidance

The command deletes tracked files, so follow the suite's commit-preflight and exact-path rules; a bare invocation must not mutate (`--dry-run` is the default or the plan is printed before anything changes, builder's choice, stated in the action). Reuse existing cleanup helpers for the closure predicate, link repointing and worktree recheck rather than copying them.

## Red-Green Proof

**RED prompt/case:** A fixture with four archived URs: old and covered, old and not covered, recent, and old and covered but under `archive/hold/`. Run `do-work retire --dry-run`.
**Why RED now:** No `retire` command exists.
**GREEN when:** `--dry-run` lists exactly the first as eligible and names the reason for each of the other three (the fourth as held). After `--commit`: the folder is gone, `retired.md` has its lines, `do-work show` prints the old REQ text byte for byte, a doc that linked the REQ still has a valid relative link, and every file under `queue/`, `working/`, `user-requests/` and `archive/hold/` is byte-identical to before. `cleanup` output on a repo with nothing to retire and no stale runs is unchanged. Proven by Go tests in the new retire package (names chosen by the builder) covering each of these cases.
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 2, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C2, new action `retire`** (`actions/retire.md` plus a deterministic CLI command): remove finished UR folders older than a limit, only when their feature areas are covered by the baseline."
- **Original severity:** none given ("No incident: this is a size and consistency finding").
- **Evidence:** `skills/do-work/actions/cleanup.md:16` and `:128`; this repo's archive is 200 entries and 36 MB; the consumer's is 2,639 files.
- **Surface-cost:** Flagged — no incident, a size finding. Adds a CLI command, a lookup file every reader must honor, and link rewriting. The user accepted that cost.
- **Verdict:** Discuss; user answered Accept on 2026-12-03.
- **Remedy:** deterministic `retire` with dry-run, lookup lines, link repointing, holds, own-worktree recheck, and `do-work show`.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "new CLI command that deletes tracked files".
- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "new action file and routing".

## AI Execution State (P-A-U Loop)

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C2 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*
