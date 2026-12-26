# Builder brief for REQ-889

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-889-move-old-changelog-entries-to-the-archive`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-889-handback.md`
- Subject prefix of every commit: `[REQ-889] `
- Extra crew files to read: none
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/assets/REQ-889-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-254/input.md`

## Notes from the coordinator
This request is about the changelog, so you do edit both `CHANGELOG.md` copies here. Do not add a release entry and do not touch `VERSION`. New entries will be put above yours while you work, so leave the top of the entry list alone: change only the header link list and cut the old tail. Move text with a script, never by retyping, and prove byte for byte that kept part + archive part equal the old file.

---

# The request (copy of the working file)

---
id: REQ-889
title: '[impact-negligible] The installed changelog keeps only the newest 30 entries'
status: claimed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: general
prime_files: [_dev/primes/prime-releases.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-mechanical
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T18:34:46Z
route: A
estimate:
  p50_active_minutes: 5
  confidence: high
  calculated_at: 2026-12-26T18:36:01Z
  basis:
    - trivial short-circuit
---
# The installed changelog keeps only the newest 30 entries
## What
`skills/do-work/CHANGELOG.md` carries 341 entries, back to 0.303.7, into each project. Move the entries after the newest 30 to a new file under `docs/changelog/`, as was done five times before.

## Why
The file has 341 entries and 2,652 lines in v0.360.0. The update command shows only the newest few.

## Detailed Requirements
- Cut both copies, the root `CHANGELOG.md` and `skills/do-work/CHANGELOG.md`, in the same commit. They must stay identical, because `release_mirrors.go` and the package contract test check it.
- Name the archive like the others (`CHANGELOG-<date>-up-to-v<version>.md`) and add its link to the header list.
- Write the condition for the next cut in one sentence in `_dev/primes/prime-releases.md`.

## Red-Green Proof
**RED prompt/case:** `grep -c "^## 0\." skills/do-work/CHANGELOG.md`

**Why RED now:** It prints 341.

**GREEN when:** It prints about 30, every removed entry is byte for byte in the new archive file, and `_dev/tests/shipped-package-reference-contract.sh` passes.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Do not add an automatic cut to the release command. The request proposed one, but both reviewers advised against it: that command checks exact old bytes and mirrors, and the one-time cut does not need new code.
- Known small loss: the check for a reused title sees only the live file.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm on the move. The number 30 is approximate. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Finding Provenance
- **Finding:** C3, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "336 old entries. The update shows only the newest"
- **Verdict:** Accept
- **Evidence:** v0.360.0: 341 entries, both copies identical.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-889-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C3 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
