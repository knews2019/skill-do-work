---
id: REQ-777
title: '[impact-rule-change] Id allocators never reuse a retired REQ or UR id'
status: claimed
created_at: 2026-12-03T22:02:51Z
user_request: UR-202
related: [REQ-775, REQ-776, REQ-778, REQ-779, REQ-780, REQ-781]
batch: retire-behind-baseline
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, _dev/primes/prime-kanban-board.md]
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/*_test.go, skills/do-work-board/tools/queue-kanban/allocate.go, skills/do-work-board/tools/queue-kanban/retired_records.go, skills/do-work-board/tools/queue-kanban/*_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work/actions/capture.md, skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go, skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go, skills/do-work/actions/work-reference.md]
impact: impact-rule-change
effort_estimate: effort-substantive
tdd: true
maintenance: false
estimate:
  p50_active_minutes: 35
  confidence: medium
  calculated_at: 2026-12-03T22:44:44Z
  basis:
    - Route B
    - 11-file write set
    - 3 subsystems involved
    - 6 acceptance criteria
claimed_at: 2026-12-03T22:42:06Z
route: B
dispatch_at: 2026-12-03T22:48:40Z
builder_handback_at: 2026-12-03T22:57:12Z
integration_at: 2026-12-03T23:09:16Z
---
# Id Allocators Never Reuse a Retired REQ or UR Id

## What

Both REQ id allocators, and the UR id rule, also take the highest number from `do-work/archive/retired.md`, so removing the files that hold the highest ids never lets a new capture repeat an old id.

## Why

`ReserveNextRequestID` (`skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411`) takes the highest number from `snapshot.RequestFiles` and reservation markers only. `nextRequestNumber` (`skills/do-work-board/tools/queue-kanban/allocate.go:25-29`) does the same. Reservation markers are removed once their REQ is committed (`skills/do-work/actions/capture.md:79`), so they do not keep the high id. The UR rule (`skills/do-work/actions/capture.md:81`) reads only `user-requests/` and `archive/`. Once REQ-776 (retire command) removes archived files, the next id can repeat a retired one.

## Detailed Requirements

- Define the `retired.md` line grammar and one shared parser for it. REQ-778 (archive readers) and REQ-776 (retire command) reuse this parser.
- `ReserveNextRequestID` reads the highest REQ number in `retired.md` too.
- The board's `nextRequestNumber` reads it too.
- The UR id rule reads the highest UR number in `retired.md` too, wherever UR ids are allocated or proposed.
- Update the allocation prose in `skills/do-work/actions/capture.md:81` to name `retired.md` as a source.
- An absent `retired.md` changes nothing.

## Constraints

- Shipping order: this REQ and REQ-778 ship before REQ-776, so no id is retired while an allocator ignores it.
- Keep one parser; the CLI and the board must not drift (two implementations of one rule already exist).

## Dependencies

None. REQ-778 depends on this REQ for the shared parser.

## Builder Guidance

The board is a separate Go module; check `_dev/primes/prime-kanban-board.md` for how it may share code with the CLI before choosing where the parser lives. If sharing is not possible, pin both parsers to one fixture.

## Red-Green Proof

**RED prompt/case:** In a fixture, write a `retired.md` that lists REQ-050 and UR-020, with no REQ file above REQ-010 and no UR above UR-005 left on disk. Reserve a REQ id from the CLI and from the board allocator, and propose a UR id.
**Why RED now:** Both allocators return REQ-011; the UR rule returns UR-006.
**GREEN when:** Both allocators return REQ-051 and the UR id is UR-021. Proven by Go tests in `internal/repositorymodel` and in `queue-kanban` (names chosen by the builder).
**Validation:** User confirmed (acceptance check in the input)

## Finding Provenance

Finding 3, source: `do-work/inbox/2026-12-03_do-work-upstream-suggestion-retire-requests-behind-baseline.md`

- **Verbatim claim:** "**C3, both id allocators** (`tools/do-work-cli/internal/repositorymodel/repository_model.go:397-411`, `skills/do-work-board/tools/queue-kanban/allocate.go:25-29`): take the highest id from the retired-id lookup file too."
- **Original severity:** none given.
- **Evidence:** both functions read only REQ files and reservation markers; markers are removed after commit (`skills/do-work/actions/capture.md:79`); UR rule at `skills/do-work/actions/capture.md:81`.
- **Surface-cost:** N/A (direct fix of the gap REQ-776 opens).
- **Verdict:** Discuss (useful only with C2); user answered Accept on 2026-12-03.
- **Remedy:** when `retired.md` exists, every REQ and UR id source includes its highest number.

## Required Lessons — Dropped for Budget

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — 27233 tokens, `slugged: partial` — matches "repositorymodel allocator".
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — 9045 tokens, `slugged: partial` — matches "board allocator" (family `paired-predicate-drift`).
- `_dev/primes/lessons-kanban-board.md` — 7493 tokens, `slugged: partial` — matches "queue-kanban parsing".

## AI Execution State (P-A-U Loop)

- [x] **[PLAN]:** Use both existing allocation entry points and add the retired file to each maximum. Pin the grammar and refusal through tests before implementing. (from the builder hand-back)
- [x] **[APPLY]:** Commit the four test files first, then replace the temporary stubs with the parsers, update both allocators, and amend the two prose sources. (from the builder hand-back)
- [x] **[UNIFY]:** Reviewed the ten scoped files. `git diff --stat main...HEAD` showed those ten files, with 546 insertions and 8 deletions; `git status --short` was empty; gofmt, go vet, both module suites and the contract checks passed. (from the builder hand-back)

## Full Context

See `do-work/user-requests/UR-202/input.md` for complete verbatim input.

*Source: C3 of the upstream suggestion "retire finished request records behind a product-requirements baseline"*

## Triage

**Route: B** - Medium

**Reasoning:** The outcome is clear (both allocators also read the highest id in `retired.md`), but the line grammar is new, the board is a separate Go module that cannot import the CLI parser, and the UR id rule has no Go allocator to change, so the code needs a short exploration before the build.

**Planning:** Not required

## Plan

**Planning not required** - Route B: Exploration-guided implementation

*Skipped by work action*

## Exploration

- **Required lessons (dropped for budget, read by fixed-string grep).** `lessons-do-kanban.md` family `paired-predicate-drift` (lines 13, 20, 22, 63): two readers of one rule drift silently because each passes its own tests, and a boundary fixture that uses only round numbers hides the difference. So the CLI and the board parser share one fixture whose lines cover padding, bad tokens and overflow. `lessons-do-work-cli.md` line 132 (`exact-basename-authority`): read the exact path `do-work/archive/retired.md`, never a prefix or glob. Line 199: the CLI must never import the separate `queue-kanban` module, which settles that two parsers exist. Line 236: markers under hidden `.req-reservations/` need explicit handling; `retired.md` sits in the visible `archive/` and needs none.
- **CLI allocator.** `ReserveNextRequestID` is `repository_model.go:397-427`; the highest-number scan is lines 401-412 (request files, then `snapshot.ReservationFiles`). The snapshot struct is `repository_model.go:103-119`, built by `DiscoverRepository` (line 147) in one `filepath.WalkDir`; special files are matched by `relativeSlashPath` before the `REQ-`/`UR-` name tests (`CHECKPOINT.md` at line 209, run manifests at 222). `archive/retired.md` matches neither the `REQ-` nor the `UR-` prefix test, so today the walk ignores it silently. `readContainedRegularFile` (line 592) is the symlink-refusing, rooted read to reuse. Number parsing is `requestNumberFromText` (line 624, case-insensitive `REQ-0*N`) and `formatRequestID`.
- **No production caller.** `ReserveNextRequestID` is called only from `repository_model_test.go` (`TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces` line 182, `TestReservationDirectorySymlinkIsRefused` line 231, `TestReservationDirectorySwapCannotRedirectMarker` line 248). Capture reserves by prose scan plus the `capture-files` transaction, so the prose line in `capture.md` is the allocator in production. Fixture helpers: `writeRepositoryFixture` (line 14), `requestFixture` (line 25).
- **Board allocator.** `nextRequestNumber` is `allocate.go:44-93`: it takes `enumerateDoWorkTree(repoRoot)` (walk.go:113, the same walk the board uses), then the max of `requestNumbersInFile` (line 186) and the reservation markers (`requestNumberFromReservationName`, line 172), then reserves with `O_CREATE|O_EXCL`. Its parser regexes are package-level at lines 12-13. It is called from `main.go:217` (`next-req`). Tests: `allocate_test.go` `TestNextRequestNumber` (line 50, a table over `writeAllocationFixture`, line 18), `TestNextRequestNumberRejectsSymlinkedReservationDirectory` (line 301). The board module is `go 1.26`, the CLI module `go 1.24.0`, and the two share nothing: the CLI prime says never import `queue-kanban`, and `queue-kanban` has no import of the CLI.
- **Prose allocator.** `skills/do-work/actions/capture.md:78` holds both rules: REQ sources (queue, working, archive including `archive/UR-*/`, reservation markers) and the UR rule ("check `do-work/user-requests/UR-*/` and `do-work/archive/UR-*/`"). The brief's "line 81" is stale; the sentence is on line 78. No Go code allocates UR ids (`grep` for next-UR helpers finds none). `capture.md:157` (addendum, "new UR, fresh number") points back to the same rule.
- **Archive layout.** `do-work/archive/` today holds `UR-*` folders and `legacy/`; `retired.md` does not exist yet, so an absent file is the live case everywhere.
- **Prime line to refresh.** `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md:10` describes `allocate.go` as reserving "max REQ/reservation number + 1 across queue/working/archive and `.req-reservations/`"; it must also name `archive/retired.md`.

## Scope

**Files I will touch:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (create) — the retired.md line parser and its grammar comment; the grammar owner REQ-778 and REQ-776 reuse.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (create) — the shared-fixture grammar test.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modify) — snapshot fields, DiscoverRepository read of archive/retired.md, ReserveNextRequestID highest-number scan.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modify) — the allocator RED/GREEN tests.
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (create) — the board's twin parser.
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (create) — the twin grammar test on the byte-identical fixture.
- `skills/do-work-board/tools/queue-kanban/allocate.go` (modify) — read the retired highest number in nextRequestNumber.
- `skills/do-work-board/tools/queue-kanban/allocate_test.go` (modify) — the board allocator tests.
- `skills/do-work/actions/capture.md` (modify) — line 78 names `do-work/archive/retired.md` as a source for REQ and UR numbers.
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify) — line 10 names the new source.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate.go` (modify, review fix I1, D-16) — create mode refuses a retired repair id and an unreadable retired list.
- `skills/do-work/tools/do-work-cli/internal/publication/defer_gate_test.go` (modify, review fix I1, D-16) — the retired-id and unreadable-list refusals.
- `skills/do-work/actions/work-reference.md` (modify, review fix M3, D-16) — the defer-gate scan names `do-work/archive/retired.md`.

