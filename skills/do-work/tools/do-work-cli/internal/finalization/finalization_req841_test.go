package finalization

import (
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func repositoryObjectIDs(t *testing.T, root string) string {
	t.Helper()
	return runFinalizationGit(t, root, "cat-file", "--batch-all-objects", "--batch-check=%(objectname)")
}

func TestFinalizationRefusesProtectedPreimages(t *testing.T) {
	for _, path := range []string{".env", "plain-copy.txt", "ignored.key"} {
		t.Run(path, func(t *testing.T) {
			root, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
			manifest, _, err := decodeManifest(root, manifestPath)
			if err != nil {
				t.Fatal(err)
			}
			const sentinel = "synthetic REQ-841 fixture bytes\n"
			if path == "plain-copy.txt" {
				writeFinalizationFile(t, root, ".env", sentinel)
			}
			if path == "ignored.key" {
				writeFinalizationFile(t, root, ".git/info/exclude", path+"\n")
			}
			writeFinalizationFile(t, root, path, sentinel)
			manifest.CommitPaths = append(manifest.CommitPaths, "./"+path)
			manifestPath = writeClosureManifest(t, manifest)
			head := currentHead(root)
			index := readFinalizationFile(t, root, ".git/index")
			sentinelID := strings.TrimSpace(runFinalizationGit(t, root, "hash-object", "--no-filters", "--", path))
			before := repositoryObjectIDs(t, root)
			if strings.Contains(before, sentinelID) {
				t.Fatal("sentinel already exists in fixture object store")
			}

			result := runAutoManifest(root, "--manifest", manifestPath)
			after := repositoryObjectIDs(t, root)
			if strings.Contains(after, sentinelID) || after != before {
				t.Errorf("refusal wrote Git objects (sentinel present: %t)", strings.Contains(after, sentinelID))
			}
			if currentHead(root) != head || readFinalizationFile(t, root, ".git/index") != index {
				t.Error("refusal changed HEAD or the real index")
			}
			if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 ||
				result.Findings[0].Code != "FINALIZATION-PROTECTED-DECLARED-PATH" ||
				!slices.Contains(result.Findings[0].AffectedPaths, path) ||
				!slices.Contains(result.Findings[0].AffectedIDs, manifest.RequestID) {
				t.Errorf("expected a protected-path refusal before journaling, got %s: %s", result.Outcome, findingText(result))
			}
			journals, err := listJournals(root)
			if err != nil || len(journals) != 0 {
				t.Fatalf("unexpected journals %v: %v", journals, err)
			}
		})
	}
}

func TestAutoManifestRefusesProtectedExtraPath(t *testing.T) {
	root, message, _, emit := autoManifestFixture(t)
	const protected = "do-work/working/REQ-bad-secret.md"
	writeFinalizationFile(t, root, protected, "synthetic unparseable fixture\n")
	result := runAutoManifest(root, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed",
		"--message-file", message, "--provenance", "primary_commit", "--extra-path", protected, "--emit", emit)
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) != 1 ||
		result.Findings[0].Code != "FINALIZATION-PROTECTED-DECLARED-PATH" ||
		!slices.Contains(result.Findings[0].AffectedPaths, protected) {
		t.Fatalf("auto-manifest failed to identify protected extra path: %s", findingText(result))
	}
	assertNothingWritten(t, root, "REQ-760", emit)
}
