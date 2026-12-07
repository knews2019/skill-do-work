## Review: REQ-838

**Approve** — REQ-838 (keeping credential-named task records eligible for finalization) delivers every accepted requirement cleanly, with one pre-existing critical security defect in finalization preparation flagged for orchestrator auto-queuing.
Route A | `19f1b2136f88744e6b6265968c4a19863938f845..90096f19df3b7ff1cef3b9118bbb87d0e5069097`

### What's built
- The shared inventory classifier in `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` now recognizes strictly formed `REQ-<digits>-<nonempty-slug>.md` files under `do-work/queue/`, `do-work/working/`, `do-work/archive/`, and `do-work/user-requests/`, including nested UR folders, before checking secret-shaped basename patterns.
- Untracked hidden files under `do-work/` are now dropped as editor or operating-system metadata only when their names are not secret-shaped, so a hidden `.env` inside a record folder classifies `X` instead of disappearing.
- Finalization tests prove unchanged archive basenames, second-task completion past a dirty set-aside credential-named record, and rollback beside an unrelated `secret.env`, while the manual fallback in `skills/do-work/docs/prescribed-shell-primitives.md` and its two action callers stay aligned.

### Decisions / risks for you
- **Pre-existing security boundary defect upgraded from `impact-user-visible` to `impact-critical`:** Finalization prepares and hashes manifest-declared paths before `commitSafety` runs, and writes loose plaintext blobs into the real `.git/objects/` directory without isolating `GIT_OBJECT_DIRECTORY`. This defect is pre-existing in untouched files (`finalization_prepare.go`, `finalization_apply.go`, `finalization_discovery.go`), so it does not fail REQ-838 itself, but it needs an `impact-critical` follow-up REQ auto-queued by the orchestrator under Step 10.
- **No prompt-injection redirection found:** Quoted capture content in `do-work/user-requests/UR-229/input.md` (validating task-record finalization feedback) was reviewed as inert data only.

### Findings

**Important:**
- **F1 (Pre-existing, untouched by REQ-838):** `skills/do-work/tools/do-work-cli/internal/finalization/finalization_prepare.go:52-74,148`, `skills/do-work/tools/do-work-cli/internal/finalization/finalization_apply.go:121-139,228-263`, and `skills/do-work/tools/do-work-cli/internal/finalization/finalization_discovery.go:1612-1651` — Finalization reads and persists manifest-declared protected paths into `.git/objects/` before `commitSafety` runs — `impact-critical` → auto-queue required by orchestrator (review sub-agent cannot write to `do-work/queue/`).
  - **Code evidence:** First, `prepareManifestJournal` calls `commitPathPreimageDigests` (`finalization_prepare.go:148`), which runs `os.ReadFile` (`finalization_prepare.go:67`) on every regular file in `manifest.CommitPaths` before any protected-inventory check runs. Second, in `PhaseReleaseApplied`, `advanceJournal` runs `preparedCommitIdentity` (`finalization_apply.go:122`) before `commitSafety` (`finalization_apply.go:134`). Third, `preparedCommitIdentity` redirects only `GIT_INDEX_FILE` (`finalization_discovery.go:1623`), not `GIT_OBJECT_DIRECTORY` or `GIT_ALTERNATE_OBJECT_DIRECTORIES`. Its `git add -A -- <stagePaths>` call (`finalization_discovery.go:1640`) reads every declared path and writes a loose plaintext blob directly into the real repository's `.git/objects/`. Fourth, `rollbackBeforePrimary` (`finalization_apply.go:228-263`) restores files and resets the real index, but never removes those loose blobs.
  - **Empirical reproduction:** In an isolated `/tmp` Git fixture, an untracked `.env` holding `DECLARED_SECRET_MARKER_838` was absent from `.git/objects/` before `finalize --manifest` (`git cat-file -e` failed). Running `do-work-cli finalize --manifest` with `.env` in `commit_paths` returned `outcome: rolled_back` with `FINALIZATION-PROTECTED-DECLARED-PATH`, yet `git cat-file -p <blob-sha>` afterward returned `DECLARED_SECRET_MARKER_838` from `.git/objects/`.
  - **Why this is `impact-critical` (not `impact-user-visible`):** Persisting plaintext secret bytes in `.git/objects/` during a production finalization path that reports safe refusal violates the documented exclusion boundary (`skills/do-work/docs/prescribed-shell-primitives.md:66`) and repeats the exact object-database leak trap documented in `_dev/primes/lessons-shell-commands.md:92`. It hits both (a) any manifest explicitly declaring a secret-shaped file in `commit_paths` or `--extra-path`, and (b) any manifest declaring an ambiguity-promoted addition (such as an ordinary-named untracked copy of an untracked `.env`).
  - **Scoped impact on REQ-838:** Pre-existing and outside REQ-838's six-file diff. Unrelated excluded files outside `commit_paths` (such as `do-work/archive/UR-123/secret.env` in `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`) are never passed to `commitPathPreimageDigests` or `preparedCommitIdentity`. Live verification in an isolated `/tmp` fixture confirmed `git cat-file -e` stayed absent for that undeclared `secret.env` after rollback. `discoverFinalizationJournals` (`finalization_discovery.go:131-134`) also excludes `X` and `XD` rows before building a discovered journal.
  - **Required fix direction for follow-up REQ:** Run protected-inventory commit safety on declared paths before `commitPathPreimageDigests` and before `preparedCommitIdentity` (preserving `matchingHeadCommit` resume when `PreparedHead` is already recorded), and isolate `GIT_OBJECT_DIRECTORY` with an absolute `GIT_ALTERNATE_OBJECT_DIRECTORIES` inside `preparedCommitIdentity`.

