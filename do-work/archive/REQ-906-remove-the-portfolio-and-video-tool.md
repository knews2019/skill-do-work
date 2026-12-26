---
id: REQ-906
title: 'Remove the portfolio and video tool'
status: completed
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
dispatch_at: 2026-12-26T18:43:26Z
builder_handback_at: 2026-12-26T19:16:04Z
integration_at: 2026-12-26T19:16:05Z
review_at: 2026-12-26T19:20:58Z
commit: ba6adad840bf63efa544732f80bb2bd793fcd4bd
heavy_verified_at: 2026-12-26T19:52:52Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:54:02Z
release_at: 2026-12-26T19:54:02Z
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
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding C8 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/primes/lessons-action-files.md` (modified)
- `_dev/tests/fixtures/retired-core-moved-command-triggers.tsv` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `_dev/tests/prescribed-shell-cases/publish-portfolio-summary.sh` (deleted)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `justfile` (modified)
- `skills/do-work-board/justfile.template` (modified)
- `skills/do-work-knowledge/crew-members/anti-slop.md` (modified)
- `skills/do-work-knowledge/crew-members/prompt-injection.md` (modified)
- `skills/do-work-toolbox/SKILL.md` (modified)
- `skills/do-work-toolbox/actions/ai-report.md` (modified)
- `skills/do-work-toolbox/actions/completed-work-presentation-reference.md` (modified)
- `skills/do-work-toolbox/actions/help.md` (modified)
- `skills/do-work-toolbox/actions/present-video.md` (deleted)
- `skills/do-work-toolbox/actions/present-work.md` (deleted)
- `skills/do-work-toolbox/actions/tutorial.md` (modified)
- `skills/do-work-toolbox/crew-members/anti-slop.md` (modified)
- `skills/do-work-toolbox/crew-members/prompt-injection.md` (modified)
- `skills/do-work-toolbox/docs/ai-report-guide.md` (modified)
- `skills/do-work-toolbox/docs/present-video-guide.md` (deleted)
- `skills/do-work-toolbox/docs/present-work-guide.md` (deleted)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work/crew-members/anti-slop.md` (modified)
- `skills/do-work/crew-members/prompt-injection.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/mutation.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/portfolio.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/portfolio_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Removed the portfolio tool, the video tool, their guides and the publish-portfolio-summary command with its recipe. Every text that sent a reader there is updated, and the shared reference that the three report commands read stays.

## Decisions

- **D-01 (DECIDE & STATE):** Moved `absoluteFromRoot` and `repositoryPath` into `internal/toolboxcommands/mutation.go` right below `validateNoLinkedAncestors` (which `repositoryPath` calls and `mutation_test.go` already tests). Reversible by relocating to any other file in package `toolboxcommands`.
- **D-02 (DECIDE & STATE):** Left `skills/do-work-toolbox/actions/slop-check.md` and `skills/do-work-toolbox/docs/slop-check-guide.md` mentions of skipping existing `*-video/` folders unchanged, because REQ-906 preserves existing video folders in consumer projects and neither file links to `present-video`.
- **D-03 (DECIDE & STATE):** Left the synthetic anchor-slug unit-test string `"## Portfolio summary publication"` inside `_dev/tests/shipped-package-reference-contract.sh` line 923 unchanged; it tests markdown heading slugification in memory and references no file.
- **D-04 (DECIDE & STATE):** Updated `_dev/primes/lessons-action-files.md` line 175 and `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` line 231 to drop the removed action/command from live routing examples while leaving historical REQ-199 entries untouched.
- **D-05 (DECIDE & STATE):** Did not touch `docs/product-requirements/` because grep confirmed zero rules mention `present-work`, `present-video`, `portfolio`, `Remotion`, or `publish-portfolio-summary`.

## Discovered Tasks

- `_dev/tests/staged-skills-contract.sh` fails on an unrelated path from `main`: `skills/do-work/actions/work-reference.md:107: docs/lessons-auth.md` (placeholder example `required_lessons: [docs/lessons-auth.md#token-expiry]` is not in the staged-skills reference allowlist alongside `docs/prime-foo.md` / `docs/prime-bar.md`) — `impact-rule-change` → report only.

## Qualification

Passed. The typed check is satisfied. The search from the request finds nothing in `skills/` any more. Own check: the names are left only in old decision records, old notes and old release notes. The two helper functions moved first, in their own commit. The shipped recipes are now 36, and the test that counts them says 36, which also repairs the count that REQ-891 left behind.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go test -p 2` for `toolboxcommands`, `suiteinstall` and `cmd/do-work-cli`, `shipped-package-reference-contract.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git grep -l -e present-work -e present-video -e publish-portfolio-summary -- skills | grep -v -e CHANGELOG -e testdata`: ✗ 22 files → ✓ none. A scratch project updated from 0.365.0 lost the five old files and kept its own summaries and videos.

**New tests added:** none. The tests of the removed command are gone.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: approve, no blocking finding.

The reviewer installed 0.365.0 and updated it to the merged version. The five old files disappeared, and existing portfolio summaries, snapshots and video projects stayed as they were. The removed command and recipe were rejected with a clear message. No other behaviour lost its tests.

Not blocking:
- `completed-work-presentation-reference.md:3` says that `stakeholder-report` uses the same archive evidence as `ai-report`. It only inherits two sections: Safety Load Order and Collision-Safe Publication. The sentence goes into the brief of REQ-904, which rewrites this file.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `4ac6705a8fa3ba4a015c76e88a9d62d9555a006c`
- Target revision: `ba6adad840bf63efa544732f80bb2bd793fcd4bd`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/status-in-plain-words/check.py, justfile

## Heavy Verification Result

- **Target revision:** `ba6adad840bf63efa544732f80bb2bd793fcd4bd`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:43:26Z to 2026-12-26T19:16:07Z: 32m 41s total, 32m 41s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 32m 39s | 1 |
| handback-merge | 2s | 1 |

Slowest stage: builder-work / builder worktree build, 32m 39s, outcome success.
