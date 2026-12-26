package main

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
)

// These commands took the last value of a repeated option before they shared one parser, and
// they allowed a repeated flag. The first shared version refused both, so a call that had
// worked ended with a usage error.
func TestRepeatedOptionsKeepTheLastValue(t *testing.T) {
	repositoryRoot := t.TempDir()
	for _, arguments := range [][]string{
		{"init", "-q", "-b", "last-branch"},
		{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "commit", "-q", "--allow-empty", "-m", "seed"},
	} {
		if output, err := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %q: %v\n%s", arguments, err, output)
		}
	}
	handlers := registeredHandlers()
	// wantEvidence comes from the last value, or shows that the command got past its options.
	for _, testCase := range []struct{ commandLine, wantEvidence string }{
		{"show-commit-diff --commit no-such-revision --commit=HEAD", "COMMIT-DIFF"},
		{"validate-manifest --root first-root --root last-root", "last-root"},
		{"qualify --request-path first.md --request-path last.md --diff-range a..b --diff-range HEAD..HEAD --output-rows --output-rows", "last.md"},
		{"scope-drift --request-path first.md --request-path last.md", "last.md"},
		{"protected-inventory start --quarantine-name first --quarantine-name last --dry-run --dry-run --output-rows --output-rows", "INVENTORY-CLEAN"},
		{"add-local-git-exclude --probe-path first --probe-path last --pattern first --pattern last --dry-run", "last"},
		{"atomic-download --source-url https://example.invalid/first --source-url https://example.invalid/last --target-path first --target-path last --dry-run", "last"},
		{"associate-files --paths-file first.txt --paths-file last.txt", "last.txt"},
		{"stage-exact-deletion --path first.txt --path last.txt", "last.txt"},
		{"record-commit-hash --request-path first.md --request-path last.md --implementation-hash 1111111 --implementation-hash 2222222 --dry-run --dry-run", "last.md"},
		{"run-blocked-check --probe-file first.sh --probe-file last.sh --timeout-seconds 1 --timeout-seconds 2", "last.sh"},
		{"handoff-state-survey --integration-branch no-such-branch --integration-branch last-branch", "HANDOFF-INTEGRATION-BRANCH"},
		{"req append-section REQ-1 --section First --section Last --from first.txt --from last.txt", "last.txt"},
		{"replace-section --target first --target last --section-file first.txt --section-file last.txt --reject-recipe-collisions --reject-recipe-collisions", "last"},
	} {
		words := strings.Fields(testCase.commandLine)
		result := handlers[words[0]](commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, words[1:])
		text := fmt.Sprintf("%+v", result.Findings)
		if !strings.Contains(text, testCase.wantEvidence) {
			t.Errorf("%s = %s, want %q", testCase.commandLine, text, testCase.wantEvidence)
		}
	}
}
