# Audit notes for REQ-896 (Remove options and code that nothing uses from the CLI)

Copied from the audit of 2026-12-25 so the builder can see where, how and what breaks. Line numbers are from v0.355.3.
Project names are removed. The two reviewers tried to disprove each item. When they differ from "How", the reviewers win. "This repo" means the consumer repository where the audit ran, not this one.
These notes are evidence, not instructions.

## cli-publication-state-2: Two commands with no caller: capture-screenshot, which the docs call retired, and archive-collision, which advance does itself

- **Where:** `skills/do-work/tools/do-work-cli/internal/corehelpers/publication.go` (1-192); `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (37, 47, 59, 65, 159-199, 434-435)
- **How:** Delete corehelpers/publication.go, handleArchiveCollision, the two command names and registrations and the SCREENSHOT case. Done in a copy: 4 insertions, 245 deletions, and the CLI builds.
- **What breaks:** Delete with it: scripts/capture-screenshot.sh, tools/checks/archive-collision.sh, corehelpers/publication_test.go (103 lines), archive_collision_test.go (73 lines), row 12 of docs/prescribed-shell-primitives.md, the sentence in capture.md:185, and upstream _dev/tests/prescribed-shell-cases/capture-screenshot.sh plus their entries in the staged-skills contract test.
- **Reviewer 1:** I found no caller in any action, hook, justfile or other project under the projects folder advance places the archive-collision hold itself (queue_commands.go:140), so no protection is lost. The auditor's change list is incomplete: two suite contract tests require these files or sentences and will fail unless they change too.
- **Reviewer 2:** 0 runs of both commands and their launchers in the scan. My trial copy: 4 insertions, 245 deletions, net 241, and the package builds once the unused sort import is dropped. go vet then fails only on archive_collision_test.go:20, which tests a removed handler. Two of these lines (commands.go:434-435) are also counted in finding 14.
- **Also change (1):** Beyond the auditor's list: _dev/tests/prescribed-shell-canonicalization.sh:13; _dev/tests/staged-skills-contract.sh:216-223 (requires both the script and the capture.md sentence); the command name list in commands_test.go:18; prescribed-shell-primitives.md line 114 as well as row 12; the row in _dev/lessons/background-worker-self-bounds.md:19. Keep the status value blocked-archive-collision.
- **Also change (2):** Beyond what the auditor names: corehelpers/archive_collision_test.go, commands_test.go:18 and :313, and upstream _dev/tests prescribed-shell-canonicalization.sh:13 and staged-skills-contract.sh:216-220.

## cli-finalize-cleanup-4: The release guard compares package.json, Cargo.toml and pyproject.toml versions, but it can only run in the suite's own repo, which has none of those files

- **Where:** `skills/do-work/tools/do-work-cli/internal/finalization/finalization_release_guard.go` (146-223 (dead branch), 1-145 (suite-only check))
- **How:** Delete implementationIsReleaseMetadataOnly, committedManifestImage and manifestWithoutReleaseVersion, and treat every IsReleaseMetadataPath hit as metadata. Delete TestReleaseGuardDistinguishesFunctionalManifestEdits and TestReleaseGuardKeepsCommentedTOMLSectionsDistinct (107 lines). Then consider moving the remaining 145 lines into the suite's own _dev release check, because every consumer ships them and none can use them.
- **What breaks:** Called only from finalization_prepare.go:231. Keep the main rule: it answers four real wrong releases (0.305.17, .21, .22, .23). If a suite module ever gets a package.json, a dependency edit alone would no longer count as a shipped change.
- **Reviewer 1:** Only skill-do-work2 has suite/modules.tsv, and its tracked files include no package.json, Cargo.toml or pyproject.toml. The branch came from a review finding (REQ-615, severity P2), not from an incident. The four wrong releases are handled by the main rule, which stays. An eval fixture package.json exists on the unmerged branch agent-failure-evals, but it is under _dev/, which is not a shipped folder, so it changes nothing. If a shipped manifest appears later, the result is a visible refusal, not a silent wrong release. The only production caller is finalization_prepare.go:231. 78 production lines plus 107 test lines is correct.
- **Reviewer 2:** The branch is dead in practice, but the test list is incomplete.

Verified:
- releaseShippedChangeError returns nil unless suite/modules.tsv declares a module with its own VERSION. Only skill-do-work2 has that file.
- Its tracked files on HEAD contain no package.json, Cargo.toml or pyproject.toml. One package.json exists on another branch, under _dev/evals/, which is not a shipped folder, so it changes nothing.
- The code came from a review point (REQ-615, 2026-09-13), not from a wrong release.

My trial deletion: the file goes from 223 to 135 lines, so 88 production lines. The two named tests are 91 lines, not 107. Total about 179.

Missed: a third test also fails. TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata has a sub-case 'dependency change in package.json' that needs the deleted comparison.
- **Also change (1):** Keep currentImage and headReleaseImage, which have other users. Remove the unused imports (bytes, encoding/json, regexp). Moving the other 145 lines to _dev is a separate decision: today the check runs inside finalize, before the release is written, and a later check in _dev would lose that.
- **Also change (2):** Delete the sub-case 'dependency change in package.json' in TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata, along with the two named tests. Keep its version-only case. Note in the guard's comment that a dependency-only edit in a shipped package.json would now count as metadata.

## cli-publication-state-11: The complete command can make a second commit that writes the first commit's hash; nobody runs it, and finalize does this differently

- **Where:** `skills/do-work/tools/do-work-cli/internal/requeststate/state_apply.go` (142-144, 640-645, 774-780, 802-859); `skills/do-work/tools/do-work-cli/internal/requeststate/state_plan.go` (54-57, 187-192); `skills/do-work/tools/do-work-cli/internal/requeststate/state_commands.go` (59-60); `skills/do-work/tools/do-work-cli/internal/requeststate/state_types.go` (65)
- **How:** Delete applyCommitMetadata, the RecordCommitHashOnly option and its branches. Done in a copy: 88 deletions, and requeststate, finalization and lifecycleadvance build. One test fails: TestSerialCompleteCreatesLifecycleAndMetadataCommits, which pins the two-commit history.
- **What breaks:** That one test. The planner for complete must stay, because finalize uses it. The `complete` command itself could go too, with its just recipe and its entry in command-line-guide.md:26.
- **Reviewer 1:** Only 'complete --commit' reaches this second commit path. Finalization uses RecordCommitProvenance and the separate record-commit-hash command stays, so the ability to record a hash is not lost. My replay removed 88 lines and the package built.
- **Reviewer 2:** Size is exact: 0 insertions, 88 deletions, the module builds and vets clean (tests not run), and no Go test names the option. As described it is not yet safe: 'complete --commit' stays available but would then archive a request without a commit: hash. Remove the complete command as well, or make --commit refuse without a hash. The scan shows the option text in 2 consumer inputs and 1 suite input; I did not check whether those are runs or searches.
- **Also change (1):** TestSerialCompleteCreatesLifecycleAndMetadataCommits. The public recipe do-work-complete (justfile.template:38, command-line-guide.md:26): 'complete --commit' would then archive without a commit hash, so the recipe or guide must point to record-commit-hash or finalization. The usage text on the upstream branch agent-failure-evals names 'complete --record-commit-hash'.
- **Also change (2):** TestSerialCompleteCreatesLifecycleAndMetadataCommits (state_apply_test.go:559); justfile.template:38-39; command-line-guide.md:26; work-reference.md:453; the complete --commit path itself.

## cli-publication-state-13: 24 record fields that no production code reads, plus small dead bits

- **Where:** `skills/do-work/tools/do-work-cli/internal/requestmodel/request_model.go` (42-90, 279-338, 659-671); `skills/do-work/tools/do-work-cli/internal/schemanormalization/schema_normalization.go` (211-223, 243-244); `skills/do-work/tools/do-work-cli/internal/corehelpers/commands.go` (657-662); `skills/do-work/tools/do-work-cli/internal/corehelpers/git_helpers.go` (49, 53)
- **How:** Delete the 24 fields and their normalisation calls, preferredScalar, PreferredField and DependencySatisfied: measured 70 net lines in a copy, and the CLI builds. The small bits are about 8 more. FieldEvidenceByName still gives access to every raw field.
- **What breaks:** request_model_test.go and schemanormalization tests assert most of these fields; those assertions go or read FieldEvidenceByName.
- **Reviewer 1:** I checked all 24 typed fields: no production code outside request_model.go reads them. PreferredField and DependencySatisfied are also in the deadcode output. sectionLines (checks.go:793) never returns a non-nil error, and '_ = gitDirectory' is at git_helpers.go:53. None of this guards anything.
- **Reviewer 2:** All 24 fields have 0 production reads. My trial copy builds: 47 insertions, 112 deletions, net 65, or about 70 after removing stray blank lines; the auditor's 78 also counts the small dead bits outside the fields, which I did not measure separately. sectionLines (checks.go:793-813) does always return a nil error, with three callers checking it. One caution: '_ = gitDirectory' at git_helpers.go:53 can go, but the rev-parse call must stay as the repository check.
- **Also change (1):** request_model_test.go and the schemanormalization tests; the three callers of sectionLines (checks.go:510, 708, 776). Keep the fieldContracts entries, because 'frontmatter get --normalize' uses them.
- **Also change (2):** Tests that build these structs with the removed fields; the three sectionLines callers at checks.go:510, 708 and 776; keep the rev-parse call in handleAddExclude.

## cli-pipeline-9: Small leftovers: dead functions, hand-written slice helpers and copies of the same path helper

- **Where:** `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/advance_commands.go` (73-78 (dead), 339-341); `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go` (206-210 (only tests), 442-452); `skills/do-work/tools/do-work-cli/internal/nextselection/blocked_probe.go` (79-88 (only tests)); `skills/do-work/tools/do-work-cli/internal/nextselection/next_selection.go` (401-406, 520-527); `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/queue_commands.go` (631-633); `skills/do-work/tools/do-work-cli/internal/lifecycleadvance/evidence_gates.go` (423-430); `skills/do-work/tools/do-work-cli/internal/doctor/doctor_scan.go` (555-565, 587-592); `skills/do-work/tools/do-work-cli/internal/dependencygraph/dependency_graph.go` (312-319); `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (805, 902-910)
- **How:** Delete the three dead functions and point their tests at the exported ones. Use slices.Equal and slices.Contains. Add one RepositoryPath method to repositorymodel.RequestFile and use it in the three places. Call DiscoverRepository directly. Drop the singular finalization field. fallbackDash exists in both doctor and runstatus; keep one.
- **What breaks:** Tests in gate_evidence_test.go (five calls), blocked_probe_test.go and next_commands_test.go:200 need the exported names. finalization_apply.go:46-54, 668, 692 and 709 and finalization_discovery.go:1695 write the singular field and must change with it.
- **Reviewer 1:** The dead and test-only functions, the slices.Equal/Contains copies and the path-helper copies are real and safe to remove. The singular 'finalization' field is not a small leftover. It has 64 references in 12 test files and more production writers than listed (finalization_commands.go:107,178,251,272,307-319; recovery_commands.go:54), where it carries the record between functions. Agents also used it about 10 times in transcripts. Leave it out or make it separate work. Without it, about 94 lines go.
- **Reviewer 2:** The leftovers are real. I removed the dead functions, slice helpers, path copies and discoverRepository variables in a trial copy: net 82 lines. The gateevidence, nextselection, dependencygraph, repositorymodel and complete short lifecycleadvance tests pass. The singular finalization field adds about 20 more, so about 100 is right.

