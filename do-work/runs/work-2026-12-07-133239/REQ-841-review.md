## Review: REQ-841

**Approve** — REQ-841 (keeping protected paths out of finalization preparation) closes the critical F1 defect from REQ-838 (keeping credential-named task records eligible for finalization) cleanly, passes the Finding-Closure Ratchet with verified RED-to-GREEN evidence, and leaves zero critical findings across the wave.
Route A | `55d2ea088396d1cce3912691759fd560c1c26d07..4d0c5d89677917683e79f052b719b742a3e02cd7`

### What's built
- `ProtectedDeclaredPaths` in `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` classifies declared paths by the shared secret-name rule (even when clean or ignored) and matches `X` and `XD` rows including descendants of literal directory pathspecs. `readInventory` now passes `--no-optional-locks` so read-only status checks do not rewrite `.git/index`.
- Fresh finalization manifests (`finalize --manifest` and `advance --finalization-manifest`) and `finalize --auto-manifest --extra-path` refuse protected declared paths with `FINALIZATION-PROTECTED-DECLARED-PATH` before reading preimages, writing journals, or creating Git objects. `commitPathPreimageDigests` now hashes only declared modified (`M`) files from the checked inventory.
- `preparedCommitIdentity` rechecks the live protected inventory after lifecycle or release writes and redirects prospective staging into a disposable `GIT_OBJECT_DIRECTORY` with the repository object store as `GIT_ALTERNATE_OBJECT_DIRECTORIES`. Interrupted journals with a recorded prepared identity still recognize their already-landed primary commit in both `primary_commit` and `supplied_commit` provenance modes.

### Decisions / risks for you
- **Pending product-requirements baseline updates:** Neither `docs/product-requirements/work-pipeline.md` nor `docs/product-requirements/kanban-board.md` has been mutated on `main` yet because both baseline patches wait for Step 8/9 finalization. Fold REQ-841's early refusal and private object-store rule into `docs/product-requirements/work-pipeline.md` alongside REQ-838's checked patch during finalization (recorded below as F1).
- **Historical lesson note (REQ-838 F2):** Annotate the `0.266.4` bullet at `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:112` during REQ-838 finalization rather than rewriting history.

### Findings

**Important:**
- None.

**Minor:**
- **F1:** `docs/product-requirements/work-pipeline.md:117-121` and `/tmp/work-2026-12-07-133239/integrate-REQ-838/work-pipeline-baseline.patch` — The pending baseline patch covers REQ-838 (strict record-name exemption and hidden secret-file retention), but neither `work-pipeline.md` nor the patch yet states REQ-841's early protected-declared-path refusal before preimage reads and private object-store isolation for prospective staging (or cites REQ-841's proof tests). Fold REQ-841's safety rule and proof tests into that same `work-pipeline.md` home during Step 8/9 finalization without conflicting with REQ-838's patch — `impact-rule-change` → report only.

**Nit:**
- **F2:** `skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go:342-352` (`withPrepareRefusal`) — When projecting `protectedManifestError`, the replaced `CommandFinding` leaves `AutomationStopReason` empty instead of carrying a short stop-reason string like `autoManifestRefusal` (`finalization_auto_manifest.go:253`) and `finalizationFailure` (`finalization_apply.go:676`). Exit code (`1`), `Outcome` (`refused`), `Code`, `AffectedIDs`, `AffectedPaths`, and `Fixability` (`safely_refused`) are all intact — `impact-negligible` → report only.

### Requirements Checklist

