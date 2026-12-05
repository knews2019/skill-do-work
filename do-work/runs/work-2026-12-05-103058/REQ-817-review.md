## Review: REQ-817 (cleanup Pass 5 never removes main)

**Approve** — Pass 5 now skips any linked worktree on `main` and never deletes `refs/heads/main`, while keeping the primary checkout's branch as the comparison base and leaving `worktree cleanup` unchanged.
Route B | `b4be6bcf..bff0f5d4`

### What's built
- `cleanupCandidates` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_linked_worktrees.go:54` adds `tree.Name == "main"` to the linked-worktree skip list and updates the function comment (`:16-17`).
- `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch` in `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:640-661` runs a real cleanup with the primary checkout on `feature` and a clean linked worktree on `main`, and asserts the folder and `refs/heads/main` survive.

### Decisions / risks for you
- None. Builder decisions D-01 (protect only the branch named `main`) and D-02 (emit no report line for the skipped `main` worktree) are sound and match existing Pass 5 behavior.

### Asked Checks

#### 1. Entry-path sweep
Every path in `skills/do-work/tools/do-work-cli/internal/cleanup/` and the CLI command layer (`cmd/do-work-cli/main.go`) that can remove a worktree or delete a branch ref:

1. **`do-work-cli cleanup` -> `handleCleanup` (`cleanup_commands.go:25,28,50`) -> `ApplyWorktreeRepairs` (`cleanup_git.go:172`) -> `cleanupCandidates` (`cleanup_linked_worktrees.go:18`) -> `removeCleanupCandidate` (`cleanup_linked_worktrees.go:98`):**
   - Linked worktree loop (`cleanup_linked_worktrees.go:52-58`): skips index 0, the caller checkout, the current checkout, `tree.Name == baseName`, `tree.Name == "main"`, and branches attached more than once. `allWorktrees` (`cleanup_git.go:298-299`) sets `record.Name = "main"` for `branch refs/heads/main` even when the worktree is locked or prunable.
   - Unattached-branch loop (`cleanup_linked_worktrees.go:59-68`): runs `git for-each-ref` only on `refs/heads/t3/` and `refs/heads/worktree-agent-*`. It never reads `refs/heads/main`.
   - Worktree removal (`cleanup_linked_worktrees.go:118-133`): runs `git worktree remove [--force] -- <tree.Path>` only on items from `candidates`. `--discard-worktree` rejects any name without the `worktree-agent-` prefix (`cleanup_commands.go:95`, `cleanup_git.go:216-217`).
   - Branch deletion (`cleanup_linked_worktrees.go:135-165`): skips detached trees (`:135`), then runs `git update-ref --no-deref --stdin` (`:148-152`) and removes local branch config (`:155-165`) only for non-detached items from `candidates`.
   - Prune path: Pass 5 never runs `git worktree prune`. Missing worktrees go through `git worktree remove -- <tree.Path>`, which `tree.Name == "main"` skips.
2. **`do-work-cli worktree cleanup` -> `handleWorktree` (`worktree_lifecycle.go:42,84`) -> `removeBuilderWorktree` (`worktree_lifecycle.go:364`):**
   - Filters `builderWorktrees` to `worktree-agent-*` (`worktree_lifecycle.go:62-64`).
   - Resolves `operativeName` through `resolveOperativeName` (`:424`) and `builderBranches` (`:446-459`), which queries only `refs/heads/worktree-agent-*` matching `REQ-[0-9]+`.
   - Runs `git worktree remove -- <worktreePath>` (`:412`) and `git branch -d <operativeName>` (`:410`). Neither can reach `main` or a `main` worktree. No `git worktree prune`.
3. **Other files in `internal/cleanup/`:**
   - `handleRetire` (`retire_commands.go`, `retire_plan.go`, `retire_apply.go`), `handleShow` (`retire_commands.go`), `cleanup_plan.go`, `cleanup_apply.go`, and `cleanup_stale_runs.go` never remove worktrees or delete branch refs.
4. **Other CLI command packages (`cmd/do-work-cli/main.go`):**
   - `corehelpers/handoff.go:89` and `corehelpers/commands.go:422` are read-only and only suggest `git worktree prune --dry-run` in `next_argv`.
   - `toolboxcommands/report_second_opinion_worktree.go:108` runs `git worktree remove --force --force` only on its own detached scratch worktree in a temp folder and deletes no branch ref.

#### 2. Targeted checks (a)-(d)
- **(a) Protection across every removal path:** Yes. With the primary checkout on another branch, a linked worktree on `main` (clean, dirty, locked, missing/prunable, or in a bare layout) is excluded at `cleanup_linked_worktrees.go:54` and never reaches `removeCleanupCandidate`, `git worktree remove`, or the `update-ref` batch. A detached worktree rebasing or bisecting `main` is retained by `safeCheckout` (`cleanup_linked_worktrees.go:203-207`) and skips `update-ref` (`:135`). An unattached `refs/heads/main` never matches `refs/heads/t3/` or `refs/heads/worktree-agent-*` (`:59`). No prune path exists in Pass 5, and `worktree cleanup` can only target `worktree-agent-REQ-*`.
- **(b) Comparison base still pinned:** Yes. `cleanup_git.go` is untouched (`baseName := mainTreeBranch(ctx, mainRoot)` at `:196`). `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` (`cleanup_git_test.go:579-635`) is untouched and all three subtests (`main_checkout_on_develop_while_main_exists`, `bare_repository_layout`, `detached_main_checkout`) pass.
- **(c) Narrower `worktree cleanup` rule unchanged:** Yes. `worktree_lifecycle.go` is untouched, so `worktree cleanup` keeps the UR-200 (cleanup simplification batch) decision D3 rule (it does not refuse ignored files or in-progress merge/rebase markers). `TestWorktreeCleanupRefusesDirtyWorktreeBeforeAnySideEffect` and `TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord` pass.
- **(d) Verdict on D-02 (no report line for kept `main` worktree):** Sound. Recommend no change. Before REQ-772 (index-flag dirt check and shared integration branch), a skipped `main` worktree produced no report line, just like the primary checkout, invoking checkout, and integration branch today (`cleanup_linked_worktrees.go:54`). Emitting a finding for a kept `main` worktree would turn every clean `do-work-cli cleanup` run into `OutcomeFindings` and exit code 1 (`cleanup_commands.go:53-55`), and would conflict with the constraint to fix by removing a candidate. Silence hides nothing a user needs to act on.

#### 3. Anti-bloat count
- **Total: 0** (0 unrequested helpers, 0 options or flags, 0 extra files, 0 decorative tests).
- Diff size: 2 declared files (`cleanup_linked_worktrees.go`, `cleanup_git_test.go`), +29/-2 lines. Production code adds one condition (`|| tree.Name == "main"`) and updates a two-line comment. Tests add one lock-in test matching the Red-Green Proof.

#### 4. Restatement sweep and requirement trace (UR-220 wave end)
UR-220 (protect `main` in cleanup Pass 5) has one member, REQ-817 (cleanup Pass 5 never removes `main`), with no siblings.

- **UR-220 verbatim input:**
  - "cleanup Pass 5 never removes the worktree or deletes the branch named main, even when the primary checkout sits on another branch (cleanup_git.go:196, cleanup_linked_worktrees.go:53)" — delivered (`cleanup_linked_worktrees.go:54`, `cleanup_git_test.go:640-661`).
  - "G2 to G7 from that review stay report-only" — delivered (none touched).
- **REQ-817 Detailed Requirements and Constraints:**
  - Comparison base stays the primary checkout's branch — delivered (`cleanup_git.go:196` untouched, `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` green).
  - Protect `main` and record whether another default branch is protected — delivered (D-01).
  - Capturer's note on a report line for retained `main` — explicitly resolved in D-02 (sound, see 2(d)).
  - Fix by removing a candidate, no new mode or flag — delivered.
  - Keep `worktree cleanup`'s narrower safety rule (UR-200 decision D3) — delivered (`worktree_lifecycle.go` untouched).
  - Shipped-file version and changelog — integrator finalization step (proposed changelog entry is in `REQ-817-handback.md`).
- **Stale restatement sweep (docs and actions):**
  - Redefined element: Pass 5's protected worktree set now always includes `main`, even when the primary checkout is on another branch.
  - Stale restatements found (Minor, noncritical, outside builder Scope): `skills/do-work/actions/cleanup.md:143` and `skills/do-work/docs/cleanup-guide.md:31` list what Pass 5 protects and omit `main` when the primary checkout sits on another branch. Recorded as F1 below.

### Findings

**Important:**
- None

**Minor:**
- **F1** (`skills/do-work/actions/cleanup.md:143`, `skills/do-work/docs/cleanup-guide.md:31`, noncritical): Pass 5 prose enumerates the protected checkouts and branches ("Protect the primary and invoking checkouts, the integration branch, and locked checkouts") and omits `main` when the primary checkout sits on another branch. The CLI enforces the guard with no hand fallback, so this does not break behavior. — `impact-negligible` → report only
- **F2** (`skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:651-660`, noncritical): `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch` checks `mainTree`, `refs/heads/main`, and `changes`, but does not assert `len(findings) == 0`. An error finding such as `WORKTREE-ENUMERATION-FAILED` or a retention finding would not fail the test. — `impact-negligible` → report only

### Requirements Checklist
- [x] Cleanup Pass 5 never removes a linked worktree on `main` when the primary checkout is on another branch — delivered
- [x] Cleanup Pass 5 never deletes `refs/heads/main` — delivered
- [x] Comparison base stays the primary checkout's branch (`TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` passes) — delivered
- [x] Fixed by removing a candidate, with no new mode or flag — delivered
- [x] `worktree cleanup` narrower safety rule (UR-200 decision D3) unchanged — delivered
- [x] G2 to G7 from the 0.335.5 review stay untouched — delivered
- [x] RED-before-GREEN proof verified (`9fab1854` RED, `0b4a56f4` GREEN) and P-A-U boxes `[PLAN]`, `[APPLY]`, `[UNIFY]` all checked — delivered

### Acceptance Testing
**Result: Pass**
- `go vet ./internal/cleanup/` inside `skills/do-work/tools/do-work-cli`: exit 0.
- `go test -count=1 -v -run 'TestPass5' ./internal/cleanup/`: exit 0 (5 passed: `TestPass5ComparesWithTheBranchCheckedOutInTheMainTree` with 3 subtests, `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch`, `TestPass5RemovesMergedWorktreeWhoseOnlyDirtIsAnOwnedLink`).
- `go test -count=1 -v -run 'TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches|TestWorktreeCleanup' ./internal/cleanup/`: exit 0 (3 passed).
- `bash do-work/runs/work-2026-12-05-103058/REQ-817-probe.sh`: exit 0 (`REQ-817 probe: 2 tests passed`).
- `go test -count=1 ./internal/cleanup/`: exit 0 (`ok ... 38.820s`).
- Stages covered: Implementation and Integration.

### Suggested Additional Testing
- Deployment and live acceptance (unassessed): after finalization publishes the release, run `do-work-cli cleanup --dry-run` in an installed copy with the primary checkout on a feature branch and `main` in a linked worktree to confirm the installed binary keeps `main` with exit 0.

### Scores (on the record — not the headline)
**Overall: 98%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | Every requirement and constraint met; D-02 sound |
| Code Quality | 100% | Minimal guard in the single candidate producer, clean `go vet`, synced comment |
| Test Adequacy | 92% | RED-before-GREEN proven; F2 missing `len(findings) == 0` check |
| Scope | 100% | Exact 2 declared files (+29/-2), zero bloat, decisions D-01 to D-05 recorded |
| Risk | None | All worktree and branch deletion paths verified safe for `main` |
| Acceptance | Pass | Implementation and Integration verified |

### Follow-ups created
- None (2 findings report only)

## Review

**Overall: 98%** | 2026-12-05T11:49:43Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 100% |
| Test Adequacy | 92% |
| Scope | 100% |
| Risk | None |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:**
- `skills/do-work/actions/cleanup.md:143` and `skills/do-work/docs/cleanup-guide.md:31`: Pass 5 protection prose omits `main` when the primary checkout sits on another branch — `impact-negligible` → report only
- `skills/do-work/tools/do-work-cli/internal/cleanup/cleanup_git_test.go:651-660`: `TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch` does not assert `len(findings) == 0` — `impact-negligible` → report only
**Acceptance:** Pass — Implementation and Integration verified (`go vet ./internal/cleanup/`, `REQ-817-probe.sh`, and full `go test -count=1 ./internal/cleanup/` exit 0).
**Restatement sweep:** redefined Pass 5's protected worktree set to always include `main`; stale prose in `skills/do-work/actions/cleanup.md:143` and `skills/do-work/docs/cleanup-guide.md:31` (F1).
**Suggested testing:** 1 item
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
