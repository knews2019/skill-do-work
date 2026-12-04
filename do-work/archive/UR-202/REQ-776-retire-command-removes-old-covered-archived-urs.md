---
id: REQ-776
title: 'Retire command removes old covered archived URs'
status: completed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-777, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-775, REQ-778]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-action-files.md]
impact: impact-user-visible
effort_estimate: effort-substantive
tdd: true
maintenance: false
route: C
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go, skills/do-work/actions/retire.md, skills/do-work/SKILL.md, skills/do-work/actions/help.md, _dev/tests/staged-skills-contract.sh]
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-04T00:49:19Z
  basis:
    - Route C
    - 14-file write set
    - 2 subsystems involved
    - 8 acceptance criteria
claimed_at: 2026-12-04T00:44:06Z
dispatch_at: 2026-12-04T00:58:00Z
builder_handback_at: 2026-12-04T01:16:06Z
planning_at: 2026-12-04T00:54:25Z
integration_at: 2026-12-04T01:39:28Z
review_at: 2026-12-04T01:50:55Z
kb_status: pending
commit: e1205c24e5057b47e48e4fdc613446d9a70a152b
heavy_verified_at: 2026-12-04T02:00:04Z
heavy_verified_revision: e1205c24e5057b47e48e4fdc613446d9a70a152b
completed_at: 2026-12-04T02:00:32Z
release_at: 2026-12-04T02:00:32Z
---
# Retire Command Removes Old Covered Archived URs

## What

Add `do-work retire [--older-than 30d] [--dry-run] [--commit]`: a deterministic command, with no model, that removes finished UR folders from `do-work/archive/` when they are old enough and their feature areas are covered by the baseline. Git history keeps every removed file, and `do-work/archive/retired.md` keeps one lookup line per removed id.

## Why

Nothing in the suite removes a finished work item. `skills/do-work/actions/cleanup.md:16` says cleanup "never deletes" work items, and `:128` says URs and REQs are "only ever moved, never deleted". On the consumer repo the archive is 2,639 tracked files in 486 UR folders, the largest tracked folder, and every search returns old REQs that contradict newer ones. The owner cannot delete it by hand, because the id allocator, the board and many doc links read it. The owner: "they are still in git, so you don't need to be too scared of deleting things".

## Detailed Requirements

- A UR is eligible when all of these hold: it sits in `do-work/archive/`; every REQ that names it in `user_request:` is terminally resolved (the Pass 1 closure predicate, `skills/do-work/actions/cleanup.md:54`); its newest `completed_at` is older than the limit; it is not under `archive/hold/`; and every feature area its REQs map to is `covered` in `docs/product-requirements/areas.md`.
- A REQ maps to an area through `prime_files`. A REQ with no usable `prime_files` holds its UR until the area map assigns it.
- For each eligible UR the command:
  1. appends one line per REQ and one for the UR to `do-work/archive/retired.md`, holding the id, the title, the exact path and, for a REQ, the first sentence of its own `## What` section copied by the program, under a batch heading that names one commit containing every listed path;
  2. rewrites each inbound link in tracked files outside `do-work/` so it keeps its label and points at that id's anchor in `retired.md` (reuse the Repoint Documentation Links step, `skills/do-work/actions/cleanup.md:172-189`);
  3. removes the folder with `git rm`;
  4. commits by exact path.
- It works in its own worktree and rechecks eligibility against the integration tip before it integrates (the Pass 5 pattern, `skills/do-work/actions/cleanup.md:134-138`).
- It holds a UR, and reports why, when a tracked file outside `do-work/` embeds one of its assets as an image, or opens one of its files by path in code.
- `--dry-run` prints the full plan and the held list with each reason.
- A new `do-work show REQ-NNN` subcommand (the CLI has none today) prints a retired file from git by its lookup line. The batch commit also serves `git grep <text> <commit> -- do-work/archive` for a search by content.
- A new `actions/retire.md` documents the command, routed from `skills/do-work/SKILL.md`.
- `retire` never runs automatically, never touches `queue/`, `working/`, `user-requests/` or `archive/hold/`, and never rewrites git history.

## Constraints

- No model-written summary per retired REQ; the lookup line plus git history is the whole record. The `## What` sentence is copied, never rewritten.
- Write `retired.md` lines in the grammar REQ-777 (id allocators never reuse a retired id) defines, through its shared parser.
- Untracked files are out of scope here; run scratch is REQ-781's.

## Dependencies

- REQ-775 (baseline action): defines `areas.md`, which the coverage gate reads.
- REQ-778 (archive readers treat a retired id as resolved): must ship first so no retired id ever reads as missing. It depends on REQ-777, so the allocators also ship first.
- REQ-780 (cleanup wording) depends on this REQ.

## Builder Guidance

The command deletes tracked files, so follow the suite's commit-preflight and exact-path rules; a bare invocation must not mutate (`--dry-run` is the default or the plan is printed before anything changes, builder's choice, stated in the action). Reuse existing cleanup helpers for the closure predicate, link repointing and worktree recheck rather than copying them.

## Red-Green Proof

**RED prompt/case:** A fixture with four archived URs: old and covered, old and not covered, recent, and old and covered but under `archive/hold/`. Run `do-work retire --dry-run`.
**Why RED now:** No `retire` command exists.
**GREEN when:** `--dry-run` lists exactly the first as eligible and names the reason for each of the other three (the fourth as held). After `--commit`: the folder is gone, `retired.md` has its lines, `do-work show` prints the old REQ text byte for byte, a doc that linked the REQ still has a valid relative link, and every file under `queue/`, `working/`, `user-requests/` and `archive/hold/` is byte-identical to before. `cleanup` output on a repo with nothing to retire and no stale runs is unchanged. Proven by Go tests in the new retire package (names chosen by the builder) covering each of these cases.
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 2, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C2, new action `retire`** (`actions/retire.md` plus a deterministic CLI command): remove finished UR folders older than a limit, only when their feature areas are covered by the baseline."
- **Original severity:** none given ("No incident: this is a size and consistency finding").
- **Evidence:** `skills/do-work/actions/cleanup.md:16` and `:128`; this repo's archive is 200 entries and 36 MB; the consumer's is 2,639 files.
- **Surface-cost:** Flagged — no incident, a size finding. Adds a CLI command, a lookup file every reader must honor, and link rewriting. The user accepted that cost.
- **Verdict:** Discuss; user answered Accept on 2026-12-03.
- **Remedy:** deterministic `retire` with dry-run, lookup lines, link repointing, holds, own-worktree recheck, and `do-work show`.

## Triage

**Route: C** - Complex

**Reasoning:** A new feature with several components: the first Go reader of the area map, a writer and lookup for the retired list, a deleting command with many hold reasons, a new `show` command, and a new action with routing. Many requirements, and it deletes tracked work items, so the design decisions are written down before the build.

**Planning:** Required

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "new CLI command that deletes tracked files".
- `_dev/primes/lessons-action-files.md` — 8851 tokens, `slugged: partial` — matches "new action file and routing".

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Followed the brief's order and D-01 to D-18: code in package `cleanup` (no new package), the area-map parser and the retired-record writers and lookup in `repositorymodel`. (from the builder hand-back)
- [x] **[APPLY]:** RED commit `0a0c31ba` (tests plus empty stubs so they compile and fail by assertion), then GREEN `a1331559`. Only the 14 Scope files. (from the builder hand-back)
- [x] **[UNIFY]:** `git diff --stat main...HEAD`: the 14 Scope files, 2345 insertions, 6 deletions. Checked each: no debug output, no stray file, both marked fixture blocks unchanged, the `cleanup_git.go` change is the one D-09 extension and the two existing link tests pass unchanged, the `cleanup_commands.go` change is the one map entry. (from the builder hand-back)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C2 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Plan