**Acceptance criteria (restated from REQ):**
- [ ] One documented retired.md line grammar and one parser contract; the CLI parser and the board parser pass the same fixture with the same expectations.
- [ ] ReserveNextRequestID returns a number above the highest REQ number in retired.md.
- [ ] The board's nextRequestNumber returns a number above the highest REQ number in retired.md.
- [ ] The UR rule in `capture.md` names retired.md; the parser exposes the highest UR number so the rule is mechanical for later code.
- [ ] An absent retired.md changes nothing, and a present but unreadable one refuses the allocation instead of reusing an id.
- [ ] The grammar and anchor convention are fixed in this REQ for REQ-776 and REQ-778.

## Pre-Flight

**Git:** ✓ Clean outside `do-work/` at `48498f1a` (main HEAD, which includes the REQ-775 merge `48498f1a` from the integrator running beside this REQ); only claimed working files, `baseline.json`, the run directory and the untracked `do-work/inbox/` suggestion are changed
**Tests baseline:** ✓ Focused probe green (`bash do-work/runs/work-2026-12-03-222020/REQ-777-preflight-probe.sh`: existing allocator tests in both Go modules, about 2s); repository gate `bash _dev/tests/maintainer-verify.sh` exit 0 (169s) at `e2eda962`, from the detached checkout `.git/work-run-2026-12-03-222020/drain-head` (stage reuse off). HEAD moved after that gate only by REQ-775's merge (a new knowledge action and its CLI command); REQ-775's integrator gates that revision itself.
**Dependencies:** ✓ None added

