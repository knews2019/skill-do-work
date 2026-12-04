package doctor

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

// A future doctor dependency check that reads MissingTargets without the
// retired rule would warn about a retired id. The doctor is silent at base.
func TestDoctorStaysSilentForRetiredIDs(t *testing.T) {
	root := t.TempDir()
	writeDoctorFixture(t, root, "do-work/archive/retired.md",
		"- REQ-010 <a id=\"req-010\"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.\n"+
			"- UR-005 <a id=\"ur-005\"></a> — Old request — `do-work/archive/UR-005/`\n")
	writeDoctorFixture(t, root, "do-work/queue/REQ-020-x.md", doctorRequest("REQ-020", "pending", "depends_on: [REQ-010]\n", "Body."))
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	result := ScanRepository(context.Background(), snapshot, ScanOptions{Now: time.Now().UTC()})
	for _, finding := range result.Findings {
		if strings.Contains(fmt.Sprintf("%+v", finding), "REQ-010") {
			t.Errorf("doctor finding names a retired ID: %+v", finding)
		}
	}
}
