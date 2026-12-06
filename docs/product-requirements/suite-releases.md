# Suite releases

A suite release identifies the version delivered to projects that install do-work. The [module declaration](../../suite/modules.tsv) defines the distribution. The [work pipeline](work-pipeline.md#publish-release-payloads-through-the-owner) supplies release intent and finalization; [suite update](suite-update.md) describes how an installed project consumes the result.

## Deciding what ships

### Release a delivered change to the suite

- **Rule:** A change to the implementation shipped under a declared module root or the suite declaration directory earns a release. This includes shipped instructions and modules without their own VERSION file. Maintainer-only changes such as tests under `_dev/`, request records and repository requirements documents do not earn a version bump. Release metadata alone, link maintenance performed by a lifecycle transition, and a verified no-change repair do not qualify. Failed or cancelled work carries no release.
- **Reason:** The version tells consumers when their installed content has changed. A test-only change previously caused several unnecessary bumps.
- **Proof:** `TestReleaseRefusedWhenTheImplementationShipsNothing`, `TestPrimaryReleaseRequiresAnActualShippedAllowlistChange`, `TestReleaseGuardIgnoresClosureLinkRewrites` and `TestRecoverFinalizationAlreadyGreenNoReleaseManifest`.

### Attribute the change to this request

- **Rule:** For a landed implementation the guard reads the supplied commit’s first-parent diff. If remediation landed in several merges, include this request’s earlier merges in order. With primary-commit provenance, count only the pending implementation paths in the manifest’s commit footprint. A change to dependencies or configuration in a release-owned manifest still counts as a functional edit when the version-only change is removed from the comparison.
- **Reason:** An intervening delivery by another request cannot supply eligibility, and ownership of a version field does not make the entire manifest release metadata.
- **Proof:** `TestReleaseGuardReadsAMergeByItsFirstParent`, `TestReleaseGuardCountsEveryListedMergeOfTheRequest`, `TestReleaseGuardUsesCommitPathsUnderPrimaryCommitProvenance` and `TestReleaseGuardDistinguishesFunctionalManifestEdits`.

## Versions and files

### Choose an increasing version for the delivered change

- **Rule:** Choose the bump by the delivered behavior. A breaking change takes precedence over an addition, and a fix takes a patch bump. Below 1.0 a breaking change advances the minor version. When the evidence does not justify the larger bump, use the smaller one. Publication requires valid versions and a strict increase. The [pipeline rule](work-pipeline.md#publish-release-payloads-through-the-owner) covers version-source selection.
- **Reason:** A version communicates compatibility and gives update checks a consistent ordering.
- **Proof:** `TestBuildReleasePlanRefusesNonMonotonicAndInstalledMetadata`. Compare the minor release for the revised retirement summary in the [changelog](../../CHANGELOG.md) with its later patch for a comment correction.

### Account for every owned target exactly once

- **Rule:** Declare each publication path exactly once as a project target or a required maintainer mirror. In this repository the root VERSION and changelog are project targets. The core package VERSION, its version action and its installed changelog mirror the release. The other shipped modules ride the suite version. A consumer project cannot declare maintainer mirrors or publish into its installed copy of the suite.
- **Reason:** A partial update makes the installer, launcher or version command advertise a different release.
- **Proof:** `TestBuildReleasePlanRequiresExactOwnershipPartition`, `TestBuildReleasePlanAcceptsDeclaredMaintainerMirrors` and `TestBuildReleasePlanRefusesOwnedMarkdownVersionMirrors`. Run `_dev/tests/suite-manifest-contract.sh` to check the VERSION files and version action agree.

### Discover mirrors by ownership and content

- **Rule:** Determine ownership from the repository root, declared versioned modules and tracked workspace declarations. Check every owned version mirror carrying the old version and every owned changelog matching the preimage. Missing declarations or unreadable ownership evidence refuse publication. Update an existing tracked lockfile only when it records the changed package’s own version. Preserve dependency versions, unrelated members and independently versioned components.
- **Reason:** The same version string can occur in unrelated packages, while the same package version can appear several times in one lockfile.
- **Proof:** `TestBuildReleasePlanRefusesUndeclaredMirrorsLeftOnOldVersion`, `TestBuildReleasePlanIgnoresIndependentComponentSharingTheOldVersion`, `TestBuildReleasePlanRefusesWhenMirrorEnumerationFails` and `TestREQ565ChangedNPMRootRequiresEveryPresentRootVersionCopy`.

## Release notes and publication

### Give each version one recognizable entry

- **Rule:** Put the newest entry first in the root changelog. Use a unique heading with the version, a descriptive title and the date. State what the user receives in one or two short sentences, with specific bullets when useful. Preserve earlier entries and links to dated history. Keep the installed changelog byte-for-byte identical. The entry key and title must both be absent from the preimage and unique in the replacement.
- **Reason:** A reader scanning either the repository or an installed copy should find the same delivery under the same heading.
- **Proof:** Run `_dev/tests/shipped-package-reference-contract.sh`. In a disposable checkout, submit a release dry run with an existing title, then with different root and installed changelog bytes. Expect a duplicate-entry or divergent-mirror finding respectively.

### Keep release history reachable after a move

- **Rule:** Link from shipped files to repository-only dated history with this repository’s canonical GitHub blob URL. Keep the referenced target tracked. When moving linked history, check references into the moved files and relative references from inside them. Lifecycle changes use the [shared link rules](core-cli.md#markdown-links-to-moved-files).
- **Reason:** Dated history is excluded from the installed distribution. A valid-looking URL or an old relative link can still name a missing file.
- **Proof:** Run `_dev/tests/shipped-package-reference-contract.sh` against the root and installed changelog. Follow a dated archive link from the installed changelog and its return link back to the current changelog.

### Publish against exact prior contents

- **Rule:** The release plan declares old and new versions and exact expected and replacement bytes. Verify all paths, preimages, increasing versions, mirror agreement, and the changelog insertion anchor before writing. A new changelog may be bootstrapped at an absent target. A dry run reports the planned changes. For a closing request the finalizer publishes the approved payload with the archive and records its provenance. Recovery checks the intended target set and refuses ambiguous ownership or a partially configured release.
- **Reason:** A stale or concurrent plan must not overwrite somebody else’s release, and recovery must be able to identify exactly what landed.
- **Proof:** `TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting`, `TestBuildReleasePlanBootstrapsChangelogWithoutVersionFile`, `TestRecoverFinalizationRefusesPartialConfiguredReleaseMirrors` and `TestRecoverFinalizationAcceptsSuiteMirrorsWithMaintainerTopology`.

### Publish binaries for the version consumers request

- **Rule:** A push changing root VERSION on main triggers the binary release workflow; it also supports a manual run. Build the CLI without cgo for Linux and macOS on amd64 and arm64. Publish the four platform-named binaries and their SHA256SUMS at the tag formed by prefixing the suite version with `v`. A new tag targets the workflow’s source commit. An existing release receives replacement assets. The [launcher contract](core-cli.md#without-usable-go-a-checked-prebuilt-binary-runs) governs retrieval and verification.
- **Reason:** An installation without a usable Go toolchain needs a verifiable binary for the version and platform it requested.
- **Proof:** On a completed [binary release workflow](../../.github/workflows/release-binaries.yml), compare the new tag target with its build SHA, download the four assets and run `sha256sum -c SHA256SUMS` in their directory. Each published filename must appear once and verify.

## Pending questions

None open.
