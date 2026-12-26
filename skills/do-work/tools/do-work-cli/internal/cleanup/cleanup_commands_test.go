package cleanup

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestCleanupHandlerIsRegisteredAndJSONUsesSharedResult(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-108-done.md", cleanupRequest("REQ-108", "completed", ""))
	commitCleanupFixture(t, repositoryRoot)
	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	exitCode := runtime.Run([]string{"--repo-root", repositoryRoot, "--format", "json", "cleanup", "--dry-run"})
	if exitCode != 0 {
		t.Fatalf("exit = %d output=%s", exitCode, output.String())
	}
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Command != "cleanup" || len(result.Changes) != 1 {
		t.Fatalf("result = %#v", result)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work/queue/REQ-108-done.md")); err != nil {
		t.Fatalf("dry run mutated: %v", err)
	}
}

func TestCleanupDestructiveFlagsRequireExactTargets(t *testing.T) {
	if _, err := parseCommandOptions([]string{"--restore-blanked", "../outside"}); err == nil {
		t.Fatal("traversal restore target accepted")
	}
	if _, err := parseCommandOptions([]string{"--discard-worktree", "main"}); err == nil {
		t.Fatal("non-builder branch accepted")
	}
	if _, err := parseCommandOptions([]string{"--dry-run", "--commit"}); err == nil {
		t.Fatal("dry-run commit combination accepted")
	}
	if _, err := parseCommandOptions([]string{"--commit", "--discard-worktree", "worktree-agent-REQ-210-test"}); err == nil {
		t.Fatal("commit plus destructive worktree discard accepted")
	}
}

