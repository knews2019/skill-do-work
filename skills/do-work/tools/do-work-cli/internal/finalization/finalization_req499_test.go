package finalization

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/releaseownership"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

var (
	cliBinaryOnce sync.Once
	cliBinaryPath string
	cliBinaryErr  error
)

func testCLIBinary(t *testing.T) string {
	t.Helper()
	cliBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "do-work-cli-test-*")
		if err != nil {
			cliBinaryErr = err
			return
		}
		registerFinalizationTempRoot(dir)
		bin := filepath.Join(dir, "do-work-cli")
		cmd := exec.Command("go", "build", "-o", bin, "../../cmd/do-work-cli")
		if output, buildErr := cmd.CombinedOutput(); buildErr != nil {
			cliBinaryErr = fmt.Errorf("build test CLI: %w\n%s", buildErr, output)
			return
		}
		cliBinaryPath = bin
	})
	if cliBinaryErr != nil {
		t.Fatalf("resolve test CLI binary: %v", cliBinaryErr)
	}
	return cliBinaryPath
}

func TestAffirmativeReleaseOwnershipRequiresRootedWorkspaceChain(t *testing.T) {
	tests := []struct {
		name             string
		files            map[string]string
		ownedPaths       []string
		unownedPaths     []string
		ownedManifests   []string
		unownedManifests []string
	}{
		{
			name: "nested npm workspace cannot own itself",
			files: map[string]string{
				"third_party/dependency/package.json": "{\"name\":\"dependency\",\"workspaces\":[\"packages/*\"]}\n",
				"third_party/dependency/VERSION":      "1.0.0\n",
			},
			unownedPaths: []string{"third_party/dependency/VERSION"}, unownedManifests: []string{"third_party/dependency/package.json"},
		},
		{
			name: "nested cargo workspace cannot own itself",
			files: map[string]string{
				"third_party/dependency/Cargo.toml": "[workspace]\nmembers = [\"crates/*\"]\n",
				"third_party/dependency/VERSION":    "1.0.0\n",
			},
			unownedPaths: []string{"third_party/dependency/VERSION"}, unownedManifests: []string{"third_party/dependency/Cargo.toml"},
		},
		{
			name: "nested uv workspace cannot own itself",
			files: map[string]string{
				"third_party/dependency/pyproject.toml": "[tool.uv.workspace]\nmembers = [\"packages/*\"]\n",
				"third_party/dependency/VERSION":        "1.0.0\n",
			},
			unownedPaths: []string{"third_party/dependency/VERSION"}, unownedManifests: []string{"third_party/dependency/pyproject.toml"},
		},
		{
			name: "repository-root chain owns nested workspace member",
			files: map[string]string{
				"package.json":                                "{\"name\":\"root\",\"workspaces\":[\"packages/*\"]}\n",
				"packages/owned/package.json":                 "{\"name\":\"owned\",\"workspaces\":[\"children/*\"]}\n",
				"packages/owned/children/widget/package.json": "{\"name\":\"widget\",\"version\":\"1.0.0\"}\n",
				"packages/owned/children/widget/VERSION":      "1.0.0\n",
			},
			ownedPaths: []string{"packages/owned/children/widget/VERSION"}, ownedManifests: []string{"package.json", "packages/owned/package.json", "packages/owned/children/widget/package.json"},
		},
		{
			name: "unrooted chain remains unowned",
			files: map[string]string{
				"package.json":                                        "{\"name\":\"root\",\"workspaces\":[\"packages/*\"]}\n",
				"third_party/dependency/package.json":                 "{\"name\":\"dependency\",\"workspaces\":[\"children/*\"]}\n",
				"third_party/dependency/children/widget/package.json": "{\"name\":\"widget\",\"version\":\"1.0.0\"}\n",
				"third_party/dependency/children/widget/VERSION":      "1.0.0\n",
			},
			unownedPaths: []string{"third_party/dependency/children/widget/VERSION"}, unownedManifests: []string{"third_party/dependency/package.json", "third_party/dependency/children/widget/package.json"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := newFinalizationRepository(t)
			for path, contents := range test.files {
				writeFinalizationFile(t, repositoryRoot, path, contents)
			}
			runFinalizationGit(t, repositoryRoot, "add", ".")
			runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed ownership graph")
			tracked, err := enumerateTrackedReleasePaths(repositoryRoot)
			if err != nil {
				t.Fatal(err)
			}
			trackedSet := map[string]bool{}
			for _, path := range tracked {
				trackedSet[filepath.ToSlash(filepath.Clean(path))] = true
			}
			ownership, err := releaseownership.AffirmativeOwnership(tracked, trackedSet, headReleaseImage(repositoryRoot))
			if err != nil {
				t.Fatal(err)
			}
			ownedPaths, ownedManifests := ownership.MetadataPaths, ownership.ProjectManifests
			for _, path := range test.ownedPaths {
				if !ownedPaths[path] {
					t.Errorf("owned path %s was not classified", path)
				}
			}
			for _, path := range test.unownedPaths {
				if ownedPaths[path] {
					t.Errorf("unowned path %s was classified", path)
				}
			}
			for _, path := range test.ownedManifests {
				if !ownedManifests[path] {
					t.Errorf("owned manifest %s was not classified", path)
				}
			}
			for _, path := range test.unownedManifests {
				if ownedManifests[path] {
					t.Errorf("unowned manifest %s was classified", path)
				}
			}
		})
	}
}

