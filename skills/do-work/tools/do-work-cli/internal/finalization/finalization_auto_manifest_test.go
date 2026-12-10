package finalization

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// autoManifestFixture is the REQ-760 planned-release fixture plus the judged
// inputs an action supplies: a commit message file and the release manifest the
// hand-built fixture manifest already names.
func autoManifestFixture(t *testing.T) (repositoryRoot, messagePath, releasePath, emitPath string) {
	t.Helper()
	repositoryRoot, handBuiltPath := seedPlannedReleaseFinalization(t)
	handBuiltBytes, err := os.ReadFile(handBuiltPath)
	if err != nil {
		t.Fatal(err)
	}
	var handBuilt Manifest
	if err := json.Unmarshal(handBuiltBytes, &handBuilt); err != nil {
		t.Fatal(err)
	}
	scratch := t.TempDir()
	messagePath = filepath.Join(scratch, "message.txt")
	if err := os.WriteFile(messagePath, []byte("[REQ-760] finalize planned release\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return repositoryRoot, messagePath, handBuilt.ReleaseManifestPath, filepath.Join(scratch, "manifest.json")
}

func runAutoManifest(repositoryRoot string, arguments ...string) resultmodel.CommandResult {
	return Handlers()[CommandFinalize](commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, arguments)
}

// assertNothingWritten pins the preflight contract: a refusal leaves no journal,
// no Git-private payload directory and no emitted manifest behind.
func assertNothingWritten(t *testing.T, repositoryRoot, requestID, emitPath string) {
	t.Helper()
	journalPath, payloadDirectory, err := journalLocations(repositoryRoot, requestID)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{journalPath, payloadDirectory, emitPath} {
		if _, statError := os.Lstat(path); !os.IsNotExist(statError) {
			t.Fatalf("refusal left %s behind (stat error %v)", path, statError)
		}
	}
}

func findingText(result resultmodel.CommandResult) string {
	parts := []string{}
	for _, finding := range result.Findings {
		parts = append(parts, finding.Code)
		parts = append(parts, finding.AffectedPaths...)
		parts = append(parts, finding.Evidence...)
	}
	return strings.Join(parts, "\n")
}

// Pins the reported failure: sessions hand-built this manifest and learned
// commit_paths from refusals. The emitted file must carry the planner's exact
// required set and be accepted unchanged by the existing finalize --manifest.
func TestFinalizeAutoManifestEmitsAManifestFinalizeAccepts(t *testing.T) {
	repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--provenance", "primary_commit", "--release-manifest", releasePath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("auto-manifest emit result = %#v", result)
	}
	journalPath, _, err := journalLocations(repositoryRoot, "REQ-760")
	if err != nil {
		t.Fatal(err)
	}
	if _, statError := os.Lstat(journalPath); !os.IsNotExist(statError) {
		t.Fatalf("--emit wrote a journal at %s", journalPath)
	}
	emittedBytes, err := os.ReadFile(emitPath)
	if err != nil {
		t.Fatal(err)
	}
	var emitted Manifest
	if err := json.Unmarshal(emittedBytes, &emitted); err != nil {
		t.Fatal(err)
	}
	wantPaths := []string{"CHANGELOG.md", "VERSION", "do-work/CHECKPOINT.md", "do-work/archive/REQ-760.md", "do-work/working/REQ-760.md"}
	if !slices.Equal(emitted.CommitPaths, wantPaths) {
		t.Fatalf("emitted commit_paths = %v, want %v", emitted.CommitPaths, wantPaths)
	}
	if emitted.ReleaseAt == "" || emitted.ReleaseAt != emitted.CompletedAt {
		t.Fatalf("release_at = %q, completed_at = %q", emitted.ReleaseAt, emitted.CompletedAt)
	}

	finalized := runAutoManifest(repositoryRoot, "--manifest", emitPath)
	if finalized.Outcome != resultmodel.OutcomeSuccess || len(finalized.Finalizations) != 1 || finalized.Finalizations[0].Phase != string(PhaseCleanupComplete) {
		t.Fatalf("finalize --manifest on the emitted file = %#v", finalized)
	}
}

// Pins the preflight order: a staged unrelated path must refuse before any
// journal, payload directory or emitted file exists, and name what is staged.
func TestFinalizeAutoManifestRefusesAStagedPathBeforeAnyJournal(t *testing.T) {
	repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
	writeFinalizationFile(t, repositoryRoot, "unrelated.txt", "staged by someone else\n")
	runFinalizationGit(t, repositoryRoot, "add", "unrelated.txt")
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--provenance", "primary_commit", "--release-manifest", releasePath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeRefused || resultmodel.ExitCode(result.Outcome) != 1 {
		t.Fatalf("staged-path result = %#v", result)
	}
	if !strings.Contains(findingText(result), "unrelated.txt") {
		t.Fatalf("refusal does not name the staged path: %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
}

// Pins "the judged fields are never invented": without the commit message the
// command refuses and names the missing flag.
func TestFinalizeAutoManifestRefusesWithoutAMessageFile(t *testing.T) {
	repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--provenance", "primary_commit", "--release-manifest", releasePath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeRefused || resultmodel.ExitCode(result.Outcome) != 1 {
		t.Fatalf("missing message-file result = %#v", result)
	}
	if !strings.Contains(findingText(result), "--message-file") {
		t.Fatalf("refusal does not name --message-file: %s", findingText(result))
	}
	if _, statError := os.Lstat(emitPath); !os.IsNotExist(statError) {
		t.Fatalf("refusal emitted %s", emitPath)
	}

	// Without --emit the command would finalize past the advance phase gate
	// (review F1), so it refuses and points at advance instead.
	result = runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--provenance", "primary_commit", "--release-manifest", releasePath)
	if result.Outcome != resultmodel.OutcomeRefused || !strings.Contains(findingText(result), "--emit") {
		t.Fatalf("missing --emit result = %#v", result)
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
}

// Pins the version preflight: when the project version no longer matches the
// release manifest's old version, the release planner's refusal surfaces before
// any payload is adopted into the Git-private directory.
func TestFinalizeAutoManifestRefusesAStaleReleaseVersionBeforeWriting(t *testing.T) {
	repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
	writeFinalizationFile(t, repositoryRoot, "VERSION", "1.0.1\n")
	runFinalizationGit(t, repositoryRoot, "commit", "-qam", "someone else released 1.0.1")
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--provenance", "primary_commit", "--release-manifest", releasePath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeRefused || resultmodel.ExitCode(result.Outcome) != 1 {
		t.Fatalf("stale release result = %#v", result)
	}
	if !strings.Contains(findingText(result), "RELEASE-PREIMAGE-STALE") {
		t.Fatalf("refusal does not carry RELEASE-PREIMAGE-STALE: %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
}

// The failure this pins: REQ-782's integrator used finalize --auto-manifest, so a
// manifest field reachable only by hand-built manifests would not have let them
// finalize with the last merge c366ea2c and list the first merge 9ccc9ef5.
func TestFinalizeAutoManifestEmitsEarlierMergeHashes(t *testing.T) {
	repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
	first := commitTouching(t, repositoryRoot, "src/first-merge.txt")
	last := commitTouching(t, repositoryRoot, "src/last-merge.txt")
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--provenance", "supplied_commit", "--implementation-hash", last, "--earlier-merge-hash", first,
		"--release-manifest", releasePath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("auto-manifest with --earlier-merge-hash result = %#v", result)
	}
	emittedBytes, err := os.ReadFile(emitPath)
	if err != nil {
		t.Fatal(err)
	}
	var emitted Manifest
	if err := json.Unmarshal(emittedBytes, &emitted); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(emitted.EarlierMergeHashes, []string{first}) {
		t.Fatalf("emitted earlier_merge_hashes = %v, want [%s]", emitted.EarlierMergeHashes, first)
	}
}

// Pins review M1 of REQ-784: finalize --auto-manifest ran its dry run before the
// provenance check, so in a maintainer checkout a bad --earlier-merge-hash (or an
// earlier merge under primary_commit) was refused by the release guard as
// FINALIZATION-PREPARE-REFUSED instead of as input naming earlier_merge_hashes.
func TestFinalizeAutoManifestRefusesABadEarlierMergeBeforeTheDryRun(t *testing.T) {
	for _, testCase := range []struct {
		name, provenance, earlier, wantReason string
	}{
		{name: "non-hex earlier merge", provenance: ProvenanceSuppliedCommit, earlier: "not-a-hash", wantReason: "not a 7-40 lowercase hex"},
		{name: "valid-hex earlier merge that names no commit", provenance: ProvenanceSuppliedCommit, earlier: strings.Repeat("deadbeef", 5), wantReason: "does not resolve to a commit"},
		{name: "primary_commit provenance with an earlier merge", provenance: ProvenancePrimaryCommit, wantReason: "primary_commit provenance forbids earlier_merge_hashes"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot, messagePath, releasePath, emitPath := autoManifestFixture(t)
			seedMaintainerSuite(t, repositoryRoot)
			first := commitTouching(t, repositoryRoot, "_dev/tests/first.sh")
			last := commitTouching(t, repositoryRoot, "_dev/tests/last.sh")
			arguments := []string{"--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
				"--message-file", messagePath, "--provenance", testCase.provenance, "--release-manifest", releasePath, "--emit", emitPath}
			earlier := testCase.earlier
			if testCase.provenance == ProvenanceSuppliedCommit {
				arguments = append(arguments, "--implementation-hash", last)
			} else {
				earlier = first
			}
			arguments = append(arguments, "--earlier-merge-hash", earlier)
			result := runAutoManifest(repositoryRoot, arguments...)
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-INPUT" {
				t.Fatalf("expected one FINALIZATION-AUTO-INPUT refusal, got %s", findingText(result))
			}
			if text := findingText(result); !strings.Contains(text, "earlier_merge_hashes") || !strings.Contains(text, testCase.wantReason) {
				t.Fatalf("refusal does not name earlier_merge_hashes with %q: %s", testCase.wantReason, text)
			}
			assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
		})
	}
}

