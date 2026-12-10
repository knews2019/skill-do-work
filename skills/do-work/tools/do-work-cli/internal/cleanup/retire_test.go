package cleanup

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

var retireTestNow = time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)

var (
	retireOldTime    = retireTestNow.AddDate(0, 0, -90).Format(time.RFC3339)
	retireRecentTime = retireTestNow.AddDate(0, 0, -5).Format(time.RFC3339)
	retireAlphaPrime = []string{"src/alpha/prime-alpha.md"}
	retireBetaPrime  = []string{"src/beta/prime-beta.md"}
)

const retireAreaMapText = "# Feature areas\n\n" +
	"| Area | Requirements | Prime | Archived prime names | State |\n" +
	"| --- | --- | --- | --- | --- |\n" +
	"| alpha | none | `src/alpha/prime-alpha.md` | none | covered |\n" +
	"| beta | none | `src/beta/prime-beta.md` | none | not covered |\n"

const retireAreaMapPath = "docs/product-requirements/areas.md"

// retireRequest builds one REQ record; extraFrontmatter lines go before the closing fence.
func retireRequest(id, status, userRequest, completedAt string, primeFiles []string, extraFrontmatter string) string {
	var builder strings.Builder
	builder.WriteString("---\nid: " + id + "\ntitle: Request " + id + "\nstatus: " + status + "\n")
	if userRequest != "" {
		builder.WriteString("user_request: " + userRequest + "\n")
	}
	if completedAt != "" {
		builder.WriteString("completed_at: " + completedAt + "\n")
	}
	if len(primeFiles) > 0 {
		builder.WriteString("prime_files: [" + strings.Join(primeFiles, ", ") + "]\n")
	}
	builder.WriteString(extraFrontmatter)
	builder.WriteString("---\n# Request " + id + "\n\n## What\n\nDoes " + id + ". More text.\n")
	return builder.String()
}

func retireInput(id string) string {
	return "---\nid: " + id + "\ntitle: The " + id + " request\n---\nInput\n"
}

// retireBaseFixture writes a repository whose only archived UR, UR-001, is eligible. Callers
// add files before committing.
func retireBaseFixture(t *testing.T) string {
	t.Helper()
	installRetireClock(t)
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/input.md", retireInput("UR-001"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-001-x.md", retireRequest("REQ-001", "completed", "UR-001", retireOldTime, retireAlphaPrime, ""))
	return repositoryRoot
}

// retirePreviewFixture includes covered, uncovered, unmapped, recent and explicitly held groups.
func retirePreviewFixture(t *testing.T) string {
	t.Helper()
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, retireAreaMapPath, retireAreaMapText)
	for _, archived := range []struct {
		folder, userRequest, requestID, completedAt string
		primeFiles                                  []string
	}{
		{"do-work/archive/UR-002", "UR-002", "REQ-002", retireTestNow.AddDate(0, 0, -40).Format(time.RFC3339), retireBetaPrime},
		{"do-work/archive/UR-003", "UR-003", "REQ-003", retireRecentTime, retireAlphaPrime},
		{"do-work/archive/hold/UR-004", "UR-004", "REQ-004", retireOldTime, retireAlphaPrime},
		{"do-work/archive/UR-005", "UR-005", "REQ-005", retireOldTime, nil},
	} {
		writeCleanupFile(t, repositoryRoot, archived.folder+"/input.md", retireInput(archived.userRequest))
		writeCleanupFile(t, repositoryRoot, archived.folder+"/"+archived.requestID+"-x.md",
			retireRequest(archived.requestID, "completed", archived.userRequest, archived.completedAt, archived.primeFiles, ""))
	}
	return repositoryRoot
}

func installRetireClock(t *testing.T) {
	t.Helper()
	previousNow := retireNow
	retireNow = func() time.Time { return retireTestNow }
	t.Cleanup(func() { retireNow = previousNow })
}

func runRetireCLI(t *testing.T, repositoryRoot, outputFormat string, arguments ...string) (resultmodel.CommandResult, int, []byte) {
	t.Helper()
	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	exitCode := runtime.Run(append([]string{"--repo-root", repositoryRoot, "--format", outputFormat}, arguments...))
	var result resultmodel.CommandResult
	if outputFormat == "json" {
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatalf("decode %v output: %v\n%s", arguments, err, output.String())
		}
	}
	return result, exitCode, output.Bytes()
}

// retireFindingsFor returns the findings with the code whose first affected id is the id ("" for any).
func retireFindingsFor(result resultmodel.CommandResult, code, firstID string) []resultmodel.CommandFinding {
	matches := []resultmodel.CommandFinding{}
	for _, finding := range result.Findings {
		if finding.Code != code {
			continue
		}
		if firstID != "" && (len(finding.AffectedIDs) == 0 || finding.AffectedIDs[0] != firstID) {
			continue
		}
		matches = append(matches, finding)
	}
	return matches
}

func retireCodes(result resultmodel.CommandResult) []string {
	codes := []string{}
	for _, finding := range result.Findings {
		codes = append(codes, finding.Code+"("+strings.Join(finding.AffectedIDs, ",")+")")
	}
	return codes
}

func requireNoDeletingNextArgv(t *testing.T, result resultmodel.CommandResult) {
	t.Helper()
	for _, finding := range result.Findings {
		for _, argument := range finding.NextArgv {
			if strings.Contains(argument, "--commit") {
				t.Errorf("finding %s offers the deleting call as next_argv: %v", finding.Code, finding.NextArgv)
			}
		}
	}
}