- [x] Apply the established protected inventory to exact declared paths before reading preimages or preparing commit content, covering explicit protected paths and ambiguity-promoted additions including lifecycle-created additions — delivered (`inventory.go:41-61`, `finalization_prepare.go:58-100,157-165,183`, `finalization_auto_manifest.go:154-158`, `finalization_discovery.go:1612-1615`).
- [x] Refuse with typed evidence (`FINALIZATION-PROTECTED-DECLARED-PATH`), preserve rollback and legitimately resumable journal behavior, and keep secret-origin checks and the valid request-record exception intact — delivered (`finalization_commands.go:342-352`, `finalization_apply.go:122-144,512-514`, `inventory.go:192-203`).
- [x] Verify refusals leave the real `.git/index` and `HEAD` unchanged and write no object containing the synthetic protected bytes, while known-safe credential-named record finalization still works — delivered (`finalization_req841_test.go:16-76`, `finalization_req838_test.go:94-110`, `review_regressions_test.go:136-152,158-215`).
- [x] **Finding-Closure Ratchet for REQ-838 F1 — Closed:**
  - **RED commit `a9685600b2f82cce4ddfd33bfa38d3d32132dde9` (tests only):** `/tmp/work-2026-12-07-133239/build-REQ-841/red.log` failed exit 1 on `TestFinalizationRefusesProtectedPreimages` (`.env` and ambiguity-promoted `plain-copy.txt` left the synthetic sentinel blob in `.git/objects/` and created journals; `ignored.key` completed with `FINALIZATION-COMPLETE`), `TestFinalizationPreservesExcludedSecretBesideArchiveAddition` (lifecycle archive addition wrote Git objects), and `TestReviewPreparedIdentityIncludesAdditionsAndDeletionsWithoutChangingIndex` (prospective staging wrote objects into `.git/objects/`).
  - **RED supplement `2f652721e5d7f7c863236c0d216526cefaaa800d` (tests only, verified overlay):** All six `baseline-*.go` files in `/tmp/work-2026-12-07-133239/build-REQ-841/` match `git show 2f652721:<path>` byte-for-byte. Replaying them via Go `-overlay` (`/tmp/work-2026-12-07-133239/build-REQ-841/red-extra.log`) failed exit 1 on `TestAutoManifestRefusesProtectedExtraPath` (emitted a manifest naming `do-work/working/REQ-bad-secret.md`) and on `TestFinalizationRefusesProtectedPreimages` (raw `.git/index` bytes changed too), while `TestReviewRecoveryRecognizesTrackedAndNewFilesBeforePrimaryPhasePersisted` passed in both provenance modes as the control.
  - **GREEN `6c811e6ac42f6edf7175c082faed2df8a436cbd4` and merge `4d0c5d89677917683e79f052b719b742a3e02cd7`:** `skills/do-work/tools/do-work-cli/` is byte-identical between builder GREEN and merged `HEAD`. Every one of the nine tests in `do-work/runs/work-2026-12-07-133239/REQ-841-probe.sh` executed and passed at both revisions (`/tmp/work-2026-12-07-133239/build-REQ-841/tip-probe.log` and `/tmp/work-2026-12-07-133239/integrate-REQ-841/test-gate.json`).

### Domain Review

#### Entry-path sweep (every changed caller and command)
- `do-work-cli finalize --manifest <path>` (`finalization_commands.go:34-47`) → `prepareJournal` → `prepareManifestJournal` (`finalization_prepare.go:157-165`) checks `RequestPath`, `do-work/CHECKPOINT.md`, and `CommitPaths` via `checkedManifestInventory` before reading any preimage or creating a journal, then projects `protectedManifestError` via `withPrepareRefusal`.
- `do-work-cli advance REQ-NNN --finalization-manifest <path>` (`lifecycleadvance/finalization_gate.go:35` → `FinalizeBound` at `finalization_commands.go:54-69`) → shares `prepareBoundJournal` → `prepareManifestJournal` and projects `protectedManifestError` via `withPrepareRefusal` while preserving `result.Advance`.
- `do-work-cli finalize --auto-manifest ...` (`finalization_auto_manifest.go:111-233`) → checks `--extra-path` values with `checkedManifestInventory` before `DiscoverRepository` (line 154-158) and checks the draft and complete manifests through `prepareManifestJournal(..., dryRun=true)` (lines 203, 218), projecting protected refusals via `withPrepareRefusal` with nothing written.
- `advanceJournal` (`finalization_apply.go:118-163`) → when `PreparedHead == ""`, calls `preparedCommitIdentity` (`finalization_discovery.go:1612-1668`), which rechecks `checkedManifestInventory` after lifecycle/release writes and isolates prospective objects in a disposable `GIT_OBJECT_DIRECTORY` with quoted `GIT_ALTERNATE_OBJECT_DIRECTORIES`. If blocked at this phase, `advanceJournal` returns a request-owned `FINALIZATION-PROTECTED-DECLARED-PATH` failure and rolls back cleanly with zero new Git objects. When `PreparedHead != ""`, `matchingHeadCommit` runs first and recognizes an already-landed primary commit in both `primary_commit` and `supplied_commit` modes before `commitSafety` runs.
- `do-work-cli recover-finalization` and `--discover` (`finalization_commands.go:71-124`, `finalization_discovery.go:87-148,1533`) → existing journals resume through `advanceJournal`; legacy discovery already drops `X`/`XD` rows before building `dirty` and now runs `preparedCommitIdentity` against the private object store and live recheck.
- `do-work-cli uncommitted-inventory` and `protected-inventory` (`inventory.go:63-116,388-516`) → inherit `--no-optional-locks` in `readInventory`, avoiding index stat-cache rewrites during read-only inspection; secret-name matching, rename/copy origin checks, hidden `.env` retention, and ambiguity promotion are unchanged.