// changelogEntryFixture is a maintainer-suite release: the root VERSION and
// CHANGELOG.md, a second VERSION file, a version.md current-version line and a
// second byte-identical changelog, all on 1.0.0, plus a shipped implementation
// commit. A builder that skipped mirror discovery would leave the second set
// behind and the planner would refuse RELEASE-MIRROR-UNDECLARED.
func changelogEntryFixture(t *testing.T, entryHeading string) (repositoryRoot, messagePath, entryPath, emitPath, implementationHash string) {
	t.Helper()
	repositoryRoot, _ = seedPlannedReleaseFinalization(t)
	changelog := "# Changelog\n\n## 1.0.0 — Seed\n"
	writeFinalizationFile(t, repositoryRoot, "suite/modules.tsv", "source\tdestination\nskills/do-work\t.claude/skills/do-work\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/VERSION", "1.0.0\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/actions/version.md", "# Version\n\n**Current version**: 1.0.0\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/CHANGELOG.md", changelog)
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed maintainer mirrors")
	implementationHash = commitTouching(t, repositoryRoot, "skills/do-work/actions/work.md")
	scratch := t.TempDir()
	messagePath = filepath.Join(scratch, "message.txt")
	entryPath = filepath.Join(scratch, "entry.md")
	for path, contents := range map[string]string{
		messagePath: "[REQ-760] finalize planned release\n",
		entryPath:   entryHeading + "\n\nThe command builds the release itself.\n\n- Every mirror moves with it.\n",
	} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return repositoryRoot, messagePath, entryPath, filepath.Join(scratch, "manifest.json"), implementationHash
}

func changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash string) []string {
	return []string{"--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed", "--message-file", messagePath,
		"--provenance", "supplied_commit", "--implementation-hash", implementationHash, "--changelog-entry", entryPath, "--emit", emitPath}
}

// Pins the retro finding: releases were authored with a hand-copied payload
// script that hardcoded the mirror list and the changelog anchor. The command
// must build the whole release part from one entry file, cover every mirror the
// planner discovers, and emit a manifest that finalizes to cleanup complete.
func TestFinalizeAutoManifestBuildsTheReleaseFromAChangelogEntry(t *testing.T) {
	const heading = "## 1.0.1 — Builds Release From Entry (2026-12-08)"
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, heading)
	if err := os.WriteFile(emitPath, []byte("previous manifest"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("auto-manifest --changelog-entry result = %s", findingText(result))
	}
	var emitted Manifest
	emittedBytes, err := os.ReadFile(emitPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(emittedBytes, &emitted); err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(emitted.ReleaseManifestPath) == "" || !strings.HasPrefix(emitted.ReleaseManifestPath, filepath.Dir(emitPath)+string(filepath.Separator)) || emitted.ReleaseAt != emitted.CompletedAt {
		t.Fatalf("release_manifest_path = %q (emit %q), release_at = %q", emitted.ReleaseManifestPath, emitPath, emitted.ReleaseAt)
	}
	releaseFile, err := os.Open(emitted.ReleaseManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseFile.Close()
	release, err := publication.DecodeManifest(releaseFile, publication.OperationRelease)
	if err != nil {
		t.Fatal(err)
	}

	wantChangelog := "# Changelog\n\n" + heading + "\n\nThe command builds the release itself.\n\n- Every mirror moves with it.\n\n## 1.0.0 — Seed\n"
	readPayload := func(payload publication.PayloadFile) string {
		contents, err := os.ReadFile(payload.SourcePath)
		if err != nil {
			t.Fatal(err)
		}
		if payload.SHA256 != digestBytes(contents) {
			t.Fatalf("payload %s checksum %q does not match its bytes", payload.SourcePath, payload.SHA256)
		}
		return string(contents)
	}
	liveFile := func(path string) string {
		contents, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		return string(contents)
	}
	if release.Release.OldVersion != "1.0.0" || release.Release.NewVersion != "1.0.1" || !release.Release.MaintainerRelease {
		t.Fatalf("release versions = %q to %q, maintainer = %t", release.Release.OldVersion, release.Release.NewVersion, release.Release.MaintainerRelease)
	}
	wantNewVersion := map[string]string{"VERSION": "1.0.1\n", "skills/do-work/VERSION": "1.0.1\n", "skills/do-work/actions/version.md": "# Version\n\n**Current version**: 1.0.1\n"}
	targetPaths := []string{}
	for _, target := range release.Release.Targets {
		targetPaths = append(targetPaths, target.Path)
		if got := readPayload(target.NewPayload); got != wantNewVersion[target.Path] {
			t.Fatalf("new payload of %s = %q, want %q", target.Path, got, wantNewVersion[target.Path])
		}
		if readPayload(target.ExpectedPayload) != liveFile(target.Path) {
			t.Fatalf("expected payload of %s is not the live file", target.Path)
		}
	}
	changelogPaths := []string{}
	for _, changelog := range release.Release.Changelogs {
		changelogPaths = append(changelogPaths, changelog.Path)
		if got := readPayload(changelog.NewPayload); got != wantChangelog {
			t.Fatalf("new changelog payload of %s = %q, want %q", changelog.Path, got, wantChangelog)
		}
		if readPayload(changelog.ExpectedPayload) != liveFile(changelog.Path) {
			t.Fatalf("expected changelog payload of %s is not the live file", changelog.Path)
		}
	}
	if !slices.Equal(targetPaths, []string{"VERSION", "skills/do-work/VERSION", "skills/do-work/actions/version.md"}) || !slices.Equal(changelogPaths, []string{"CHANGELOG.md", "skills/do-work/CHANGELOG.md"}) {
		t.Fatalf("release targets = %v, changelogs = %v", targetPaths, changelogPaths)
	}

	finalized := runAutoManifest(repositoryRoot, "--manifest", emitPath)
	if finalized.Outcome != resultmodel.OutcomeSuccess || len(finalized.Finalizations) != 1 || finalized.Finalizations[0].Phase != string(PhaseCleanupComplete) {
		t.Fatalf("finalize --manifest on the emitted file = %#v", finalized)
	}
	if liveFile("skills/do-work/VERSION") != "1.0.1\n" || liveFile("skills/do-work/CHANGELOG.md") != wantChangelog {
		t.Fatal("finalizing did not move the mirrors to the new version")
	}
}

// Pins "a wrong heading version writes nothing": a version that is not the next
// patch or minor must never become a release, and the refusal must leave no
// payload folder, journal or emitted manifest behind.
func TestFinalizeAutoManifestRefusesAChangelogEntryWithTheWrongVersion(t *testing.T) {
	for _, testCase := range []struct{ name, heading, wantCode string }{
		{"skips a patch", "## 1.0.2 — Skipped Patch (2026-12-08)", "FINALIZATION-AUTO-RELEASE-VERSION"},
		{"repeats the live version", "## 1.0.0 — Same Version (2026-12-08)", "FINALIZATION-AUTO-RELEASE-VERSION"},
		{"a minor with a patch left over", "## 1.1.1 — Dirty Minor (2026-12-08)", "FINALIZATION-AUTO-RELEASE-VERSION"},
		{"no version in the heading", "## Builds Release From Entry (2026-12-08)", "FINALIZATION-AUTO-RELEASE-ENTRY"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, testCase.heading)
			result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != testCase.wantCode {
				t.Fatalf("expected one %s refusal, got %s", testCase.wantCode, findingText(result))
			}
			assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
			assertNoReleaseFolder(t, emitPath)
		})
	}
}