// retireTreeBytes reads every file outside .git, so a comparison catches any write.
func retireTreeBytes(t *testing.T, repositoryRoot string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(repositoryRoot, func(path string, entry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		contents, readError := os.ReadFile(path)
		if readError != nil {
			return readError
		}
		files[repoRelative(repositoryRoot, path)] = string(contents)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func requireSameTree(t *testing.T, label string, before, after map[string]string) {
	t.Helper()
	for path, contents := range before {
		if afterContents, present := after[path]; !present {
			t.Errorf("%s: %s disappeared", label, path)
		} else if afterContents != contents {
			t.Errorf("%s: %s changed", label, path)
		}
	}
	for path := range after {
		if _, present := before[path]; !present {
			t.Errorf("%s: %s appeared", label, path)
		}
	}
}

func requireEmptyIndex(t *testing.T, repositoryRoot string) {
	t.Helper()
	if staged := runCleanupGit(t, repositoryRoot, "diff", "--cached", "--name-only"); staged != "" {
		t.Errorf("index is not empty: %s", staged)
	}
}

func pathAbsent(t *testing.T, repositoryRoot, relativePath string) bool {
	t.Helper()
	_, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)))
	return errors.Is(err, fs.ErrNotExist)
}

func TestRetireDryRunIgnoresCoverageAndKeepsAgeAndHoldFolder(t *testing.T) {
	repositoryRoot := retirePreviewFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	headBefore := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	treeBefore := retireTreeBytes(t, repositoryRoot)
	for _, arguments := range [][]string{{"retire", "--dry-run"}, {"retire"}} {
		result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", arguments...)
		eligible := retireFindingsFor(result, "RETIRE-ELIGIBLE", "")
		if len(eligible) != 3 {
			t.Errorf("%v: eligible findings = %d, want 3", arguments, len(eligible))
		}
		for _, suffix := range []string{"001", "002", "005"} {
			userRequestID, requestID := "UR-"+suffix, "REQ-"+suffix
			findings := retireFindingsFor(result, "RETIRE-ELIGIBLE", userRequestID)
			if len(findings) != 1 || !slices.Equal(findings[0].AffectedIDs, []string{userRequestID, requestID}) {
				t.Errorf("%v: %s and %s must be eligible; findings %v", arguments, userRequestID, requestID, retireCodes(result))
			}
		}
		heldReasons := map[string]string{
			"UR-003": "RETIRE-HELD-TOO-RECENT",
			"UR-004": "RETIRE-HELD-IN-HOLD-FOLDER",
		}
		for _, finding := range result.Findings {
			if strings.HasPrefix(finding.Code, "RETIRE-HELD-") {
				if len(finding.AffectedIDs) == 0 || heldReasons[finding.AffectedIDs[0]] != finding.Code {
					t.Errorf("%v: unexpected hold %s for %v", arguments, finding.Code, finding.AffectedIDs)
				} else {
					delete(heldReasons, finding.AffectedIDs[0])
				}
			}
			if strings.HasPrefix(finding.Code, "RETIRE-NEXT-") {
				t.Errorf("%v: unexpected preview recommendation %s", arguments, finding.Code)
			}
		}
		if len(heldReasons) != 0 {
			t.Errorf("%v: missing holds %v", arguments, heldReasons)
		}
		if result.Outcome != resultmodel.OutcomeSuccess || exitCode != 0 {
			t.Errorf("%v: outcome %s exit %d, want success and 0\n%s", arguments, result.Outcome, exitCode, output)
		}
		requireNoDeletingNextArgv(t, result)
		requireSameTree(t, strings.Join(arguments, " "), treeBefore, retireTreeBytes(t, repositoryRoot))
		if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != headBefore {
			t.Errorf("%v: HEAD moved to %s", arguments, head)
		}
		requireEmptyIndex(t, repositoryRoot)
	}
}

func TestRetireDryRunIgnoresMissingOrInvalidAreaMap(t *testing.T) {
	for _, mapState := range []string{"missing", "invalid"} {
		t.Run(mapState, func(t *testing.T) {
			root := retireBaseFixture(t)
			writeCleanupFile(t, root, "do-work/archive/UR-001/REQ-001-x.md",
				retireRequest("REQ-001", "completed", "UR-001", retireTestNow.AddDate(0, 0, -40).Format(time.RFC3339), retireBetaPrime, ""))
			if mapState == "invalid" {
				writeCleanupFile(t, root, retireAreaMapPath, "invalid area map\n")
			}
			commitCleanupFixture(t, root)
			result, exitCode, output := runRetireCLI(t, root, "json", "retire", "--dry-run")
			if exitCode != 0 || len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "UR-001")) != 1 {
				t.Fatalf("want an eligible group, got exit %d: %s", exitCode, output)
			}
		})
	}
}