func TestRecoverFinalizationResumesPreparedJournalThenAllowsRealClaim(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	nextPath := "do-work/queue/REQ-799-next.md"
	writeFinalizationFile(t, repositoryRoot, nextPath, "---\nid: REQ-799\ntitle: Next request\nstatus: pending\ncreated_at: 2026-09-02T09:10:00Z\n---\n")
	runFinalizationGit(t, repositoryRoot, "add", "--", nextPath)
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed next request")

	if _, _, err := prepareJournal(context.Background(), repositoryRoot, manifestPath); err != nil {
		t.Fatal(err)
	}
	recovered := runPublicFinalizationCommand(t, repositoryRoot, "recover")
	if recovered.Outcome != resultmodel.OutcomeSuccess || recovered.Finalization == nil || !recovered.Finalization.Resumed || recovered.Finalization.Phase != string(PhaseCleanupComplete) {
		t.Fatalf("public recovery = %#v", recovered)
	}
	claimed := runPublicFinalizationCommand(t, repositoryRoot, "claim", "REQ-799", "--commit", "--writer", "fixture:/repo", "--at", "2026-09-02T09:15:00Z")
	if claimed.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("public claim after recovery = %#v", claimed)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "working", "REQ-799-next.md")); err != nil {
		t.Fatalf("claimed request was not moved to working: %v", err)
	}
}

func runPublicFinalizationCommand(t *testing.T, repositoryRoot string, arguments ...string) resultmodel.CommandResult {
	t.Helper()
	commandArguments := append([]string{"--repo-root", repositoryRoot, "--format", "json"}, arguments...)
	command := exec.Command(testCLIBinary(t), commandArguments...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("public command %v: %v\n%s", arguments, err, output)
	}
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("decode public command %v: %v\n%s", arguments, err, output)
	}
	return result
}

func TestRecoverFinalizationResumesAfterRealPreCommitHookFailure(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	hookPath := filepath.Join(repositoryRoot, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\nexit 1\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	first := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
	if first.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("failing commit hook unexpectedly succeeded: %#v", first)
	}
	if err := os.Remove(hookPath); err != nil {
		t.Fatal(err)
	}
	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if recovered.Outcome != resultmodel.OutcomeSuccess || recovered.Finalization == nil || recovered.Finalization.Phase != string(PhaseCleanupComplete) {
		t.Fatalf("hook recovery = %#v", recovered)
	}
}

