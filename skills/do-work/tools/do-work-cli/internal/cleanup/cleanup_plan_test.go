package cleanup

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestBuildPlanCoversStrandedArchiveURClosureAndConsumedRuns(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-101-done.md", cleanupRequest("REQ-101", "done", "UR-081"))
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-081/input.md", "---\nid: UR-081\n---\nInput\n")
	writeCleanupFile(t, repositoryRoot, "do-work/runs/spent/manifest.md", "Status: consumed\n")
	writeCleanupFile(t, repositoryRoot, "do-work/runs/live/manifest.md", "Status: synthesized\n")
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if !planHasOperation(plan, OperationMove, "do-work/queue/REQ-101-done.md", "do-work/archive/UR-081/REQ-101-done.md") {
		t.Fatalf("stranded request move missing: %#v", plan.Groups)
	}
	if !planHasOperation(plan, OperationMove, "do-work/user-requests/UR-081/input.md", "do-work/archive/UR-081/input.md") {
		t.Fatalf("UR closure missing: %#v", plan.Groups)
	}
	if !planHasOperation(plan, OperationDelete, "do-work/runs/spent/manifest.md", "") {
		t.Fatalf("consumed run sweep missing: %#v", plan.Groups)
	}
	if planHasOperation(plan, OperationDelete, "do-work/runs/live/manifest.md", "") {
		t.Fatal("non-consumed run was planned for deletion")
	}
}

func TestBuildPlanConsolidatesLooseArchiveWithoutURIntoLegacy(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-102-old.md", cleanupRequest("REQ-102", "completed", ""))
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if !planHasOperation(plan, OperationMove, "do-work/archive/REQ-102-old.md", "do-work/archive/legacy/REQ-102-old.md") {
		t.Fatalf("legacy move missing: %#v", plan.Groups)
	}
}

func TestWorkingArchiveRemovesOnlyThisCheckoutCheckpointEntry(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	if dotIndex := strings.IndexByte(hostname, '.'); dotIndex >= 0 {
		hostname = hostname[:dotIndex]
	}
	writeCleanupFile(t, repositoryRoot, "do-work/working/REQ-109-done.md", cleanupRequest("REQ-109", "completed", ""))
	checkpoint := "# Session Checkpoint\n\n## Session Notes\n\n" +
		"- The real `## In Progress (interrupted)` section follows.\n\n" +
		"## In Progress (interrupted)\n\n" +
		"- REQ-109: own — writer: " + hostname + ":" + repositoryRoot + "\n" +
		"  Last known state: implementing\n" +
		"  Key files being modified: cleanup_plan.go\n" +
		"- REQ-109: foreign — writer: other:/checkout\n" +
		"  Last known state: foreign work\n" +
		"  Key files being modified: foreign.go\n"
	writeCleanupFile(t, repositoryRoot, "do-work/CHECKPOINT.md", checkpoint)
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	var checkpointContents string
	for _, group := range plan.Groups {
		for _, operation := range group.Operations {
			if operation.Kind == OperationReplace && operation.SourcePath == "do-work/CHECKPOINT.md" {
				checkpointContents = string(operation.Contents)
			}
		}
	}
	if strings.Contains(checkpointContents, "own —") || strings.Contains(checkpointContents, "implementing") || strings.Contains(checkpointContents, "cleanup_plan.go") {
		t.Fatalf("checkpoint retained own entry bytes = %q", checkpointContents)
	}
	if !strings.Contains(checkpointContents, "The real `## In Progress (interrupted)` section follows.") ||
		!strings.Contains(checkpointContents, "foreign —") ||
		!strings.Contains(checkpointContents, "Last known state: foreign work") ||
		!strings.Contains(checkpointContents, "Key files being modified: foreign.go") {
		t.Fatalf("checkpoint replacement = %q", checkpointContents)
	}
}

func TestURClosureUsesVacuousMembershipExcludesHoldAndReportsMissingCaptureIDs(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-201/input.md", "---\nid: UR-201\nrequests: [REQ-999]\n---\nInput\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/hold/REQ-202-held.md", cleanupRequest("REQ-202", "pending", "UR-201"))
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if !planHasOperation(plan, OperationMove, "do-work/user-requests/UR-201/input.md", "do-work/archive/UR-201/input.md") {
		t.Fatalf("zero-active-member UR did not close: %#v", plan.Groups)
	}
	foundMissing := false
	for _, finding := range plan.Findings {
		if finding.Code == "CLEANUP-CAPTURE-ID-MISSING" {
			foundMissing = true
		}
	}
	if !foundMissing {
		t.Fatalf("missing capture-array ID was not reported: %#v", plan.Findings)
	}
}

