package finalization

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The first attempt and the repair used to stay untracked after the request closed.
func TestFinalizeRemovesOnlyConsumedHandbacksAfterVerifiedCleanup(t *testing.T) {
	for _, mode := range []string{"normal", "recovery"} {
		t.Run(mode, func(t *testing.T) {
			root, message, release, emit := autoManifestFixture(t)
			const run = "do-work/runs/work-2026-12-26-203800/"
			const first = run + "REQ-760-handback-1.md"
			const last = run + "REQ-760-handback.md"
			const partial = run + "REQ-760-handback-partial.md"
			keep := []string{run + "REQ-761-handback.md", run + "manifest.md", "do-work/runs/work-2026-12-25-092740/REQ-760-handback.md"}
			for _, path := range append(keep, first, last, partial) {
				writeFinalizationFile(t, root, path, "consumed\n")
			}
			const request = "do-work/working/REQ-760.md"
			const decisions = "## Decisions\nD-01: Keep the old format.\n"
			writeFinalizationFile(t, root, request, readFinalizationFile(t, root, request)+decisions)
			writeFinalizationFile(t, root, last, decisions)
			result := runAutoManifest(root, "--auto-manifest", "REQ-760", "--transition", "complete", "--terminal-status", "completed-with-issues",
				"--message-file", message, "--provenance", "primary_commit", "--release-manifest", release, "--emit", emit,
				"--consumed-handback", first, "--consumed-handback", last, "--consumed-handback", partial)
			if result.Outcome != resultmodel.OutcomeSuccess {
				t.Fatal(findingText(result))
			}
			if mode == "recovery" {
				previous := afterFinalizationPhase
				t.Cleanup(func() { afterFinalizationPhase = previous })
				afterFinalizationPhase = func(phase Phase) error {
					if phase == PhaseCleanupComplete {
						return context.Canceled
					}
					return nil
				}
				if got := runAutoManifest(root, "--manifest", emit); got.Outcome == resultmodel.OutcomeSuccess {
					t.Fatal("interruption ignored")
				}
				afterFinalizationPhase = previous
			}
			for _, path := range []string{first, last, partial} {
				readFinalizationFile(t, root, path)
			}
			writeFinalizationFile(t, root, partial, "new work\n")
			if mode == "recovery" {
				result = handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
			} else {
				result = runAutoManifest(root, "--manifest", emit)
			}
			if result.Outcome != resultmodel.OutcomeSuccess || !strings.Contains(findingText(result), partial) {
				t.Fatal(findingText(result))
			}
			for _, path := range []string{first, last} {
				if _, err := os.Lstat(filepath.Join(root, path)); !os.IsNotExist(err) {
					t.Fatalf("%s left after success: %v", path, err)
				}
			}
			for _, path := range append(keep, partial) {
				readFinalizationFile(t, root, path)
			}
			if got := runFinalizationGit(t, root, "ls-files", "do-work/runs"); got != "" {
				t.Fatalf("committed scratch: %s", got)
			}
		})
	}
}

// A final hand-back can be the only copy of a finding absent from the archived REQ.
func TestHandbackRetainsUnarchivedDiscoveriesAndForeignFiles(t *testing.T) {
	root := newFinalizationRepository(t)
	const run = "do-work/runs/work-2026-12-26-203800/"
	const owned = run + "REQ-902-handback.md"
	const other = run + "REQ-901-handback.md"
	const tracked = run + "REQ-902-handback-1.md"
	const ignored = run + "REQ-902-handback-2.md"
	const evidence = "## Discovered Tasks\n- The guide names the wrong verify command.\n"
	writeFinalizationFile(t, root, tracked, evidence)
	runFinalizationGit(t, root, "add", tracked)
	runFinalizationGit(t, root, "commit", "-qm", "older hand-back")
	writeFinalizationFile(t, root, owned, evidence)
	writeFinalizationFile(t, root, other, evidence)
	writeFinalizationFile(t, root, ".git/info/exclude", "/"+ignored+"\n")
	writeFinalizationFile(t, root, ignored, evidence)
	for _, path := range []string{owned, other, tracked, ignored} {
		var archived []byte
		if path != owned {
			archived = []byte(evidence)
		}
		if err := removeHandback(root, "REQ-902", path, digestBytes([]byte(evidence)), archived); err == nil {
			t.Fatalf("removed %s", path)
		}
		readFinalizationFile(t, root, path)
	}
}
