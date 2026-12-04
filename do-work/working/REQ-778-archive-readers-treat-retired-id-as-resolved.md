---
id: REQ-778
title: '[impact-rule-change] Archive readers treat a retired id as resolved'
status: claimed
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
<!-- D-XX counter: last used D-15. Next decision: D-16. -->

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `c2413357` (main HEAD; REQ-777 released as 0.335.7 at `b8f4b87d`; REQ-781's integrator may have merged beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-778-preflight-probe.sh`: existing dependency-graph, selection, cleanup, doctor and board tests, about 5s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (168s) at `d3c3937e` (REQ-777's final merge, run by its integrator from `.git/work-run-2026-12-03-222020/drain-head`, stage reuse off). HEAD moved after that gate by REQ-777's finalization and run records, plus any REQ-781 merge, which REQ-781's integrator gates itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*