// Pins the two release inputs as exclusive: a hand-built manifest and a built
// one cannot both name the release part.
func TestFinalizeAutoManifestRefusesBothReleaseFlagsAtOnce(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, "## 1.0.1 — Both Flags (2026-12-08)")
	arguments := append(changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash), "--release-manifest", filepath.Join(t.TempDir(), "release.json"))
	result := runAutoManifest(repositoryRoot, arguments...)
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-INPUT" || !strings.Contains(findingText(result), "--changelog-entry") {
		t.Fatalf("expected one FINALIZATION-AUTO-INPUT refusal naming --changelog-entry, got %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
}

// Pins the cleanup: the built release folder exists before the planner's dry
// run, so a planner refusal (here a title the changelog already carries) must
// remove it instead of leaving payload files beside a manifest never emitted.
func TestFinalizeAutoManifestRemovesTheBuiltReleaseWhenThePlannerRefuses(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, "## 1.0.1 — Seed (2026-12-08)")
	result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
	if result.Outcome != resultmodel.OutcomeRefused || !strings.Contains(findingText(result), "RELEASE-CHANGELOG-ENTRY-DUPLICATE") {
		t.Fatalf("expected the planner's duplicate-title refusal, got %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
	assertNoReleaseFolder(t, emitPath)
}

// assertNoReleaseFolder pins that a refusal leaves no built release folder beside the emit path.
func assertNoReleaseFolder(t *testing.T, emitPath string) {
	t.Helper()
	left, err := filepath.Glob(emitPath + ".release*")
	if err != nil || len(left) != 0 {
		t.Fatalf("refusal left release folders behind: %v (glob error %v)", left, err)
	}
}

func emittedRelease(t *testing.T, emitPath string) publication.Manifest {
	t.Helper()
	var emitted Manifest
	emittedBytes, err := os.ReadFile(emitPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(emittedBytes, &emitted); err != nil {
		t.Fatal(err)
	}
	releaseFile, err := os.Open(emitted.ReleaseManifestPath)
	if err != nil {
		t.Fatal(err)
	}
	defer releaseFile.Close()
	release, err := publication.DecodeManifest(releaseFile, publication.OperationRelease)
	if err != nil {
		t.Fatal(err)
	}
	return release
}

// Pins review C1: a refused run once removed the folder of an earlier successful
// emission (its manifest then named missing payloads) and any unrelated file in
// a folder of the same name. A refusal may remove only what its own run created.
func TestFinalizeAutoManifestRefusalLeavesEarlierEmissionsAndOtherFilesAlone(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, "## 1.0.1 — First Emission (2026-12-08)")
	if first := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...); first.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("first emission = %s", findingText(first))
	}
	earlier := emittedRelease(t, emitPath)
	sentinel := filepath.Join(emitPath+".release", "sentinel.txt")
	if err := os.MkdirAll(filepath.Dir(sentinel), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sentinel, []byte("not ours\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// The retry reuses the same emit path and a title the changelog already carries.
	if err := os.WriteFile(entryPath, []byte("## 1.0.1 — Seed (2026-12-08)\n\nRetry.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	retry := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
	if retry.Outcome != resultmodel.OutcomeRefused || !strings.Contains(findingText(retry), "RELEASE-CHANGELOG-ENTRY-DUPLICATE") {
		t.Fatalf("expected the planner's duplicate-title refusal, got %s", findingText(retry))
	}
	if contents, err := os.ReadFile(sentinel); err != nil || string(contents) != "not ours\n" {
		t.Fatalf("refusal touched the sentinel file: %q, %v", contents, err)
	}
	for _, target := range earlier.Release.Targets {
		if _, err := os.Stat(target.NewPayload.SourcePath); err != nil {
			t.Fatalf("refusal deleted the earlier emission's payload: %v", err)
		}
	}
	if _, err := os.Stat(earlier.Release.Changelogs[0].NewPayload.SourcePath); err != nil {
		t.Fatalf("refusal deleted the earlier emission's changelog payload: %v", err)
	}
	// Only the earlier emission's folder and the sentinel folder remain.
	if left, _ := filepath.Glob(emitPath + ".release*"); len(left) != 2 {
		t.Fatalf("release folders after the refused retry = %v, want the earlier two", left)
	}
}

func TestFinalizeAutoManifestRefusesChangelogEntryEmitInsideRepository(t *testing.T) {
	repositoryRoot, messagePath, entryPath, _, implementationHash := changelogEntryFixture(t, "## 1.0.1 — Emit Guard (2026-12-08)")
	alias := filepath.Join(t.TempDir(), "working")
	if err := os.Symlink(filepath.Join(repositoryRoot, "do-work", "working"), alias); err != nil {
		t.Fatal(err)
	}
	emitPaths := []string{
		filepath.Join(repositoryRoot, "root.json"),
		filepath.Join("do-work", "working", "nested.json"),
		filepath.Join(alias, "linked.json"),
	}
	// Some filesystems accept multiple case spellings of the same directory.
	if caseAlias := strings.ToUpper(repositoryRoot); caseAlias != repositoryRoot {
		if _, err := os.Stat(caseAlias); err == nil {
			emitPaths = append(emitPaths, filepath.Join(caseAlias, "case.json"))
		}
	}
	for _, emit := range emitPaths {
		t.Run(filepath.Base(emit), func(t *testing.T) {
			result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emit, implementationHash)...)
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-INPUT" || !slices.Contains(result.Findings[0].AffectedPaths, emit) {
				t.Fatalf("expected FINALIZATION-AUTO-INPUT naming %q, got %s", emit, findingText(result))
			}
			path := emit
			if !filepath.IsAbs(path) {
				path = filepath.Join(repositoryRoot, path)
			}
			assertNothingWritten(t, repositoryRoot, "REQ-760", path)
			assertNoReleaseFolder(t, path)
		})
	}
}

