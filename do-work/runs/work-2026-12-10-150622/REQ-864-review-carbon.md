# REQ-864 review — gemini-4-carbon (effort high; provider reported gemini-4-carbon-high), blind, 2026-12-10

Delegate thread: "Review REQ-864 · Carbon · emit guard and fence scanner". Range reviewed: `19dd12c3..6f56e936`.

VERDICT: REQUEST-CHANGES — the guard checks only `filepath.Dir(emitPath)`, never the emit path itself.

Findings (reviewer's ratings):
- F1 MUST-FIX impact-user-visible: (1) `--emit <repositoryRoot>` (also with a trailing slash or a symlink to the root) writes `<parent>/<repo>.release-*/` and two dry-run temp folders, then fails with FINALIZATION-EMIT "is a directory" (exit 2, untyped). `--emit .` is refused with the wrong code. (2) A symlinked `--emit` file pointing into the repository succeeds, writes the manifest inside the repository, and `recover-finalization --discover` then refuses with FINALIZATION-DISCOVERY-AMBIGUOUS. Smallest fix: refuse `.`; `os.Lstat(emitPath)`; resolve an existing path and run it through the same `os.SameFile` ancestor walk; refuse any remaining symlink (dangling included) and any existing directory, all as FINALIZATION-AUTO-INPUT naming `--emit`, before `os.MkdirTemp`.
- F2 Minor impact-user-visible (pre-existing): `containedOrAbsolute` refuses a relative `..` emit path that points outside the repository.
- F3 Minor impact-negligible: tests omit a `..` subcase, an unfenced-plus-fenced pair, and a REQ-864 note in the test comment.

Checks: gofmt, go vet clean; focused tests PASS (23.6 s); `go test ./internal/publication/` PASS; a built-binary probe confirmed every refusal case listed in the request and reproduced F1; an outside emit finalized to `cleanup_complete` with the entry inserted above `## 0.344.0`.

Reviewer's Review block: Overall 77%, Requirements 85%, Code Quality 82%, Test Adequacy 80%, Scope 100%, Risk Low, Acceptance Partial.
