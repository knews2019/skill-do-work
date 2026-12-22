---
id: REQ-872
title: 'Addendum: retire deletes the deliverables of the requests it removes'
status: claimed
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
- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

## Full Context

See `do-work/user-requests/UR-247/input.md` for complete verbatim input.

*Source: the user's answers during `do-work verify-requests REQ-871`: "include it to do-work retire", then "Retire deletes, cleanup lists (Recommended)"*