func TestFinalizeAutoManifestRefusesDirectoryOrSymlinkEmitBeforeWrites(t *testing.T) {
	root, message, entry, outsideEmit, hash := changelogEntryFixture(t, "## 1.0.1 — Emit File (2026-12-10)")
	scratch := filepath.Dir(outsideEmit)
	liveTarget := filepath.Join(root, "do-work", "working", "live.json")
	danglingTarget := filepath.Join(root, "do-work", "working", "absent.json")
	if err := os.WriteFile(liveTarget, []byte("original"), 0o600); err != nil {
		t.Fatal(err)
	}
	for link, target := range map[string]string{"root-link": root, "live-link": liveTarget, "dangling-link": danglingTarget} {
		if err := os.Symlink(target, filepath.Join(scratch, link)); err != nil {
			t.Fatal(err)
		}
	}
	plannerScratch := t.TempDir()
	t.Setenv("TMPDIR", plannerScratch)
	for _, tc := range []struct{ name, emit string }{
		{"root", root},
		{"root slash", root + string(filepath.Separator)},
		{"dot", "."},
		{"outside directory", scratch},
		{"root symlink", filepath.Join(scratch, "root-link")},
		{"live symlink", filepath.Join(scratch, "live-link")},
		{"dangling symlink", filepath.Join(scratch, "dangling-link")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Clean(tc.emit)
			if path == "." {
				path = root
			}
			// A create followed by cleanup still changes the parent directory's mtime.
			parents := []string{filepath.Dir(path), plannerScratch}
			stamp := time.Unix(1_000_000_000, 0)
			for _, parent := range parents {
				if err := os.Chtimes(parent, stamp, stamp); err != nil {
					t.Fatal(err)
				}
			}
			result := runAutoManifest(root, changelogEntryArguments(message, entry, tc.emit, hash)...)
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-INPUT" || !slices.Contains(result.Findings[0].AffectedPaths, tc.emit) {
				t.Errorf("expected FINALIZATION-AUTO-INPUT naming %q, got %s", tc.emit, findingText(result))
			}
			for _, parent := range parents {
				info, err := os.Stat(parent)
				if err != nil {
					t.Fatal(err)
				}
				if !info.ModTime().Equal(stamp) {
					t.Errorf("refusal changed directory entries in %s", parent)
				}
			}
			assertNoReleaseFolder(t, path)
		})
	}
	if got, err := os.ReadFile(liveTarget); err != nil || string(got) != "original" {
		t.Errorf("live symlink target changed (read error %v)", err)
	}
	if _, err := os.Lstat(danglingTarget); !os.IsNotExist(err) {
		t.Errorf("dangling symlink target no longer absent (stat error %v)", err)
	}
}

