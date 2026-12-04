## Review: REQ-782

**Approve** — REQ-782 (shared claim-dependency and board hidden-edit rules, from UR-203 closing two UR-200 queue-advance and cleanup leftovers) moves deferred gating onto `RequestRecord` and adds hidden-flag checks to board `verify`.
Route B | `9ccc9ef5` (`1733b838..9ccc9ef5`)

### Checks (a)-(d)
- **(a) Shared rule & entry paths: PASS.** `RequestRecord.DependenciesBinding` (`request_model.go:97-99`) is the sole `!explicit || gate_deferred` rule in `do-work-cli`. Selection (`next_selection.go:282`, copy removed) and `validateTransition` (`state_plan.go:130`) call it. Standalone `claim` (`state_commands.go:19-38`), queue-mode `advance` (`queue_commands.go:234-238,690-695`), and `ur-expanded` (`queue_commands.go:724-733`) all pass through `validateTransition`. Other `GateDeferredValue` reads (`next_targets.go:136,194`, `queue_commands.go:495`) only fold or rank repairs.
- **(b) Board flag parity, unknown-never-clean & callers: PASS.** `verify.go:1136-1155` matches `worktree_lifecycle.go:557-573`: `h` (present/missing) and present/stat-error `S`/`s` are dirty, missing `S`/`s` (`os.ErrNotExist`) is a sparse gap, owned links stay clean. Sole caller `classifyWorktreeLeftover` (`verify.go:1251-1254`) maps index errors to `worktree-present-state-unknown`, `Fixable: false`, and `SkippedProbes` (`verify.go:1293-1295,1360-1372`). `diff -u` confirms the 9-row `hidden-flag-fixture` blocks (`worktree_dirty_parity_test.go:10-28`, `verify_test.go:900-918`) match byte-for-byte and exercise both real readers. Write surfaces stay 3, no build outputs committed.
- **(c) Restatement sweep: 4 stale sites (pre-existing).** `skills/do-work/actions/work-selection-reference.md:69,76`, `run-simple-reqs.md:84`, `work-reference.md:429`, and `docs/work-guide.md:122` state an explicit REQ bypasses `depends_on` without the `gate_deferred` exception. All 4 are wrong now and were already wrong after REQ-771 (one scope rule for queue-mode advance) changed selection (`work-reference.md:336` has the exception). Report only per Constraints.
- **(d) Anti-bloat: PASS.** 0 undeclared files (7/7 Scope), 0 options, 0 undeclared prod helpers, 1 unnamed test helper (`finishedVerifyWorktree`, `verify_test.go:1066`, 2 callers), 0 decorative tests (4/4 D-04).

### Findings & Acceptance
- **Important:** None.
- **Minor:** M1 stale bypass prose in (c) — `impact-user-visible` → report only. M2 fixture diff runs only in `REQ-782-probe.sh`, not `_dev/tests/` — `impact-rule-change` → report only.
- **Nit:** N1 `prime-do-kanban.md:34`, `verify.go:1098,1197` omit `git ls-files` — `impact-negligible` → report only.
- **Acceptance: Pass** (Implementation + Integration verified, RED `1bdc16db` -> GREEN `83f736d9`, P-A-U `[x]`). CLI `go test` passed (5 packages). Board `TestVerify*` passed (9/9 flag rows + unreadable index).
- **Suggested testing:** Deployment/Live acceptance unassessed (verify after release). Add fixture byte-diff to `_dev/tests/contract-regressions.sh`.

---

## Review

**Overall: 96%** | 2026-12-04T01:23:30Z

| Dimension | Score |
|-----------|-------|
| Requirements | 95% |
| Code Quality | 95% |
| Test Adequacy | 94% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
None

**Minor findings:**
- M1 `skills/do-work/actions/work-selection-reference.md:69,76`, `skills/do-work/actions/run-simple-reqs.md:84`, `skills/do-work/actions/work-reference.md:429`, `skills/do-work/docs/work-guide.md:122`: explicit-REQ bypass prose omits the `gate_deferred` exception (pre-existing since REQ-771) — `impact-user-visible` → report only
- M2 `skills/do-work/tools/do-work-cli/internal/cleanup/worktree_dirty_parity_test.go:10-28`, `skills/do-work-board/tools/queue-kanban/verify_test.go:900-918`: byte-identical fixture diff runs only in `REQ-782-probe.sh`, not a permanent `_dev/tests/` check — `impact-rule-change` → report only

**Nit findings (zero score weight):**
- N1 `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md:34`, `skills/do-work-board/tools/queue-kanban/verify.go:1098,1197`: comments and prime name only `git status`, omitting `git ls-files` — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified (all 5 CLI packages and board `TestVerify*` tests passed; fixture blocks byte-identical).
**Restatement sweep:** redefined explicit `claim` dependency binding for `gate_deferred` parents (`RequestRecord.DependenciesBinding`) and board `worktreeHasUncommittedWork` hidden-flag detection (`git ls-files -v -z`)
**Suggested testing:** 2 items
**Follow-ups created:** None (3 findings report only)

*Reviewed by review-work action*
