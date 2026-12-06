---
id: REQ-822
title: 'Addendum: each lookup line in retired.md records the outcome'
status: completed
created_at: 2026-12-06T12:01:44Z
user_request: UR-223
related: [REQ-821, REQ-823, REQ-824, REQ-825]
batch: retire-follow-ups
addendum_to: REQ-776
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
dispatch_at: 2026-12-06T12:40:39Z
route: B
write_set:
  - skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go
  - skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go
  - skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go
  - skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go
  - skills/do-work-board/tools/queue-kanban/retired_records_test.go
  - do-work/archive/retired.md
  - docs/product-requirements/core-cli.md
estimate:
  p50_active_minutes: 25
  confidence: medium
  calculated_at: 2026-12-06T12:41:47Z
  basis:
    - Route B
    - 7-file write set
    - 2 subsystems involved
    - 4 acceptance criteria
claimed_at: 2026-12-06T12:39:41Z
builder_handback_at: 2026-12-06T13:19:21Z
integration_at: 2026-12-06T13:19:39Z
review_at: 2026-12-06T13:21:21Z
kb_status: pending
commit: 43736577a0897686585bf34a7a8ae17bf5940762
heavy_verified_at: 2026-12-06T13:27:36Z
heavy_verified_revision: 43736577a0897686585bf34a7a8ae17bf5940762
completed_at: 2026-12-06T13:27:36Z
release_at: 2026-12-06T13:27:36Z
---
# Addendum: Each Lookup Line in retired.md Records the Outcome

## What

This REQ extends REQ-776 (Retire command removes old covered archived URs). It adds one copied field to the lookup line that REQ-776 defined.

The request, verbatim from request 2 of the capture prompt `docs/run-prompts/2026-12-06-retire-follow-ups.md` (commit `4bdfb025`):

> each work item line that `retire` writes also carries the final status of that item. Only the outcome is wanted from the quoted sentence. The path and the commit are already recorded, and the baseline link is not wanted.

The sentence of the compared proposal that this request answers, verbatim: "For each retired ID, record its parent or children, terminal outcome, a one-line disposition, the relevant baseline section or superseding decision, and the full reachable pre-removal commit SHA and original path."

## Why

A lookup line holds the id, the title, the original path and the first sentence of the item. A cancelled work item reads the same as shipped work, so a reader can believe a cancelled rule is in force. The 2026-12-05 batch holds six cancelled items and two with `completed-with-issues`, and no line says so.

## Context

Three statements of the capture prompt apply to this REQ, verbatim:

> The large action from the proposal is **not** wanted. Each request below asks for the smallest change that closes its gap.

> The five requests are the assistant's proposals from that comparison.

> Each request quotes the sentence of the compared proposal that it answers. Treat those quotes as the intent. Treat the rest as the assistant's notes.

## Prior Implementation

- REQ-776 shipped in commit `e1205c24` (version 0.335.14). REQ-777 (Id allocators never reuse a retired REQ or UR id) defined the line grammar and its shared parser.
- A work item line today, from `do-work/archive/retired.md`:
  `- REQ-076 <a id="req-076"></a> — <title> — `do-work/archive/UR-014/REQ-076-go-utility-emits-canonical-utc-timestamp.md` — <first sentence of its What section>`
- A UR line holds the id, the anchor, the title and the folder path.
- `planChanges` in `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (near line 594) plans the lines, and `commitRetirePlan` in `retire_apply.go` applies them. `FormatRetiredRequestLine` in `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (near line 141) formats one work item line.
- Two parsers read the file: `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` and `skills/do-work-board/tools/queue-kanban/retired_records.go`. The board parser matches only the id at the start of a line (`retiredRecordPattern`).
- `show` in `retire_commands.go` finds the batch commit and the path through the lookup line.
- `TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes` pins that a later retire keeps the earlier bytes of the file.
- REQ-776 carries this constraint: "No model-written summary per retired REQ; the lookup line plus git history is the whole record. The `## What` sentence is copied, never rewritten."

## Detailed Requirements

- Each work item line that `retire` writes carries the final status of that item.
- The two parsers of the file stay in agreement. A change to the grammar they share lands in both together.
- The `show` command and the per-id anchors keep working.

## Constraints

- Only the outcome is wanted. The parent, the baseline link and a disposition sentence are not wanted.
- The smallest change that closes the gap. The large "compact-history" action of the compared proposal is not wanted.
- The line grammar has two parsers that must agree. A format that one parser reads and the other rejects is a defect.

## Open Questions

- [x] What happens to the lookup lines of the 2026-12-05 batch, which have no outcome? → Fill them in once from commit e504db45, so the file has one format
  Recommended: Fill them in once from commit `e504db45`, where every removed file is still readable. One format, no second reading rule.
  Also: Leave them, and make both parsers accept a line without an outcome.

## Dependencies

None. REQ-821 (the retire plan names each member that did not close cleanly) changes the plan output in `retire_commands.go`. This REQ changes the line writer. Neither needs the other.

## Builder Guidance

