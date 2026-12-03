# Builder brief for REQ-777 (id allocators never reuse a retired REQ or UR id)

You build this request in your assigned worktree. The orchestrator merges, runs the repository gate, reviews, and releases. You need only plain shell, git and file edits.

- Operative name and branch: `worktree-agent-REQ-777-id-allocators-never-reuse-retired-ids`.
- Worktree (the ONLY tree you write, with the two exceptions below): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-777-id-allocators-never-reuse-retired-ids`. The coordinator creates it from main HEAD right before dispatch, with the branch checked out. Do not create it yourself.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-777-id-allocators-never-reuse-retired-ids.md`. Its Detailed Requirements, Red-Green Proof, Exploration, Scope and Decisions D-01 to D-09 are the contract. The verbatim source is `do-work/user-requests/UR-202/input.md` (section C3).
- Main-tree files you may write, by absolute path, never staged and never committed by you:
  1. Hand-back: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-777-handback.md`
  2. Progress log: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-777-progress.log`. Before and after any command you expect to take over a minute, append one line `<UTC> <phase> <command>`.
- Up to two other builders run in parallel in this run. Your sibling REQ-781 (cleanup lists stale run directories) may also edit `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` (its run-manifest model). Keep your edits to that file small and local (see Integration seams).

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`, `testing.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md` and `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, then `_dev/primes/prime-kanban-board.md`.
3. Lessons, by fixed-string grep (they were dropped for budget): `[family: paired-predicate-drift]` in `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` (two readers of one rule drift when each passes its own tests; use boundary fixtures that are not round numbers), `[family: exact-basename-authority]` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (read the exact path, never a prefix or glob).
4. The code: `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` lines 103-119 (snapshot), 147-260 (`DiscoverRepository`, special files by `relativeSlashPath` at line 209), 397-427 (`ReserveNextRequestID`), 592 (`readContainedRegularFile`); `skills/do-work-board/tools/queue-kanban/allocate.go` lines 44-93 (`nextRequestNumber`), 186-224 (number parsers); tests `repository_model_test.go` lines 14-27 and 182-229, `allocate_test.go` lines 18-48 and 50 onward.
5. `skills/do-work/actions/capture.md` line 78 (find "For the next UR number" by text).

## What to build (TDD: tests first)

The contract is fixed by the request's Decisions. Summary, with the exact grammar so you do not have to reopen it:

**`retired.md` grammar (D-01, D-02).** A record line starts at column 0 with `- `, and its first token is `REQ-<digits>` or `UR-<digits>` (upper case), followed by a space, a tab or the end of the line. The number is the digits' value (`REQ-050` and `REQ-50` are 50); a value that does not fit an `int` is skipped. Everything else is ignored: prose, blank lines, `## ` batch headings, indented or `* ` bullets, lower-case ids, `REQ-12abc`, a mention later in a line, `-REQ-9`. No fence handling. A trailing `\r` is stripped. Writers (REQ-776) emit `- REQ-123 <a id="req-123"></a> — <title> — `<path>` — <first What sentence>`; the parser reads the id only.

**Parser API (D-04).** `repositorymodel`: `type RetiredRecords struct{...}`, `func ParseRetiredRecords(text string) RetiredRecords`, methods `HasRequest(number int) bool`, `HasUserRequest(number int) bool`, `HighestRequestNumber() int`, `HighestUserRequestNumber() int` (0 when empty). Put it in `retired_records.go` with a doc comment that states the grammar above; that comment is the one place the grammar lives in code. The board twin in `retired_records.go` of `queue-kanban` has the same behaviour with unexported names (`parseRetiredRecords`, same method names) and a doc comment that points at the CLI twin by path.

**CLI wiring (D-05).** Add `Retired RetiredRecords` and `RetiredReadError string` to `RepositorySnapshot`. In `DiscoverRepository`, handle the exact relative path `archive/retired.md` (before the `REQ-`/`UR-` name tests) with `readContainedRegularFile`; a read error sets `RetiredReadError` and appends one `WarningMessages` line. `ReserveNextRequestID` takes `max(current highest, snapshot.Retired.HighestRequestNumber())` and, when `RetiredReadError != ""`, returns an error naming `do-work/archive/retired.md` before it creates any marker. An absent file changes nothing.

