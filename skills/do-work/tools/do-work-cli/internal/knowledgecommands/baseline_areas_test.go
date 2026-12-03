package knowledgecommands

import (
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The area map's "Archived prime names" column must keep names whose prime file is
// gone, and every quoting form of prime_files must count as the same name; a tally
// that dropped either would leave archived REQs mapped to no area. A REQ whose
// frontmatter does not parse must be named, or the draft silently omits it, and a
// directory named like a prime is not a prime. A name listed twice in one REQ
// (REQ-002) counts that REQ once, or the tally and its ids overstate the area.
func TestBaselineAreasTalliesPrimeNamesDomainsAndUnprimedRequests(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "docs/prime-auth.md", "# Prime: auth\n")
	writeFixture(t, root, "docs/prime-folder.md/README.md", "not a prime\n")
	writeFixture(t, root, "do-work/archive/UR-001/REQ-004-broken.md", "# no frontmatter at all\n")
	writeFixture(t, root, "do-work/archive/UR-001/REQ-001-login.md",
		"---\nid: REQ-001\nstatus: completed\ndomain: backend\nprime_files: [\"docs/prime-auth.md\", 'old/prime-sessions.md']\n---\n# Login\n")
	writeFixture(t, root, "do-work/working/REQ-002-logout.md",
		"---\nid: REQ-002\nstatus: claimed\ndomain: backend\nprime_files: [docs/prime-auth.md, docs/prime-auth.md]\n---\n# Logout\n")
	writeFixture(t, root, "do-work/queue/REQ-003-banner.md",
		"---\nid: REQ-003\nstatus: pending\ndomain: frontend\nprime_files: [docs/prime-folder.md]\n---\n# Banner\n")
	writeFixture(t, root, "do-work/queue/REQ-005-footer.md",
		"---\nid: REQ-005\nstatus: pending\nprime_files: []\n---\n# Footer\n")

	result := handleBaselineAreas(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%s findings=%+v", result.Outcome, result.Findings)
	}
	got := []string{}
	for _, finding := range result.Findings {
		got = append(got, finding.Code+"|"+strings.Join(finding.AffectedPaths, ",")+"|"+strings.Join(finding.AffectedIDs, ",")+"|"+strings.Join(finding.Evidence, ";"))
	}
	want := []string{
		"BASELINE-DOMAIN|||domain backend is set on 2 REQs (1 archived)",
		"BASELINE-DOMAIN|||domain frontend is set on 1 REQs (0 archived)",
		"BASELINE-PRIME-MISSING|docs/prime-folder.md|REQ-003|prime_files value named by 1 REQs (0 archived); no file at this path",
		"BASELINE-PRIME-MISSING|old/prime-sessions.md|REQ-001|prime_files value named by 1 REQs (1 archived); no file at this path",
		"BASELINE-PRIME-PRESENT|docs/prime-auth.md|REQ-001,REQ-002|prime_files value named by 2 REQs (1 archived); the file exists",
		"BASELINE-REQ-UNREADABLE|do-work/archive/UR-001/REQ-004-broken.md||frontmatter did not parse, so this REQ is not in the tally: " + requestmodel.ErrFrontmatterMissing.Error(),
		"BASELINE-REQ-WITHOUT-PRIME||REQ-005|1 REQs name no prime_files value; assign each one an area in the areas.md Request | Area table",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("findings:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// A prime_files value that climbs out of the repository must never be reported as
// an existing prime, or the area map would point at a file outside the project.
func TestBaselineAreasTreatsEscapingPrimeNameAsMissingAndRefusesArguments(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "outside-prime.md", "# outside\n")
	writeFixture(t, root, "project/do-work/archive/UR-001/REQ-001-x.md",
		"---\nid: REQ-001\nstatus: completed\nprime_files: [../outside-prime.md]\n---\n# X\n")
	result := handleBaselineAreas(commandruntime.ExecutionContext{RepositoryRoot: root + "/project"}, nil)
	if len(result.Findings) != 1 || result.Findings[0].Code != "BASELINE-PRIME-MISSING" {
		t.Fatalf("findings=%+v", result.Findings)
	}
	refused := handleBaselineAreas(commandruntime.ExecutionContext{RepositoryRoot: root + "/project"}, []string{"--area", "auth"})
	if refused.Outcome != resultmodel.OutcomeFailure || refused.Findings[0].Code != "KNOWLEDGE-USAGE" {
		t.Fatalf("refused=%+v", refused)
	}
}