// Pins review C1: an emit path under a folder that does not exist yet is refused
// without creating that folder or anything in it.
func TestFinalizeAutoManifestRefusesAMissingEmitFolderWithoutCreatingIt(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, "## 1.0.1 — New Folder (2026-12-08)")
	emitPath = filepath.Join(filepath.Dir(emitPath), "not-yet", "manifest.json")
	result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
	if result.Outcome != resultmodel.OutcomeRefused {
		t.Fatalf("expected a refusal, got %s", findingText(result))
	}
	if _, statError := os.Lstat(filepath.Dir(emitPath)); !os.IsNotExist(statError) {
		t.Fatalf("refusal created %s (stat error %v)", filepath.Dir(emitPath), statError)
	}
}

// Pins review C2: failed work carries no release, so --changelog-entry on a
// failure transition is refused before any payload exists.
func TestFinalizeAutoManifestRefusesAChangelogEntryOnAFailureTransition(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, _ := changelogEntryFixture(t, "## 1.0.1 — Failed Work (2026-12-08)")
	errorPath := filepath.Join(filepath.Dir(emitPath), "error.txt")
	if err := os.WriteFile(errorPath, []byte("it failed\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "fail", "--failure-type", "code", "--failure-error-file", errorPath,
		"--message-file", messagePath, "--provenance", "primary_commit", "--changelog-entry", entryPath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-INPUT" || !strings.Contains(findingText(result), "--changelog-entry") {
		t.Fatalf("expected one FINALIZATION-AUTO-INPUT refusal naming --changelog-entry, got %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
	assertNoReleaseFolder(t, emitPath)
}

// Pins review C3: only the first line of the entry was checked, so a second
// release heading in the file went into the changelog as a second release.
func TestFinalizeAutoManifestRefusesAnEntryWithTwoReleaseHeadings(t *testing.T) {
	repositoryRoot, messagePath, entryPath, emitPath, implementationHash := changelogEntryFixture(t, "## 1.0.1 — Two Headings (2026-12-08)")
	if err := os.WriteFile(entryPath, []byte("## 1.0.1 — Two Headings (2026-12-08)\n\n```\n## 9.0.0 — Smuggled (2026-12-08)\n```\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := runAutoManifest(repositoryRoot, changelogEntryArguments(messagePath, entryPath, emitPath, implementationHash)...)
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-AUTO-RELEASE-ENTRY" {
		t.Fatalf("expected one FINALIZATION-AUTO-RELEASE-ENTRY refusal, got %s", findingText(result))
	}
	assertNothingWritten(t, repositoryRoot, "REQ-760", emitPath)
	assertNoReleaseFolder(t, emitPath)
}

// Pins review C4: ownership came from path spelling, so a workspace member's
// VERSION in a consumer repository became a maintainer mirror. Only a module
// root declared in suite/modules.tsv makes a maintainer mirror.
func TestFinalizeAutoManifestKeepsAConsumerWorkspaceMemberProjectOwned(t *testing.T) {
	repositoryRoot, _ := seedPlannedReleaseFinalization(t)
	writeFinalizationFile(t, repositoryRoot, "package.json", `{"name":"app","workspaces":["packages/*"]}`)
	writeFinalizationFile(t, repositoryRoot, "packages/child/package.json", `{"name":"child"}`)
	writeFinalizationFile(t, repositoryRoot, "packages/child/VERSION", "1.0.0\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed workspace member")
	scratch := t.TempDir()
	messagePath, entryPath, emitPath := filepath.Join(scratch, "message.txt"), filepath.Join(scratch, "entry.md"), filepath.Join(scratch, "manifest.json")
	for path, contents := range map[string]string{messagePath: "[REQ-760] finalize planned release\n", entryPath: "## 1.0.1 — Consumer Release (2026-12-08)\n\nDone.\n"} {
		if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	result := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed", "--message-file", messagePath,
		"--provenance", "primary_commit", "--changelog-entry", entryPath, "--emit", emitPath)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("consumer auto-manifest result = %s", findingText(result))
	}
	release := emittedRelease(t, emitPath).Release
	if release.MaintainerRelease || len(release.RequiredMirrors) != 0 || !slices.Equal(release.ProjectOwnedTargets, []string{"CHANGELOG.md", "VERSION", "packages/child/VERSION"}) {
		t.Fatalf("consumer ownership: maintainer=%t, mirrors=%v, project-owned=%v", release.MaintainerRelease, release.RequiredMirrors, release.ProjectOwnedTargets)
	}
}
