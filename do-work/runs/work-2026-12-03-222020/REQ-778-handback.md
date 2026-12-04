# REQ-778 hand-back

## Commits

- `47ab4c25564c1fa6ca5a1341b01abe5d7f1b60cb` [REQ-778] Pin retired ID resolution at reader entry points (tests only)
- `8e30cbb90222e9016c49bd01cc293445acd620fc` [REQ-778] Resolve retired IDs across archive readers

## Files

| Path | Change |
| --- | --- |
| `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` | Adds whole-token `HasID` and fail-closed `IsRetiredID`. |
| `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` | Adds the shared token cases and the directory-at-retired.md test. |
| `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go` | Retains the dependency edge and skips a retired target in missing evidence and depth. |
| `skills/do-work/tools/do-work-cli/internal/dependencygraph/retired_dependency_test.go` | Covers ready, unreadable, live and ambiguous targets. |
| `skills/do-work/tools/do-work-cli/internal/nextselection/retired_selection_test.go` | Checks default wave-zero selection. |
| `skills/do-work/tools/do-work-cli/internal/requeststate/retired_claim_test.go` | Checks the claim dependency gate with default provenance. |
| `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_plan.go` | Skips retired capture REQs and leaves a loose REQ of a retired UR in place. |
| `skills/do-work/tools/do-work-cli/internal/cleanup/retired_cleanup_test.go` | Checks the two cleanup passes, with an unknown ID control. |
| `skills/do-work/tools/do-work-cli/internal/doctor/retired_doctor_test.go` | Pins the doctor's silence for retired IDs. |
| `skills/do-work-board/tools/queue-kanban/retired_records.go` | Adds the board twin of `HasID`. |
| `skills/do-work-board/tools/queue-kanban/retired_records_test.go` | Shares the CLI token fixtures byte for byte. |
| `skills/do-work-board/tools/queue-kanban/model.go` | Reads the retired list once per build, records read errors, and resolves retired dependency references. |
| `skills/do-work-board/tools/queue-kanban/verify.go` | Honors retirement in checkpoint, leftover worktree and calibration probes. |
| `skills/do-work-board/tools/queue-kanban/generate.go` | Emits sorted retired REQ and UR number arrays. |
| `skills/do-work-board/tools/queue-kanban/serve.go` | Includes retired.md in live board cache invalidation. |
| `skills/do-work-board/tools/queue-kanban/web/board.js` | Loads both arrays with empty defaults. |
| `skills/do-work-board/tools/queue-kanban/web/board-core.js` | Adds `isRetiredTicketId` and the retired status label. |
| `skills/do-work-board/tools/queue-kanban/web/board-detail.js` | Renders retired mentions as plain spans with a history tooltip. |
| `skills/do-work-board/tools/queue-kanban/web/board-clipboard.js` | Gives retired references a history explanation in the Copy appendix. |
| `skills/do-work-board/tools/queue-kanban/web/template.html` | Adds the retention note to Calendar, Durations and Timeline. |
| `skills/do-work-board/tools/queue-kanban/retired_readers_test.go` | Covers board parsing, verification, live payload, history views and JavaScript. |
| `skills/do-work-board/tools/queue-kanban/citations_test.go` | Loads the retired helper in two isolated client probes. |
| `skills/do-work-board/tools/queue-kanban/javascript_behavior_a_test.go` | Loads the retired helper in the existing Copy probe. |
| `skills/do-work-board/tools/queue-kanban/javascript_behavior_c_test.go` | Loads the retired helper in the existing drawer and Copy probes. |
| `skills/do-work/actions/cleanup.md` | Documents the retired exceptions for Passes 1 and 2. |
| `skills/do-work/actions/work-reference.md` | Documents retirement as a source of dependency resolution. |

## Scope changes

- `serve.go` fingerprints retired.md. A warm live board otherwise retains stale readiness, warnings and retired numbers when retired.md is the sole change.
- `citations_test.go`, `javascript_behavior_a_test.go` and `javascript_behavior_c_test.go` load the shipped predicate with empty arrays where existing tests extract individual drawer and Copy functions. The existing assertions and Go/JavaScript mention-resolver parity test are intact.

