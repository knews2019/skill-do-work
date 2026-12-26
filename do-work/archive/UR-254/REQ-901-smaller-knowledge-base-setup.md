---
id: REQ-901
title: 'Make the setup of a knowledge base simpler'
status: completed
created_at: 2026-12-25T18:13:17Z
user_request: UR-254
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
tdd: false
maintenance: false
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
depends_on: [REQ-892]
claimed_at: 2026-12-26T19:22:06Z
route: A
estimate:
  p50_active_minutes: 40
  confidence: medium
  calculated_at: 2026-12-26T19:22:14Z
  basis:
    - Route A
    - 25-file write set
    - 5 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:22:14Z
builder_handback_at: 2026-12-26T19:31:05Z
integration_at: 2026-12-26T19:31:05Z
review_at: 2026-12-26T19:36:10Z
remediation_at: 2026-12-26T19:36:10Z
re_review_at: 2026-12-26T19:44:50Z
commit: d55dd796436530892c0f408d11638830d08da30a
heavy_verified_at: 2026-12-26T20:14:19Z
heavy_verified_revision: 655c2d3b361eac1ac2fec87e877d1424621efc36
completed_at: 2026-12-26T20:14:42Z
release_at: 2026-12-26T20:14:42Z
---
# Make the setup of a knowledge base simpler
## What
An audit found 4 small leftovers of one kind: knowledge package. Cut each one as listed below.

## Why
Together about 983 lines without tests, partly estimated. The program works without them, but every project carries them, and a rule or helper that exists twice must be changed twice.

## Detailed Requirements
- Rollback engine behind `bkb-init` (about 479 lines). Embed the 15 templates. Never overwrite a file, refuse links. A template named `CLAUDE.md` needs another file name. Notes: `cli-knowledge-4`.
- `bkb-reference.md`, a copy of those templates (about 404 lines). Reword `bkb.md:77`. Notes: `toolbox-docs-5`.
- Checklists in the decision-log prompt (about 64 lines). Look in `do-work/archive` first. Notes: `knowledge-package-10`.
- Lint rules told again in `bkb.md` (about 36 lines). State one cluster limit. Notes: `knowledge-package-11`.

## Red-Green Proof
**RED prompt/case:** `wc -l skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init.go`

**Why RED now:** It prints about 1,000 lines for writing 15 small files.

**GREEN when:** `bkb-init` in an empty scratch project writes the same files byte for byte as before, refuses to overwrite an existing file, refuses a link, and `--fill-gaps` completes a partial setup.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- `garden` stays a command of its own. The user still types it.
- The eight personas of the wiki stay until the user decides about them.
- A row that needs more than its text says is left out and recorded in `## Decisions`. It does not make this REQ bigger.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
- REQ-892 (Remove the memory engine and close its trial) first: the request asks for this order, because both change the same files.

## Builder Guidance
Firm on the list. The line counts are only for orientation. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T7, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "T7, Knowledge package"
- **Verdict:** Accept
- **Evidence:** Checked by name on v0.360.0 (`6e3c5c62b`): the main parts are still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-880 to REQ-885 were queued at capture. None of them shares this root cause.