// The commit run is the only deleting path. It must remove the folder and its loose member in
// one commit, leave one parseable lookup line per id under a heading naming the commit that
// still holds the files, keep doc links valid, and touch nothing in the live folders.
func TestRetireCommitRemovesFolderWritesLookupLinesAndRepointsLinks(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/hold/UR-004/input.md", retireInput("UR-004"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/hold/UR-004/REQ-004-x.md", retireRequest("REQ-004", "completed", "UR-004", retireOldTime, nil, ""))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-001-x.md", strings.Replace(
		retireRequest("REQ-001", "completed", "UR-001", retireOldTime, retireAlphaPrime, ""),
		"Does REQ-001. More text.\n", "The first sentence wraps\nover two lines. The second sentence stays out.\n\nA later paragraph.\n", 1))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-006-loose.md", retireRequest("REQ-006", "completed", "UR-001", retireOldTime, retireAlphaPrime, ""))
	writeCleanupFile(t, repositoryRoot, "docs/guide.md", "See [the old REQ](../do-work/archive/UR-001/REQ-001-x.md#lessons-learned) and [its UR](../do-work/archive/UR-001/).\n")
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-010/input.md", retireInput("UR-010"))
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-010-next.md", retireRequest("REQ-010", "pending", "UR-010", "", retireAlphaPrime, ""))
	commitCleanupFixture(t, repositoryRoot)
	headBefore := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	writeCleanupFile(t, repositoryRoot, "other.txt", "staged work\n")
	runCleanupGit(t, repositoryRoot, "add", "other.txt")
	liveBefore := retireTreeBytes(t, repositoryRoot)

	result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if count := runCleanupGit(t, repositoryRoot, "rev-list", "--count", headBefore+"..HEAD"); count != "1" {
		t.Fatalf("commits made = %s, want 1; codes %v\n%s", count, retireCodes(result), output)
	}
	requireNoDeletingNextArgv(t, result)
	if len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("retire outcome = %s, findings = %v", result.Outcome, retireCodes(result))
	}
	if staged := runCleanupGit(t, repositoryRoot, "diff", "--cached", "--name-only"); staged != "other.txt" {
		t.Errorf("staged paths = %q", staged)
	}
	for _, removed := range []string{"do-work/archive/UR-001", "do-work/archive/REQ-006-loose.md"} {
		if !pathAbsent(t, repositoryRoot, removed) {
			t.Errorf("%s is still on disk", removed)
		}
		if tracked := runCleanupGit(t, repositoryRoot, "ls-tree", "-r", "--name-only", "HEAD", "--", removed); tracked != "" {
			t.Errorf("%s is still in HEAD: %s", removed, tracked)
		}
	}
	retiredBytes, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil {
		t.Fatal(err)
	}
	retiredText := string(retiredBytes)
	records := repositorymodel.ParseRetiredRecords(retiredText)
	if keys := strings.Join(records.IDKeys(), ","); keys != "REQ-1,REQ-6,UR-1" {
		t.Errorf("retired ids = %s\n%s", keys, retiredText)
	}
	if !strings.Contains(retiredText, "\n## Retired 2026-12-04 from commit "+headBefore+"\n") {
		t.Errorf("heading does not name the previous HEAD %s:\n%s", headBefore, retiredText)
	}
	wantRequestLine := "- REQ-001 <a id=\"req-001\"></a> — Request REQ-001 — `do-work/archive/UR-001/REQ-001-x.md` — status: completed — The first sentence wraps over two lines.\n"
	if !strings.Contains(retiredText, wantRequestLine) {
		t.Errorf("REQ-001 line missing; want %q in:\n%s", wantRequestLine, retiredText)
	}
	for id, wantPath := range map[string]string{"UR-001": "do-work/archive/UR-001/", "REQ-001": "do-work/archive/UR-001/REQ-001-x.md", "REQ-006": "do-work/archive/REQ-006-loose.md"} {
		if lookup, found := records.Lookup(id); !found || lookup.Path != wantPath || lookup.Commit != headBefore {
			t.Errorf("Lookup(%s) = %+v, %t", id, lookup, found)
		}
	}
	guide, err := os.ReadFile(filepath.Join(repositoryRoot, "docs/guide.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(guide) != "See [the old REQ](../do-work/archive/retired.md#req-001) and [its UR](../do-work/archive/retired.md#ur-001).\n" {
		t.Errorf("guide = %q", guide)
	}
	for _, anchor := range []string{`<a id="req-001"></a>`, `<a id="ur-001"></a>`} {
		if !strings.Contains(retiredText, anchor) {
			t.Errorf("retired.md has no anchor %s", anchor)
		}
	}
	liveAfter := retireTreeBytes(t, repositoryRoot)
	for path, contents := range liveBefore {
		for _, liveFolder := range []string{"do-work/queue/", "do-work/working/", "do-work/user-requests/", "do-work/archive/hold/"} {
			if strings.HasPrefix(path, liveFolder) && liveAfter[path] != contents {
				t.Errorf("%s changed", path)
			}
		}
	}
	committed := strings.Fields(runCleanupGit(t, repositoryRoot, "show", "--no-renames", "--pretty=format:", "--name-only", "HEAD"))
	if strings.Join(committed, ",") != "do-work/archive/REQ-006-loose.md,do-work/archive/UR-001/REQ-001-x.md,do-work/archive/UR-001/input.md,do-work/archive/retired.md,docs/guide.md" {
		t.Errorf("committed paths = %v", committed)
	}
}

func TestRetireCommitPreservesMemberOutcomes(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md",
		retireRequest("REQ-002", "cancelled", "UR-001", retireOldTime, retireAlphaPrime, ""))
	commitCleanupFixture(t, repositoryRoot)

	_, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if exitCode != 0 || !pathAbsent(t, repositoryRoot, "do-work/archive/UR-001") {
		t.Fatalf("retire failed to remove UR-001: %s", output)
	}
	retired := runCleanupGit(t, repositoryRoot, "show", "HEAD:do-work/archive/retired.md")
	records := repositorymodel.ParseRetiredRecords(retired)
	for id, status := range map[string]string{"REQ-001": "completed", "REQ-002": "cancelled"} {
		if lookup, found := records.Lookup(id); !found || lookup.FinalStatus != status {
			t.Errorf("Lookup(%s) = %+v, want status %q", id, lookup, status)
		}
		if !strings.Contains(retired, id+"-x.md` — status: "+status+" — Does "+id+".") {
			t.Errorf("%s lookup line lacks status %q:\n%s", id, status, retired)
		}
	}
}