// The identity holds are the only thing that stops plain cleanup from moving a
// member whose ownership it cannot prove.
func TestCleanupOwnershipHoldsLeaveOriginalBytes(t *testing.T) {
	for _, condition := range []string{"held member", "held parent", "duplicate request alias", "duplicate parent alias", "request id mismatch", "parent id mismatch", "missing parent", "active parent", "destination collision", "dirty source", "dirty link"} {
		t.Run(condition, func(t *testing.T) {
			root := cleanupRepository(t)
			source := "do-work/archive/legacy/REQ-834-member.md"
			if condition == "held member" {
				source = "do-work/archive/hold/REQ-834-member.md"
			}
			original := cleanupRequest("REQ-834", "completed", "UR-228")
			parentPath := "do-work/archive/UR-228/input.md"
			if condition == "held parent" {
				parentPath = "do-work/archive/hold/UR-228/input.md"
			}
			if condition == "active parent" {
				parentPath = "do-work/user-requests/UR-228/input.md"
				writeCleanupFile(t, root, "do-work/queue/REQ-835-open.md", cleanupRequest("REQ-835", "pending", "UR-228"))
			}
			if condition != "missing parent" {
				writeCleanupFile(t, root, parentPath, "---\nid: UR-228\n---\nInput\n")
			}
			switch condition {
			case "duplicate request alias":
				writeCleanupFile(t, root, "do-work/archive/legacy/REQ-999-copy.md", cleanupRequest("REQ-0834", "completed", ""))
			case "duplicate parent alias":
				writeCleanupFile(t, root, "do-work/archive/UR-0228/input.md", "---\nid: UR-0228\n---\nDuplicate input\n")
			case "request id mismatch":
				original = cleanupRequest("REQ-999", "completed", "UR-228")
			case "parent id mismatch":
				writeCleanupFile(t, root, parentPath, "---\nid: UR-229\n---\nInput\n")
			case "destination collision":
				writeCleanupFile(t, root, "do-work/archive/UR-228/REQ-834-member.md", "occupied destination\n")
			}
			writeCleanupFile(t, root, source, original)
			writeCleanupFile(t, root, "history.md", "[member]("+source+")\n")
			commitCleanupFixture(t, root)
			switch condition {
			case "dirty source":
				original += "Changed body\n"
				writeCleanupFile(t, root, source, original)
			case "dirty link":
				writeCleanupFile(t, root, "history.md", "changed [member]("+source+")\n")
			}
			result := handleCleanup(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
			assertCleanupBytes(t, root, source, original)
			// A record under archive/hold is skipped without a finding.
			if len(result.Changes) != 0 || (condition != "held member" && len(result.Findings) == 0) {
				t.Fatalf("guard did not hold: %#v", result)
			}
		})
	}
}

func TestForeignDoWorkReportKeepsSuccessOutcome(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-001/input.md", "---\nid: UR-001\n---\nMain\n")
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-001-open.md", cleanupRequest("REQ-001", "pending", "UR-001"))
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/user-requests/UR-002/input.md", "---\nid: UR-002\n---\nForeign\n")
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/queue/REQ-005-x.md", cleanupRequest("REQ-005", "pending", ""))
	commitCleanupFixture(t, repositoryRoot)

	for _, args := range [][]string{
		{"--repo-root", repositoryRoot, "--format", "json", "cleanup", "--dry-run"},
		{"--repo-root", repositoryRoot, "--format", "json", "cleanup"},
	} {
		var output bytes.Buffer
		runtime := commandruntime.NewRuntime(&output, Handlers())
		exitCode := runtime.Run(args)
		if exitCode != 0 {
			t.Fatalf("args=%v exit=%d output=%s", args, exitCode, output.String())
		}
		var result resultmodel.CommandResult
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if result.Outcome != resultmodel.OutcomeSuccess {
			t.Fatalf("args=%v outcome=%q, want %q", args, result.Outcome, resultmodel.OutcomeSuccess)
		}
		if len(result.Changes) != 0 {
			t.Fatalf("args=%v recorded changes: %#v", args, result.Changes)
		}
		if len(result.Findings) != 1 || result.Findings[0].Code != "CLEANUP-FOREIGN-DO-WORK-DIR" ||
			len(result.Findings[0].AffectedPaths) != 1 || result.Findings[0].AffectedPaths[0] != "tools/example/do-work" {
			t.Fatalf("args=%v findings=%#v", args, result.Findings)
		}
	}
}

func TestForeignDoWorkFolderIsSkippedByLinkRewriteWhileNormalDocsRewrite(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-001/input.md", "---\nid: UR-001\n---\nMain\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-001-done.md", cleanupRequest("REQ-001", "completed", "UR-001"))
	normalDoc := "See [UR-001](../do-work/user-requests/UR-001/input.md).\n"
	foreignDoc := "See [UR-001](../../../do-work/user-requests/UR-001/input.md).\n"
	writeCleanupFile(t, repositoryRoot, "docs/overview.md", normalDoc)
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/notes.md", foreignDoc)
	commitCleanupFixture(t, repositoryRoot)

	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	exitCode := runtime.Run([]string{"--repo-root", repositoryRoot, "--format", "json", "cleanup"})
	if exitCode != 0 {
		t.Fatalf("exit=%d output=%s", exitCode, output.String())
	}
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q, want %q", result.Outcome, resultmodel.OutcomeSuccess)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "CLEANUP-FOREIGN-DO-WORK-DIR" ||
		len(result.Findings[0].AffectedPaths) != 1 || result.Findings[0].AffectedPaths[0] != "tools/example/do-work" {
		t.Fatalf("findings=%#v", result.Findings)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work/archive/UR-001/input.md")); err != nil {
		t.Fatalf("UR-001 was not archived: %v", err)
	}
	gotNormal, err := os.ReadFile(filepath.Join(repositoryRoot, "docs/overview.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotNormal) != "See [UR-001](../do-work/archive/UR-001/input.md).\n" {
		t.Fatalf("normal doc link was not repaired: %q", string(gotNormal))
	}
	gotForeign, err := os.ReadFile(filepath.Join(repositoryRoot, "tools/example/do-work/notes.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotForeign) != foreignDoc {
		t.Fatalf("foreign doc was modified: got %q, want %q", string(gotForeign), foreignDoc)
	}
}

func TestRepositoryRootNamedDoWorkReportsOnlyNestedForeignFolder(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	repositoryRoot := filepath.Join(t.TempDir(), "do-work")
	if err := os.MkdirAll(repositoryRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	runCleanupGit(t, repositoryRoot, "init", "-q")
	runCleanupGit(t, repositoryRoot, "config", "user.name", "Cleanup Test")
	runCleanupGit(t, repositoryRoot, "config", "user.email", "cleanup@example.invalid")
	writeCleanupFile(t, repositoryRoot, "do-work/user-requests/UR-001/input.md", "---\nid: UR-001\n---\nMain\n")
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-001-open.md", cleanupRequest("REQ-001", "pending", "UR-001"))
	writeCleanupFile(t, repositoryRoot, "tools/example/do-work/queue/REQ-005-x.md", cleanupRequest("REQ-005", "pending", ""))
	commitCleanupFixture(t, repositoryRoot)

	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	exitCode := runtime.Run([]string{"--repo-root", repositoryRoot, "--format", "json", "cleanup", "--dry-run"})
	if exitCode != 0 {
		t.Fatalf("exit=%d output=%s", exitCode, output.String())
	}
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome=%q, want %q", result.Outcome, resultmodel.OutcomeSuccess)
	}
	if len(result.Findings) != 1 || result.Findings[0].Code != "CLEANUP-FOREIGN-DO-WORK-DIR" ||
		len(result.Findings[0].AffectedPaths) != 1 || result.Findings[0].AffectedPaths[0] != "tools/example/do-work" {
		t.Fatalf("expected one finding for tools/example/do-work only, got %#v", result.Findings)
	}
}