Pointers are at main HEAD `11644f20` (REQ-775 released as 0.335.6, REQ-777 as 0.335.7, REQ-781 as 0.335.8, REQ-773 as 0.335.9, REQ-778 as 0.335.10). The plan agent was not spawned; the pre-dispatch agent planned directly, as the run guide says.

**Approach.** `retire` is a deterministic planner plus one guarded Git transaction, built inside the existing `cleanup` package so it reuses that package's link rewriter, shared dirt reader, transaction plumbing and test fixtures without exporting them (D-01). It reads three inputs and fails closed on each: the repository snapshot, `docs/product-requirements/areas.md` through a new shared parser (D-02), and `do-work/archive/retired.md` through REQ-777's parser, extended with a lookup and a writer beside it (D-07, D-08). The default call only plans; `--commit` deletes, writes the lookup lines, repoints links and commits once, all in one transaction that rolls back on any failure (D-05, D-10).

**Tasks (4):**

1. **Model layer (`internal/repositorymodel`).** `ParseAreaMap` and `AreasForRequest` implement `baseline.md`'s Parse contract and Mapping rule (D-02). Beside the retired parser: the three `Format*` writers, and `Lookup`, which returns the path and batch commit of a retired id (D-07, D-08). Tests: parse contract, refusals, mapping rule, writer round trip, lookup.
2. **Retire planner (`internal/cleanup/retire_plan.go`).** Candidate URs, membership, every hold reason as its own finding code (D-03, D-04), the reference scan over tracked files outside `do-work/` (D-09), and the planned deletions, retired lines and link rewrites. Read-only.
3. **Retire apply and `show` (`retire_apply.go`, `retire_commands.go`, registration in `cleanup_commands.go`, one extension in `cleanup_git.go`).** One `gittransaction.ExecuteTransaction` with commit: recheck on a fresh read, write `retired.md`, delete, rewrite links, parse back, commit (D-05, D-06, D-10). `show` resolves an id in REQ-778's order (D-08). Findings never carry the deleting argv (D-12).
4. **Action and routing.** `skills/do-work/actions/retire.md` (D-15), a routing row and argument hint in `skills/do-work/SKILL.md`, one menu line in `skills/do-work/actions/help.md`, and the action in `_dev/tests/staged-skills-contract.sh` `core_files`.

**Plan validation.**
- Requirement coverage: eligibility (D-03, D-04) → task 2; area mapping (D-02) → task 1; the four per-UR steps → tasks 2 and 3 (lines D-06/D-07, links D-09, `git rm` and exact-path commit D-10); own-worktree recheck → task 3 (D-11, ESCALATE: in place, not a separate worktree); asset and code holds → task 2 (D-09); `--dry-run` plan and held list → task 2 (D-13); `do-work show` → task 3 (D-08); `actions/retire.md` and routing → task 4; never automatic and never touching `queue/`, `working/`, `user-requests/`, `archive/hold/` → D-14, pinned by the commit test; one parser for `retired.md` → D-08.
- No orphan tasks: each task traces to the list above.
- Scope sanity: 4 tasks, under the 5-task flag.
- Consumer field contract: the action reads `findings[].code` (`RETIRE-ELIGIBLE`, `RETIRE-HELD-*`), `affected_ids` (the UR first, then its REQs), `affected_paths`, `evidence` (age, areas, reason detail), and `changes[]` (each planned deletion, the `retired.md` change and each rewritten doc). `show` gives the resolved `source`, `path` and `commit` in its finding evidence and the exact bytes in `--format text` (D-08).
- Warning: the REQ text names "a new retire package"; D-01 places the code in package `cleanup` instead. The REQ's tests still live in their own files.

*Planned by the pre-dispatch agent (no Plan subagent, per the run guide)*

## Exploration

**Required lessons.** Both satellites stay dropped for budget (the section above). I read these families by fixed-string grep instead: in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`, `[family: destructive-next-argv]` (REQ-629, REQ-660, REQ-781: a finding's `next_argv` is followed literally, so the deleting argv goes only in the stop reason; a self-referencing `next_argv` on a refusal is cleared by `NormalizeResult`), `[family: commit-preflight-before-side-effect]` (validate every commit precondition before the first side effect), `[family: guard-on-one-entry-path]` (REQ-769/772: Git status is not the whole dirt answer; call the shared dirt reader), `[family: alternate-writer-contract-drift]` and `[family: paired-predicate-drift]` (REQ-777: two parsers of one grammar drift); in `_dev/primes/lessons-action-files.md`, `[family: example-path-read-as-citation]` (REQ-775: a consumer `docs/` path in shipped prose takes the `<project-root>/` prefix). Archived REQs read: REQ-775 (D-02, D-04, D-08, D-10, D-13 and Lessons Learned), REQ-777 (D-01 to D-05 and D-11), REQ-778 (D-01, D-03, D-04, D-07, D-08, D-16, D-23 and Lessons Learned: re-run a reader sweep against main at integration time).

**Facts at main HEAD that shape the design:**

| # | Fact | Pointer |
| --- | --- | --- |
| E1 | No Go code parses `areas.md`. REQ-775 shipped the format and its Parse contract and Mapping rule as prose; `baseline-areas` only tallies `prime_files` values. Retire writes the first parser (D-02). | `skills/do-work-knowledge/actions/baseline.md:23-52`; `skills/do-work/tools/do-work-cli/internal/knowledgecommands/baseline_areas.go:46-56` (how `prime_files` is read: `FieldEvidenceByName["prime_files"].ListValues`, trimmed, deduplicated) |
| E2 | The retired parser reads ids only. `show` needs a path and a commit per id, so the parser gains a lookup, and the writer sits beside it (D-07, D-08). | `internal/repositorymodel/retired_records.go:10-16` (types and patterns), `:25` (`ParseRetiredRecords`), `:59` (`HasID`), `:93` (`IsRetiredID`); snapshot fields `repository_model.go:126-127`, read at `:184-212` |
| E3 | The closure predicate is `schemanormalization.IsTerminalResolved` (completed variants and `cancelled`; `failed` holds). Pass 1 derives membership by scanning `user_request` and skips `archive/hold/`. | `internal/schemanormalization/schema_normalization.go:222-225`; `internal/cleanup/cleanup_plan.go:64-98` |
| E4 | Cleanup's link rewriter maps a resolved relative target to a new path and keeps the link's own `#fragment`; it skips targets without a `/` and never matches absolute URLs. Its only callers are `EnrichDocumentationLinks` and `applyOperation`. | `internal/cleanup/cleanup_git.go:19-53` (tracked `*.md` outside `do-work/` via `git ls-files`), `:55-95` (`rewriteMarkdownTargets`); `cleanup_apply.go:285` |
| E5 | `ApplyPlan` applies independent groups: a group that fails preflight is skipped and the others still run. Retire needs all-or-nothing (REQ-778 seam 4), so it calls `gittransaction.ExecuteTransaction` directly. With `Commit`, the transaction refuses a non-empty index, stages with `git add -A -- <paths>` (a deletion is staged like `git rm`), commits, and rolls back on any mutate error. | `internal/cleanup/cleanup_apply.go:27-120`, `:254-301` (`applyOperation`, delete via `os.Remove` after `RecordTouched`); `internal/gittransaction/git_transaction.go:448` (`ExecuteTransaction`), `:167` (`PreflightTargets`), `:942-948` (`targetIsDirty`) |
| E6 | The shared dirt reader adds hidden edits (skip-worktree, assume-unchanged) to porcelain status. It does not report ignored files. | `internal/cleanup/worktree_lifecycle.go:529-575` (`worktreeDirtyPaths`) |
| E7 | Discovery skips `assets/` folders and dot-directories, so the snapshot never lists a UR folder's full file inventory. Retire takes the inventory from `git ls-files` and compares it with a walk of the folder (D-03, `RETIRE-HELD-UNCOMMITTED`). | `internal/repositorymodel/repository_model.go:214-226` |
| E8 | `RequestRecord` carries `RequestTitle`, `DependsOn`, `AddendumTo`, `UserRequestID`, `CompletedAt`; `requestmodel.ParseTimestamp` parses `completed_at`. Archived `cancelled` REQs carry `completed_at` (for example `do-work/archive/UR-088/REQ-480-*.md`). | `internal/requestmodel/request_model.go:34-91`, `:306-314`, `:404` |
| E9 | Command registration is `cleanup.Handlers()` (one map); `main.go` loops over it, so new names need no `main.go` change. Text output can be exact bytes through `ExactTextOutput`. Outcome `findings` exits 1. | `internal/cleanup/cleanup_commands.go:24-26`; `cmd/do-work-cli/main.go:34`; `internal/commandruntime/command_runtime.go:95`; `internal/resultmodel/result_model.go:803-815`, `:820` (`NormalizeResult`) |
| E10 | The doctor's `FAILED-WITHOUT-FOLLOW-UP` reads `addendum_to` in reverse: retiring a follow-up while its failed original stays would raise it (REQ-778 D-08 seam). | `internal/doctor/doctor_scan.go:295-302` |
| E11 | Routing surfaces for a new core action: the `SKILL.md` argument hint and routing table, the `help.md` menu, and the staged-skills `core_files` list. No CLI command catalog doc lists `baseline-areas`, so none needs `retire`. | `skills/do-work/SKILL.md:4`, `:43-45`; `skills/do-work/actions/help.md:23-24`; `_dev/tests/staged-skills-contract.sh:25-58` |
| E12 | This repo has no `docs/product-requirements/areas.md`, so `retire` refuses here until a baseline exists. That is the intended fail-closed answer, not a bug. | `ls docs/product-requirements` (absent) |

