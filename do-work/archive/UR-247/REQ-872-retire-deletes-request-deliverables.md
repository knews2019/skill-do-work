---
id: REQ-872
title: 'Addendum: retire deletes the deliverables of the requests it removes'
status: completed
commit: 65086cec6662a03262b6c2a19689a22cbb4af340
heavy_verified_revision: 4e2f6ae518612c6d85657304b9ef7a5fd5386f68
kb_status: pending
route: C
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go, skills/do-work/actions/retire.md, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 65
  confidence: medium
  basis:
    - Route C
    - 7-file write set
    - 2 new files
    - 2 subsystems involved
    - 10 acceptance criteria
    - dependency depth 1
    - persistence changes
    - async lifecycle behavior
    - cross-route regression gates
    - full-suite verification
  calculated_at: 2026-12-22T14:15:34Z
created_at: 2026-12-22T13:53:04Z
user_request: UR-247
addendum_to: REQ-776
related: [REQ-871]
depends_on: [REQ-871]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md, _dev/primes/prime-releases.md]
required_lessons: [_dev/primes/lessons-releases.md]
tdd: true
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
claimed_at: 2026-12-22T14:15:04Z
planning_at: 2026-12-22T14:16:00Z
dispatch_at: 2026-12-22T14:17:13Z
builder_handback_at: 2026-12-22T14:19:39Z
integration_at: 2026-12-22T14:19:48Z
review_at: 2026-12-22T14:21:49Z
heavy_verified_at: 2026-12-22T14:51:05Z
completed_at: 2026-12-22T14:51:18Z
release_at: 2026-12-22T14:51:18Z
---
# Addendum: Retire Deletes the Deliverables of the Requests It Removes

## What

When `do-work retire` removes an old request, it also deletes that request's files under `do-work/deliverables/`. Both deletions are in the same commit, after the user's yes. The plan names these files first. A file that Git does not track is only listed.

## Why

`retire` removes the request and leaves its review reports, logs and other files behind, with no record that points at them. In one consumer repo the folder held 85 entries and 241 MB. REQ-871 (cleanup lists old deliverables) shows such files. This request makes the folder stop growing.

## Prior Implementation

