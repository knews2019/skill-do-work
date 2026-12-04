package cleanup

import (
	"slices"
	"strings"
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

// Pass 4: a run whose manifest names only a retired REQ is stale. With an
// unreadable retired list (D-03) the id resolves nothing, so the run is never offered.
func TestCleanupReportsRunOfRetiredRequestAsStale(t *testing.T) {
	for _, readable := range []bool{true, false} {
		t.Run(map[bool]string{true: "readable retired list", false: "unreadable retired list"}[readable], func(t *testing.T) {
			root := cleanupRepository(t)
			writeCleanupFile(t, root, "README.md", "tracked\n")
			if readable {
				writeCleanupFile(t, root, "do-work/archive/retired.md", "- REQ-201 <a id=\"req-201\"></a> — Old work — `do-work/archive/UR-005/REQ-201-old.md` — It did a thing.\n")
			} else {
				writeCleanupFile(t, root, "do-work/archive/retired.md/placeholder", "a directory where the retired list belongs\n")
			}
			commitCleanupFixture(t, root)
			writeCleanupFile(t, root, "do-work/runs/run-r/manifest.md", "Status: synthesized\nRequests: REQ-201\n")
			ageRunTree(t, root, "do-work/runs/run-r", staleFixtureAge)
			_, result := runCleanupCommand(t, root, "--dry-run")
			finding, stale := staleFindingFor(result, "CLEANUP-STALE-RUN", "do-work/runs/run-r")
			if readable && (!stale || !strings.Contains(strings.Join(finding.Evidence, "\n"), "REQ-201 retired")) {
				t.Fatalf("run of retired REQ-201 not reported stale: %#v", result.Findings)
			}
			if !readable && stale {
				t.Fatalf("unreadable retired list made run-r stale: %#v", finding)
			}
		})
	}
}
