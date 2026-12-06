---
id: REQ-825
title: 'Addendum: a mention that nothing reads stops blocking retirement'
status: completed
created_at: 2026-12-06T12:01:44Z
user_request: UR-223
related: [REQ-821, REQ-822, REQ-823, REQ-824]
batch: retire-follow-ups
depends_on: [REQ-823]
addendum_to: REQ-776
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/actions/retire.md, docs/product-requirements/core-cli.md]
estimate:
  p50_active_minutes: 20
  confidence: medium
  calculated_at: 2026-12-06T13:21:05Z
  basis:
    - Route B
    - 5-file write set
    - 3 acceptance criteria
claimed_at: 2026-12-06T13:18:17Z
dispatch_at: 2026-12-06T13:18:37Z
builder_handback_at: 2026-12-06T13:32:56Z
integration_at: 2026-12-06T13:33:07Z
review_at: 2026-12-06T13:38:19Z
kb_status: pending
commit: 28fc4bec54e8de63371cd7a14a2aead5ece0a356
heavy_verified_at: 2026-12-06T13:42:13Z
heavy_verified_revision: 28fc4bec54e8de63371cd7a14a2aead5ece0a356
completed_at: 2026-12-06T13:42:40Z
release_at: 2026-12-06T13:42:40Z
---
# Addendum: A Mention That Nothing Reads Stops Blocking Retirement

## What

This REQ corrects one hold reason of REQ-776 (Retire command removes old covered archived URs). The hold fires on any text mention. The original requirement named a file that code opens by its path.

The wanted outcome, verbatim from request 5 of the capture prompt `docs/run-prompts/2026-12-06-retire-follow-ups.md` (commit `4bdfb025`):

> a text mention that nothing reads does not hold a user request. A real live read is still protected, or is caught before the damage is permanent.

Not wanted, verbatim:

> code that guesses whether a string is a fixture, and a list of folders that the scan skips.

The sentence of the compared proposal that this request answers, verbatim: "Repoint human-facing links and migrate live inputs only when their consumers still work."

## Why

`retire` holds a user request when any tracked non-Markdown file contains its archive path as text (the finding `RETIRE-HELD-CODE-REFERENCE`). The scan cannot tell a file that reads the archive from a file that only mentions a path. Test fixtures use low ids such as `do-work/archive/UR-001`, which are also real archived ids, so a fixture string can hold a real request forever.

Evidence from the dry run of 2026-12-06:

- 66 user requests carry this hold. 17 of them have no other hold.
- Files under `ai-reports/` name 47 of them, and HTML reports name 42 of those. These reports hold copies of code and paths.
- Go test files name 27 of them. The sampled tests write these paths into a temporary repository. They do not read this repository's archive.
- One true live input was found: `_dev/tests/fast-stages.json` lists `do-work/archive/UR-003/input.md` as an exact input, and `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go` line 322 names the same file.

## Context

Three statements of the capture prompt apply to this REQ, verbatim:

> The large action from the proposal is **not** wanted. Each request below asks for the smallest change that closes its gap.

> The five requests are the assistant's proposals from that comparison.

> Each request quotes the sentence of the compared proposal that it answers. Treat those quotes as the intent. Treat the rest as the assistant's notes.

## Prior Implementation

- REQ-776 shipped in commit `e1205c24` (version 0.335.14).
- Its requirement, verbatim: "It holds a UR, and reports why, when a tracked file outside `do-work/` embeds one of its assets as an image, or opens one of its files by path in code."
- Its decision D-03 defines the hold, verbatim: "`RETIRE-HELD-CODE-REFERENCE` — a tracked file outside `do-work/` that is not Markdown contains the folder path `do-work/archive/UR-<n>` (the folder name as on disk, followed by a non-digit or the end of the text), a loose member's repo-relative path, or a member REQ file's basename."
- The scan is `scanRetireReferences` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (near line 490). It reads every tracked file outside `do-work/` once and searches non-Markdown files as text.
- `TestRetireHoldsURForEveryUnsafeCondition` in `retire_test.go` pins the current hold.
- `skills/do-work/actions/retire.md` Step 2 tells the agent to report each held UR with its reasons.

## Detailed Requirements

- A text mention that nothing reads does not hold a user request.
- A real live read is still protected, or is caught before the damage is permanent.
- From the chosen mechanism: the code-reference finding is a warning, not a hold. The plan shows it beside the eligible user request with the files that name it, and the user sees it before the question.

## Constraints

- No code that guesses whether a string is a fixture.
- No list of folders that the scan skips.
- The smallest change that closes the gap. The large "compact-history" action of the compared proposal is not wanted.

## Open Questions

