package dependencygraph

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

func writeRetiredGraphFixture(t *testing.T, root, path, contents string) {
	t.Helper()
	fullPath := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fullPath, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func retiredGraphFixture(t *testing.T, root string) *DependencyGraph {
	t.Helper()
	writeRetiredGraphFixture(t, root, "do-work/queue/REQ-020-x.md", "---\nid: REQ-020\nstatus: pending\ndepends_on: [REQ-010]\n---\nBody.\n")
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	return BuildGraph(snapshot)
}

const retiredGraphRecords = "- REQ-010 <a id=\"req-010\"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.\n" +
	"- UR-005 <a id=\"ur-005\"></a> — Old request — `do-work/archive/UR-005/`\n"

// An id removed on purpose still contributes its edge and puts the dependent in wave zero.
func TestBuildGraphResolvesRetiredDependency(t *testing.T) {
	root := t.TempDir()
	writeRetiredGraphFixture(t, root, "do-work/archive/retired.md", retiredGraphRecords)
	graph := retiredGraphFixture(t, root)
	node := graph.NodesByID["REQ-020"]
	if !node.IsReady || !node.DependenciesSatisfied || node.DependencyDepth != 0 || len(node.UnmetDependencies) != 0 || len(node.MissingTargets) != 0 || len(graph.WarningMessages) != 0 {
		t.Fatalf("REQ-020 should be ready at depth 0 without missing targets or warnings: node=%+v warnings=%v", node, graph.WarningMessages)
	}
	if !slices.Equal(node.DependencyIDs, []string{"REQ-010"}) ||
		!slices.Equal(graph.DependencyEdges, []DependencyEdge{{RequestID: "REQ-020", DependencyID: "REQ-010"}}) ||
		graph.NodesByID["REQ-010"] != nil {
		t.Fatalf("retired dependency must keep its edge without creating a node: ids=%v edges=%v", node.DependencyIDs, graph.DependencyEdges)
	}
}

// An unreadable list must leave the missing dependency diagnostic intact.
func TestBuildGraphKeepsRetiredDependencyMissingWhenRetiredFileUnreadable(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "do-work", "archive", "retired.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	graph := retiredGraphFixture(t, root)
	node := graph.NodesByID["REQ-020"]
	if node.IsReady || node.DependencyDepth != -1 || !slices.Equal(node.MissingTargets, []string{"REQ-010"}) ||
		!slices.Equal(node.UnmetDependencies, []string{"REQ-010"}) ||
		!strings.Contains(strings.Join(graph.WarningMessages, "\n"), "REQ-020 depends on missing target REQ-010") {
		t.Fatalf("unreadable list must leave REQ-010 missing: node=%+v warnings=%v", node, graph.WarningMessages)
	}
}

// A stale retired line must not make a pending or ambiguous on-disk REQ ready.
func TestBuildGraphJudgesLiveRecordBeforeRetiredLine(t *testing.T) {
	root := t.TempDir()
	writeRetiredGraphFixture(t, root, "do-work/archive/retired.md", retiredGraphRecords)
	writeRetiredGraphFixture(t, root, "do-work/queue/REQ-010-live.md", "---\nid: REQ-010\nstatus: pending\n---\nBody.\n")
	graph := retiredGraphFixture(t, root)
	node := graph.NodesByID["REQ-020"]
	if node.IsReady || len(node.MissingTargets) != 0 || !slices.Equal(node.UnmetDependencies, []string{"REQ-010"}) {
		t.Fatalf("pending REQ-010 must stay unmet: %+v", node)
	}

	writeRetiredGraphFixture(t, root, "do-work/archive/REQ-010-copy.md", "---\nid: REQ-010\nstatus: completed\n---\nBody.\n")
	node = retiredGraphFixture(t, root).NodesByID["REQ-020"]
	if node.IsReady || !slices.Equal(node.AmbiguousTargets, []string{"REQ-010"}) {
		t.Fatalf("ambiguous REQ-010 must stay ambiguous: %+v", node)
	}
}