// A retired REQ must stay readable: show prints the exact bytes from the batch commit, and a
// record still on disk is printed from disk. A wrong path or commit prints nothing useful.
func TestShowPrintsRetiredRequestByteForByteFromGit(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	onDiskPath := "do-work/archive/REQ-002-x.md"
	writeCleanupFile(t, repositoryRoot, onDiskPath, retireRequest("REQ-002", "completed", "", retireRecentTime, nil, ""))
	commitCleanupFixture(t, repositoryRoot)
	if result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit"); len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("retire --commit did not commit; codes %v\n%s", retireCodes(result), output)
	}
	for id, path := range map[string]string{"REQ-001": "do-work/archive/UR-001/REQ-001-x.md", "UR-001": "do-work/archive/UR-001/input.md"} {
		want := runCleanupGitBytes(t, repositoryRoot, "show", "HEAD~1:"+path)
		_, exitCode, output := runRetireCLI(t, repositoryRoot, "text", "show", id)
		if exitCode != 0 || !bytes.Equal(output, want) {
			t.Errorf("show %s: exit %d, output %q, want %q", id, exitCode, output, want)
		}
		result, _, _ := runRetireCLI(t, repositoryRoot, "json", "show", id)
		resolved := retireFindingsFor(result, "SHOW-RESOLVED", id)
		if len(resolved) != 1 || !strings.Contains(strings.Join(resolved[0].Evidence, " "), "source=git") {
			t.Errorf("show %s JSON = codes %v, %#v", id, retireCodes(result), resolved)
		}
	}
	onDisk, err := os.ReadFile(filepath.Join(repositoryRoot, onDiskPath))
	if err != nil {
		t.Fatal(err)
	}
	if _, exitCode, output := runRetireCLI(t, repositoryRoot, "text", "show", "REQ-002"); exitCode != 0 || !bytes.Equal(output, onDisk) {
		t.Errorf("show REQ-002 from disk: exit %d, output %q", exitCode, output)
	}
	if result, exitCode, _ := runRetireCLI(t, repositoryRoot, "json", "show", "REQ-999"); exitCode == 0 || len(retireFindingsFor(result, "SHOW-NOT-FOUND", "")) != 1 {
		t.Errorf("show REQ-999: exit %d, codes %v", exitCode, retireCodes(result))
	}
}

func runCleanupGitBytes(t *testing.T, repositoryRoot string, args ...string) []byte {
	t.Helper()
	contents, err := cleanupGitBytes(t.Context(), repositoryRoot, args...)
	if err != nil {
		t.Fatal(err)
	}
	return contents
}

// Each subtest is one condition that makes deleting UR-001 unsafe while everything else says
// eligible. Missing any one of them deletes a live, unfinished, uncommitted or linked record.
func TestRetireDryRunWarnsAboutArchivePathMentions(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "reports/history.html", "do-work/archive/UR-001/input.md")
	writeCleanupFile(t, repositoryRoot, "scripts/check.sh", "cat do-work/archive/UR-001/input.md")
	commitCleanupFixture(t, repositoryRoot)

	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--dry-run")
	if exitCode != 0 || len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "UR-001")) != 1 {
		t.Fatalf("expected UR-001 to be eligible, exit %d: %s", exitCode, output)
	}
	warnings := retireFindingsFor(result, "RETIRE-WARN-CODE-REFERENCE", "UR-001")
	if len(warnings) != 1 || warnings[0].Severity != resultmodel.SeverityWarning ||
		strings.Join(warnings[0].AffectedPaths, ",") != "reports/history.html,scripts/check.sh" {
		t.Fatalf("expected one warning naming both files: %s", output)
	}
}

func TestRetireHoldsURForEveryUnsafeCondition(t *testing.T) {
	holdCases := []struct {
		name, code string
		// beforeCommit edits the fixture before the commit; afterCommit dirties the checkout.
		beforeCommit, afterCommit func(t *testing.T, repositoryRoot string)
	}{
		{name: "no input record", code: "RETIRE-HELD-UR-RECORD", beforeCommit: func(t *testing.T, repositoryRoot string) {
			if err := os.Remove(filepath.Join(repositoryRoot, "do-work/archive/UR-001/input.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "second input record", code: "RETIRE-HELD-UR-RECORD", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-001/input.md", retireInput("UR-001"))
		}},
		{name: "completed member in queue", code: "RETIRE-HELD-MEMBER-NOT-ARCHIVED", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-001", retireOldTime, retireAlphaPrime, ""))
		}},
		// HasID reads UR-1 as UR-001 once retired, so membership must match by number too.
		{name: "queued member names the UR without padding", code: "RETIRE-HELD-MEMBER-NOT-ARCHIVED", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-1", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "failed member", code: "RETIRE-HELD-MEMBER-OPEN", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "failed", "UR-001", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "REQ in the folder names another UR", code: "RETIRE-HELD-MEMBER-ELSEWHERE", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-009", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "id collision", code: "RETIRE-HELD-ID-COLLISION", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-001-copy.md", retireRequest("REQ-001", "completed", "UR-001", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "already retired", code: "RETIRE-HELD-ALREADY-RETIRED", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/retired.md", "# Retired requests\n\n- REQ-001 <a id=\"req-001\"></a> — Old line — `do-work/archive/UR-001/REQ-001-x.md`\n")
		}},
		{name: "no members", code: "RETIRE-HELD-NO-COMPLETION-TIME", beforeCommit: func(t *testing.T, repositoryRoot string) {
			if err := os.Remove(filepath.Join(repositoryRoot, "do-work/archive/UR-001/REQ-001-x.md")); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "member without completed_at", code: "RETIRE-HELD-NO-COMPLETION-TIME", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-001", "", retireAlphaPrime, ""))
		}},
		{name: "cancelled member is a live dependency", code: "RETIRE-HELD-CANCELLED-DEPENDENCY", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "cancelled", "UR-001", retireOldTime, retireAlphaPrime, ""))
			writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-009/input.md", retireInput("UR-009"))
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-003-x.md", retireRequest("REQ-003", "pending", "UR-009", "", retireAlphaPrime, "depends_on: [REQ-002]\n"))
		}},
		{name: "follow-up of a failed original", code: "RETIRE-HELD-FAILED-ORIGINAL", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-001", retireOldTime, retireAlphaPrime, "addendum_to: REQ-003\n"))
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-009/input.md", retireInput("UR-009"))
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-009/REQ-003-x.md", retireRequest("REQ-003", "failed", "UR-009", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "untracked file", code: "RETIRE-HELD-UNCOMMITTED", afterCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/notes.txt", "scratch\n")
		}},
		{name: "modified file", code: "RETIRE-HELD-UNCOMMITTED", afterCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-001-x.md", retireRequest("REQ-001", "completed", "UR-001", retireOldTime, retireAlphaPrime, "")+"An edit.\n")
		}},
		{name: "ignored file", code: "RETIRE-HELD-UNCOMMITTED",
			beforeCommit: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, ".gitignore", "*.log\n")
			},
			afterCommit: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/debug.log", "ignored\n")
			}},
		{name: "embedded image", code: "RETIRE-HELD-ASSET-LINK", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/assets/shot.png", "png\n")
			writeCleanupFile(t, repositoryRoot, "reports/history.html", "do-work/archive/UR-001/input.md")
			writeCleanupFile(t, repositoryRoot, "docs/page.md", "![shot](../do-work/archive/UR-001/assets/shot.png)\n")
		}},
		{name: "HTML src attribute", code: "RETIRE-HELD-ASSET-LINK", beforeCommit: func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/assets/shot.png", "png\n")
			writeCleanupFile(t, repositoryRoot, "docs/page.md", "<img src='../do-work/archive/UR-001/assets/shot.png' alt=\"shot\">\n")
		}},
	}
	for _, holdCase := range holdCases {
		t.Run(holdCase.name, func(t *testing.T) {
			repositoryRoot := retireBaseFixture(t)
			if holdCase.beforeCommit != nil {
				holdCase.beforeCommit(t, repositoryRoot)
			}
			commitCleanupFixture(t, repositoryRoot)
			if holdCase.afterCommit != nil {
				holdCase.afterCommit(t, repositoryRoot)
			}
			result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--dry-run")
			heldBy := []string{}
			for _, finding := range result.Findings {
				if strings.HasPrefix(finding.Code, "RETIRE-HELD-") && finding.AffectedIDs[0] == "UR-001" {
					heldBy = append(heldBy, finding.Code)
				}
			}
			// Only this condition may hold UR-001, or the subtest proves another reason's code.
			if strings.Join(heldBy, ",") != holdCase.code {
				t.Errorf("UR-001 holds = %v, want only %s; codes %v\n%s", heldBy, holdCase.code, retireCodes(result), output)
			}
			if len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "UR-001")) != 0 {
				t.Errorf("UR-001 is eligible despite %s", holdCase.name)
			}
		})
	}
}

