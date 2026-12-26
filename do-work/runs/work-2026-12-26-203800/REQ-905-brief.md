# Builder brief for REQ-905

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-905-cleanup-leaves-foreign-folders-alone`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-905-handback.md`
- Subject prefix of every commit: `[REQ-905] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-905-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-888 is merged and in your base: `.gitattributes` already excludes `/skills/**/*_test.go` and `/skills/**/testdata/**`. Add your lines beside them.
Another builder removes the metadata repairs from the CLI (REQ-907) and another removes the guess-based recovery (REQ-886) at the same time. In `lessons-do-work-cli.md`, `prime-do-work-cli.md` and `command_usage.go` touch only your own lines. The notes you export-ignore stay in the repository unchanged, except for links.

---

# The request (copy of the working file)

---
id: REQ-905
title: '`cleanup` reports a foreign `do-work` folder instead of moving it'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work/tools/prime-do-work-update.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [skills/do-work/tools/lessons-do-work-update.md, _dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T18:46:33Z
route: A
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-26T18:46:35Z
  basis:
    - Route A
    - 10-file write set
    - 3 acceptance criteria
    - cross-route regression gates
---
# `cleanup` reports a foreign `do-work` folder instead of moving it
## What
`cleanup` moves any folder named `do-work` into the main queue. Let it report the folder and move nothing. Also stop installing four maintainer notes that belong to this repository.

## Why
The folder belongs to something else, for example an imported project, so moving it mixes two histories. About 451 lines go with it, most of them the four notes.

## Detailed Requirements
- Four maintainer notes (`prime-` and `lessons-` files under `skills/do-work/tools/`) (about 415 lines). Keep them in the repo, add `export-ignore` lines. Notes: `core-support-3`.
- `cleanup` moves any folder named `do-work` into the queue (`planLegacyContexts`) (about 36 lines). Report the folder, never move it. Notes: `cli-finalize-cleanup-6`.
- Keep the part of the same function that handles `archive/user-requests`.

## Red-Green Proof
**RED prompt/case:** In a scratch repository whose own queue has only `UR-001`, commit a folder `tools/example/do-work/` with a `user-requests/UR-002/input.md` and a `queue/REQ-005-x.md`. Run `do-work-cli cleanup --dry-run`.

**Why RED now:** Run on a build of v0.360.0 on 2026-12-25: the plan moves both files into the main queue. A folder with a number that the main queue also has is refused, but only while the main record exists. After that record is retired, two different requests share one number.

**GREEN when:** `TestLegacyContextIsConsolidatedAndMisplacedItemsAreIndependent` is rewritten: `cleanup` reports the folder in one finding and moves nothing. The archive no longer contains the four maintainer notes.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Agents in consumer projects opened these notes 17 times in 30 days. Link the GitHub copy where a shipped text points to them.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T11, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T11, Package and cleanup"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-905-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T11 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