**Tests to model on:** `internal/cleanup/cleanup_plan_test.go:220-268` (fixture helpers `cleanupRequest`, `cleanupRepository`, `writeCleanupFile`, `commitCleanupFixture`, `runCleanupGit`), `cleanup_commands_test.go:14-33` (drive a handler through `commandruntime.NewRuntime`), `cleanup_git_test.go:15-37` (link rewrite with anchor and bare mention), `cleanup_apply_test.go:413` (`TestCleanupCommitContainsOnlyExactTouchedPaths`), `internal/repositorymodel/retired_records_test.go:64-140` (do not edit the two marked fixture blocks).

*Exploration done directly by the pre-dispatch agent (no subagent, per the run guide)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (new) — the one parser of the area map and its mapping rule (D-02)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go` (new) — parse contract, refusals, mapping rule
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modify) — record writers beside the parser, and a lookup of path and batch commit (D-07, D-08)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modify) — writer round trip and lookup tests; both marked fixture blocks unchanged
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (new) — candidates, membership, hold reasons, reference scan, planned changes (D-03, D-04, D-09, D-13)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (new) — the one transaction: recheck, write, delete, rewrite, parse back, commit (D-05, D-06, D-10)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (new) — retire and show handlers and options (D-05, D-08, D-12)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (new) — the retire and show tests (D-16)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modify) — register retire and show in the handler map
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modify) — a destination with a fragment replaces the link's fragment (D-09)
- `skills/do-work/actions/retire.md` (new) — the action (D-15)
- `skills/do-work/SKILL.md` (modify) — argument hint and routing row
- `skills/do-work/actions/help.md` (modify) — one menu line
- `_dev/tests/staged-skills-contract.sh` (modify) — the new action in the core file list

**Files I will NOT touch:** the cleanup passes and their prose (`cleanup_plan.go`, `cleanup_apply.go`, `cleanup_stale_runs.go`, the cleanup action file; REQ-780 owns the cleanup wording), the board module (it never shows a retired file), `knowledgecommands` (the tally does not read the map), the do-work-knowledge baseline action, `main.go`, `resultmodel`, both marked fixture blocks in the retired-records tests, VERSION and every changelog (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] A UR is eligible only when it sits directly in `do-work/archive/`, every REQ naming it is terminally resolved, its newest `completed_at` is older than the limit, it is not under `archive/hold/`, and every area its REQs map to is `covered`; a REQ with no usable `prime_files` holds its UR until the request table assigns it.
- [ ] For each eligible UR: one `retired.md` line per REQ and one for the UR (id, title, exact path, copied first `## What` sentence) under a batch heading naming one commit that contains every listed path; inbound links in tracked files outside `do-work/` keep their label and point at the id's anchor; the files are removed; one exact-path commit.
- [ ] Eligibility is rechecked on a fresh read immediately before mutation (D-11).
- [ ] A UR is held, with the reason, when a tracked file outside `do-work/` embeds one of its assets or opens one of its files by path in code.
- [ ] The default and `--dry-run` print the full plan and the held list with each reason, and change nothing.
- [ ] `do-work-cli show REQ-NNN` prints a retired file from git byte for byte by its lookup line.
- [ ] `actions/retire.md` documents the command and is routed from `SKILL.md`.
- [ ] Retire never runs automatically, never changes `queue/`, `working/`, `user-requests/` or `archive/hold/`, never rewrites history; cleanup output with nothing to retire is unchanged.

## Decisions

