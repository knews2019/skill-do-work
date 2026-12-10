# REQ-864 fix check (Sol, gpt-6.2-sol, high)

VERDICT: FIXED. No findings.

Repository root (absolute, trailing slash, `.`), a symlink to the root, and live and dangling symlinks into the repository all refuse with `FINALIZATION-AUTO-INPUT` before any release folder, planner scratch or manifest is written. Fresh and existing outside emit files finalize to `cleanup_complete`. Checks at 7b01d929 in a disposable clone: build, vet, focused finalization tests, an overlay run requiring a fresh emit path, gofmt.
