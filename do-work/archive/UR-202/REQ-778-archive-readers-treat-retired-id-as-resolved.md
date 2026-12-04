---
id: REQ-778
title: '[impact-rule-change] Archive readers treat a retired id as resolved'
status: completed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-777, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
depends_on: [REQ-777]
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
route: B
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go, skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go, skills/do-work/tools/do-work-cli/internal/dependencygraph/retired_dependency_test.go, skills/do-work/tools/do-work-cli/internal/nextselection/retired_selection_test.go, skills/do-work/tools/do-work-cli/internal/requeststate/retired_claim_test.go, skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go, skills/do-work/tools/do-work-cli/internal/cleanup/retired_cleanup_test.go, skills/do-work/tools/do-work-cli/internal/doctor/retired_doctor_test.go, skills/do-work-board/tools/queue-kanban/retired_records.go, skills/do-work-board/tools/queue-kanban/retired_records_test.go, skills/do-work-board/tools/queue-kanban/model.go, skills/do-work-board/tools/queue-kanban/verify.go, skills/do-work-board/tools/queue-kanban/generate.go, skills/do-work-board/tools/queue-kanban/web/board.js, skills/do-work-board/tools/queue-kanban/web/board-core.js, skills/do-work-board/tools/queue-kanban/web/board-detail.js, skills/do-work-board/tools/queue-kanban/web/board-clipboard.js, skills/do-work-board/tools/queue-kanban/web/template.html, skills/do-work-board/tools/queue-kanban/retired_readers_test.go, skills/do-work/actions/cleanup.md, skills/do-work/actions/work-reference.md]
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-03T23:42:20Z
  basis:
    - Route B
    - 21-file write set
    - 3 subsystems involved
    - 6 acceptance criteria
claimed_at: 2026-12-03T23:37:28Z
dispatch_at: 2026-12-03T23:50:10Z
builder_handback_at: 2026-12-04T00:01:45Z
integration_at: 2026-12-04T00:18:18Z
review_at: 2026-12-04T00:36:59Z
heavy_verified_at: 2026-12-04T00:42:24Z
heavy_verified_revision: 6f65b3d737709ea9504198e82c3449fa0c2c9eb9
kb_status: pending
commit: 6f65b3d737709ea9504198e82c3449fa0c2c9eb9
completed_at: 2026-12-04T00:42:54Z
release_at: 2026-12-04T00:42:54Z
---
# Archive Readers Treat a Retired Id as Resolved

## What

Every reader of the archive treats an id listed in `do-work/archive/retired.md` as terminally resolved, never as missing. That covers `depends_on`, `related` and `addendum_to` references, next-selection, the board, cleanup Pass 1 and the doctor.

## Why

`skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:128-131` marks a `depends_on` that names an absent id as a missing target, so the dependent REQ is never ready. `skills/do-work/actions/cleanup.md:72` warns when a UR's `requests:` array names an id found nowhere. Once REQ-776 (retire command) removes archived files, every REQ that depends on a retired id would be stuck, and cleanup and the doctor would warn about ids that were removed on purpose.

## Detailed Requirements

- A `depends_on`, `related` or `addendum_to` that names a retired id counts as terminally resolved (dependency satisfied).
- Next-selection selects a pending REQ whose only dependency is a retired id.
- Cleanup Pass 1's "listed in `requests:` array but found nowhere" warning (`skills/do-work/actions/cleanup.md:72`) stays silent for a retired id.
- The doctor stays silent for a retired id.
- The board renders with retired ids absent and shows no warning for a reference to one. Its Durations, Calendar and Timeline views cover the retention window only; state that limit in the board help text.
- Use REQ-777's shared `retired.md` parser.

## Constraints

- Ships before REQ-776, so no retired id is ever read as missing.
- The terminal-resolved status set itself is unchanged; a retired id is a separate source of "resolved", not a new status.

## Dependencies

- REQ-777 (id allocators): defines the `retired.md` grammar and parser.
- REQ-776 (retire command) depends on this REQ.

## Builder Guidance

Find every reader by the condition "code that resolves a REQ or UR id to a file or status", not by the list above; the list is illustrative. A reader that resolves ids but is missed is the failure this REQ exists to prevent.

## Red-Green Proof

**RED prompt/case:** A fixture with `retired.md` listing REQ-010, and a pending REQ-020 with `depends_on: [REQ-010]` and no REQ-010 file. Run next-selection, the board, cleanup `--dry-run` and the doctor.
**Why RED now:** The dependency graph reports "REQ-020 depends on missing target REQ-010", and REQ-020 is not ready.
**GREEN when:** REQ-020 is selectable, the board shows no warning for it, and cleanup and the doctor report nothing about REQ-010. Proven by Go tests in `internal/dependencygraph` and the board (names chosen by the builder).
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 4, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C4, every reader of the archive** (board, next-selection, cleanup Pass 1, doctor): treat a retired id as terminally resolved, never as missing."
- **Original severity:** none given.
- **Evidence:** `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:128-131`; `skills/do-work/actions/cleanup.md:72`.
- **Surface-cost:** N/A (direct fix of the gap REQ-776 opens).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when an id is listed in `retired.md`, every reader resolves it as terminal and raises no missing-id warning.

---

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is fixed by the REQ (a retired id resolves, never reads as missing), but the set of readers had to be found by condition across the CLI and the board, which is exploration work. Each change is a small, local branch in an existing reader; no new component or architecture.

**Planning:** Not required

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "condition-based classifiers, dependency readers".
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9045 tokens, `slugged: partial` — matches "board model and timeline".
- `_dev/primes/lessons-kanban-board.md` — 7493 tokens, `slugged: partial` — matches "queue-kanban views and timeline behavior".

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Use REQ-777's parsers and resolve at the missing-record branch of each reader. Pin both Go modules and the board client to the same token inputs. (builder hand-back)
- [x] **[APPLY]:** Commit the assertions before the implementation. Add the retired lookup at the graph, cleanup, board and verify reader boundaries, and carry the reader result to the board client. (builder hand-back)
- [x] **[UNIFY]:** Reviewed all 26 paths in `git diff --stat main...HEAD`. The four scope additions cover the live cache and the existing extracted JavaScript probes. `git diff --check main...HEAD` passed and the worktree is clean. (builder hand-back)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C4 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

