---
id: REQ-892
title: 'Remove the memory engine and close its trial'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-891]
claimed_at: 2026-12-26T18:43:13Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T18:43:25Z
  basis:
    - Route A
    - 30-file write set
    - 8 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T18:43:26Z
builder_handback_at: 2026-12-26T19:18:37Z
integration_at: 2026-12-26T19:18:38Z
review_at: 2026-12-26T19:23:40Z
remediation_at: 2026-12-26T19:23:40Z
re_review_at: 2026-12-26T19:28:12Z
commit: fc832461fce735eafe2d63ddd7afb6f4dfa4aed4
heavy_verified_at: 2026-12-26T19:52:49Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:54:05Z
release_at: 2026-12-26T19:54:05Z
---
# Remove the memory engine and close its trial
## What
The knowledge package has an experimental memory store with eight commands and two hooks. Remove it and close the decision record ADR-017 (the parallel memory-engine trial) as not adopted.

## Why
The trial never started. No project has a memory store, a ledger or an installed hook.

## Detailed Requirements
- Delete `actions/memory.md`, `memory-reference.md`, `memory-value.md`, `setup-memory.md`, the package folders `hooks/` and `scripts/`, `internal/knowledgecommands/memory_*.go`, `internal/hookcommands/memory_*.go` and their tests.
- **Keep the knowledge-base half of the audit.** `memory-audit --engine bkb` measures whether a `docs/kb/` wiki is used, and ADR-017 records it as a wish of the user. Move it under a `bkb` name with the ledger lines in `bkb.md` that it reads. The upstream request did not mention this part.
- Give `dream.md` a new default, because it starts at `./memory/`.
- Remove the router row, help lines, `memory-*` recipes, the "Lightweight memory" rules in `docs/product-requirements/knowledge-base.md`, and the memory cases in `_dev/tests`.
- Keep `internal/settingshooks`, because the installer uses it, and keep the `session-start` command.
- Before you delete a file that loads `prompt-injection.md`, check that no kept action relied on that load.
- `internal/commandruntime/command_usage.go` holds the usage text of every command since v0.360.0. Remove the entries of deleted commands and options there too. `cmd/do-work-cli/command_usage_test.go` compares both.

## Red-Green Proof
**RED prompt/case:** `git grep -l -e memory-remember -e memory-session-start -- skills | grep -v CHANGELOG`

**Why RED now:** It lists the actions, the commands, the hooks and the recipes.

