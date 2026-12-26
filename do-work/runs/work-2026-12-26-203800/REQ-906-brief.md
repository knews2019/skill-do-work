# Builder brief for REQ-906

Read the common rules first and follow them: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/common-brief.md`

- Act as a pragmatic senior developer. Use judgement, not pedantry.
- Build only what the REQ asks. No extra options, layers or refactors.
- If a question comes up, use the REQ's recommended answer or a sensible default, record it and continue. Report BLOCKED only when no sensible default exists. Never ask and wait.

- Branch name for `git branch -m`: `worktree-agent-REQ-906-remove-the-portfolio-and-video-tool`
- Hand-back file: `/Users/t2/2code/skill-do-work2/do-work/runs/work-2026-12-26-203800/REQ-906-handback.md`
- Subject prefix of every commit: `[REQ-906] `
- Extra crew files to read: `maintenance.md`, `go-style.md`
- Guidance, not override: `skills/do-work/specs/refactor.md`
- Audit notes, read the matching section before each cut: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/assets/REQ-906-audit-notes.md`
- The full input of the user, for context only: `/Users/t2/2code/skill-do-work2/do-work/user-requests/UR-255/input.md`

## Notes from the coordinator
Another builder removes the memory engine (REQ-892) at the same time. In `command_usage.go`, `staged-skills-contract.sh`, `prescribed-shell-canonicalization.sh`, `retired-core-moved-command-triggers.tsv`, `prescribed-shell-primitives.md`, `command-line-guide.md`, `justfile.template`, `justfile`, README and the help menus touch only the lines about the portfolio and the video tool.
The narration rows in the toolbox router and help were changed today (REQ-915, REQ-916, REQ-917). Leave them as they are.

---

# The request (copy of the working file)

---
id: REQ-906
title: 'Remove the portfolio and video tool'
status: claimed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: general
prime_files: [_dev/primes/prime-action-files.md, skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:43:14Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T18:43:26Z
  basis:
    - Route A
    - 22-file write set
    - 6 acceptance criteria
    - cross-route regression gates
---
# Remove the portfolio and video tool
## What
`present-work` writes a portfolio of all finished work, and `present-video` makes a Remotion video project. Remove both, their guides and the `publish-portfolio-summary` command.

## Why
The last portfolio on this computer is from 2026-04-22 and the last video from 2026-06-16. The user agreed on 2026-12-25 and knows that no other command replaces these two abilities.

## Detailed Requirements
- Delete `actions/present-work.md`, `actions/present-video.md`, `docs/present-work-guide.md`, `docs/present-video-guide.md` in the toolbox package, and `internal/toolboxcommands/portfolio.go` with its test and its registration in `commands.go`.
- Move `repositoryPath` and `absoluteFromRoot` out of `portfolio.go` first. Other files of the package and `mutation_test.go` use them.
- Keep `completed-work-presentation-reference.md`. `ai-report`, `architecture-report` and `stakeholder-report` read it.
- Update the texts that send a reader to the two commands: `ai-report.md` (three links), `ai-report-guide.md`, `tutorial.md`, line 3 of `anti-slop.md` and `prompt-injection.md`, `completed-work-presentation-reference.md`, both help menus, the toolbox router, the README, `command-line-guide.md` and the portfolio section of `prescribed-shell-primitives.md`.
- Remove the `publish-portfolio-summary` recipe and its shell case, and the rows in `retired-core-moved-command-triggers.tsv` with their count. Update `staged-skills-contract.sh` and `prescribed-shell-canonicalization.sh`.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -l -e present-work -e present-video -e publish-portfolio-summary -- skills | grep -v -e CHANGELOG -e testdata`

**Why RED now:** It lists the actions, the guides, the command, the recipe and the texts that link to them.

**GREEN when:** It lists nothing. `ai-report`, `architecture-report` and `stakeholder-report` still load their shared reference, `go build ./...` passes, and `_dev/tests/shipped-package-reference-contract.sh` finds no dead link.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- Existing portfolio files and video folders in consumer projects stay as they are.
- The source request says that `ai-report` replaced these tools. That is wrong. `ai-report` explains one piece of work. Do not repeat the claim in the changelog.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Git history keeps the code. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `_dev/primes/lessons-action-files.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C8, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "C8 | `present-work`, `present-video`, portfolio | 539 | Replaced by `ai-report`"
- **Verdict:** Accept
- **Evidence:** v0.360.0: both actions, both guides and `portfolio.go` are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-893 (one copy of each crew rule file) also edits `anti-slop.md` and `prompt-injection.md`, with another goal.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-906-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding C8 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*
