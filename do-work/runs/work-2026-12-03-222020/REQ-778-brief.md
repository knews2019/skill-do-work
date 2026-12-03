# Builder brief for REQ-778 (archive readers treat a retired id as resolved)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases. You need only plain shell, git and file edits.

- Operative name and branch: `worktree-agent-REQ-778-archive-readers-treat-retired-id-as-resolved`.
- Worktree (the ONLY tree you write, with the two exceptions below): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-778-archive-readers-treat-retired-id-as-resolved`. The coordinator creates it from main HEAD right before dispatch, with the branch checked out. Do not create it yourself.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-778-archive-readers-treat-retired-id-as-resolved.md`. Its Detailed Requirements, Red-Green Proof, `## Exploration` (the reader table R1-R9 and the readers left unchanged), `## Scope` and Decisions D-01 to D-15 are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C4).
- Main-tree files you may write, by absolute path, never staged and never committed by you:
  1. Hand-back: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-778-handback.md`
  2. Progress log: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-778-progress.log`. Before and after any command you expect to take over a minute, append one line `<UTC> <phase> <command>`.
- Up to two other builders run in parallel in this run. Siblings that touch your area are in **Integration seams** below; keep your hunks small and local.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`, `testing.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`, `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, then `_dev/primes/prime-kanban-board.md`.
3. Lessons, by fixed-string grep (the satellites were dropped for budget): `[family: guard-on-one-entry-path]`, `[family: closed-enumeration-for-a-condition]` and `[family: paired-predicate-drift]` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`; `[family: paired-predicate-drift]` and `[family: unknown-reads-as-clean]` in `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`.
4. REQ-777's record, the parser you build on: `do-work/archive/REQ-777-id-allocators-never-reuse-retired-ids.md` → `## Decisions` (D-01 grammar, D-03 shared fixture, D-04 API, D-05 absent vs unreadable, D-11) and `## Lessons Learned` (its build missed a third allocator; this REQ's reader table exists so you do not miss a reader).
5. The code, at the pointers in the REQ's `## Exploration` table. Start with `internal/dependencygraph/dependency_graph.go:118-142` and `:252-282`, `internal/repositorymodel/retired_records.go`, `internal/repositorymodel/repository_model.go:184-212`, `internal/cleanup/cleanup_plan.go:64-135`, board `model.go:455-560` and `:1837-1896`, `allocate.go:106-145` (`readRetiredRecords`), `verify.go:731-750`, `:1060-1083`, `:1210-1225`, `:1690-1700`, `generate.go:74-110` and `:760-775`, `web/board.js:15-25`, `web/board-core.js:300-360`, `web/board-detail.js:59-67`, `:175-185`, `:240-246`, `web/board-clipboard.js:215-222`, `web/template.html:318-336` and `:386-393`.

## What to build (TDD: tests first)

**The rule (D-01).** A reader consults the retired list only where it would otherwise say "no such record". An id with any request record on disk is judged by that record, even when `retired.md` also lists it. An ambiguous id stays ambiguous. An unreadable retired list makes no id retired (D-03).

**CLI, `internal/repositorymodel/retired_records.go` (D-02, D-03).**
- `func (records RetiredRecords) HasID(id string) bool`: trim surrounding whitespace; the rest must match `^(REQ|UR)-([0-9]+)$` exactly (upper case); parse the digits with `strconv.Atoi` (an overflow is false); return `HasRequest` / `HasUserRequest` for that number.
- `func (snapshot *RepositorySnapshot) IsRetiredID(id string) bool`: false for a nil snapshot or a non-empty `RetiredReadError`; otherwise `snapshot.Retired.HasID(id)`. Every CLI reader calls this, never the records directly. Doc comment: the D-01 rule in one sentence.