func TestRecoverFinalizationReleaseReplacementPreservesModeZeroSentinel(t *testing.T) {
	for _, interruptedPhase := range []Phase{PhaseLifecycleApplied, PhaseReleaseApplied, PhasePrimaryCommitted, PhaseMetadataCommitted, PhaseVerified} {
		t.Run(string(interruptedPhase), func(t *testing.T) {
			repositoryRoot, manifestPath := seedPlannedReleaseFinalization(t)
			previousHook := afterFinalizationPhase
			afterFinalizationPhase = func(phase Phase) error {
				if phase == interruptedPhase {
					return context.Canceled
				}
				return nil
			}
			first := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
			afterFinalizationPhase = previousHook
			t.Cleanup(func() { afterFinalizationPhase = previousHook })
			if first.Outcome == resultmodel.OutcomeSuccess {
				t.Fatalf("release interruption unexpectedly succeeded: %#v", first)
			}
			recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
			if recovered.Outcome != resultmodel.OutcomeSuccess || recovered.Finalization == nil || recovered.Finalization.Phase != string(PhaseCleanupComplete) {
				t.Fatalf("release recovery = %#v", recovered)
			}
			info, err := os.Stat(filepath.Join(repositoryRoot, "VERSION"))
			if err != nil {
				t.Fatal(err)
			}
			if got := info.Mode().Perm(); got != 0o600 {
				t.Fatalf("VERSION mode = %#o, want preserved 0600", got)
			}
		})
	}
}

func TestRecoverFinalizationAlreadyGreenNoReleaseManifest(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	requestPath := "do-work/working/REQ-765.md"
	checkpointPath := "do-work/CHECKPOINT.md"
	writeFinalizationFile(t, repositoryRoot, requestPath, "---\nid: REQ-765\ntitle: Already green\nstatus: claimed\nclaimed_at: 2026-09-02T08:00:00Z\ncommit:\n---\n")
	writeFinalizationFile(t, repositoryRoot, checkpointPath, "# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-765: fixture — writer: host:/repo\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	manifest := Manifest{RequestID: "REQ-765", RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "complete", TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: digestFile(t, repositoryRoot, requestPath), ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath), CommitPaths: []string{requestPath, "do-work/archive/REQ-765.md", checkpointPath}, CommitMessage: "[REQ-765] finalize already-green fixture", ProvenanceMode: ProvenancePrimaryCommit}
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	manifestBytes, _ := json.Marshal(manifest)
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	journal, resumed, err := prepareJournal(context.Background(), repositoryRoot, manifestPath)
	if err != nil || resumed {
		t.Fatalf("already-green prepare: resumed=%t err=%v", resumed, err)
	}
	if len(journal.ReleasePostimages) != 0 {
		t.Fatalf("already-green manifest unexpectedly planned a release: %#v", journal.ReleasePostimages)
	}
	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if result.Outcome != resultmodel.OutcomeSuccess || result.Finalization == nil || result.Finalization.Phase != string(PhaseCleanupComplete) {
		t.Fatalf("already-green recovery = %#v", result)
	}
}

func TestPublicationPostimagesKeepExplicitReplacementMode(t *testing.T) {
	plan := publication.PublicationPlan{Mutations: []publication.PlannedMutation{{Kind: publication.MutationReplace, Path: "VERSION", Contents: []byte("2.0.0\n"), Mode: 0o640}}}
	images := publicationPostimages(plan)
	if len(images) != 1 || images[0].Mode != 0o640 {
		t.Fatalf("explicit replacement mode = %#v", images)
	}
}

func seedPlannedReleaseFinalization(t *testing.T) (string, string) {
	t.Helper()
	repositoryRoot := newFinalizationRepository(t)
	requestPath := "do-work/working/REQ-760.md"
	checkpointPath := "do-work/CHECKPOINT.md"
	writeFinalizationFile(t, repositoryRoot, requestPath, "---\nid: REQ-760\ntitle: Planned release\nstatus: claimed\nclaimed_at: 2026-09-02T08:00:00Z\ncommit:\n---\n")
	writeFinalizationFile(t, repositoryRoot, checkpointPath, "# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-760: fixture — writer: host:/repo\n")
	writeFinalizationFile(t, repositoryRoot, "VERSION", "1.0.0\n")
	writeFinalizationFile(t, repositoryRoot, "CHANGELOG.md", "# Changelog\n\n## 1.0.0 — Seed\n")
	if err := os.Chmod(filepath.Join(repositoryRoot, "VERSION"), 0o600); err != nil {
		t.Fatal(err)
	}
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	payloadRoot := t.TempDir()
	writeFinalizationFile(t, payloadRoot, "version-old", "1.0.0\n")
	writeFinalizationFile(t, payloadRoot, "version-new", "1.0.1\n")
	writeFinalizationFile(t, payloadRoot, "changelog-old", "# Changelog\n\n## 1.0.0 — Seed\n")
	writeFinalizationFile(t, payloadRoot, "changelog-new", "# Changelog\n\n## 1.0.1 — REQ-760 Planned Release\n\nDelivered.\n\n## 1.0.0 — Seed\n")
	releaseManifest := publication.Manifest{Operation: publication.OperationRelease, Release: &publication.ReleaseManifest{
		OldVersion: "1.0.0", NewVersion: "1.0.1",
		Targets:    []publication.ReleaseTarget{{Path: "VERSION", ExpectedPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "version-old")}, NewPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "version-new")}, OldVersion: "1.0.0", NewVersion: "1.0.1"}},
		Changelogs: []publication.ChangelogTarget{{Path: "CHANGELOG.md", ExpectedPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "changelog-old")}, NewPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "changelog-new")}, InsertionAnchor: "## 1.0.0", EntryKey: "1.0.1", EntryTitle: "Planned Release"}},
	}}
	releasePath := filepath.Join(t.TempDir(), "release.json")
	releaseBytes, _ := json.Marshal(releaseManifest)
	if err := os.WriteFile(releasePath, releaseBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{RequestID: "REQ-760", RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "complete", TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: digestFile(t, repositoryRoot, requestPath), ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath), CommitPaths: []string{requestPath, "do-work/archive/REQ-760.md", checkpointPath, "VERSION", "CHANGELOG.md"}, CommitMessage: "[REQ-760] finalize planned release", ProvenanceMode: ProvenancePrimaryCommit, ReleaseManifestPath: releasePath, ReleaseAt: "2026-09-02T09:05:00Z"}
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	manifestBytes, _ := json.Marshal(manifest)
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return repositoryRoot, manifestPath
}

