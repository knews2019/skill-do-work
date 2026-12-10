# REQ-865 fix check (Sol, gpt-6.2-sol, high, blind, range e9f6fbf9..df4058cd)

VERDICT: NOT-FIXED (one remaining F1 case).

- F1 remains open for cleanup: the move check only looks for the destination on disk. A pre-commit hook running `git rm --cached -- do-work/archive/REQ-211-done.md` makes the commit delete the source and omit the destination; cleanup still reports `applied move` and its warning does not name the move. The destination check must verify the landed commit contains the archive file. `cleanup_apply.go:268`.
- The original restored-source cases (retire and cleanup) and F2 (lone `CLEANUP-COMMIT-WARNING` gives `success`, exit 0, through the CLI) pass. `retire_test.go:657`, `cleanup_apply_test.go:666`, `cleanup_apply_test.go:691`.

Checks: `git diff e9f6fbf9..df4058cd`; focused `Retire|Cleanup|Committed` tests pass in a clone at `df4058cd`; built CLI run against a fixture with the hook above: exit 0, `applied move`, `git show --name-status HEAD` shows only the source deletion.
