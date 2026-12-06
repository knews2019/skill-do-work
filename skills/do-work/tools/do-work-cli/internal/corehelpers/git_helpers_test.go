package corehelpers

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

import "github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"

func TestStageExactDeletionStagesOnlyNamedPath(t *testing.T) {
	repository := newGitFixture(t)
	first := filepath.Join(repository, "first.txt")
	second := filepath.Join(repository, "second.txt")
	_ = os.Remove(first)
	_ = os.Remove(second)
	result := handleStageDeletion(testContext(repository), []string{"--path", "first.txt"})
	if result.Outcome != "success" {
		t.Fatalf("result=%+v", result)
	}
	output, err := exec.Command("git", "-C", repository, "diff", "--cached", "--name-only").Output()
	if err != nil {
		t.Fatal(err)
	}
	if string(output) != "first.txt\n" {
		t.Fatalf("staged=%q", output)
	}
	for _, args := range [][]string{{"--path", "first.txt", "--dry-run"}, {"--path", "first.txt"}} {
		result := handleStageDeletion(testContext(repository), args)
		if result.Outcome != "success" || !hasFinding(result, "DELETION-ALREADY-STAGED") {
			t.Errorf("already-staged deletion with %v: %+v", args, result)
		}
	}
}

func TestStageExactDeletionPreservesMissingStagedAddition(t *testing.T) {
	repository := newGitFixture(t)
	const path = "new [literal].txt"
	const stagedContent = "staged\x00bytes\n"
	workingPath := filepath.Join(repository, path)
	if err := os.WriteFile(workingPath, []byte(stagedContent), 0o600); err != nil {
		t.Fatal(err)
	}
	runGitOutput(t, repository, "--literal-pathspecs", "add", "--", path)
	if err := os.Remove(workingPath); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []struct {
		name string
		args []string
	}{
		{"dry-run", []string{"--path", path, "--dry-run"}},
		{"mutation", []string{"--path", path}},
	} {
		t.Run(mode.name, func(t *testing.T) {
			result := handleStageDeletion(testContext(repository), mode.args)
			if result.Outcome != "failure" {
				t.Errorf("missing staged addition was not refused: %+v", result)
			}
			if staged := runGitOutput(t, repository, "show", ":"+path); staged != stagedContent {
				t.Errorf("staged content = %q, want %q", staged, stagedContent)
			}
		})
	}
}

func TestStageExactDeletionRefusesModifiedFile(t *testing.T) {
	repository := newGitFixture(t)
	if err := os.WriteFile(filepath.Join(repository, "first.txt"), []byte("updated"), 0o600); err != nil {
		t.Fatal(err)
	}

	result := handleStageDeletion(testContext(repository), []string{"--path", "first.txt"})
	if result.Outcome != "failure" {
		t.Errorf("modified file was not refused: %+v", result)
	}
	if cached := runGitOutput(t, repository, "diff", "--cached", "--name-only"); cached != "" {
		t.Errorf("refusal changed index: %q", cached)
	}
}

func TestStageExactDeletionRefusesTrackedDirectory(t *testing.T) {
	repository := newGitFixture(t)
	directory := filepath.Join(repository, "tracked")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"first.txt", "second.txt"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte("original"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	runGitOutput(t, repository, "add", "--", "tracked")
	runGitOutput(t, repository, "-c", "user.name=Test", "-c", "user.email=test@example.com", "commit", "-qm", "tracked directory")
	if err := os.WriteFile(filepath.Join(directory, "first.txt"), []byte("updated"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(directory, "second.txt")); err != nil {
		t.Fatal(err)
	}

	result := handleStageDeletion(testContext(repository), []string{"--path", "tracked"})
	if result.Outcome != "failure" {
		t.Errorf("directory was not refused: %+v", result)
	}
	if cached := runGitOutput(t, repository, "diff", "--cached", "--name-only"); cached != "" {
		t.Errorf("refusal changed index: %q", cached)
	}
}

// Pins the read-only precheck: a plain `git diff` refreshes and rewrites the
// index for a file whose stat changed but whose content did not.
func TestStageExactDeletionRefusalLeavesIndexBytesUnchanged(t *testing.T) {
	repository := newGitFixture(t)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(filepath.Join(repository, "first.txt"), later, later); err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(repository, ".git", "index")
	before, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}

	result := handleStageDeletion(testContext(repository), []string{"--path", "first.txt"})
	if result.Outcome != "failure" {
		t.Errorf("stat-only change was not refused: %+v", result)
	}
	after, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("refusal rewrote the index")
	}
}

func TestMutatingGitHelpersDryRunLeavesIndexAndExcludeUnchanged(t *testing.T) {
	repository := newGitFixture(t)
	if err := os.Remove(filepath.Join(repository, "first.txt")); err != nil {
		t.Fatal(err)
	}
	stageResult := handleStageDeletion(testContext(repository), []string{"--path", "first.txt", "--dry-run"})
	if stageResult.Outcome != "success" || !hasFinding(stageResult, "DELETION-DRY-RUN") {
		t.Fatalf("stage dry-run=%#v", stageResult)
	}
	if cached := runGitOutput(t, repository, "diff", "--cached", "--name-only"); cached != "" {
		t.Fatalf("dry-run changed index: %q", cached)
	}
	excludeOutput := runGitOutput(t, repository, "rev-parse", "--git-path", "info/exclude")
	excludePath := strings.TrimSpace(excludeOutput)
	if !filepath.IsAbs(excludePath) {
		excludePath = filepath.Join(repository, excludePath)
	}
	before, _ := os.ReadFile(excludePath)
	excludeResult := handleAddExclude(testContext(repository), []string{"--probe-path", "private/cache", "--dry-run"})
	if excludeResult.Outcome != "success" || !hasFinding(excludeResult, "GIT-EXCLUDE-DRY-RUN") {
		t.Fatalf("exclude dry-run=%#v", excludeResult)
	}
	after, _ := os.ReadFile(excludePath)
	if string(after) != string(before) {
		t.Fatalf("dry-run changed exclude: before=%q after=%q", before, after)
	}
}

func runGitOutput(t *testing.T, repository string, args ...string) string {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", repository}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
	return string(output)
}
func newGitFixture(t *testing.T) string {
	t.Helper()
	repository := t.TempDir()
	run := func(args ...string) {
		command := exec.Command("git", append([]string{"-C", repository}, args...)...)
		command.Env = append(os.Environ(), "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@example.com", "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@example.com")
		if output, err := command.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, output)
		}
	}
	run("init", "-q")
	_ = os.WriteFile(filepath.Join(repository, "first.txt"), []byte("1"), 0o600)
	_ = os.WriteFile(filepath.Join(repository, "second.txt"), []byte("2"), 0o600)
	run("add", ".")
	run("commit", "-qm", "fixture")
	return repository
}
func testContext(root string) commandruntime.ExecutionContext {
	return commandruntime.ExecutionContext{RepositoryRoot: root}
}
