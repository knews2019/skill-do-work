---
id: REQ-910
title: 'Raise the minimum Go version of the CLI from 1.24 to 1.25'
status: completed
created_at: 2026-12-25T18:17:31Z
user_request: UR-255
domain: backend
prime_files: [skills/do-work/tools/do-work-cli/prime-do-work-cli.md, _dev/primes/prime-releases.md]
tdd: false
maintenance: true
impact: impact-user-visible
effort_estimate: effort-substantive
suggested_spec: refactor
batch: slop-audit-2026-12-25
required_lessons: [_dev/primes/lessons-releases.md]
claimed_at: 2026-12-26T19:51:18Z
route: A
estimate:
  p50_active_minutes: 45
  confidence: medium
  calculated_at: 2026-12-26T19:51:19Z
  basis:
    - Route A
    - 30-file write set
    - 6 acceptance criteria
    - cross-route regression gates
dispatch_at: 2026-12-26T19:51:19Z
builder_handback_at: 2026-12-26T20:04:23Z
integration_at: 2026-12-26T20:04:24Z
review_at: 2026-12-26T20:21:31Z
commit: ca7bfb3c4561ffba7bc7b54a21b62d66a147c588
heavy_verified_at: 2026-12-26T20:59:07Z
heavy_verified_revision: eda52821bc394c0e1979649fecb869757d1cb60f
completed_at: 2026-12-26T20:59:38Z
release_at: 2026-12-26T20:59:38Z
---
# Raise the minimum Go version of the CLI from 1.24 to 1.25
## What
The package `internal/rootedfs` copies file functions that Go has had since version 1.25. Raise the minimum version, use the functions of Go, and delete the copy.

## Why
The board already needs Go 1.26, so almost no computer gains from the copy. A computer with an older Go uses the ready-made program from GitHub. The user agreed on 2026-12-25.

## Detailed Requirements
- Set `go 1.25.0` in the `go.mod` of `do-work-cli` and the matching version check in `do-work-cli.sh`.
- Replace every call of `rootedfs` with the method of `os.Root` and delete the package.
- Three tests expect a refusal when a parent folder is swapped during a write: `TestDownloadAtomicParentSwapCannotOverwriteOutsideTarget`, `TestArchiveFetchParentSwapCannotRedirectRegularReplacement` and `TestPrivateCopyParentSwapCannotRedirectPublicationOrCleanup`. With the functions of Go the write succeeds and lands in the folder that was opened first, never outside. Change the tests to prove exactly that.
- Update the Go version in the README, in `docs/product-requirements/core-cli.md` and in the tests `do-work-cli-launcher-behavior.sh` and `session-start-hook-behavior.sh`.

## Red-Green Proof
**RED prompt/case:** `grep "^go " skills/do-work/tools/do-work-cli/go.mod` and `ls skills/do-work/tools/do-work-cli/internal/rootedfs`

**Why RED now:** They show `go 1.24.0` and the copied package.

**GREEN when:** They show `go 1.25.0` and no such folder. With a fake Go 1.24 the launcher uses the ready-made program, and without one it says which version it needs. `go vet ./...` and all tests pass.

**Validation:** Inferred during capture from the acceptance check in the request

## Constraints
- The ready-made programs exist on GitHub for the pushed releases, the newest is v0.355.3 of 2026-12-24 (checked on 2026-12-25). Before the release, check that the release job still publishes them.
- The changelog entry names the new minimum version.
- Batch: one release per REQ, so each cut can be refused or reverted alone. The changelog entry says what is gone and which version still has it.
- Batch: change the matching rule in `docs/product-requirements/` in the same commit when a cut removes what it promises.
- Batch: move a test that proves a race, a link refusal or byte-exact writing to the direct command. Do not drop it.
- Batch: when this REQ is done, `go build ./...` passes in both modules, the full gate of this repository is green, and an update from the previous release works in a scratch project, where `just do-work-cleanup` still runs. What `capture`, `run`, `clarify`, `commit`, `cleanup`, `bkb`, `ai-report`, `narrate` and the board views do for the user does not change, unless a requirement above says so.
- Batch: pushing and publishing stay with the user.

## Dependencies
None.

## Builder Guidance
Firm. Two reviewers made the change in a copy: it built, and only the three named tests failed. File and line numbers come from v0.355.3 unless the text says otherwise, so search by name.

## Required Lessons — Dropped for Budget
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (10,000 tokens): its area matches, but the satellite is only partly slugged and alone exceeds the 2,000 token budget. Search it by keyword.

