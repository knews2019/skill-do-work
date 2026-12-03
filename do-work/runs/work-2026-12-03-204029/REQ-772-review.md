# Review: REQ-772 (cleanup decides hidden edits by index flag, flat group check, one shared dirt reader)

**Approve with follow-ups.** The flag rule, the flat group check, the shared survey reader, the single worktree-list parse and the prose trims are built and proven. The one gap: Pass 5's new integration-branch rule does not give the same answer as the `worktree` commands in a bare-repository layout. There it now stops where it used to work.

Route B | merge range `a529343b..f3358657` (RED `87ff4c9e`, GREEN `c09ca4bd`, merge `f3358657`) | orchestrated mode, worktree dispatch

## What's built

- `cleanup`, `worktree remove`, `worktree status` and `handoff-state-survey` now share one dirt reader (`cleanup.WorktreeDirtyPaths`). The reader decides hidden entries by the `git ls-files -v` tag and presence on disk, and it no longer hashes files. This closes F3 (filter failure), F4 (mode-only change) and F5 (hidden deletion).
- `resolveGroupDependencies` is replaced by a flat lookup. `parseWorktrees` and `recoverGitContent` are inlined. Pass 5 takes the main tree's branch from the listing it already parses. `cleanup.md` lost its five restatements.
- Still missing: the version, the changelog entry and the REQ-769 lesson update. The Constraints assign all three to finalization, so they are not a builder defect.

## Decisions / risks for you

- **D-04 (Pass 5 integration branch).** The builder reads `trees[0].Name` instead of the worktree commands' `symbolic-ref`. For an attached main checkout the answer is the same. For a bare main record and for a detached main checkout it is not: Pass 5 stops with `WORKTREE-BASE-UNAVAILABLE`, and its evidence names a nonsense ref (F1, F2). Value of a fix: Pass 5 works again in bare layouts and gives a readable refusal. Risk of a fix: one more `git` call. Risk of leaving it: Pass 5 never removes anything in a bare layout, and nothing is lost because it fails toward keeping.
- **Flag rule in the survey.** The survey also reads the primary checkout. A file someone marked skip-worktree or assume-unchanged there now shows as dirty on every survey (F3). The REQ chose "ask once rather than prove unchanged" for cleanup, where that costs only a consent prompt. In the survey it leaves a dirty finding that no command shown can explain.

## Findings

**Important:**
- F1 `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:238`: `baseName := trees[0].Name` is not "the same way the worktree commands do" in a bare-repository layout. The bare main record has no `branch` line, so `allWorktrees` sets `Name` to its path (`cleanup_git.go:314`). `refs/heads//<path>` does not resolve, and Pass 5 stops at `:250` with `WORKTREE-BASE-UNAVAILABLE`. `worktree status` in the same repository reports `integration=main` through `symbolic-ref`. Reproduced: the base binary (`b36afb3a`) planned the removal of a merged `t3/done` lane, and the new binary refuses the whole pass. Fix: Pass 5 reads `git -C <mainRoot> symbolic-ref --quiet --short HEAD`, shared with `lifecycleRun.integrationBranch` (`worktree_lifecycle.go:123`). — impact-user-visible → report only

**Minor:**
- F2 `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go:238`/`:250`: a detached main checkout (for example during a rebase there) now gives `WORKTREE-BASE-UNAVAILABLE` with evidence `git rev-parse --verify refs/heads//private/.../repo^{commit}: ... Needed a single revision`. Its next argv is `cleanup --dry-run`, which only repeats the refusal. The `worktree` commands give `WORKTREE-DETACHED-HEAD` with "the main tree has no checked-out branch". Reproduced. D-04 accepts the refusal itself, so the defect is only the unreadable evidence. Fix: the F1 helper, which emits the detached-head reason when no branch is checked out. — impact-user-visible → report only
- F3 `skills/do-work/tools/do-work-cli/internal/corehelpers/handoff.go:94`/`:108` with `worktree_lifecycle.go:549`: the survey checks the primary checkout too. An unchanged skip-worktree or assume-unchanged file there (the usual "keep my local config out of git" trick) now reports `HANDOFF-WORKTREE-DIRTY` on every survey. Its next argv (`git diff`) and verification argv (`git status --short -- <path>`) print nothing. So the check in `restart-with-parallel-handoff.md:68`/`:143` ("the survey shows no uncommitted file in any ACTIVE checkout") cannot pass while such a file exists. Reproduced: the base survey said clean, the new survey says dirty. The builder's discovered task 1 covers only the argv half. Fix: when the path is a flagged entry, add `flag=<tag>` evidence and use `git -C <worktree> ls-files -v -- <path>` as the verification argv, so the finding explains itself. — impact-user-visible → report only
- F4 `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:19` (stale restatement): the REQ-769 lesson still says the reader "compares each flagged file on disk with its index blob" and names only three readers. The Constraints give this edit to finalization, and the hand-back carries the replacement sentence. Fix: apply that sentence in the finalization commit. Do not finalize without it. — impact-rule-change → report only
- F5 `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go` (test gap): no test pins D-04. I restored the old "local `main` first" rule as a mutation (`show-ref refs/heads/main` → `baseName = "main"`), and every test in `internal/cleanup/` and `internal/corehelpers/` still passed. Fix: add a Pass 5 case where the main checkout is on `develop` while `main` exists, plus a bare-layout case for F1. — impact-negligible → report only

