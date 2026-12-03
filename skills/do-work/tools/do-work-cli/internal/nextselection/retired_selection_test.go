package nextselection

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/dependencygraph"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

// The default queue scan must offer the dependent in wave zero, without an explicit override.
func TestSelectionSelectsRequestWhoseOnlyDependencyIsRetired(t *testing.T) {
	root := t.TempDir()
	writeCommandRequest(t, root, "do-work/queue/REQ-020-x.md", "REQ-020", "pending", "depends_on: [REQ-010]\n")
	archive := filepath.Join(root, "do-work", "archive")
	if err := os.MkdirAll(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	records := "- REQ-010 <a id=\"req-010\"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.\n" +
		"- UR-005 <a id=\"ur-005\"></a> — Old request — `do-work/archive/UR-005/`\n"
	if err := os.WriteFile(filepath.Join(archive, "retired.md"), []byte(records), 0o644); err != nil {
		t.Fatal(err)
	}
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	wave := 0
	result := Select(snapshot, dependencygraph.BuildGraph(snapshot), SelectionOptions{WaveDepth: &wave}, nil)
	if got := selectedRequestIDsFromModel(result.Selected); !equalStrings(got, []string{"REQ-020"}) {
		t.Fatalf("wave 0 selection = %v, want [REQ-020]; exclusions=%+v", got, result.Excluded)
	}
}
