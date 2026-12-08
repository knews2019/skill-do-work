package corehelpers

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestHandoffSurveyNamesIntegrationAndDirtyCheckout(t *testing.T) {
	repository := newGitFixture(t)
	branchOutput, branchError := gitOutput(repository, "branch", "--show-current")
	if branchError != nil {
		t.Fatal(branchError)
	}
	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", string(bytes.TrimSpace(branchOutput))})
	if result.Outcome != "success" {
		t.Fatalf("result=%+v", result)
	}
	seen := map[string]bool{}
	for _, finding := range result.Findings {
		seen[finding.Code] = true
		if finding.Code == "HANDOFF-RECENT-COMMIT" {
			if len(finding.AffectedIDs) != 1 || len(finding.Evidence) != 1 || strings.Contains(finding.Evidence[0], "\n") {
				t.Fatalf("commit finding is not one structured record: %#v", finding)
			}
		}
		if finding.Code == "HANDOFF-WORKTREE" {
			if len(finding.AffectedPaths) != 1 || len(finding.Evidence) != 3 {
				t.Fatalf("worktree finding is not one structured record: %#v", finding)
			}
			for _, evidence := range finding.Evidence {
				if strings.Contains(evidence, "\n") {
					t.Fatalf("opaque multiline evidence survived: %#v", finding)
				}
			}
		}
	}
	if !seen["HANDOFF-INTEGRATION-BRANCH"] || !seen["HANDOFF-RECENT-COMMIT"] || !seen["HANDOFF-WORKTREE"] || !seen["HANDOFF-WORKTREE-CLEAN"] {
		t.Fatalf("codes=%v", seen)
	}
}

// Pins C3 of REQ-772: the survey parsed `git status` itself, so a skip-worktree edit, which
// status hides, read as a clean checkout. It now asks the dirt reader cleanup uses.
func TestHandoffSurveyReportsHiddenEditInLinkedWorktree(t *testing.T) {
	repository := newGitFixture(t)
	branchOutput := runGitOutput(t, repository, "branch", "--show-current")
	worktreePath := filepath.Join(t.TempDir(), "worktree-agent-REQ-7-hidden-edit")
	runGitOutput(t, repository, "worktree", "add", "-q", "-b", "worktree-agent-REQ-7-hidden-edit", worktreePath)
	runGitOutput(t, worktreePath, "update-index", "--skip-worktree", "first.txt")
	if err := os.WriteFile(filepath.Join(worktreePath, "first.txt"), []byte("hidden edit"), 0o600); err != nil {
		t.Fatal(err)
	}

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", strings.TrimSpace(branchOutput)})
	if result.Outcome != "success" {
		t.Fatalf("result=%+v", result)
	}
	dirtyFindings := []resultmodel.CommandFinding{}
	for _, finding := range result.Findings {
		if finding.Code == "HANDOFF-WORKTREE-DIRTY" {
			dirtyFindings = append(dirtyFindings, finding)
		}
	}
	if len(dirtyFindings) != 1 || !reflect.DeepEqual(dirtyFindings[0].AffectedPaths, []string{"first.txt"}) {
		t.Fatalf("want one hidden-edit finding for first.txt, got %#v", dirtyFindings)
	}
	// Review F3: status and diff print nothing for a flagged path, so the finding names the
	// flag and verifies with the command that shows it.
	verificationArgv := dirtyFindings[0].VerificationArgv
	if !slices.Contains(dirtyFindings[0].Evidence, "flag=S") || len(verificationArgv) < 4 ||
		!reflect.DeepEqual(verificationArgv[len(verificationArgv)-4:], []string{"ls-files", "-v", "--", "first.txt"}) {
		t.Fatalf("hidden-edit finding does not explain its flag: %#v", dirtyFindings[0])
	}
}

func canonicalWorktreePath(t *testing.T, path string) string {
	t.Helper()
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return path
	}
	return resolved
}