// A crash can leave an unfinished journal. A later, refused prepare must not delete the
// payload files that this journal still names. A plan refused before its journal exists
// must leave no payload folder.
func TestRefusedPrepareRemovesOnlyItsOwnPayloadFolder(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedReleaseFinalization(t)
	manifest, manifestBytes, err := decodeManifest(repositoryRoot, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	_, payloadDirectory, err := journalLocations(repositoryRoot, manifest.RequestID)
	if err != nil {
		t.Fatal(err)
	}
	incomplete := manifest
	incomplete.CommitPaths = manifest.CommitPaths[:len(manifest.CommitPaths)-1]
	if _, _, _, err := prepareManifestJournal(repositoryRoot, incomplete, manifestBytes, false); err == nil {
		t.Fatal("a manifest without the changelog path was accepted")
	}
	if _, err := os.Lstat(payloadDirectory); !os.IsNotExist(err) {
		t.Fatalf("payload folder after a refused plan: %v, want none", err)
	}

	if _, _, _, err := prepareManifestJournal(repositoryRoot, manifest, manifestBytes, false); err != nil {
		t.Fatal(err)
	}
	if _, _, _, err := prepareManifestJournal(repositoryRoot, manifest, []byte("other manifest"), false); err == nil {
		t.Fatal("a different manifest was accepted over an unfinished journal")
	}
	entries, err := os.ReadDir(payloadDirectory)
	if err != nil || len(entries) == 0 {
		t.Fatalf("payload folder of the unfinished journal = %v, %v; want its files", entries, err)
	}
}