*Checked by work action (orchestrator, before dispatch)*

## Decisions

- **D-01** (DECIDE & STATE) **The `retired.md` line grammar.** Only these shapes carry meaning; the parser reads ids and nothing else:
  - A **record line** starts at column 0 with `- ` and its first token is an id: `REQ-` or `UR-` (upper case) followed by one or more digits, then a space, a tab or the end of the line. Padding is irrelevant (`REQ-050` and `REQ-50` are number 50). A number that does not fit an `int` is skipped.
  - REQ-776 writes `- REQ-123 <a id="req-123"></a> — <title> — `<repo-relative path>` — <first sentence of its ## What>` and `- UR-45 <a id="ur-45"></a> — <title> — `<repo-relative folder path>``, fields separated by ` — ` (space, em dash, space).
  - A **batch heading** is a `## ` line that names one commit; the parser ignores it. REQ-776 owns the heading text. Every other line is ignored: prose, blank lines, nested or indented bullets, `* ` bullets, lower-case ids, `REQ-12abc`.
  - No fence handling, on purpose: an unterminated fence would hide ids, and a hidden id lets an allocator reuse it. So the file's own header must not start any example line at column 0 with `- REQ-` or `- UR-`; REQ-776 writes its examples indented or inline.
  - Both directions matter: REQ-778 treats a parsed id as "resolved", so the strict column-0 rule keeps prose from resolving a live dependency, and the allocators only ever read the maximum.
  Reason: the smallest line shape a program can write and a program can read, with the id as the first token so no field parsing is needed.