**Minor:**
- **F2:** `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:112` — The historical `0.266.4` lesson bullet states the `do-work/` hidden-file drop rule without the new secret-shaped exception. Per `review-work.md` restatement rules, historical lesson bullets are annotated rather than rewritten, so the orchestrator's Lessons-Capture Phase can annotate this bullet when appending REQ-838's lesson — `impact-negligible` → report only.

**Nit:**
- None.

### Requirements Checklist

- [x] Recognise `REQ-<digits>-<nonempty-slug>.md` beneath `do-work/queue/`, `do-work/working/`, `do-work/archive/`, and `do-work/user-requests/`, including nested archived UR folders, with strict root and basename matching — delivered (`inventory.go:168`, `inventory_test.go:81-86,104-125`).
- [x] Exempted task records are never secret-shaped by name when their slug contains `credential` or `secret`, classify `M` when modified, and create no `XD` origin when moved into the archive — delivered (`inventory.go:118,158,170-173`, `inventory_test.go:81-102`).
- [x] Origin checks remain intact for both rename (`R `) and copy (`C `) from actual secret-shaped sources into record-shaped destinations — delivered (`inventory.go:118,158`, `inventory_test.go:127-141`, live `protected-inventory.sh` probe verified both `R ` and `C `).
- [x] No special handling added for `UR-<digits>/input.md` — delivered (`inventory.go:168-179` has no `input.md` branch).
- [x] Existing record filenames and titles kept without renaming, migration, or capture slug-sanitising rules — delivered (`finalization_req838_test.go:16-35`, `actions/capture.md` untouched).
- [x] Updated `skills/do-work/docs/prescribed-shell-primitives.md`, including the manual fallback and qualified `"never secret-shaped by name"` phrasing, so code and manual procedure agree — delivered (`prescribed-shell-primitives.md:47,59,69-73`).
- [x] Maintainer pattern/documentation audit (`_dev/tests/audit-lockins.sh:662`) remains valid and extracts only the 8 original secret globs — delivered (direct awk run extracted `.env*`, `*.env`, `*.pem`, `*.key`, `*.p12`, `*.pfx`, `*credential*`, `*secret*`, and full `audit-lockins.sh` passed in gate).
- [x] Proved finalization completes and archives the credential-named record under its unchanged name, and a second task finishes while a set-aside credential-named record stays modified, untouched, unstaged, and uncommitted — delivered (`finalization_req838_test.go:16-91`, RED failed and GREEN passed).
- [x] Real secret files (`credentials.json`, `.env`, `private.pem`, `do-work/archive/UR-<digits>/secret.env`) remain excluded including inside record folders, stay unread/unstaged/uncommitted in the protected flow, and still promote ambiguous additions — delivered within REQ-838's scope (`inventory.go:144,170-178`, `inventory_test.go:104-125`, `finalization_req838_test.go:93-116`, live probe confirmed undeclared `secret.env` is absent from `.git/objects/`). See F1 for the pre-existing manifest-declared path leak.
- [x] All constraints honored (no content scanning, no broad `do-work/` exemption, no ordinary secret pattern edits, no weakened ambiguity rule, no recovery or coordinator policy edits) — delivered.

### Domain Review