**Board wiring (D-05).** `nextRequestNumber` reads `<repoRoot>/do-work/archive/retired.md` after the walk: absent means nothing; a symlink, a non-regular file or a read error returns an error naming the file, before any marker is created; otherwise `highestNumberInUse` also takes the parsed highest REQ number.

**UR half (D-06).** No Go UR allocator. Edit the sentence "For the next UR number, check ..." in `skills/do-work/actions/capture.md` so the UR rule and the REQ rule both name `do-work/archive/retired.md` as a source (read the highest `REQ-N` / `UR-N` record line in it; skip it when absent). Keep it to one or two short sentences in the file's plain style. Also update line 10 of `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`.

### Test names (D-07: use exactly these)

CLI, `internal/repositorymodel`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse` (in `retired_records_test.go`), `TestReserveNextRequestIDSkipsRetiredIDs`, `TestReserveNextRequestIDRefusesUnreadableRetiredFile` (in `repository_model_test.go`).
Board, `queue-kanban`: `TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse` (in `retired_records_test.go`), `TestNextRequestNumberSkipsRetiredIDs`, `TestNextRequestNumberRefusesUnreadableRetiredFile` (in `allocate_test.go`).

**The shared fixture (D-03).** Both grammar tests embed the same block between two marker lines, exactly `// retired-grammar-fixture:begin` and `// retired-grammar-fixture:end`, byte-identical in both files (the probe compares them). The block holds the fixture as a `strings.Join` of interpreted-string lines (a raw string cannot hold the backticks) and the expectations. Use these lines, in this order, and name the two Go identifiers `retiredGrammarFixtureLines` and `retiredGrammarExpected`:

```
# Retired requests
(empty line)
Prose mentioning REQ-999 and UR-999 is ignored.
(empty line)
## Batch 2026-12-04 — commit 0123abc
(empty line)
- REQ-050 <a id="req-050"></a> — A title — `do-work/archive/UR-020/REQ-050-example.md` — The first sentence.
- REQ-7 <a id="req-7"></a> — Short spelling — `do-work/archive/UR-020/REQ-7-short.md` — Another sentence.
- UR-020 <a id="ur-020"></a> — A request title — `do-work/archive/UR-020/`
- UR-5
  - REQ-900 nested bullet is ignored
* REQ-901 star bullet is ignored
- see REQ-902 mentioned later in the line
- req-903 lower case is ignored
- REQ-12abc is not an id token
- UR-77x is not an id token
- REQ-99999999999999999999999 does not fit an int
-REQ-904 no space after the dash
```

Expected: request numbers `{7, 50}` (highest 50); user request numbers `{5, 20}` (highest 20); `HasRequest(900)`, `HasRequest(902)`, `HasRequest(999)`, `HasUserRequest(77)` all false. The test also runs the same text with `\r\n` line ends and with an empty string (all zero, nothing panics). Each of the two grammar tests names the failure it pins in its comment: a parser that counts a mention or a nested bullet would let REQ-778 mark a live dependency resolved, and a parser that misses a record would let an allocator reuse a retired id (the two modules drifting is the paired-predicate-drift lesson).

**Allocator tests.** RED case from the request, in a fixture: `do-work/archive/retired.md` listing `- REQ-050 ...` and `- UR-020 ...` (use the real record shape), one REQ file `do-work/queue/REQ-010-...` and a user request `do-work/user-requests/UR-005/input.md`, nothing else. Today both allocators return 11. GREEN: both return 51, and the CLI test asserts `snapshot.Retired.HighestUserRequestNumber() == 20`. The unreadable case makes `do-work/archive/retired.md` a directory (portable, no symlink skip); both allocators must return an error that names `retired.md` and must create no marker under `do-work/.req-reservations/`. The absent-file case is already covered by the existing allocator tests; they must still pass unchanged.

## Order of work

1. RED commit, tests only (the six tests, the shared fixture block in both grammar tests). They must fail by assertion or by a missing symbol you stub minimally; record the failure text. If a missing symbol stops compilation, add only an empty stub that lets the tests compile and fail on their checks, and say so.
2. GREEN commit: the two parsers, the CLI and board wiring, the `capture.md` sentence, the prime line.

## Rules