- **D-02** (DECIDE & STATE) **Anchor convention for REQ-776's links.** Each record line carries `<a id="LOWERCASE-ID"></a>` right after the id, where `LOWERCASE-ID` is the id token as written, lower-cased (`req-123`, `ur-45`, `req-050`). A link is `<relative path to do-work/archive/retired.md>#req-123`. The parser ignores the anchor, so a missing anchor never changes an id. Reason: GitHub gives list items no anchor of their own; an explicit element is the smallest thing that does.
- **D-03** (DECIDE & STATE) **Two parsers, one fixture block.** The board is a separate module, so each module holds its own small parser (`parseRetiredRecords` in the board, exported `ParseRetiredRecords` in `repositorymodel`). Both tests embed the same fixture text and the same expectations between the marker lines `// retired-grammar-fixture:begin` and `// retired-grammar-fixture:end`. The REQ probe compares the two marked blocks byte for byte, so a change in one test file without the other fails it. Rejected: a fixture file read by both tests (neither package may rely on a file outside its own installed folder), and a shared Go module (adds a third module to keep in step for 25 lines).
- **D-04** (DECIDE & STATE) **Parser API REQ-778 and REQ-776 can call.** In `repositorymodel`: `type RetiredRecords struct{ ... }`, `func ParseRetiredRecords(text string) RetiredRecords`, and methods `HasRequest(number int) bool`, `HasUserRequest(number int) bool`, `HighestRequestNumber() int`, `HighestUserRequestNumber() int` (0 when none). The snapshot gets `Retired RetiredRecords` and `RetiredReadError string`. The board twin has the same method names on an unexported type. Reason: REQ-778 asks "is this id retired" and the allocators ask "what is the highest".
- **D-05** (DECIDE & STATE) **Absent versus unreadable.** A missing `do-work/archive/retired.md` changes nothing (no warning, empty records). A file that exists but cannot be read (symlink, not a regular file, read error) sets `RetiredReadError` in the CLI and makes `ReserveNextRequestID` return an error that names the file; the board's `nextRequestNumber` returns the same kind of error. Reason: the whole harm of this REQ is reusing an id, so an allocator that cannot read the retired list must refuse, not guess. `DiscoverRepository` also adds one `WarningMessages` line so other readers see it. Rejected: skip and report only, which is right for readers but wrong for an allocator.
- **D-06** (DECIDE & STATE) **The UR half is prose plus the parser.** No Go code allocates UR ids, and adding a UR allocator would be machinery the REQ does not ask for. `capture.md:78` names `do-work/archive/retired.md` as a UR source, and `HighestUserRequestNumber` is tested in the grammar test so a future allocator reads it. Reason: delete before you add; the REQ says "wherever UR ids are allocated or proposed", and the only place is the prose.
- **D-07** (DECIDE & STATE) **New test names (the builder uses exactly these).** CLI, in `internal/repositorymodel`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse`, `TestReserveNextRequestIDSkipsRetiredIDs`, `TestReserveNextRequestIDRefusesUnreadableRetiredFile`. Board, in `queue-kanban`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse`, `TestNextRequestNumberSkipsRetiredIDs`, `TestNextRequestNumberRefusesUnreadableRetiredFile`. The absent-file case is already pinned by the existing `TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces` and `TestNextRequestNumber` (neither fixture holds a `retired.md`); they must stay green.
- **D-08** (DECIDE & STATE) **Scope additions to `write_set`.** Two new parser files (`retired_records.go` in each module) and `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (its line 10 lists the allocator's sources). The two new grammar test files are already covered by the `*_test.go` entries.
- **D-09** (DECIDE & STATE) **Line numbers in the REQ text are stale.** The UR rule is the second half of `capture.md:78`, not line 81, and marker retention is the `REQ reservations` bullet on line 75, not line 79. The builder finds the sentence "For the next UR number, check ..." by its text, not by line number.

- **D-10** (DECIDE & STATE) (from the builder hand-back) A valid retired REQ can equal `math.MaxInt`. Both reservation loops return an exhaustion error when no greater `int` can be allocated, including after an exclusive-create collision on the last representable number. Both allocator tests cover exhaustion.
- **D-11** (DECIDE & STATE) (from the builder hand-back) The CLI records an inspection error for the retired file when it cannot enumerate the queue root or archive directory. Without that listing the snapshot cannot establish absence, so the allocator refuses before it opens the reservation store.
- **D-12** (DECIDE & STATE) (integrator) No `builder-work` timing event. `record-timing-event` ends the span when it is called; the hand-back landed at 22:57:12Z and the integrator started at 23:09:03Z, so recording it then would charge the builder with the wait.
- **D-13** (DECIDE & STATE) (integrator) The hand-back's `## Integration seams` repeats D-02 (anchor convention) from this REQ's own `## Decisions`. It is the same decision, not a new one, so it is not copied again.