## Finding Provenance
- **Finding:** T6, source: `do-work/inbox/2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`, no severity given
- **Verbatim claim:** "`rootedfs`, a copy of Go 1.25 functions | 243 | **Yes needed:** drops Go 1.24. Check first that the release binaries are published"
- **Verdict:** Accept
- **Evidence:** v0.360.0: `go.mod` says `go 1.24.0`, the board says `go 1.26`, and `internal/rootedfs` is still there.
- **Surface-cost:** N/A, a direct repair or deletion
- **Queue check:** REQ-898 (smaller record code) uses `rootedfs.ReadFile` in new places, so search for all calls again. No queued request changes the Go version.

## Assets
- `do-work/user-requests/UR-255/assets/REQ-910-audit-notes.md`: where each part is, what breaks, and what the two reviewers corrected. Read the matching section before each cut.

## Full Context
See `do-work/user-requests/UR-255/input.md` for the complete input.

## AI Execution State (P-A-U Loop)
- [x] **[PLAN]:** (Agent: Read listed `prime_files` and agent rules. Write brief technical approach here. Do not write code yet.)
- [x] **[APPLY]:** (Agent: Code written exactly as planned. Scope strictly limited to planned files.)
- [x] **[UNIFY]:** (Agent: Run `git diff --stat` and review every changed file. Run native project linters. Verify no debug artifacts in diff. List each file you verified and what you checked.)

*Source: the answers of the user on 2026-12-25 to the findings that UR-254 held back, finding T6 in `2026-12-25_do-work-upstream-suggestion-shrink-small-leftovers.md`*

## Implementation Summary

**Files changed:**
- `README.md` (modified)
- `_dev/tests/do-work-cli-launcher-behavior.sh` (modified)
- `_dev/tests/session-start-hook-behavior.sh` (modified)
- `docs/product-requirements/core-cli.md` (modified)
- `skills/do-work/actions/version.md` (modified)
- `skills/do-work/hooks/session-start.sh` (modified)
- `skills/do-work/tools/do-work-cli.sh` (modified)
- `skills/do-work/tools/do-work-cli/go.mod` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_apply.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/gittransaction/git_transaction_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/publication_commands.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/publication/reservations.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/rootedfs/rooted_fs.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/rootedfs/rooted_fs_test.go` (deleted)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/mutation.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/mutation_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/periodic_check.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_feedback.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_generate.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_generate_test.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_gallery_page.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_image.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_organize.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion_worktree.go` (modified)
- `skills/do-work/tools/do-work-cli/internal/toolboxcommands/report_second_opinion_worktree_test.go` (modified)
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md` (modified)
- `skills/do-work/tools/install-do-work-suite.sh` (modified)
- `skills/do-work/tools/prime-do-work-update.md` (modified)

**What was done:** The command line tool needs Go 1.25.0 or newer to build itself. The copied file functions are gone and Go's own functions are used.

## Decisions

D-01. Removed the retry for a missing temporary tool path. [Go 1.25.0 builtTool](https://github.com/golang/go/blob/go1.25.0/src/cmd/go/internal/tool/tool.go#L261-L282) selects the cached executable on the first `-n` call (Go issue 72824). The launcher now asks once.  
Value: Computers with recent Go build locally. Older versions use the checked binary.  
Risk: An offline Go 1.24 machine needs a cached copy for that release or a reachable mirror.

D-02. REQ-908 removed the old archive test hook, so the HTTP fixture swaps the parent after staging begins. REQ-896 removed the screenshot copy command. Its test now exercises the current private file writer through the replacement callback. No retired command or production hook was restored.  
Value: A parent rename no longer stops publication or redirects it to the new path.  
Risk: A successful write can be found in the moved directory.

D-03. [Go 1.25.0 nested roots](https://github.com/golang/go/blob/go1.25.0/src/os/root_unix.go#L58-L74) can retain a relative name. Reopening that name from the working directory broke gallery validation. The same ancestor checks now run on the supplied handle. No publication helpers were merged.

D-04. Moved escaping rename, link collision, directory escape and linked sibling removal coverage to callers. Go owns the exact moment after enumeration and exposes no callback there. The checkout test verifies removal of the link and survival of its sibling. [Go’s removal implementation](https://github.com/golang/go/blob/go1.25.0/src/os/removeall_at.go#L84-L110) passes the listing descriptor into recursion. Dropped tests specific to the backport’s name resolution and basic standard library behavior.

## Discovered Tasks

- impact-negligible — The update prime still describes a timestamp-based launcher check. The launcher uses the Go build cache. This is separate from changing the minimum version. → report only

## Qualification

Passed. The typed check is satisfied. `go.mod` and the launcher both say 1.25.0, the package `internal/rootedfs` is gone, and no Go file names it.

The three swap tests prove both parts now: the write lands in the folder that was opened first, and the outside folder stays untouched. The builder moved the other useful proofs of the removed package to tests of its callers. With a nested folder, newer Go gives a relative name, which broke the check of the report gallery. The builder found that with a test and repaired it.

The retry for the temporary path of `go tool -n` is gone, because Go 1.25.0 prints the cached path at once.

The coordinator read the whole diff and joined the branch with `main` in `prescribed-shell-primitives.md`, where REQ-903 had removed the paragraph with the version. After the join `go vet`, the tests of the five changed packages, the launcher test, `audit-lockins.sh` and `shipped-package-reference-contract.sh` passed.

## Testing

**Tests run:**
- Repository gate `bash _dev/tests/maintainer-verify.sh` on `eda52821b`, which contains the last merge of this request: exit 0, 345 s.
- Focused: `go build` and `go vet` in both modules, `go test -p 2` for the five changed packages, again after the join with `main`; `do-work-cli-launcher-behavior.sh`, `session-start-hook-behavior.sh`, `audit-lockins.sh`, `shipped-package-reference-contract.sh` (exit 0)
- With a fake Go 1.24.99 the launcher uses the ready-made program, or says that it needs 1.25.0. No real Go 1.24 or 1.25 was installed.

**Result:** ✓ All passing

**Red-green validation:** `grep "^go " go.mod` and `ls internal/rootedfs`: ✗ `go 1.24.0` and two files → ✓ `go 1.25.0` and no such folder.

**New tests added:** `TestDownloadAtomicRefusesTargetCreatedDuringTransfer`, `TestRollbackCannotQuarantineThroughAnEscapingLink`, `TestRootedMkdirRefusesEscapingPaths`, `TestGalleryReadUsesOpenedSkillDirectoryForLinkChecks`, `TestSecondOpinionBundleRemovalLeavesLinkedSiblingIntact`. The three swap tests now prove that the write lands in the folder that was opened first.

**Heavy verification plan:** see `## Heavy Verification Plan`.

