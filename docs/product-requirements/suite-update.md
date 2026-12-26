# Suite Update and Install: Product Rules

The rules in force for installing and updating the four-module do-work suite inside a consumer project. Area map row: `suite-update` in [areas.md](areas.md). Code and traps: [`prime-do-work-update.md`](../../skills/do-work/tools/prime-do-work-update.md).

Go test names below live in `skills/do-work/tools/do-work-cli/internal/<package>/`. Shell case labels live in `_dev/tests/update-script-behavior.sh`.

## Where it runs

### Updates only a project-local install
- **Rule:** The update refuses when the installed `do-work` skill is not inside the project root it was given.
- **Reason:** A shared or global install serves other projects, and one project must never overwrite it.
- **Proof:** `suiteinstall` `TestASkillOutsideTheProjectIsRefused`.

### The project root is a Git worktree root
- **Rule:** Install and update refuse unless the project root is a Git repository and is exactly its worktree root, not a subfolder.
- **Reason:** Recovery restores the Git index and compares against Git, so it needs one known repository root.
- **Proof:** `suiteinstall` `TestANonGitProjectRootIsRefused` and `TestASubdirectoryOfTheWorktreeIsRefused`.

### Every entry point runs one command
- **Rule:** `just do-work-update`, `just run-do-work-update` and the version action for `do-work update` all run the one `do-work-cli update-suite` command. No entry point downloads, compares, confirms or writes on its own.
- **Reason:** One engine means one set of guards and one tested recovery path.
- **Proof:** `entry-point parity` in `_dev/tests/update-script-behavior.sh`.

## Choosing the version

### The installed version is read before anything else
- **Rule:** The update reads the installed version from the single `**Current version**:` line of `actions/version.md`, and refuses when it is not a plain `X.Y.Z` version.
- **Reason:** The update cannot compare versions it cannot read.
- **Proof:** `suitemanifest` `TestReadActionVersionTakesTheWholeRemainderAndCountsEveryMarker`.

### An equal version installs nothing
- **Rule:** When the upstream version equals the installed one, the update succeeds without installing and reports the skipped work `UPDATE-ALREADY-CURRENT`.
- **Reason:** Re-running an update must be safe and cheap.
- **Proof:** `suiteinstall` `TestAnUpToDateSuiteReportsSkippedWorkWithoutInstalling`.

### An older upstream is refused
- **Rule:** When the upstream version is older than the installed one, the update fails and changes nothing.
- **Reason:** A downgrade can drop fixes and migrations the project already depends on.
- **Proof:** `suiteinstall` `TestAnOlderUpstreamIsRefused`.

### Versions compare by number
- **Rule:** Versions compare major, then minor, then patch, each as a number.
- **Reason:** A text comparison puts `0.10.0` before `0.9.0`.
- **Proof:** `suiteinstall` `TestSemanticVersionComparisonOrdersEveryComponent`.

## Getting the archive

### Two fetch routes and one override
- **Rule:** Install and update fetch the upstream tarball over HTTP into a new private folder. When that fails, it comes from a shallow git clone repacked with `git archive`. `DO_WORK_UPSTREAM_URL` or `--upstream-url` replaces the source URL for one run. When every route fails, nothing changes.
- **Reason:** A rate limit or a proxy can block one route, and the override lets a blocked network use a mirror.
- **Proof:** `archivefetch` `TestAnUnreadableHttpDownloadFallsThroughToTheGitRoute`, `TestGitRouteHonoursExportIgnoreAfterSustainedRateLimiting`, `TestTotalFailurePreservesTheTargetAndLeavesNoScratch` and `TestUpstreamUrlFromEnvironmentHonoursTheEscapeHatch`.

### One download per update
- **Rule:** The update fetches and extracts the archive once and hands that extracted tree to the install transaction in the same process.
- **Reason:** A second download could fetch different bytes from the ones that were validated and compared.
- **Proof:** none yet.

### The manifest is checked before any write
- **Rule:** The suite manifest in the archive must pass validation and name exactly four modules before any project file is written.
- **Reason:** A malformed or path-traversing manifest could send writes outside the skill folders.
- **Proof:** `suitemanifest` `TestMalformedSuitesAreRejected`, `TestManifestWithReorderedRowsValidates`, and `TestCanonicalFixtureValidatesAndReportsItsFourModules`.