- **D-14** (DECIDE & STATE) (integrator) Scope-drift read the backticked identifiers in `## Scope` (function names and the bare file name of the retired list) as declared paths and refused with `SCOPE-DECLARED-NOT-TOUCHED`. I removed only those backticks in `## Scope`; no file or wording changed.
- **D-15** (DECIDE & STATE) (integrator) Timing events only where `record-timing-event` runs at the moment the span ends: hand-back merge and heavy drain. The 160 s gate span is not recorded; its wall time is in `## Testing`.
<!-- D-XX counter: last used D-15. Next decision: D-16. -->

## Implementation Summary

**Files changed:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (created)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (created)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (created)
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (created)
- `skills/do-work-board/tools/queue-kanban/allocate.go` (modified)
- `skills/do-work-board/tools/queue-kanban/allocate_test.go` (modified)
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modified)
- `skills/do-work/actions/capture.md` (modified)

**What was done:** Each Go module now has a small `retired.md` parser for the D-01 line grammar (`ParseRetiredRecords` in `repositorymodel`, `parseRetiredRecords` in the board), with membership and highest-number methods for both REQ and UR ids (D-04). Both grammar tests embed one byte-identical fixture block, which the probe compares (D-03). `DiscoverRepository` reads the exact path `do-work/archive/retired.md` with the existing symlink-refusing read, and `ReserveNextRequestID` starts its maximum from the highest retired REQ number. The board's `nextRequestNumber` reads the same file through `os.OpenRoot` after its tree walk and does the same. An absent file changes nothing; a file that cannot be read as a regular file makes both allocators refuse before any reservation marker is created (D-05, D-11). Both reservation loops end with an exhaustion error instead of overflowing (D-10). `capture.md` line 78 names `retired.md` as a source for both the REQ and the UR sequence, and the board prime lists it among `next-req`'s sources.