**Nit:**
- F6 `skills/do-work/actions/restart-with-parallel-handoff.md:51`: the step says the survey prints "the dirty state of every checkout with `--untracked-files=all`". The survey now also reports flagged index entries and leaves out the owned `worktree-links` symlinks. The sentence is incomplete but not wrong. — impact-negligible → report only
- F7 `do-work/working/REQ-772-...md` D-09: D-09 says the discovered tasks are stamped in `## Discovered Tasks`, but the REQ has no such section. The three tasks exist only in the hand-back, still with the invalid token `impact-minor`. Fix: the orchestrator writes the section with the stamped tokens before archiving. — impact-negligible → report only

## Requirements Checklist

- [x] Flag rule: a present flagged file is dirt, a missing `S`/`s` entry is skipped, a missing `h` entry is dirt. Hashing, path quoting and the count check are deleted (`worktree_lifecycle.go:545-562`). Delivered.
- [x] Resolved conflict with REQ-769 F1: the equal-blob case now expects consent (`REQ-153-equal-to-index` subtest). The sparse control keeps its absent skip-worktree file and stays removable. Delivered.
- [x] C1: the recursive resolver and its state types are gone. The flat comma-ok check is in place, and the `TRANSITIVE`/`CYCLE-*`/`REPEATED` cases are trimmed. The only producer (`cleanup_plan.go:175`) is one level deep, and its codes come from map keys, so they never repeat (confirmed). Delivered.
- [x] C3: the survey uses `cleanup.WorktreeDirtyPaths`, and `OwnedWorktreeLinks` is dropped. Dropping the two-letter codes is recorded as D-01, and nothing in the repository reads `xy=` (confirmed by grep). Delivered.
- [x] C4: `handleWorktree` parses through `allWorktrees`, and `parseWorktrees` and `recoverGitContent` are gone. Delivered.
- [~] Integration branch: the `show-ref` lookup and the `cleanup.md:136` sentence are gone. The rule matches the worktree commands only for an attached main checkout, and differs in a bare layout (F1). Partially delivered.
- [x] C5: the `:136` detail and the lines at `:284`, `:305`, `:316` and `:330` are trimmed. `:134` (scope) and `:140` (ask before discarding) are unchanged. Delivered.
- [x] Constraints. The `removeCleanupCandidate` rechecks, the `gitDir` `.git/worktrees` lookup, the current-directory check in `cleanupCandidates`, the plain `git` call in `EnrichDocumentationLinks` and `PostCommitVerify` are all untouched: `cleanup_linked_worktrees.go` and the other files are not in the diff. The second `DiscoverRepository` call in `ApplyWorktreeRepairs` is kept. `worktree cleanup` (`worktree_lifecycle.go:385`) still refuses only on the dirt reader, with no new check for ignored files or Git operations in progress (D3). F6 is untouched. Delivered.
- [ ] Version, changelog entry and lesson update: owned by finalization, not in the merge range (F4). N/A for this range.
- Deletion grep: no `hash-object`, `resolveGroupDependencies`, `parseWorktrees`, `recoverGitContent` or `OwnedWorktreeLinks` remains in non-test Go. Confirmed.

## Flag-rule safety (focus 2)

