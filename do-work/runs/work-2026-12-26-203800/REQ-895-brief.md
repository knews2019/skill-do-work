# Builder brief for REQ-895

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-895-shorten-long-comments-in-the-board-code`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-895-handback.md`
- Subject prefix of every commit: `[REQ-895] `
- Extra crew files to read: `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-895-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base has REQ-902 merged, so many board files are shorter than the notes say, and some of the named blocks are gone. Read the current text.
The proof that only comments changed is part of the request. Write a small throwaway script in a scratch folder (not in the repository) that removes comments from the Go files with `go/scanner` or `go/printer`, and from `web/*.js` and `web/*.css` with a real tokenizer, and compares before and after. Text inside strings, templates and regular expressions is not a comment. Put the command and its result in the hand-back.
"The installer packages" are `internal/suiteinstall`, `internal/settingshooks`, `internal/managedsection`, `internal/archivefetch` and `internal/suitemanifest` in the CLI. Only remarks about the old shell, Python and jq versions go there.
A comment that a test reads as text (search the tests for the words) must stay readable for that test.
What to keep in each block: what the code does now, the one failure it prevents, and a rule that still binds. What goes: the story of the old bug, who decided it, the version number, one-off measurements. A rejected way that somebody would try again stays, in one line (the two reviewers in the notes insist on this).
Other builders work in the CLI at the same time (REQ-896, REQ-901, REQ-893). In the CLI change only comment lines.
Checks at the end: `go vet ./...` in both modules, the board tests once with `QUEUE_KANBAN_JAVASCRIPT_PROBES=on`, `bash _dev/tests/audit-lockins.sh`. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

## Take-over: another builder began this and stopped early
The branch `worktree-agent-REQ-895-shorten-long-comments-in-the-board-code` exists and holds good first work: 12 files, about 150 lines, `main` merged in. Do not use `git branch -m`. In your own worktree run `git switch worktree-agent-REQ-895-shorten-long-comments-in-the-board-code`, then `git merge main`, and go on from there. If a file conflicts, keep main's code and shorten main's comment.
What is left is about 200 comment blocks of 8 lines or more, together about 2,700 lines. This script lists them with file, start line and length; run it from your worktree root, again after each file:
`python3 /private/tmp/claude-501/-Users-t2-2code-skill-do-work2/30948014-fee9-4df4-b9f6-25343972c1c7/scratchpad/long_comments.py 8`
The biggest files: `board-timeline.js` (46 blocks), `verify.go` (24), `model.go` (22), `board.css` (15), `board-cards.js` (8), `timeline.go` (7). In the installer packages only `archive_fetch.go`, `managed_section.go` and `install_transaction.go` still have such blocks.
Go file by file: read each block with the code under it, shorten it, commit the file. A block where every line binds stays as it is. "Done" means that each listed block was read. A comment must not name a function, field or file that no longer exists.
The earlier builder's token comparison script is in `/var/folders/2w/kw8sv6rd1z15yjykl787ryph0000gn/T/tmp.ONjg6HmfQV`. Use it or write your own; at the end compare every changed file of the branch, also `.css` and `.html`, with `main`.
In the hand-back: lines before and after, and the blocks you kept on purpose with a short reason each. Overwrite the old hand-back file.

---

# The request (copy of the working file)

---
id: REQ-895
title: '[impact-negligible] Shorten comments in the board code that retell old bugs'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:28:26Z
route: A
estimate:
  p50_active_minutes: 50
  confidence: medium
  calculated_at: 2026-12-26T19:28:27Z
  basis:
    - Route A
    - 40-file write set
    - 3 acceptance criteria
---
# Shorten comments in the board code that retell old bugs
## What
The board code has more than 100 comment blocks of 8 lines or more. Many retell an old bug, an earlier version or a rejected idea. Keep the rule and the one trap, drop the story.

## Why
Comments are 29 percent of the Go files. The git log and the request records already hold the history.

## Detailed Requirements
- Read each block in `queue-kanban/*.go` and `web/*` and shorten it to what the code does now and the failure it prevents.
- **Do not use a fixed line limit.** Both reviewers found blocks with several rules that still bind, for example `classifyWorktreeLeftover` in `verify.go`, `buildCalendar` in `model.go`, and `board-timeline.js` 1973-2006. The notes list more.
- Do the same for the remarks about the old shell, Python and jq versions in the installer packages.
- Leave short "why" comments and the comments of regression tests alone.

## Red-Green Proof
**RED prompt/case:** The comment above `schemaFieldContract` in `model.go`

**Why RED now:** It says seven fields and stands above an unrelated group, while the table has 12 rows.

**GREEN when:** Only comment lines change: the code without comments is identical before and after, and the board tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Expect 400 to 700 lines together, not a target.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
The judgement per block is with the builder. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C7, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Long comments above the code | 615 | They retell old bugs. Keep the rule, drop the story"
- **Verdict:** Accept
- **Evidence:** The files are unchanged between v0.355.3 and v0.360.0.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-895-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C7 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