#### Anti-bloat count
- **Total diff (`55d2ea08..4d0c5d89`):** 9 files changed (`+223 / -46`, net `+177` lines).
- **Production code:** 6 files (`+125 / -45`, net `+80` lines). Adds 1 exported helper (`corehelpers.ProtectedDeclaredPaths`, shared by `checkedManifestInventory` and `commitSafety`, removing the duplicated inline loop from `commitSafety`), 2 constants, 1 small error type (`protectedManifestError`), and 1 package-private helper (`checkedManifestInventory`), and widens `withLifecycleRefusalPaths` into `withPrepareRefusal`. Adds 0 CLI flags, 0 external dependencies, and 0 speculative abstractions.
- **Test code:** 3 files (`+98 / -1`, net `+97` lines): 1 new file (`finalization_req841_test.go`, 76 lines) with 1 helper (`repositoryObjectIDs`) and 2 focused tests, plus targeted object-store and dual-provenance assertions in `finalization_req838_test.go` (+4) and `review_regressions_test.go` (+19/-1). Both cross-REQ test updates are intentional and documented in `REQ-841`'s `Testing` section.

#### Wave-End Restatement Sweep (REQ-838, REQ-840, and REQ-841)
Explicitly swept every redefined contract from all three wave members across `skills/`, `docs/product-requirements/`, `_dev/primes/`, and `_dev/coordinated-runs/`:
1. **REQ-838 (strict record-name exemption in secret-shaped matching):**
   - `skills/do-work/docs/prescribed-shell-primitives.md:57-59,69-73` aligns cleanly (states `"never secret-shaped by name"`, strict root and `REQ-<digits>-<nonempty-slug>.md` case-sensitive match, unchanged origin and ambiguity protections, and aligned manual fallback).
   - `skills/do-work/actions/commit.md:61,75,89` and `skills/do-work-toolbox/actions/inspect.md:67,82` defer to the canonical home with no stale copies.
   - Checked `/tmp/work-2026-12-07-133239/integrate-REQ-838/work-pipeline-baseline.patch`: `git apply --check` passed cleanly against `docs/product-requirements/work-pipeline.md`.
2. **REQ-838 (hidden secret-file handling under `do-work/`) and F2 lesson judgment:**
   - `skills/do-work/docs/prescribed-shell-primitives.md:47,69` accurately states that untracked hidden files under `do-work/` are dropped only when outside the secret-shaped patterns.
   - **REQ-838 F2 judgment:** `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:112` (the historical `0.266.4` bullet) states the pre-REQ-838 hidden-file drop rule. Under `review-work.md` restatement rules ("A lesson bullet is history: annotate it instead"), do not rewrite history or open a follow-up REQ; add a brief one-clause historical annotation noting REQ-838's `!secretPath(path)` guard during REQ-838's Step 8 Lessons-Capture. Line 48 (`0.309.6`, REQ-709) only cites `0.266.4` parenthetically and needs no change.
3. **REQ-840 (Calendar retired work-item count):**
   - Checked `/tmp/work-2026-12-07-133239/integrate-REQ-840/kanban-board-baseline.patch`: `git apply --check` passed cleanly against `docs/product-requirements/kanban-board.md:374-377` and accurately captures the unfiltered summary count, UR exclusion, empty/unreadable omission, board warning retention, refresh behavior, and both proof tests.
   - `skills/do-work-board/docs/board-guide.md:25`, `skills/do-work-board/tools/queue-kanban/prime-do-kanban.md`, `skills/do-work-board/tools/queue-kanban/web/template.html:322-323`, and `docs/product-requirements/kanban-board.md:43,379-382,894` all agree with no stale restatements (REQ-840 F4 already removed the stale CSS comment at `040565fc`).