How `git ls-files -v` tags combine, from Git's `get_tag`: each cached entry is tagged `M` if unmerged, else `S` if skip-worktree, else `H`. With `-v`, an assume-unchanged entry gets the lowercase letter. The possible tags are therefore `H h S s M m`. `s` means skip-worktree plus assume-unchanged, and `m` means unmerged plus assume-unchanged. The `v`/`!` forms need `-f` or `-o`, and this code passes neither.

- `h`: present or missing, it is dirt. This is correct.
- `S`/`s`: present is dirt. Missing (ENOENT) is skipped as sparse. Any other `Lstat` error, such as ENOTDIR or EACCES, counts as dirt, so the rule fails toward consent. A missing `s` file is skip-worktree, so it is rightly treated as sparse.
- `M`/`m`: status already reports unmerged entries. This is correct.
- The parser is `strings.Cut(record, " ")` on `-z` output. Paths are unquoted, a path with spaces keeps everything after the first space, and the trailing empty record falls through. This is correct.
- Hidden changes that can still be lost: a deleted skip-worktree file in a non-sparse lane. Its content still exists in the index and in HEAD, so only the intent to delete is lost, which the REQ accepts. Also, stale `core.fsmonitor` answers, which were out of scope before this REQ too.
- A clean checkout wrongly kept: any lane with a present flagged file, including `core.ignoreStat=true`, which sets `h` on every entry. That is the REQ's intended trade ("ask once"). A clean cone-mode sparse checkout with `--sparse-index` is still planned for removal (checked by hand with the CLI).

## Restatement Sweep

Redefined elements: what counts as dirt (hash comparison → flag rule), the Pass 5 integration branch, the survey's dirty-finding evidence shape (`xy=`/`origin=` dropped), and the removed `cleanup.md` restatements.