// An input retire cannot read could hide a member, so the whole command
// stops before planning, and --commit must not change anything either.
func TestRetireRefusesUnreadableInputs(t *testing.T) {
	refusalCases := []struct {
		name, code string
		prepare    func(t *testing.T, repositoryRoot string)
	}{
		{"retired list is a directory", "RETIRE-INPUT-UNREADABLE", func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/archive/retired.md/keep.txt", "not a list\n")
		}},
		{"damaged REQ elsewhere", "RETIRE-INPUT-UNREADABLE", func(t *testing.T, repositoryRoot string) {
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-020-bad.md", "---\nid: REQ-020\nstatus: pending\n")
		}},
	}
	for _, refusalCase := range refusalCases {
		t.Run(refusalCase.name, func(t *testing.T) {
			repositoryRoot := retireBaseFixture(t)
			refusalCase.prepare(t, repositoryRoot)
			commitCleanupFixture(t, repositoryRoot)
			headBefore := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
			treeBefore := retireTreeBytes(t, repositoryRoot)
			for _, arguments := range [][]string{{"retire", "--dry-run"}, {"retire", "--commit"}} {
				result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", arguments...)
				refusals := retireFindingsFor(result, refusalCase.code, "")
				if len(refusals) != 1 || result.Outcome != resultmodel.OutcomeRefused || exitCode != 1 || len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "")) != 0 {
					t.Fatalf("%v: outcome %s exit %d, codes %v\n%s", arguments, result.Outcome, exitCode, retireCodes(result), output)
				}
				requireNoDeletingNextArgv(t, result)
				requireSameTree(t, strings.Join(arguments, " "), treeBefore, retireTreeBytes(t, repositoryRoot))
				if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != headBefore {
					t.Errorf("%v: HEAD moved", arguments)
				}
				requireEmptyIndex(t, repositoryRoot)
			}
		})
	}
}

func TestRetireRevertAfterForeignCommit(t *testing.T) {
	root := retireBaseFixture(t)
	commitCleanupFixture(t, root)
	writeCleanupFile(t, root, "foreign.txt", "other session\n")
	hook := "#!/bin/sh\ngit -c core.hooksPath=/dev/null add -- foreign.txt && git -c core.hooksPath=/dev/null commit --only -qm foreign -- foreign.txt\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "post-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	result, _, _ := runRetireCLI(t, root, "json", "retire", "--commit")
	if got := runCleanupGit(t, root, "log", "-1", "--format=%s"); got != "foreign" {
		t.Fatalf("post-commit hook did not advance HEAD: %q", got)
	}
	own := runCleanupGit(t, root, "rev-parse", "HEAD^")
	committed := retireFindingsFor(result, "RETIRE-COMMITTED", "")
	if result.Outcome != resultmodel.OutcomeSuccess || len(committed) != 1 || len(retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")) != 0 {
		t.Fatalf("outcome = %s, findings = %v", result.Outcome, retireCodes(result))
	}
	if !slices.Contains(committed[0].Evidence, "commit="+own) {
		t.Fatalf("committed evidence = %v, want retire commit %s", committed[0].Evidence, own)
	}
}

func TestRetireOmitsRevertForUnknownCommit(t *testing.T) {
	root := retireBaseFixture(t)
	commitCleanupFixture(t, root)
	hook := "#!/bin/sh\nforeign=$(git commit-tree HEAD^{tree} -p HEAD -m foreign) && git update-ref HEAD \"$foreign\"\nexit 1\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	result, _, _ := runRetireCLI(t, root, "json", "retire", "--commit")
	failures := retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")
	if result.Outcome != resultmodel.OutcomeRisk || len(failures) != 1 || runCleanupGit(t, root, "log", "-1", "--format=%s") != "foreign" {
		t.Fatalf("outcome = %s, findings = %v", result.Outcome, retireCodes(result))
	}
	if reason := failures[0].AutomationStopReason; strings.Contains(reason, "git revert") || !strings.Contains(reason, "identify") {
		t.Errorf("ambiguous commit stop reason = %q", reason)
	}
}