**GREEN when:** It lists nothing. The audit of the knowledge base still works under its new name on this repository's own wiki, and `go build ./...` and the kept tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- ADR-017 says that ending the trial is a human decision. The user took it on 2026-12-25.
- The request said that the trial "ended in August". That is not exact: no ledger data ever existed, so its four weeks never began.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-891 (Remove the interview tool) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the removal. How the kept audit is named is open. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** C2, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`, no severity given
- **Verbatim claim:** "Memory engine | 2,860 | The trial ended in August. No project has memory data"
- **Verdict:** Accept
- **Evidence:** v0.360.0: all files are still there. `memory-value.md:13` still says "a verdict is due".
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-892-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding C2 in `2026-12-25_do-work-upstream-suggestion-remove-unused-features.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/tests/fixtures/retired-core-moved-command-triggers.tsv` (modified)
- `_dev/tests/install-suite-behavior.sh` (modified)
- `_dev/tests/prescribed-shell-canonicalization.sh` (modified)
- `_dev/tests/prescribed-shell-cases/install-memory-hooks.sh` (deleted)
- `_dev/tests/prescribed-shell-cases/lexical-memory-recall.sh` (deleted)
- `_dev/tests/prescribed-shell-harness.sh` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)
- `_dev/tests/update-script-behavior.sh` (modified)
- `docs/decisions/log.md` (modified)
- `docs/decisions/records/adr-017-run-a-parallel-memory-engine-experiment-with-usage-ledgers.md` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/knowledge-base.md` (modified)
- `justfile` (modified)
- `skills/do-work-board/justfile.template` (modified)
- `skills/do-work-knowledge/SKILL.md` (modified)
- `skills/do-work-knowledge/actions/bkb.md` (modified)
- `skills/do-work-knowledge/actions/dream.md` (modified)
- `skills/do-work-knowledge/actions/help.md` (modified)
- `skills/do-work-knowledge/actions/memory-reference.md` (deleted)
- `skills/do-work-knowledge/actions/memory-value.md` (deleted)
- `skills/do-work-knowledge/actions/memory.md` (deleted)
- `skills/do-work-knowledge/actions/setup-memory.md` (deleted)
- `skills/do-work-knowledge/docs/bkb-guide.md` (modified)
- `skills/do-work-knowledge/docs/dream-guide.md` (modified)
- `skills/do-work-knowledge/hooks/memory-hooks.json` (deleted)
- `skills/do-work-knowledge/hooks/memory-session-start.sh` (deleted)
- `skills/do-work-knowledge/hooks/memory-stop-capture.sh` (deleted)
- `skills/do-work-knowledge/scripts/install-memory-hooks.sh` (deleted)
- `skills/do-work-knowledge/scripts/lexical-memory-recall.sh` (deleted)
- `skills/do-work-toolbox/SKILL.md` (modified)
- `skills/do-work-toolbox/actions/install.md` (modified)
- `skills/do-work/SKILL.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/docs/command-line-guide.md` (modified)
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/memory_capture.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/memory_capture_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/memory_start.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/memory_start_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/hookcommands/session_start_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_scan_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_usage_audit.go` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_usage_audit_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/memory_commands.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/memory_commands_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/transaction_files.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/settingshooks/settings_hooks.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/settingshooks/settings_hooks_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Removed the experimental memory engine: four actions, two hooks, two scripts, the memory commands and their recipes. The check that shows whether a knowledge base is used stays as bkb usage-audit. Install and update remove the two old hook entries. ADR-017 is closed as declined.

## Decisions

- D-01: The kept audit is `bkb-usage-audit` and `bkb usage-audit`. It takes the same folder arguments as other `bkb` commands. `--engine` and `--memory-root` are gone.
  Value: the name says what is measured. Risk: a script that calls `memory-audit` stops working.
- D-02: Kept a `just` recipe for it under the new name.
  Value: the user can still run the audit from `just`. Risk: none found.
- D-03: `dream` now looks at `docs/kb/wiki` first. `./memory` stays as the last fallback.
  Value: people with a `memory/` folder can still consolidate it. Risk: with both folders, `dream` without a path now picks the wiki.
- D-04: Install and update now remove the two memory hook entries. A user's own hook with the same file name in another folder stays (tested).
  Value: no broken hooks left after reinstall or a later update. Risk: the first update to this release is run by the old program, so it does not remove them. The changelog draft names the by-hand step. A missing hook script shows an error but does not block the session.
- D-05: The retired hook paths stay written in full in `settingshooks`. I did not split the strings to make the GREEN command come out empty.
  Value: the paths are findable by search. Risk: the literal GREEN line of the REQ is not met.
- D-06: Deleted `transaction_files.go`. Only memory used it. Its race and link-refusal tests went with it, because the code they tested is gone and no kept command uses it.
  Value: less code. Risk: someone who wants that writer again must take it from 0.365.0.
- D-07: Ledger line format is unchanged, so old `docs/kb/` ledgers still count.
- D-08: Changed `_dev/primes/prime-releases.md` (outside the request) because the gate was red on the base commit and the REQ requires a green gate. It may conflict with another builder if they fixed the same line. Keep either wording.

## Discovered Tasks

- The first update to this release leaves the two memory hook entries in `.claude/settings.json`. Any hook removal done by an update has this delay, because the old program runs it. Matters for other removals in this batch. impact-rule-change → report only
- `_dev/tests/audit-lockins.sh` was red on the base commit since `769bce17b` (REQ-889). Fixed here. impact-negligible → report only
- `suiteinstall` `TestEveryShippedManagedDefinitionRejectsAnExteriorCollision` was red on the base commit (37 recipes, 43 expected). I set it to 32. If another branch adds or removes recipes, set the number again after the merge. impact-rule-change → report only
- `dream-scan` without a path fails on this repository: it picks `docs/kb`, which has no index file. The Go lookup was not changed here. The recipe and the action pass a path. impact-negligible → report only
- `gittransaction` `PrivateUntrackedTargetPaths` and `RecordPublished` have no production caller left. Their core-cli rules are still in `docs/product-requirements/core-cli.md`. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. All named files are gone, and the audit works under its new name on this repository's own wiki. The search from the request still lists two files, `settings_hooks.go` and its test. They name the old hook paths so that install and update can remove them from a project's settings, which the request does not forbid, so I accept it. Own check after joining with `main`: `go vet ./...` passes, the recipe test counts 31, and `audit-lockins.sh` passes. Known limit: the first update is run by the old program, so it leaves the two hook entries, and the next update removes them. No known project has these hooks.

## Remediation

Round 1. One of four findings accepted and repaired (`d62388f55`).

- F3: `SessionStart` keeps its place in the settings when its only entry was the old memory hook, or when its list was empty. Empty events are now dropped after the shipped hooks are added. The coordinator had suggested to swap the two steps. The builder showed that this would add the core hook twice in some settings, and kept the order.
- The rule "Settings composition keeps the project's settings" names the two old memory hooks.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go vet ./...`, `go test -p 2` for `settingshooks`, `knowledgecommands`, `hookcommands` and `suiteinstall`, `audit-lockins.sh`, `shipped-package-reference-contract.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git grep -l -e memory-remember -e memory-session-start -- skills | grep -v CHANGELOG`: ✗ ten files → ✓ two, which name the old hooks to remove them from the settings. `bkb-usage-audit` gives the same evidence on this repository's wiki as `memory-audit --engine bkb` in 0.365.0.