- I grepped `skills/`, `docs/`, `_dev/`, `README.md` and `AGENTS.md` (excluding `do-work/` and changelogs) for: `xy=`, `origin=`, `hash-object`, `index blob`, `local main`, `Pass 5 stages`, the deleted function names, `skip-worktree`, `assume-unchanged`, `HANDOFF-WORKTREE-DIRTY`, `handoff-state-survey`, `dirt reader`, and "integration branch" next to cleanup.
- Stale: `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:19` (F4). `skills/do-work/actions/restart-with-parallel-handoff.md:51` is incomplete (F6).
- Agrees with the new rules: `skills/do-work/actions/cleanup.md:16`, `:128`, `:134-138`; `skills/do-work/docs/cleanup-guide.md:29`; `skills/do-work/actions/fan-out-reference.md:53`, `:101` (git's own `worktree remove` refusal; it does not restate this reader).
- No code or test consumer reads `xy=` or `origin=`. The only `origin=` hit is an unrelated message in `corehelpers/inventory_test.go:109`.
- Already recorded, not a new finding: `skills/do-work-board/tools/queue-kanban/verify.go` keeps its own `git status` dirt reader (builder's discovered task 2, stamped `impact-user-visible` by D-09).

## Acceptance Testing

**Result: Partial.** Covered stages: implementation and integration. Everything below ran in a detached scratch checkout of `f3358657`, which I removed afterwards.

- `go test -count=1 ./internal/cleanup/... ./internal/corehelpers/...`: ok (16.8s and 13.2s). `./internal/doctor/` and `./cmd/do-work-cli/` (the other importers of `cleanup`): ok. `go vet ./...`: clean. `gofmt -l`: clean.
- RED reproduced. With the `b36afb3a` production files and the new tests, `TestCleanupAsksConsent…` failed in all 3 subtests, as did `TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty` and `TestHandoffSurveyReportsHiddenEditInLinkedWorktree`. The sparse control passed.
- CLI scenarios (new binary compared with the base binary):
  - Attached main checkout with a merged lane: removal planned. Pass.
  - Clean cone-mode sparse lane with a sparse index: removal planned, and `worktree status` reports it clean. Pass.
  - Detached main checkout: base planned the removal. New gives `WORKTREE-BASE-UNAVAILABLE` with a garbled ref (F2).
  - Bare layout: base planned the `t3/done` removal. New refuses the whole pass (F1).
  - Survey with an untouched skip-worktree file in the main checkout: base said clean, new says dirty, and the next and verification commands print nothing (F3).
- Mutation check: restoring the old local-`main` rule leaves every test passing (F5).

## Suggested Additional Testing

1. Deployment: unassessed. After release, run `do-work-cli cleanup --dry-run` from an installed copy and confirm that Pass 5 lines appear for a merged lane.
2. Live acceptance: unassessed. In a real builder lane, run `git update-index --assume-unchanged <file> && chmod +x <file>`, then `cleanup --dry-run`, and expect `WORKTREE-REQUIRES-CONSENT`.
3. Edge case: a sparse checkout with `sparse.expectFilesOutsideOfPatterns=true`, where present skip-worktree files are normal. Every such lane should ask for consent. Confirm that this cost is acceptable.
4. Regression scenario: run the survey from a linked worktree while the main checkout is on a non-`main` branch. The survey has its own `main`/`master`/`trunk` integration rule, which this REQ did not touch.

## Scores (on the record, not the headline)

**Overall: 80%** (dimension average 90%, minus 10 for Acceptance Partial)

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 93% | 7 of 8 delivered; integration branch partial (F1) |
| Code Quality | 88% | Clean deletions; unreadable base-unavailable evidence (F2) |
| Test Adequacy | 85% | RED proven for all four named failures; D-04 unpinned (F5) |
| Scope | 95% | `cleanup-guide.md` added and recorded (D-08) |
| Risk | Low | Every new failure mode keeps the checkout (fails safe) |
| Acceptance | Partial | Core paths pass; bare and detached main checkouts misbehave |

P-A-U boxes are all checked. The decisions D-01 to D-07 match the diff. The deleted parser test (D-01) and the trimmed cases (D-03) are traced as intentional changes to other REQs' tests.

### Follow-ups created
None (7 findings report only)

## Proposed `## Review` block

```markdown
## Review

**Overall: 80%** | <TIME>

| Dimension | Score |
|-----------|-------|
| Requirements | 93% |
| Code Quality | 88% |
| Test Adequacy | 85% |
| Scope | 95% |
| Risk | Low |
| Acceptance | Partial |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- F1 `cleanup_git.go:238`: Pass 5 takes `trees[0].Name`. In a bare-repository layout the main record has no branch, so Pass 5 stops with `WORKTREE-BASE-UNAVAILABLE` while `worktree status` resolves `main`. Base `b36afb3a` worked there. Fix: share the worktree commands' `symbolic-ref` read. — impact-user-visible → report only

**Minor findings:**
- F2 `cleanup_git.go:238`/`:250`: a detached main checkout gives `WORKTREE-BASE-UNAVAILABLE` with evidence naming `refs/heads//<abs path>` and a next argv that repeats the refusal. Fix: the F1 helper with a detached-head reason. — impact-user-visible → report only
- F3 `corehelpers/handoff.go:94`/`:108`: the survey reports an unchanged skip-worktree or assume-unchanged file in the primary checkout as dirty forever, and its next and verification argv print nothing. Fix: add `flag=` evidence and an `ls-files -v -- <path>` verification argv. — impact-user-visible → report only
- F4 `lessons-do-work-cli.md:19`: still says the reader compares flagged files with their index blob. Fix: apply the hand-back's replacement sentence at finalization. — impact-rule-change → report only
- F5 `cleanup_git_test.go`: no test pins D-04, and restoring the local-`main` rule passes every test. Fix: add a main-on-`develop` case and a bare-layout case. — impact-negligible → report only
- F6 (nit) `restart-with-parallel-handoff.md:51`: the survey description omits flagged entries and owned links. — impact-negligible → report only
- F7 (nit) D-09 points to a `## Discovered Tasks` section the REQ does not have. — impact-negligible → report only
**Acceptance:** Partial. Implementation and integration stages: the Go tests pass, RED was reproduced at `b36afb3a`, and the CLI scenarios pass except the bare layout (F1) and the detached main checkout (F2).
**Restatement sweep:** redefined the dirt rule (flag rule), the Pass 5 integration branch, the survey's dirty evidence shape, and the `cleanup.md` restatements. Stale: `lessons-do-work-cli.md:19` (F4) and `restart-with-parallel-handoff.md:51` (F6). The board's `verify.go` reader is already a recorded discovered task.
**Suggested testing:** 4 items
**Follow-ups created:** None (7 findings report only)

*Reviewed by review-work action*
```
