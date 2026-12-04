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

const (
	closureLessonLinkText   = "[REQ-030](../do-work/archive/REQ-030-x.md#lessons-learned)"
	closureCallerLessonLine = "- A caller lesson.\n"
)

// seedLinkingDocumentClosure seeds the closing UR-030 fixture with a committed docs/lessons.md
// linking REQ-030, so the closure must rewrite that document's link.
func seedLinkingDocumentClosure(t *testing.T) string {
	t.Helper()
	repositoryRoot := newFinalizationRepository(t)
	seedClosureLinkFinalization(t, repositoryRoot, "docs/lessons.md", closureLessonLinkText)
	return repositoryRoot
}

// dirtyLinkingDocument leaves the caller's own uncommitted lesson edit in docs/lessons.md.
func dirtyLinkingDocument(t *testing.T, repositoryRoot string) {
	t.Helper()
	writeFinalizationFile(t, repositoryRoot, "docs/lessons.md", readFinalizationFile(t, repositoryRoot, "docs/lessons.md")+closureCallerLessonLine)
}

// Pins REQ-789's acceptance failure: prepare refused a dirty linking document listed in
// commit_paths with LINK-REWRITE-BLOCKED, so REQ-785's closing lesson edit went in by a plain
// commit after finalization (REQ-785 D-14). A dirty linking document listed in commit_paths
// must finalize in the one commit that moves the records, carrying the caller's edit and the
// rewritten link.
func TestClosingFinalizationAcceptsADirtyLinkingDocumentListedInCommitPaths(t *testing.T) {
	repositoryRoot := seedLinkingDocumentClosure(t)
	dirtyLinkingDocument(t, repositoryRoot)
	emitted := emitClosureManifest(t, repositoryRoot, "--provenance", "primary_commit", "--extra-path", "docs/lessons.md")
	if !slices.Contains(emitted.CommitPaths, "docs/lessons.md") {
		t.Fatalf("auto-manifest commit_paths %v do not name the linking document", emitted.CommitPaths)
	}
	finalized := runAutoManifest(repositoryRoot, "--manifest", writeClosureManifest(t, emitted))
	if finalized.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("finalize result = %#v", finalized)
	}
	movedCommit := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "log", "-1", "--format=%H", "--", "do-work/archive/UR-030/REQ-030-x.md"))
	committed := strings.Fields(runFinalizationGit(t, repositoryRoot, "diff-tree", "--no-commit-id", "-r", "--name-only", movedCommit))
	if !slices.Contains(committed, "docs/lessons.md") {
		t.Fatalf("finalization commit %s carries %v, want docs/lessons.md", movedCommit, committed)
	}
	wantDocument := "# Lessons\n\n- A lesson. [REQ-030](../do-work/archive/UR-030/REQ-030-x.md#lessons-learned)\n" + closureCallerLessonLine
	if got := runFinalizationGit(t, repositoryRoot, "show", movedCommit+":docs/lessons.md"); got != wantDocument {
		t.Fatalf("committed linking document = %q, want %q", got, wantDocument)
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain"); status != "" {
		t.Fatalf("finalization left %q uncommitted", status)
	}
}

// Pins REQ-789's pathless refusal: prepare dropped the refusal's paths, so the finding named no
// file to commit or restore and REQ-785's lesson went in after finalization (REQ-785 D-14). A
// dirty linking document outside commit_paths must still refuse, now naming it.
func TestClosingFinalizationNamesADirtyLinkingDocumentNotInCommitPaths(t *testing.T) {
	wantPaths := []string{"docs/lessons.md"}

	// finalize --auto-manifest: the draft dry run refuses.
	repositoryRoot := seedLinkingDocumentClosure(t)
	dirtyLinkingDocument(t, repositoryRoot)
	scratch := t.TempDir()
	messagePath := filepath.Join(scratch, "message.txt")
	if err := os.WriteFile(messagePath, []byte("[REQ-031] finalize closing member\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	refused := runAutoManifest(repositoryRoot, "--auto-manifest", "REQ-031", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", messagePath, "--writer", "host:/repo", "--emit", filepath.Join(scratch, "manifest.json"), "--provenance", "primary_commit")
	if refused.Outcome != resultmodel.OutcomeRefused || len(refused.Findings) == 0 || refused.Findings[0].Code != "FINALIZATION-PREPARE-REFUSED" {
		t.Fatalf("auto-manifest result = %#v", refused)
	}
	assertNamedLinkingDocumentRefusal(t, refused.Findings[0], wantPaths)

	// finalize --manifest: a manifest emitted while the document was clean, with the document
	// dropped from commit_paths, refuses before any write.
	repositoryRoot = seedLinkingDocumentClosure(t)
	emitted := emitClosureManifest(t, repositoryRoot, "--provenance", "primary_commit")
	emitted.CommitPaths = slices.DeleteFunc(emitted.CommitPaths, func(path string) bool { return path == "docs/lessons.md" })
	dirtyLinkingDocument(t, repositoryRoot)
	documentBefore := readFinalizationFile(t, repositoryRoot, "docs/lessons.md")
	headBefore := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	failed := runAutoManifest(repositoryRoot, "--manifest", writeClosureManifest(t, emitted))
	if failed.Outcome == resultmodel.OutcomeSuccess || len(failed.Findings) == 0 || failed.Findings[0].Code != "FINALIZATION-PREPARE" {
		t.Fatalf("finalize result = %#v", failed)
	}
	assertNamedLinkingDocumentRefusal(t, failed.Findings[0], wantPaths)
	if head := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")); head != headBefore {
		t.Fatalf("refused finalization moved HEAD to %s", head)
	}
	if got := readFinalizationFile(t, repositoryRoot, "docs/lessons.md"); got != documentBefore {
		t.Fatalf("refused finalization changed the linking document: %q", got)
	}
}

// assertNamedLinkingDocumentRefusal pins REQ-789's D-10 count (one LINK-REWRITE-BLOCKED line and
// one line holding both "commit or restore" and "finalize again") and REQ-788 review F1: no
// evidence line names "transition", a command finalize does not have.
func assertNamedLinkingDocumentRefusal(t *testing.T, finding resultmodel.CommandFinding, wantPaths []string) {
	t.Helper()
	if !slices.Equal(finding.AffectedPaths, wantPaths) {
		t.Fatalf("affected_paths = %v, want %v (finding %#v)", finding.AffectedPaths, wantPaths, finding)
	}
	innerCode, nextStep := 0, 0
	for _, line := range finding.Evidence {
		if strings.Contains(line, "transition") {
			t.Errorf("evidence line %q says \"transition\"; the retry is the finalize command", line)
		}
		if strings.Contains(line, "LINK-REWRITE-BLOCKED") {
			innerCode++
		}
		if strings.Contains(line, "commit or restore") && strings.Contains(line, "finalize again") {
			nextStep++
		}
	}
	if innerCode != 1 || nextStep != 1 {
		t.Fatalf("evidence %q: want one line with LINK-REWRITE-BLOCKED and one naming commit or restore and finalize again", finding.Evidence)
	}
}