## Red-green evidence

The base probe at `3300b78e` stopped with `retired_records_test.go has no TestRetiredRecordsHasIDMatchesWholeIDTokensOnly`. The RED commit contains only the eight test files. Two CLI methods and one board method returned false in temporary, unstaged Go stubs for the RED run. The JavaScript probe needed no stub.

- CLI, 2.24 s. `HasID("REQ-050") = false, want true`. The graph reported `REQ-020 depends on missing target REQ-010`, depth -1. Wave zero selected `[]`. Default claim refused with `CLAIM-DEPENDENCY-FAILED`, `unmet=[REQ-010] missing=[REQ-010]`. Cleanup reported `missing capture IDs = [REQ-010 REQ-030], want only [REQ-030]` and `CLEANUP-UR-NOT-FOUND` for UR-020. The doctor lock-in passed in RED as designed.
- Board with JavaScript enabled, 3.07 s. `REQ-020 depends on REQ-010, which is not in the do-work tree — treated as unmet`. The unreadable list produced no retired-read warning. Verify flagged REQ-010 in checkpoint and calibration, pipeline state was 2 (absent), and generated data lacked both arrays. The retention note count was 0. JavaScript returned `not in tree` where the assertion expected `retired`.
- The live cache subtest reproduced `live board ready=[] retired=[], want REQ-020 ready=true retired=[10]` and `live board missed the retired-file read error` before the cache fix.
- At GREEN tip, `REQ-778 probe PASS (10 CLI tests, 8 board tests, both fixture blocks identical)` in 2.68 s. The live cache subtest passed.

## Verification

| Check | Result |
| --- | --- |
| CLI `gofmt -l internal` and `go vet` of repositorymodel, dependencygraph, cleanup, nextselection, requeststate and doctor | No formatting or vet output. Vet 0.88 s. |
| CLI `go test -count=1` on those six packages | Passed, 23.29 s wall time. |
| CLI `go build ./...` | Passed, 1.78 s. |
| Board `gofmt -l .` and `go vet .` | No formatting or vet output. |
| Board `go test -count=1 .` | Passed at tip, 78.00 s wall time. An earlier run passed in 85.84 s before the live cache fix. The heavy probes skip by default. |
| Board `QUEUE_KANBAN_JAVASCRIPT_PROBES=on go test -count=1 -run 'JavaScriptBehavior\|TicketMention\|Retired' .` | Passed at tip, 12.18 s wall time. |
| `bash _dev/tests/contract-regressions.sh` | Passed, 30.41 s overall. Each timed file was below its 30 s limit. |
| `bash _dev/tests/shipped-package-reference-contract.sh` | Passed, 2.34 s. |
| `python3 _dev/tests/instruction-reading-volume.py` | Passed, 2.09 s. Preservation replay accounted for every original non-checklist procedure line. |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | Passed, 1.64 s. |
| `git diff --check` and `git diff --check main...HEAD` | Passed. |
| `bash do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh` | Passed from the worktree using the main checkout's absolute probe path. |

No per-file time limit failed. The repository-wide maintainer gate is the integrator's verification step.

Manual proof used the CLI launcher against a temporary Git repository with the RED fixture and one active UR capture array as a control.

- `bash skills/do-work/tools/do-work-cli.sh --repo-root "$fixture_root" --format json next` returned success, selected REQ-020 with default provenance and `dependency_depth: 0`, and kept `dependencies: ["REQ-010"]`.
- `cleanup --dry-run` with the same launcher and flags returned findings (exit 1). The only finding was `CLEANUP-CAPTURE-ID-MISSING` for REQ-030 and UR-006. `doctor` returned success (exit 0) with an empty findings array.
- `go run . --repo-root "$fixture_root"` in the board module showed `ready to work: 1`, `waiting on deps: 0` and one edge. `go run . generate --repo-root "$fixture_root" --out "$fixture_root/board"` emitted `pendingReady: ["REQ-020"]`, an empty waiting column, `unmetDependencies: null` for REQ-020 and no warnings.