**CLI dependency graph, `dependency_graph.go` (R1, D-05).** In the `switch` at `:126-136`, before `case dependencyNode == nil:` add a case for `dependencyNode == nil && snapshot.IsRetiredID(dependencyID)` that does nothing (met: no `MissingTargets`, no `UnmetDependencies`, no warning). Ambiguity is checked first already, so D-01 holds. `dependencyDepth` (`:264`) must skip such a dependency instead of returning -1; it has no snapshot today, so pass the set of retired dependency ids you met in the loop, or the snapshot, whichever is smaller. A REQ whose only dependency is retired has depth 0. The edge stays in `DependencyIDs` / `DependencyEdges`; `detectCycles` already skips nil nodes.

**CLI cleanup, `cleanup_plan.go` (R2, R3, D-07).** Pass 1 (`:91-96`): skip `CLEANUP-CAPTURE-ID-MISSING` when `snapshot.IsRetiredID(capturedID)`. Pass 2 (`:119-126`): when the UR folder is not found and `snapshot.IsRetiredID(userRequestID)`, `continue` with no finding and no move.

**Next-selection, claim, queue-mode advance, doctor (D-06, D-08, D-09):** no source change. They read the graph, or have no missing-id check. Each gets its test below.

**Board, `retired_records.go` (D-02).** The twin `func (records retiredRecords) HasID(id string) bool`, same behaviour, doc comment pointing at the CLI twin by path.

**Board model, `model.go` (R4, D-03).** Add `Retired retiredRecords` and `RetiredReadError string` to `Board`, and `func (board *Board) isRetiredId(requestOrUserRequestId string) bool` (false when `RetiredReadError` is set). In `buildBoard`, after the request and UR files are parsed and before `annotateDependencyState`, call the existing `readRetiredRecords(repoRoot)` once (do not add a second reader). On error: keep empty records, set `RetiredReadError`, and append one `board.Warnings` line that names `do-work/archive/retired.md`, the error, and says retired ids count as missing until the file can be read. The board still renders. In `annotateDependencyState`, an id with no ticket that `board.isRetiredId` accepts is met: not unmet, no warning, no `Dependents` entry. Update that function's doc comment (the "dangling id" bullet gains the retired exception). Retired ids get no card and no synthesized ticket.

**Board verify, `verify.go` (R5-R7, D-10).** `appendCheckpointGhostFindings`: skip a retired id. `classifyRequestPipelineState`: a retired id with no ticket returns `requestPipelineStateSettled`. `appendCalibrationLogFindings`: a row whose REQ has no ticket and is retired is skipped with no finding. Keep each change to a few lines; REQ-782 edits other hunks of this file.

**Board data and client (R8, D-11).**
- `generate.go`: two top-level fields on `generatedBoardData`, `RetiredRequestNumbers []int` (`json:"retiredRequestNumbers,omitempty"`) and `RetiredUserRequestNumbers []int` (`json:"retiredUserRequestNumbers,omitempty"`), sorted ascending, filled from `board.Retired` (empty when the list was unreadable).
- `web/board.js`: read both arrays next to `requestsById` (`|| []`).
- `web/board-core.js`: `function isRetiredTicketId(ticketId)` with the D-02 rule (trim, `/^(REQ|UR)-([0-9]+)$/`, `parseInt(digits, 10)`, look the number up in the matching array). `describeRequestStatus(requestId)` returns `"retired"` when there is no record and `isRetiredTicketId` is true; otherwise it is unchanged.
- `web/board-detail.js`: in the mention branch at `:180-184`, a mention that `isRetiredTicketId` accepts renders `makeRetiredTicketMention(mentionText)`: `createElement("span", "ticket-retired", mentionText)` with title `Retired: its record is in git history (see do-work/archive/retired.md)`. Add `.ticket-retired` to the `closest(...)` selector at `:244`. No CSS rule.
- `web/board-clipboard.js`: `describeReferencedTicket` returns `retired: its record is in git history (do-work/archive/retired.md)` for a kind-less reference that `isRetiredTicketId` accepts, and `not found in this queue` otherwise.
- The Go mention resolver in `citations.go` is not changed (the Go/JavaScript resolver parity test stays as it is).