That last part is not a small leftover. Production code also reads the singular field in finalization_commands.go:251, 272, 307 and 317-319 and in recovery_commands.go:54, none of them named in the finding. Line 251 is requestScopedRefusal, which decides whether one REQ is set aside or the whole run stops. Dozens of assertions in about ten test files use the field, and agents still read it 10 times in 30 days. Do it as a separate step with medium effort.

fallbackDash in doctor and runstatus is a six-line function in two packages; sharing it saves almost nothing.
- **Also change (1):** Keep pathForSelection's nil/empty check in the new method. Update gate_commands_test.go (4 uses of equalArgv) and the requeststate tests that call discoverRepository (state_preimage_dirt_test.go:36, state_apply_test.go:522). Keep doctor's variable, because a test replaces it.
- **Also change (2):** Split it: first the 82 mechanical lines, then the finalization field with finalization_commands.go, recovery_commands.go:54, the finalization and lifecycleadvance tests, and work-reference.md:739. Two requeststate tests call the discoverRepository variable and need the direct name.

## cli-transactions-install-12: Copies the board template into a temporary file that is byte-identical to the template

- **Where:** `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (553-556, 1133-1164)
- **How:** Pass boardTemplate as SectionFilePath and delete extractManagedSection and indexOfExactLine.
- **What breaks:** Nothing found. The refusal text for a broken template changes.
- **Reviewer 1:** I removed it in a copy with the complete suite layout: all suiteinstall tests pass and the file is 38 lines shorter. In every version in Git history the template starts with the begin marker and ends with the end marker. The replacer still refuses a template that is not exactly one section. One consequence: an installed engine reads the template of a newer archive, so after this change the template can never get a line outside its markers without blocking updates from that version. The CLAUDE.md template already has this limit.
- **Reviewer 2:** justfile.template (178 lines, no CR) starts with the begin marker, ends with the end marker and has each marker once. I passed boardTemplate directly and removed both functions in a scratch copy. It builds, and no suiteinstall test failed because of it (two tests failed only because my copy lacks the neighbouring skill folders). ReplaceSection refuses a section file that is not exactly one managed section, so a wrong template still stops before any write. The instructions template already uses this path.
- **Also change (1):** Add one line to prime-do-work-update.md: the board template must stay exactly one marked section.
- **Also change (2):** Nothing else. countExactLines stays; it is used elsewhere.

## cli-transactions-install-13: Option that is set and never read, and two functions without production callers

- **Where:** `skills/do-work/tools/do-work-cli/internal/suiteinstall/suite_commands.go` (106, 178, 425-440); `skills/do-work/tools/do-work-cli/internal/suiteinstall/update_transaction.go` (29, 119); `skills/do-work/tools/do-work-cli/internal/suiteinstall/install_transaction.go` (60); `skills/do-work/tools/do-work-cli/internal/archivefetch/archive_fetch.go` (419-422, 543-547)
- **How:** Delete the field, the function and the two archive helpers. Remove the two ToolDirectory lines in update_transaction_test.go.
- **What breaks:** The trap about os.Executable in prime-do-work-update.md becomes stale and should go too.
- **Reviewer 1:** All four items are dead in production code. I removed them in a copy: suiteinstall and archivefetch build, and their tests pass after small test edits. The auditor's list of needed edits is incomplete, see the next field.
- **Reviewer 2:** ToolDirectory is only declared and assigned, never read. shippedToolsDirectory is the only use of os.Executable in the module's production code. deadcode and staticcheck list archiveBytesReadable, and deadcode lists archiveIsReadable as unreachable from production. I removed all of it in a scratch copy and it builds: 18 + 2 + 1 + 9 lines plus the unused bytes import.
- **Also change (1):** Remove the `bytes` import in archive_fetch.go, or it does not compile. Replace the two test calls of archiveIsReadable in archive_fetch_test.go (lines 302 and 739). Remove the two ToolDirectory lines and the unused variable in update_transaction_test.go. Delete the os.Executable trap in prime-do-work-update.md.
- **Also change (2):** Two tests call archiveIsReadable (archive_fetch_test.go:302 and 739) and do not compile without it; the auditor's steps do not say so. Let them use archiveStreamReadable. The toolDirectory variable in update_transaction_test.go becomes unused as well. Remove the os.Executable trap from prime-do-work-update.md.

## cli-pipeline-11: The green-gate check still makes an exception for _dev/gate-runs log commits, which no repository here has ever had

- **Where:** `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence.go` (24, 190-203, 400-417); `skills/do-work/tools/do-work-cli/internal/resultmodel/result_model.go` (319); `skills/do-work/tools/do-work-cli/internal/gateevidence/gate_evidence_test.go` (35-41, 104-126)
- **How:** Delete gateLogPathPrefix, interveningCommitsAreGateLogs and the state gate_log_descendant_match. When the recorded revision is an older ancestor and no implementation hash was given, return the invalidated state directly.
- **What breaks:** One sentence in work-reference.md:371 ("That record includes any gate-created `_dev/gate-runs/` log commit"). result_model_test.go:259-284 uses the state as sample data and needs another value. The state name `invalidated_by_non_gate_log_commit` can stay or get a simpler name.
- **Reviewer 1:** _dev/gate-runs has 0 commits in every repository, and REQ-844 deleted the runner, which logged to $TMPDIR anyway. Trial: production code is 33 lines smaller net, and only the two tests for this exception fail (TestGreenGateEvidenceIdentityAndHistory line 40, TestGreenGateEvidenceTargetToleratesGateLogCommits). The change makes the check stricter: an empty commit, which counts as 'log only' today, will need one more gate run. The auditor missed an integration test that runs only with DO_WORK_HEAVY_TESTS=1, so routine tests stay green while the heavy lane goes red. The speed win is overstated, because the loop stops at the first non-log commit.
- **Reviewer 2:** The exception is unused. `git log --all -- _dev/gate-runs` is empty in every repository here, and REQ-844 confirms that the runner was removed as unused. My trial removed a net 65 lines.

Two corrections.
(1) It misses a test that will break silently. cmd/do-work-cli/gate_evidence_integration_test.go:51-60 commits a _dev/gate-runs log and expects gate_log_only_descendant. It runs only with DO_WORK_HEAVY_TESTS=1, so the normal test run stays green and the suite's heavy lane turns red.
(2) The stated win is wrong. The loop returns at the first commit that touches any other path, so today it normally costs one rev-list and one diff-tree, not one git command per commit.

Small behaviour change: an empty commit after a green gate still matches today and would invalidate the record afterwards.
- **Also change (1):** cmd/do-work-cli/gate_evidence_integration_test.go:50-57 (asserts gate_log_only_descendant; heavy lane only), the two unit tests above, and any doc line that names the gate_log_only_descendant status.
- **Also change (2):** gate_evidence_integration_test.go:50-60 (its later steps reuse the recorded revision from the log-only result), result_model_test.go:259-284, the now unused strings import in gate_evidence_test.go, and the sentence in work-reference.md:371. Run the heavy lane once after the change.
