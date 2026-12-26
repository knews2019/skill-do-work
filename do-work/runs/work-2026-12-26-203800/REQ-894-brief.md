# Builder brief for REQ-894

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-894-remove-board-copies-of-cli-commands`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-894-handback.md`
- Subject prefix of every commit: `[REQ-894] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-894-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-902 (more board cleanup) follows on top of your branch. Do not start its work.

---

# The request (copy of the working file)

---
id: REQ-894
title: '[impact-negligible] Remove the board copies of four CLI commands'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:34:47Z
route: A
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - Route A
    - 12-file write set
    - 5 acceptance criteria
    - cross-route regression gates
---
# Remove the board copies of four CLI commands
## What
`next-req`, `next-version`, `now` and `frontmatter` exist in the board program and in the CLI. Remove the board copies.

## Why
No shipped action, recipe or project calls them. Two copies of the same rules can drift.

## Detailed Requirements
- Remove the four commands and their tests in `skills/do-work-board/tools/queue-kanban/` (`allocate.go`, `release.go`, `frontmatter_cli.go`, `main.go`).
- Keep `readRetiredRecords`, `readCurrentVersion`, `readChangelogEntries`, `compareSemanticVersions` and `request-commits`. Rewrite the two retired-id tests to check `readRetiredRecords` directly.
- Point the three suite tests that call `next-req` to the CLI: `capture_files_test.go`, `_dev/tests/archive-consumer-behavior.py` and the text check in `staged-skills-contract.sh`.
- Texts that name `queue-kanban now` name `do-work-cli now`.
- Remove or move the rules for these commands in `docs/product-requirements/kanban-board.md`, and fix the link to them in `core-cli.md`.

## Red-Green Proof
**RED prompt/case:** `queue-kanban next-req --help` and the three others

**Why RED now:** The board program accepts them.

**GREEN when:** The board program refuses all four as unknown commands. `git grep -n "queue-kanban next-req" -- skills _dev docs/product-requirements` finds nothing, and the board tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. A trial deletion built and the remaining release, version and changelog tests passed. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C6, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Board copies of CLI commands | 1,143 | Four commands exist in two programs"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `allocate.go`, `release.go` and `frontmatter_cli.go` are unchanged in size.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-894-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C6 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