- Certainty: firm on the outcome field. The maintainer answered the question on the old lines on 2026-12-06 (see Open Questions).
- Where the status sits in the line is the builder's choice. Keep the id at the start of the line, because the allocators and the board match on `- REQ-N` and `- UR-N`.

## Red-Green Proof

**RED prompt/case:** the proof from the capture prompt, verbatim: "a retire test that removes one completed and one cancelled member and reads both outcomes back from the lookup lines."
**Why RED now:** a lookup line has no status, so the test cannot read an outcome back.
**GREEN when:** the test reads `completed` for the first member and `cancelled` for the second from their lookup lines, through the shared parser.
**Validation:** Inferred during capture

## Capturer's notes, not the maintainer's words

- The capture prompt says "the 115 lines of the 2026-12-05 batch". The file has 115 lines in total. The batch holds 108 lookup lines: 30 for user requests and 78 for work items. Only the 78 work item lines need an outcome.
- The session proposed the proof above in the capture prompt. The maintainer ran the prompt and did not confirm the proof separately.
- The program copies the status from the item's own record, and no model writes or rewords it. This follows the REQ-776 constraint quoted above.
- The id allocators still treat every listed id as used.
- The board parser reads only the id, so it may need no code change. Do not make an empty edit there to satisfy "change together".
- A UR line gets no outcome, because a user request has no status of its own.
- The chosen fill-in is a one-time edit of existing lines. It does not change how a later retire appends, so the append test above stays valid.
- If the change adds or changes a rule in force, the rule baseline step of the review applies (`docs/product-requirements/core-cli.md` and `docs/product-requirements/kanban-board.md`).

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — about 10,000 tokens and `slugged: partial`, over the 2000-token budget, so no targeted entry is legal. Its families `alternate-writer-contract-drift` and `paired-predicate-drift` match a stored format with one writer and two parsers.
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — about 10,000 tokens and `slugged: partial`, over budget. It matches a change to the board's parser, and its family `paired-predicate-drift` matches the two parsers.
- `_dev/primes/lessons-kanban-board.md` — about 10,000 tokens and `slugged: partial`, over budget. It matches a change to queue-kanban parsing.

## Full Context
See `do-work/user-requests/UR-223/input.md` for complete verbatim input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** Trace the writer, both ID readers and the historical batch.
- [x] **[APPLY]:** Copy the archived status after the path and fill the 78 historical fields from Git.
- [x] **[UNIFY]:** Check both modules, the shared fixture and the unchanged bytes after removing the new fields.
*Source: request 2 of `docs/run-prompts/2026-12-06-retire-follow-ups.md`, captured by "do-work capture-request: capture the five requests in docs/run-prompts/2026-12-06-retire-follow-ups.md, following its "How to run this prompt" section"*


## Answer Notes

- 2026-12-06 - [ ] What happens to the lookup lines of the 2026-12-05 batch, which have no outcome?: Fill them in once from commit e504db45, so the file has one format
> ```
> Fill them in from Git (Recommended)
> ```
  Reason: one format in the file and no second reading rule in the two parsers. Out of scope: parsers that accept a line without an outcome.

## Triage

Route B. One persisted REQ field, its CLI reader and a one-time historical backfill. The board shares only the ID prefix. The maintainer already approved the historical edit.

## Plan

**Planning not required** - Route B: Exploration-guided implementation

## Exploration

`retire_plan.go:608` already has each archived member's typed record. `retired_records.go:78` reads its path and line 141 formats the REQ. The board's `retired_records.go:15` only matches an ID token. The marked fixtures in both modules must agree. Git at e504db45 supplies the historical frontmatter. Consulted the lessons index and the capture's budget exclusions.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modify)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modify)
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modify)
- `do-work/archive/retired.md` (modify)
- `docs/product-requirements/core-cli.md` (modify)

**Acceptance criteria:**
- Retire writes each REQ's copied outcome and the CLI lookup reads it back.
- CLI and board agree on retired ID membership.
- Show, anchors and append-only later batches keep working.
- The 78 historical REQ lines agree with Git and UR lines are byte-identical.

## Pre-Flight

**Git:** The implementation worktree started clean at 461befda. The main checkout's shared lifecycle changes belong to this coordinated run.
**Tests baseline:** The focused formatter and retire commit tests passed. At 461befda, the coordinator's maintainer gate exited 1 in 84s and again in 58s on TestLiveArchiveDurationsMatchTheCalibratedFigures. Logs are in /tmp/work-2026-12-06-123947/baseline.log and baseline-retry.log. Advance recorded the focused baseline and refused green-gate evidence (GATE-EVIDENCE-NOT-GREEN).
**Dependencies:** Go and Git available.

*Checked by work action (plan-and-build agent)*

## Implementation Summary

- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` — Copy each archived member’s status into its planned lookup line.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` — Exercise retire commit and read both outcomes from the committed lookup lines.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` — Format and parse the labeled fourth field.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` — Pin the grammar and exact formatter output, including an absent What sentence.
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` — Match the core grammar fixture byte for byte.
- `do-work/archive/retired.md` — Backfill 78 outcomes from the batch commit.
- `docs/product-requirements/core-cli.md` — Record the lookup contract and its proofs.

### Builder verification

RED 787db3b2 retired both fixture members and showed both missing outcomes. GREEN d32a2c1b passed the named probe, both complete CLI package suites and the board grammar test. The complete board suite reproduced the same historical duration calibration failure as both baseline gate runs. Verified every historical status and all other lookup bytes against Git. The show command returned REQ-454 byte-for-byte from e504db45.

## Decisions

- D-01: Put the copied frontmatter status immediately after the path as `status: <value>`, ahead of the optional What sentence. The path remains field three for show.
- D-02: Keep board ID recognition intact and update its shared grammar fixture alongside the CLI fixture.
- D-03: The GREEN probe runs `TestRetireCommitPreservesMemberOutcomes` against completed and cancelled members.

(from the builder hand-back)

- The labeled status field follows the path and precedes the optional What sentence. The CLI exposes the copied value as FinalStatus. UR records and the shared ID prefix retain their grammar.
- The board reads only ID membership. Its paired fixture changed with the CLI fixture. Suite versioning belongs to integration.
- REQ-821 also edits the cleanup test file. Preserve the tests from both requests when integrating. REQ-823 owns the action change.

## Discovered Tasks

None.

## Qualification

The qualify and scope-drift gates passed for 99206045..43736577. All seven changed files match Scope. The retirement planner passes the archived status to the formatter, the CLI reads it after the path, and the board shares the unchanged ID prefix. Both grammar fixtures cover the new field. The show path and anchor are preserved. The sole lifecycle-tree diff is the approved historical lookup backfill. The merged cleanup suite contains both the preview and commit tests.

## Testing

The canonical merge gate passed on the first attempt (`GATE-EXIT=0 WALL=141s REV=43736577a0897686585bf34a7a8ae17bf5940762`). The earlier board calibration failure at the builder baseline did not recur.

**Red-green validation:** At 787db3b2, `TestRetireCommitPreservesMemberOutcomes` failed on both missing outcomes. The integration probe passed the same test on the merge, including its assertions against the parsed status. The REQ-821 preview test, byte-for-byte show and append-only later-batch tests also passed.

The CLI formatter and both grammar fixtures now cover the new field. All 78 statuses matched the source frontmatter at e504db45 (70 completed, 6 cancelled, 2 completed-with-issues). Removing only those fields restored the original file byte for byte. The merged CLI returned the original Git blob for every one of the 78 REQs and 30 URs using each version of the lookup file, 216 comparisons in all.

**Heavy verification plan:** The planner selected six lanes over 99206045e021ea4dafc1463d379744020fd72cb5..43736577a0897686585bf34a7a8ae17bf5940762. The commands and their matching paths are recorded below.

## Review

**Overall: 100%** | 2026-12-06T13:21:21Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings:** None  
**Minor findings:** None  
**Acceptance:** Pass — all backfilled outcomes matched their historical frontmatter, and local CLI reads of retired REQ, retired UR and live REQ returned exact source bytes.  
**Restatement sweep:** redefined the retired REQ lookup line's fourth field and optional following What sentence.  
**Suggested testing:** 0 items  
**Follow-ups created:** None

*Reviewed by review-work action*

## Heavy Verification Plan

Range `99206045e021ea4dafc1463d379744020fd72cb5..43736577a0897686585bf34a7a8ae17bf5940762`.

- `queue-kanban-javascript` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript`. skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills/do-work-board/tools/queue-kanban.
- `queue-kanban-browser` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser`. skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills/do-work-board/tools/queue-kanban.
- `do-work-cli-integrations` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli.
- `staged-skills` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills`. skills/do-work-board/tools/queue-kanban/retired_records_test.go matched subtree skills and skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills.
- `updater` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli.
- `installer` runs `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer`. skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go matched subtree skills/do-work/tools/do-work-cli and skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go matched subtree skills/do-work/tools/do-work-cli.

## Heavy Verification Result

Target and execution revision `43736577a0897686585bf34a7a8ae17bf5940762`.

- `queue-kanban-javascript` executed, exit 0, 7 seconds.
- `queue-kanban-browser` executed, exit 0, 69 seconds.
- `do-work-cli-integrations` executed, exit 0, 78 seconds.
- `staged-skills` executed, exit 0, 35 seconds.
- `updater` executed, exit 0, 69 seconds.
- `installer` executed, exit 0, 28 seconds.

## Lessons Learned

Stripping only the inserted fields made the pre-merge file an exact check on titles, paths, anchors and What text. No new lesson was proposed for the shared index.

## Orientation

The retirement planner owns the copied status. The CLI formatter and lookup parser own its position on disk. The board and CLI share the ID prefix through matched fixtures.

## Timing

Observed 2026-12-06T12:40:39Z to 2026-12-06T13:27:36Z: 46m 57s total, 50m 25s attributed across 7 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 38m 43s | 1 |
| verification-gate | 7m 24s | 2 |
| exploration-preflight | 1m 59s | 1 |
| review | 1m 20s | 1 |
| planning | 40s | 1 |
| handback-merge | 19s | 1 |

Slowest stage: builder-work / builder worktree build, 38m 43s, outcome success.