Pointers are at main HEAD `c00156cc` (REQ-777 released as 0.335.7, REQ-781's merge on top).

**How the reader set was found (a condition, not a list).** I searched both modules for code that turns a REQ or UR id into "a record exists / is resolved / is missing": every caller of `dependencygraph.BuildGraph`, every read of `RequestsByID[...]`, `MissingTargets`, `UnmetDependencies`, the board's `RequestsById[...]` and `UserRequestsById[...]`, `requestIDExists`, the ticket-mention resolver, and every finding text that says "missing", "not found", "nowhere" or "not in the do-work tree". Each hit is below with its verdict. The REQ-777 lesson ("grep every code path, not the functions the REQ names") is why the list includes readers the REQ did not name.

**Readers that call a retired id missing today (change):**

| # | Reader | Pointer | Today with `depends_on: [REQ-010]`, REQ-010 retired | Entry paths it serves |
| --- | --- | --- | --- | --- |
| R1 | CLI dependency graph | `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go:130-133` (missing target), `:264` (depth) | `MissingTargets` + `UnmetDependencies` + warning "depends on missing target"; depth -1 | next-selection `DEPENDENCY-MISSING` (`internal/nextselection/next_selection.go:296-297`), claim `CLAIM-DEPENDENCY-FAILED` (`internal/requeststate/state_plan.go:131-137`), queue-mode advance (`internal/lifecycleadvance/queue_commands.go:64`, `:606`, `:694`), finalization and recover state plans (`internal/finalization/finalization_prepare.go:116`, `finalization_apply.go:280`, `internal/lifecycleadvance/recovery_commands.go:134`), repair validation (`internal/repairvalidation/already_green.go:255`); `queueDependencyDepth` (`next_selection.go:509-530`) reads `UnmetDependencies` so it follows R1 |
| R2 | CLI cleanup Pass 1 capture-array check | `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go:91-96`, `requestIDExists` at `:199` | `CLEANUP-CAPTURE-ID-MISSING` "found nowhere" | `do-work cleanup` (`cleanup_commands.go`) |
| R3 | CLI cleanup Pass 2 UR lookup | `cleanup_plan.go:119-126` | a loose archived REQ whose UR is retired gets `CLEANUP-UR-NOT-FOUND` | `do-work cleanup` |
| R4 | Board dependency annotation | `skills/do-work-board/tools/queue-kanban/model.go:1866-1896` (`annotateDependencyState`), called at `model.go:553` | unmet + warning "which is not in the do-work tree — treated as unmet"; card in Pending → Waiting | board page, `open-work` JSON (`open_work.go:189-226`) → CLI `run-status` (`internal/runstatus/run_status.go:254-262`), timeline chain (`timeline.go:463-525`) |
| R5 | Board verify: checkpoint ghost | `verify.go:731-750` | `checkpoint-names-missing-req` finding | `queue-kanban verify`, board findings banner |
| R6 | Board verify: worktree leftover | `verify.go:1075-1083` (`classifyRequestPipelineState`), used at `verify.go:1216-1221` | a merged `worktree-agent-REQ-010-*` leftover is "state unknown" with a finding, though its REQ finished | `queue-kanban verify` |
| R7 | Board verify: calibration log row | `verify.go:1696-1700` | "no such REQ exists in queue/, working/, or archive/" | `queue-kanban verify` |
| R8 | Board client: status and mentions | `web/board-core.js:303-306` (`describeRequestStatus` → "not in tree"), `web/board-detail.js:63-67` and `:180-184` (red `ticket-missing` "Not found in this queue"), `web/board-clipboard.js:217-220` ("not found in this queue") | a retired id on a card chip, in the drawer's Depends-on list, in a body, or in a `related` / `addendum_to` value reads as missing | board page drawer, cards, Copy |
| R9 | Board help text | `web/template.html:319-324` (Calendar), `:330-335` (Durations), `:388-392` (Timeline) | no statement that retired requests are outside these views | board page |

**Readers checked and left unchanged (with the reason):**

- CLI doctor (`internal/doctor/doctor_scan.go`): it never builds the dependency graph and has no missing-id finding. `FAILED-WITHOUT-FOLLOW-UP` (`:295-302`) reads `addendum_to` in reverse (does any record name this failed REQ?), and `retired.md` carries ids only, so a retired follow-up cannot be seen; that is a REQ-776 seam (D-08). A readable `retired.md` adds no snapshot warning (`internal/repositorymodel/repository_model.go:199-212`). The doctor gets a lock-in test only.
- CLI cleanup worktree pass `worktreeRequestState` (`internal/cleanup/cleanup_git.go:361-401`, used at `:263-273`): "absent" already allows removal, so a retired REQ's merged worktree is removed like an archived one. No change; REQ-773 owns the neighbouring files.
- Explicit-target commands: `next REQ-N` (`internal/nextselection/next_targets.go:53-56`, `TARGET-NOT-FOUND` "did not resolve to a queued request", the same answer an archived REQ gets), per-REQ `advance` (`internal/lifecycleadvance/advance_commands.go:51`), `claim` target lookup (`internal/requeststate/state_targets.go:18`), `worktree new` (`internal/cleanup/worktree_lifecycle.go:154`), run-status row lookup (`internal/runstatus/run_status.go:464`), the board testing API (`testing_api.go:201`). Each needs a file to act on; a retired id has none, so "not found" is the true answer (D-09).
- `related` and `addendum_to`: no CLI reader resolves them to a record (`internal/publication/capture_files.go:271-280` checks the format only; `internal/finalization/finalization_discovery.go:497-525` checks that a follow-up file names its parent, not that the parent exists). The board reads them through the mention resolver (`citations.go:462-468`), so R8 covers them.
- Board UR synthesis (`model.go:1012-1030`): a REQ naming an absent UR gets a synthesized UR node, no warning. Board `appendArchivedUserRequestLiveMemberFindings` (`verify.go:906-930`) skips absent members. Board `buildDependencyGraph` (`model.go:1815-1835`) marks an edge `Resolved` only for display counts; nothing renders it.
- `baseline-areas` (`internal/knowledgecommands/baseline_areas.go`) reads only request files that exist.
- Gate-repair folding (`next_targets.go:128-151`, `queue_commands.go:484-505`) looks only at queued repairs.

**Parser and snapshot already shipped (REQ-777):** `internal/repositorymodel/retired_records.go` (`RetiredRecords`, `ParseRetiredRecords`, `HasRequest`, `HasUserRequest`, `Highest*`), snapshot fields `Retired` and `RetiredReadError` (`repository_model.go:125-126`, set at `:184-212`; D-11 of REQ-777 also sets the error when `do-work/` or `archive/` cannot be listed). Board twin `retired_records.go` plus `readRetiredRecords(repoRoot)` at `allocate.go:106-145` (absent → empty, symlink / not regular / read error → error). Both grammar tests share the `retired-grammar-fixture` block.

**Tests to model on:** `internal/dependencygraph/dependency_graph_test.go` (snapshot fixtures), `internal/cleanup/cleanup_plan_test.go:97` (`TestURClosureUsesVacuousMembershipExcludesHoldAndReportsMissingCaptureIDs`), `internal/requeststate/state_plan_test.go:65`, `internal/nextselection/next_selection_test.go:396`, `internal/doctor/doctor_scan_test.go:60`; board `dependency_test.go` (`TestDanglingDependencyWarnsAndBlocks`), `verify_test.go:281` and `:1889`, `javascript_behavior_c_test.go:14` (drawer mentions), `javascript_behavior_a_test.go` (clipboard). Board JavaScript behavior tests skip unless `QUEUE_KANBAN_JAVASCRIPT_PROBES=on` (`generate_test.go:26`, `:273`), and node is at `/opt/homebrew/bin/node` on this machine.

**Lessons read** (all three satellites were dropped for budget; I read these families by fixed-string grep): `[family: guard-on-one-entry-path]` and `[family: closed-enumeration-for-a-condition]` in `lessons-do-work-cli.md` (call one helper from every reader; key the rule on the condition), `[family: paired-predicate-drift]` in both satellites (two readers of one rule drift; pin them with one shared fixture), `[family: unknown-reads-as-clean]` in `lessons-do-kanban.md` (an unreadable input must not read as clean, which is D-03 here), `[family: silent-skip-reads-as-red]` (a lookup walk reports, never refuses).

*Generated by the pre-dispatch agent (exploration done directly; no subagent per the run guide)*

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modify) — whole-id-token check on the records and a fail-closed retired check on the snapshot (D-02, D-03)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modify) — shared retired-id fixture block and the unreadable-file case
- `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go` (modify) — a retired dependency is met, not missing, and adds no depth (R1)
- `skills/do-work/tools/do-work-cli/internal/dependencygraph/retired_dependency_test.go` (new) — graph tests
- `skills/do-work/tools/do-work-cli/internal/nextselection/retired_selection_test.go` (new) — next-selection entry path
- `skills/do-work/tools/do-work-cli/internal/requeststate/retired_claim_test.go` (new) — claim entry path
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (modify) — Pass 1 capture-array check and Pass 2 UR lookup skip retired ids (R2, R3)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retired_cleanup_test.go` (new) — cleanup tests
- `skills/do-work/tools/do-work-cli/internal/doctor/retired_doctor_test.go` (new) — doctor lock-in test
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (modify) — the board twin of the whole-id-token check
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modify) — the same shared retired-id fixture block
- `skills/do-work-board/tools/queue-kanban/model.go` (modify) — the board reads the retired list once, warns when it cannot, and the dependency annotation treats a retired id as met (R4)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modify) — checkpoint ghost, worktree leftover and calibration row treat a retired id as settled (R5, R6, R7)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modify) — the board data carries the retired REQ and UR numbers
- `skills/do-work-board/tools/queue-kanban/web/board.js` (modify) — read the retired numbers from the board data
- `skills/do-work-board/tools/queue-kanban/web/board-core.js` (modify) — the client retired-id check and the "retired" status text (R8)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modify) — a retired mention renders without the missing warning (R8)
- `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` (modify) — the Copy appendix says retired, not not-found (R8)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modify) — the retention note in the Calendar, Durations and Timeline intros (R9)
- `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (new) — board model, verify, generated data, template and client tests
- `skills/do-work/actions/cleanup.md` (modify) — Pass 1 step 5 skips an id listed in the retired file
- `skills/do-work/actions/work-reference.md` (modify) — one sentence under the dependency-source-ready set
- `skills/do-work-board/tools/queue-kanban/serve.go` (modify, added at integration per D-22) — the live board cache fingerprints the retired list file
- `skills/do-work-board/tools/queue-kanban/citations_test.go` (modify, added at integration per D-22) — two isolated client probes load the retired predicate
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_a_test.go` (modify, added at integration per D-22) — the existing Copy probe loads the retired predicate
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go` (modify, added at integration per D-22) — the existing drawer and Copy probes load the retired predicate
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modify, added at integration per D-23) — cleanup Pass 4 counts a retired manifest REQ as stopped (review F1)

