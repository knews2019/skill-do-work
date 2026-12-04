package finalization

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const closureLinkBlobPrefix = "https://github.com/example-owner/example-repo/blob/main/"

// seedClosureLinkFinalization adds an open UR-030 to repositoryRoot: REQ-031 is its last
// claimed member, REQ-030 is archived flat, and linkingPath (tracked, outside do-work/)
// links REQ-030 with linkText. It commits the fixture.
func seedClosureLinkFinalization(t *testing.T, repositoryRoot, linkingPath, linkText string) {
	t.Helper()
	runFinalizationGit(t, repositoryRoot, "remote", "add", "origin", "https://github.com/example-owner/example-repo.git")
	writeFinalizationFile(t, repositoryRoot, "do-work/working/REQ-031-last.md", "---\nid: REQ-031\ntitle: Closing member\nstatus: claimed\nuser_request: UR-030\nclaimed_at: 2026-09-02T08:00:00Z\ncommit:\n---\n")
	writeFinalizationFile(t, repositoryRoot, "do-work/archive/REQ-030-x.md", "---\nid: REQ-030\ntitle: Earlier member\nstatus: completed\nuser_request: UR-030\ncompleted_at: 2026-09-01T08:00:00Z\ncommit: abcdef0\n---\n")
	writeFinalizationFile(t, repositoryRoot, "do-work/user-requests/UR-030/input.md", "---\nid: UR-030\ntitle: Fixture\nstatus: active\nrequests: [REQ-030, REQ-031]\n---\nInput\n")
	writeFinalizationFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-031: fixture — writer: host:/repo\n")
	writeFinalizationFile(t, repositoryRoot, linkingPath, "# Lessons\n\n- A lesson. "+linkText+"\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed closure fixture")
}

func emitClosureManifest(t *testing.T, repositoryRoot string, extraArguments ...string) Manifest {
	t.Helper()
	scratch := t.TempDir()
	messagePath := filepath.Join(scratch, "message.txt")
	if err := os.WriteFile(messagePath, []byte("[REQ-031] finalize closing member\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	emitPath := filepath.Join(scratch, "manifest.json")
	arguments := append([]string{"--auto-manifest", "REQ-031", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--writer", "host:/repo", "--emit", emitPath}, extraArguments...)
	if result := runAutoManifest(repositoryRoot, arguments...); result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("auto-manifest result = %#v", result)
	}
	emittedBytes, err := os.ReadFile(emitPath)
	if err != nil {
		t.Fatal(err)
	}
	var emitted Manifest
	if err := json.Unmarshal(emittedBytes, &emitted); err != nil {
		t.Fatal(err)
	}
	return emitted
}

func writeClosureManifest(t *testing.T, manifest Manifest) string {
	t.Helper()
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	return manifestPath
}

// Pins the UR-201 and UR-202 closures that broke 6 lesson links: the finalization commit
// moved the UR's archived REQs and shipped with the links naming the old path (fixed by
// hand in a9c03529 and 7b8c388b). The rewrite must land in that same commit, and
// --auto-manifest must name the rewritten document in commit_paths by itself.
func TestFinalizationCommitCarriesClosureLinkRewrites(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedClosureLinkFinalization(t, repositoryRoot, "docs/lessons.md", "[REQ-030](../do-work/archive/REQ-030-x.md#lessons-learned)")
	writeFinalizationFile(t, repositoryRoot, "implementation.txt", "implemented\n")
	emitted := emitClosureManifest(t, repositoryRoot, "--provenance", "primary_commit", "--extra-path", "implementation.txt")
	if !slices.Contains(emitted.CommitPaths, "docs/lessons.md") {
		t.Fatalf("auto-manifest commit_paths %v do not name the rewritten document", emitted.CommitPaths)
	}
	finalized := runAutoManifest(repositoryRoot, "--manifest", writeClosureManifest(t, emitted))
	if finalized.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("finalize result = %#v", finalized)
	}
	movedCommit := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "log", "-1", "--format=%H", "--", "do-work/archive/UR-030/REQ-030-x.md"))
	committed := strings.Fields(runFinalizationGit(t, repositoryRoot, "diff-tree", "--no-commit-id", "-r", "--name-only", movedCommit))
	if !slices.Contains(committed, "docs/lessons.md") || !slices.Contains(committed, "do-work/archive/REQ-030-x.md") {
		t.Fatalf("finalization commit %s carries %v, want the move and docs/lessons.md", movedCommit, committed)
	}
	if got, want := readFinalizationFile(t, repositoryRoot, "docs/lessons.md"), "# Lessons\n\n- A lesson. [REQ-030](../do-work/archive/UR-030/REQ-030-x.md#lessons-learned)\n"; got != want {
		t.Fatalf("docs/lessons.md = %q, want %q", got, want)
	}
}