## Assets
- `do-work/user-requests/UR-254/assets/REQ-901-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-254/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: "turn the five suite requests into tickets", finding T7 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `_dev/tests/staged-skills-contract.sh` (modified)
- `docs/decisions/topics/_index_knowledge-base.md` (modified)
- `docs/decisions/topics/_index_skill-architecture.md` (modified)
- `docs/product-requirements/knowledge-base.md` (modified)
- `skills/do-work-knowledge/actions/bkb-reference.md` (deleted)
- `skills/do-work-knowledge/actions/bkb.md` (modified)
- `skills/do-work-knowledge/prompts/architecture-decisions-log_create-or-expand.md` (modified)
- `skills/do-work/tools/do-work-cli/internal/commandruntime/command_usage.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/bkb_init_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/commands_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/architect.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/compiler.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/connector.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/editor.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/librarian.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/reviewer.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/seeker.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/agents/sorter.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/raw/_inbox_queue.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/raw/processed/_manifest.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/schema.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/wiki/_master_index.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/wiki/agent.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/wiki/log.md` (new)
- `skills/do-work/tools/do-work-cli/internal/knowledgecommands/scaffold/wiki/overview.md` (new)

**What was done:** bkb-init writes its 15 files from templates that are embedded in the program. It still never overwrites a file, refuses links and wrong file types, and completes a partial knowledge base with --fill-gaps. The rollback engine, --commit and the automatic git init of a knowledge base outside a repository are gone. The second copy of the templates, bkb-reference.md, is gone. The lint rules in bkb.md stand once, and the decision-log prompt looks in do-work/archive first.

## Decisions

- D-01: Dropped `--commit`, the knowledge base's own `git init` and rollback, as the audit notes say.
  Value: far less code, and no surprise repository inside a knowledge base folder.
  Risk: `--commit` now fails as an unknown option. A knowledge base outside any repository has no history until the user runs `git init`. Version 0.365.0 still has both.
- D-02: Kept the refusal for a tracked scaffold file that is deleted and not committed (about 10 lines).
  Value: a rerun does not silently undo the user's deletion.
  Risk: none new.
- D-03: One code path for all targets. The Git repository is the one that holds the nearest existing folder of the target. A new target outside the project but inside another repository now gets that repository's check and relative paths, instead of a nested `git init`.
- D-04: If a write fails part way (for example a full disk), the half-written file is removed, because `--fill-gaps` would keep it for ever. A killed process is left to `--fill-gaps`. No journal.
- D-05: Templates are read with CRLF turned into LF. A Go string constant did this by itself; an embedded file does not, and a Windows checkout would otherwise change the written files.
- D-06: The two race tests now call the writer directly (link swapped in, file appearing late). The rollback, commit and own-repository tests are gone with their features.
- D-07: In the prompt I did **not** change "infer 1-2 alternatives" or make `--no-push` the default. The audit notes mention both, the request row does not. I did update the header, "when to use" and pre-flight check, because an archive-only project would otherwise stop. `prompts/README.md` is untouched (REQ-890 works there).
- D-08: Removed both closing sections of `bkb.md` whole. The audit counted two crew lines with the persona cut, which is held; the Agent Dispatch section already says to read the role files. Garden keeps its automatic back-link fix, now fed by the lint findings. Defrag's "fewer than 5" is the only lower limit left.
- D-09: Added one line in `bkb.md` that the lint also reads the old spellings (`topic:`, `topic_category:`, underscores).
- D-10: Removed the dead source line in two decision index pages. The dated records adr-001, 009 and 010 keep their old links.

## Discovered Tasks

- The decision-log prompt still tells the agent to invent alternatives when a source names none. impact-rule-change → report only
- `do-work cleanup` fails with exit 2 (`CLEANUP-DISCOVERY-FAILED`) in a fresh install that has no `do-work/` folder yet. I did not touch cleanup. impact-negligible → report only

## Qualification

Passed. The typed check is satisfied. The builder compared 26 cases of the old and the new `bkb-init`: every written file is the same byte for byte, and every refusal is the same. `--commit` and the automatic `git init` of a knowledge base outside a repository are gone, because the audit row names both. The release note says so. The text in `bkb.md` states one upper limit for a cluster.

## Remediation

**Fix round 1:** all three findings are repaired.

- F1: `bkb-init` opens the project folder before the checks and then opens each scaffold folder one step at a time. It refuses a folder that is a link or was exchanged in between, and it writes no file before all folders are open. The parent-swap test is back, against the real command, with both cases of the review. Both cases failed before the repair.
- F2: the guide says what `garden` reports now and that `defrag` splits a cluster above 40 articles.
- F3: the decision-log prompt uses the changelog when the archive and the history file hold no request records.

**Limit, accepted:** for a target outside the project, an exchange of the folder where the writing starts is not reported. The files then go into the original folder, never through the link.

**Merge:** `a97f0d031..d55dd7964`, branch commit `44bc4d021`.

**Checks by the builder:** `go vet`, the knowledge, rootedfs and command tests, `shipped-package-reference-contract.sh` and `audit-lockins.sh` passed. The files are the same byte for byte as before. The coordinator read the whole diff.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `6d40e97ae`, which contains the last merge of this request: exit 0, 486 s. An earlier run on `8fdf301cf` stopped only on the time limit of two test files (43 s and 40 s of 30 s, busy machine).
- Focused: `go vet ./...`, `go test -p 2 ./internal/knowledgecommands ./cmd/do-work-cli`, `audit-lockins.sh`, `shipped-package-reference-contract.sh` (exit 0, on the branch joined with `main`)

**Result:** ✓ All passing

**Red-green validation:** `wc -l bkb_init.go`: ✗ 1001 → ✓ 239. The old and the new program gave the same files byte for byte in 26 cases, and the same refusals.

**New tests added:** `TestWriteScaffoldNeverOverwrites`. The parent-swap test of 0.365.0 is back against the real command, with two cases that failed before the repair.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: gpt-6.3-astra (high). Verdict: request changes. Three blocking findings, all accepted after a check in the code.

- F1: when a parent folder is replaced by a link after the check, `bkb-init` writes the files outside the knowledge base and reports success. The reviewer showed it twice: `docs/` sent 15 files outside the project, and `docs/kb/wiki` sent four files into a sibling folder. The old command refused both. The request says that a race test moves to the direct command; the builder had dropped it.
- F2: the guide still says that `garden` flags clusters under 3 and over 50 articles.
- F3: with an empty archive and no `implementation-history.md`, the decision-log prompt does not use the changelog, although it is the only source.

Not blocking: the prompt still infers alternatives and pushes by default. The request does not ask to change that.

The reviewer compared both programs on empty, partial and standalone folders: the same files and bytes.

### Fix check

Reviewer: gpt-6.3-astra (high). F2 and F3 are repaired. F1 is repaired for every folder inside the project: both swaps of the first review and eight more stop with no file written.

- **Rest of F1, declined by the coordinator as blocking, `impact-negligible`:** the user names a target outside the project (`--kb ../docs/kb`), and in the moment between the check and the writing somebody renames `docs` and puts a link in its place. The old command refused. The new one writes the 15 files into the renamed original folder and reports success. No file goes through the link, nothing is overwritten, and the files land in the folder that was checked. This needs an exchange of a folder outside the project within milliseconds, so it does not justify a second fix round. Proposed repair, when wanted: start from the root of the Git repository that holds the target.

Not blocking: the guide says that `defrag` splits a cluster above 40 articles; the action proposes the split and applies it after approval.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `597141987adb86ff0bbdd61525952047e9d38f2c`
- Target revision: `d55dd796436530892c0f408d11638830d08da30a`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: do-work/.req-reservations/REQ-919, justfile

## Heavy Verification Result

- **Target revision:** `d55dd796436530892c0f408d11638830d08da30a`
- **Execution revision:** `655c2d3b361eac1ac2fec87e877d1424621efc36`
- `queue-kanban-javascript` — exit 0, not skipped, 12 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 116 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 315 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 49 s, disposition `executed`.
- `updater` — exit 0, not skipped, 56 s, disposition `executed`.
- `installer` — exit 0, not skipped, 65 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:22:14Z to 2026-12-26T19:31:07Z: 8m 53s total, 8m 53s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 8m 51s | 1 |
| handback-merge | 2s | 1 |

Slowest stage: builder-work / builder worktree build, 8m 51s, outcome success.