- Write only the files in the REQ's `## Scope` list. A needed file outside it goes under `## Scope changes` with the reason.
- Do not edit `VERSION`, any `CHANGELOG.md`, any lessons file, or any `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited.
- Commit by exact path (`git add <paths>`); never `git add -A` or `git commit -a`. Subjects start with `[REQ-777]`. End each message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Never push, merge, or run the repository gate `_dev/tests/maintainer-verify.sh` (the integrator runs it). Do not ask the user a question: an open choice becomes a decision (D-10 onward) in the hand-back.

## Verify in the worktree

1. `cd skills/do-work/tools/do-work-cli`: `gofmt -l internal/repositorymodel` prints nothing, `go vet ./internal/repositorymodel/...` is clean, `go test -count=1 ./internal/repositorymodel/...` passes. Because other packages read the snapshot, also run `go build ./...`.
2. `cd skills/do-work-board/tools/queue-kanban`: `gofmt -l .` prints nothing, `go vet .` is clean, `go test -count=1 .` passes (record the time; a browser lane that reports a skip without its environment variable is expected). A 30-second per-file budget that fails once under load is rerun once and both runs recorded.
3. From the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check`.
4. The GREEN probe: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-777-probe.sh`, run with your worktree as the current directory, prints `REQ-777 probe PASS (...)`. It fails at base by design: the new test files do not exist, so its first check stops it.
5. `git diff --stat main...HEAD` lists only files in the REQ's Scope; `git status --short` shows no stray file.
6. Walk the Red-Green Proof once by hand on a throwaway repo under `$TMPDIR`: a `do-work/` folder holding the fixture from the allocator tests (`archive/retired.md` with REQ-050 and UR-020, `queue/REQ-010-x.md`). From `skills/do-work-board/tools/queue-kanban` run `go run . next-req --repo-root <that folder>` and expect `51`; record it. The CLI allocator has no command, so its test is its proof.

## Hand-back headings (write to the hand-back file)

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — the RED failure text after commit 1, the pass after commit 2; the probe failing at base and passing at your tip.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in `git diff --stat`).
- `## Decisions` — D-10 onward (D-01 to D-09 are taken), each marked DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — title "Id Allocators Never Reuse a Retired REQ or UR Id" (check no earlier entry uses it), and a "What changes for an installed copy" paragraph: a new capture or `next-req` skips every REQ number listed in `do-work/archive/retired.md`, the capture rule counts retired UR numbers, an absent file changes nothing, and an unreadable file refuses the allocation; no installed repo has such a file until the retire command ships.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — what you read.

## Integration seams

| Seam | What you report |
| --- | --- |
| `repository_model.go` is shared with REQ-781 (its run-manifest model). Your changes: two snapshot fields, one special-file case in the walk, a few lines in `ReserveNextRequestID`. | The exact line ranges you changed in that file, so the integrator can resolve a textual conflict. |
| REQ-778 (readers) builds on your parser and snapshot fields. | The final exported names and signatures of `ParseRetiredRecords`, `RetiredRecords` methods, `RetiredReadError`. |
| REQ-776 (retire command) writes the file you define. | The grammar as the doc comment states it, and the anchor convention (D-02), copied into the hand-back verbatim. |
| The two parsers must not drift. | The result of the byte comparison the probe makes (`diff` of the two fixture blocks prints nothing). |
| `capture.md` is read by router-budget checks. | The `instruction-reading-volume.py` and `contract-regressions.sh` results. |

## Notes for the integrator (the builder does nothing about these)

- **Release:** the integrator writes `CHANGELOG.md`, its byte-identical mirror `skills/do-work/CHANGELOG.md` and `VERSION` (patch from the then-current version). Impact is `impact-rule-change`.
- **Pre-flight probe:** `do-work/runs/work-2026-12-03-222020/REQ-777-preflight-probe.sh` (existing allocator tests, green at main HEAD, about 2 s warm). **GREEN probe** (`-- --probe-file`): `do-work/runs/work-2026-12-03-222020/REQ-777-probe.sh`, about 30 s with a cold build; it asserts a PASS line for each named test.
- **Ship order:** REQ-777 and REQ-778 ship before REQ-776.

Your final message: under 2000 characters. State the branch tip hash, the files changed, the parser API names, the RED failure line, the verification results, and anything the integrator must decide.