- [x] How does `retire` stop holding a user request for a path that a file only mentions? → Turn the code-reference finding from a hold into a warning shown before the question
  Recommended: Turn the code-reference finding from a hold into a warning. The plan shows it beside the eligible user request with the files that name it, and the user sees it before the question. The test run of REQ-823 (the retire action runs the project's tests after the commit) then catches a real live read, and `git revert` undoes the commit.
  Also: Keep the hold, and change test fixtures to ids that can never be real. This does not free the 47 requests that old reports name, and every new test needs the same care.

## Dependencies

Depends on REQ-823. The chosen mechanism removes the hold and relies on the test run that REQ-823 adds as the guard for a real live read. The capture prompt states it: "This choice makes request 5 depend on request 3."

## Builder Guidance

- Certainty: firm on the outcome and on the mechanism. The maintainer chose the mechanism on 2026-12-06 (see Open Questions).
- The one known live input, `do-work/archive/UR-003/input.md`, is a useful real case to reason about. Its user request has other holds today, so this change does not make it eligible.
- Step 2 of `skills/do-work/actions/retire.md` must show the warning with the eligible user request, so the user reads it before the question.

## Red-Green Proof

**RED prompt/case:** a retire test with one old, covered user request and one tracked non-Markdown file outside `do-work/` that contains the folder path as text and that nothing reads. Run the dry-run plan.
**Why RED now:** the plan holds the user request with `RETIRE-HELD-CODE-REFERENCE`, so it is not eligible.
**GREEN when:** the plan lists the user request as `RETIRE-ELIGIBLE`, and the plan names the file that mentions it in a warning.
**Validation:** Inferred during capture

## Capturer's notes, not the maintainer's words

- The session found this gap on 2026-12-06 while it prepared the capture prompt, after the comparison. The prompt's Background counts it among the five.
- The hold for an embedded asset in Markdown (`RETIRE-HELD-ASSET-LINK`) is out of scope and keeps its behavior.
- The counts overlap: one user request can be named by a report and by a test.
- "The sampled tests" means the session read a sample of the Go test files, not all 34 that contain an archive path.
- If the change adds or changes a rule in force, the rule baseline step of the review applies (`docs/product-requirements/core-cli.md`).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its families `closed-enumeration-for-a-condition` and `rule-direction-checked-against-callers` match a hold that must not become a skip list and whose rule is checked against the files that name a path.

## Full Context
See `do-work/user-requests/UR-223/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Separate tracked text mentions from holds and report mentions before approval.
- [x] **[APPLY]:** Merged the CLI warning, action and requirements with the two targeted retirement cases.
- [x] **[UNIFY]:** Compared all five merged paths to the declared scope and checked the combined retirement action.
*Source: request 5 of `docs/run-prompts/2026-12-06-retire-follow-ups.md`, captured by "do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section"*


## Answer Notes

- 2026-12-06 - [ ] How does `retire` stop holding a user request for a path that a file only mentions?: Turn the code-reference finding from a hold into a warning shown before the question
> ```
> Warn, don't hold (Recommended)
> ```
  Reason: almost every file that names an archive path only mentions it, and the test run of REQ-823 is the guard for a real reader. Out of scope: keeping the hold and renumbering test fixtures.

## Triage

Route B. One retirement scan, its result renderer, and their tests and documentation.

## Decisions

- D-01. Use one `RETIRE-WARN-CODE-REFERENCE` warning per eligible UR with the mentioning files and matched paths. Warning-only plans return success.
- D-02. Preserve Markdown asset holds and use REQ-823's post-commit tests and approval-gated revert for live reads.
- D-03. The GREEN probe runs `TestRetireDryRunWarnsAboutArchivePathMentions` and the existing `TestRetireHoldsURForEveryUnsafeCondition/embedded_image` case.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

- `retire_plan.go:490` scans tracked paths in sorted order. Its Markdown branch checks asset links, and its other branch finds literal mentions.
- `retire_commands.go:84` emits eligible and held findings. The warning belongs immediately after its eligible UR.
- `retire.md:28` reports the findings before approval. Its post-commit test step provides the recovery path.
- Consulted the CLI/action primes and the lesson on asserting a hold fixture's full list of reasons.

## Scope

**Files I will touch:**

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — Collect matched paths separately from holds.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — Emit one advisory warning after each affected eligible UR.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — Prove warning eligibility and preserve the embedded-image hold.
- `skills/do-work/actions/retire.md` (modify) — Show matched files and ask the user to check live reads before approval.
- `docs/product-requirements/core-cli.md` (modify) — Record the warning rule and its named proof.

**Acceptance criteria (restated from REQ):**

- [x] A path mention leaves the UR eligible and lists the referencing files.
- [x] The action surfaces the warning before approval.
- [x] An independent asset hold still applies when the same UR has a path mention.

## Pre-Flight

- Git: build base `ed3bc020`. Only release files and queue records changed from `c37346e4` to that base. Main later merged REQ-822, which also touches retire source and tests.
- Tests baseline: supplied maintainer gate on `c37346e4` exited 0 in 127s. The named preflight probe passed on `ed3bc020`. Shared baseline recording is reserved for integration.
- Dependencies: REQ-823 and REQ-821 are archived and present on the build base.
- Checked by: work action (plan-and-build agent)

## Implementation Summary

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — Collect matched paths separately from holds.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (modify) — Emit one advisory warning after each affected eligible UR.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — Prove warning eligibility and preserve the embedded-image hold.
- `skills/do-work/actions/retire.md` (modify) — Show matched files and ask the user to check live reads before approval.
- `docs/product-requirements/core-cli.md` (modify) — Record the warning rule and its named proof.

Builder hand-back decision: one advisory per eligible UR, with the mentioning files and matched paths. Warning-only plans succeed. The preview asks about live reads and REQ-823 supplies the post-commit safeguard.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

The qualification and scope gates passed on `4db516e8..28fc4bec`. All five touched paths match the declared scope, and `git diff --check` passed. The planner records tracked text matches separately from holds. The result renderer warns for eligible URs while Step 2 lists the warning evidence ahead of approval alongside exceptional member details. The embedded-image fixture asserts the asset hold survives alongside a text mention. Step 4 retains project tests after the commit and asks for approval to revert on a removed-path failure. The merge retains lookup outcome serialization and resolution.

## Testing

- Pre-merge maintainer gate on `4db516e8` exited 0 in 149s. Focused integration preflight recorded a green baseline and covered every independent hold.
- Merged maintainer gate: GATE-EXIT=0 WALL=146s REV=28fc4bec54e8de63371cd7a14a2aead5ece0a356.
- REQ-821, REQ-822, REQ-823 and REQ-825 probes passed after merging. The lifecycle gate ran the REQ-825 focused probe against the saved baseline.
- RED `69b9fd9e`: `TestRetireDryRunWarnsAboutArchivePathMentions` failed with the old code-reference hold. GREEN `25cd5e5b` and the merge passed the warning regression and the embedded-image hold case.

## Review

Pass (integrator review, 98%). No blocking findings or follow-ups. The default CLI plan and explicit `--dry-run` share the warning renderer. The commit path uses the same candidate scan, rechecks the planned mutations, and retains independent hold handling. The action shows exceptional-member details and code-reference evidence before asking for approval. Its commit step runs the project test command once and asks before reverting if a removed path breaks a test. The scope adds no new command, option or file. The two warning fields carry the renderer's paths and evidence, and the focused fixture covers both an eligible live-reader mention and an independent asset hold.

- Minor: the comment that describes the hold subtests sits above the new warning test. The tests themselves still express and verify their respective contracts. → report only

**Restatement sweep:** The action, CLI findings and core CLI requirements describe the warning consistently. REQ-776 and the capture prompt record the old hold as historical context. REQ-822's status field and optional What sentence agree across the lookup writer, parser, requirements and outcome regression. REQ-821 recorded no redefinition. REQ-823 and REQ-824 recorded no sweep line. REQ-823's safeguard was checked separately in the action and its focused probe. REQ-829 is linked to UR-223 by its record. Its fixed calibration fixture, live parity test, lesson and green probe agree. The probe passed again before closure.

Reviewed at 2026-12-06T13:38:19Z.

## Heavy Verification Plan

Range `4db516e8343aa213685fc9bb657a8276bbe34ad8..28fc4bec54e8de63371cd7a14a2aead5ece0a356`.

- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work/actions/retire.md matched subtree skills. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills. skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli. skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli.


## Heavy Verification Result

Target and execution revision `28fc4bec54e8de63371cd7a14a2aead5ece0a356`.

- `do-work-cli-integrations` executed, exit 0, 87s.
- `staged-skills` executed, exit 0, 37s.
- `updater` executed, exit 0, 73s.
- `installer` executed, exit 0, 33s.

## Lessons Learned

The combined warning and asset fixture verifies that a text mention cannot add a hold or remove an independent one. No new lesson entry.

## Orientation

The retirement planner and result renderer live in the core CLI cleanup package. The retire action owns user approval and post-commit verification.

## Timing

Observed 2026-12-06T13:18:37Z to 2026-12-06T13:42:13Z: 23m 36s total, 26m 43s attributed across 6 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 14m 19s | 1 |
| verification-gate | 6m 21s | 2 |
| review | 3m 03s | 1 |
| exploration-preflight | 2m 38s | 1 |
| handback-merge | 22s | 1 |

Slowest stage: builder-work / builder worktree build, 14m 19s, outcome success.