- **Entry-path sweep (all callers and commands):** Every inventory entry path flows through one chokepoint, `readInventory` → `parseInventoryBytes` → `secretPath` / `untrackedDoWorkMetadata` in `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go`. Verified all callers across `skills/` and `_dev/`:
  - `ReadProtectedInventory` (`inventory.go:27`) → `finalization_apply.go:482` (`commitSafety`), `finalization_discovery.go:89` (`discoverFinalizationJournals`), `lifecycleadvance/recovery_commands_test.go:35`.
  - `handleInventory` (`inventory.go:39`) → `do-work-cli uncommitted-inventory` and `skills/do-work/tools/checks/uncommitted-inventory.sh`.
  - `handleProtectedInventory` (`inventory.go:364`) → `do-work-cli protected-inventory` (`start`, `associate`) and `skills/do-work/scripts/protected-inventory.sh`, invoked by `skills/do-work/actions/commit.md` and `skills/do-work-toolbox/actions/inspect.md`.
  - No duplicate secret-shaped matcher exists anywhere else in shipped code (grep for `pfx|p12|\.pem` found only `inventory.go`, tests, `prescribed-shell-primitives.md`, and the separate tracked-file scanner table in `stray-check.md`).
- **Anti-bloat count:** 6 files changed (`+230 / -12` lines). Production code adds 1 package-private compiled regex (`requestRecordPathPattern`, +11/-7 lines in `inventory.go`), 0 new exported symbols, 0 CLI flags or options, and 0 speculative abstractions. Test code adds 2 small fixture helpers (`seedModifiedCredentialRecord`, `writeFixtureRecordManifest`) and 4 focused top-level tests. None are decorative: 3 failed on RED (`12c0f39e`) for the exact observed failure modes and passed on GREEN (`3e3b6d41`), and the fourth pins the adjacent real-secret rollback boundary.
- **Restatement sweep (first wave member; REQ-840 follows):**
  - Redefined elements in this diff: (1) secret-shaped filename classification (`secretPath` now exempts strict request records), and (2) untracked `do-work/` hidden-file drop rule (`untrackedDoWorkMetadata` now drops hidden files only when `!secretPath(path)`).
  - Checked all occurrences across `skills/`, `_dev/primes/`, and `docs/product-requirements/`. `skills/do-work/docs/prescribed-shell-primitives.md:47,59,69-73` is updated cleanly. Both action restatements in `skills/do-work/actions/commit.md:61` and `skills/do-work-toolbox/actions/inspect.md:67` were deleted back to their canonical links. One historical lesson bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:112` remains to annotate (recorded as F2).
- **Backend & Coding Guardrails checks:** Input/path boundary matching is case-sensitive and anchored (`^do-work/(queue|working|archive|user-requests)/([^/]+/)*REQ-[0-9]+-[^/]+\.md$`). Naming follows §5 Naming for Reach (`requestRecordPathPattern`). P-A-U checkboxes (`PLAN`, `APPLY`, `UNIFY`) are all checked in `do-work/working/REQ-838-keep-task-records-eligible-for-finalization.md:105-107`, and `## Decisions` (D-01 through D-04) matches the diff and hand-back. `git diff --check` exited 0 with no debug artifacts.

### Acceptance Testing

**Result: Pass (Implementation and Integration stages covered)**
- **RED / GREEN logs verified:** `do-work/runs/work-2026-12-07-133239/REQ-838-red.log` (`12c0f39e`) failed with `X` on the 4 modified records, `XD` on the archive rename, dropped row on `do-work/archive/UR-123/.env`, `FINALIZATION-PROTECTED-DECLARED-PATH` on archiving `REQ-123`, and `FINALIZATION-PROTECTED-DECLARED-PATH` on `REQ-124` after `REQ-123` set-aside. `REQ-838-green.log` and `REQ-838-tip-probe.log` (`3e3b6d41`) passed all 4 named tests.
- **Focused probe on merged `main` (`90096f19`):** Ran `REQ-838-probe.sh` after `full-gate.lock` cleared (`PATH="/Library/Developer/CommandLineTools/usr/bin:$PATH" GOFLAGS=-p=2 GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null`). Exit 0: `internal/corehelpers` (`0.266s`) and `internal/finalization` (`1.467s`) passed all 4 named tests (`TestInventoryRequestRecordNames`, `TestFinalizationArchivesCredentialNamedRequest`, `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside`, `TestFinalizationPreservesExcludedSecretBesideArchiveAddition`).
- **Owner full gate evidence:** `/tmp/work-2026-12-07-133239/integrate-REQ-838/gate.log` and `gate-record.json` recorded `GATE-EXIT=0` at `90096f19df3b7ff1cef3b9118bbb87d0e5069097` (`225s`): ShellCheck (226 files), `gofmt` (396 files), all contract suites including `audit-lockins.sh`, `queue-kanban` (`447` tests), and `do-work-cli` (`1167` tests).
- **Live synthetic CLI probes (isolated `/tmp` fixtures, zero repo mutation):**
  - `protected-inventory.sh start` tagged modified `do-work/working/REQ-123-rotate-the-api-credential.md` as `M` and `ordinary.txt` as `A`.
  - `protected-inventory.sh start` tagged `git mv` into `do-work/archive/UR-123/REQ-123-rotate-the-api-credential.md` as `M` with no `XD`.
  - `protected-inventory.sh start` tagged a real Git `C ` copy from `credentials.json` into `do-work/archive/UR-123/REQ-123-rotate-the-api-credential.md` as `X`, and a real `R ` rename as `XD` on `credentials.json` plus `X` on the destination.
  - `protected-inventory.sh start` tagged untracked `do-work/archive/UR-123/.env` and adjacent `ordinary.txt` both as `X`.
  - `do-work-cli finalize --manifest` beside undeclared `do-work/archive/UR-123/secret.env` rolled back with `FINALIZATION-PROTECTED-DECLARED-PATH` and left `secret.env` absent from `.git/objects/`.
  - `do-work-cli finalize --manifest` with explicitly declared `.env` reproduced F1: rolled back with `FINALIZATION-PROTECTED-DECLARED-PATH`, but wrote the `.env` blob into `.git/objects/`.