func commitFixtureFile(t *testing.T, repository, relativePath, contents, message string) string {
	t.Helper()
	fullPath := filepath.Join(repository, relativePath)
	if err := os.WriteFile(fullPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	runGitOutput(t, repository, "add", relativePath)
	runGitOutput(t, repository, "commit", "-qm", message)
	return strings.TrimSpace(runGitOutput(t, repository, "rev-parse", "HEAD"))
}

func TestHandoffSurveyUsesExplicitIntegrationBranchFromLinkedCheckout(t *testing.T) {
	repository := newGitFixture(t)
	const integrationBranch = "release/train"
	runGitOutput(t, repository, "branch", "-m", integrationBranch)
	integrationHead := strings.TrimSpace(runGitOutput(t, repository, "rev-parse", "HEAD"))
	linkedPath := filepath.Join(t.TempDir(), "feature\ncheckout")
	runGitOutput(t, repository, "worktree", "add", "-qb", "t3/feature", linkedPath)
	linkedPath = canonicalWorktreePath(t, linkedPath)
	linkedHead := commitFixtureFile(t, linkedPath, "feature.txt", "linked work", "linked commit")

	result := handleHandoffSurvey(testContext(linkedPath), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q findings=%#v", result.Outcome, result.Findings)
	}
	var recentCommits, linkedCommits []string
	var linkedClean bool
	for _, finding := range result.Findings {
		switch finding.Code {
		case "HANDOFF-RECENT-COMMIT":
			recentCommits = append(recentCommits, finding.AffectedIDs...)
		case "HANDOFF-WORKTREE-COMMIT":
			if slices.Contains(finding.AffectedPaths, linkedPath) {
				linkedCommits = append(linkedCommits, finding.AffectedIDs...)
			}
		case "HANDOFF-WORKTREE-CLEAN":
			linkedClean = linkedClean || slices.Contains(finding.AffectedPaths, ".")
		}
	}
	if len(recentCommits) == 0 || recentCommits[0] != integrationHead || slices.Contains(recentCommits, linkedHead) {
		t.Errorf("recent commits=%v, want history of %s at %s", recentCommits, integrationBranch, integrationHead)
	}
	if !slices.Equal(linkedCommits, []string{linkedHead}) || !linkedClean {
		t.Errorf("linked checkout %q: commits=%v, clean=%t", linkedPath, linkedCommits, linkedClean)
	}
}

func TestHandoffSurveyReportsNonAgentLinkedWorktreeCommitsBeforeMain(t *testing.T) {
	repository := newGitFixture(t)
	integrationBranch := strings.TrimSpace(runGitOutput(t, repository, "branch", "--show-current"))

	// Keep an orphaned worktree-agent-* branch without a worktree folder to confirm that check survives.
	runGitOutput(t, repository, "checkout", "-qb", "worktree-agent-REQ-9-orphan")
	commitFixtureFile(t, repository, "orphan.txt", "orphan work\n", "orphan branch commit")
	runGitOutput(t, repository, "checkout", "-q", integrationBranch)

	// Make the main worktree dirty so we prove linked worktrees print before main-tree dirt too.
	if err := os.WriteFile(filepath.Join(repository, "main-dirty.txt"), []byte("uncommitted main edit\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	linkedPath := filepath.Join(t.TempDir(), "t3-feature-survey")
	runGitOutput(t, repository, "worktree", "add", "-q", "-b", "t3/feature-survey", linkedPath)
	linkedPath = canonicalWorktreePath(t, linkedPath)
	firstSHA := commitFixtureFile(t, linkedPath, "feature-one.txt", "one\n", "first feature commit")
	secondSHA := commitFixtureFile(t, linkedPath, "feature-two.txt", "two\n", "second feature commit")

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q findings=%#v", result.Outcome, result.Findings)
	}

	firstRecentIndex := -1
	mainDirtyIndex := -1
	linkedWorktreeIndex := -1
	linkedAheadIndex := -1
	linkedCommitIndices := map[string]int{}
	linkedCleanIndex := -1
	seenOrphanUnmerged := false

	for index, finding := range result.Findings {
		for _, evidence := range finding.Evidence {
			if strings.Contains(evidence, "\n") {
				t.Fatalf("multiline evidence in %s: %#v", finding.Code, finding)
			}
		}
		switch finding.Code {
		case "HANDOFF-RECENT-COMMIT":
			if firstRecentIndex == -1 {
				firstRecentIndex = index
			}
		case "HANDOFF-WORKTREE-DIRTY":
			if slices.Contains(finding.AffectedPaths, "main-dirty.txt") {
				mainDirtyIndex = index
			}
		case "HANDOFF-UNMERGED-BUILDER":
			if slices.Contains(finding.AffectedIDs, "worktree-agent-REQ-9-orphan") {
				seenOrphanUnmerged = true
			}
		case "HANDOFF-WORKTREE":
			if len(finding.AffectedPaths) != 1 || len(finding.Evidence) != 3 {
				t.Fatalf("worktree finding lost 3-element evidence contract: %#v", finding)
			}
			if finding.AffectedPaths[0] == linkedPath {
				linkedWorktreeIndex = index
			}
		case "HANDOFF-WORKTREE-AHEAD":
			if slices.Contains(finding.AffectedPaths, linkedPath) {
				linkedAheadIndex = index
				if !slices.Contains(finding.Evidence, "ahead=2") || !slices.Contains(finding.Evidence, "integration_branch="+integrationBranch) {
					t.Fatalf("unexpected ahead finding evidence: %#v", finding)
				}
			}
		case "HANDOFF-WORKTREE-COMMIT":
			if slices.Contains(finding.AffectedPaths, linkedPath) && len(finding.AffectedIDs) == 1 {
				linkedCommitIndices[finding.AffectedIDs[0]] = index
				if finding.AffectedIDs[0] == firstSHA && !slices.Contains(finding.Evidence, "subject=first feature commit") {
					t.Fatalf("missing first commit subject: %#v", finding)
				}
				if finding.AffectedIDs[0] == secondSHA && !slices.Contains(finding.Evidence, "subject=second feature commit") {
					t.Fatalf("missing second commit subject: %#v", finding)
				}
			}
		case "HANDOFF-WORKTREE-CLEAN":
			if linkedWorktreeIndex != -1 && firstRecentIndex == -1 && linkedCleanIndex == -1 {
				linkedCleanIndex = index
			}
		}
	}

	if !seenOrphanUnmerged {
		t.Fatalf("orphaned worktree-agent-* branch check missing from findings: %#v", result.Findings)
	}
	if linkedWorktreeIndex == -1 || linkedAheadIndex == -1 || len(linkedCommitIndices) != 2 || linkedCleanIndex == -1 {
		t.Fatalf("missing linked worktree findings: worktree=%d ahead=%d commits=%v clean=%d", linkedWorktreeIndex, linkedAheadIndex, linkedCommitIndices, linkedCleanIndex)
	}
	if _, ok := linkedCommitIndices[firstSHA]; !ok {
		t.Fatalf("missing first commit SHA %s in %v", firstSHA, linkedCommitIndices)
	}
	if _, ok := linkedCommitIndices[secondSHA]; !ok {
		t.Fatalf("missing second commit SHA %s in %v", secondSHA, linkedCommitIndices)
	}
	if firstRecentIndex == -1 || mainDirtyIndex == -1 {
		t.Fatalf("missing main findings: recent=%d mainDirty=%d", firstRecentIndex, mainDirtyIndex)
	}
	for label, idx := range map[string]int{
		"linked worktree": linkedWorktreeIndex,
		"linked ahead":    linkedAheadIndex,
		"linked commit 1": linkedCommitIndices[firstSHA],
		"linked commit 2": linkedCommitIndices[secondSHA],
		"linked clean":    linkedCleanIndex,
	} {
		if idx >= firstRecentIndex || idx >= mainDirtyIndex {
			t.Fatalf("%s finding at index %d must appear before HANDOFF-RECENT-COMMIT (%d) and main HANDOFF-WORKTREE-DIRTY (%d)", label, idx, firstRecentIndex, mainDirtyIndex)
		}
	}
}

func TestHandoffSurveyReportsDetachedWorktreeUnmergedCommits(t *testing.T) {
	repository := newGitFixture(t)
	integrationBranch := strings.TrimSpace(runGitOutput(t, repository, "branch", "--show-current"))

	detachedPath := filepath.Join(t.TempDir(), "detached-worktree")
	runGitOutput(t, repository, "worktree", "add", "-q", "--detach", detachedPath, "HEAD")
	detachedPath = canonicalWorktreePath(t, detachedPath)
	detachedSHA := commitFixtureFile(t, detachedPath, "detached.txt", "detached edit\n", "detached wip commit")

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q findings=%#v", result.Outcome, result.Findings)
	}

	firstRecentIndex := -1
	seenWorktree := false
	seenAhead := false
	seenCommit := false
	for index, finding := range result.Findings {
		switch finding.Code {
		case "HANDOFF-RECENT-COMMIT":
			if firstRecentIndex == -1 {
				firstRecentIndex = index
			}
		case "HANDOFF-WORKTREE":
			if slices.Contains(finding.AffectedPaths, detachedPath) {
				seenWorktree = true
				if !slices.Contains(finding.Evidence, "head="+detachedSHA) || !slices.Contains(finding.Evidence, "branch=") {
					t.Fatalf("unexpected detached worktree evidence: %#v", finding)
				}
				if firstRecentIndex != -1 {
					t.Fatalf("detached worktree appeared after HANDOFF-RECENT-COMMIT")
				}
			}
		case "HANDOFF-WORKTREE-AHEAD":
			if slices.Contains(finding.AffectedPaths, detachedPath) {
				seenAhead = true
				if !slices.Contains(finding.Evidence, "ahead=1") || !slices.Contains(finding.AffectedIDs, detachedSHA) {
					t.Fatalf("unexpected detached ahead finding: %#v", finding)
				}
			}
		case "HANDOFF-WORKTREE-COMMIT":
			if slices.Contains(finding.AffectedPaths, detachedPath) && slices.Contains(finding.AffectedIDs, detachedSHA) {
				seenCommit = true
				if !slices.Contains(finding.Evidence, "subject=detached wip commit") {
					t.Fatalf("unexpected detached commit evidence: %#v", finding)
				}
			}
		}
	}
	if !seenWorktree || !seenAhead || !seenCommit {
		t.Fatalf("detached worktree missing findings: worktree=%v ahead=%v commit=%v findings=%#v", seenWorktree, seenAhead, seenCommit, result.Findings)
	}
}

func TestHandoffSurveyWarnsOnWorktreeStatusFailureAndContinues(t *testing.T) {
	repository := newGitFixture(t)
	integrationBranch := strings.TrimSpace(runGitOutput(t, repository, "branch", "--show-current"))

	brokenPath := filepath.Join(t.TempDir(), "t3-broken-status")
	runGitOutput(t, repository, "worktree", "add", "-q", "-b", "t3/broken-status", brokenPath)
	brokenPath = canonicalWorktreePath(t, brokenPath)
	brokenSHA := commitFixtureFile(t, brokenPath, "broken.txt", "broken commit\n", "broken worktree commit")

	healthyPath := filepath.Join(t.TempDir(), "t3-healthy-status")
	runGitOutput(t, repository, "worktree", "add", "-q", "-b", "t3/healthy-status", healthyPath)
	healthyPath = canonicalWorktreePath(t, healthyPath)
	healthySHA := commitFixtureFile(t, healthyPath, "healthy.txt", "healthy commit\n", "healthy worktree commit")
	if err := os.WriteFile(filepath.Join(healthyPath, "healthy-dirty.txt"), []byte("still dirty\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Corrupt only the first linked worktree's index so `git worktree list` succeeds while status fails.
	brokenGitDir := strings.TrimSpace(runGitOutput(t, brokenPath, "rev-parse", "--absolute-git-dir"))
	if err := os.WriteFile(filepath.Join(brokenGitDir, "index"), []byte("corrupt-index-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("survey aborted on single worktree status failure: outcome=%q findings=%#v", result.Outcome, result.Findings)
	}

	seenStatusWarning := false
	seenBrokenCommit := false
	seenHealthyCommit := false
	seenHealthyDirty := false
	seenMainClean := false
	for _, finding := range result.Findings {
		switch finding.Code {
		case "HANDOFF-WORKTREE-STATUS-ERROR":
			if slices.Contains(finding.AffectedPaths, brokenPath) {
				seenStatusWarning = true
				if finding.Severity != resultmodel.SeverityWarning {
					t.Fatalf("status failure finding must be warning, got %#v", finding)
				}
				for _, evidence := range finding.Evidence {
					if strings.Contains(evidence, "\n") {
						t.Fatalf("multiline evidence in status error finding: %#v", finding)
					}
				}
			}
		case "HANDOFF-WORKTREE-COMMIT":
			if slices.Contains(finding.AffectedPaths, brokenPath) && slices.Contains(finding.AffectedIDs, brokenSHA) {
				seenBrokenCommit = true
			}
			if slices.Contains(finding.AffectedPaths, healthyPath) && slices.Contains(finding.AffectedIDs, healthySHA) {
				seenHealthyCommit = true
			}
		case "HANDOFF-WORKTREE-DIRTY":
			if slices.Contains(finding.AffectedPaths, "healthy-dirty.txt") {
				seenHealthyDirty = true
			}
		case "HANDOFF-WORKTREE-CLEAN":
			if slices.Contains(finding.AffectedPaths, ".") {
				seenMainClean = true
			}
		}
	}
	if !seenStatusWarning || !seenBrokenCommit || !seenHealthyCommit || !seenHealthyDirty || !seenMainClean {
		t.Fatalf("incomplete survey after status failure: warning=%v brokenCommit=%v healthyCommit=%v healthyDirty=%v mainClean=%v findings=%#v",
			seenStatusWarning, seenBrokenCommit, seenHealthyCommit, seenHealthyDirty, seenMainClean, result.Findings)
	}
}

// Pins B1 of REQ-855: the main checkout got a header and status but no commit check, and the
// recent commits come from the integration branch, so a feature branch checked out in the main
// checkout had its unmerged commits reported nowhere.
func TestHandoffSurveyReportsMainCheckoutUnmergedCommits(t *testing.T) {
	repository := newGitFixture(t)
	integrationBranch := strings.TrimSpace(runGitOutput(t, repository, "branch", "--show-current"))
	runGitOutput(t, repository, "checkout", "-qb", "feature/x")
	firstSHA := commitFixtureFile(t, repository, "feature-one.txt", "one\n", "first main-checkout commit")
	secondSHA := commitFixtureFile(t, repository, "feature-two.txt", "two\n", "second main-checkout commit")
	mainPath := canonicalWorktreePath(t, repository)

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q findings=%#v", result.Outcome, result.Findings)
	}
	var aheadEvidence []string
	var mainCommits []string
	for _, finding := range result.Findings {
		if !slices.Contains(finding.AffectedPaths, mainPath) {
			continue
		}
		switch finding.Code {
		case "HANDOFF-WORKTREE-AHEAD":
			aheadEvidence = finding.Evidence
		case "HANDOFF-WORKTREE-COMMIT":
			mainCommits = append(mainCommits, finding.AffectedIDs...)
		}
	}
	if !slices.Contains(aheadEvidence, "ahead=2") {
		t.Errorf("main checkout ahead evidence=%v, want ahead=2", aheadEvidence)
	}
	if !slices.Equal(mainCommits, []string{secondSHA, firstSHA}) {
		t.Errorf("main checkout commits=%v, want [%s %s]", mainCommits, secondSHA, firstSHA)
	}
}

// Pins B2 of REQ-855: every commit in the range was listed, so 60 commits printed 34 KB and a
// longer branch pushed the main checkout's dirty files past an agent's tool-output limit.
func TestHandoffSurveyCapsEachCommitListAndKeepsTheFullCount(t *testing.T) {
	repository := newGitFixture(t)
	integrationBranch := strings.TrimSpace(runGitOutput(t, repository, "branch", "--show-current"))
	linkedPath := filepath.Join(t.TempDir(), "t3-long-branch")
	runGitOutput(t, repository, "worktree", "add", "-q", "-b", "t3/long-branch", linkedPath)
	linkedPath = canonicalWorktreePath(t, linkedPath)
	for commitNumber := 1; commitNumber <= 25; commitNumber++ {
		runGitOutput(t, linkedPath, "commit", "-q", "--allow-empty", "-m", "long branch commit "+strconv.Itoa(commitNumber))
	}
	newestSHA := strings.TrimSpace(runGitOutput(t, linkedPath, "rev-parse", "HEAD"))

	result := handleHandoffSurvey(testContext(repository), []string{"--integration-branch", integrationBranch})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q findings=%#v", result.Outcome, result.Findings)
	}
	var aheadEvidence []string
	var listedCommits []string
	for _, finding := range result.Findings {
		if !slices.Contains(finding.AffectedPaths, linkedPath) {
			continue
		}
		switch finding.Code {
		case "HANDOFF-WORKTREE-AHEAD":
			aheadEvidence = finding.Evidence
		case "HANDOFF-WORKTREE-COMMIT":
			listedCommits = append(listedCommits, finding.AffectedIDs...)
		}
	}
	if !slices.Contains(aheadEvidence, "ahead=25") || !slices.Contains(aheadEvidence, "listed=20") {
		t.Errorf("ahead evidence=%v, want ahead=25 and listed=20", aheadEvidence)
	}
	if len(listedCommits) != 20 || listedCommits[0] != newestSHA {
		t.Errorf("listed %d commits starting %v, want the newest 20 starting %s", len(listedCommits), listedCommits[:min(1, len(listedCommits))], newestSHA)
	}
}