REQ-776 (the retire command) shipped in commit `e1205c24e5057b47e48e4fdc613446d9a70a152b`. REQ-842 (retire by age only, without the coverage check) changed it in `79d00558635b5270538a5d8ba33a87ded3b32f32`. This request extends both. It also replaces one earlier decision: UR-202 dropped the deletion of tracked deliverables on 2026-12-03.

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` builds the candidates, their holds and the list of files to delete. `holdUncommittedCandidate` holds a candidate when one of its files is untracked, ignored or changed.
- `retire_apply.go` deletes everything in one transaction and rolls back on any error. `differenceFrom` compares a fresh plan with the approved one before the first deletion.
- `retire_commands.go` prints the plan. No `next_argv` names the deleting command.
- `skills/do-work/actions/retire.md` tells the agent how to report the plan and ask for the yes.

## Detailed Requirements

- `retire` deletes an entry directly under `do-work/deliverables/` when all of these are true:
  - Its name carries at least one whole `REQ-<digits>` id of a request that this run removes.
  - Every other `REQ-<digits>` id in its name is also removed by this run or is already retired.
  - The entry is old by the rule of REQ-871. That rule also keeps it while an open request mentions any of its ids.
  - Git tracks every file in it, and no file differs from the last commit.
- When an entry carries an id that this run removes but misses another condition, keep it. List it in the plan with the reason.
- A kept entry never stops its request from being retired.
- The plan names each entry it will delete, with its total bytes. This comes before the question to the user.
- The question in `actions/retire.md` Step 3 gives the count of deliverable entries. It says that finished products, such as a video project, are deleted too when the plan lists them.
- Only `--commit` deletes. The deliverables go in the same single commit as the requests, so one `git revert` brings back both.
- The check before the first deletion covers these entries. If one changed after the plan, `retire` refuses with `RETIRE-PLAN-CHANGED` and deletes nothing.
- An entry with no request id in its name is never deleted or listed. This includes `do-work/deliverables/periodic-check/`.
- When no entry matches, the plan and the commit are the same as today.
- Update `skills/do-work/actions/retire.md` with the rule.

## Constraints

- Nothing is deleted without the user's yes.
- A file that Git does not track is listed and never deleted, because no commit could bring it back.
- `cleanup` deletes no deliverable. It lists what is left, including the files of requests that were retired before this change.
- `retire` never runs automatically, and no `next_argv` names the deleting command.

## Dependencies

REQ-871 (cleanup lists old deliverables) ships first. It adds the check that decides whether an entry is old.

## Builder Guidance

- The user chose the outcome: `retire` deletes, `cleanup` lists. The finding codes and the output shape are the builder's choice.
- Use the old-entry check from REQ-871. Do not write a second one.
- Inferred, not stated by the user: keep an entry, and say why, when a tracked file outside `do-work/` links to it or embeds it. `retire` already protects links to the requests it removes.
- The 14-day check reads file times. A fresh clone resets them, so `retire` keeps these files there until 14 days pass. That is the safe side.
- `do-work/deliverables/` can be ignored by Git in a consumer repo. There, every entry is listed and nothing is deleted.

## Red-Green Proof

**RED prompt/case:** A Git fixture with an archived parent request whose two members, REQ-090 and REQ-091, were completed more than 30 days ago. `do-work/deliverables/REQ-090-review.md` and `do-work/deliverables/REQ-091-logs/gate.log` are committed and are older than 14 days. Run `retire --dry-run`, then `retire --commit`.

**Why RED now:** Run on 2026-12-22 at 0.348.0 with this fixture. The plan listed three request files and never mentioned `deliverables`. The commit removed the requests, and both deliverables were still on disk.

**GREEN when:** The plan names both entries with their bytes. After `--commit`, one commit has removed the requests and both entries, and `git revert` brings all of them back. An entry stays, and the plan says why, when Git does not track one of its files, when an open request mentions its id, when its name also carries the id of a request that is not retired, or when it changed in the last 14 days. In each of these cases the request itself is still retired. `periodic-check/` stays and is not listed. A change to an entry after the plan gives `RETIRE-PLAN-CHANGED` and deletes nothing. A fixture with no matching entry gives the same output as today. Go tests in `internal/cleanup` prove each case.

**Validation:** Inferred during capture from the user's two answers.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens, `slugged: partial`) covers deletion and rollback safety, commit preflight order, and next steps that must not name a deleting command.
- `_dev/primes/lessons-action-files.md` (10,000 tokens, `slugged: partial`) covers changes to action text and its downstream readers.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]** Extend the plan with independent deliverable holds and exact file paths. Bind approval to the plan and use the existing transaction.
- [x] **[APPLY]** Retirement now reports deliverable sizes or holds, checks approval and removes exact tracked paths with their owners in a single transaction. Added regression tests, instructions and the product rule.
- [x] **[UNIFY]** Checked the diff, formatting, Go vet and tests. Verified the files listed below against the scope and found no debug output.

## Full Context

See `do-work/user-requests/UR-247/input.md` for complete verbatim input.

*Source: the user's answers during `do-work verify-requests REQ-871`: "include it to do-work retire", then "Retire deletes, cleanup lists (Recommended)"*

## Triage

**Route: C** - Complex

**Reasoning:** The plan, approval, final check, Git transaction and rollback must agree on every selected file, even for shared folders and changes after preview.

## Plan

1. Reproduce the gap with a real Git repository. Exercise mixed ownership, holds, consent drift, rollback and one-commit recovery.
2. Select deliverables by eligible request IDs. Reuse the cleanup classification, check HEAD, the index, local changes and outside links, and add exact regular paths to the existing transaction. A kept deliverable never holds its owner.
3. Show entries, sizes, retained reasons and the full change list before asking. Check the preview identity at commit and recheck the inventory before deletion. Document consent and recovery for both parent groups and standalone items.

Validation covered each requirement. The action consumes RETIRE-PLAN, deliverable findings and planned delete paths. It must stop on refusal or changed plans.

## Exploration

Retire chooses eligible members after link checks. Extend the existing tracked path scan and the shared dirty-path reader. Compare HEAD and the index in both directions against the inventory, including ignored files on disk. A changed target can fail Git preflight before the transaction calls differenceFrom. Test both points and compare the file identity before removal. The release lessons were read in full. Both partial satellites still exceed the lessons budget.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — connect Git inventory, references and eligible owners.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go` (new) — plan only exact tracked paths and identify changes.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — show names and bytes or reasons and check the approval.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modify) — recheck and remove in the existing transaction.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go` (new) — prove holds, rollback and recovery.
- `skills/do-work/actions/retire.md` (modify) — require informed confirmation.
- `docs/product-requirements/core-cli.md` (modify) — record retirement rules.

**Files I will NOT touch:** Git transaction internals, archive readers, cleanup sweep behavior.

**Acceptance criteria (restated from REQ):**
- [x] Use the shared age and ownership rules, plus clean committed paths and link checks.
- [x] Name eligible entries, file counts and bytes or a hold reason. Keep no-match output unchanged.
- [x] Allow the request to retire while a deliverable stays. Never offer deletion in next_argv.
- [x] Refuse plan drift, preserve untracked files, roll back failures and prove one revert restores tracked contents.

## Pre-Flight

**Git:** The earlier cleanup request is waiting for shared verification. Its record and the focused baseline are outside the implementation.
**Tests baseline:** Focused retirement tests passed on b49901e6. No repository check required before the build.
**Dependencies:** Go and Git available.

## Decisions

D-01 — Bind the action to the preview with --expected-plan. A preview with no deliverables uses none, so a newly eligible entry cannot slip into the confirmation. The direct --commit invocation remains compatible. D-02 — Conservatively retain literal deliverable references in tracked code as well as links and embeds, since the archive link rewriter cannot replace those references.

## Implementation Summary

**Files changed:**
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work/actions/retire.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go` (new)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified)

