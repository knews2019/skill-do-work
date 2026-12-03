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
write_set: [skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go, skills/do-work/tools/do-work-cli/internal/repositorymodel/*_test.go, skills/do-work-board/tools/queue-kanban/allocate.go, skills/do-work-board/tools/queue-kanban/retired_records.go, skills/do-work-board/tools/queue-kanban/*_test.go, skills/do-work-board/tools/queue-kanban/prime-do-kanban.md, skills/do-work/actions/capture.md]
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

- [ ] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [ ] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [ ] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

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
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (create) — the `retired.md` line parser and its grammar comment; the grammar owner REQ-778 and REQ-776 reuse.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (create) — the shared-fixture grammar test.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (modify) — snapshot fields, `DiscoverRepository` read of `archive/retired.md`, `ReserveNextRequestID` highest-number scan.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` (modify) — the allocator RED/GREEN tests.
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (create) — the board's twin parser.
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (create) — the twin grammar test on the byte-identical fixture.
- `skills/do-work-board/tools/queue-kanban/allocate.go` (modify) — read the retired highest number in `nextRequestNumber`.
- `skills/do-work-board/tools/queue-kanban/allocate_test.go` (modify) — the board allocator tests.
- `skills/do-work/actions/capture.md` (modify) — line 78 names `do-work/archive/retired.md` as a source for REQ and UR numbers.
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` (modify) — line 10 names the new source.

**Acceptance criteria (restated from REQ):**
- [ ] One documented `retired.md` line grammar and one parser contract; the CLI parser and the board parser pass the same fixture with the same expectations.
- [ ] `ReserveNextRequestID` returns a number above the highest REQ number in `retired.md`.
- [ ] The board's `nextRequestNumber` returns a number above the highest REQ number in `retired.md`.
- [ ] The UR rule in `capture.md` names `retired.md`; the parser exposes the highest UR number so the rule is mechanical for later code.
- [ ] An absent `retired.md` changes nothing, and a present but unreadable one refuses the allocation instead of reusing an id.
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

<!-- D-XX counter: last used D-09. Next decision: D-10. -->