### The installed engine runs the update
- **Rule:** The already-installed `do-work-cli` runs the whole transaction. No script or Go source from the downloaded archive is built or run before the reviewed write.
- **Reason:** A downloaded archive is untrusted until the user confirms it.
- **Proof:** shell case `installer trust: uses installed transaction engine`.

## Confirming

### One confirmation, after every guard
- **Rule:** Every guard runs and the full diff of every managed path is shown before the single `[y/N]` confirmation. Every write happens after it.
- **Reason:** The user decides once, on the complete change, and a refusal never leaves a half-written project.
- **Proof:** `suiteinstall` `TestReservedRecipeCollisionIsRefusedBeforeAnyConfirmation`.

### Only an explicit yes confirms
- **Rule:** Only `y`, `Y`, `yes` or `YES` confirms. Any other answer, end of input or no input declines.
- **Reason:** An unattended run must never write.
- **Proof:** `suiteinstall` `TestConfirmationReadPreservesAffirmativeAndEOFBehavior`.

### Declining is a success that changes nothing
- **Rule:** A declined confirmation exits successfully, changes no file, and reports the skipped work `INSTALL-CANCELLED` (install) or `UPDATE-CANCELLED` (update).
- **Reason:** Saying no is a normal choice, not an error.
- **Proof:** `suiteinstall` `TestDecliningTheConfirmationChangesNothingAndReportsSkippedWork` and `TestACancelledUpdateIsSuccessWithSkippedWorkAndNoEnvironmentVariable`.

### Uncommitted changes are named before confirmation
- **Rule:** When a managed path has uncommitted changes, the review lists those paths and warns that confirming discards changes in the managed modules. A confirmed install also unstages the module paths, so a staged customisation cannot survive under the new bytes. The Justfile and settings are never unstaged.
- **Reason:** The user must know what a yes throws away.
- **Proof:** shell cases `dirty cancel: lists managed dirty path`, `dirty cancel: warns before confirmation` and `dirty confirm: …`.

### Progress text stays off standard output
- **Rule:** The review, the diff and progress lines go to the narration stream. Standard output carries only the rendered result.
- **Reason:** Callers parse the result, and narration mixed into it breaks them.
- **Proof:** `suiteinstall` `TestInstallNarrationNeverReachesStandardOutput`.

## What it writes

### Exactly the managed paths
- **Rule:** An install writes the four module folders under `.claude/skills/`, the marked recipe section of the Justfile, the marked communication-style section of the project's instructions file, and the do-work hooks in `.claude/settings.json`. It never writes `do-work/`, the knowledge base, application files, or bytes outside those marked sections.
- **Reason:** The project owns everything else, and the queue and knowledge base hold the project's own records.
- **Proof:** `suiteinstall` `TestFreshInstallWritesFourModulesAndEveryManagedConfiguration`; shell cases `partial failure: preserves queue runtime` and `partial failure: preserves KB runtime`.

### The instructions section follows the project's rules
- **Rule:** The communication-style section goes into `CLAUDE.md`. When `CLAUDE.md` holds an `@AGENTS.md` line and no section of its own, and `AGENTS.md` is a regular file, the section goes into `AGENTS.md` instead.
- **Reason:** Some projects keep all rules in `AGENTS.md` so that every agent tool reads them. Writing to `CLAUDE.md` there would add a second copy.
- **Proof:** `suiteinstall` `TestInstallKeepsManagedInstructionsInTheFileThatHoldsTheRules`.

### Bytes outside the markers are kept
- **Rule:** A reinstall keeps every byte and file mode outside the managed markers, and a second identical install changes nothing.
- **Reason:** Projects add their own recipes and instructions around the managed sections.
- **Proof:** `suiteinstall` `TestReinstallPreservesCustomBytesAndModesAndIsByteIdempotent`; `managedsection` `TestReplaceSectionPreservesSurroundingBytesAndTargetMode`.

### Reserved recipe names are not taken from the project
- **Rule:** When a project recipe or alias outside the managed section uses a name the managed section defines, the install refuses before confirmation and names every colliding definition.
- **Reason:** Two definitions with one name would break `just` or silently replace the project's recipe.
- **Proof:** `suiteinstall` `TestEveryShippedManagedDefinitionRejectsAnExteriorCollision`; `managedsection` `TestReservedRecipeCollisionNamesEverySortedCollidingDefinition`.

