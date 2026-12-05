# Capture prompt: five follow-ups to the retire action

## How to run this prompt

Capture the five requests below with `do-work capture-request`. Do not build them in the capture session. Run unattended: when something is unclear, park it as a pending answer and continue. If nothing moves for 20 minutes, stop and report what blocked. Operator steps are left out on purpose.

## Background

The `retire` action removes old finished user requests from `do-work/archive/` once the product baseline covers their feature areas. It ran for real in this repository for the first time on 2026-12-05. Commit `9ada6ea8` removed 30 user requests: 78 work items and 116 files.

The maintainer then compared the shipped `retire` and `baseline` actions with a wider proposal for one large "compact-history" action. The comparison found that most of the proposal already exists. It also found five small gaps. The maintainer asked to see the plan for those gaps and to have it prepared for capture.

The large action from the proposal is **not** wanted. Each request below asks for the smallest change that closes its gap.

## Who said what

The five requests are the assistant's proposals from that comparison. The maintainer's own words in the session were:

> how does it compare this this?

> show me the plan, and prepare it for do-work capture-request

Each request quotes the sentence of the compared proposal that it answers. Treat those quotes as the intent. Treat the rest as the assistant's notes.

## The requests

### 1. The retire plan names each member that did not close cleanly

Proposal sentence: "Explain ambiguous dates, missing members, and completed-with-issues cases individually."

- **Problem:** `retire` counts the statuses `completed-with-issues` and `cancelled` as finished. The plan lists such a member like any other, so the user says yes without seeing it.
- **Evidence:** the 2026-12-05 batch removed two members with `completed-with-issues` (REQ-333, about the timeline pointer and keyboard paths, and REQ-452, about refusing ambiguous request ids) and six cancelled members. The plan did not point at any of them.
- **Wanted:** the dry-run plan names each eligible member whose status is not plain `completed`, with its id, title and status. Step 2 of `skills/do-work/actions/retire.md` shows these to the user before the question. They stay eligible. This is not a new hold reason.
- **Proof:** a retire test with one eligible user request that has a `completed-with-issues` member. The plan output names that member and its status.

### 2. Each lookup line in `retired.md` records the outcome

Proposal sentence: "For each retired ID, record its parent or children, terminal outcome, a one-line disposition, the relevant baseline section or superseding decision, and the full reachable pre-removal commit SHA and original path."

- **Problem:** a lookup line holds the id, the title, the original path and the first sentence. A cancelled work item reads the same as shipped work, so a reader can believe a cancelled rule is in force.
- **Wanted:** each work item line that `retire` writes also carries the final status of that item. Only the outcome is wanted from the quoted sentence. The path and the commit are already recorded, and the baseline link is not wanted.
- **Constraint:** two parsers read `do-work/archive/retired.md` and must change together: `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` and `skills/do-work-board/tools/queue-kanban/retired_records.go`. The `show` command and the per-id anchors must keep working.
- **Pending answer (recommended first):** what happens to the 115 lines of the 2026-12-05 batch, which have no outcome.
  1. Fill them in once from commit `e504db45`, where every removed file is still readable. One format, no second reading rule.
  2. Leave them, and make both parsers accept a line without an outcome.
- **Proof:** a retire test that removes one completed and one cancelled member and reads both outcomes back from the lookup lines.

### 3. The retire action runs the project's tests after the commit

Proposal sentence: "In the other, an offline test reads an archived UR by a dynamically constructed path."

- **Problem:** the reference scan finds a consumer only when a tracked file contains the literal archive path. A test that builds the path from parts at run time is invisible to it. No scan can find such a path reliably.
- **Evidence:** on 2026-12-05 the retire commit landed and no test ran after it.
- **Wanted:** Step 4 of `skills/do-work/actions/retire.md` gains one step after the commit. Run the project's own test command once. When a test fails because a removed path is missing, report the failure with the exact `git revert <commit>` command and ask the user whether to revert.
- **Scope:** this is a prose step in the action file. It is not a new CLI feature and it does not name one fixed test command.

### 4. One check of the Kanban board baseline by a fresh reviewer

Proposal sentence: "Have a skeptical reviewer reconstruct one capability using the baseline alone, then compare it with the original decisions and acceptance tests. Report what the reviewer missed."

- **Problem:** `retire` trusts the area map. An area marked `covered` is the only reason its old requests may leave the tree. Nobody has tested whether a reader can rebuild an area from its requirements file alone.
- **Why this area:** most of the 30 user requests retired on 2026-12-05 belong to the `kanban-board` area.
- **Wanted, once, for this one area:**
  1. A reviewer agent reads only `docs/product-requirements/kanban-board.md`. It writes down what the board must do and how to check each rule.
  2. A second step compares that text with the board's tests and with the retired work items of the area. Read a retired item with `do-work-cli --format text show <id>`. The ids are in `do-work/archive/retired.md`.
  3. The result is a short report of rules the requirements file misses or states differently.
  4. Each real gap becomes a rule in the requirements file, or a pending question there when the sources disagree.
- **Scope:** no new action and no new code. One area, one time.

### 5. A mention that nothing reads stops blocking retirement

Proposal sentence: "Repoint human-facing links and migrate live inputs only when their consumers still work."

- **Problem:** `retire` holds a user request when any tracked non-Markdown file contains its archive path as text (the finding `RETIRE-HELD-CODE-REFERENCE`). The scan cannot tell a file that reads the archive from a file that only mentions a path. Test fixtures use low ids such as `do-work/archive/UR-001`, which are also real archived ids, so a fixture string can hold a real request forever.
- **Evidence from the dry run of 2026-12-06:**
  - 66 user requests carry this hold. 17 of them have no other hold.
  - Old HTML reports under `ai-reports/` name 47 of them. These reports hold copies of code and paths.
  - Go test files name 27 of them. The sampled tests write these paths into a temporary repository. They do not read this repository's archive.
  - One true live input was found: `_dev/tests/fast-stages.json` lists `do-work/archive/UR-003/input.md` as an exact input, and `skills/do-work/tools/do-work-cli/internal/heavyverification/heavy_maintainer_tree_test.go` line 322 names the same file.
- **Wanted outcome:** a text mention that nothing reads does not hold a user request. A real live read is still protected, or is caught before the damage is permanent.
- **Pending answer on the mechanism (recommended first):**
  1. Turn the code-reference finding from a hold into a warning. The plan shows it beside the eligible user request with the files that name it, and the user sees it before the question. The test run of request 3 then catches a real live read, and `git revert` undoes the commit. This choice makes request 5 depend on request 3.
  2. Keep the hold, and change test fixtures to ids that can never be real. This does not free the 47 requests that old reports name, and every new test needs the same care.
- **Not wanted:** code that guesses whether a string is a fixture, and a list of folders that the scan skips.

## Out of scope

- The "compact-history" action as one large action.
- One index file per month, a folder size inventory, and an age rule based on "later material activity". The session rejected these three.
- Assigning the unmapped work items to feature areas and writing the requirements file for `suite-releases`. These are runs of the existing `do-work-knowledge baseline` action, not new requests.
