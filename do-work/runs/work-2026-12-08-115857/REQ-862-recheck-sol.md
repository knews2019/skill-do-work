VERDICT: NEW-MUST-FIX

C1 still recommends reverting another session’s commit when that commit lands before an ordinary pre-commit reset hook runs.

### C1

**Fixed for the isolated reset and stash cases.** In the focused Go run below, all six reset, repeated-reset, and stash cases returned the correct commit SHA and `git revert` target on `3fb3ab00`. On `c218798e`, both helpers returned the parent SHA. The finalization probes likewise recorded the parent on `c218798e` and the actual primary commit on `3fb3ab00`. The expanded same-message tests passed on both revisions.

### C2

**Fixed.** `TestRefusedIndexStepLeavesWholeIndexUntouched` passed through both helpers on `3fb3ab00` and failed through both on `c218798e`. A stronger probe deleted the snapshot’s worktree copy and captured the index immediately before reconciliation. On `3fb3ab00` the index was byte-identical after refusal and still held the snapshot. On `c218798e` the index shrank from 219 to 147 bytes and lost the staged entry.

### New findings

**MUST-FIX**

- **C1 remains incomplete with a concurrent commit** (`impact-critical`). I placed an ordinary commit of an unrelated file after the helper read HEAD and before it launched `git commit --only`. The reset hook emitted a tagged reflog entry for the competing commit. That SHA passes the ancestry filter because it is newer than the recorded HEAD. Both helpers returned `git revert` for the competing commit. Finalization also persisted it as the primary commit and offered it for revert. In the fixed finalization fixture, the reported SHA was `1fd0cecb` and the actual primary was `d997d3d4`. This also reproduced on `c218798e` and remains part of the wrong-target defect C1 is meant to fix.

**Minor (report-only)**

- **The combined index command has a lower ceiling for large mixed batches** (`impact-user-visible`). On macOS, 2,000 and 6,000 mixed paths passed. A batch of 7,200 longer paths used 1,101,600 argument bytes and hit `E2BIG` with the index byte-identical. The path-only scan and both commands used by `c218798e` completed for that same batch.

### Checks I ran

- `go build ./...` passed.
- `go test -p 1 ./internal/gittransaction/ ./internal/cleanup/ ./internal/toolboxcommands/` passed after I added the board and toolbox files missing from my first export.
- `go test -p 1 ./internal/finalization/` passed.
- `go test -p 1 -count=1 -v -run 'Test(FormatterHookReflogEntryIsNotTheOwnCommit|RefusedIndexStepLeavesWholeIndexUntouched|OwnCommitIdSurvivesSameMessageForeignCommit|ReviewFix)' ./internal/gittransaction/ ./internal/finalization/` reproduced the concurrent failure on both revisions and the isolated C1 and C2 failures on the parent. Plain renames and renames after a merge passed through both helpers.
- `python3 "$T"/review-index.py` verified removals with leading dashes, spaces, commas, Unicode, and `./` prefixes, both directions of file/directory replacement, executable, symlink, and gitlink modes, and the argument limit above.

I removed the private exports after testing.