## P-A-U

- PLAN — Use REQ-777's parsers and resolve at the missing-record branch of each reader. Pin both Go modules and the board client to the same token inputs.
- APPLY — Commit the assertions before the implementation. Add the retired lookup at the graph, cleanup, board and verify reader boundaries, and carry the reader result to the board client.
- UNIFY — Reviewed all 26 paths listed above in `git diff --stat main...HEAD`. The four scope additions cover the live cache and the existing extracted JavaScript probes. `git diff --check main...HEAD` passed and the worktree is clean.

## Decisions

- **D-17 (DECIDE & STATE)** — Keep By UR grouping for live REQs with an absent parent, as specified by Exploration's unchanged-reader list. The retired list itself creates no REQ or UR ticket.
- **D-18 (DECIDE & STATE)** — Key the live board cache on retired.md metadata and rebuild whenever its read failed. The cache regression changes only retired.md and checks both readiness and the unreadable-list warning.
- **D-19 (DECIDE & STATE)** — Existing JavaScript probes that execute extracted drawer or Copy functions load the real retired predicate with empty arrays. Their assertions and resolver parity coverage still exercise the same cases.
- **D-20 (ESCALATE)** — D-11 prescribes numeric JSON arrays and JavaScript `parseInt`. Keep that format for this change. Value of widening it later would be exact display for the full Go `int` range. Risk of the current format is that distinct IDs above JavaScript's safe integer limit can round together in board labels and Copy. Go keeps exact values for readiness, cleanup and verify. Any exact browser representation for that range needs a payload contract decision.

## Discovered Tasks

- `impact-rule-change` Live board data stayed stale when retired.md changed on its own. Fixed in `serve.go` and pinned in `TestGeneratedBoardDataCarriesRetiredNumbers/live_cache`.
- `impact-negligible` JavaScript numeric IDs above `Number.MAX_SAFE_INTEGER` can lose precision under D-11's payload contract. See D-20. → report only

## Integration seams

- REQ-782 — `verify.go` at this tip changes line 739 (checkpoint), lines 1062, 1064 and 1076–1077 (pipeline state), and lines 1698–1700 (calibration). The graph owns retired dependency resolution. Claim binding stays with REQ-782.
- REQ-781 and REQ-773 — `cleanup_plan.go` changes line 93 (Pass 1) and lines 121–122, 124–127, 130 and 133 (Pass 2). The cleanup test is in a new file.
- REQ-777 — `retired-grammar-fixture` (1,295 bytes) matches across modules and matches the base byte for byte. `retired-id-fixture` (471 bytes) matches across modules.
- REQ-776 — “hold a UR whose `cancelled` member is named in a live REQ's `depends_on`.” “retire also collects loose archive-root REQs that name the UR”. “retire an `addendum_to` follow-up only together with its failed original”. Use `IsRetiredID` or `isRetiredId` for the retired-list check when the respective reader has established absence.
- The router checks for `cleanup.md` and `work-reference.md` passed in the contract regressions and instruction reading volume check.

## Proposed CHANGELOG entry

### Archive Readers Treat a Retired Id as Resolved

**What changes for an installed copy.** A `depends_on` naming an ID listed in `do-work/archive/retired.md` with no request file counts as met in selection, claim and the board. Cleanup and the board's verify skip missing-record findings for retired IDs, and the board page identifies retired references. Calendar, Durations and Timeline say they cover only request files still on disk. An unreadable retired file resolves nothing. The retire command will start writing that file after this release.

The proposed title is unused in both changelog mirrors.

## Proposed lesson

- When a new file becomes a board input, fingerprint it in the live payload cache and pin a refresh where only that file changes.

## Lessons read

- CLI satellite families `guard-on-one-entry-path`, `closed-enumeration-for-a-condition` and `paired-predicate-drift`.
- Board satellite families `paired-predicate-drift` and `unknown-reads-as-clean`.
- REQ-777 Decisions D-01, D-03, D-04, D-05 and D-11 and Lessons Learned, including the third allocator missed in its builder's first pass.