Builder: GPT-6.2 Sol (high). RED commit `0e198abd`, GREEN commit `48845ad2`, merged as `57c4ac71`.

## Discovered Tasks

None (from the builder hand-back).

## Qualification

**Gate records:** `advance REQ-777 --diff-range 600059b9..57c4ac71` returned qualify `success` and scope-drift `success` (after D-14 removed backticks from identifiers in `## Scope`; the first pass refused with `SCOPE-DECLARED-NOT-TOUCHED` on function names).

**Requirement trace against `git diff 600059b9..57c4ac71` (10 project files, 546 insertions, 8 deletions):**
- **One grammar, one parser contract:** `repositorymodel/retired_records.go` holds the D-01 grammar comment and `ParseRetiredRecords` (regex `^- (REQ|UR)-([0-9]+)(?:[ \t]|$)`, trailing CR stripped, `strconv.Atoi` overflow skipped). The board's `retired_records.go` uses the same regex and loop and points to the CLI file for the grammar (D-03). Both test files hold the `retired-grammar-fixture` block; the probe compares them byte for byte.
- **CLI allocator:** `DiscoverRepository` reads the exact path `archive/retired.md` under the do-work root with `readContainedRegularFile` (symlink-refusing) and stores `Retired` / `RetiredReadError`. `ReserveNextRequestID` refuses on `RetiredReadError` before it opens the reservation store, then starts `highestNumber` at `Retired.HighestRequestNumber()`.
- **Board allocator:** `nextRequestNumber` calls `readRetiredRecords` after the tree walk and before the reservation loop; it refuses a non-regular file, a symlink (`Lstat` through `os.OpenRoot`) and a file that changes while it is read.
- **UR rule:** `capture.md:78` now names `UR-N` record lines in `do-work/archive/retired.md`; `HighestUserRequestNumber` exists in both parsers and is pinned in the grammar test (D-06).
- **Absent vs unreadable:** an absent file returns empty records in both modules; the existing absent-file tests (`TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces`, `TestNextRequestNumber`) stay in the probe. Unreadable refuses (D-05, D-11).
- **Grammar and anchor convention fixed for REQ-776 and REQ-778:** D-01, D-02 and D-04 in `## Decisions`; the parser ignores the anchor.
- **Prime:** `prime-do-kanban.md:10` lists `do-work/archive/retired.md` among `next-req`'s sources.