func TestLegacyContextIsConsolidatedAndMisplacedItemsAreIndependent(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/CONTEXT-001-old.md", "legacy context\n")
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-001/input.md", "---\nid: UR-001\n---\nMain\n")
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-001-open.md", cleanupRequest("REQ-001", "pending", "UR-001"))
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/user-requests/UR-002/input.md", "---\nid: UR-002\n---\nForeign\n")
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/queue/REQ-005-x.md", cleanupRequest("REQ-005", "pending", ""))
	commitCleanupFixture(t, repositoryRoot)
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if len(plan.Groups) != 0 {
		t.Fatalf("foreign do-work folder or legacy context planned moves: groups=%#v", plan.Groups)
	}
	var foreignFindings []resultmodel.CommandFinding
	for _, finding := range plan.Findings {
		if finding.Code == "CLEANUP-FOREIGN-DO-WORK-DIR" {
			foreignFindings = append(foreignFindings, finding)
		}
	}
	if len(foreignFindings) != 1 || len(foreignFindings[0].AffectedPaths) != 1 || foreignFindings[0].AffectedPaths[0] != "tools/example/do-work" {
		t.Fatalf("expected one foreign do-work finding for tools/example/do-work, got %#v", plan.Findings)
	}
	result := ApplyPlan(context.Background(), plan, ApplyOptions{})
	if result.Outcome != resultmodel.OutcomeFindings {
		t.Fatalf("foreign do-work result = %#v, want outcome %q", result, resultmodel.OutcomeFindings)
	}
	if len(result.Changes) != 0 {
		t.Fatalf("foreign do-work apply recorded changes: %#v", result.Changes)
	}
	for _, untouched := range []string{
		"do-work/archive/CONTEXT-001-old.md",
		"tools/example/do-work/user-requests/UR-002/input.md",
		"tools/example/do-work/queue/REQ-005-x.md",
	} {
		if _, err := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(untouched))); err != nil {
			t.Fatalf("expected %s to stay in place: %v", untouched, err)
		}
	}
	for _, absent := range []string{
		"do-work/archive/legacy/CONTEXT-001-old.md",
		"do-work/user-requests/UR-002/input.md",
		"do-work/queue/REQ-005-x.md",
	} {
		if _, err := os.Stat(filepath.Join(repositoryRoot, filepath.FromSlash(absent))); !os.IsNotExist(err) {
			t.Fatalf("expected %s not to be created: %v", absent, err)
		}
	}
}

func TestMisplacedArchivedURMovesNonconflictingSiblingAndRefusesOnlyConflict(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/archive/user-requests/UR-301/input.md", "---\nid: UR-301\n---\nOriginal input\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/user-requests/UR-301/notes.md", "misplaced notes\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/user-requests/UR-301/REQ-301-done.md", cleanupRequest("REQ-301", "completed", "UR-301"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-301/notes.md", "canonical notes\n")
	commitCleanupFixture(t, repositoryRoot)

	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	var groupCodes []string
	for _, group := range plan.Groups {
		if strings.HasPrefix(group.Code, "FIX-ARCHIVE-UR-301-") {
			groupCodes = append(groupCodes, group.Code)
			if len(group.Operations) != 1 {
				t.Fatalf("group %q has %d operations, want one per conflict domain", group.Code, len(group.Operations))
			}
		}
	}
	if len(groupCodes) != 3 || groupCodes[0] != "FIX-ARCHIVE-UR-301-REQ-301-done.md" || groupCodes[1] != "FIX-ARCHIVE-UR-301-input.md" || groupCodes[2] != "FIX-ARCHIVE-UR-301-notes.md" {
		t.Fatalf("misplaced archived UR group codes = %#v", groupCodes)
	}

	result := ApplyPlan(context.Background(), plan, ApplyOptions{})
	if result.Outcome != resultmodel.OutcomeFindings {
		t.Fatalf("partial-merge outcome = %q, want %q", result.Outcome, resultmodel.OutcomeFindings)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "archive", "UR-301", "REQ-301-done.md")); err != nil {
		t.Fatalf("nonconflicting sibling did not move: %v", err)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "archive", "user-requests", "UR-301", "REQ-301-done.md")); !os.IsNotExist(err) {
		t.Fatalf("nonconflicting sibling source still exists: %v", err)
	}
	if contents, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "archive", "UR-301", "notes.md")); err != nil || string(contents) != "canonical notes\n" {
		t.Fatalf("canonical notes changed: contents=%q err=%v", contents, err)
	}
	if contents, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "archive", "user-requests", "UR-301", "notes.md")); err != nil || string(contents) != "misplaced notes\n" {
		t.Fatalf("conflicting notes source changed: contents=%q err=%v", contents, err)
	}

	var conflictEvidence []string
	for _, finding := range result.Findings {
		if finding.Code == "CLEANUP-GROUP-REFUSED" && len(finding.AffectedPaths) == 1 && finding.AffectedPaths[0] == "do-work/archive/UR-301/notes.md" {
			conflictEvidence = finding.Evidence
		}
	}
	if len(conflictEvidence) != 1 || !strings.Contains(conflictEvidence[0], "destination already exists; cleanup never overwrites") {
		t.Fatalf("conflict evidence = %#v, findings=%#v", conflictEvidence, result.Findings)
	}
}