4. **REQ-841 (early protected preimage checks and private prospective object store):**
   - `skills/do-work/docs/prescribed-shell-primitives.md:66`, `skills/do-work/actions/work-reference.md:730-732`, `skills/do-work/docs/command-line-guide.md`, `skills/do-work/tools/do-work-cli/prime-do-work-cli.md:45`, and `_dev/primes/lessons-shell-commands.md:92` all agree with REQ-841.
   - `docs/product-requirements/work-pipeline.md:117-121` and the pending `work-pipeline-baseline.patch` do not yet record REQ-841's early refusal and private object-store behavior (tracked as F1 above for Step 8/9 finalization). When appending REQ-841's lesson under `[family: commit-preflight-before-side-effect]`, amend the existing trap line in `prime-do-work-cli.md:45` if desired rather than creating a duplicate trap.

#### Traceable Wave Disposition (All Three Members)

| Member | Plain-English Scope | Verified Range / Merge | Review Status | Required Step 8/9 Actions (No Re-implementation) |
| --- | --- | --- | --- | --- |
| **REQ-838** (UR-229) | Exempt strict task-record names from secret-shaped matching and retain hidden secret files under `do-work/` | `19f1b213..90096f19` | Approved (`97%`); F1 closed by REQ-841 | Run union heavy lanes (`do-work-cli-integrations`, `staged-skills`, `updater`, `installer`); apply `work-pipeline-baseline.patch`; annotate `lessons-do-work-cli.md:112` (F2) during Lessons-Capture; finalize via `supplied_commit` (keep UR-229 open until REQ-841 finishes). |
| **REQ-840** (UR-230) | Show distinct retired REQ work-item count in unfiltered Kanban Calendar summary | `4de4b18a..040565fc` (earlier merge `6220af58`) | Approved (`96%`); all 4 minor fixes merged and re-gated | Run union heavy lanes (`queue-kanban-javascript`, `queue-kanban-browser`, `staged-skills`); apply `kanban-board-baseline.patch`; finalize via `supplied_commit` with earlier merge `6220af58` and close UR-230. |
| **REQ-841** (UR-229) | Refuse protected manifest paths before preimage reads and isolate prospective Git objects | `55d2ea08..4d0c5d89` | Approved (`98%`); F1 closed under Finding-Closure Ratchet | Run union heavy lanes (`do-work-cli-integrations`, `staged-skills`, `updater`, `installer`); fold REQ-841's early refusal and private object-store rule/proofs into `docs/product-requirements/work-pipeline.md` (F1); append lesson under `[family: commit-preflight-before-side-effect]`; finalize via `supplied_commit` and close UR-229. |

#### Coding guardrails, P-A-U, and Decisions
- Naming follows `coding-guardrails.md` § 5 Naming for Reach (`ProtectedDeclaredPaths`, `checkedManifestInventory`, `protectedManifestError`, `withPrepareRefusal`).
- All three P-A-U checkboxes (`[PLAN]`, `[APPLY]`, `[UNIFY]`) are checked in `do-work/working/REQ-841-keep-protected-paths-out-of-finalization-preparation.md:59-61`, and `## Decisions` (D-01 through D-03) matches the hand-back and diff.
- `git diff --check 55d2ea08..4d0c5d89` exited 0 with no whitespace issues or debug artifacts.

### Acceptance Testing