// A commit that landed with a known id is a success. The check after it is a warning that
// names the reason and the revert, and the empty archive folders are removed as on a clean run.
func TestRetireReportsRevertWhenCommitVerificationFails(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	writeCleanupFile(t, repositoryRoot, "extra.txt", "extra hook change\n")
	hookPath := filepath.Join(repositoryRoot, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\ngit add -- extra.txt\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	result, _, _ := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	sha := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	committed := retireFindingsFor(result, "RETIRE-COMMITTED", "")
	if result.Outcome != resultmodel.OutcomeSuccess || len(committed) != 1 || len(retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")) != 0 {
		t.Fatalf("outcome = %s, findings = %v", result.Outcome, retireCodes(result))
	}
	if !slices.Contains(committed[0].Evidence, "commit="+sha) {
		t.Errorf("committed evidence = %v, want commit %s", committed[0].Evidence, sha)
	}
	warnings := retireFindingsFor(result, "RETIRE-COMMIT-WARNING", "")
	if len(warnings) != 1 || warnings[0].Severity != resultmodel.SeverityWarning || !slices.Equal(warnings[0].NextArgv, []string{"git", "revert", sha}) || len(warnings[0].Evidence) == 0 {
		t.Fatalf("warnings = %#v, want one warning with the reason and git revert %s", warnings, sha)
	}
	if !strings.Contains(warnings[0].AutomationStopReason, "git revert "+sha) {
		t.Errorf("warning stop reason = %q", warnings[0].AutomationStopReason)
	}
	for _, change := range result.Changes {
		if change.Detail != "applied" {
			t.Errorf("change %#v is not applied", change)
		}
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "archive", "UR-001")); !os.IsNotExist(err) {
		t.Errorf("empty retired folder remains: %v", err)
	}
}

// A known commit id does not prove the deletions applied. A hook that restores a file into the
// commit leaves it in HEAD and in the worktree, so that deletion is not labelled applied and the
// warning names it.
func TestRetireDoesNotLabelAppliedWhatTheCommitRestored(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	const restored = "do-work/archive/UR-001/REQ-001-x.md"
	hook := "#!/bin/sh\ngit restore --source=HEAD --staged --worktree -- " + restored + "\n"
	if err := os.WriteFile(filepath.Join(repositoryRoot, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	result, _, _ := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	warnings := retireFindingsFor(result, "RETIRE-COMMIT-WARNING", "")
	if len(warnings) != 1 || len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("outcome = %s, findings = %v", result.Outcome, retireCodes(result))
	}
	if !slices.Contains(warnings[0].AffectedPaths, restored) {
		t.Errorf("warning paths = %v, want %s named", warnings[0].AffectedPaths, restored)
	}
	for _, change := range result.Changes {
		if change.Path == restored && change.Detail == "applied" {
			t.Errorf("restored deletion labelled applied: %#v", change)
		}
		if change.Path != restored && change.Kind == "delete" && change.Detail != "applied" {
			t.Errorf("verified deletion not applied: %#v", change)
		}
	}
}

// A partial run would leave lookup lines without deletions or deletions without lines. One
// failing delete must roll every change back and commit nothing.
func TestRetireCommitRollsBackWhenAnyDeleteFails(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "docs/guide.md", "[old](../do-work/archive/UR-001/REQ-001-x.md)\n")
	commitCleanupFixture(t, repositoryRoot)
	headBefore := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	treeBefore := retireTreeBytes(t, repositoryRoot)
	deleteCalls := 0
	beforeRetireDelete = func(path string) error {
		deleteCalls++
		if deleteCalls == 2 {
			return errors.New("injected delete failure for " + path)
		}
		return nil
	}
	t.Cleanup(func() { beforeRetireDelete = nil })
	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")) != 1 || exitCode == 0 || result.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("exit %d outcome %s codes %v\n%s", exitCode, result.Outcome, retireCodes(result), output)
	}
	if deleteCalls != 2 {
		t.Errorf("delete hook calls = %d, want 2", deleteCalls)
	}
	if !pathAbsent(t, repositoryRoot, "do-work/archive/retired.md") {
		t.Error("retired.md survived the rollback")
	}
	requireSameTree(t, "rollback", treeBefore, retireTreeBytes(t, repositoryRoot))
	if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != headBefore {
		t.Errorf("HEAD moved to %s", head)
	}
	requireEmptyIndex(t, repositoryRoot)
}

// The plan is made a moment before the first change. A REQ that joins the UR in between must
// stop the run, or retire deletes a UR that is no longer finished.
func TestRetireCommitRefusesWhenPlanChangesBeforeMutation(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	headBefore := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	treeBefore := retireTreeBytes(t, repositoryRoot)
	const latePath = "do-work/queue/REQ-030-late.md"
	afterRetirePlan = func() {
		writeCleanupFile(t, repositoryRoot, latePath, retireRequest("REQ-030", "pending", "UR-001", "", retireAlphaPrime, ""))
	}
	t.Cleanup(func() { afterRetirePlan = nil })
	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-PLAN-CHANGED", "")) != 1 || exitCode == 0 {
		t.Fatalf("exit %d codes %v\n%s", exitCode, retireCodes(result), output)
	}
	treeAfter := retireTreeBytes(t, repositoryRoot)
	if _, present := treeAfter[latePath]; !present {
		t.Fatal("the hook did not run")
	}
	delete(treeAfter, latePath)
	requireSameTree(t, "plan changed", treeBefore, treeAfter)
	if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != headBefore {
		t.Errorf("HEAD moved to %s", head)
	}
	requireEmptyIndex(t, repositoryRoot)
}

