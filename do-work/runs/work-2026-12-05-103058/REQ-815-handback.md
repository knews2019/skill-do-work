## Commits

- RED `04a9f22beca988347d136f851d1f583dd095419e` — `[REQ-815] Reproduce index changes on refused deletions`
- GREEN and branch tip `465ddac472921249abda77459e10abfcdc1986f4` — `[REQ-815] Validate exact deletions before staging`
- Branch `worktree-agent-REQ-815-stage-exact-deletion-checks-before-staging` is clean and based on `b126b7c8`.

## Files

- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go` (modified) — shares a read-only literal deletion check across both modes, removes one cached entry on apply, and verifies the staged deletion.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers_test.go` (modified) — proves modified-file and tracked-directory refusals leave the cached diff empty.
- `docs/product-requirements/core-cli.md` (modified) — removes the Known gap line for REQ-815.

## Scope changes

The request already required the Known gap edit. The write set now includes that file. If sibling merges overlap in the document, remove only the REQ-815 gap line from the merged text. The coordinator owns `docs/product-requirements/areas.md` and release metadata.

## Red-green evidence

- `TestStageExactDeletionRefusesModifiedFile` — RED showed `first.txt` in the cached diff after refusal. GREEN passed.
- `TestStageExactDeletionRefusesTrackedDirectory` — RED showed both `tracked/first.txt` and `tracked/second.txt` in the cached diff after refusal. GREEN passed.
- RED probe exit 1. GREEN probe exit 0 with both PASS lines.

## Verification

- `bash do-work/runs/work-2026-12-05-103058/REQ-815-probe.sh` from the implementation worktree, using the probe's main-tree path — passed.
- `go test -count=1 ./internal/corehelpers/...` and `go vet ./internal/corehelpers/...` from the CLI module — passed.
- `DO_WORK_MAINTAINER_TIER=heavy bash _dev/tests/prescribed-shell-cases/stage-exact-deletion.sh` — two cases passed, including a literal filename that looks like pathspec magic.
- A CLI run against a stat-only worktree change exited 2 with `DELETION-STAGE-VERIFY-FAILED`. The index matched its original bytes.
- Quiet-grep audit passed, and the untracked probe passed a direct scanner check and `bash -n`.
- Reviewed the three-file diff and ran `git diff b126b7c8 --check` successfully.
- Route A. No pre-flight record is due. The last planning classifier phase was `agent judgment: implementation and summary`.

## Decisions

- D-01 fixed the two probe test names above.
- D-02 retained the existing finding codes and the already-staged success path. The shared precheck disables the worktree diff's implicit index refresh. Nonrecursive `git rm --cached` without force applies only the literal deletion and retains Git's staged-content safeguard.
- D-03 included the required Known gap edit and left the area status to the coordinator.

## Discovered Tasks

None.

## Proposed CHANGELOG entry

**Exact Deletion Checks Before Staging**

What changes for an installed copy — `stage-exact-deletion` refuses modified files and directories before the Git index changes.

## Proposed lesson

- Before using Git diff as a read-only worktree check, account for its default index refresh. Pair the check with a mutation that can only perform the intended index change after the check.
