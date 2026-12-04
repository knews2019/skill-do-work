## Review: REQ-783 (test binaries remove their CLI temp folders)

**Approve** — All three test packages remove their shared temp folders on pass, failure, and setup error.
Route B | `4aca8b59` (`f4d33acc..4aca8b59`, 4 `_test.go` files, +361/-7)

### What's built
- `lifecycleadvance`, `nextselection`, and `finalization` now remove their shared CLI build folders and lazy fixture templates after `m.Run()`.
- Each package adds a subprocess test that re-runs its test binary in a private `TMPDIR` and asserts zero leftover entries.

### Checks (a)–(d), anti-bloat, and sweep
- **(a) Teardown:** Every shared temp folder in the three packages is recorded right after `os.MkdirTemp`, before any fallible step, and removed in `TestMain` after `m.Run()` for any exit status. `finalization`'s `TestMain` also removes its primary template on setup failure before `m.Run()` (`finalization_commands_test.go:165,175`).
- **(b) Registry (D-05):** `registerFinalizationTempRoot` has three callers (CLI builder, two lazy templates) and only appends. `lazyFinalizationTempRoots` is called only in `TestMain` after `m.Run()` (`finalization_commands_test.go:179`). No test loses an active folder.
- **(c) Module audit:** Every non-`t.TempDir()` test `os.MkdirTemp` in `do-work-cli` has an exit owner: the five roots above, `suiteinstall`'s CLI folder, `publication`'s template parent, and `finalization`'s primary template. Other test `CreateTemp` and `go build` calls use `t.TempDir()`. Other test `sync.Once` uses allocate no folders.
- **(d) RED proof and acceptance:** At `f437e65a`, all four `TestFinalizationSharedTempDirCleanup` rows failed with leaked folders. At `4aca8b59`, all eight cleanup rows, `-race`, three existing CLI tests, `go vet`, and `gofmt` passed with zero residue. Ordinary runs run `TestAdvanceCLIBinaryTempDirCleanup` (0.71s) and skip both heavy parents.
- **Anti-bloat and D-06:** Zero extra files, options, or decorative tests. Unnamed helpers are minimal and earned (`registerFinalizationTempRoot`, `lazyFinalizationTempRoots`, `requireUnderPrivateRoot`, three child runners). Keeping ~30 lines of child-run logic local per package (D-06) is acceptable and avoids a fifth file outside Scope.
- **Restatement sweep:** Searched `skills/` and `_dev/primes/`. No shipped prose restates test temp-folder cleanup in a stale way.

## Review

**Overall: 100%** | 2026-12-04T02:35:48Z
**Verdict:** Approve

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 100% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings:** None
**Minor findings:** None
**Acceptance:** Pass — Implementation and integration verified: 8 cleanup rows, `-race`, existing CLI tests, and RED proof confirmed with zero residue.
**Restatement sweep:** nothing redefined
**Suggested testing:** 0 items
**Follow-ups created:** None (0 findings report only)

*Reviewed by review-work action*