// A flag retire does not understand must never fall through to a default that deletes, and an
// age it cannot read must not become zero days.
func TestRetireUsageRefusesBadFlags(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	treeBefore := retireTreeBytes(t, repositoryRoot)
	for _, arguments := range [][]string{
		{"--dry-run", "--commit"},
		{"--commit", "--dry-run"},
		{"--older-than"},
		{"--older-than", "30"},
		{"--older-than", "0d"},
		{"--older-than", "-3d"},
		{"--older-than", "3w"},
		{"--older-than", "99999999999999999999d"},
		{"--older-than", "30d", "--older-than", "40d"},
		{"--force"},
		{"UR-001"},
	} {
		result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", append([]string{"retire"}, arguments...)...)
		if len(retireFindingsFor(result, "RETIRE-USAGE", "")) != 1 || exitCode == 0 {
			t.Errorf("retire %v: exit %d codes %v\n%s", arguments, exitCode, retireCodes(result), output)
		}
	}
	requireSameTree(t, "usage", treeBefore, retireTreeBytes(t, repositoryRoot))
	if result, _, _ := runRetireCLI(t, repositoryRoot, "json", "retire", "--older-than", "60d"); len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "UR-001")) != 1 {
		t.Errorf("a valid --older-than was not accepted: codes %v", retireCodes(result))
	}
	if result, _, _ := runRetireCLI(t, repositoryRoot, "json", "retire", "--older-than", "120d"); len(retireFindingsFor(result, "RETIRE-HELD-TOO-RECENT", "UR-001")) != 1 {
		t.Errorf("--older-than 120d did not hold a 90-day-old UR: codes %v", retireCodes(result))
	}
	for _, arguments := range [][]string{{"show"}, {"show", "REQ-1", "REQ-2"}, {"show", "notes"}} {
		if result, exitCode, _ := runRetireCLI(t, repositoryRoot, "json", arguments...); len(retireFindingsFor(result, "SHOW-USAGE", "")) != 1 || exitCode == 0 {
			t.Errorf("%v: exit %d codes %v", arguments, exitCode, retireCodes(result))
		}
	}
}

// retireSecondRunFixture retires UR-001 once, then commits an old UR-002, so the next
// retire --commit takes the append branch. It returns the list bytes and batch commit of the
// first run and the HEAD the second run will name.
func retireSecondRunFixture(t *testing.T) (repositoryRoot string, firstList []byte, firstBatch, secondBatch string) {
	t.Helper()
	repositoryRoot = retireBaseFixture(t)
	commitCleanupFixture(t, repositoryRoot)
	firstBatch = runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	if result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit"); len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("first retire --commit did not commit; codes %v\n%s", retireCodes(result), output)
	}
	firstList, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil {
		t.Fatal(err)
	}
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/input.md", retireInput("UR-002"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-002", retireOldTime, retireAlphaPrime, ""))
	commitCleanupFixture(t, repositoryRoot)
	secondBatch = runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	return repositoryRoot, firstList, firstBatch, secondBatch
}

// Every other retire test starts with no retired.md, so a writer that prepended the new batch
// or rewrote earlier lines (keeping every id, which verifyRetiredList accepts) would commit
// unnoticed. A second run must keep the earlier bytes as an exact prefix and add one batch.
func TestRetireSecondCommitAppendsBatchAndKeepsEarlierBytes(t *testing.T) {
	repositoryRoot, firstList, firstBatch, secondBatch := retireSecondRunFixture(t)
	result, _, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("second retire --commit did not commit; codes %v\n%s", retireCodes(result), output)
	}
	kind := ""
	for _, change := range result.Changes {
		if change.Path == "do-work/archive/retired.md" {
			kind = change.Kind
		}
	}
	if kind != "append" {
		t.Errorf("retired.md change kind = %q, want append", kind)
	}
	secondList, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(secondList), string(firstList)) {
		t.Fatalf("earlier bytes are not a prefix:\n--- first\n%s--- second\n%s", firstList, secondList)
	}
	appended := string(secondList[len(firstList):])
	wantHeading := "\n" + repositorymodel.FormatRetiredBatchHeading(secondBatch, retireTestNow) + "\n\n"
	if !strings.HasPrefix(appended, wantHeading) || strings.Count(appended, "\n## ") != 1 {
		t.Errorf("appended text is not one batch heading naming %s:\n%s", secondBatch, appended)
	}
	records := repositorymodel.ParseRetiredRecords(string(secondList))
	if keys := strings.Join(records.IDKeys(), ","); keys != "REQ-1,REQ-2,UR-1,UR-2" {
		t.Errorf("retired ids = %s", keys)
	}
	for id, wantCommit := range map[string]string{"UR-001": firstBatch, "REQ-001": firstBatch, "UR-002": secondBatch, "REQ-002": secondBatch} {
		if lookup, found := records.Lookup(id); !found || lookup.Commit != wantCommit {
			t.Errorf("Lookup(%s) = %+v, %t; want commit %s", id, lookup, found, wantCommit)
		}
	}
}

// The existing rollback test starts with no retired.md, so it only proves a created list is
// removed. A failed second run must restore the tracked list from HEAD byte for byte, or the
// earlier lookup lines are lost or a half-written batch stays behind.
func TestRetireSecondCommitRollbackKeepsExistingRetiredList(t *testing.T) {
	repositoryRoot, firstList, _, secondBatch := retireSecondRunFixture(t)
	treeBefore := retireTreeBytes(t, repositoryRoot)
	deleteCalls := 0
	appendedBeforeFailure := false
	beforeRetireDelete = func(path string) error {
		deleteCalls++
		if deleteCalls == 2 {
			// The list must already hold the new batch here, or the rollback had nothing to undo.
			onDisk, readError := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
			appendedBeforeFailure = readError == nil && len(onDisk) > len(firstList)
			return errors.New("injected delete failure for " + path)
		}
		return nil
	}
	t.Cleanup(func() { beforeRetireDelete = nil })
	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-TRANSACTION-FAILED", "")) != 1 || exitCode == 0 || result.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("exit %d outcome %s codes %v\n%s", exitCode, result.Outcome, retireCodes(result), output)
	}
	if deleteCalls != 2 || !appendedBeforeFailure {
		t.Errorf("delete hook calls = %d, appended before the failure = %t; want 2 and true", deleteCalls, appendedBeforeFailure)
	}
	listAfter, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work/archive/retired.md"))
	if err != nil || string(listAfter) != string(firstList) {
		t.Errorf("retired.md after rollback differs (err %v):\n%s", err, listAfter)
	}
	requireSameTree(t, "rollback", treeBefore, retireTreeBytes(t, repositoryRoot))
	if head := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD"); head != secondBatch {
		t.Errorf("HEAD moved to %s", head)
	}
	requireEmptyIndex(t, repositoryRoot)
}

