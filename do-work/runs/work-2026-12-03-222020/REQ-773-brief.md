# Builder brief for REQ-773 (cleanup leaves unreadable missing worktrees untouched; worktree cleanup prunes only its own record)

You build this request in your assigned worktree. The integrator merges, runs the repository gate, reviews, and releases. You need only plain shell, git, and file edits.

- Operative name and branch: `worktree-agent-REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record`.
- Worktree (the ONLY tree you write, with the two exceptions below): `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2-worktrees/worktree-agent-REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record`. The coordinator creates it from main HEAD right before dispatch, with the branch checked out. Do not create it yourself.
- Read the request from main at `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/working/REQ-773-addendum-cleanup-missing-worktree-left-untouched-remove-prunes-own-record.md`. Its Detailed Requirements, Constraints, Red-Green Proof, Exploration, Scope, and Decisions D-01 to D-06 are the contract. The verbatim source is `do-work/user-requests/UR-201/input.md` (line 1 plus the confirmed `worktree remove` prune scope).
- Main-tree files you may write, by absolute path, never staged and never committed by you:
  1. Hand-back: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-773-handback.md`
  2. Progress log: `/Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-773-progress.log`. Before and after any command you expect to take over a minute, append one line `<UTC> <phase> <command>`.
- Up to three builders run in parallel in this run. Sibling REQ-781 (stale runs) also edits `internal/cleanup/` (`cleanup_apply.go`, `cleanup_plan.go`, `cleanup_commands.go`, `cleanup_stale_runs.go`, `cleanup_stale_runs_test.go`), and REQ-782 edits `internal/requeststate/state_plan.go` and `queue-kanban/verify.go`. Neither shares a file with you; see Integration seams.

## Read first

1. `CLAUDE.md`, and under `skills/do-work/crew-members/`: `general.md`, `coding-guardrails.md`, `communication-style.md`, `testing.md`.
2. `skills/do-work/tools/do-work-cli/prime-do-work-cli.md`.
3. Lessons, by fixed-string grep (dropped for budget): `[family: guard-on-one-entry-path]`, `[family: canonical-worktree-cleanup]`, `[family: closed-enumeration-for-a-condition]`, and `[family: ignored-path-is-expendable]` in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md`.
4. Archived `## Lessons Learned` of REQ-772 (`do-work/archive/UR-200/REQ-772-cleanup-flag-rule-hidden-edits-flat-dependencies-shared-dirt-check.md`), REQ-769 (`do-work/archive/UR-199/REQ-769-cleanup-pass-5-hidden-edits-invoking-checkout-offline-locked-worktree.md`), and REQ-693 (`do-work/archive/UR-154/REQ-693-worktree-missing-folder-and-owned-link-dirt.md`).
5. The code at main HEAD:
   - `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go` lines 17-69 (`cleanupCandidates`, locked-only skip at `:32-39`), 97-165 (`removeCleanupCandidate`), 169-192 (`gitDir`), 194-225 (`safeCheckout`).
   - `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git.go` lines 212-299 (`ApplyWorktreeRepairs`), 306-344 (`allWorktrees`).
   - `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go` lines 42-86 (`handleWorktree`), 364-420 (`removeBuilderWorktree`, `steps` at `:407-413`).
   - Existing tests and helpers: `cleanup_git_test.go` lines 354-433 and 643-694, `worktree_lifecycle_test.go` lines 23-69 and 253-285, `cleanup_plan_test.go` lines 220-264.
   - Action prose: `skills/do-work/actions/fan-out-reference.md` line 101 and `skills/do-work/actions/work-reference.md` line 362.

## What to build (TDD: tests first)

The contract is fixed by the REQ's Decisions D-01 through D-06:

- **Pass 5 unreadable missing worktree (D-01, D-03).** In `cleanupCandidates` (`cleanup_linked_worktrees.go:32-39`), drop the `if tree.Locked && !tree.Prunable` guard around the `os.Lstat(tree.Path)` / `os.IsNotExist(statErr)` skip. Leave `gitDir` (`:169-192`) unchanged — do **not** resolve relative `gitdir` paths there, because resolving them would make a moved `--relative-paths` worktree readable and therefore planned for removal instead of retained. Leave `attached[tree.Name]++` at `:27` ahead of `tree.gitDir` so the missing worktree's branch stays protected from unattached-branch enumeration (`:64`). Existing checkouts whose folder still exists on disk and whose `gitDir` fails must still return an error (`WORKTREE-ENUMERATION-FAILED`). In `ApplyWorktreeRepairs` (`cleanup_git.go:271-284`, unchanged), `safeCheckout` fails closed on the same `gitDir` error and retains the worktree (`WORKTREE-RETAINED` for non-builder or locked trees; `WORKTREE-REQUIRES-CONSENT` for unlocked `worktree-agent-*` lanes unless explicitly named by `--discard-worktree`; locked worktrees are never removed).
- **`worktree cleanup` record removal (D-02).** In `removeBuilderWorktree` (`worktree_lifecycle.go:407-413`), replace `steps` with:
  ```go
  steps := [][]string{{"branch", "-d", operativeName}}
  if worktreePath != "" {
      steps = append([][]string{{"worktree", "remove", "--", worktreePath}}, steps...)
  }
  ```
  No branch runs repository-wide `git worktree prune`. `git worktree remove -- <worktreePath>` removes only that worktree's own directory (when present) and `.git/worktrees/<entry>` admin record (both when present and when missing, including `--relative-paths`), refuses locked worktrees without `--force`, and leaves unrelated missing worktrees intact.