### The Justfile keeps its spelling
- **Rule:** The install uses the first existing file of `justfile`, `Justfile`, `.justfile` and keeps that exact name. With none, it creates `justfile`.
- **Reason:** A second Justfile with another spelling would change which file `just` reads.
- **Proof:** shell case `partial failure: preserves Justfile`.

### Settings composition keeps the project's settings
- **Rule:** The install adds the core SessionStart hook to `.claude/settings.json` once, removes the retired pipeline-guard Stop hook and the two retired memory hooks (`memory-session-start.sh` on SessionStart, `memory-stop-capture.sh` on Stop), and keeps every other key and its order.
- **Reason:** Settings hold the project's own configuration, and key order is part of what the owner wrote.
- **Proof:** `settingshooks` `TestComposeSettingsPreservesEveryUnrelatedKeyInItsOriginalOrder`, `TestFragmentEntriesAreAppendedOnlyOnce`, `TestRetiredPipelineGuardRemovalKeepsEveryOtherEntry`, `TestRetiredMemoryHooksAreRemovedByTheirShippedPaths` and `TestSessionStartKeepsItsPlaceWhenRemovalLeavesItEmpty`.

### No write through a symlink
- **Rule:** The install refuses when a managed destination is a symlink, resolves outside the project, or when a module in the archive contains a symlink.
- **Reason:** A symlink could redirect a managed write outside the project.
- **Proof:** `suiteinstall` `TestASymlinkedManagedDestinationIsRefused`; shell case `destination symlink: does not write outside project`.

## Verifying and recovering

### Every installed byte is checked
- **Rule:** After writing, the install compares every module folder with the archive and every configuration file with its validated candidate. It checks that `VERSION` and the `**Current version**:` line both carry the new version. The update then reads the installed version again.
- **Reason:** A write can fail silently, and a half-installed suite is worse than the old one.
- **Proof:** `suiteinstall` `TestAnAvailableUpdateInstallsAndVerifiesTheNewVersion`.

### A failed install restores everything
- **Rule:** Any failure after the first write restores the module folders, Justfile, settings, the instructions file and the Git index to their state before the install. Files the install created are removed.
- **Reason:** The project must end either fully updated or exactly as it was.
- **Proof:** `suiteinstall` `TestPostWriteValidationFailureRestoresExactManagedOriginals`; shell cases `partial failure: …`.

### An interrupted install recovers and exits 130
- **Rule:** A HUP, INT or TERM signal during the install stops the running step, restores the project as a failed write would, and exits 130. A signal that arrives after the install is verified keeps exit 0.
- **Reason:** A closed terminal or Ctrl-C must not leave a half-written suite.
- **Proof:** `suiteinstall` `TestBuiltInstallExits130AfterRecoveringASignalInterruptedMidWriteInstall`, `TestBuiltInstallAndUpdateExit130WhenSignalsInterruptBlockedConfirmation` and `TestBuiltInstallExitsZeroWhenASignalLandsAfterTheInstallIsVerified`.

## After a successful install

### The report gallery is rebuilt outside the transaction
- **Rule:** After a verified install, and after an update that installed files, the command regenerates `docs/report-gallery/index.html` with the installed toolbox. An equal-version update regenerates it only when the page is missing. A gallery failure prints one `Report gallery:` warning and never undoes the install.
- **Reason:** The gallery is a page derived from the installed suite, so it follows the new version, but it is not part of the suite.
- **Proof:** `suiteinstall` `TestReportGalleryRebuildsFromTheWrittenSuite`, `TestVersionChangingUpdateRendersInstalledGalleryLayout` and `TestReportGalleryWriteProblemsWarnOnceWithoutRecoveringTheSuite`.

### Loose reports get an organize hint
- **Rule:** A confirmed and verified install, and every successful update (updated, already current or declined), prints the `ai-report organize` hint when loose reports exist.
- **Reason:** Reports from older versions need the newer folder layout, and the user needs to know the command exists.
- **Proof:** `suiteinstall` `TestInstallAndUpdateRecommendOrganizeWhenReportsAreLoose`.

## Pending questions

None open.

- [x] `skills/do-work/actions/version.md` said an update changes nothing outside the module folders, the marked Just section and the hook settings, while the code also writes the marked `CLAUDE.md` section and regenerates the report gallery. → The code is right, and both changes are intentional. The guide was corrected in the same change (answered by the owner 2026-12-05).