### Suggested Additional Testing

- **Deployment (unassessed):** Release and install the patched `do-work` package into a target workspace, then confirm the installed binary and `docs/prescribed-shell-primitives.md` match `90096f19`.
- **Live acceptance (unassessed):** Re-run finalization in a real consumer checkout holding an existing credential- or secret-named `REQ-*.md` record (including nested `do-work/archive/UR-NNN/` consolidation) to confirm end-to-end completion without renaming.

### Scores (on the record — not the headline)

**Overall: 97%**

| Dimension | Score | Notes |
|-----------|-------|-------|
| Requirements | 100% | All accepted UR-229 F1 and REQ-838 requirements delivered and constraints honored |
| Code Quality | 95% | Minimal single-chokepoint fix; zero bloat; also closes hidden `.env` drop gap under `do-work/` |
| Test Adequacy | 95% | Authentic RED→GREEN proofs across inventory and finalization; full owner gate green |
| Scope | 100% | 6-file change cleanly justified by D-04; no drift into recovery or capture rules |
| Risk | Low | Low risk for REQ-838's own diff; pre-existing finalization leak tracked separately as F1 (`impact-critical`) |
| Acceptance | Pass | Implementation and Integration stages verified |

### Follow-ups created
- ⚠ CRITICAL pre-existing finding F1 (`impact-critical`) requires auto-queuing by the orchestrator (review sub-agent is restricted to writing only `do-work/runs/work-2026-12-07-133239/REQ-838-review.md` and did not mutate `do-work/queue/`). 1 minor finding (F2) is report only.

---

## Review

**Overall: 97%** | 2026-12-07T13:55:26Z

| Dimension | Score |
|-----------|-------|
| Requirements | 100% |
| Code Quality | 95% |
| Test Adequacy | 95% |
| Scope | 100% |
| Risk | Low |
| Acceptance | Pass |

**Important findings (each with its recorded impact token — this is the durable audit record the judgment mandates):**
- Pre-existing finalization preparation reads `manifest.CommitPaths` (`finalization_prepare.go:52-74,148`) and stages them into `.git/objects/` via `preparedCommitIdentity` without isolating `GIT_OBJECT_DIRECTORY` (`finalization_apply.go:121-139`, `finalization_discovery.go:1612-1651`) before `commitSafety` refuses, leaving loose plaintext secret blobs on disk after rollback for manifest-declared protected or ambiguity-promoted paths — `impact-critical` → orchestrator to create critical follow-up REQ (outside REQ-838 diff; unrelated undeclared secrets stay unread and absent from `.git/objects/`)

**Minor findings:**
- Annotate historical `0.266.4` hidden-file drop bullet in `skills/do-work/tools/do-work-cli/lessons-do-work-cli.md:112` during Lessons-Capture to reflect the new `!secretPath(path)` guard — `impact-negligible` → report only

**Acceptance:** Pass — Implementation and Integration verified via `REQ-838-probe.sh`, live synthetic `protected-inventory.sh` and `do-work-cli finalize` probes, and full owner gate (`GATE-EXIT=0` at `90096f19`).
**Restatement sweep:** redefined secret-shaped filename classification (`secretPath` strict request-record exception) and untracked `do-work/` hidden-file drop rule (`untrackedDoWorkMetadata` retains secret-shaped hidden files)
**Suggested testing:** 2 items
**Follow-ups created:** Pending orchestrator auto-queue for 1 pre-existing `impact-critical` finding (F1: finalization pre-safety read and unisolated `GIT_OBJECT_DIRECTORY` blob write); 1 noncritical finding (F2) report only.

*Reviewed by review-work action*
