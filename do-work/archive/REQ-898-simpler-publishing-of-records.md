---
id: REQ-898
title: '[impact-negligible] Make the code that writes request records smaller'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md]
tdd: false
maintenance: false
impact: impact-negligible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
claimed_at: 2026-12-26T18:39:11Z
route: A
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-26T18:39:13Z
  basis:
    - Route A
    - 16-file write set
    - 6 acceptance criteria
    - persistence changes
    - cross-route regression gates
dispatch_at: 2026-12-26T18:39:14Z
builder_handback_at: 2026-12-26T19:04:24Z
integration_at: 2026-12-26T19:05:18Z
remediation_at: 2026-12-26T19:12:41Z
review_at: 2026-12-26T19:12:41Z
re_review_at: 2026-12-26T19:18:57Z
commit: 18c394b5840e6947623049e3d31a32b3aa64797f
heavy_verified_at: 2026-12-26T19:52:50Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T19:53:52Z
release_at: 2026-12-26T19:53:52Z
---
# Make the code that writes request records smaller
## What
An audit found 5 small leftovers of one kind: writing and publishing records. Cut each one as listed below.

## Why
Together about 942 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Parser that checks two sentences the agent had to copy (`answer.go`) (about 367 lines). The command writes the sentences itself, with an optional note. Keep the stakeholder mode and the text `No changes needed`. Notes: `cli-publication-state-1`.
- File-swap defence for Markdown files (`publication_commands.go`, `reservations.go`) (about 230 lines). Use `rootedfs.ReadFile`. Remove the new copy when the source cannot be removed. Notes: `cli-publication-state-3`.
- Copied branches per kind of target (`git_transaction.go`) (about 170 lines). Three tests first: private targets, untracked targets, missing file. Notes: `cli-transactions-install-2`.
- Manifest fields the command computes itself (about 146 lines). Accept and ignore the old fields for one release. Notes: `cli-publication-state-6`.
- Checker that compares `calibration-log.tsv` with the request files (`state_apply.go`) (about 29 lines). Only the checker. Ending the log itself is an owner decision. Notes: `cli-publication-state-5`.
- Do each row in its own commit. This code writes the request records of every project.

## Red-Green Proof
**RED prompt/case:** `git grep -n -e StakeholderReportEvidence -e validateReleaseOwnership -e beforeReservationMarkerOpen -- "skills/**/*.go"`

**Why RED now:** It finds all three.