// Pins the bookkeeping rule: a link rewrite the closure makes is never the REQ's shipped
// change. Here the implementation touches only _dev/tests and the closure would rewrite a
// shipped satellite under skills/do-work/; commit_paths names that satellite, and the
// release must still be refused RELEASE-WITHOUT-SHIPPED-CHANGE with the satellite untouched.
func TestReleaseGuardIgnoresClosureLinkRewrites(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedMaintainerSuite(t, repositoryRoot)
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/CHANGELOG.md", "# Changelog\n\n## 1.0.0 — Seed\n")
	satellitePath := "skills/do-work/tools/lessons-x.md"
	seedClosureLinkFinalization(t, repositoryRoot, satellitePath, "[REQ-030]("+closureLinkBlobPrefix+"do-work/archive/REQ-030-x.md#lessons-learned)")
	satelliteBefore := readFinalizationFile(t, repositoryRoot, satellitePath)
	headBefore := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	writeFinalizationFile(t, repositoryRoot, "_dev/tests/probe.sh", "echo probe\n")
	emitted := emitClosureManifest(t, repositoryRoot, "--provenance", "primary_commit", "--extra-path", "_dev/tests/probe.sh")
	if !slices.Contains(emitted.CommitPaths, satellitePath) {
		t.Fatalf("commit_paths %v do not name the satellite the closure rewrites", emitted.CommitPaths)
	}

	payloadRoot := t.TempDir()
	writeFinalizationFile(t, payloadRoot, "version-old", "1.0.0\n")
	writeFinalizationFile(t, payloadRoot, "version-new", "1.0.1\n")
	writeFinalizationFile(t, payloadRoot, "changelog-old", "# Changelog\n\n## 1.0.0 — Seed\n")
	writeFinalizationFile(t, payloadRoot, "changelog-new", "# Changelog\n\n## 1.0.1 — Closing Member\n\nDelivered.\n\n## 1.0.0 — Seed\n")
	releaseManifest := publication.Manifest{Operation: publication.OperationRelease, Release: &publication.ReleaseManifest{
		OldVersion: "1.0.0", NewVersion: "1.0.1",
		ProjectOwnedTargets: []string{"skills/do-work/VERSION", "skills/do-work/CHANGELOG.md"},
		Targets:             []publication.ReleaseTarget{{Path: "skills/do-work/VERSION", ExpectedPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "version-old")}, NewPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "version-new")}, OldVersion: "1.0.0", NewVersion: "1.0.1"}},
		Changelogs:          []publication.ChangelogTarget{{Path: "skills/do-work/CHANGELOG.md", ExpectedPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "changelog-old")}, NewPayload: publication.PayloadFile{SourcePath: filepath.Join(payloadRoot, "changelog-new")}, InsertionAnchor: "## 1.0.0", EntryKey: "1.0.1", EntryTitle: "Closing Member"}},
	}}
	releaseBytes, err := json.Marshal(releaseManifest)
	if err != nil {
		t.Fatal(err)
	}
	releasePath := filepath.Join(t.TempDir(), "release.json")
	if err := os.WriteFile(releasePath, releaseBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	emitted.ReleaseManifestPath, emitted.ReleaseAt = releasePath, emitted.CompletedAt
	emitted.CommitPaths = append(emitted.CommitPaths, "skills/do-work/VERSION", "skills/do-work/CHANGELOG.md")

	refused := runAutoManifest(repositoryRoot, "--manifest", writeClosureManifest(t, emitted))
	if refused.Outcome == resultmodel.OutcomeSuccess || !strings.Contains(findingText(refused), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
		t.Fatalf("release of a _dev/tests-only change with a closure link rewrite = %#v", refused)
	}
	if got := readFinalizationFile(t, repositoryRoot, satellitePath); got != satelliteBefore {
		t.Fatalf("refused finalization rewrote the satellite: %q", got)
	}
	if head := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")); head != headBefore {
		t.Fatalf("refused finalization moved HEAD to %s", head)
	}
}