*Verified by work action*

## Review

Reviewer: claude-opus-5-6 (high). Verdict: approve. No blocking finding.

The reviewer compared every replaced file call with the method of Go, for the order of checks, missing folders and links. The differences do no harm to today's callers. With path-based writes in a copy, all three swap tests failed, as they should. With a real Go 1.24.0, the launcher downloads the published ready-made program. When no program is published or the network is missing, it stops with the needed version and the address.

Not blocking:

- One rule in `core-cli.md` still promised a check that Go does not have. The coordinator corrected the sentence.
- Go 1.25.0 has two small faults that 1.25.3 repairs, and the release job took exactly the version of `go.mod`. The coordinator changed the job to the newest 1.25 version.
- The message for a version that is not published yet does not say that waiting a few minutes can help.
- `TestRootedMkdirRefusesEscapingPaths` is mostly stopped by the link check that runs before `os.Root`.

Risk: low. A computer with an old Go and without network cannot start the program after the update. The user accepted that.

*Reviewed by review-work action*

## Heavy Verification Plan

- Base revision: `0b4fe4bf6b42b2c36016a0904bb71cc14adf02d8`
- Target revision: `ca7bfb3c4561ffba7bc7b54a21b62d66a147c588`
- `queue-kanban-javascript`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-javascript` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv
- `queue-kanban-browser`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane queue-kanban-browser` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv
- `do-work-cli-integrations`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane do-work-cli-integrations` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv
- `staged-skills`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane staged-skills` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv
- `updater`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane updater` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv
- `installer`: `env GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null bash _dev/tests/maintainer-verify.sh --heavy-lane installer` — 1 changed paths, first: coverage is uncertain for: .github/workflows/release-binaries.yml, do-work/calibration-log.tsv

## Heavy Verification Result

- **Target revision:** `ca7bfb3c4561ffba7bc7b54a21b62d66a147c588`
- **Execution revision:** `eda52821bc394c0e1979649fecb869757d1cb60f`
- `queue-kanban-javascript` — exit 0, not skipped, 9 s, disposition `executed`.
- `queue-kanban-browser` — exit 0, not skipped, 74 s, disposition `executed`.
- `do-work-cli-integrations` — exit 0, not skipped, 330 s, disposition `executed`.
- `staged-skills` — exit 0, not skipped, 33 s, disposition `executed`.
- `updater` — exit 0, not skipped, 34 s, disposition `executed`.
- `installer` — exit 0, not skipped, 43 s, disposition `executed`.

One run covers all requests of this group, because all were merged before it. The lanes ran in two checkouts of the same revision at the same time.

## Timing

Observed 2026-12-26T19:51:19Z to 2026-12-26T20:04:27Z: 13m 08s total, 13m 08s attributed across 2 events, 0s unattributed.

| Category | Elapsed | Events |
| --- | --- | --- |
| builder-work | 13m 04s | 1 |
| handback-merge | 4s | 1 |

Slowest stage: builder-work / builder worktree build, 13m 04s, outcome success.