func planHasOperation(plan CleanupPlan, kind OperationKind, source, destination string) bool {
	for _, group := range plan.Groups {
		for _, operation := range group.Operations {
			if operation.Kind == kind && operation.SourcePath == source && operation.DestinationPath == destination {
				return true
			}
		}
	}
	return false
}

func cleanupRequest(id, status, userRequest string) string {
	userLine := ""
	if userRequest != "" {
		userLine = "user_request: " + userRequest + "\n"
	}
	return "---\nid: " + id + "\nstatus: " + status + "\n" + userLine + "---\nBody\n"
}

func cleanupRepository(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	repositoryRoot := t.TempDir()
	runCleanupGit(t, repositoryRoot, "init", "-q")
	runCleanupGit(t, repositoryRoot, "config", "user.name", "Cleanup Test")
	runCleanupGit(t, repositoryRoot, "config", "user.email", "cleanup@example.invalid")
	return repositoryRoot
}

func writeCleanupFile(t *testing.T, repositoryRoot, relativePath, contents string) {
	t.Helper()
	absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolutePath, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertCleanupBytes(t *testing.T, root, path, want string) {
	t.Helper()
	got, err := os.ReadFile(filepath.Join(root, path))
	if err != nil || string(got) != want {
		t.Fatalf("%s: bytes=%q error=%v; want %q", path, got, err, want)
	}
}

func commitCleanupFixture(t *testing.T, repositoryRoot string) {
	t.Helper()
	runCleanupGit(t, repositoryRoot, "add", "-A")
	runCleanupGit(t, repositoryRoot, "commit", "-q", "-m", "fixture")
}

func runCleanupGit(t *testing.T, repositoryRoot string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repositoryRoot}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

// checkpointWriterLabel is the exact writer token cleanup composes for this checkout, so a test
// line carrying it is indistinguishable from a real claim to any check that only asks whether
// the token appears somewhere on the line.
func checkpointWriterLabel(t *testing.T, repositoryRoot string) string {
	t.Helper()
	hostname, err := os.Hostname()
	if err != nil {
		t.Fatal(err)
	}
	if dotIndex := strings.IndexByte(hostname, '.'); dotIndex >= 0 {
		hostname = hostname[:dotIndex]
	}
	return "writer: " + hostname + ":" + repositoryRoot
}

// TestCheckpointRemovalIgnoresRequestAndWriterTokensForgedInProse is REQ-544's cleanup half.
// Departure cleanup deletes a claim line from do-work/CHECKPOINT.md, which is a destructive edit
// to a shared file, and it once selected that line by asking only whether "- REQ-NNN:" and the
// writer token both appeared somewhere on it. A session note that quotes a claim satisfies both
// and is deleted with it. The removal now runs through requeststate.RemoveOwnedCheckpointClaim,
// which anchors the request id at the entry start and the writer at the line end, so this test
// is a caller-level lock-in on that delegation rather than a fix: it fails the moment cleanup
// goes back to selecting lines by containment.
func TestCheckpointRemovalIgnoresRequestAndWriterTokensForgedInProse(t *testing.T) {
	writerLabel := func(t *testing.T, repositoryRoot string) string { return checkpointWriterLabel(t, repositoryRoot) }

	t.Run("forged prose survives while the real claim and its continuation go", func(t *testing.T) {
		repositoryRoot := cleanupRepository(t)
		writer := writerLabel(t, repositoryRoot)
		forgedLine := "- Note that - REQ-109: own — " + writer
		writeCleanupFile(t, repositoryRoot, "do-work/working/REQ-109-done.md", cleanupRequest("REQ-109", "completed", ""))
		checkpoint := "# Session Checkpoint\n\n## In Progress (interrupted)\n\n" +
			"- REQ-109: own — " + writer + "\n" +
			"  Last known state: implementing\n" +
			forgedLine + "\n" +
			"- REQ-109: foreign — writer: other:/checkout\n"
		writeCleanupFile(t, repositoryRoot, "do-work/CHECKPOINT.md", checkpoint)
		snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
		if err != nil {
			t.Fatal(err)
		}
		contents := plannedCheckpointReplacement(t, BuildPlan(snapshot))
		// The forged line ends with the real claim's exact bytes, so every assertion here
		// compares whole lines: a substring test cannot tell the two apart.
		if !checkpointHasLine(contents, forgedLine) {
			t.Fatalf("forged prose line was deleted: %q", contents)
		}
		if checkpointHasLine(contents, "- REQ-109: own — "+writer) || strings.Contains(contents, "Last known state: implementing") {
			t.Fatalf("real own claim or its continuation survived: %q", contents)
		}
		if !checkpointHasLine(contents, "- REQ-109: foreign — writer: other:/checkout") {
			t.Fatalf("foreign claim was deleted: %q", contents)
		}
	})

	// The legacy compatibility path scans the whole file when the canonical heading is absent,
	// which is exactly where an unanchored match would have the most prose to hit.
	t.Run("headingless legacy checkpoint anchors the same way", func(t *testing.T) {
		repositoryRoot := cleanupRepository(t)
		writer := writerLabel(t, repositoryRoot)
		forgedLine := "- Recovered claim - REQ-110: own — " + writer
		writeCleanupFile(t, repositoryRoot, "do-work/working/REQ-110-done.md", cleanupRequest("REQ-110", "completed", ""))
		checkpoint := "# Session Checkpoint\n\n" + forgedLine + "\n- REQ-110: own — " + writer + "\n"
		writeCleanupFile(t, repositoryRoot, "do-work/CHECKPOINT.md", checkpoint)
		snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
		if err != nil {
			t.Fatal(err)
		}
		contents := plannedCheckpointReplacement(t, BuildPlan(snapshot))
		if !checkpointHasLine(contents, forgedLine) {
			t.Fatalf("forged prose line was deleted from a headingless checkpoint: %q", contents)
		}
		if checkpointHasLine(contents, "- REQ-110: own — "+writer) {
			t.Fatalf("real own claim survived in a headingless checkpoint: %q", contents)
		}
	})

	// A checkpoint whose only matching-looking line is forged has nothing to remove, so cleanup
	// must plan no replacement at all rather than rewriting the file to itself.
	t.Run("a checkpoint holding only forged prose is not rewritten", func(t *testing.T) {
		repositoryRoot := cleanupRepository(t)
		writer := writerLabel(t, repositoryRoot)
		writeCleanupFile(t, repositoryRoot, "do-work/working/REQ-111-done.md", cleanupRequest("REQ-111", "completed", ""))
		checkpoint := "# Session Checkpoint\n\n## In Progress (interrupted)\n\n" +
			"- Superseded: - REQ-111: own — " + writer + "\n"
		writeCleanupFile(t, repositoryRoot, "do-work/CHECKPOINT.md", checkpoint)
		commitCleanupFixture(t, repositoryRoot)
		snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
		if err != nil {
			t.Fatal(err)
		}
		plan := BuildPlan(snapshot)
		for _, group := range plan.Groups {
			for _, operation := range group.Operations {
				if operation.Kind == OperationReplace && operation.SourcePath == "do-work/CHECKPOINT.md" {
					t.Fatalf("forged prose planned a checkpoint replacement: %q", operation.Contents)
				}
			}
		}
		if result := ApplyPlan(context.Background(), plan, ApplyOptions{}); result.Outcome != resultmodel.OutcomeSuccess {
			t.Fatalf("apply outcome = %#v", result)
		}
		applied, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "CHECKPOINT.md"))
		if err != nil {
			t.Fatal(err)
		}
		if string(applied) != checkpoint {
			t.Fatalf("checkpoint changed on disk:\nwant %q\ngot  %q", checkpoint, applied)
		}
		if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "archive", "REQ-111-done.md")); err != nil {
			t.Fatalf("completed request did not archive alongside the untouched checkpoint: %v", err)
		}
	})
}