**Help text (R9, D-12).** In `web/template.html`, right after each of `#calendar-summary`, `#durations-summary` and `#timeline-summary`, add this exact paragraph (identical in all three):

```html
<p class="view-retention-note">Retired requests are not shown. This view covers only the request files still in do-work/; a retired request's record is in git history, listed in do-work/archive/retired.md.</p>
```

**Prose (D-07, D-13).** Keep each edit to one short clause or sentence, in the file's plain style.
- `skills/do-work/actions/cleanup.md` Pass 1 step 5 (find "found nowhere" by text): an id with a `- REQ-N` record line in `do-work/archive/retired.md` is not missing; skip it.
- `cleanup.md` Pass 2, the bullet "If the UR folder doesn't exist anywhere": when `do-work/archive/retired.md` lists that UR, leave the REQ where it is and report nothing.
- `skills/do-work/actions/work-reference.md` → *Dependency-source-ready status set*: one sentence. An id with a record line in `do-work/archive/retired.md` and no request file is met too; this adds a source, not a status, and an unreadable file makes no id retired.

### Test names (D-14: use exactly these)

CLI:
- `internal/repositorymodel/retired_records_test.go`: `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly`, `TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable` (fixture: `do-work/archive/retired.md` is a directory, as in REQ-777's refusal test; `DiscoverRepository` succeeds, `IsRetiredID("REQ-010")` is false).
- `internal/dependencygraph/retired_dependency_test.go` (new): `TestBuildGraphResolvesRetiredDependency`, `TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable`, `TestBuildGraphJudgesLiveRecordBeforeRetiredLine` (REQ-010 is a pending queue file AND listed as retired: REQ-020 stays unmet).
- `internal/nextselection/retired_selection_test.go` (new): `TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired`.
- `internal/requeststate/retired_claim_test.go` (new): `TestClaimAcceptsRequestWhoseOnlyDependencyIsRetired` (default provenance, so the dependency check runs).
- `internal/cleanup/retired_cleanup_test.go` (new): `TestCleanupPlanStaysSilentForRetiredCaptureID` (a UR in `user-requests/` with `requests: [REQ-010, REQ-020, REQ-030]`; REQ-010 retired, REQ-030 nowhere: a capture-id finding names REQ-030 and none names REQ-010), `TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest` (loose `archive/REQ-040-x.md` with `user_request: UR-020`, UR-020 retired: no `CLEANUP-UR-NOT-FOUND`, no move group for REQ-040).
- `internal/doctor/retired_doctor_test.go` (new): `TestDoctorStaysSilentForRetiredIDs`. It passes at base by design (D-08); its comment names what it pins: a future doctor dependency check that read `MissingTargets` without the retired rule would warn about a retired id.

Board:
- `retired_records_test.go`: `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly`.
- `retired_readers_test.go` (new): `TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning`, `TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable`, `TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs`, `TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled`, `TestGeneratedBoardDataCarriesRetiredNumbers`, `TestTemplateStatesRetentionWindowInHistoryViews` (the D-12 paragraph appears exactly three times), `TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning` (model it on `TestJavaScriptBehaviorTicketMentionTitlesAndGlossary` in `javascript_behavior_c_test.go`; drive `isRetiredTicketId` over every entry of `retiredIDFixtureCases`, then check `describeRequestStatus`, the drawer's `.ticket-retired` span with no `.ticket-missing`, and the Copy appendix text; board data holds retired REQ numbers `[7, 50]` and UR numbers `[5, 20]`). The JavaScript behavior lane skips unless `QUEUE_KANBAN_JAVASCRIPT_PROBES=on`.

**The RED fixture (all graph, selection, claim and board model tests).** `do-work/archive/retired.md` holding the real record shape, `- REQ-010 <a id="req-010"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.` and `- UR-005 <a id="ur-005"></a> — Old request — `do-work/archive/UR-005/``; a pending `do-work/queue/REQ-020-x.md` with `depends_on: [REQ-010]`; no REQ-010 file. Today the graph reports "REQ-020 depends on missing target REQ-010" and REQ-020 is not ready; the board warns "which is not in the do-work tree". GREEN: REQ-020 is ready with depth 0, selected, claimable; the board puts it in Pending → Ready with no warning. The unreadable case makes `do-work/archive/retired.md` a directory.

**The second shared fixture block (D-02).** In both `retired_records_test.go` files, after the existing `retired-grammar-fixture` block, add a block between exactly `// retired-id-fixture:begin` and `// retired-id-fixture:end`, byte-identical in both files (the probe compares them). It declares `retiredIDFixtureCases`, a slice of `struct{ id string; want bool }`, read against `ParseRetiredRecords` / `parseRetiredRecords` of `strings.Join(retiredGrammarFixtureLines, "\n")` (retired REQ numbers 7 and 50, UR numbers 5 and 20). Use these cases, in this order:

```
{"REQ-050", true}, {"REQ-50", true}, {"REQ-7", true}, {"REQ-007", true}, {" REQ-050 ", true},
{"UR-020", true}, {"UR-5", true},
{"REQ-051", false}, {"REQ-900", false}, {"REQ-20", false}, {"UR-50", false},
{"req-050", false}, {"REQ-050a", false}, {"UR-020-REQ-050", false}, {"REQ-", false}, {"", false},
{"REQ-99999999999999999999999", false}
```

Each `TestRetiredRecordsHasIDMatchesWholeIDTokensOnly` names the failure it pins in its comment: a check that matched a prefix or a compound id would resolve a live dependency (REQ-778 D-01), and the two modules drifting is the paired-predicate-drift lesson.

## Order of work

1. RED commit, tests only. They must fail by assertion; if a missing symbol (`HasID`, `IsRetiredID`, `isRetiredTicketId`, the board fields) stops compilation, add only an empty stub that lets the tests compile and fail on their checks, and say so. Record the failure text. `TestDoctorStaysSilentForRetiredIDs` passes in RED by design.
2. GREEN commit: the source and prose changes above.

## Rules

- Write only the 22 files in the REQ's `## Scope` list. A needed file outside it goes under `## Scope changes` with the reason.
- Do not edit `VERSION`, any `CHANGELOG.md`, any lessons file, or any `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited.
- Commit by exact path (`git add <paths>`); never `git add -A` or `git commit -a`. Subjects start with `[REQ-778]`. End each message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Never push, merge, or run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it). Do not ask the user a question: an open choice becomes a decision (D-16 onward) in the hand-back.

## Verify in the worktree

1. `cd skills/do-work/tools/do-work-cli`: `gofmt -l internal` prints nothing; `go vet ./internal/repositorymodel/... ./internal/dependencygraph/... ./internal/cleanup/... ./internal/nextselection/... ./internal/requeststate/... ./internal/doctor/...` is clean; `go test -count=1` on those six packages passes (record the time); `go build ./...`.
2. `cd skills/do-work-board/tools/queue-kanban`: `gofmt -l .` prints nothing, `go vet .` is clean, `go test -count=1 .` passes, then `QUEUE_KANBAN_JAVASCRIPT_PROBES=on go test -count=1 -run 'JavaScriptBehavior|TicketMention|Retired' .` passes (record both times; a browser lane that reports a skip without its environment variable is expected). A 30-second per-file budget that fails once under load is rerun once and both runs recorded.
3. From the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check`.
4. The GREEN probe: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh`, run with your worktree as the current directory, prints `REQ-778 probe PASS (...)`. It fails at base by design (the new test files do not exist, so its first check stops it).
5. `git diff --stat main...HEAD` lists only files in the REQ's Scope; `git status --short` shows no stray file.
6. Walk the Red-Green Proof once by hand on a throwaway repo under `$TMPDIR` holding the RED fixture: from the worktree root run `bash skills/do-work/tools/do-work-cli.sh --repo-root <dir> --format json next` (REQ-020 is selected), then the same launcher with `cleanup --dry-run` and with `doctor` (no finding names REQ-010); from `skills/do-work-board/tools/queue-kanban` run `go run . --repo-root <dir>` (or its `open-work --format json`) and confirm REQ-020 has no unmet dependency and no warning names REQ-010. Record the outputs' relevant lines. If an argv differs from this, use the real one and say so.

## Hand-back headings (write to the hand-back file)

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — the RED failure text after commit 1, the pass after commit 2; the probe failing at base and passing at your tip.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in `git diff --stat`).
- `## Decisions` — D-16 onward (D-01 to D-15 are taken), each marked DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`. A reader that resolves ids and is missing from the REQ's table goes here AND gets fixed, with a `## Scope changes` line: missing one is the failure this REQ exists to prevent.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — title "Archive Readers Treat a Retired Id as Resolved" (check no earlier entry uses it), and a "What changes for an installed copy" paragraph: a `depends_on` naming an id listed in `do-work/archive/retired.md` (with no request file) counts as met in selection, claim and the board; cleanup, the board's verify and the board page say nothing about a retired id; the Calendar, Durations and Timeline views say they cover only request files still on disk; an unreadable retired file resolves nothing; no installed repo has such a file until the retire command ships.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.

## Integration seams

| Seam | What you report |
| --- | --- |
| REQ-782 (claim and board use shared rules) waits to integrate. Its branch edits `internal/nextselection/next_selection.go`, `internal/requestmodel/request_model.go` (adds `DependenciesBinding` on `RequestRecord`), `internal/requeststate/state_plan.go` and the board's `verify.go` (the worktree-dirt read near `worktreeHasUncommittedWork`). | You change none of the first three. In `verify.go` report the exact line ranges you changed (checkpoint ghost, pipeline state, calibration row) so the integrator can resolve a textual conflict. Retired-id resolution lives in the graph; claim binding stays REQ-782's. |
| REQ-781 (stale run sweep, merged on main as `c00156cc`) and REQ-773 (cleanup missing worktree) edit `internal/cleanup/`. | You touch only `cleanup_plan.go` Passes 1 and 2 plus a new test file; report the line ranges. You do not touch `cleanup_stale_runs.go`, `cleanup_linked_worktrees.go`, `worktree_lifecycle.go` or `cleanup_git.go`. |
| REQ-777's parser and fixture. | `HasID` sits beside the parser; the `retired-grammar-fixture` block is unchanged (the probe still compares it). Report the byte comparison of both blocks. |
| REQ-776 (retire command, next) writes `retired.md`. | Copy D-04, D-07 and D-08's seam notes verbatim: hold a UR whose cancelled member is a live dependency; collect loose archive-root REQs that name the UR; retire an `addendum_to` follow-up only with its failed original. Also: `IsRetiredID` / `isRetiredId` are the calls it uses to answer "is this id retired". |
| `cleanup.md` and `work-reference.md` are read by router-budget checks. | The `instruction-reading-volume.py` and `contract-regressions.sh` results. |

## Notes for the integrator (the builder does nothing about these)

- **Release:** the integrator writes `CHANGELOG.md`, its byte-identical mirror `skills/do-work/CHANGELOG.md` and `VERSION` (patch from the then-current version). Impact is `impact-rule-change`.
- **Pre-flight probe:** `do-work/runs/work-2026-12-03-222020/REQ-778-preflight-probe.sh` (12 CLI and 13 board existing tests by name, JavaScript lane on; green at `c00156cc`, about 5 s warm). **GREEN probe** (`-- --probe-file`): `do-work/runs/work-2026-12-03-222020/REQ-778-probe.sh`, about 30 s cold; it asserts a PASS line for each named test and compares both fixture blocks.
- **Ship order:** REQ-778 ships before REQ-776.

Your final message: under 2000 characters. State the branch tip hash, the files changed, the new API names, the RED failure line, the verification results, and anything the integrator must decide.
