# REQ-838 hand-back

Route A. Valid credential- and secret-named request records flow through ordinary finalization with their existing names. A second request can finish while a set-aside record stays modified and unstaged. The worktree is clean.

## Commits

- Base `74a9259c`. Operative branch `t3/credential-task-finalization`.
- RED `12c0f39ea1751b413c2822101e5ddf217662cebf`.
- GREEN and branch tip `3e3b6d41870d69cba5b0d83333a295509a8178a0`.

## Files

- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory.go` (modified) — recognize strict request record paths in the shared secret-name check and retain hidden secret-shaped files for classification.
- `skills/do-work/tools/do-work-cli/internal/corehelpers/inventory_test.go` (modified) — exercise the four roots, the nested archive rename, lookalikes, genuine secret names and origins, and ambiguity promotion.
- `skills/do-work/tools/do-work-cli/internal/finalization/finalization_req838_test.go` (new) — exercise committed archive basename, set-aside isolation, and rollback beside an excluded file.
- `skills/do-work/docs/prescribed-shell-primitives.md` (modified) — document the strict exception and the equivalent manual classification.
- `skills/do-work/actions/commit.md` (modified) — defer hidden-file classification to the existing canonical reference.
- `skills/do-work-toolbox/actions/inspect.md` (modified) — defer hidden-file classification to the same reference.

## Scope changes

Two one-line action documentation edits grew the initially estimated four-file change to six files. Both action paragraphs repeated the unqualified hidden-file filter, so their existing links now carry that rule. The canonical estimate stays frozen at 20 active minutes with medium confidence.

## Red-green evidence

- `TestInventoryRequestRecordNames` failed with X for valid modified records, XD for the valid archive rename origin, and a missing row for a nested untracked `.env`. GREEN classifies the request records M, allows the ordinary addition, and classifies both the genuine hidden secret and its ambiguous neighbor X.
- `TestFinalizationArchivesCredentialNamedRequest` initially rolled back with `FINALIZATION-PROTECTED-DECLARED-PATH`. GREEN commits the completed record under its original basename.
- `TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside` initially reached the set-aside for REQ-123 and then refused the next archive addition. GREEN reaches cleanup complete for REQ-124 and preserves the exact REQ-123 bytes as an unstaged modification with no intervening commit to that path.
- `TestFinalizationPreservesExcludedSecretBesideArchiveAddition` passed on RED and GREEN. A nested untracked `secret.env` still blocks the ambiguous archive addition. The real index remains empty, HEAD stays fixed, and the fixture remains untracked. The excluded fixture is outside the manifest and the exact-path preparation, and inventory handles it by pathname.

## Verification

- `bash <run>/REQ-838-probe.sh` from the implementation checkout. RED exit 1 in 3.02 s, GREEN exit 0 in 4.35 s, and committed GREEN tip exit 0 in 2.54 s. All four named tests emitted PASS at the tip. See `REQ-838-red.log`, `REQ-838-green.log`, and `REQ-838-tip-probe.log`.
- `bash _dev/tests/run-go-tests-with-budget.sh skills/do-work/tools/do-work-cli ./internal/corehelpers/... ./internal/finalization/...` passed. 183 tests, 63 s total, slowest file 14.37 s against the under-30-second per-file budget.
- `bash _dev/tests/audit-lockins.sh` passed in 1.37 s. The existing pattern extraction recognizes the original globs.
- `bash _dev/tests/contracts/core-checks.sh` passed in 5.02 s. The synthetic unowned-path warning is expected.
- `bash _dev/tests/contracts/recovery-set-aside.sh`, `bash _dev/tests/prescribed-shell-canonicalization.sh`, `bash _dev/tests/quiet-grep-pipeline-audit.sh`, and `bash _dev/tests/shipped-package-reference-contract.sh` passed.
- `go vet ./...` passed from the CLI module. `gofmt -l` was empty for all three changed Go files. `bash -n` and `shellcheck` passed for the run probe.
- Route A recorded no pre-flight. The coordinator owns the repository gate. The last read-only `advance REQ-838` returned exit 0 and `agent judgment: implementation and summary`, awaiting the integrator's Implementation Summary.

## P-A-U

- PLAN checked in the authoritative REQ before code. The planned change was a path-and-basename check shared by destination and origin classification, with preserved secret protections and a real finalization regression.
- APPLY checked after the implementation. The tests-only RED commit preceded the GREEN matcher and docs.
- UNIFY checked after reviewing `git diff --stat`, the full six-file diff, `git diff --check`, Go formatting and vet, and the focused proofs. Reviewed `inventory.go` for strict matching and origin use, `inventory_test.go` for positive and negative classifications, `finalization_req838_test.go` for actual commit and rollback effects, `prescribed-shell-primitives.md` for manual parity, and both action files for their existing references. The diff contains no debug artifacts.

## Decisions

- D-01. Use a case-sensitive anchored path pattern for the exception in `secretPath`. The usual basename patterns and the maintainer audit can stay as written.
- D-02. Preserve untracked hidden secret-shaped files for classification ahead of the metadata drop. A nested `.env` now carries X and can trigger the existing ambiguity rule.
- D-03. Freeze the four probe test names and inject a request-local failure before the first commit so a real set-aside occurs independently of the filename bug.
- D-04. Remove the duplicated hidden-file rule in both action introductions and rely on the canonical guide.

## Discovered Tasks

- `impact-user-visible` — In the separate case of a manifest that explicitly declares a protected path, finalization's content preparation precedes its commit-safety check. The protection proof here covers unrelated excluded files beside the manifest's archive additions. Review the existing ordering separately. → report only

## Integration seams

REQ-840 touches the board and shares none of these six files. Run the fixed probe from the integration checkout and record the scoped files above in the Implementation Summary. The shipped code and docs qualify for a patch release under the suite release rules. The board-specific prime does not apply to this change.

## Proposed CHANGELOG entry

**Credential-named requests finalize under their existing filenames**

Installed copies can complete requests whose titles mention credentials or secrets and continue a run past unrelated set-aside records with those titles. Genuine secret-shaped files still trigger exclusion.

## Proposed lesson

- [family: guard-on-one-entry-path] When adding a request-record exception to protected inventory, test both sides of a rename and keep the hidden-metadata filter from suppressing secret detection before ambiguity is evaluated.

## Lessons read

- Consulted `do-work/lessons-index.md`. The CLI, shell commands, and action files satellites are each over the required-lessons budget and indexed as partial. No `required_lessons` entries fit.
- Read relevant CLI satellite entries on the inventory chokepoint, basename authority, condition-keyed classification, finalization routing, phase boundaries, and verification.
- Read relevant shell commands satellite sections on per-file inventory, exclusion ordering, status handling, and SIGPIPE-safe probe assertions.
- Read the action files satellite entries on downstream restatements and reviewed both action references after removing the duplicates.
- Read archived REQ-515, REQ-560, and REQ-634 Lessons Learned at their pre-retirement revision, plus the REQ-789 and REQ-800 archive lessons. The earlier cases guided real recovery coverage, preservation of adjacent refusals, exact filename classification, and test fixtures that reach the intended boundary.
- Read the shell commands, CLI, action files, and release primes and the suite release rules.
