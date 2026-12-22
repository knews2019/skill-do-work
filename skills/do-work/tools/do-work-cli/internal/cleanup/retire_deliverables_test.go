package cleanup

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const deliverablesDir = "do-work/deliverables/"

func oldRetireDeliverables(t *testing.T, root string) {
	t.Helper()
	old := retireTestNow.Add(-staleFixtureAge)
	err := filepath.WalkDir(filepath.Join(root, deliverablesDir), func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		return os.Chtimes(path, old, old)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func deliverablePreview(t *testing.T, root string) (resultmodel.CommandResult, string) {
	t.Helper()
	preview, exit, out := runRetireCLI(t, root, "json", "retire", "--dry-run")
	if exit != 0 {
		t.Fatalf("preview: %s", out)
	}
	requireNoDeletingNextArgv(t, preview)
	for _, f := range retireFindingsFor(preview, "RETIRE-PLAN", "") {
		for _, item := range f.Evidence {
			if token, ok := strings.CutPrefix(item, "expected_plan="); ok {
				return preview, token
			}
		}
	}
	return preview, "none"
}

func TestRetireDeliverablesPreviewCommitAndRevert(t *testing.T) {
	root := retireBaseFixture(t)
	writeCleanupFile(t, root, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-001", retireOldTime, nil, ""))
	writeCleanupFile(t, root, retiredListPath, "- REQ-003 retired\n")
	for _, name := range []string{"REQ-001-review.md", "REQ-2-logs/.hidden/gate.log", "REQ-1_REQ-002_REQ-003-video/a.mp4", "periodic-check/REQ-001-log"} {
		writeCleanupFile(t, root, deliverablesDir+name, "hello")
	}
	commitCleanupFixture(t, root)
	oldRetireDeliverables(t, root)
	before := retireTreeBytes(t, root)
	head := runCleanupGit(t, root, "rev-parse", "HEAD")
	preview, token := deliverablePreview(t, root)
	requireSameTree(t, "dry run", before, retireTreeBytes(t, root))
	entries := retireFindingsFor(preview, "RETIRE-DELIVERABLE", "")
	if len(entries) != 3 || token == "none" {
		t.Fatalf("missing preview: %v, token %q", retireCodes(preview), token)
	}
	for _, entry := range entries {
		if len(entry.AffectedPaths) != 1 || !strings.Contains(strings.Join(entry.Evidence, " "), "5 bytes") {
			t.Fatalf("missing path or size: %+v", entry)
		}
	}
	_, exit, out := runRetireCLI(t, root, "json", "retire", "--commit", "--expected-plan", token)
	if exit != 0 {
		t.Fatalf("retire: %s", out)
	}
	if runCleanupGit(t, root, "rev-parse", "HEAD^") != head {
		t.Fatal("expected exactly one commit")
	}
	for _, p := range []string{"do-work/archive/UR-001", deliverablesDir + "REQ-001-review.md", deliverablesDir + "REQ-2-logs", deliverablesDir + "REQ-1_REQ-002_REQ-003-video"} {
		if !pathAbsent(t, root, p) {
			t.Errorf("%s left behind", p)
		}
	}
	if pathAbsent(t, root, deliverablesDir+"periodic-check/REQ-001-log") {
		t.Fatal("periodic files removed")
	}
	runCleanupGit(t, root, "revert", "--no-edit", "HEAD")
	requireSameTree(t, "revert", before, retireTreeBytes(t, root))
}

func TestRetireDeliverableHoldsDoNotBlockRequests(t *testing.T) {
	root := retireStandaloneFixture(t)
	writeCleanupFile(t, root, "do-work/queue/REQ-050-more.md", cleanupRequest("REQ-050", "pending", "")+"See REQ-902.\n")
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-902-old.md", retireRequest("REQ-902", "completed", "", retireOldTime, nil, ""))
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-903-new.md", retireRequest("REQ-903", "completed", "", retireRecentTime, nil, ""))
	writeCleanupFile(t, root, "docs/refs.md", "100% complete. [movie](../do-work/deliverables/REQ-901-final%20report.md) [notes](../do-work/deliverables/./REQ-901-notes.md#summary) [other](../do-work/deliverables/REQ-901-ok-other)")
	writeCleanupFile(t, root, "site/index.html", `<video src="../do-work/deliverables/./REQ-901-movie/video.mp4"></video>`)
	writeCleanupFile(t, root, ".gitignore", "*.private\n")
	held := []string{"REQ-902-mention", "REQ-901-REQ-903", "REQ-901-dirty", "REQ-901-fresh", "REQ-901-final report.md", "REQ-901-notes.md", "REQ-901-movie/video.mp4", "REQ-901-mixed/tracked", "REQ-901-ignored/tracked", "REQ-901-missing/keep"}
	for _, name := range append(held, "REQ-901-missing/gone", "REQ-901-ok") {
		writeCleanupFile(t, root, deliverablesDir+name, "original")
	}
	commitCleanupFixture(t, root)
	writeCleanupFile(t, root, deliverablesDir+"REQ-901-dirty", "mine")
	writeCleanupFile(t, root, deliverablesDir+"REQ-901-mixed/local", "local")
	writeCleanupFile(t, root, deliverablesDir+"REQ-901-ignored/local.private", "mine")
	if err := os.Remove(filepath.Join(root, deliverablesDir, "REQ-901-missing/gone")); err != nil {
		t.Fatal(err)
	}
	oldRetireDeliverables(t, root)
	now := retireTestNow
	if err := os.Chtimes(filepath.Join(root, deliverablesDir, "REQ-901-fresh"), now, now); err != nil {
		t.Fatal(err)
	}
	preview, _ := deliverablePreview(t, root)
	reasons := retireFindingsFor(preview, "RETIRE-DELIVERABLE-HELD", "")
	if len(reasons) != len(held) {
		t.Fatalf("wanted %d held entries: %+v", len(held), reasons)
	}
	for _, f := range reasons {
		if len(f.Evidence) == 0 {
			t.Errorf("missing reason: %+v", f)
		}
	}
	before := retireTreeBytes(t, root)
	_, exit, out := runRetireCLI(t, root, "json", "retire", "--commit")
	if exit != 0 || !pathAbsent(t, root, deliverablesDir+"REQ-901-ok") {
		t.Fatalf("commit: %s", out)
	}
	for _, path := range []string{"do-work/archive/legacy/REQ-901-old.md", "do-work/archive/legacy/REQ-902-old.md"} {
		if !pathAbsent(t, root, path) {
			t.Errorf("a held file blocked %s", path)
		}
	}
	after := retireTreeBytes(t, root)
	for path, data := range before {
		if strings.HasPrefix(path, deliverablesDir) && path != deliverablesDir+"REQ-901-ok" && after[path] != data {
			t.Errorf("lost %s", path)
		}
	}
}

func TestRetireDeliverablesRefuseChangedPlanAndRollback(t *testing.T) {
	for _, scenario := range []string{"newly eligible", "after preview", "after planning", "after first deletion"} {
		t.Run(scenario, func(t *testing.T) {
			root := retireBaseFixture(t)
			const first = deliverablesDir + "REQ-001-a"
			const second = deliverablesDir + "REQ-001-b"
			writeCleanupFile(t, root, first, "first")
			writeCleanupFile(t, root, second, "second")
			commitCleanupFixture(t, root)
			if scenario != "newly eligible" {
				oldRetireDeliverables(t, root)
			}
			_, token := deliverablePreview(t, root)
			before := retireTreeBytes(t, root)
			changed := func() { writeCleanupFile(t, root, first, "edited"); before[first] = "edited" }
			switch scenario {
			case "newly eligible":
				oldRetireDeliverables(t, root)
			case "after preview":
				changed()
			case "after planning":
				afterRetirePlan = changed
			case "after first deletion":
				beforeRetireDelete = func(path string) error {
					if path == second {
						return errors.New("stop")
					}
					return nil
				}
			}
			t.Cleanup(func() { afterRetirePlan = nil; beforeRetireDelete = nil })
			result, exit, out := runRetireCLI(t, root, "json", "retire", "--commit", "--expected-plan", token)
			if exit == 0 || scenario != "after first deletion" && len(retireFindingsFor(result, "RETIRE-PLAN-CHANGED", "")) != 1 {
				t.Fatalf("expected refusal: %s", out)
			}
			requireSameTree(t, "retire refusal", before, retireTreeBytes(t, root))
			requireEmptyIndex(t, root)
		})
	}
}
