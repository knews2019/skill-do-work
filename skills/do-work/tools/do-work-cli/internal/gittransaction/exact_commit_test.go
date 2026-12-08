package gittransaction

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestCommitExactPathsLeavesUnrelatedWorktreeChangesUntouched(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "owned.txt", "before\n")
	writeFile(t, repositoryRoot, "unrelated.txt", "before\n")
	commitAll(t, repositoryRoot, "seed")

	writeFile(t, repositoryRoot, "owned.txt", "after\n")
	writeFile(t, repositoryRoot, "unrelated.txt", "user change\n")
	writeFile(t, repositoryRoot, "other.txt", "staged work\n")
	runFixtureGit(t, repositoryRoot, "add", "other.txt")
	result := CommitExactPaths(context.Background(), repositoryRoot, []string{"owned.txt"}, "exact commit", nil)
	if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA == "" {
		t.Fatalf("outcome = %s, failure = %+v", result.Outcome, result.Failure)
	}
	if got := runFixtureGit(t, repositoryRoot, "show", "HEAD:owned.txt"); got != "after" {
		t.Fatalf("committed owned bytes = %q", got)
	}
	if got := readFile(t, repositoryRoot, "unrelated.txt"); got != "user change\n" {
		t.Fatalf("unrelated bytes = %q", got)
	}
	if got := commitPaths(t, repositoryRoot, result.CommitSHA); !equalStrings(got, []string{"owned.txt"}) {
		t.Errorf("committed paths = %v", got)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--short"); status != "A  other.txt\n M unrelated.txt" {
		t.Fatalf("unrelated status = %q", status)
	}
}

func TestCommitExactPathsPreservesPartiallyStagedTarget(t *testing.T) {
	root := newRepository(t)
	writeFile(t, root, "owned.txt", "before\n")
	commitAll(t, root, "seed")
	writeFile(t, root, "owned.txt", "staged\n")
	runFixtureGit(t, root, "add", "owned.txt")
	writeFile(t, root, "owned.txt", "unstaged\n")

	result := CommitExactPaths(t.Context(), root, []string{"owned.txt"}, "exact commit", nil)
	if result.Outcome != resultmodel.OutcomeRefused || result.CommitSHA != "" {
		t.Fatalf("partially staged target = %#v", result)
	}
	if staged := runFixtureGit(t, root, "show", ":owned.txt"); staged != "staged" {
		t.Errorf("staged bytes = %q", staged)
	}
	if got := readFile(t, root, "owned.txt"); got != "unstaged\n" {
		t.Errorf("worktree bytes = %q", got)
	}
}

func TestFormatterHookKeepsOwnedIndexInSync(t *testing.T) {
	for _, mode := range []string{"transaction", "exact"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "owned.txt", "original\n")
			commitAll(t, root, "seed")
			writeFile(t, root, "other.txt", "staged\n")
			runFixtureGit(t, root, "add", "other.txt")
			writeFile(t, root, "other.txt", "unstaged\n")
			hook := "#!/bin/sh\nprintf 'formatted\\n' >owned.txt && git add -- owned.txt\n"
			if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
				t.Fatal(err)
			}
			targets := []string{"owned.txt"}
			var result TransactionResult
			if mode == "exact" {
				writeFile(t, root, "owned.txt", "edit\n")
				result = CommitExactPaths(t.Context(), root, targets, "edit", nil)
			} else {
				result = ExecuteTransaction(t.Context(), TransactionOptions{
					RepositoryRoot: root, TargetPaths: targets, Commit: true, CommitMessage: "edit",
				}, func(recorder *MutationRecorder) error {
					writeFile(t, root, "owned.txt", "edit\n")
					return recorder.RecordTouched("owned.txt")
				})
			}
			if result.Outcome != resultmodel.OutcomeSuccess || runFixtureGit(t, root, "show", "HEAD:owned.txt") != "formatted" {
				t.Fatalf("formatted commit failed: %+v", result)
			}
			if got := runFixtureGit(t, root, "status", "--short"); got != "AM other.txt" {
				t.Errorf("status after formatted commit = %q", got)
			}
			if got := runFixtureGit(t, root, "show", ":other.txt"); got != "staged" {
				t.Errorf("unrelated staged bytes = %q", got)
			}
		})
	}
}