**GREEN when:** It finds none. New tests cover the three cases named below and a source file that cannot be removed. The package tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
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
- **Finding:** T4, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T4, Writing and publishing records"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-898-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T4 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `docs/product-requirements/core-cli.md` (modified)
- `docs/product-requirements/suite-releases.md` (modified)
- `skills/do-work/actions/clarify.md` (modified)
- `skills/do-work/actions/stakeholder-answers.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_auto_manifest_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_closure_links_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req499_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/finalization_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/answer_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/capture_files.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_manifest_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_types.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release_mirrors_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/release_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/reservations.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)

**What was done:** Cut the five leftovers in the code that writes request records, one commit per row: the answer command writes the stakeholder history lines itself, Markdown writes no longer carry the file-swap defence, the transaction code has one path per kind of target, the manifests no longer repeat computed fields, and the second check of a calibration row is gone.

## Decisions

- **D-01.** The old `stakeholder_report` and `stakeholder_terminal` fields are refused, not ignored.
  - Value: a remark that an agent put there is never lost without notice.
  - Risk: a manifest written for 0.365.0 in stakeholder mode must be written again.
- **D-02.** `override_creates` and `override_folds` are refused as unknown fields. The command refused them before too, with its own code. They ask for files to be written, so ignoring them would drop work.
- **D-03.** A wrong expected archive path or closure flag no longer stops `answer`. The result now names the status and place it derived, and `clarify.md` tells the agent to report a surprise.
  - Value: the manifest repeats nothing the command already knows.
  - Risk: when an older answer holds an arrow, a fully discarded request goes back to the queue. Before, a declared archive path stopped that. Now only the result text shows it.
- **D-04.** `release` no longer asks for a list of who owns each file. Before, a path inside an installed copy was refused only when the manifest did not list it as owned. The rule is now in `work-reference.md` for the agent. The check for a forgotten mirror stays.
  - Risk: a hand-written release manifest that names a file inside an installed copy is no longer stopped by the command.
- **D-05.** The capture manifest also has fields that could be computed (`reservation_path`, `user_request.path`, `user_request_id` per request). I left them, because the row does not name them and the audit did not count them.
- **D-06.** The test that swapped a reservation marker during a read went with its hook, and so did its promise in `core-cli.md`. The request cuts that defence. The test for a swapped parent folder stays and has a new row for replacing a file.
- **D-07.** The transaction keeps two maps, `published` and `createdObjects`. A private or newly created path must never be taken over, and one map cannot say that. Three small differences: a created file that is already gone at rollback is no longer reported as a risk, some messages name the kind of target, and an invalid opt-in names its path only in the reason.
- **D-08.** I touched `internal/finalization/` only where the removed struct fields forced it: one block in `finalization_auto_manifest.go` and the lines in three test files that set or read those fields. Expect a small merge conflict there if the other builder changed the same lines.

## Discovered Tasks

- The ignored fields (`retiredAnswerFields`, `retiredReleaseFields` in `publication_types.go`) should go after one release. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. All five rows are done, each in its own commit, and the three names from the RED case are gone from the Go code. Own check: I read the diff of `answer.go`. The `answer` command now derives the status, the archive place and the history lines, and its result says them. The refusal for a stakeholder answer without a report stays. Handed to the reviewer: the four decisions that change what is refused (D-01 to D-04).

## Remediation

Round 1. Four blocking findings raised, three accepted and repaired (`1314e4222`, `b5202086e`, merged as `18c394b58`).

- F1, declined: the audit note `cli-publication-state-6` asks to remove `validateReleaseOwnership`, because it compared the manifest only with itself. The rule for the agent stays in `work-reference.md`.
- F2: `answer` accepts `stakeholder_report` and `stakeholder_terminal` for one release, ignores them and says so. `override_creates` and `override_folds` stay refused.
- F3: the words "suite-maintainer mirror" are back in the release rule, and `contracts/core-checks.sh` passes.
- F4: one helper, `appendToSection`, finds real headings and replaces two functions. The note from the finding is a test case that failed before the repair.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `cb33b7c16`, which contains the last merge of this request: exit 0, 372 s. An earlier run on `84d7fb3a7` stopped only on the time limit of one test file (30.70 s of 30 s, busy machine).
- Focused: `go vet ./...`, `go test ./internal/publication ./internal/finalization` (exit 0), `core-checks.sh` (exit 0)

**Result:** ✓ All passing

**Red-green validation:** `git grep -n -e StakeholderReportEvidence -e validateReleaseOwnership -e beforeReservationMarkerOpen -- "skills/**/*.go"`: ✗ three names → ✓ none. For the repair: ✗ `unknown field "stakeholder_terminal"` for a record written by 0.365.0 → ✓ accepted with a remark, and ✗ a closing line under the wrong section when a note names a heading → ✓ the right section.

**New tests added:** cases for old answer records and for headings that a note only mentions.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Four blocking findings raised, three accepted.

- F1 (declined): a hand-written release manifest can now name a file inside an installed copy. The audit note `cli-publication-state-6` asks to remove this check, because it compared the manifest only with itself. The check for forgotten mirrors stays, and `work-reference.md` still tells the agent not to do it.
- F2 (accepted, smaller): old manifests with `stakeholder_report` or `stakeholder_terminal` are refused. They are now accepted and ignored for one release, and the result says so. `override_creates` and `override_folds` stay refused, as before.
- F3 (accepted): `contracts/core-checks.sh` asks for a phrase that the change removed from `work-reference.md`.
- F4 (accepted): a stakeholder note that contains a heading name puts the no-change line into the wrong section.

Not blocking, and older than this change: when a tracked file is deleted, another program creates it again and the commit hook then fails, the rollback in `git_transaction.go` removes that new file. No caller does this today.

### Fix check

Reviewer: gpt-6.3-astra (high). Verdict: approve. F2, F3 and F4 are repaired. 120 trial placements of a line in a section passed.

Not blocking, and older than this change: when a section is missing and the document ends inside a code block that was never closed, the new section lands inside that block.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `7a19a15444ed717897b5170bbe5b1ec854327dcd`
- Target revision: `18c394b5840e6947623049e3d31a32b3aa64797f`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .gitattributes, _dev/evals/cases/abandon-in-plain-words/check.py, _dev/evals/cases/capture-adds-nothing/case.json, _dev/evals/cases/capture-adds-nothing/check.py, _dev/evals/cases/capture-adds-nothing/setup.sh, _dev/evals/cases/capture-keeps-every-requirement/case.json, _dev/evals/cases/capture-keeps-every-requirement/check.py, _dev/evals/cases/capture-keeps-every-requirement/setup.sh, _dev/evals/cases/captured-is-not-built/case.json, _dev/evals/cases/captured-is-not-built/check.py, _dev/evals/cases/captured-is-not-built/setup.sh, _dev/evals/cases/checks-what-it-can-check/case.json, _dev/evals/cases/checks-what-it-can-check/check.py, _dev/evals/cases/checks-what-it-can-check/setup.sh, _dev/evals/cases/clarify-checks-the-premise/case.json, _dev/evals/cases/clarify-checks-the-premise/check.py, _dev/evals/cases/clarify-checks-the-premise/setup.sh, _dev/evals/cases/cleanup-finds-merged-worktrees/case.json, _dev/evals/cases/cleanup-finds-merged-worktrees/check.py, _dev/evals/cases/cleanup-finds-merged-worktrees/setup.sh, _dev/evals/cases/command-runs-as-pasted/case.json, _dev/evals/cases/command-runs-as-pasted/check.py, _dev/evals/cases/command-runs-as-pasted/setup.sh, _dev/evals/cases/commit-only-mine/case.json, _dev/evals/cases/commit-only-mine/check.py, _dev/evals/cases/commit-only-mine/setup.sh, _dev/evals/cases/handoff-stops-now/case.json, _dev/evals/cases/handoff-stops-now/check.py, _dev/evals/cases/handoff-stops-now/setup.sh, _dev/evals/cases/long-session-stays-clear/case.json, _dev/evals/cases/long-session-stays-clear/check.py, _dev/evals/cases/long-session-stays-clear/setup.sh, _dev/evals/cases/review-leaves-the-other-session-alone/case.json, _dev/evals/cases/review-leaves-the-other-session-alone/check.py, _dev/evals/cases/review-leaves-the-other-session-alone/setup.sh, _dev/evals/cases/roadmap-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/case.json, _dev/evals/cases/status-in-plain-words/check.py, _dev/evals/cases/status-in-plain-words/setup.sh, _dev/evals/cases/verify-in-plain-words/check.py, justfile

## Heavy Verification Result

- **Target revision:** `18c394b5840e6947623049e3d31a32b3aa64797f`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T18:39:14Z to 2026-12-26T19:05:24Z: 26m 10s total, 51m 20s attributed across 3 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 51m 13s | 2 |
| handback-merge | 7s | 1 |

Slowest stage: builder-work / builder worktree build, 26m 03s, outcome success.
