## Review: REQ-773

**Approve** — Cleanup Pass 5 now leaves unreadable missing worktrees untouched and cleans siblings, and `do-work-cli worktree cleanup` removes only its own record.
Route B | `9b6a0e7a..94378b3c` (merge commit `94378b3c`)

### What's built
- In `cleanupCandidates` (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:33-38`), any linked worktree whose folder is missing and whose Git metadata cannot be matched is skipped instead of stopping enumeration with `WORKTREE-ENUMERATION-FAILED`.
- In `removeBuilderWorktree` (`skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go:407-413`), `do-work-cli worktree cleanup` runs `git worktree remove -- <path>` (when a worktree path exists) followed by `git branch -d <operative_name>`, dropping repository-wide `git worktree prune`.
- Shipped action prose in `skills/do-work/actions/fan-out-reference.md:101` and `skills/do-work/actions/work-reference.md:362` drops the trailing `git worktree prune`. Two new Go test functions pin both behaviors.

### Decisions / risks for you
- **D-01 trade-off (accepted, reversible):** `gitDir` was left unchanged rather than resolving relative `gitdir` files. Value: smallest fix, handles every unfound-records cause class, and matches the REQ-773 (addendum leaving unreadable missing worktrees untouched) Red-Green proof. Risk: rebase or bisect markers inside a moved `--relative-paths` worktree are not read, matching the existing REQ-769 (Pass 5 hidden-edits and offline locked-worktree protection) trade-off for offline locked worktrees.
- **Integrator finalization item (F1):** Update the REQ-693 (missing-folder and owned-link worktree cleanup) bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:52` at finalization as planned in D-04.

### Explicit Verification Checks

#### 1. Safe outcome, consent path, lock protection, and branch protection
- **Left untouched and reported as retained:** When `tree.gitDir` fails and `os.Lstat(tree.Path)` returns `os.IsNotExist`, `cleanupCandidates` (`cleanup_linked_worktrees.go:35-37`) skips marker reading and keeps the tree as a candidate (`:51-57`). `ApplyWorktreeRepairs` (`cleanup_git.go:271`) then calls `tree.safeCheckout`, which fails on the same `gitDir` error (`cleanup_linked_worktrees.go:198-201`) and returns `false`. Non-builder and locked trees enter the retain branch (`cleanup_git.go:274-283`) and emit `WORKTREE-RETAINED` (`safe_checkout=false`). Present folders with unreadable metadata still return the error (`WORKTREE-ENUMERATION-FAILED`).
- **Unlocked `worktree-agent-*` consent path:** Unlocked builder lanes with `safe_checkout=false` emit `WORKTREE-REQUIRES-CONSENT` (`Fixability: FixabilityRefused`, `cleanup_git.go:277-281`) and are never removed or pruned unless `--discard-worktree` names that exact lane (`force := legacy && discard[name]`, `cleanup_git.go:257`).
- **Locked worktrees never removed:** `if tree.Locked || (!force && ...)` (`cleanup_git.go:274`) evaluates `tree.Locked` before `force`, so a locked worktree is always retained with `WORKTREE-RETAINED` even when `--discard-worktree` names it.
- **Branch protection:** `if !tree.Detached { attached[tree.Name]++ }` runs at `cleanup_linked_worktrees.go:26-28` before `tree.gitDir` (`:31`). The unattached-branch scan (`:58-67`) requires `attached[name] == 0`, so the missing worktree's branch (including `t3/*` and `worktree-agent-*`) is never offered for deletion.

#### 2. Entry-path sweep and `next_argv` check
Every code path in `skills/do-work/tools/do-work-cli/` that removes or prunes a git worktree or its record:
- `internal/cleanup/cleanup_linked_worktrees.go:117-132` (`removeCleanupCandidate`): runs `git worktree remove [--force] -- <tree.Path>`. Deletes owned symlinks in `tree.Path` before non-forced remove; never runs `worktree prune` and never touches `.git/worktrees/<name>`.
- `internal/cleanup/worktree_lifecycle.go:410-418` (`removeBuilderWorktree`): runs `git worktree remove -- <worktreePath>` (when `worktreePath != ""`) then `git branch -d <operativeName>`. Never runs `worktree prune` and never touches `.git/worktrees/<name>`.
- `internal/toolboxcommands/report_second_opinion_worktree.go:108` (`cleanupWorktree`): runs `git worktree remove --force --force <worktree.treePath>` only for its own detached scratch worktree matched in `worktree list --porcelain -z`, plus `os.RemoveAll(worktree.scratchPath)` on its scratch dir. Never runs `worktree prune`.
- Direct deletion of `.git/worktrees/<name>`: none anywhere in `do-work-cli` (`cleanup_linked_worktrees.go:176-186` is read-only).
- Repository-wide `git worktree prune` in production code: none. The only `worktree prune` strings left in production Go code are read-only `--dry-run` hints in `internal/corehelpers/commands.go:421` and `internal/corehelpers/handoff.go:89` (`HANDOFF-WORKTREE-MISSING`, `next_argv: ["git", "worktree", "prune", "--dry-run"]`, stop reason `"prune or restore the worktree"` — pre-existing outside REQ-773; neither emits a real prune in `next_argv` nor instructs pruning after removing one worktree). Two test cleanups (`report_second_opinion_cleanup_test.go:42`, `report_second_opinion_worktree_test.go:352`) run `worktree prune` only inside temporary test repos.
- Destructive `next_argv` check: REQ-773 adds or changes no `next_argv`. All `next_argv` values in `worktree_lifecycle.go` are read-only `git` commands (`status`, `log`, `diff`, `branch --list`). In `cleanup_git.go:280` (untouched by REQ-773), `WORKTREE-REQUIRES-CONSENT` sets `NextArgv: ["do-work-cli", "cleanup", "--discard-worktree", name]` with `FixabilityRefused`; `resultmodel.NormalizeResult` (`result_model.go:1115-1118`) strips that self-referencing argv to `[]` in CLI output (confirmed via end-to-end JSON run).

#### 3. Restatement sweep across `skills/`
Grepped every shipped folder under `skills/` (`do-work`, `do-work-board`, `do-work-knowledge`, `do-work-toolbox`) for `worktree prune`, `worktree cleanup`, `git worktree`, and `prune`:
- `skills/do-work/actions/fan-out-reference.md:101` and `skills/do-work/actions/work-reference.md:362`: updated cleanly; neither prescribes `git worktree prune` or describes `worktree cleanup` as pruning other worktrees.
- `skills/do-work/actions/fan-out-reference.md:25`: still lists `` `git worktree add`/`remove`/`prune` `` in the contrast bullet for spawned worktrees (recorded as **F2**, Minor, inside write set).
- `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:52`: REQ-693 bullet still says missing-folder cleanup runs `git worktree prune` before `git branch -d` (recorded as **F1**, Important, outside builder write set, report-only; integrator updates at finalization per D-04).
- `skills/do-work/CHANGELOG.md:737, 885`: historical past-release entries for 0.305.117 and 0.305.102; left untouched by rule.
- No other shipped file under `skills/` tells an agent to run `git worktree prune` after removing one worktree or describes `worktree cleanup` as pruning.

#### 4. Correctness of `worktree cleanup` (`removeBuilderWorktree`)
- **Missing folder:** `worktreePath` comes from `git worktree list --porcelain -z` (`worktree_lifecycle.go:53-64, 377-382`). When `os.Stat(worktreePath)` returns `os.ErrNotExist`, `folderMissing` is `true`, skipping dirty-check and owned-link deletion. `steps` runs `git worktree remove -- <worktreePath>` then `git branch -d <operativeName>`. Verified on Git 2.50.1 (both standard and `--relative-paths` missing worktrees): `git worktree remove -- <path>` exits 0, drops only that record, lets `git branch -d` exit 0, and leaves unrelated missing worktrees intact. Locked missing worktrees are refused without `--force` (exit 128).
- **Existing folder:** Checks `merge-base`, runs `worktreeDirtyPaths`, removes owned symlinks, runs `git worktree remove -- <worktreePath>`, then `git branch -d <operativeName>`. Verified clean and leaves unrelated missing worktrees intact.
- **Branch-only (including folder deleted AND record already pruned by user):** Because `worktreePath` is derived strictly from Git's live `git worktree list --porcelain -z` (never reconstructed from slug or directory convention), an already-pruned record produces `worktreePath == ""`. `steps` contains only `git branch -d <operativeName>`, which succeeds (verified end-to-end via `do-work-cli.sh`). A non-empty `worktreePath` with a missing record is only reachable via a concurrent external prune in the millisecond window between `worktree list` (`:53`) and `worktree remove` (`:415`), which fails safely with `WORKTREE-GIT-FAILED` and succeeds on retry.

#### 5. Tests
- **Pin the real failure:** `git diff 5ddb9988..94378b3c` on both test files is empty, confirming the exact test code that failed on RED commit `5ddb9988` (all four subtests failed with assertion errors in `REQ-773-red-output.txt`) passes unmodified at `94378b3c`.
- **Isolation:** Both `cleanupRepository` (`cleanup_plan_test.go:228-237`) and `lifecycleRepository` (`worktree_lifecycle_test.go:23-42`) set `GIT_CONFIG_GLOBAL=/dev/null` and `GIT_CONFIG_SYSTEM=/dev/null`, use `t.TempDir()`, and make no network calls. The `git worktree add -h` probe runs inside `root` after `t.Setenv`, so it inherits the isolated environment and runs (not skipped) on Git 2.50.1.
- **Decorative check:** Zero decorative tests. All four subtests assert real filesystem and Git state (`worktree list --porcelain`, `show-ref`, `os.Stat`, exact finding codes and evidence).

#### 6. Anti-bloat
- New files added: 0.
- New CLI flags or options added: 0.
- New production helpers added: 0 (net 0 production lines changed in Go).
- Decorative tests: 0.
- Unrequested test bloat: 1 unused variadic parameter `extra ...string` and its 3-line loop in `addRelative` (`cleanup_git_test.go:787-792`, recorded as **F3**).

### Findings

**Important:**
- **F1** (`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:52`, outside builder write set): The REQ-693 (missing-folder and owned-link worktree cleanup) lesson bullet still states that missing-folder cleanup runs `git worktree prune` before `git branch -d`. Concrete failure: a future agent reading this lesson reintroduces repository-wide `git worktree prune` and deletes unrelated missing worktrees' records. Suggested fix: update line 52 at finalization (per D-04) to say missing-folder cleanup runs `git worktree remove -- <path>` before `git branch -d`. — `impact-rule-change` → report only

**Minor:**
- **F2** (`skills/do-work/actions/fan-out-reference.md:25`): The spawned-worktree contrast bullet still says `` `git worktree add`/`remove`/`prune` `` even though line 101 dropped `git worktree prune`. Concrete failure: minor prose drift inside the same file (does not instruct running `prune` in Step 9, so low risk). Suggested fix: drop `/prune` so line 25 reads `` `git worktree add`/`remove` ``. — `impact-negligible` → report only

**Nit:**
- **F3** (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:787-792`): Local helper `addRelative(name string, extra ...string)` defines an unused `extra` parameter and loop; none of its four callers passes `extra`. Concrete failure: dead test code. Suggested fix: remove `extra ...string` and the loop. — `impact-negligible` → report only

### Requirements Checklist
- [x] Missing linked worktree with unmatched Git records is left untouched, reported as retained (`WORKTREE-RETAINED` or `WORKTREE-REQUIRES-CONSENT` for unlocked `worktree-agent-*`), and does not stop Pass 5 from planning/cleaning siblings, locked or not — delivered
- [x] Missing unreadable worktree's branch stays protected as attached and is never offered as an unattached builder branch — delivered
- [x] `--discard-worktree` keeps its meaning; without naming the worktree, cleanup never removes or prunes it; locked worktrees are never removed — delivered
- [x] `do-work-cli worktree cleanup` removes only the target worktree's own record (missing or existing folder) and keeps unrelated missing worktrees intact — delivered
- [x] Focused Go tests fail on RED (`5ddb9988`) and pass on GREEN (`94378b3c`) without user git config or network — delivered
- [x] Simple fix, no new flag — delivered

### Acceptance Testing
**Result: Pass (Implementation + Integration exercised locally; Deployment and Live acceptance unassessed)**
- `gofmt -l internal/cleanup` empty; `go vet ./internal/cleanup/...` exit 0.
- `go test -v -count=1 -run 'TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers|TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord' ./internal/cleanup/...`: PASS (all 4 subtests ran, 0 skipped, 3.42s).
- `go test -count=1 ./internal/cleanup/...`: PASS (27.55s).
- End-to-end CLI run (`skills/do-work/tools/do-work-cli.sh --format json`) against a temp repo on Git 2.50.1: `cleanup --dry-run` planned removal of the clean sibling, emitted `WORKTREE-RETAINED` for unlocked `t3/*` and locked `feature/*` moved `--relative-paths` worktrees, emitted `WORKTREE-REQUIRES-CONSENT` with `next_argv: []` for unlocked `worktree-agent-REQ-160-rel-missing`, and left all three records intact; `worktree cleanup REQ-41` on a branch-only state (folder deleted and record already pruned) exited 0, deleted the branch, and left all three unrelated missing worktrees intact.
- Direct Git 2.50.1 verification confirmed `git worktree remove -- <missing-path>` exits 0 for normal and `--relative-paths` missing worktrees, allows `git branch -d` to exit 0, refuses locked missing worktrees (exit 128), and preserves unrelated `prunable` worktrees.

### Suggested Additional Testing
- **Unassessed delivery stages:** Deployment (building/packaging release and consumer install) and Live acceptance (running installed `do-work-cli` in a consumer repo with an unmounted or moved worktree) were not exercised; run the repository maintainer gate at finalization and test in an installed copy after release.
- **Edge cases:** Add a `branch-only` subtest to `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` (folder deleted and record already pruned beside an unrelated missing worktree), and test `--discard-worktree` naming a locked unreadable `worktree-agent-*` lane.
- **Environment-specific testing:** Verify `worktree cleanup` on a missing folder under the oldest Git version supported by consumers (Git versions before 2.48 lack `--relative-paths` and older versions may differ on `git worktree remove` of a missing directory).

### Scores (on the record — not the headline)

**Overall: 97%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All REQ-773 and UR-201 requirements and constraints delivered |
| Code Quality | 95% | Minimal Go diff (net 0 lines), clean vet/fmt; minor stale `/prune` at `fan-out-reference.md:25` (F2) |
| Test Adequacy | 95% | Exact RED→GREEN proof, isolated, non-decorative; branch-only subtest not explicitly added |
| Scope | 100% | Exact 6-file declared write set, zero new flags, decisions D-01–D-09 recorded |
| Risk | Low | Documented D-01 marker trade-off and retryable concurrent-prune race only |
| Acceptance | Pass | Implementation + Integration passed locally |

### Follow-ups created
- None (3 findings report only)

---

## Review

**Overall: 97%** | 2026-12-04T00:04:10Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Verdict:** Approve — Pass 5 retains unreadable missing worktrees and cleans siblings; `worktree cleanup` removes only its own record.

**Important findings:**
- **F1** (`skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:52`, outside builder write set): REQ-693 bullet still prescribes `git worktree prune` before `git branch -d` for missing folders; update at finalization per D-04 so future agents do not reintroduce repository-wide pruning. — `impact-rule-change` → report only

**Minor findings:**
- **F2** (`skills/do-work/actions/fan-out-reference.md:25`): contrast bullet still lists `` `git worktree add`/`remove`/`prune` `` after line 101 dropped `prune`; trim `/prune`. — `impact-negligible` → report only

**Nit findings (zero score impact):**
- **F3** (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:787-792`): `addRelative` has unused `extra ...string` parameter and loop; remove dead parameter. — `impact-negligible` → report only

**Anti-bloat:** 0 new files, 0 new flags/options, 0 new production helpers, 0 decorative tests; 1 unrequested test dead parameter (`extra ...string` in `addRelative`, F3).
**Acceptance:** Pass — Implementation + Integration verified (`go vet`, `go test -count=1 ./internal/cleanup/...`, end-to-end `do-work-cli.sh` JSON run, and Git 2.50.1 checks); Deployment and Live acceptance unassessed.
**Restatement sweep:** redefined `do-work-cli worktree cleanup` / happy-path worktree cleanup sequence (drops repository-wide `git worktree prune`); found F1 (`lessons-do-work-cli.md:52`, deferred to finalization) and F2 (`fan-out-reference.md:25`).
**Suggested testing:** 3 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