- **Prose restatements (D-04).** Trim the stale trailing `git worktree prune` clauses from `skills/do-work/actions/fan-out-reference.md:101` (both the by-hand sequence and the `do-work-cli worktree cleanup REQ-NNN` summary) and `skills/do-work/actions/work-reference.md:362` (late-attribution cleanup sequence). Do not edit `skills/do-work/actions/cleanup.md`, `skills/do-work/docs/cleanup-guide.md`, or `lessons-do-work-cli.md`.

### Test names (D-05, D-06: use exactly these)

1. `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go`, with two exact subtests:
   - `relative-paths`: uses `cleanupRepository(t)` and canonical `filepath.EvalSymlinks(t.TempDir())` paths (no network, isolated git config). Checks `git worktree add -h` for `--relative-paths` and skips with a clear message ONLY if Git lacks `--relative-paths` (runs without skipping on Git 2.50.1 here). Creates:
     1. an unlocked `t3/rel-missing` worktree via `git worktree add --relative-paths`, moved away with `os.Rename` (proves both unlocked retention and that its `t3/*` branch is not offered as an unattached builder branch),
     2. a locked `feature/rel-locked` worktree via `git worktree add --relative-paths`, locked via `git worktree lock`, moved away with `os.Rename`,
     3. an unlocked `worktree-agent-REQ-160-rel-missing` worktree (with `do-work/archive/REQ-160-rel-missing.md` committed as `completed`, so request state is `settled`) via `git worktree add --relative-paths`, moved away with `os.Rename`,
     4. a clean sibling worktree `feature/other-clean` at `main`.
     Asserts on dry run (`DryRun: true`) and real run (`DryRun: false`): no `WORKTREE-ENUMERATION-FAILED`; `feature/other-clean` is planned and then removed; `t3/rel-missing` and `feature/rel-locked` emit `WORKTREE-RETAINED` (`safe_checkout=false`, `locked=false`/`locked=true`); `worktree-agent-REQ-160-rel-missing` emits `WORKTREE-REQUIRES-CONSENT` (`safe_checkout=false`, `locked=false`); no change removes or offers any of the three unreadable worktrees or their branches; after the real run, `git worktree list --porcelain` still lists all three and `git show-ref --verify --quiet` confirms all three branches still exist. Then runs `ApplyWorktreeRepairs` with `DiscardNames: []string{"worktree-agent-REQ-160-rel-missing"}` and asserts only that builder lane and branch are removed while `t3/rel-missing` and `feature/rel-locked` stay listed and intact.
   - `unmatched-gitdir`: runs unconditionally on any Git version (no `--relative-paths`). Creates a normal linked worktree `feature/unmatched-missing` and a clean sibling `feature/clean-sibling`, rewrites `<admin>/gitdir` to `<path>/./.git` so `git worktree list` still lists it as `prunable` while `gitDir` fails to locate its metadata, and removes its folder. Asserts no `WORKTREE-ENUMERATION-FAILED`, `feature/clean-sibling` is planned for removal, and `feature/unmatched-missing` is reported as `WORKTREE-RETAINED` (`safe_checkout=false`) with its record and branch intact.
2. `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` in `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle_test.go`:
   - Uses `lifecycleRepository(t)`. Adds a second queued request `REQ-42` (`do-work/queue/REQ-42-existing-demo.md`, committed).
   - Creates an unrelated unlocked linked worktree `feature/other-missing` and removes/moves its folder away so `git worktree list --porcelain` lists it as `prunable`.
   - **Missing builder worktree:** runs `worktree new REQ-41`, commits a file, runs `worktree merge REQ-41`, removes its folder, and runs `worktree cleanup REQ-41`. Asserts exit 0, `REQ-41`'s worktree and branch are gone, and `feature/other-missing` is still listed in `git worktree list --porcelain` with its branch intact.
   - **Existing builder worktree:** runs `worktree new REQ-42`, commits a file, runs `worktree merge REQ-42`, leaves its folder in place, and runs `worktree cleanup REQ-42`. Asserts exit 0, `REQ-42`'s worktree and branch are gone, and `feature/other-missing` is still listed in `git worktree list --porcelain` with its branch intact.

Each new test's leading comment must name the real failure it pins.

## Order of work

