package cleanup

import (
	"slices"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

// Pass 1 still reports an unknown capture ID even beside a retired one.
func TestCleanupPlanStaysSilentForRetiredCaptureID(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "do-work/archive/retired.md", "- REQ-010 <a id=\"req-010\"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.\n")
	writeCleanupFile(t, root, "do-work/user-requests/UR-005/input.md", "---\nid: UR-005\nrequests: [REQ-010, REQ-020, REQ-030]\n---\nInput.\n")
	writeCleanupFile(t, root, "do-work/queue/REQ-020-x.md", cleanupRequest("REQ-020", "pending", "UR-005"))
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	var missing []string
	for _, finding := range BuildPlan(snapshot).Findings {
		if finding.Code == "CLEANUP-CAPTURE-ID-MISSING" {
			missing = append(missing, finding.AffectedIDs[0])
		}
	}
	if !slices.Equal(missing, []string{"REQ-030"}) {
		t.Fatalf("missing capture IDs = %v, want only [REQ-030]", missing)
	}
}

// Pass 2 must leave a loose REQ of a retired parent where the retire command can collect it.
func TestCleanupPlanStaysSilentForLooseRequestOfRetiredUserRequest(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "do-work/archive/retired.md", "- UR-020 <a id=\"ur-020\"></a> — Old request — `do-work/archive/UR-020/`\n")
	writeCleanupFile(t, root, "do-work/archive/REQ-040-x.md", cleanupRequest("REQ-040", "completed", "UR-020"))
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	for _, finding := range plan.Findings {
		if finding.Code == "CLEANUP-UR-NOT-FOUND" {
			t.Errorf("retired UR prompted a missing-folder finding: %+v", finding)
		}
	}
	for _, group := range plan.Groups {
		for _, operation := range group.Operations {
			if operation.Kind == OperationMove && operation.SourcePath == "do-work/archive/REQ-040-x.md" {
				t.Errorf("loose member of a retired UR would move: %+v", operation)
			}
		}
	}
}
