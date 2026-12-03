package corehelpers

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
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

func TestHandoffStatusRowsAreTypedPerPathAndPreserveHostileNames(t *testing.T) {
	rows, err := parseHandoffStatus([]byte("R  renamed path\x00old path\x00?? line\nbreak\x00 M spaced name\x00"))
	if err != nil {
		t.Fatal(err)
	}
	want := []handoffStatusRow{
		{status: "R ", path: "renamed path", origin: "old path"},
		{status: "??", path: "line\nbreak"},
		{status: " M", path: "spaced name"},
	}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows=%#v want=%#v", rows, want)
	}
	for _, row := range rows {
		if row.path == "" || strings.Contains(row.status, "\n") {
			t.Fatalf("unstructured row: %#v", row)
		}
	}
	mutation := bytes.Replace([]byte("R  renamed path\x00old path\x00"), []byte("\x00old path\x00"), []byte("\x00"), 1)
	if _, err := parseHandoffStatus(mutation); err == nil {
		t.Fatal("rename-origin collapse mutation escaped")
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
}
