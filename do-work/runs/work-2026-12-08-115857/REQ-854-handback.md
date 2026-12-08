Branch: worktree-agent-REQ-854-delete-uncalled-highest-number-helpers
Tip commit: a8b447c4a6fe5fea69d60350d420dc44c5c51277

## Files

- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records.go` (modified): deleted `HighestRequestNumber` and `HighestUserRequestNumber`.
- `skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go` (modified): removed tests for the deleted helpers, dropped `highestRequest` and `highestUserRequest` from `retiredGrammarExpected`, and checked `len(records.IDKeys()) != 0` on empty input.
- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go` (modified): replaced the `HighestRequestNumber`/`HighestUserRequestNumber` assertion in `TestRetireMixedAliasesPreservePhysicalPaths` with `slices.Equal(records.IDKeys(), []string{"REQ-2", "REQ-901", "UR-5"})`.
- `skills/do-work-board/tools/queue-kanban/retired_records.go` (modified): deleted `HighestUserRequestNumber` and kept `HighestRequestNumber`.
- `skills/do-work-board/tools/queue-kanban/retired_records_test.go` (modified): removed `HighestUserRequestNumber` assertions, dropped `highestRequest` and `highestUserRequest` from `retiredGrammarExpected` to stay byte-identical with the CLI twin fixture, kept `HighestRequestNumber` checked via `slices.Max(retiredGrammarExpected.requestNumbers)`, and checked `len(records.userRequestNumbers) != 0` on empty input.

## Tests

- `grep -rn "HighestUserRequestNumber\|HighestRequestNumber" '--include=*.go' skills | grep -v _test.go` → passed (exit 0; returned only `skills/do-work-board/tools/queue-kanban/retired_records.go:70-71` and its call in `skills/do-work-board/tools/queue-kanban/allocate.go:60`).
- `cd skills/do-work/tools/do-work-cli && go build ./... && go vet ./... && go test -v ./internal/repositorymodel/ && go test -v -run TestRetireMixedAliasesPreservePhysicalPaths ./internal/cleanup/` → passed (exit 0; `internal/repositorymodel` 0.824s, `TestRetireMixedAliasesPreservePhysicalPaths` 1.525s).
- `cd skills/do-work-board/tools/queue-kanban && go build ./... && go vet ./... && go test -v -run 'Retired|Highest|Allocate' .` → passed (exit 0; 0.607s, 3 heavy-only JS probes skipped by design).
- `cd skills/do-work/tools/do-work-cli && go test -run '^$' ./...` → passed (exit 0; all CLI test packages compiled cleanly).
- `diff -u <(sed -n '/^\/\/ retired-grammar-fixture:begin$/,/^\/\/ retired-grammar-fixture:end$/p' skills/do-work/tools/do-work-cli/internal/repositorymodel/retired_records_test.go) <(sed -n '/^\/\/ retired-grammar-fixture:begin$/,/^\/\/ retired-grammar-fixture:end$/p' skills/do-work-board/tools/queue-kanban/retired_records_test.go)` → passed (exit 0; byte-identical).

Focused tests passed on first try: yes

## Decisions

- **D-01 (`DECIDE & STATE`):** Updated `skills/do-work/tools/do-work-cli/internal/cleanup/retire_standalone_test.go`, which sits outside the request's `write_set`, because `TestRetireMixedAliasesPreservePhysicalPaths` called the deleted `HighestRequestNumber` and `HighestUserRequestNumber` methods. Replaced that check with `slices.Equal(records.IDKeys(), []string{"REQ-2", "REQ-901", "UR-5"})` so the test still verifies every retired ID parsed from `retired.md`.
- **D-02 (`DECIDE & STATE`):** Removed both `highestRequest` and `highestUserRequest` from `retiredGrammarExpected` in both `retired_records_test.go` files so the shared `// retired-grammar-fixture:begin`..`:end` twin block stays byte-identical (checked by `_dev/tests/contracts/core-checks.sh`) without leaving an unused field in `do-work-cli`. The board test still verifies `HighestRequestNumber()` using `slices.Max(retiredGrammarExpected.requestNumbers)`, and both empty subtests check that no IDs were parsed.
- **D-03 (`DECIDE & STATE`):** Made no board version bump and committed no compiled binary, following `_dev/primes/prime-kanban-board.md` (board versioning is folded into the skill release owned by the coordinator, and build outputs are gitignored).

## Discovered Tasks

None.

## Lessons read

- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`
- `skills/do-work-board/tools/queue-kanban/lessons-do-kanban.md`

## Checks

1. Planned before coding: yes, mapped all production and test callers plus the twin-fixture parity check before editing.
2. Stayed inside request scope: yes, changed only the three deleted helpers and their direct test callers (D-01 documents the one test file outside `write_set`).
3. Ran `git diff --stat main...HEAD`, re-read every changed file in full, and confirmed no debug output, no unfinished markers, and a clean `git status --short` in the worktree.