// checkpointHasLine compares whole lines because the forged fixtures below end with the exact
// bytes of the claim they imitate; a substring test would report the claim as surviving.
func checkpointHasLine(contents, wantLine string) bool {
	for _, line := range strings.Split(contents, "\n") {
		if line == wantLine {
			return true
		}
	}
	return false
}

func plannedCheckpointReplacement(t *testing.T, plan CleanupPlan) string {
	t.Helper()
	for _, group := range plan.Groups {
		for _, operation := range group.Operations {
			if operation.Kind == OperationReplace && operation.SourcePath == "do-work/CHECKPOINT.md" {
				return string(operation.Contents)
			}
		}
	}
	t.Fatalf("no checkpoint replacement was planned: %#v", plan.Groups)
	return ""
}

func TestBuildPlanConsolidatesExplicitLegacyMember(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	source := "do-work/archive/legacy/REQ-834-member.md"
	writeCleanupFile(t, repositoryRoot, source, cleanupRequest("REQ-834", "completed", "UR-228"))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-228/input.md", "---\nid: UR-228\n---\nOriginal request\n")
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if !planHasOperation(plan, OperationMove, source, "do-work/archive/UR-228/REQ-834-member.md") {
		t.Fatalf("explicitly parented legacy member was left misplaced: %#v", plan.Groups)
	}
}