1. **Commit 1 (RED, tests only):** add `TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers` and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord`. Run them and record the failing output (both must fail on assertions, not compile errors: `WORKTREE-ENUMERATION-FAILED` for Pass 5 and `feature/other-missing` pruned away for `worktree cleanup`).
2. **Commit 2 (GREEN, implementation and prose):** apply the edits to `cleanup_linked_worktrees.go`, `worktree_lifecycle.go`, `fan-out-reference.md`, and `work-reference.md`.

## Rules

- Write only the six files in the REQ's `## Scope` list. A needed file outside it goes under `## Scope changes` with the reason.
- Do not edit `VERSION`, any `CHANGELOG.md`, any lessons file, or any `do-work/` path except your hand-back and progress log. Nothing under `/Users/t2/.claude/` is ever edited.
- Commit by exact path (`git add <paths>`); never `git add -A` or `git commit -a`. Subjects start with `[REQ-773]`. End each commit message with `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Never push, merge, or run `_dev/tests/maintainer-verify.sh` (the integrator runs it). Never ask the user a question: record any open choice as D-07 onward in the hand-back.

## Verify in the worktree

1. From `skills/do-work/tools/do-work-cli`: `gofmt -l internal/cleanup` prints nothing, `go vet ./internal/cleanup/...` is clean, `go test -count=1 ./internal/cleanup/...` passes. A 30-second per-file budget failure under load is rerun once and both runs are recorded.
2. From the worktree root: `bash _dev/tests/contract-regressions.sh`, `bash _dev/tests/shipped-package-reference-contract.sh`, `python3 _dev/tests/instruction-reading-volume.py`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, `git diff --check`.
3. Run the GREEN probe with your worktree as the current directory: `bash /Users/t2/Desktop/e1-experimental-repos/skill-do-work2/do-work/runs/work-2026-12-03-222020/REQ-773-probe.sh`. It must print `REQ-773 probe PASS (4 required PASS checks)` (at base it fails by design because the two new tests do not exist yet). Record its elapsed time and output.
4. `git diff --stat main...HEAD` lists only the six Scope files; `git status --short` shows no stray file.

## Hand-back headings (write to the hand-back file)

- `## Commits` — hashes and subjects.
- `## Files` — exact paths and what changed.
- `## Scope changes` — each with its reason, or `none`.
- `## Red-green evidence` — RED failure text after commit 1, GREEN pass after commit 2; the probe failing at base and passing at your tip.
- `## Verification` — commands, results, runtimes, retries.
- `## P-A-U` — PLAN, APPLY, UNIFY (what you checked in `git diff --stat`).
- `## Decisions` — D-07 onward (D-01 to D-06 are taken), each marked DECIDE & STATE or ESCALATE (ESCALATE adds Value and Risk).
- `## Discovered Tasks` — issues outside this request, or `none`.
- `## Integration seams` — see below.
- `## Proposed CHANGELOG entry` — descriptive title (check no earlier entry uses it) and a "What changes for an installed copy" paragraph covering both fixes.
- `## Proposed lesson` — one bullet or `none`.
- `## Lessons read` — exact sections used.

## Integration seams

| Seam | What you report |
| --- | --- |
| Sibling REQ-781 also edits `skills/do-work/tools/do-work-cli/internal/cleanup/` (`cleanup_apply.go`, `cleanup_plan.go`, `cleanup_commands.go`, `cleanup_stale_runs.go`, `cleanup_stale_runs_test.go`) and `skills/do-work/actions/cleanup.md`. No file overlaps with REQ-773. | Confirm `git diff --stat main...HEAD` does not touch any REQ-781 file and `go test -count=1 ./internal/cleanup/...` passes cleanly. |
| Sibling REQ-782 edits `internal/requeststate/state_plan.go` and `skills/do-work-board/tools/queue-kanban/verify.go`. No file overlaps with REQ-773. | Confirm no file outside Scope is touched. |
| `skills/do-work/actions/fan-out-reference.md` and `work-reference.md` are checked by instruction-reading-volume and contract tests. | Report `instruction-reading-volume.py`, `contract-regressions.sh`, and `shipped-package-reference-contract.sh` results. |
| `cleanup_git_test.go` and `worktree_lifecycle_test.go` stay under the 30-second per-file test budget. | Report elapsed wall time of `go test -count=1 ./internal/cleanup/...` and the GREEN probe. |

## Notes for the integrator (the builder does nothing about these)

- **Release:** the integrator writes `CHANGELOG.md`, its byte-identical mirror `skills/do-work/CHANGELOG.md`, and `VERSION` (patch from the then-current version). Impact is `impact-user-visible`.
- **Lesson update at finalization:** update the final sentence of the REQ-693 bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:50` (`ignored-path-is-expendable`), which currently says a missing-folder cleanup runs `git worktree prune` before `git branch -d`, so it reflects `git worktree remove -- <path>` removing only its own record.
- **Pre-flight probe:** `do-work/runs/work-2026-12-03-222020/REQ-773-preflight-probe.sh` (6 existing Pass 5 and worktree lifecycle tests, green at main HEAD `07599cda`).
- **GREEN probe (`-- --probe-file`):** `do-work/runs/work-2026-12-03-222020/REQ-773-probe.sh` (asserts 4 PASS lines: both top-level tests plus both subtests `relative-paths` and `unmatched-gitdir`; fails at base because the new tests do not exist yet).

Your final message: under 2000 characters. State the branch tip hash, the files changed, the RED failure lines, the verification and probe results, and anything the integrator must decide.
