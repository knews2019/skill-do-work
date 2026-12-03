# REQ-777 hand-back

Both REQ allocators reserve 51 when the highest live REQ is 010 and the retired file lists REQ-050. Capture also counts retired UR numbers, so the fixture's UR-020 sets its next UR to 021. The branch is ready for integration.

## Commits

- RED: 0e198abdb69bf6c7d8ca39a7b7a28c08c0b46fa6 — [REQ-777] Pin retired records and allocator behavior
- GREEN: 48845ad218a09d1c53535842104107e184e1d58f — [REQ-777] Include retired IDs in allocation

## Files

- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go` — Load the exact retired path into the snapshot and use it to set the REQ allocation floor. Report read failures before reserving.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model_test.go` — Pin the retired REQ and UR values, number exhaustion, and refusal without a marker.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` — Own the grammar and expose membership and maximum numbers for both ID sequences.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` — Pin the grammar with the shared fixture and line-ending checks.
- `skills/do-work-board/tools/queue-kanban/allocate.go` — Read the retired file after tree enumeration and include its highest REQ number before reserving.
- `skills/do-work-board/tools/queue-kanban/allocate_test.go` — Pin the allocation result, number exhaustion, and refusal without a marker.
- `skills/do-work-board/tools/queue-kanban/retired_records.go` — Parse the same grammar in the standalone board module.
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` — Run the byte-identical grammar fixture against the board parser.
- `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md` — List the retired file among the sources for `next-req`.
- `skills/do-work/actions/capture.md` — Count retired records in each sequence and state what to do when the file is absent or unreadable.

## Scope changes

None.

## Red-green evidence

- At base `b65c4aeddd9d7c6eb9fd1fbaeb0cf9f0a4a661c2`, `REQ-777-probe.sh` exited 1 with `cat: skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go: No such file or directory`.
- The RED commit contains four test files. Its focused runs stopped at undefined parser symbols and missing snapshot fields, as expected. Uncommitted stubs supplied only the API and empty results for a second run.
- CLI RED, 0.61s with stubs: `repository_model_test.go:253: reserved request number = 11, want 51` and `repository_model_test.go:256: highest retired UR number = 0, want 20`.
- Board RED, 1.50s with stubs: `allocate_test.go:138: nextRequestNumber = 11, want 51`.
- Both stubbed RED runs also missed fixture records and created `REQ-001` when `retired.md` was a directory.
- The GREEN tip printed `REQ-777 probe PASS (3 CLI tests, 3 board tests, fixture blocks identical)` in 2.27s. The probe also ran both existing absent-file allocator tests.

## Verification

Go version `go1.27.4 darwin/arm64`. All times are elapsed. No verification lane needed a retry.

| Command | Result | Time |
| --- | --- | --- |
| CLI `gofmt -l internal/repositorymodel` | Empty output | <0.01s |
| CLI `go vet ./internal/repositorymodel/...` | Exit 0 | 0.11s |
| CLI `go test -count=1 ./internal/repositorymodel/...` | PASS | 0.80s |
| CLI `go build ./...` | Exit 0 | 1.72s |
| Board `gofmt -l .` | Empty output | 0.03s |
| Board `go vet .` | Exit 0 | 0.36s |
| Board `go test -count=1 .` | PASS | 81.01s |
| Board `go test -count=1 -v -run '^TestBrowserBehaviorPageFragmentOpensAndFollowsThePage$' .` | Expected heavy-only skip without `QUEUE_KANBAN_BROWSER_PROBES=on` | 1.58s |
| `bash _dev/tests/contract-regressions.sh` | PASS. Each timed contract file was below its 30s limit. | 27.62s |
| `bash _dev/tests/shipped-package-reference-contract.sh` | PASS | 2.93s |
| `python3 _dev/tests/instruction-reading-volume.py` | Exit 0. Preservation replay accounted for every original procedure line. | 2.57s |
| `bash _dev/tests/quiet-grep-pipeline-audit.sh` | PASS | 1.93s |
| `git diff --check` and `git diff --check main...HEAD` | Exit 0, empty output | <1s |
| Board `go run . next-req --repo-root <TMPDIR fixture>` | Printed `51` and created `REQ-051`. A second fixture with symlinked `retired.md` returned a path-specific error and left no reservation directory. | 1.49s total |

## P-A-U

- PLAN — Use both existing allocation entry points and add the retired file to each maximum. Pin the grammar and refusal through tests before implementing.
- APPLY — Commit the four test files first, then replace the temporary stubs with the parsers, update both allocators, and amend the two prose sources.
- UNIFY — Reviewed the ten scoped files for their changes listed above. `git diff --stat main...HEAD` showed those ten files, with 546 insertions and 8 deletions. `git status --short` was empty.

## Decisions

- D-10 (DECIDE & STATE) — A valid retired REQ can equal `math.MaxInt`. Both reservation loops return an exhaustion error when no greater `int` can be allocated, including after an exclusive-create collision on the last representable number. Both allocator tests cover exhaustion.
- D-11 (DECIDE & STATE) — The CLI records an inspection error for the retired file when it cannot enumerate the queue root or archive directory. Without that listing the snapshot cannot establish absence, so the allocator refuses before it opens the reservation store.

## Discovered Tasks

None.

## Integration seams

- REQ-781 (stale run directories) and this change both touch `skills/do-work/tools/do-work-cli/internal/repositorymodel/repository_model.go`. REQ-777 changes lines 10 (import), 25–26 (path constant), 122–123 (snapshot fields), 180 and 183–187 (inspection errors), 197–209 (exact retired-file read), 425–429 (reservation refusal and maximum), 448–449 and 466 (exhaustion).
- REQ-778 (archive readers) can use `type RetiredRecords struct { … }`, `ParseRetiredRecords(text string) RetiredRecords`, `HasRequest(number int) bool`, `HasUserRequest(number int) bool`, `HighestRequestNumber() int`, and `HighestUserRequestNumber() int` in `repositorymodel`. Snapshot fields are `Retired RetiredRecords` and `RetiredReadError string`. The board uses `parseRetiredRecords(text string) retiredRecords` and the same method names.
- REQ-776 (retire command) owns the writer. Ship the allocator and reader changes before the writer.

```go
// ParseRetiredRecords reads only IDs from retired.md. A record line starts with
// "- " at column 0, immediately followed by an uppercase REQ- or UR- and
// one or more ASCII digits, then a space, a tab, or the end of the line. Leading
// zeros do not change the number, and values that do not fit an int are skipped.
// A trailing '\r' is stripped. All other lines are ignored, including batch
// headings, prose, nested bullets, and mentions outside the first token. Code
// fences do not affect parsing.
```

- **D-02** (DECIDE & STATE) **Anchor convention for REQ-776's links.** Each record line carries `<a id="LOWERCASE-ID"></a>` right after the id, where `LOWERCASE-ID` is the id token as written, lower-cased (`req-123`, `ur-45`, `req-050`). A link is `<relative path to do-work/archive/retired.md>#req-123`. The parser ignores the anchor, so a missing anchor never changes an id. Reason: GitHub gives list items no anchor of their own; an explicit element is the smallest thing that does.

- Diffing the two marked fixture blocks printed nothing and exited 0. The GREEN probe independently reported the blocks identical.
- The capture prose passed both `instruction-reading-volume.py` and `contract-regressions.sh`. No open decision remains for integration.

## Proposed CHANGELOG entry

### Id Allocators Never Reuse a Retired REQ or UR Id

**What changes for an installed copy.** A new capture or `next-req` skips every REQ number listed in `do-work/archive/retired.md`, and capture also counts the retired UR numbers. Allocation uses the existing sources when the file is absent and stops if the file is unreadable. Installed repositories get this file when the retire command ships.

## Proposed lesson

- [family: paired-predicate-drift] When separate installed Go modules implement the same persisted grammar, compare the marked fixture text and expectations byte for byte and run both tests. Each module keeps a self-contained test while the probe catches one-sided fixture edits.

## Lessons read

- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md` — `[family: paired-predicate-drift]`.
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` — `[family: exact-basename-authority]` and Package direction.
- `_dev/primes/lessons-kanban-board.md` — `[family: exact-basename-authority]`.