**New tests added:** cases for the two old hooks in `settings_hooks_test.go` and for the audit in `bkb_usage_audit_test.go`.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Four blocking findings, one accepted (F3).

- F3 (accepted): when `SessionStart` holds only the old memory hook, or is an empty list, the install deletes the key and adds it again at the end. The rule "Settings composition keeps the project's settings" promises to keep the order. The rule text also does not name the two old memory hooks.
- F1 (declined): the first update from 0.365.0 leaves the two old hook entries, because the old program runs that update. True, and the builder reported it (D-04). The request says to delete the `hooks/` folder, the trial never started, and no project has these hooks. A missing script shows an error line and does not stop a session. The release note names the two entries to delete by hand.
- F2 (declined): a user hook such as `backups/.claude/skills/do-work-knowledge/hooks/memory-stop-capture.sh.local` would be removed too. The same way of matching has served the older pipeline guard for months, and nobody runs a hook from such a path.
- F4 (declined): the events `inject` and `capture` count differently now. Only the removed memory engine wrote them. The ledger of a knowledge base holds `query`, `ingest` and `hit_cited`. On this repository's wiki the reviewer got the same evidence as with 0.365.0.

The reviewer also proved: both modules build, the audit works under its new name, cleanup runs after an update, and broken settings are refused without a change.

### Fix check

Same reviewer: approved. Eight real installations in scratch projects covered the four cases. `SessionStart` keeps its place, `Stop` behaves as before, and a second installation changes nothing. The reviewer named no fact against the three declined findings.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `ba6adad840bf63efa544732f80bb2bd793fcd4bd`
- Target revision: `fc832461fce735eafe2d63ddd7afb6f4dfa4aed4`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: _dev/evals/cases/empty-folders-lose-no-command/case.json, _dev/evals/cases/empty-folders-lose-no-command/check.py, _dev/evals/cases/empty-folders-lose-no-command/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, justfile

## Heavy Verification Result

- **Target revision:** `fc832461fce735eafe2d63ddd7afb6f4dfa4aed4`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:43:26Z to 2026-12-26T19:18:41Z: 35m 15s total, 35m 15s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 35m 11s | 1 |
| handback-merge | 4s | 1 |

Slowest stage: builder-work / builder worktree build, 35m 11s, outcome success.