func TestMisplacedMemberUsesExistingParentAliasFolder(t *testing.T) {
	root := cleanupRepository(t)
	source := "do-work/archive/legacy/REQ-834-member.md"
	writeCleanupFile(t, root, source, cleanupRequest("REQ-834", "completed", "UR-228"))
	writeCleanupFile(t, root, "do-work/archive/UR-0228/input.md", "---\nid: UR-0228\n---\nInput\n")
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	if !planHasOperation(plan, OperationMove, source, "do-work/archive/UR-0228/REQ-834-member.md") {
		t.Fatalf("member did not use existing parent: %#v", plan)
	}
}

// A numeric alias on a misplaced parent must not split its members between
// the directory move's observed spelling and the member planner's canonical ID.
func TestMisplacedParentAliasKeepsAllMembersTogether(t *testing.T) {
	root := cleanupRepository(t)
	input := "do-work/archive/user-requests/UR-0228/input.md"
	inside := "do-work/archive/user-requests/UR-0228/REQ-834-member.md"
	outside := "do-work/archive/legacy/REQ-835-member.md"
	files := map[string]string{
		input:   "---\nid: UR-0228\n---\nOriginal input\n",
		inside:  cleanupRequest("REQ-834", "completed", "UR-0228"),
		outside: cleanupRequest("REQ-835", "completed", "UR-228"),
	}
	for path, contents := range files {
		writeCleanupFile(t, root, path, contents)
	}
	commitCleanupFixture(t, root)
	snapshot, err := repositorymodel.DiscoverRepository(root)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	for source := range files {
		destination := "do-work/archive/UR-0228/" + filepath.Base(source)
		if !planHasOperation(plan, OperationMove, source, destination) {
			t.Fatalf("split parent group: %s did not target %s; %#v", source, destination, plan.Groups)
		}
	}
	preview := ApplyPlan(context.Background(), plan, ApplyOptions{DryRun: true})
	if len(preview.Findings) != 0 {
		t.Fatalf("preview findings: %#v", preview.Findings)
	}
	for source, original := range files {
		contents, err := os.ReadFile(filepath.Join(root, source))
		if err != nil || string(contents) != original {
			t.Fatalf("preview changed %s: %v", source, err)
		}
	}
	result := ApplyPlan(context.Background(), plan, ApplyOptions{Commit: true, CommitMessage: "keep parent group together"})
	if len(result.Findings) != 0 {
		t.Fatalf("apply findings: %#v", result.Findings)
	}
	for source, original := range files {
		destination := filepath.Join(root, "do-work/archive/UR-0228", filepath.Base(source))
		contents, err := os.ReadFile(destination)
		if err != nil || string(contents) != original {
			t.Fatalf("member absent or changed: %s: %v", destination, err)
		}
	}
}
