# Builder brief for REQ-893

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-893-one-copy-of-each-crew-file`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-893-handback.md`
- Subject prefix of every commit: `[REQ-893] `
- Extra crew files to read: `maintenance.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-893-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
Your base already has these cuts merged: the interview tool (REQ-891), the memory engine (REQ-892), the portfolio and video tool (REQ-906). So `interview.md`, `memory.md`, `setup-memory.md`, `memory-value.md` and `present-work.md` are gone, and nothing loads any copy of `interviewer.md` any more. Delete all copies of it.
REQ-890 runs at the same time and deletes `skills/do-work-knowledge/actions/prompts.md`. Leave that file alone. REQ-901 runs at the same time and shortens `bkb.md` and `bkb-reference.md`: change only the load lines there.
For the wildcard in `code-review.md` follow the first reviewer's correction: a named list, not `../../do-work/crew-members/*.md`.
For each load of `prompt-injection.md`, `security.md` and `supply-chain` rules: open the target path from the folder of the file that cites it and prove that it exists. Put this list in the hand-back. Remove the "if missing, proceed" wording where the notes ask for it.
An old request file that still has a `caveman:` line must stay readable without an error. Say in the hand-back how you proved it.
Write the reversal of decision D-14 of REQ-724 where the repository keeps its decisions (`docs/decisions/`), short.
Checks at the end: `bash _dev/tests/audit-lockins.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, `bash _dev/tests/staged-skills-contract.sh`, plus the Go packages you touched in both modules. End every background command with `< /dev/null`, or a test that reads the terminal gets paused for ever.

---

# The request (copy of the working file)

---
id: REQ-893
title: '[impact-rule-change] Keep one copy of each crew rule file'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-rule-change
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T19:22:05Z
route: A
estimate:
  p50_active_minutes: 70
  confidence: medium
  calculated_at: 2026-12-26T19:22:13Z
  basis:
    - Route A
    - 55-file write set
    - 6 acceptance criteria
    - cross-route regression gates
---
# Keep one copy of each crew rule file
## What
The toolbox and knowledge packages carry 24 copies of the core crew files. Delete the copies and point to `../../do-work/crew-members/`. Also delete three core crew files that no run loads: `approach-directives`, `caveman` and `interviewer`.

## Why
15 of the 24 copies differ from the core file. One rule ("Earned defense") exists only in the core copy. Each rule change must be made three times.

## Detailed Requirements
- Delete `skills/do-work-toolbox/crew-members/` (18 files) and `skills/do-work-knowledge/crew-members/` (6 files), and change every citation to the core path. `ai-report.md` and `narrate.md` already do that.
- **Change the wildcard in `do-work-toolbox/actions/code-review.md`** ("Read any `crew-members/*.md` files if present"). After the deletion it matches nothing, and code review silently loses its rules.
- **Keep every load of `prompt-injection.md`.** Some actions say "If the file is missing, proceed without it", so a wrong path removes a guard without an error. Check `dream.md`, `bkb.md` and `baseline.md` one by one.
- Remove the `caveman` field from the shipped text, `requestmodel`, `schemanormalization` and the board model, and the directive check in `review-work.md`.
- Record openly that this replaces decision D-14 of REQ-724 (moving the standing rules into the skill), which kept a copy in each package.
- Update the required file lists in `_dev/tests/staged-skills-contract.sh` and `prescribed-shell-canonicalization.sh`.

## Red-Green Proof
**RED prompt/case:** `ls skills/do-work-toolbox/crew-members skills/do-work-knowledge/crew-members`

**Why RED now:** It lists 24 files.

**GREEN when:** Both folders are gone, every citation resolves, and `_dev/tests/shipped-package-reference-contract.sh` passes. Also check the wildcard by hand, because that test does not see it.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- All four packages are always installed together at one version, so the core path always exists.
- Before you delete a copy, compare it with the core file and carry over any rule that exists only in the copy.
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
- **Finding:** C5, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Copied crew files | 2,060 | 24 copies in two packages, and 15 have drifted from the original"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 18 and 6 copies, 11 and 4 of them differ from the core file.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-893-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C5 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
