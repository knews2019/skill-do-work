# Builder brief for REQ-890

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-890-remove-the-unused-prompt-library`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-890-handback.md`
- Subject prefix of every commit: `[REQ-890] `
- Extra crew files to read: `maintenance.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-890-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base already has these cuts merged: the interview tool (REQ-891), the memory engine (REQ-892), the portfolio and video tool (REQ-906). So the notes name some places that are gone.
REQ-893 runs at the same time and changes the crew-file links in the knowledge actions. Do not touch those lines in files you keep. You delete `actions/prompts.md`, so REQ-893 leaves that file alone.
`adr` must load the decision-log prompt directly. Follow the route yourself once, from the router row to the prompt file, and check that every path on the way exists.
Before you delete, run `git grep` for each file name, for `prompts run`, `do-work-knowledge prompts` and `prompts-guide` in `skills/`, `docs/`, `_dev/`, `README.md` and `suite/`. History files (changelogs, archived records, lessons that tell the past) stay.
Checks at the end: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/staged-skills-contract.sh`. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-890
title: 'Remove the prompt library and keep only the decision-log prompt'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-mechanical
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:22:03Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T19:22:13Z
  basis:
    - Route A
    - 28-file write set
    - 3 acceptance criteria
---
# Remove the prompt library and keep only the decision-log prompt
## What
`skills/do-work-knowledge/prompts/` ships 17 prompts. Remove 16 of them, the `prompts` command, its index and its guide. Keep `architecture-decisions-log_create-or-expand.md` and route `adr` straight to it.

## Why
No session ran one of the 16 in 30 days, and the typed history since January 2026 has none either.

## Detailed Requirements
- Delete the 16 prompt files, `prompts/README.md`, `actions/prompts.md` and `docs/prompts-guide.md`.
- Remove the router row, the help lines and every mention of `prompts run` in the shipped text.
- Carry over the one rule that still matters: prompts of a project itself run only after the user agreed. If any kept text still offers to run them, that rule stays with it.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work-knowledge/prompts | wc -l`

**Why RED now:** It prints 18.

**GREEN when:** Only the decision-log prompt is left, `do-work-knowledge adr` still loads it, and `_dev/tests/shipped-package-reference-contract.sh` and `_dev/tests/staged-skills-contract.sh` pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Three of the 16 (`dark-code-kit_*`) are code-review prompts and not business texts. The user approved removing them too. Git history is then the only copy.
- An earlier plan wanted to move the library to its own repository. The approval of 2026-12-25 replaces it.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C4, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Prompt library: 16 of 17 prompts, the `prompts` command, its index and guide | 2,242 | No session ran one in 30 days"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 17 prompts and the index are still there. v0.357.0 changed only the closing text of `actions/prompts.md`.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-890-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C4 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