**Result: Pass (Implementation and Integration stages covered)**
- **Existing exact-merge gate evidence verified (not rerun):** `/tmp/work-2026-12-07-133239/integrate-REQ-841/gate-retry.log` and `gate-retry-record.json` record `GATE-EXIT=0` at `4d0c5d89677917683e79f052b719b742a3e02cd7` in 245 s (ShellCheck 227 files, `gofmt` 397 files, all fast contract suites, 447 board tests, 1,169 CLI tests, both `go vet` checks). `/tmp/work-2026-12-07-133239/integrate-REQ-841/test-gate.json` confirms `exact_revision_match` and all 9 named tests in `REQ-841-probe.sh` executing and passing via `advance`.
- **Targeted read-only synthetic CLI probes (isolated `/tmp` fixtures, zero mutation to shared checkout):**
  - Built `do-work-cli` into `/tmp` and confirmed `git -C <repo> --no-optional-locks -c status.renames=copies status --porcelain=v1 --untracked-files=all -z` leaves `.git/index` byte-identical even after updating a tracked file's mtime.
  - Exercised `do-work-cli --format json finalize --manifest` and `do-work-cli --format json advance REQ-123 --finalization-manifest` (`FinalizeBound`) with a literal directory pathspec (`config`) holding `config/.env`: both exited `1` with `outcome: "refused"`, `FINALIZATION-PROTECTED-DECLARED-PATH`, `affected_ids: ["REQ-123"]`, `affected_paths: ["config/.env"]`, `fixability: "safely_refused"`, and zero new objects in `.git/objects/`.
  - Exercised `do-work-cli --format json finalize --manifest` in a synthetic **linked Git worktree** for `do-work/working/REQ-123-rotate-the-api-credential.md`: succeeded (`outcome: "success"`, `phase: "cleanup_complete"`, archived under the unchanged filename), confirming `preparedCommitIdentity`'s `--git-path objects` alternate resolution works across linked worktrees.

### Suggested Additional Testing

- **Heavy-lane drain (held for Step 7.7):** Execute the selected lane union (`do-work-cli-integrations`, `staged-skills`, `updater`, `installer`, `queue-kanban-javascript`, `queue-kanban-browser`) at `HEAD` before finalizing the three wave members.
- **Deployment (unassessed):** Release and install the patched suite into a consumer workspace and verify the installed CLI binary matches the merged behavior.
- **Live acceptance (unassessed):** Finalize a real credential-named task record and inspect a rebuilt consumer Kanban board at `#calendar` after retirement to confirm end-to-end consumer behavior.

### Scores (on the record — not the headline)

**Overall: 98%**

| Dimension | Score | Notes |
| --- | --- | --- |
| Requirements | 100% | All REQ-841 requirements and REQ-838 F1 closure criteria delivered |
| Code Quality | 96% | Single-authority inventory check, private object store, `--no-optional-locks`, zero bloat |
| Test Adequacy | 96% | Authentic RED/supplement/GREEN ratchet evidence; exact-merge full gate and 9-test probe green |
| Scope | 100% | Nine files trace cleanly to one defect across all entry points and tests; zero drift |
| Risk | Low | Protected preimage and prospective object-store leaks closed; resume semantics preserved |
| Acceptance | Pass | Implementation and Integration verified; Deployment and Live acceptance unassessed |

### Follow-ups created
- None (2 findings report only)

---

## Review

**Overall: 98%** | 2026-12-07T14:42:03Z

| Dimension | Score |
| --- | --- |
| Requirements | 100% |
| Code Quality | 96% |
| Test Adequacy | 96% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- None

**Minor findings:**
- Fold REQ-841's early protected-declared-path refusal before preimage reads and private prospective object-store isolation (with its proof tests) into `docs/product-requirements/work-pipeline.md:117-121` alongside REQ-838's pending baseline patch during Step 8/9 finalization — `impact-rule-change` → report only
- Nit: `withPrepareRefusal` (`skills/do-work/tools/do-work-cli/internal/finalization/finalization_commands.go:342-352`) leaves `AutomationStopReason` empty on pre-journal `FINALIZATION-PROTECTED-DECLARED-PATH` findings unlike sibling refusal builders — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified via exact-merge full gate (`GATE-EXIT=0`, 245 s at `4d0c5d89`), committed nine-test probe, verified RED/overlay-supplement/GREEN ratchet logs closing REQ-838 F1, and read-only synthetic CLI probes covering directory pathspecs, `FinalizeBound`, `--no-optional-locks`, and linked worktrees. Deployment and Live acceptance remain unassessed.
**Restatement sweep:** redefined early protected-declared-path preimage refusal (including clean/ignored paths and directory descendants) and private object-store isolation for prospective finalization staging; wave-end sweep also checked REQ-838 (strict record-name exemption, hidden secret-file retention, F2 lesson annotation) and REQ-840 (unfiltered Calendar retired REQ count) across live docs and both pending baseline patches
**Suggested testing:** 3 items
**Follow-ups created:** None (2 findings report only)

*Reviewed by review-work action*