func TestRetireDryRunReportsNonCompletedMemberDetails(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed-with-issues", "UR-001", retireOldTime, retireAlphaPrime, ""))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/REQ-003-x.md", retireRequest("REQ-003", "cancelled", "UR-001", retireOldTime, retireAlphaPrime, ""))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/input.md", retireInput("UR-002"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/REQ-004-x.md", retireRequest("REQ-004", "completed", "UR-002", retireOldTime, retireAlphaPrime, ""))
	commitCleanupFixture(t, repositoryRoot)

	result, exitCode, output := runRetireCLI(t, repositoryRoot, "json", "retire", "--dry-run")
	if exitCode != 0 || len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "")) != 2 {
		t.Fatalf("expected two eligible URs, got exit %d: %s", exitCode, output)
	}
	for _, expected := range []struct {
		userRequestID string
		memberDetails string
	}{
		{"UR-001", "member_status=REQ-002 | Request REQ-002 | completed-with-issues\nmember_status=REQ-003 | Request REQ-003 | cancelled"},
		{"UR-002", ""},
	} {
		findings := retireFindingsFor(result, "RETIRE-ELIGIBLE", expected.userRequestID)
		if len(findings) != 1 {
			t.Fatalf("expected %s to be eligible: %s", expected.userRequestID, output)
		}
		var details []string
		for _, evidence := range findings[0].Evidence {
			if strings.HasPrefix(evidence, "member_status=") {
				details = append(details, evidence)
			}
		}
		if actual := strings.Join(details, "\n"); actual != expected.memberDetails {
			t.Errorf("%s member details = %q, want %q", expected.userRequestID, actual, expected.memberDetails)
		}
	}
}

func TestRetireAgeHoldPreventsPlanningAndCommit(t *testing.T) {
	root := retireBaseFixture(t)
	writeCleanupFile(t, root, "do-work/archive/UR-001/REQ-001-x.md", retireRequest("REQ-001", "completed", "UR-001", retireRecentTime, nil, ""))
	commitCleanupFixture(t, root)
	head := runCleanupGit(t, root, "rev-parse", "HEAD")
	for _, mode := range []string{"--dry-run", "--commit"} {
		result, exit, _ := runRetireCLI(t, root, "json", "retire", mode)
		if result.Outcome != resultmodel.OutcomeSuccess || exit != 0 || len(retireFindingsFor(result, "RETIRE-HELD-TOO-RECENT", "UR-001")) != 1 || len(result.Changes) != 0 {
			t.Errorf("%s outcome %s exit %d: unexpected hold or changes: %v", mode, result.Outcome, exit, retireCodes(result))
		}
	}
	if runCleanupGit(t, root, "rev-parse", "HEAD") != head {
		t.Error("HEAD moved despite age hold")
	}
}

// A held candidate is a note, not a failure: dry-run and --commit both succeed (exit 0)
// while keeping the hold and code-reference warning findings in the result.
func TestRetirePlanAndCommitSucceedWithHeldCandidate(t *testing.T) {
	repositoryRoot := retireBaseFixture(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/input.md", retireInput("UR-002"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-002/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-002", retireRecentTime, retireAlphaPrime, ""))
	writeCleanupFile(t, repositoryRoot, "scripts/check.sh", "cat do-work/archive/UR-001/input.md\n")
	commitCleanupFixture(t, repositoryRoot)

	planResult, planExit, planOutput := runRetireCLI(t, repositoryRoot, "json", "retire", "--dry-run")
	if planResult.Outcome != resultmodel.OutcomeSuccess || planExit != 0 {
		t.Fatalf("dry-run: outcome %s exit %d, want success and 0\n%s", planResult.Outcome, planExit, planOutput)
	}
	if len(retireFindingsFor(planResult, "RETIRE-ELIGIBLE", "UR-001")) != 1 ||
		len(retireFindingsFor(planResult, "RETIRE-HELD-TOO-RECENT", "UR-002")) != 1 ||
		len(retireFindingsFor(planResult, "RETIRE-WARN-CODE-REFERENCE", "UR-001")) != 1 {
		t.Fatalf("dry-run findings = %v\n%s", retireCodes(planResult), planOutput)
	}

	commitResult, commitExit, commitOutput := runRetireCLI(t, repositoryRoot, "json", "retire", "--commit")
	if commitResult.Outcome != resultmodel.OutcomeSuccess || commitExit != 0 {
		t.Fatalf("commit: outcome %s exit %d, want success and 0\n%s", commitResult.Outcome, commitExit, commitOutput)
	}
	if len(retireFindingsFor(commitResult, "RETIRE-COMMITTED", "")) != 1 ||
		len(retireFindingsFor(commitResult, "RETIRE-HELD-TOO-RECENT", "UR-002")) != 1 ||
		len(retireFindingsFor(commitResult, "RETIRE-WARN-CODE-REFERENCE", "UR-001")) != 1 {
		t.Fatalf("commit findings = %v\n%s", retireCodes(commitResult), commitOutput)
	}
	if !pathAbsent(t, repositoryRoot, "do-work/archive/UR-001") || pathAbsent(t, repositoryRoot, "do-work/archive/UR-002/input.md") {
		t.Fatalf("expected UR-001 retired and UR-002 kept")
	}
}