**What was done:** Retirement now reports deliverable sizes or holds, checks approval and removes exact tracked paths with their owners in a single transaction. Added regression tests, instructions and the product rule.

## Qualification

The seven paths in `b49901e6..65086cec` match the scope. Both qualification records were satisfied. The two static-reference warnings are Go package members. The planner calls addDeliverables, the command renders the findings, and Go discovers the regression tests.

## Testing

**Tests run:** Go vet, focused cleanup package tests and a disposable Git repository through the CLI.

**Red-green validation:**
- TestRetireDeliverablesPreviewCommitAndRevert initially found no preview entries. Three entries now appear with exact byte counts. One commit removes them and one revert restores the tree.
- TestRetireDeliverableHoldsDoNotBlockRequests expected nine holds and received none. It now covers local, ignored and missing files, age, mixed owners, outside references and an open mention without blocking the requests.
- TestRetireDeliverablesRefuseChangedPlanAndRollback initially failed to recognize a changed preview. It now rejects newly eligible or edited entries, protects an edit at Git preflight and rolls back an injected failure after the first deliverable removal.
- A separate end-to-end CLI run confirmed that an edit between preview and commit causes RETIRE-PLAN-CHANGED. A matching approval removed a review, hidden video and log with their owners. Git revert restored the original tracked tree. The untracked file, symlink, periodic report and entry mentioned by an open request remained.
- The ten-hold test also reproduced missing link protection for an encoded space beside unrelated percent text and a relative dot component. It passed after per-link normalization.

**Repository check:** Stopped the superseded run on 21fcd4c3 during CLI tests (exit 130) to include the link correction. It supplied no final evidence.

**Result:** The corrected merge 65086cec passed bash _dev/tests/maintainer-verify.sh with GOFLAGS=-p=2 in 240 seconds (exit 0). Contracts, 448 board and 1,219 CLI tests passed within file limits. The focused run was green.

**Heavy verification plan:**
- Range: `b49901e65a572c91fb90766ae2db26dd727732e3..65086cec6662a03262b6c2a19689a22cbb4af340`
- `do-work-cli-integrations` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` for skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli
- `staged-skills` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` for skills/do-work/actions/retire.md matched subtree skills
- `updater` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` for skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli
- `installer` — `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` for skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli

## Review

**Initial verdict:** Changes required at 21fcd4c3. Independent review reproduced two broken links in a disposable repository. All other acceptance checks passed and all seven files matched scope.

**Remediation:** Decode and normalize each resolved link independently. Retain the literal fallback for references in source files. Independent review approved the correction on 65086cec. Four linked entries stayed, only an unlinked file and its owner retired, and one revert restored the tree. No remaining findings.

## Lessons Learned

**What worked:** Evaluate file ownership after archive eligibility. Keep the deliverable hold separate from its request and reuse exact-path Git rollback.

**What didn't:** Decoding an entire document as a URL failed on an unrelated percentage. A literal substring also missed relative paths containing a dot component.

**Worth knowing:** Validate approval before invoking the transaction and compare the latest plan again inside it. A newly dirty path can cause Git preflight to refuse before the callback.

## Orientation

Retire includes old tracked deliverables in the preview and removes approved paths with their owners. Untracked files, outside references and open work keep entries in place. Git restores both the request records and their files with one revert.

## Heavy Verification Plan

- **Base revision:** `b49901e65a572c91fb90766ae2db26dd727732e3`
- **Target revision:** `65086cec6662a03262b6c2a19689a22cbb4af340`
- **Lanes:**
  - `do-work-cli-integrations` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — reasons: `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli`
  - `staged-skills` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — reasons: `skills/do-work/actions/retire.md matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go matched subtree skills`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills`
  - `updater` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — reasons: `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli`
  - `installer` — argv: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — reasons: `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_deliverables_test.go matched subtree skills/do-work/tools/do-work-cli`, `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli`

## Heavy Verification Result

- **Target revision:** `65086cec6662a03262b6c2a19689a22cbb4af340`
- **Execution revision:** `4e2f6ae518612c6d85657304b9ef7a5fd5386f68`
- `do-work-cli-integrations` — exit 0, not skipped, 205 s, disposition `executed` (reason `fingerprint_uncertain`).
- `staged-skills` — exit 0, not skipped, 35 s, disposition `executed` (reason `fingerprint_uncertain`).
- `updater` — exit 0, not skipped, 72 s, disposition `executed` (reason `fingerprint_uncertain`).
- `installer` — exit 0, not skipped, 40 s, disposition `executed` (reason `fingerprint_uncertain`).

## Timing

Observed 2026-12-22T14:17:13Z to 2026-12-22T14:26:59Z: 9m 46s total, 9m 19s attributed across 3 events, 27s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 6m 53s | 2 |
| builder-work | 2m 26s | 1 |

Slowest stage: builder-work / builder worktree build, 2m 26s, outcome success.
Slowest command: verification-gate / maintainer verification, 4m 00s, exit 0, bash (2 argv tokens).