**Files I will NOT touch:** the readers left unchanged in ## Exploration (doctor source, internal/cleanup/cleanup_git.go, internal/cleanup/cleanup_linked_worktrees.go, internal/cleanup/worktree_lifecycle.go, internal/nextselection/next_selection.go, internal/requestmodel/request_model.go, internal/requeststate/state_plan.go, citations.go); the retired grammar itself (ParseRetiredRecords, the retired-grammar-fixture blocks); VERSION and every changelog (the integrator writes the release).

**Acceptance criteria (restated from REQ):**
- [ ] A depends_on, related or addendum_to that names a retired id counts as terminally resolved (dependency satisfied).
- [ ] Next-selection selects a pending REQ whose only dependency is a retired id.
- [ ] Cleanup Pass 1's "listed in requests: array but found nowhere" warning stays silent for a retired id.
- [ ] The doctor stays silent for a retired id.
- [ ] The board renders with retired ids absent and shows no warning for a reference to one; its Durations, Calendar and Timeline views state that they cover the retention window only.
- [ ] Every reader uses REQ-777's shared retired.md parser.
- [ ] Constraint: the terminal-resolved status set is unchanged; a retired id is a separate source of "resolved".

## Decisions

- **D-01** (DECIDE & STATE) **Where a retired id enters a reader.** A reader consults the retired list only at the point where it would otherwise say "no such record". A REQ or UR id that has any request record on disk (queue, working or archive, any status) is judged by that record, even when `retired.md` also lists it; an ambiguous id stays ambiguous. So a retired line can turn "missing" into "resolved", but it can never turn a live record into a resolved one. Reason: fail closed; a stray or premature retired line must not release a dependent whose dependency is still open on disk.
- **D-02** (DECIDE & STATE) **Whole-id-token check, one per module, one shared fixture.** Both twins gain `HasID(id string) bool`: after trimming surrounding whitespace, the id must be exactly `REQ-<digits>` or `UR-<digits>` (upper case, the D-01 grammar of REQ-777), and the number decides (`REQ-10` and `REQ-010` are the same id). Compound card ids (`UR-002-REQ-031`), letter suffixes (`REQ-12a`), lower case, an empty string and a number that does not fit an `int` never match. The CLI also gains `func (snapshot *RepositorySnapshot) IsRetiredID(id string) bool`, the one call every CLI reader makes. Both grammar tests get a second block between `// retired-id-fixture:begin` and `// retired-id-fixture:end`, byte-identical in both modules (the probe compares them), holding a slice `retiredIDFixtureCases` of `{id, want}` pairs read against `retiredGrammarFixtureLines`. Reason: paired-predicate drift; the board's client check (D-11) runs the same slice.
- **D-03** (DECIDE & STATE) **An unreadable retired list resolves nothing (fail closed).** CLI: `IsRetiredID` returns false whenever `RetiredReadError` is set (that already includes REQ-777's D-11 case, a `do-work/` or `archive/` folder that cannot be listed), so a dependent stays missing and unmet exactly as today, and the existing snapshot warning (doctor shows it as `DOCTOR-INSPECTION-WARNING`) names the file. Board: `buildBoard` calls the existing `readRetiredRecords(repoRoot)` once; on error it keeps empty records, stores the error, adds one board warning naming `do-work/archive/retired.md` and saying retired ids count as missing until it can be read, and still renders. Reason: an unknown retired list must never turn a live dependency into a resolved one. Rejected: refusing the whole command, which is right for an allocator (REQ-777 D-05) but would take the board and selection down over one file.
- **D-04** (ESCALATE) **A retired id satisfies `depends_on` even if the retired REQ was cancelled.** `retired.md` holds ids, not statuses, and the REQ says a retired id is "terminally resolved (dependency satisfied)". A live `cancelled` record still does not satisfy (D-01 and the unchanged terminal-resolved rule). Value: one rule a program can apply with no history lookup. Risk: a pending REQ that depended on a cancelled REQ becomes ready once that REQ is retired, and runs without the output it needed; reversible by editing `depends_on`. Seam for REQ-776 (retire command): hold a UR whose `cancelled` member is named in a live REQ's `depends_on`.
- **D-05** (DECIDE & STATE) **Graph shape for a retired dependency.** It stays in `DependencyIDs` and `DependencyEdges` (the edge is real), it is not added to `MissingTargets` or `UnmetDependencies`, it adds no warning, and `dependencyDepth` skips it like a met dependency, so a REQ whose only dependency is retired has depth 0 and joins wave 0. No new node or field. Reason: the smallest change that makes next-selection, claim, queue-mode advance and the finalization state plans agree, because all of them read this graph.
- **D-06** (DECIDE & STATE) **Next-selection, claim and queue-mode advance change through the graph only.** Their source files stay untouched; each gets its own entry-path test (selection, claim). Reason: one helper, called from every entry path (guard-on-one-entry-path); and REQ-782 edits `next_selection.go`, `request_model.go` and `state_plan.go`.
- **D-07** (DECIDE & STATE) **Cleanup.** Pass 1 skips a capture-array id for which `IsRetiredID` is true, so `CLEANUP-CAPTURE-ID-MISSING` stays silent for it and still fires for an unknown id. Pass 2: a loose archive-root REQ whose `user_request` UR has no folder and is retired gets no `CLEANUP-UR-NOT-FOUND` and is not moved. Reason: recreating a folder for a retired UR, or moving the REQ to `archive/legacy/`, would change what retire owns; seam for REQ-776 (retire also collects loose archive-root REQs that name the UR). `cleanup.md` Pass 1 step 5 and the Pass 2 "no UR folder found" bullet each get a short clause.
- **D-08** (DECIDE & STATE) **Doctor: no code change, one lock-in test.** The doctor never builds the dependency graph and has no missing-id finding, so it is silent for a retired id today; the test pins that the RED fixture produces no finding that names REQ-010. `FAILED-WITHOUT-FOLLOW-UP` cannot see a retired follow-up (ids only); seam for REQ-776 (retire an `addendum_to` follow-up only together with its failed original).
- **D-09** (DECIDE & STATE) **Commands that act on a named file keep "not found" for a retired id**: `next REQ-N` (`TARGET-NOT-FOUND`, the same answer an archived REQ gets), per-REQ `advance`, `claim`, `worktree new`, run-status rows, the board testing API. A retired id has no file to act on. The CLI cleanup worktree pass already treats "absent" as removable and is not changed.
- **D-10** (DECIDE & STATE) **Board verify.** The checkpoint-ghost check skips a retired id (it is finished, like an archived one). `classifyRequestPipelineState` returns settled for a retired id, so a merged, clean `worktree-agent-REQ-N-*` leftover is finished residue, not "state unknown". A calibration-log row for a retired REQ is skipped with no finding: its span cannot be recomputed and the row is history.
- **D-11** (DECIDE & STATE) **Board page.** Retired ids get no card and no synthesized ticket. The board data carries `retiredRequestNumbers` and `retiredUserRequestNumbers` (sorted ints, omitted when empty, empty when the list is unreadable). The client gets `isRetiredTicketId(ticketId)`, the D-02 rule in JavaScript, driven over `retiredIDFixtureCases` in its test. `describeRequestStatus` returns `retired` for a retired id with no record (card chips, the drawer's Depends on list); a retired body mention renders as a plain `span.ticket-retired` with the title "Retired: its record is in git history (see do-work/archive/retired.md)" instead of the red "Not found in this queue"; the Copy appendix says "retired: its record is in git history (do-work/archive/retired.md)" instead of "not found in this queue". The Go mention resolver is not changed, so the Go/JavaScript resolver parity test is untouched. No CSS rule: plain text is the point.
- **D-12** (DECIDE & STATE) **Help text.** One identical static sentence in each of the Calendar, Durations and Timeline intros of `template.html`, right after the view's summary paragraph: `<p class="view-retention-note">Retired requests are not shown. This view covers only the request files still in do-work/; a retired request's record is in git history, listed in do-work/archive/retired.md.</p>`. Static on purpose: no state to keep in step.
- **D-13** (DECIDE & STATE) **Prose.** `work-reference.md` → *Dependency-source-ready status set* gets one sentence: an id with a record line in `do-work/archive/retired.md` and no request file is met too; this adds a source, not a status, and an unreadable file makes no id retired. Plus the two `cleanup.md` clauses (D-07). Nothing else in prose.
- **D-14** (DECIDE & STATE) **New test names (the builder uses exactly these).** CLI: `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly`, `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` (`internal/repositorymodel/retired_records_test.go`); `TestBuildGraphResolvesRetiredDependency`, `TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable`, `TestBuildGraphJudgesLiveRecordBeforeRetiredLine` (`internal/dependencygraph/retired_dependency_test.go`); `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired` (`internal/nextselection/retired_selection_test.go`); `TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired` (`internal/requeststate/retired_claim_test.go`); `TestCleanupPlanStaysSilentForRetiredCaptureID`, `TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest` (`internal/cleanup/retired_cleanup_test.go`); `TestDoctorStaysSilentForRetiredIDs` (`internal/doctor/retired_doctor_test.go`, green at base by design, D-08). Board: `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly` (`retired_records_test.go`); `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning`, `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable`, `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs`, `TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled`, `TestGeneratedBoardDataCarriesRetiredNumbers`, `TestTemplateStatesRetentionWindowInHistoryViews`, `TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning` (all in `retired_readers_test.go`). New test files keep this REQ's tests out of the test files REQ-781, REQ-773 and REQ-782 edit.
- **D-15** (DECIDE & STATE) **Write set is 22 files, one more than the estimate basis (21):** `web/board.js` joined after the estimate, because the board data's top-level fields are read there. The estimate stays as recorded; it is informational.
- **D-16** (DECIDE & STATE, coordinator) **D-04 accepted.** It is reversible (edit `depends_on`), and its risk is closed at the writer: REQ-776 (retire command) must hold a UR whose `cancelled` member is named in a live REQ's `depends_on`. The coordinator carries that rule into REQ-776's pre-dispatch.
The next four decisions are copied verbatim from the builder hand-back (from the builder hand-back):

- **D-17 (DECIDE & STATE)** — Keep By UR grouping for live REQs with an absent parent, as specified by Exploration's unchanged-reader list. The retired list itself creates no REQ or UR ticket.
- **D-18 (DECIDE & STATE)** — Key the live board cache on retired.md metadata and rebuild whenever its read failed. The cache regression changes only retired.md and checks both readiness and the unreadable-list warning.
- **D-19 (DECIDE & STATE)** — Existing JavaScript probes that execute extracted drawer or Copy functions load the real retired predicate with empty arrays. Their assertions and resolver parity coverage still exercise the same cases.
- **D-20 (ESCALATE)** — D-11 prescribes numeric JSON arrays and JavaScript `parseInt`. Keep that format for this change. Value of widening it later would be exact display for the full Go `int` range. Risk of the current format is that distinct IDs above JavaScript's safe integer limit can round together in board labels and Copy. Go keeps exact values for readiness, cleanup and verify. Any exact browser representation for that range needs a payload contract decision. **Coordinator ruling: accepted as report only; ids that large do not occur.**
- **D-21** (DECIDE & STATE, integrator) **No builder-work timing event.** `record-timing-event` ends a span at the moment it is called, so recording the builder span at integration time would stretch it from the hand-back (00:01:45Z) to my entry (00:18Z). Skipped; `dispatch_at` and `builder_handback_at` in frontmatter carry the real builder span. For the same reason the first gate (`835ac687`, 156 s), the first heavy drain (`835ac687`) and the review span are not recorded: each ended in a call that did not record it. The re-merge gate and heavy drain at `6f65b3d7` are recorded in the call that ended them.
- **D-22** (DECIDE & STATE, integrator) **Accept the builder's four scope additions.** `serve.go` is needed: without the fingerprint a warm live board keeps stale readiness when only `retired.md` changes (pinned by `TestGeneratedBoardDataCarriesRetiredNumbers/live_cache`, RED before the fix). The three test files extract `describeRequestStatus`, which now calls `isRetiredTicketId`; without loading it the existing probes throw. Each change is one line or one small block; no assertion changed. Added to `## Scope` with a marker so scope-drift compares honestly.
- **D-23** (DECIDE & STATE, integrator) **Fix review F1 in this REQ, not as a follow-up.** Cleanup Pass 4's stale-run check is an archive reader that resolves a manifest REQ id; missing it is the exact failure this REQ exists to prevent, and REQ-776 (retire command) would make every old run naming a retired REQ unsweepable. The fix is one `case` in `cleanup_stale_runs.go`, one sentence in `cleanup.md`, one test; added to `## Scope`. A checkpoint claim still holds the run, and an unreadable list resolves nothing (D-03).
<!-- D-XX counter: last used D-23. Next decision: D-24. -->

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `c2413357` (main HEAD; REQ-777 released as 0.335.7 at `b8f4b87d`; REQ-781's integrator may have merged beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-778-preflight-probe.sh`: existing dependency-graph, selection, cleanup, doctor and board tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (168s) at `d3c3937e` (REQ-777's final merge, run by its integrator from `.git/work-run-2026-12-03-222020/drain-head`, stage reuse off). HEAD moved after that gate by REQ-777's finalization and run records, plus any REQ-781 merge, which REQ-781's integrator gates itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/dependencygraph/retired_dependency_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/nextselection/retired_selection_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/requeststate/retired_claim_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_stale_runs.go` (modified, review fix F1)
- `skills/do-work/tools/do-work-cli/internal/cleanup/retired_cleanup_test.go` (added)
- `skills/do-work/tools/do-work-cli/internal/doctor/retired_doctor_test.go` (added)
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/model.go` (modified)
- `skills/do-work-board/tools/queue-kanban/verify.go` (modified)
- `skills/do-work-board/tools/queue-kanban/generate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/serve.go` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-core.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-detail.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` (modified)
- `skills/do-work-board/tools/queue-kanban/web/template.html` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` (added)
- `skills/do-work-board/tools/queue-kanban/citations_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_a_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go` (modified)
- `skills/do-work/actions/cleanup.md` (modified)
- `skills/do-work/actions/work-reference.md` (modified)

**What was done:** Both modules gained a whole-token `HasID` on the retired records; the CLI adds `RepositorySnapshot.IsRetiredID`, which is false whenever the retired list could not be read (D-03). Each reader consults it only at its "no such record" branch (D-01): the CLI dependency graph keeps the edge but no longer marks a retired target missing or unmet and skips it in depth (so next-selection, claim and queue-mode advance follow, D-05/D-06); cleanup Pass 1 and Pass 2 stay silent for a retired capture id or UR (D-07). The board reads `retired.md` once per build (an unreadable file adds one warning and resolves nothing), treats a retired dependency as met, and its verify skips retired ids in the checkpoint, worktree-leftover and calibration probes (D-10). The generated data carries sorted retired REQ and UR numbers; the client shows `retired` instead of "not in tree" / "Not found in this queue" (D-11), and Calendar, Durations and Timeline state the retention limit (D-12). The live board cache now fingerprints `retired.md` (D-18). Prose: one clause each in `cleanup.md` Pass 1/Pass 2 and one sentence in `work-reference.md` (D-13).

Builder: GPT-6.2 Sol (high), T3 delegate. RED commit `47ab4c25`, GREEN commit `8e30cbb9`, merged as `835ac687` (pre `b9ce73cd`).

**Review fix F1 (integrator, on the builder branch `98dd5f21`, re-merged as `6f65b3d7` with the same pre):** cleanup Pass 4's stale-run check (`staleRunHoldReason`, REQ-781) called a manifest REQ with no file "not found" and held its run forever; a REQ with a line in a readable `retired.md` now counts as stopped (`REQ-NNN retired`) after the same checkpoint-claim check. `cleanup.md` Pass 4 condition 1 gets one sentence; `retired_cleanup_test.go` gains `TestCleanupReportsRunOfRetiredRequestAsStale` (readable list: stale; unreadable list: never offered). The test fails on `8e30cbb9` code and passes after the fix.

## Discovered Tasks

(from the builder hand-back)

- `impact-rule-change` Live board data stayed stale when retired.md changed on its own. Fixed in `serve.go` and pinned in `TestGeneratedBoardDataCarriesRetiredNumbers/live_cache`. (fixed in this REQ; no follow-up)
- `impact-negligible` JavaScript numeric IDs above `Number.MAX_SAFE_INTEGER` can lose precision under D-11's payload contract. See D-20. → report only

## Qualification

**Gate records:** `advance --diff-range b9ce73cd..835ac687` → `qualify` satisfied; `scope-drift` first named four undeclared touches (`serve.go` and three existing board test files, the builder's declared scope changes). I accepted them (D-22) and added them to `## Scope`; the rerun is satisfied. `git diff --stat b9ce73cd..835ac687`: 26 files, +770/-26; no `do-work/`, `CHANGELOG.md` or `VERSION` hunks.

**Requirement trace (read against the merged files):**
- `depends_on` naming a retired id counts as resolved: CLI graph `dependency_graph.go:131-132` (no missing target, no unmet entry, no warning; edge kept) and `:267` (depth skips it); board `model.go:1894`. `related` / `addendum_to` have no CLI resolver (Exploration); the board resolves them through the client mention path, now `retired` (`board-core.js:303-318`, `board-detail.js:189`, `board-clipboard.js:219`).
- Next-selection and claim select / accept a REQ whose only dependency is retired, through the graph only (D-06): `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired`, `TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired`.
- Cleanup Pass 1 silent for a retired capture id, still fires for an unknown one: `cleanup_plan.go:93`; Pass 2 retired UR: `:124`. Prose `cleanup.md:72`, `:85`.
- Doctor silent: lock-in `TestDoctorStaysSilentForRetiredIDs` (no code change, D-08).
- Board: no warning for a retired dependency, warning + unmet when the list is unreadable (`model.go:549-556`, `isRetiredId` at `:440` is fail-closed); verify checkpoint `verify.go:739`, worktree leftover `:1076`, calibration `:1698`; retention note in Calendar, Durations and Timeline (`template.html:323`, `:336`, `:394`).
- REQ-777's parser is the only parser: both `HasID` twins reuse the records built by `ParseRetiredRecords` / `parseRetiredRecords`; the retired-id fixture block is byte-identical across modules (probe check 2).
- D-01 (file on disk wins): the retired lookup sits after the record lookup in every reader; `TestBuildGraphJudgesLiveRecordBeforeRetiredLine`. D-03 (unreadable resolves nothing): `IsRetiredID` and `isRetiredId` both require an empty read error.
- Terminal-resolved status set unchanged; `work-reference.md:279` adds a source, not a status.
- RED re-checked: I ran the new tests on an export of RED commit `47ab4c25`. CLI `repositorymodel` and the board package fail to build (`IsRetiredID` / `HasID` undefined); the graph, selection, claim and both cleanup tests fail with the missing-target and `CLEANUP-UR-NOT-FOUND` evidence; the doctor test passes, by design (D-08).

**Scope:** declared write set (22) + 4 accepted additions (D-22) = touched set (26).

**Re-merge (review fix F1):** builder branch `98dd5f21`, re-merged as `6f65b3d7` with the same `pre` `b9ce73cd`. Cumulative range `b9ce73cd..6f65b3d7`: 27 files, +806/-27, still no `do-work/`, `CHANGELOG.md` or `VERSION` hunks. After the review phase `advance --diff-range` refuses gate input, so I ran `scope-drift --request-path` directly (satisfied, with `cleanup_stale_runs.go` added to `## Scope` per D-23) and qualified the delta by reading it: one `case` in `staleRunHoldReason` (`cleanup_stale_runs.go`), one sentence in `cleanup.md` Pass 4 condition 1, one test. `gofmt` and `go vet ./internal/cleanup/` are clean.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` at merge `835ac687` via `helpers/gate.sh` in the shared detached checkout (stage reuse off): exit 0, wall 156 s, 1-minute load 2.44 at start. queue-kanban 438 tests (49 s, slowest file 21.91 s), do-work-cli 1077 tests (78 s, slowest file 20.82 s); every file under its 30 s budget.
- Green gate recorded with `advance --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh` → `green-gate` satisfied, `scope-drift` satisfied; the probe (10 CLI tests, 8 board tests with `QUEUE_KANBAN_JAVASCRIPT_PROBES=on`, both fixture blocks byte-identical) passed.

**Result:** ✓ All passing at `835ac687`.

**Red-green validation (tdd: true):** RED commit `47ab4c25` holds only the 8 test files. I re-ran the new tests on an export of `47ab4c25`:
- `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly`, `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` (CLI) and every board test in `retired_readers_test.go` / `retired_records_test.go`: build failure (`IsRetiredID` / `HasID` undefined).
- `TestBuildGraphResolvesRetiredDependency`: FAIL, `MissingTargets:[REQ-010]`, depth -1, warning "depends on missing target REQ-010".
- `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired`: FAIL, wave 0 selection `[]`.
- `TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired`: FAIL, `CLAIM-DEPENDENCY-FAILED unmet=[REQ-010] missing=[REQ-010]`.
- `TestCleanupPlanStaysSilentForRetiredCaptureID`: FAIL, missing capture ids `[REQ-010 REQ-030]`; `TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest`: FAIL, `CLEANUP-UR-NOT-FOUND` for UR-020.
- `TestDoctorStaysSilentForRetiredIDs`: passes at RED, by design (D-08 lock-in).
- The builder reports the board RED evidence with temporary stubs (dependency "not in the do-work tree", no retired-read warning, verify findings, absent arrays, retention note count 0, JavaScript `not in tree`) and the live-cache RED before the `serve.go` fix. All pass at GREEN `8e30cbb9` and at the merge.

**New / updated tests:** CLI: `retired_records_test.go` (+2 tests, `retired-id-fixture` block), new `retired_dependency_test.go` (3), `retired_selection_test.go` (1), `retired_claim_test.go` (1), `retired_cleanup_test.go` (2), `retired_doctor_test.go` (1). Board: `retired_records_test.go` (+1, same fixture block), new `retired_readers_test.go` (7, including the `live_cache` subtest); `citations_test.go`, `javascript_behavior_a_test.go`, `javascript_behavior_c_test.go` load the retired predicate in existing probes (D-19).

**Re-gate at merge 2 (`6f65b3d7`, review fix F1):** repository gate exit 0, wall 158 s, 1-minute load 4.59 at start; queue-kanban 438 tests (49 s), do-work-cli 1078 tests (79 s, slowest file 18.47 s). Recorded with `record-green-gate --gate-exit-status 0 -- bash _dev/tests/maintainer-verify.sh` (revision `6f65b3d7`); the probe passes at `6f65b3d7`. New test `TestCleanupReportsRunOfRetiredRequestAsStale` (`internal/cleanup/retired_cleanup_test.go`): the readable subtest FAILS with the `8e30cbb9` version of `cleanup_stale_runs.go` and passes with the fix; the whole `internal/cleanup` package passes.

**Heavy verification plan:** `plan-heavy-verification --base-revision b9ce73cd31e4a6be0915d4077b336ecf5e01a358 --target-revision 835ac687a99a642c2f518f5536b4e706d922a7e2` selected 6 lanes (no uncovered paths): `queue-kanban-javascript`, `queue-kanban-browser` (15 board paths each), `do-work-cli-integrations`, `updater`, `installer` (9 CLI paths each), `staged-skills` (all 26 paths under `skills/`). Each argv is `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane-id>`.

## Review

**Overall: 80%** (Approve with follow-ups) | 2026-12-04T00:36:59Z

Reviewer: Gemini 4 Neon (thought level high), T3 delegate, standard Route B review of `b9ce73cd..835ac687`; full report `do-work/runs/work-2026-12-03-222020/REQ-778-review.md`. Not the wave's last successful integration, so no Restatement Sweep.

| Dimension | Score |
| --- | --- |
| Requirements | 85% |
| Code Quality | 92% |
| Test Adequacy | 88% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Partial at `835ac687` (F1); met after the F1 fix at `6f65b3d7` |

**Named checks:** (a) entry-path sweep: R1-R9 and `serve.go` changed and tested; the reviewer's own search found two more readers (F1, F2) and confirmed the rest. (b) An unreadable `retired.md` resolves nothing in CLI `IsRetiredID`, board `isRetiredId`, `generate.go`, the `serve.go` cache and the client. (c) A file on disk wins at every changed reader, ambiguous ids included (F3 is the edge). (d) The six named-file commands still answer "not found". (e) Anti-bloat: 0 new options, 0 decorative tests, 4 justified scope additions (D-22), 2 small production helpers (`isRetiredId`, `makeRetiredTicketMention`), 4 small test helpers, 1 justified `live_cache` subtest.

**Findings and what I did (each verified against the code):**
- F1 (important, impact-user-visible): `cleanup_stale_runs.go` `staleRunHoldReason` held every run whose manifest names a retired REQ as "not found", forever, once REQ-776 retires anything. Confirmed. **Fixed** (D-23) on the builder branch `98dd5f21`, re-merged as `6f65b3d7`; new test `TestCleanupReportsRunOfRetiredRequestAsStale` fails without the fix. I reviewed the delta myself: one `case` that keeps the checkpoint-claim hold, one `cleanup.md` sentence, one test; gate and heavy re-run at `6f65b3d7`.
- F2 (noncritical, impact-user-visible): `periodic_check.go:641-706` `periodicRequestStatus` does not read `retired.md`, so a persisting periodic-check finding whose repair REQ was retired gets `defer` instead of `verify-resolution`. Confirmed; it fails safe (the finding stays deferred, nothing is called resolved) → report only.
- F3 (noncritical, impact-negligible): on-disk maps key on the exact id string while `HasID` compares numbers, so a live `REQ-010` file plus an unpadded `depends_on: [REQ-10]` plus a stale `- REQ-010` retired line would resolve. Confirmed; it needs a retired line beside a live file, which the retire command never writes (it removes the file it lists) → report only.

**Acceptance:** met at `6f65b3d7` for Implementation and Integration (probe, gate, six heavy lanes); Deployment and Live not assessed.
**Follow-ups created:** none (F2 and F3 report only).

*Reviewed by review-work action (Gemini reviewer); findings verified and handled by the integrator*

## Heavy Verification Plan

Base `b9ce73cd31e4a6be0915d4077b336ecf5e01a358`, target `6f65b3d737709ea9504198e82c3449fa0c2c9eb9` (`plan-heavy-verification`, 27 changed paths, no uncovered paths). Every lane's argv is `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane-id>`.

- `queue-kanban-javascript` — 15 changed paths under `skills/do-work-board/tools/queue-kanban`.
- `queue-kanban-browser` — the same 15 board paths.
- `do-work-cli-integrations` — 10 changed paths under `skills/do-work/tools/do-work-cli`.
- `staged-skills` — all 27 changed paths under `skills/`.
- `updater` — the same 10 CLI paths.
- `installer` — the same 10 CLI paths.

## Heavy Verification Result

Target `6f65b3d737709ea9504198e82c3449fa0c2c9eb9`, execution revision `6f65b3d737709ea9504198e82c3449fa0c2c9eb9` (`helpers/heavy.sh` in the shared detached checkout, `QUEUE_KANBAN_BROWSER` set, 1-minute load 4.15 at start). No `HEAVY-RUN-LANE-SKIPPED`.

- `queue-kanban-javascript` — executed, exit 0, 7 s.
- `queue-kanban-browser` — executed, exit 0, 82 s.
- `do-work-cli-integrations` — executed, exit 0, 88 s.
- `staged-skills` — executed, exit 0, 40 s.
- `updater` — executed, exit 0, 75 s.
- `installer` — executed, exit 0, 34 s.

The same six lanes were also green at merge 1 (`835ac687`): 7, 86, 76, 38, 74 and 35 s.

## Lessons Learned

**What worked:**
- Finding readers by the condition ("code that turns a REQ or UR id into exists / resolved / missing") instead of the REQ's list found nine readers, two of which the REQ did not name.
- One fail-closed predicate per module (`IsRetiredID`, `isRetiredId`) called only at each reader's "no record" branch kept D-01 and D-03 true everywhere with one line per reader.
- The builder's live-cache subtest caught a real staleness bug the reader table did not predict: a new board input must join the cache fingerprint.

**What didn't:**
- The pre-dispatch sweep still missed a reader that shipped the same day: cleanup Pass 4's stale-run check (REQ-781) resolves manifest REQ ids against the tree. The independent review found it (F1). A reader sweep must be re-run against main at integration time when sibling REQs land new readers mid-run.

**Worth knowing:**
- With an unreadable `retired.md`, `cleanup` stops at its discovery warning before Pass 4, so a stale run is never offered; the F1 test pins that.
- F2 (`periodic_check.go` repair-request status) and F3 (exact-string maps beside numeric `HasID`) are known, report-only edges.

## Orientation

Retirement is a separate source of "resolved" in the CLI dependency graph (`internal/dependencygraph`), cleanup Passes 1, 2 and 4, and the board model, verify and client; each consults the retired list only after the record lookup fails.

## Timing

Observed 2026-12-03T23:37:49Z to 2026-12-04T00:42:10Z: 1h 04m 21s total, 19m 35s attributed across 5 events, 44m 46s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| verification-gate | 8m 10s | 2 |
| exploration-preflight | 6m 16s | 1 |
| planning | 4m 55s | 1 |
| handback-merge | 14s | 1 |

Slowest stage: exploration-preflight / reader inventory, scope, decisions, probes, brief, 6m 16s, outcome success.