- **D-01** (DECIDE & STATE) **Where the code lives.** `retire` and `show` are new files in package `internal/cleanup` (`retire_plan.go`, `retire_apply.go`, `retire_commands.go`, `retire_test.go`) and register through `cleanup.Handlers()`, so `main.go` does not change. Reason: the command reuses that package's unexported link rewriter (`rewriteMarkdownTargets`), shared dirt reader (`worktreeDirtyPaths`), Git helper (`cleanupGit`) and test fixtures; a separate package would have to export all of them. The REQ's "new retire package" is satisfied by the separate files and tests.
- **D-02** (DECIDE & STATE) **One area-map parser, the first in Go.** No Go code reads `areas.md` today (E1), so "reuse REQ-775's parser" means implement `baseline.md`'s Parse contract and Mapping rule once, in `internal/repositorymodel/area_map.go`, for every later reader. API: `type AreaMap`, `func ParseAreaMap(text string) (AreaMap, error)`, `func (areaMap AreaMap) AreasForRequest(requestID string, primeFiles []string) (areaNames []string, mapped bool)`, and `func (areaMap AreaMap) AreaState(areaName string) string`. Parse contract, exactly as `baseline.md:50` says: a table starts at its exact header row (cells compared after trimming), ends at the first line that does not start with `|`; the `| --- |` separator row is skipped; each cell is trimmed and loses one pair of backticks; `none` is a literal; an `Archived prime names` cell is split on commas first, then each item is trimmed and stripped. Values match byte for byte (`prime_files` values trimmed, as `baseline-areas` reads them; request ids compared to the REQ's own `id` byte for byte, so `REQ-42` does not match `REQ-042` and the REQ stays unmapped, which holds). Mapping rule, exactly as `baseline.md:52` says: a REQ maps to every row whose `Prime` or `Archived prime names` contains one of its `prime_files` values, plus the area the request table assigns; it is mapped only when it has at least one value and every value matches a row, or when the request table assigns it. **Refusals (whole command, `RETIRE-AREA-MAP-INVALID`, naming the line):** no area table; a row with the wrong cell count; a `State` other than exactly `covered` or `not covered`; an empty or repeated `Area`; one prime name in two rows; a request row whose `Area` names no row; one request id in two request rows. The request table is optional (a map written before REQ-775's D-08 has none; no table means no assignment, which only adds holds). A missing file is `RETIRE-AREA-MAP-MISSING`; a symlink, a non-regular file or a read error is `RETIRE-AREA-MAP-INVALID`. The file is `<repo-root>/docs/product-requirements/areas.md`, read as a regular file under the repository root.
- **D-03** (DECIDE & STATE) **Eligibility: candidates, membership and every hold reason.** Candidates are the directories named `UR-<digits>` directly under `do-work/archive/` or `do-work/archive/hold/` (the second kind only to report it). Members of a UR are every REQ file in the snapshot (queue, working, archive, hold included) whose `user_request` equals the UR id, plus every REQ file inside the folder (`assets/` evidence files are folder contents, not members). The closure predicate is `schemanormalization.IsTerminalResolved`, the same call Pass 1 and work Step 8 make. A UR is eligible only when no hold reason applies. Each reason is its own finding code, a UR can carry several, and each finding names the REQ ids or paths that cause it:
  - `RETIRE-HELD-IN-HOLD-FOLDER` — the UR folder is under `archive/hold/`. Reported, never touched.
  - `RETIRE-HELD-UR-RECORD` — the folder has no `input.md`, or the same UR id also has an `input.md` elsewhere (for example in `user-requests/`).
  - `RETIRE-HELD-MEMBER-NOT-ARCHIVED` — a member sits in `queue/`, `working/` or `archive/hold/`, whatever its status.
  - `RETIRE-HELD-MEMBER-OPEN` — a member's normalized status is not terminally resolved (`failed` included).
  - `RETIRE-HELD-MEMBER-ELSEWHERE` — a member sits in another archive folder (another UR folder, `legacy/`), or a REQ inside the folder names another UR or none.
  - `RETIRE-HELD-ID-COLLISION` — a member id or the UR id is in the snapshot's collision list.
  - `RETIRE-HELD-ALREADY-RETIRED` — `retired.md` already lists a member id or the UR id (a stale line; a second line would duplicate the anchor).
  - `RETIRE-HELD-NO-COMPLETION-TIME` — the UR has no member REQ, or a member has no `completed_at` that `requestmodel.ParseTimestamp` accepts.
  - `RETIRE-HELD-TOO-RECENT` — the newest member `completed_at` is not older than the limit (D-04).
  - `RETIRE-HELD-UNMAPPED` — a member is unmapped by the Mapping rule (D-02).
  - `RETIRE-HELD-NOT-COVERED` — a member maps to an area whose `State` is `not covered`; the finding names the area.
  - `RETIRE-HELD-CANCELLED-DEPENDENCY` — a `cancelled` member is named in the `depends_on` of a REQ file in `queue/` or `working/` (REQ-778 D-16: a retired id satisfies a dependency, a live cancelled record does not).
  - `RETIRE-HELD-FAILED-ORIGINAL` — a member's `addendum_to` names a REQ whose file is on disk with status `failed` (REQ-778 D-08: retire a follow-up only together with its failed original; a failed original is never eligible, so the follow-up waits until the original is abandoned).
  - `RETIRE-HELD-UNCOMMITTED` — a path under the folder, or a loose member file, is not exactly what HEAD tracks: dirty by `worktreeDirtyPaths` (modified, staged, untracked, hidden edit), or present on disk (by a walk of the folder) but missing from `git ls-files` (this catches ignored files such as `.DS_Store`).
  - `RETIRE-HELD-ASSET-LINK` — a tracked Markdown file outside `do-work/` has a relative link target or an HTML `src="..."` / `src='...'` value that resolves to a file of the UR other than a REQ file or the UR's `input.md` (an embedded image or a linked asset; D-09).
  - `RETIRE-HELD-CODE-REFERENCE` — a tracked file outside `do-work/` that is not Markdown contains the folder path `do-work/archive/UR-<n>` (the folder name as on disk, followed by a non-digit or the end of the text), a loose member's repo-relative path, or a member REQ file's basename.
  Loose archive-root REQs (`do-work/archive/REQ-*.md`) whose `user_request` names the UR are members, so they are retired together with the folder (REQ-778 D-07 seam). **Whole-command refusals (fail closed, nothing planned):** `RETIRE-USAGE`; `RETIRE-DISCOVERY-FAILED`; `RETIRE-INPUT-UNREADABLE` when the snapshot has any `WarningMessages`, any `DamagedRecords`, or a `RetiredReadError` (an unreadable REQ anywhere could be a hidden member, and the writer must not append to a list it cannot read; each warning is listed); `RETIRE-AREA-MAP-MISSING` / `RETIRE-AREA-MAP-INVALID` (D-02); `RETIRE-REFERENCE-SCAN-FAILED` when a Git read (`ls-files`, status, `rev-parse`) fails, including outside a Git repository.
- **D-04** (DECIDE & STATE) **Age.** The age source is the newest `completed_at` across a UR's members (cancelled REQs carry one, E8). `--older-than <N>d`, `N` a positive decimal integer of days, default `30d`; any other form is `RETIRE-USAGE`. Eligible when `now - newest > N × 24h`. Tests inject the clock through a package-level `retireNow = time.Now` variable. Reason: the REQ names `completed_at`; Git commit times change with every cleanup move and are not the finish time.
- **D-05** (DECIDE & STATE) **Only `--commit` mutates, and it makes one commit per run.** Bare `retire` and `retire --dry-run` are the same read-only plan. `retire --commit` deletes every eligible UR's files, writes `retired.md`, rewrites every link and makes exactly one exact-path commit. `--dry-run --commit` is `RETIRE-USAGE`. There is no mode that mutates without committing, because the batch heading must name a commit that holds every listed path and an uncommitted deletion leaves a tree no heading describes. Value: one `git revert` undoes a whole run, and one heading covers one run. Risk: a large first run on a big archive is one large commit; rerun with a larger `--older-than` for smaller batches.
- **D-06** (DECIDE & STATE) **The batch commit.** The heading names `HEAD` read at plan time, the commit that still contains every file being removed: `## Retired <YYYY-MM-DD> from commit <full lowercase hex sha>` (40 or 64 hex digits; the date is the UTC day of the run). The planner checks that each path to delete is in that commit (`git ls-tree -r --name-only <sha> -- <paths>` or `git cat-file -e <sha>:<path>`); `RETIRE-HELD-UNCOMMITTED` already guarantees the bytes match. `git grep <text> <sha> -- do-work/archive` then searches the removed text, as the REQ asks.
- **D-07** (DECIDE & STATE) **Record lines, written by the program.** Writers sit beside the parser in `retired_records.go`: `FormatRetiredBatchHeading(commit string, day time.Time) string`, `FormatRetiredRequestLine(id, title, path, whatSentence string) string` and `FormatRetiredUserRequestLine(id, title, folderPath string) string`, producing REQ-777 D-01's shape `- REQ-123 <a id="req-123"></a> — <title> — `<path>` — <sentence>` and `- UR-45 <a id="ur-45"></a> — <title> — `<folder>/``. The id is the frontmatter `id` (else the filename id), as written; the anchor is that token lower-cased. The title is the frontmatter `title`, with line breaks turned into spaces, backticks into `'` and ` — ` into ` - ` so the fields stay separable; an empty title becomes the file's basename. The path is the repo-relative path at the batch commit; the UR path is its folder with a trailing `/`. The sentence comes from the REQ's own `## What` section (the first column-0 `## What` heading): its first paragraph, each line trimmed and joined by one space, cut after the first `.`, `!` or `?` that is followed by a space or ends the paragraph (the whole paragraph when none). No section or an empty one: the line ends after the path field. Nothing else is changed: copied, never rewritten. A new file starts with a short header (`# Retired requests` and two prose lines saying each line names a removed file and how to print it with `do-work-cli --format text show <id>`), and the header has no column-0 line that starts with `- REQ-` or `- UR-` (REQ-777 D-01). Each run appends a blank line, the heading, a blank line, then the lines: URs ascending by number, each UR line followed by its REQ lines ascending by number. The record lines are verified by the round trip in D-10.
- **D-08** (DECIDE & STATE) **`show` and the one parser.** `ParseRetiredRecords` keeps reading ids exactly as today (both marked fixture blocks unchanged, so the board twin and the REQ-777/778 probes stay as they are). It also records, per id, the path field (the third ` — `-separated field, one pair of backticks stripped) and the commit of the nearest `## ` heading above the line (its first whitespace-separated token of 40 or 64 lowercase hex digits). New `type RetiredLookup struct{ ID, Path, Commit string }` and `func (records RetiredRecords) Lookup(id string) (RetiredLookup, bool)`, with `HasID`'s token rule. The board module gets no lookup: it never prints a file. **`do-work-cli show <REQ-N|UR-N>`** resolves in REQ-778 D-01's order: (1) exactly one record on disk for that id (`snapshot.RequestsByID`; for a UR its `input.md`) → print it from disk; two or more → refuse as ambiguous; (2) otherwise, when `snapshot.IsRetiredID(id)` and the lookup has a path and a commit → print `git cat-file blob <commit>:<path>` (for a UR, `<folder>input.md`); (3) otherwise refuse `SHOW-NOT-FOUND` (with an unreadable `retired.md`, `IsRetiredID` is false, so a retired id reads as not found, and the discovery warning is listed). `--format text` prints the exact bytes (`ExactTextOutput`); JSON gives one info finding `SHOW-RESOLVED` with evidence `source=disk|git`, `path=…`, `commit=…`, and `next_argv` the read-only `git cat-file blob <commit>:<path>` for the git case.
- **D-09** (DECIDE & STATE) **Links.** Reuse `rewriteMarkdownTargets` with one extension: a destination value that contains `#` replaces the link's own fragment (cleanup's destinations never contain `#`, so cleanup output is unchanged; the two existing link tests pin that). Retire's map: each removed REQ file path → `do-work/archive/retired.md#req-<n>`, the UR folder path (cleaned, no trailing slash) and its `input.md` → `do-work/archive/retired.md#ur-<n>`. Scope is the same `git ls-files -z -- '*.md' ':(exclude)do-work/**'` list `EnrichDocumentationLinks` uses; the label is never touched; a bare mention in prose is left alone (cleanup's repoint rule). Any other relative target or `src=` value into the UR holds the UR (`RETIRE-HELD-ASSET-LINK`, D-03); a link to a REQ or UR that is not being retired is not touched. Links inside `do-work/` are out of scope (the REQ says outside `do-work/`).
- **D-10** (DECIDE & STATE) **One transaction, all or nothing (REQ-778 seam 4).** `--commit` calls `gittransaction.ExecuteTransaction` with `Commit: true`, target paths = every file to delete + `do-work/archive/retired.md` + every doc to rewrite, never `ApplyPlan` (its groups apply independently, E5). Inside the mutate callback, in order: (1) recheck (D-11), (2) write `retired.md` (create or replace, recorded), (3) delete each file after `RecordTouched`, (4) rewrite each doc, (5) read the new `retired.md` back and require that `ParseRetiredRecords` of it lists exactly the old ids plus the retired ids, and that `Lookup` of each retired id returns its planned path and the batch commit. Any error rolls the whole transaction back: no line without its deletion, no deletion without its line, nothing committed. After a successful commit, remove the directories the deletions left empty. A non-empty index is refused by the transaction before any change. Commit message: `do-work: retire <N> archived user requests (UR-a, UR-b, ...)`. Test seam: a package-level `beforeRetireDelete func(path string) error` (nil in production) lets the rollback test fail one delete.
- **D-11** (ESCALATE) **No separate worktree; the recheck runs in place.** The REQ asks retire to work in its own worktree and recheck eligibility against the integration tip before it integrates (the Pass 5 pattern). Builder chose: run in the invoking checkout, and recheck inside the transaction, right before the first change, on a fresh `DiscoverRepository`, a fresh area-map read and fresh Git reads, refusing with `RETIRE-PLAN-CHANGED` unless `HEAD`, the eligible UR set, each UR's file inventory and each rewrite target equal the plan. Reasoning: plan and apply are one process a moment apart, the transaction already refuses a dirty index and dirty targets and commits exact paths, and a worktree adds create, merge and stranded-worktree failure modes for no new guarantee. Value: far less machinery, and the same guarantee the stale-run sweep uses (rerun the predicate on a fresh read before deleting). Risk: the commit lands on whatever branch the invoking checkout has; run it from the integration branch, which the action says. Reversible: `git revert` of the one commit.
- **D-12** (DECIDE & STATE) **No deleting argv in any `next_argv` (lesson family `destructive-next-argv`).** Hold and eligible findings are `info` with `next_argv` `do-work-cli --format json retire --dry-run`. Refusals use a read-only argv that is not the command itself, because `NormalizeResult` clears a self-referencing one (`do-work-cli --format json baseline-areas` for a missing area map; `git status --short` otherwise). The deleting call appears only in one `RETIRE-PLAN` summary finding's stop reason: "N user requests are eligible; `do-work-cli retire --commit` deletes these tracked files and commits; ask the user first." A test asserts that no finding's `next_argv` contains `--commit`.
- **D-13** (DECIDE & STATE) **Output.** The plan's `changes[]` lists each file to delete, the `retired.md` change and each doc to rewrite (state `planned` on the plan, `applied` after commit). One `RETIRE-ELIGIBLE` finding per eligible UR (`affected_ids` the UR then its REQs; evidence: newest `completed_at`, age in days, the areas), one `RETIRE-HELD-*` finding per (UR, reason). Outcome `success` when nothing is held and nothing refused, `findings` otherwise (exit 1, like cleanup).
- **D-14** (DECIDE & STATE) **Boundaries.** Retire reads `queue/`, `working/`, `user-requests/` and `archive/hold/` for membership and never writes them, never writes `do-work/CHECKPOINT.md`, has no caller in the work loop or cleanup, and never rewrites history. The commit test checks those four folders byte for byte before and after.
- **D-15** (DECIDE & STATE) **`skills/do-work/actions/retire.md`, house template, about 60-80 lines.** Blockquote: part of the do-work skill; it belongs in core because it removes the archive's own work items beside `actions/cleanup.md` and uses the core CLI. Sections: When to Use (remove old finished work items from the working tree; print a retired REQ) / Do NOT use (reorganize the archive → `actions/cleanup.md`; write or check the baseline → `../../do-work-knowledge/actions/baseline.md`; diagnostics → `actions/forensics.md`). Input: `--older-than <N>d` only, no targets. Steps: 1 run the installed launcher with `--repo-root <project-root> --format json retire --dry-run`; 2 report the eligible list and each held UR with its reason, pointing held-by-coverage URs at `do-work-knowledge baseline <area>` and an unmapped REQ at the request table; 3 before deleting, load `crew-members/clear-questions.md` and ask with the ask-user tool (an unattended run reports and stops); 4 on a yes, run `retire --commit` from the integration branch and report the commit and batch heading; 5 to read a retired file, `--format text show REQ-NNN`, and `git grep <text> <commit> -- do-work/archive` for a search by content. Output Format; Rules (never automatic; never `--commit` without the user's yes in this session; never hand-delete archive files). Consumer paths in prose use `<project-root>/docs/product-requirements/areas.md` (REQ-775 lesson). `SKILL.md`: the argument hint gains `retire [--older-than Nd]` after `cleanup`; one routing row `retire`, `retire old requests`, `show a retired REQ` → `./actions/retire.md`, placed after the cleanup row (REQ-780 adds the "delete old requests" words to it later). `help.md`: one menu line after cleanup. `staged-skills-contract.sh`: `skills/do-work/actions/retire.md` in `core_files` after `cleanup.md`.
- **D-16** (DECIDE & STATE) **New test names (the builder uses exactly these).** `internal/repositorymodel/area_map_test.go`: `TestParseAreaMapReadsBothTablesByTheParseContract`, `TestParseAreaMapRefusesMalformedMaps`, `TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned`. `internal/repositorymodel/retired_records_test.go`: `TestRetiredRecordLinesRoundTripThroughTheSharedParser`, `TestRetiredRecordsLookupReadsPathAndBatchCommit`. `internal/cleanup/retire_test.go`: `TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason` (the RED proof), `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`, `TestShowPrintsRetiredRequestByteForByteFromGit`, `TestRetireHoldsURForEveryUnsafeCondition` (one subtest per hold code not covered by the RED proof test), `TestRetireRefusesUnreadableInputsAndInvalidAreaMap`, `TestRetireCommitRollsBackWhenAnyDeleteFails`, `TestRetireCommitRefusesWhenPlanChangesBeforeMutation`, `TestRetireUsageRefusesBadFlags`. Cleanup unchanged: the existing `TestDocumentationLinkRewritePreservesAnchorAndBareMention`, `TestDocumentationRewritesComposeTwoMovesOnce`, `TestCleanupHandlerIsRegisteredAndJSONUsesSharedResult` and `TestURClosureUsesVacuousMembershipExcludesHoldAndReportsMissingCaptureIDs` stay green and run in both probes.
- **D-17** (ESCALATE) **Absolute URLs are neither rewritten nor held.** A link such as `https://github.com/<owner>/<repo>/blob/main/do-work/archive/UR-200/REQ-772-….md#lessons-learned` keeps pointing at the branch path, which returns 404 after retirement. Builder chose: leave them (the rewriter only resolves relative targets, E4), and `retire.md` says so in one sentence. Value: no URL grammar and no host knowledge in the command. Risk: in this maintainer repo the lesson satellites link archived REQs by such URLs, so retiring a UR here breaks those links until someone pins them to the batch commit (`/blob/<sha>/…`), which is a mechanical follow-up if wanted. A consumer repo's own archive is rarely linked by absolute URL.
- **D-18** (DECIDE & STATE) **Any discovery warning refuses the whole command** (`RETIRE-INPUT-UNREADABLE`, D-03). Reason: the coordinator's fail-closed rule; a REQ that cannot be read cannot be ruled out as a member of any UR. The finding lists each warning so the owner can fix them (`do-work-cli doctor` shows the same set). Cost: a repo with a standing warning cannot retire until it is fixed.
- **D-19** (DECIDE & STATE, coordinator) **D-11 and D-17 accepted.** Both are reversible and inert in this repository, which has no area map, so retire refuses here. D-17's 404 risk for absolute-URL lesson links is reported to the user at run end, not fixed in this REQ.

(from the builder hand-back)
- **D-20** (DECIDE & STATE) Area-map cells follow `baseline.md` byte for byte: trim, then strip one pair of backticks, and the value inside is not trimmed again. My first RED case put spaces inside the backticks; I moved them outside. Also: a separator row is any row whose cells are only dashes and colons, and a second area table or second request table is refused (fail closed; not in D-02's list).
- **D-21** (DECIDE & STATE) The title sanitizer turns every em dash into `-`, a superset of D-07's ` — ` → ` - `. Reason: a title that ends in `—` would otherwise merge with the next separator and shift the path field.
- **D-22** (DECIDE & STATE) Extra fail-closed holds under existing codes: `input.md` that cannot be parsed, or whose `id` differs from the folder name, is `RETIRE-HELD-UR-RECORD`; a loose member that Git does not track is `RETIRE-HELD-UNCOMMITTED`. The reference scan skips tracked symlinks and tracked files missing from the checkout.
- **D-23** (ESCALATE) Reference-style Markdown links (`[label]: path`) and angle-bracket targets are neither rewritten nor held, exactly as cleanup's rewriter treats them today. Value: no new link grammar in this REQ. Risk: such a link to a retired REQ becomes a broken relative link. Follow-up if wanted: treat a reference definition into the UR as an `RETIRE-HELD-ASSET-LINK` hold.
- **D-24** (DECIDE & STATE) `show` matches ids by number with the same whole-token rule as `HasID` (`show REQ-1` finds `REQ-001`), instead of the exact `RequestsByID` key; a file whose filename id and frontmatter id differ matches on either, and two matches refuse as `SHOW-AMBIGUOUS`.
- **D-25** (DECIDE & STATE) Outcomes: `RETIRE-USAGE` and `RETIRE-DISCOVERY-FAILED` are `failure` (exit 2); area-map, unreadable-input and reference-scan refusals are `refused` (exit 1); `RETIRE-PLAN-CHANGED` is `refused`; any other transaction failure keeps the transaction's outcome (`rolled_back` exit 3, `committed_state_risk` exit 4) as `RETIRE-TRANSACTION-FAILED`. A successful commit adds `RETIRE-COMMITTED` with `next_argv` `git show --stat <sha>`.
- **D-26** (DECIDE & STATE) A doc that needs a link rewrite but is already dirty is not a planner hold: the transaction refuses the dirty target before any change. Value: one dirt rule, owned by the transaction. Risk: a dry run can list a UR as eligible that `--commit` then refuses with `RETIRE-TRANSACTION-FAILED`.
- **D-27** (DECIDE & STATE) `--older-than` takes its value as the next argument only (`--older-than 30d`), not `--older-than=30d`; giving it twice is `RETIRE-USAGE`.
- **D-28** (DECIDE & STATE) I ran `staged-skills-contract.sh` alone with `DO_WORK_MAINTAINER_TIER=heavy`, because the brief lists it as a builder check and the script refuses without the variable. I did not run `maintainer-verify.sh`.

Integrator decisions:
- **D-29** (DECIDE & STATE, coordinator) D-23 (reference-style links are neither rewritten nor held) is accepted as report only, the same as cleanup today.
- **D-30** (DECIDE & STATE) The builder-work timing span is not recorded. The builder handed back at 2026-12-04T01:16:06Z, and `record-timing-event` ends a span when it is called, so a call at integration time (01:39Z) would add 23 minutes of waiting to the builder's work.
- **D-31** (DECIDE & STATE) I ran `retire --dry-run` once in this repository to confirm the fail-closed answer: it refused with `RETIRE-AREA-MAP-MISSING` (exit 1), and HEAD and the working tree were unchanged. `retire --commit` was never run outside test fixtures.
- **D-32** (DECIDE & STATE, review finding M1 accepted) UR membership now matches ids by number (`retireSameID`) at `retire_plan.go:349` and `:362`, like `HasID` and every other id check in retire. Reason: after a retirement, `HasID` reads `UR-1` as `UR-001`, so a live REQ naming `UR-1` must hold `UR-001/`, and before the fix it did not. Pinned by the subtest "queued member names the UR without padding", which listed UR-001 as eligible before the fix. Commit `58cddecf` on the builder branch, re-merged as `e1205c24`; cumulative range `543dfab7..e1205c24`.
- **D-33** (DECIDE & STATE) Not recorded as timing events: the Gemini review (01:40:20Z to 01:49:27Z), the first heavy drain at `1c9c7380` (01:46:31Z to 01:51:57Z), the re-gate (01:52:00Z to 01:54:33Z, 153 s) and the heavy re-drain at `e1205c24` (01:55:03Z to 01:59:44Z, 281 s), because each ended inside a background command and not in a call that could record it. Recorded: the hand-back merge and the first gate (the gate call came about one minute after the gate ended). The superseded heavy drain at `1c9c7380` is not the heavy evidence; the drain at `e1205c24` is.
<!-- D-XX counter: last used D-33. Next decision: D-34. -->

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `a53ad1c0` (main HEAD; REQ-778 released as 0.335.10 at `6bd945fb`; REQ-774's integrator may have merged its one prose file beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-776-preflight-probe.sh`: existing cleanup and repository-model tests, about 3s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (158s) at `6f65b3d7` (REQ-778's final merge, run by its integrator from `.git/work-run-2026-12-03-222020/drain-head`, stage reuse off). HEAD moved after that gate by REQ-778's finalization, run records and possibly REQ-774's prose merge, which its integrator gates itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map.go` (added)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/area_map_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (added)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_apply.go` (added)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_commands.go` (added)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` (modified)
- `skills/do-work/actions/retire.md` (added)
- `skills/do-work/SKILL.md` (modified)
- `skills/do-work/actions/help.md` (modified)
- `_dev/tests/staged-skills-contract.sh` (modified)

**What was done:** `do-work-cli retire [--older-than Nd] [--dry-run | --commit]` plans by default and deletes only with `--commit` (`retire_commands.go:29`). The planner (`retire_plan.go`) reads the snapshot, the area map through the new `ParseAreaMap` (`area_map.go`, the first Go reader of `areas.md`) and `retired.md` through REQ-777's parser, and gives each held UR one finding per reason (16 `RETIRE-HELD-*` codes). `--commit` runs one `gittransaction.ExecuteTransaction` (`retire_apply.go:52`): it rebuilds the plan on a fresh read and refuses `RETIRE-PLAN-CHANGED` on any difference, writes `retired.md`, deletes each file, rewrites relative links outside `do-work/`, reads the list back through `ParseRetiredRecords` and `Lookup`, and commits once; any error rolls everything back. `retired_records.go` gains the three `Format*` writers and a `Lookup` of path and batch commit. `show REQ-N|UR-N` (`retire_commands.go:137`) prints a record from disk, or from Git at the batch commit its retired line names. `cleanup_git.go`'s link rewriter lets a destination's `#fragment` replace the link's own (cleanup's destinations have none). The new `actions/retire.md` is routed from `SKILL.md` (argument hint line 4, routing row line 45), listed in `help.md` line 25 and in the staged-skills core file list.

Builder: Claude Opus 5.5 (high), T3 delegate. Commits `0a0c31ba` (RED) and `a1331559` (GREEN), merged as `1c9c7380` (pre `543dfab7`) with no conflict and no integration seam. Integrator fix `58cddecf` (review finding M1, D-32: UR membership matches ids by number) re-merged as `e1205c24`; cumulative range `543dfab7..e1205c24`.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Gate records:** `advance --diff-range 543dfab7..1c9c7380` → `qualify` and `scope-drift` satisfied, no findings (no debug artifacts). `git diff --stat 543dfab7..1c9c7380`: the 14 Scope files, 2345 insertions, 6 deletions. No `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged files):**
- Eligibility: `evaluateRetireCandidate` (`retire_plan.go:315-428`) collects members by `user_request` across the whole snapshot plus every REQ in the folder, so loose archive-root REQs naming the UR are members (`:369-372`). It holds a member outside `archive/` or under `archive/hold/`, a member that is not `schemanormalization.IsTerminalResolved` (`:376`), a UR whose newest `completed_at` is not older than the cutoff (`:424`), a UR under `archive/hold/` (`:102`), and an unmapped or not-covered member (`:390-402`). A REQ with no `prime_files` is unmapped unless the request table assigns it (`AreasForRequest`).
- Per eligible UR: `planChanges` (`retire_plan.go:609`) builds the lookup lines with the shared writers and the link rewrites; `commitRetirePlan` (`retire_apply.go:42`) writes `retired.md`, deletes each file, rewrites each doc and commits once with exact target paths. The batch heading names the plan-time HEAD.
- Recheck before mutation (D-11): the transaction's mutate callback rebuilds the plan on a fresh read and refuses `RETIRE-PLAN-CHANGED` on any difference in HEAD, eligible set, inventory, lookup text or rewrites (`retire_apply.go:56-63`, `differenceFrom` `:134`).
- Asset and code holds: `scanRetireReferences` (`retire_plan.go:487`) with `RETIRE-HELD-ASSET-LINK` (`:602`) and `RETIRE-HELD-CODE-REFERENCE` (`:545`).
- Bare `retire` and `--dry-run` only plan (`retire_commands.go:44-47`); only `RETIRE-PLAN`'s stop reason names `--commit`; every `next_argv` is `retire --dry-run`, `git status --short`, `do-work-cli help` or a read-only `git show`/`git cat-file`.
- `show` (`retire_commands.go:137-208`) prints from disk, else `git cat-file blob <commit>:<path>` from the lookup line, as exact bytes.
- `actions/retire.md` (53 lines) routed at `SKILL.md:4` and `:45`, listed at `help.md:25` and in `staged-skills-contract.sh` `core_files`.
- Boundaries: no caller in the work loop or cleanup (`Handlers()` registration only); the commit test checks `queue/`, `working/`, `user-requests/` and `archive/hold/` byte for byte.
- In this repository (no area map) `retire --dry-run` refuses with `RETIRE-AREA-MAP-MISSING` (D-31).

**Scope:** declared write set = touched set (14 files, 7 new). The REQ's "new retire package" is satisfied by separate files in package `cleanup` (D-01). The re-merge range `543dfab7..e1205c24` adds 4 insertions and 2 changed lines in `retire_plan.go` and `retire_test.go`, both already in Scope (D-32).

## Testing

**Tests run:**
- Repository gate at the merge `1c9c73805f7c998606468579941daa8c9d9deef7`: `bash _dev/tests/maintainer-verify.sh` through `helpers/gate.sh` in the shared detached checkout (stage reuse off), exit 0, 163 s, 1-minute load 4.84 at start, first run.
- Green record and probe: `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-776-probe.sh` → `green-gate`, `scope-drift` and `run-blocked-check` satisfied, `BLOCKED-PROBE-SUCCEEDED`. The probe requires the 13 new tests and 6 kept tests to pass with no skips, both retired fixture blocks to match the board's copies byte for byte, the routing, help and staged-skills lines, and clean `gofmt`.
- Fail-closed check in this repository: `retire --dry-run` → `RETIRE-AREA-MAP-MISSING`, refused, nothing changed (D-31).
- Re-gate after the integrator fix (D-32) at the re-merge `e1205c24e5057b47e48e4fdc613446d9a70a152b`: same command, exit 0, 153 s, load 4.82 at start, first run. Green record written with `record-green-gate --gate-exit-status 0 -- bash _dev/tests/maintainer-verify.sh` (the REQ was past the test-gate phase). On the builder branch the new subtest "queued member names the UR without padding" failed before the fix (`UR-001 holds = [], want only RETIRE-HELD-MEMBER-NOT-ARCHIVED`; UR-001 listed as eligible) and passed after; `go test -count=1 ./internal/cleanup/ ./internal/repositorymodel/` exit 0.

**Result:** pass.

**Red-green validation (tdd: true; from the builder hand-back, RED `0a0c31ba`, GREEN `a1331559`):** every RED failure was an assertion (the RED commit carried empty stubs so the tests compiled).
- `TestRetireDryRunListsOnlyOldCoveredURAndNamesEachHoldReason` (the REQ's RED proof): before, `eligible findings = []`, `UNKNOWN-COMMAND`; after, only the old covered UR is eligible and the other three carry `RETIRE-HELD-NOT-COVERED`, `RETIRE-HELD-TOO-RECENT` and `RETIRE-HELD-IN-HOLD-FOLDER`.
- `TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks`: before, `commits made = 0, want 1`; after, pass (folder and loose member gone, lookup lines, link repointed, the four protected folders byte-identical).
- `TestShowPrintsRetiredRequestByteForByteFromGit`: before, `retire --commit did not commit`; after, pass.
- `TestRetireHoldsURForEveryUnsafeCondition`: before, `no RETIRE-HELD-UR-RECORD finding`; after, 17 subtests pass, each asserting its code is UR-001's only hold.
- `TestParseAreaMapReadsBothTablesByTheParseContract`, `TestParseAreaMapRefusesMalformedMaps`, `TestAreaMapMapsRequestOnlyWhenEveryPrimeMatchesOrAssigned`, `TestRetiredRecordLinesRoundTripThroughTheSharedParser`, `TestRetiredRecordsLookupReadsPathAndBatchCommit`: each failed on its stub before, passes after.
- `TestRetireRefusesUnreadableInputsAndInvalidAreaMap`, `TestRetireCommitRollsBackWhenAnyDeleteFails`, `TestRetireCommitRefusesWhenPlanChangesBeforeMutation`, `TestRetireUsageRefusesBadFlags`: pass at GREEN.

**New or updated tests:** the 13 tests above (`area_map_test.go`, `retire_test.go` new; two tests added to `retired_records_test.go`, both marked fixture blocks unchanged).

**Heavy verification plan:** range `543dfab7df8d9c9e8479c1a7d9b57e6ae32bda08..1c9c73805f7c998606468579941daa8c9d9deef7`, six lanes, no uncovered paths, not uncertain. `_dev/tests/staged-skills-contract.sh` matched subtree `_dev/tests` for every lane; the CLI paths matched `skills/do-work/tools/do-work-cli` (`do-work-cli-integrations`, `updater`, `installer`); the skill paths matched `skills` (`staged-skills`). Lanes: `queue-kanban-javascript`, `queue-kanban-browser`, `do-work-cli-integrations`, `staged-skills`, `updater`, `installer`, each `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`.

## Review

**Overall: 96%** | 2026-12-04T01:50:55Z | Reviewer: Gemini 4 Neon (high), T3 delegate, orchestrated mode. Full report: `do-work/runs/work-2026-12-03-222020/REQ-776-review.md`.

**Approve.** Range `543dfab7..1c9c7380`. Requirements 100%, Code Quality 92%, Test Adequacy 92%, Scope 100%, Risk None, Acceptance Pass. No critical or important findings.

**Named checks:** (a) entry-path sweep: pass, the only deleting path is `handleRetire` → `commitRetirePlan`, the fresh-read recheck runs first inside the transaction, no `next_argv` holds `--commit`, and the bare command only plans. (b) REQ-778 seams: pass (cancelled live dependency, loose archive-root members, failed-original follow-up, one all-or-nothing transaction). (c) round trip: pass, `verifyRetiredList` parses the written list back inside the transaction and the board twin uses the same id pattern with byte-identical fixture blocks. (d) all 16 hold codes: pass, each has a test that asserts it is the fixture's only hold. (e) `ParseAreaMap` matches `baseline.md`: pass. (f) anti-bloat: 0 undeclared files, 0 unrequested options, 0 decorative tests; 3 extra exported names, each used (`AreaMapRelativePath`, `IDKeys`, the `afterRetirePlan` seam).

**Findings, verified against the code:**
- M1 FIXED (D-32): `retire_plan.go:349` and `:362` compared `user_request` with `==`, while `HasID` and the other retire checks match by number. A queued REQ with `user_request: UR-1` did not hold `UR-001/`; I confirmed this with a new subtest that listed UR-001 as eligible before the fix. Fix `58cddecf` on the builder branch, re-merged as `e1205c24`.
- M2 report only: the second-run append path (`retired.md` already exists) and rollback over an existing list have no commit test. The code path is the same transaction with `ReplaceExisting`, and `verifyRetiredList` checks old ids plus new ids on every run.
- M3 report only: a staged `git mv` of a non-REQ asset out of a UR folder is not shown in the dry run. `--commit` still refuses, because the transaction refuses a non-empty index.
- N1 report only: `retire_plan.go:498-500` adds a loose member's full path after its basename, and the basename already matches. Harmless.

**Restatement sweep:** not run (not the wave's last integration).

*Reviewed by review-work action (delegate); findings verified by the integrator*

## Heavy Verification Plan

Base `543dfab7df8d9c9e8479c1a7d9b57e6ae32bda08`, target `e1205c24e5057b47e48e4fdc613446d9a70a152b` (cumulative range after the D-32 re-merge). 14 changed paths, none uncovered, not uncertain, not forced. Six lanes, each `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>`:
- `queue-kanban-javascript`: `_dev/tests/staged-skills-contract.sh` matched subtree `_dev/tests`.
- `queue-kanban-browser`: `_dev/tests/staged-skills-contract.sh` matched subtree `_dev/tests`.
- `do-work-cli-integrations`: `_dev/tests` plus the ten CLI paths matched subtree `skills/do-work/tools/do-work-cli`.
- `staged-skills`: `_dev/tests` plus every skill path matched subtree `skills` (the brief requires this lane: the builder edited `staged-skills-contract.sh`).
- `updater`: `_dev/tests` plus the CLI paths.
- `installer`: `_dev/tests` plus the CLI paths.

## Heavy Verification Result

Target `e1205c24e5057b47e48e4fdc613446d9a70a152b`, execution revision `e1205c24e5057b47e48e4fdc613446d9a70a152b`, run through `helpers/heavy.sh` in the shared detached checkout with `QUEUE_KANBAN_BROWSER` set, 1-minute load 4.91 at start, 281 s total, no findings, no `HEAVY-RUN-LANE-SKIPPED`:
- `queue-kanban-javascript`: executed, exit 0, 6 s.
- `queue-kanban-browser`: executed, exit 0, 73 s.
- `do-work-cli-integrations`: executed, exit 0, 69 s.
- `staged-skills`: executed, exit 0, 31 s.
- `updater`: executed, exit 0, 68 s.
- `installer`: executed, exit 0, 29 s.

An earlier drain of the same six lanes at the first merge `1c9c7380` also passed (326 s); it is superseded by this one.

## Lessons Learned

**What worked:**
- A one-reason-per-subtest hold table that asserts the expected code is the fixture's **only** hold. Each of the 16 hold codes then proves itself, and a new case (D-32) dropped in as one row.
- Re-running the planner inside the transaction and comparing the two plans gave the "own worktree recheck" guarantee without a worktree (D-11).
- Reading the written `retired.md` back through the shared parser inside the transaction turns any writer drift into a rollback, not a bad commit.

**What didn't:**
- One id rule had two forms in the same file: membership used `==`, every other check matched by number. The reviewer found it by comparing the call sites; the hold table had no row with an unpadded id (D-32).

**Worth knowing:**
- In a command that deletes, every id comparison has to use the same matcher the readers use (`HasID`), or a record that readers treat as the same id escapes the safety check.
- This repository has no `docs/product-requirements/areas.md`, so `retire` refuses here until a baseline exists (D-31). D-17: lesson satellites link archived REQs by absolute GitHub URLs, which retiring a UR here would break.

## Orientation

`retire` and `show` live in `internal/cleanup` (`retire_plan.go`, `retire_apply.go`, `retire_commands.go`); the area-map parser and the retired-record writers and lookup live in `internal/repositorymodel`. [MAP CHANGED]: the CLI now has its first command that deletes tracked work items, and the first Go reader of `areas.md`.

## Timing

Observed 2026-12-04T01:39:20Z to 2026-12-04T01:42:47Z: 3m 27s total, 2m 55s attributed across 2 events, 32s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 2m 48s | 1 |
| handback-merge | 7s | 1 |

Slowest stage: verification-gate / repository gate, 2m 48s, outcome success.
