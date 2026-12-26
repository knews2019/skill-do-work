# Builder brief for REQ-902

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-902-remove-leftovers-from-the-board`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-902-handback.md`
- Subject prefix of every commit: `[REQ-902] `
- Extra crew files to read: `backend.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-902-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
REQ-894 (board copies of CLI commands) is merged and in your base, so `release.go`, `model.go` and `main.go` are already shorter than the notes say.
Follow the order in the request: the field-list test first, then the cuts. Do each row in its own commit, so one row can be reverted alone.
Both heavy lanes of the board (JavaScript and browser) are part of the GREEN condition, so you may run these two lanes yourself. Set `QUEUE_KANBAN_BROWSER="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"`. Run them once at the end, not after each row.
The three new views (Triage, Split pane, UR tracks) were released today and use the page scripts. Check that a helper you call unused is not used there.
`doctor` lives in `do-work-cli`. Other builders change `internal/finalization/` and the metadata repairs at the same time, so keep the empty-status check small and local.

---

# The request (copy of the working file)

---
id: REQ-902
title: '[impact-negligible] Remove unused fields, checks and page code from the board'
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
depends_on: [REQ-894]
claimed_at: 2026-12-26T18:46:32Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T18:46:34Z
  basis:
    - Route A
    - 24-file write set
    - 9 acceptance criteria
    - browser evidence
    - cross-route regression gates
---
# Remove unused fields, checks and page code from the board
## What
An audit found 9 small leftovers of one kind: board. Cut each one as listed below.

## Why
Together about 564 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Release checks that only work in the suite repo (`appendReleaseFindings`) (about 226 lines). Write the small check in `_dev/tests` first. Notes: `board-go-5`.
- Ticket fields declared twice (`generate.go`, `model.go`) (about 128 lines). First a test that lists the allowed output fields, so no private path gets out. Notes: `board-go-6`.
- 19 fields the page never reads, `buildDependencyGraph` (about 46 lines). Sum `len(DependsOn)` instead. Notes: `board-go-9`.
- Three checks that `doctor` does too (about 37 lines). `doctor` must report an empty status first. Notes: `board-go-10`.
- Helpers written twice in the page scripts (about 37 lines). Run both heavy lanes. Notes: `board-web-8`.
- Guards that serve only test stubs (about 30 lines). Keep the null checks for rows that are not drawn. Notes: `board-web-7`.
- Status colours written four times (about 29 lines). Unknown status stays last. Notes: `board-web-4`.
- Two functions and two style entries without a user (about 19 lines). Move the comment above `timelineTabbableRequestIndex`. Notes: `board-web-9`.
- A 50 ms timer that never stops (about 12 lines). Keep the `ResizeObserver`. Notes: `board-web-5`.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e buildDependencyGraph -e appendReleaseFindings -- skills/do-work-board`

**Why RED now:** It finds both.

**GREEN when:** It finds neither. A new test compares the fields that the board writes with a fixed list, and both heavy lanes pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Do the new field-list test first, so no private path gets into the page.
- The restore of old files after a failed board export stays until the user decides about it.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-894 (Remove the board copies of four CLI commands) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T8, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T8, Board"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-902-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T8 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*
