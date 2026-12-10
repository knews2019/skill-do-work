# REQ-865 fix check (blind, read only)

Repository `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2`. READ ONLY: change no file and no git state; start no subagents; ask no questions. Do not read `do-work/runs/`, `do-work/working/` or `do-work/archive/` except this file. Other work lands in this checkout: read the change with `git diff e9f6fbf9..df4058cd` and files with `git show df4058cd:<path>`. For tests make a disposable clone: `T=$(mktemp -d) && git clone -q /Users/t2/Desktop/e1-experimental-repos/skill-do-work2 "$T/r" && git -C "$T/r" checkout -q --detach df4058cd`; from `skills/do-work/tools/do-work-cli` run `go test -p 1 ./internal/cleanup/ -run 'Retire|Cleanup|Committed'`; never run `_dev/tests/maintainer-verify.sh`; delete the temp folder at the end.

Check ONLY whether these two earlier blocking findings are fixed, and whether the fix itself introduces a new defect that shows wrong behaviour, data loss or a broken entry path:

1. F1: after a landed commit with a failed post-commit check, retire labelled a deletion `applied` and cleanup labelled a move `applied` while the source still existed (reproduced with a pre-commit hook running `git restore --source=HEAD --staged --worktree -- <source>`). Expected now: `applied` only when the postcondition holds; otherwise not applied and named in the single warning.
2. F2: `cleanup --commit` returned `findings`, exit 1, when its only finding was `CLEANUP-COMMIT-WARNING`. Expected now: `success`, exit 0, pinned through the CLI handler.

Final message, under 3000 characters: first line `VERDICT: FIXED` or `VERDICT: NOT-FIXED` (NOT-FIXED only for a supported must-fix), then `### Findings` (or None) with `path:line` evidence, then `### Checks I ran` with exact commands and results.