**Scope:** declared 10 files (`## Scope`, `write_set`); touched the same 10. No `VERSION`, `CHANGELOG`, lessons or `do-work/` path in the range. No debug output in the added lines (qualify reports none). The RED commit `0e198abd` holds only the four test files (319 insertions); the parsers did not exist there, so its focused runs could not compile, as the hand-back says.

## Testing

**Tests run:** `bash do-work/runs/work-2026-12-03-222020/helpers/gate.sh 57c4ac7182ecd315b9cc23fee481122bdf973c84 <log>` (runs `bash _dev/tests/maintainer-verify.sh` with stage reuse off in the detached checkout `.git/work-run-2026-12-03-222020/drain-head`), then `advance REQ-777 --gate-arg bash --gate-arg _dev/tests/maintainer-verify.sh --gate-exit-status 0 -- --probe-file do-work/runs/work-2026-12-03-222020/REQ-777-probe.sh` (green-gate recorded, focused probe `BLOCKED-PROBE-SUCCEEDED`).
**Result:** ✓ All passing at the merge `57c4ac71`: gate exit 0 in 160 s (1-minute load 4.83 at start, after a 30 s wait); the probe passed (3 named CLI tests, 3 named board tests, the two existing absent-file allocator tests, byte-identical fixture blocks, gofmt clean).

**Red-green validation (tdd: true, from the hand-back, checked against the commits):**
- RED commit `0e198abd` holds only the four test files; the parsers and snapshot fields did not exist, so the focused runs stopped at undefined symbols. With temporary API stubs (not committed): `repository_model_test.go:253: reserved request number = 11, want 51`, `repository_model_test.go:256: highest retired UR number = 0, want 20`, and `allocate_test.go:138: nextRequestNumber = 11, want 51`; both stubbed runs also created `REQ-001` when `retired.md` was a directory.
- GREEN commit `48845ad2`: the probe passed in 2.27 s; at the merge it passed again inside `advance`.

**New tests added:**
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse` (shared fixture block, LF and CRLF line endings).
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go`: `TestReserveNextRequestIDSkipsRetiredIDs` (REQ-051 and highest retired UR 20, exhaustion at `math.MaxInt`), `TestReserveNextRequestIDRefusesUnreadableRetiredFile` (`retired.md` is a directory: one warning, an error naming the path, no marker created).
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse` (same fixture block).
- `skills/do-work-board/tools/queue-kanban/allocate_test.go`: `TestNextRequestNumberSkipsRetiredIDs` (51, exhaustion at `math.MaxInt`), `TestNextRequestNumberRefusesUnreadableRetiredFile` (directory case). The symlink case is not pinned by a test in either module; the builder checked it by hand on the board (`next-req` returned a path-specific error and left no marker), and the CLI reuses the symlink-refusing `readContainedRegularFile`.

**Existing tests updated (cross-REQ impact):** none. The absent-file case stays pinned by `TestReserveNextRequestIDIsCollisionFreeAcrossEvidenceAndRaces` and `TestNextRequestNumber`, unchanged and in the probe.

**Heavy verification plan:**
- Range: `600059b9d8886adc4bf97b48b4b34ea532ba0714..57c4ac7182ecd315b9cc23fee481122bdf973c84` (10 changed paths, none uncovered)
- queue-kanban-javascript, queue-kanban-browser: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane <lane>` — the five board files matched subtree `skills/do-work-board/tools/queue-kanban`
- do-work-cli-integrations, updater, installer: the same argv with that lane — the four CLI files matched subtree `skills/do-work/tools/do-work-cli`
- staged-skills: the same argv — all 10 paths matched subtree `skills`

**Timing:** `handback-merge` recorded (11 s). No `builder-work` event (D-12). The gate span was not recorded: it ended at 23:12:53Z before I could call `record-timing-event`, and a later call would overstate it (D-15). The heavy drain records its event in the same shell call that ends the drain.

*Verified by work action*
