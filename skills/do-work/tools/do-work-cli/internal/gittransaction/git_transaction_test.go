package gittransaction

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestMutationRequiresGit(t *testing.T) {
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: t.TempDir(),
		TargetPaths:    []string{"target.txt"},
	}, func(*MutationRecorder) error { return nil })
	if resultmodel.ExitCode(result.Outcome) != 2 || result.Failure == nil || result.Failure.Kind != FailureNotGit {
		t.Fatalf("result = %#v", result)
	}
}

func TestTransactionRootsMustMatchGitWorktreePhysicalIdentity(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "target.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	nestedRoot := filepath.Join(repositoryRoot, "nested")
	if err := os.MkdirAll(nestedRoot, 0o755); err != nil {
		t.Fatal(err)
	}

	preflight := PreflightTargets(context.Background(), nestedRoot, []string{"target.txt"}, false)
	if preflight.Failure == nil || preflight.Failure.Kind != FailureInvalidOptions || !strings.Contains(preflight.Failure.Reason, nestedRoot) || !strings.Contains(preflight.Failure.Reason, repositoryRoot) {
		t.Fatalf("nested-root preflight = %#v", preflight)
	}
	mutationCalled := false
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: nestedRoot,
		TargetPaths:    []string{"target.txt"},
	}, func(*MutationRecorder) error {
		mutationCalled = true
		return nil
	})
	if mutationCalled || result.Failure == nil || result.Failure.Kind != FailureInvalidOptions || !strings.Contains(result.Failure.Reason, nestedRoot) || !strings.Contains(result.Failure.Reason, repositoryRoot) {
		t.Fatalf("nested-root transaction = %#v, mutation_called=%v", result, mutationCalled)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--short"); status != "" {
		t.Fatalf("nested-root refusal changed repository state: %q", status)
	}

	aliasRoot := filepath.Join(t.TempDir(), "repository-alias")
	if err := os.Symlink(repositoryRoot, aliasRoot); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	for _, suppliedRoot := range []string{repositoryRoot, aliasRoot} {
		preflight = PreflightTargets(context.Background(), suppliedRoot, []string{"target.txt"}, false)
		if preflight.Failure != nil {
			t.Fatalf("matching root %q preflight = %#v", suppliedRoot, preflight)
		}
		mutationCalled = false
		result = ExecuteTransaction(context.Background(), TransactionOptions{
			RepositoryRoot: suppliedRoot,
			TargetPaths:    []string{"target.txt"},
		}, func(*MutationRecorder) error {
			mutationCalled = true
			return nil
		})
		if result.Outcome != resultmodel.OutcomeSuccess || result.Failure != nil || !mutationCalled {
			t.Fatalf("matching root %q transaction = %#v, mutation_called=%v", suppliedRoot, result, mutationCalled)
		}
	}
}

func TestDirtyTargetIsRefusedButUnrelatedDirtIsAllowed(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "target.txt", "initial\n")
	writeFile(t, repositoryRoot, "unrelated.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	writeFile(t, repositoryRoot, "target.txt", "user change\n")
	called := false
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"target.txt"},
	}, func(*MutationRecorder) error { called = true; return nil })
	if called || resultmodel.ExitCode(result.Outcome) != 1 || result.Failure == nil || result.Failure.Kind != FailureDirtyTarget {
		t.Fatalf("dirty target result = %#v, called = %v", result, called)
	}

	runFixtureGit(t, repositoryRoot, "restore", "--", "target.txt")
	writeFile(t, repositoryRoot, "unrelated.txt", "user change\n")
	result = ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"target.txt"},
	}, func(recorder *MutationRecorder) error {
		called = true
		if err := recorder.RecordTouched("target.txt"); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(repositoryRoot, "target.txt"), []byte("tool change\n"), 0o644)
	})
	if resultmodel.ExitCode(result.Outcome) != 0 {
		t.Fatalf("unrelated dirt result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "unrelated.txt"); got != "user change\n" {
		t.Fatalf("unrelated path changed: %q", got)
	}
}

func TestExecuteTransactionExistingUntrackedTargetsRequireOptInAndRestoreBytes(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "do-work/queue/REQ-001.md", "original untracked bytes\n")
	requestPath := "do-work/queue/REQ-001.md"

	called := false
	refused := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{requestPath},
	}, func(*MutationRecorder) error { called = true; return nil })
	if called || refused.Failure == nil || refused.Failure.Kind != FailureDirtyTarget {
		t.Fatalf("default existing-untracked guard weakened: %#v, called=%v", refused, called)
	}

	rolledBack := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:               repositoryRoot,
		TargetPaths:                  []string{requestPath},
		ExistingUntrackedTargetPaths: []string{requestPath},
	}, func(recorder *MutationRecorder) error {
		called = true
		if err := recorder.RecordTouched(requestPath); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, requestPath, "mutated\n")
		return errors.New("force rollback")
	})
	if !called || rolledBack.Outcome != resultmodel.OutcomeRolledBack || rolledBack.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("opt-in rollback result = %#v, called=%v", rolledBack, called)
	}
	if got := readFile(t, repositoryRoot, requestPath); got != "original untracked bytes\n" {
		t.Fatalf("existing untracked target not restored byte-for-byte: %q", got)
	}
	status := runFixtureGit(t, repositoryRoot, "status", "--short", "--", requestPath)
	if !strings.HasPrefix(status, "?? ") {
		t.Fatalf("restored target changed tracking state: %q", status)
	}
}

func TestExecuteTransactionExistingUntrackedRollbackPreservesCompleteMode(t *testing.T) {
	for _, test := range []struct {
		name string
		mode os.FileMode
	}{
		{name: "setuid", mode: 0o4640},
		{name: "setgid", mode: 0o2640},
		{name: "sticky", mode: 0o1640},
	} {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := newRepository(t)
			requestPath := "do-work/queue/REQ-001.md"
			absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(requestPath))
			writeFile(t, repositoryRoot, requestPath, "original untracked bytes\n")
			if err := os.Chmod(absolutePath, gitTransactionGoModeFromUnix(test.mode)); err != nil {
				t.Fatal(err)
			}

			result := ExecuteTransaction(context.Background(), TransactionOptions{
				RepositoryRoot:               repositoryRoot,
				TargetPaths:                  []string{requestPath},
				ExistingUntrackedTargetPaths: []string{requestPath},
			}, func(recorder *MutationRecorder) error {
				if err := recorder.RecordTouched(requestPath); err != nil {
					return err
				}
				if err := os.WriteFile(absolutePath, []byte("mutated\n"), 0o600); err != nil {
					return err
				}
				return errors.New("force rollback")
			})

			if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
				t.Fatalf("rollback result = %#v", result)
			}
			if got := readFile(t, repositoryRoot, requestPath); got != "original untracked bytes\n" {
				t.Fatalf("restored bytes = %q", got)
			}
			if mode := gitTransactionUnixModeOf(t, absolutePath); mode != test.mode {
				t.Fatalf("mode = %04o, want %04o", mode, test.mode)
			}
			status := runFixtureGit(t, repositoryRoot, "status", "--short", "--", requestPath)
			if !strings.HasPrefix(status, "?? ") {
				t.Fatalf("restored target changed tracking state: %q", status)
			}
		})
	}
}

func TestPrivateUntrackedTargetsAreObservedRolledBackAndNeverCommitted(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "memory/working-memory.md", "old memory\n")
	commitAll(t, repositoryRoot, "initial")
	if err := os.WriteFile(filepath.Join(repositoryRoot, ".git", "info", "exclude"), []byte("/memory/logs/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	privatePath := "memory/logs/2026-09-01.md"
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:              repositoryRoot,
		TargetPaths:                 []string{"memory/working-memory.md", privatePath},
		PrivateUntrackedTargetPaths: []string{privatePath},
		CreatedDirectoryPaths:       []string{"memory/logs"},
		Commit:                      true,
		CommitMessage:               "remember fact",
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordTouched("memory/working-memory.md"); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(repositoryRoot, "memory", "working-memory.md"), []byte("new memory\n"), 0o644); err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(repositoryRoot, "memory", "logs"), 0o755); err != nil {
			return err
		}
		if err := recorder.RecordCreatedDirectory("memory/logs"); err != nil {
			return err
		}
		if err := recorder.RecordCreated(privatePath); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(privatePath)), []byte("private note\n"), 0o600); err != nil {
			return err
		}
		return recorder.RecordPublished(privatePath)
	})
	if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA == "" {
		t.Fatalf("mixed transaction = %#v", result)
	}
	if got := strings.TrimSpace(runFixtureGit(t, repositoryRoot, "show", "--pretty=", "--name-only", result.CommitSHA)); got != "memory/working-memory.md" {
		t.Fatalf("committed paths = %q", got)
	}
	if got := readFile(t, repositoryRoot, privatePath); got != "private note\n" {
		t.Fatalf("private bytes = %q", got)
	}
}

func TestPrivateUntrackedRollbackRestoresExistingAndRemovesOwnedIgnoredCreation(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "memory/logs/existing.md", "old\n")
	if err := os.WriteFile(filepath.Join(repositoryRoot, ".git", "info", "exclude"), []byte("/memory/logs/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	createdPath := "memory/logs/created.md"
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:              repositoryRoot,
		TargetPaths:                 []string{"memory/logs/existing.md", createdPath},
		PrivateUntrackedTargetPaths: []string{"memory/logs/existing.md", createdPath},
	}, func(recorder *MutationRecorder) error {
		for _, path := range []string{"memory/logs/existing.md", createdPath} {
			if path == createdPath {
				if err := recorder.RecordCreated(path); err != nil {
					return err
				}
			} else if err := recorder.RecordTouched(path); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(path)), []byte("new\n"), 0o600); err != nil {
				return err
			}
			if err := recorder.RecordPublished(path); err != nil {
				return err
			}
		}
		return errors.New("force rollback")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("rollback = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "memory/logs/existing.md"); got != "old\n" {
		t.Fatalf("restored = %q", got)
	}
	if _, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(createdPath))); !os.IsNotExist(err) {
		t.Fatalf("created target remains: %v", err)
	}
}

func TestPrivateRollbackIgnoresDeclaredTargetsNotYetMutated(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "memory/logs/existing.md", "old\n")
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths: []string{
			"memory/logs/existing.md",
			"memory/logs/not-created.md",
		},
		PrivateUntrackedTargetPaths: []string{
			"memory/logs/existing.md",
			"memory/logs/not-created.md",
		},
	}, func(*MutationRecorder) error {
		return errors.New("fail before the private publication phase")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("untouched private rollback = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "memory/logs/existing.md"); got != "old\n" {
		t.Fatalf("untouched private bytes = %q", got)
	}
}

func TestPrivateRollbackPreservesReplacementPublishedByAnotherWriter(t *testing.T) {
	repositoryRoot := newRepository(t)
	privatePath := "memory/logs/created.md"
	if err := os.MkdirAll(filepath.Join(repositoryRoot, "memory", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repositoryRoot, ".git", "info", "exclude"), []byte("/memory/logs/\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:              repositoryRoot,
		TargetPaths:                 []string{privatePath},
		PrivateUntrackedTargetPaths: []string{privatePath},
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordCreated(privatePath); err != nil {
			return err
		}
		absolute := filepath.Join(repositoryRoot, filepath.FromSlash(privatePath))
		if err := os.WriteFile(absolute, []byte("ours\n"), 0o600); err != nil {
			return err
		}
		if err := recorder.RecordPublished(privatePath); err != nil {
			return err
		}
		replacement := absolute + ".replacement"
		if err := os.WriteFile(replacement, []byte("theirs\n"), 0o600); err != nil {
			return err
		}
		if err := os.Rename(replacement, absolute); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("replacement rollback = %#v", result)
	}
	if got := readFile(t, repositoryRoot, privatePath); got != "theirs\n" {
		t.Fatalf("replacement was deleted: %q", got)
	}
}

func TestRollbackCannotQuarantineThroughAnEscapingLink(t *testing.T) {
	repository := t.TempDir()
	const target = "private/record"
	writeFile(t, repository, target, "published")
	root, err := os.OpenRoot(repository)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	published, err := capturePublishedState(root, target)
	if err != nil {
		t.Fatal(err)
	}
	// The bytes and inode still match, but the file is now outside the repository.
	outside := filepath.Join(t.TempDir(), "moved")
	parent := filepath.Join(repository, "private")
	if err := os.Rename(parent, outside); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, parent); err != nil {
		t.Fatal(err)
	}
	if _, err := quarantineAndRestore(root, targetState{path: target}, published); err == nil {
		t.Fatal("rollback moved a file through an escaping link")
	}
	if got := readFile(t, outside, "record"); got != "published" {
		t.Fatalf("outside file changed: %q", got)
	}
}

func TestPrivateRollbackPreservesReplacementParentDirectory(t *testing.T) {
	repositoryRoot := newRepository(t)
	privatePath := "memory/logs/created.md"
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:              repositoryRoot,
		TargetPaths:                 []string{privatePath},
		PrivateUntrackedTargetPaths: []string{privatePath},
		CreatedDirectoryPaths:       []string{"memory", "memory/logs"},
	}, func(recorder *MutationRecorder) error {
		for _, directory := range []string{"memory", "memory/logs"} {
			if err := os.Mkdir(filepath.Join(repositoryRoot, filepath.FromSlash(directory)), 0o755); err != nil {
				return err
			}
			if err := recorder.RecordCreatedDirectory(directory); err != nil {
				return err
			}
		}
		if err := recorder.RecordCreated(privatePath); err != nil {
			return err
		}
		absolute := filepath.Join(repositoryRoot, filepath.FromSlash(privatePath))
		if err := os.WriteFile(absolute, []byte("ours\n"), 0o600); err != nil {
			return err
		}
		if err := recorder.RecordPublished(privatePath); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(repositoryRoot, "memory", "logs"), filepath.Join(repositoryRoot, "memory", "ours-moved")); err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(repositoryRoot, "memory", "logs"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(repositoryRoot, "memory", "logs", "replacement.md"), []byte("theirs\n"), 0o600); err != nil {
			return err
		}
		return errors.New("force rollback")
	})
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("replacement-parent rollback = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "memory/logs/replacement.md"); got != "theirs\n" {
		t.Fatalf("replacement parent was removed: %q", got)
	}
}

func TestPrivatePreimageSnapshotRejectsReplacementDuringOpen(t *testing.T) {
	repositoryRoot := newRepository(t)
	privatePath := "memory/logs/existing.md"
	writeFile(t, repositoryRoot, privatePath, "original\n")
	privateTransactionTestHook = func(stage, path string) {
		if stage == "after-private-preimage-lstat" && path == privatePath {
			replacement := filepath.Join(repositoryRoot, "replacement")
			if err := os.WriteFile(replacement, []byte("replacement\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(replacement, filepath.Join(repositoryRoot, filepath.FromSlash(privatePath))); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() { privateTransactionTestHook = nil })
	called := false
	result := ExecuteTransaction(context.Background(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{privatePath}, PrivateUntrackedTargetPaths: []string{privatePath}}, func(*MutationRecorder) error {
		called = true
		return nil
	})
	if called || result.Outcome != resultmodel.OutcomeFailure {
		t.Fatalf("preimage race result=%#v called=%v", result, called)
	}
	if got := readFile(t, repositoryRoot, privatePath); got != "replacement\n" {
		t.Fatalf("replacement changed: %q", got)
	}
}

func TestPrivateFinalVerificationRejectsConcurrentReplacement(t *testing.T) {
	repositoryRoot := newRepository(t)
	privatePath := "memory/logs/created.md"
	if err := os.MkdirAll(filepath.Join(repositoryRoot, "memory", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	privateTransactionTestHook = func(stage, path string) {
		if stage == "before-private-final-verify" && path == privatePath {
			replacement := filepath.Join(repositoryRoot, "replacement")
			if err := os.WriteFile(replacement, []byte("concurrent\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(replacement, filepath.Join(repositoryRoot, filepath.FromSlash(privatePath))); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Cleanup(func() { privateTransactionTestHook = nil })
	result := ExecuteTransaction(context.Background(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{privatePath}, PrivateUntrackedTargetPaths: []string{privatePath}}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordCreated(privatePath); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(privatePath)), []byte("ours\n"), 0o600); err != nil {
			return err
		}
		return recorder.RecordPublished(privatePath)
	})
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("final identity race = %#v", result)
	}
	if got := readFile(t, repositoryRoot, privatePath); got != "concurrent\n" {
		t.Fatalf("concurrent replacement changed: %q", got)
	}
}

func TestOuterPrivateRollbackPreservesNestedTransactionCreation(t *testing.T) {
	repositoryRoot := newRepository(t)
	privatePath := "memory/logs/nested.md"
	if err := os.MkdirAll(filepath.Join(repositoryRoot, "memory", "logs"), 0o755); err != nil {
		t.Fatal(err)
	}
	outer := ExecuteTransaction(context.Background(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{privatePath}, PrivateUntrackedTargetPaths: []string{privatePath}}, func(*MutationRecorder) error {
		inner := ExecuteTransaction(context.Background(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{privatePath}, PrivateUntrackedTargetPaths: []string{privatePath}}, func(recorder *MutationRecorder) error {
			if err := recorder.RecordCreated(privatePath); err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(privatePath)), []byte("inner\n"), 0o600); err != nil {
				return err
			}
			return recorder.RecordPublished(privatePath)
		})
		if inner.Outcome != resultmodel.OutcomeSuccess {
			t.Fatalf("inner transaction = %#v", inner)
		}
		return errors.New("outer fails")
	})
	if outer.Outcome != resultmodel.OutcomeRisk || outer.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("outer transaction = %#v", outer)
	}
	if got := readFile(t, repositoryRoot, privatePath); got != "inner\n" {
		t.Fatalf("nested creation changed: %q", got)
	}
}

func gitTransactionGoModeFromUnix(mode os.FileMode) os.FileMode {
	goMode := mode.Perm()
	if mode&0o4000 != 0 {
		goMode |= os.ModeSetuid
	}
	if mode&0o2000 != 0 {
		goMode |= os.ModeSetgid
	}
	if mode&0o1000 != 0 {
		goMode |= os.ModeSticky
	}
	return goMode
}

func gitTransactionUnixModeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	mode := info.Mode().Perm()
	if info.Mode()&os.ModeSetuid != 0 {
		mode |= 0o4000
	}
	if info.Mode()&os.ModeSetgid != 0 {
		mode |= 0o2000
	}
	if info.Mode()&os.ModeSticky != 0 {
		mode |= 0o1000
	}
	return mode
}

func TestExistingUntrackedMoveCommitStagesOnlyTheDestination(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "do-work/queue/REQ-001.md", "original untracked bytes\n")
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"do-work/queue/REQ-001.md", "do-work/working/REQ-001.md"},
		ExistingUntrackedTargetPaths: []string{"do-work/queue/REQ-001.md"}, Commit: true, CommitMessage: "move request",
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordTouched("do-work/queue/REQ-001.md"); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Join(repositoryRoot, "do-work/working"), 0o755); err != nil {
			return err
		}
		if err := os.Rename(filepath.Join(repositoryRoot, "do-work/queue/REQ-001.md"), filepath.Join(repositoryRoot, "do-work/working/REQ-001.md")); err != nil {
			return err
		}
		return recorder.RecordCreated("do-work/working/REQ-001.md")
	})
	if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA == "" {
		t.Fatalf("untracked move commit = %#v failure=%+v", result, result.Failure)
	}
	if paths := runFixtureGit(t, repositoryRoot, "show", "--pretty=", "--name-only", result.CommitSHA); strings.TrimSpace(paths) != "do-work/working/REQ-001.md" {
		t.Fatalf("committed paths = %q", paths)
	}
}

func TestDryRunDoesNotMutateAndCannotCommit(t *testing.T) {
	repositoryRoot := newRepository(t)
	called := false
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"new.txt"},
		DryRun:         true,
	}, func(*MutationRecorder) error { called = true; return nil })
	if resultmodel.ExitCode(result.Outcome) != 0 || called {
		t.Fatalf("dry-run result = %#v, called = %v", result, called)
	}

	result = ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"new.txt"},
		DryRun:         true,
		Commit:         true,
	}, func(*MutationRecorder) error { return nil })
	if resultmodel.ExitCode(result.Outcome) != 2 || result.Failure == nil || result.Failure.Kind != FailureInvalidOptions {
		t.Fatalf("dry-run commit result = %#v", result)
	}
}

func TestTransactionLeavesFileStagedDuringMutation(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "target.txt", "initial\n")
	commitAll(t, repositoryRoot, "seed")
	result := ExecuteTransaction(t.Context(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"target.txt"},
		Commit: true, CommitMessage: "target change",
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "other.txt", "other writer\n")
		runFixtureGit(t, repositoryRoot, "add", "other.txt")
		writeFile(t, repositoryRoot, "target.txt", "updated\n")
		return recorder.RecordTouched("target.txt")
	})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %s, failure = %+v", result.Outcome, result.Failure)
	}
	if got := commitPaths(t, repositoryRoot, result.CommitSHA); !equalStrings(got, []string{"target.txt"}) {
		t.Errorf("committed paths = %v", got)
	}
	if staged := runFixtureGit(t, repositoryRoot, "diff", "--cached", "--name-only"); staged != "other.txt" {
		t.Errorf("staged paths = %q", staged)
	}
}

func TestCommitPreservesStagedDeletionAtUntrackedOptIn(t *testing.T) {
	root := newRepository(t)
	writeFile(t, root, "target.txt", "tracked\n")
	commitAll(t, root, "seed")
	runFixtureGit(t, root, "rm", "--cached", "--", "target.txt")
	result := ExecuteTransaction(t.Context(), TransactionOptions{
		RepositoryRoot: root, TargetPaths: []string{"target.txt"}, ExistingUntrackedTargetPaths: []string{"target.txt"},
		Commit: true, CommitMessage: "update",
	}, func(*MutationRecorder) error {
		t.Fatal("mutation ran with a staged deletion on its target")
		return nil
	})
	if result.Outcome != resultmodel.OutcomeRefused {
		t.Fatalf("outcome = %s, failure = %+v", result.Outcome, result.Failure)
	}
	if staged := runFixtureGit(t, root, "diff", "--cached", "--name-status"); staged != "D\ttarget.txt" {
		t.Errorf("staged change = %q", staged)
	}
}

func TestPreCommitFailureRestoresTrackedAndRemovesOnlyCreatedTargets(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	unrelatedPath := filepath.Join(repositoryRoot, "unrelated.txt")
	writeFile(t, repositoryRoot, "unrelated.txt", "keep\n")
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"tracked.txt", "created.txt"},
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordTouched("tracked.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "tracked.txt", "mutated\n")
		// Ownership is the successful creation, so the fixture records after creating,
		// exactly as every production caller does.
		writeFile(t, repositoryRoot, "created.txt", "created\n")
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		return errors.New("forced mutation failure")
	})
	if resultmodel.ExitCode(result.Outcome) != 3 || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "tracked.txt"); got != "initial\n" {
		t.Fatalf("tracked file after rollback = %q", got)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "created.txt")); !os.IsNotExist(err) {
		t.Fatalf("created target remains: %v", err)
	}
	if got := readPath(t, unrelatedPath); got != "keep\n" {
		t.Fatalf("unrelated path changed: %q", got)
	}
}

func TestIncompleteRollbackReportsRiskWithoutRecursiveDeletion(t *testing.T) {
	repositoryRoot := newRepository(t)
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created"},
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordCreated("created"); err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(repositoryRoot, "created"), 0o755); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created/child.txt", "must remain\n")
		return errors.New("forced mutation failure")
	})
	if resultmodel.ExitCode(result.Outcome) != 4 || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "created/child.txt"); got != "must remain\n" {
		t.Fatalf("recursive rollback touched child: %q", got)
	}
}

func TestCommitContainsOnlyChangedTargetsAndPostCommitFailureReportsRevert(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "target.txt", "initial\n")
	writeFile(t, repositoryRoot, "unrelated.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	writeFile(t, repositoryRoot, "unrelated.txt", "user change\n")
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"target.txt", "created.txt"},
		Commit:         true,
		CommitMessage:  "exact target change",
		PostCommitVerify: func(context.Context, string) error {
			return errors.New("forced post-commit verification failure")
		},
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordTouched("target.txt"); err != nil {
			return err
		}
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "target.txt", "committed\n")
		writeFile(t, repositoryRoot, "created.txt", "committed\n")
		return nil
	})
	if resultmodel.ExitCode(result.Outcome) != 4 || result.Failure == nil || result.Failure.Kind != FailureCommittedRisk {
		t.Fatalf("result = %#v", result)
	}
	if result.CommitSHA == "" || !reflect.DeepEqual(result.RevertArgv, []string{"git", "revert", result.CommitSHA}) {
		t.Fatalf("commit/revert result = %#v", result)
	}
	if got := commitPaths(t, repositoryRoot, result.CommitSHA); !reflect.DeepEqual(got, []string{"created.txt", "target.txt"}) {
		t.Fatalf("committed paths = %#v", got)
	}
	if got := readFile(t, repositoryRoot, "target.txt"); got != "committed\n" {
		t.Fatalf("post-commit failure rewrote history/worktree: %q", got)
	}
	if got := readFile(t, repositoryRoot, "unrelated.txt"); got != "user change\n" {
		t.Fatalf("unrelated dirt changed: %q", got)
	}
}

// A malformed .gitattributes line makes every later git invocation print a warning on
// stderr while stdout stays empty. Folding the two streams together made that warning
// read as porcelain content, so a clean target was refused as dirty.
func TestGitStderrWarningIsNotReadAsTargetDirt(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "target.txt", "initial\n")
	writeFile(t, repositoryRoot, ".gitattributes", "*.txt [attr]bogus\n")
	commitAll(t, repositoryRoot, "initial")
	called := false
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"target.txt"},
	}, func(recorder *MutationRecorder) error {
		called = true
		if err := recorder.RecordTouched("target.txt"); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(repositoryRoot, "target.txt"), []byte("tool change\n"), 0o644)
	})
	if !called || resultmodel.ExitCode(result.Outcome) != 0 || result.Failure != nil {
		t.Fatalf("git stderr warning was treated as target dirt: result = %#v, called = %v", result, called)
	}
	if got := readFile(t, repositoryRoot, "target.txt"); got != "tool change\n" {
		t.Fatalf("target after mutation = %q", got)
	}
}

// The user's own staged work is unrelated dirt, which the transaction contract allows.
// Checking the whole index after a rollback turned a complete rollback into a
// committed-state risk purely because someone else had a file staged.
func TestUnrelatedStagedWorkDoesNotBreakRollback(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	writeFile(t, repositoryRoot, "unrelated.txt", "staged by the user\n")
	runFixtureGit(t, repositoryRoot, "add", "unrelated.txt")
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"tracked.txt"},
	}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordTouched("tracked.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "tracked.txt", "mutated\n")
		return errors.New("forced mutation failure")
	})
	if resultmodel.ExitCode(result.Outcome) != 3 || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("unrelated staged work broke a complete rollback: result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "tracked.txt"); got != "initial\n" {
		t.Fatalf("tracked file after rollback = %q", got)
	}
	if got := readFile(t, repositoryRoot, "unrelated.txt"); got != "staged by the user\n" {
		t.Fatalf("unrelated staged file changed: %q", got)
	}
}

func TestPublicTargetPreflightReportsOnlyTheDirtyExactGroup(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "first.txt", "initial\n")
	writeFile(t, repositoryRoot, "second.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	writeFile(t, repositoryRoot, "first.txt", "dirty\n")
	dirty := PreflightTargets(context.Background(), repositoryRoot, []string{"first.txt"}, false)
	clean := PreflightTargets(context.Background(), repositoryRoot, []string{"second.txt"}, false)
	if dirty.Failure == nil || dirty.Failure.Kind != FailureDirtyTarget {
		t.Fatalf("dirty preflight = %#v", dirty)
	}
	if clean.Failure != nil {
		t.Fatalf("clean preflight = %#v", clean)
	}
}

func TestPublicTargetPreflightPrioritizesCommitGuardOverUntrackedTarget(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "initial\n")
	commitAll(t, repositoryRoot, "initial")
	writeFile(t, repositoryRoot, "scratch.txt", "untracked\n")
	writeFile(t, repositoryRoot, "tracked.txt", "staged\n")
	runFixtureGit(t, repositoryRoot, "add", "tracked.txt")

	preflight := PreflightTargets(context.Background(), repositoryRoot, []string{"scratch.txt"}, true)
	if preflight.Failure == nil || preflight.Failure.Kind != FailureDirtyIndex {
		t.Fatalf("commit preflight = %#v", preflight)
	}
}

func TestRollbackRemovesOnlyRecordedCreatedDirectoriesDeepestFirst(t *testing.T) {
	repositoryRoot := newRepository(t)
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:        repositoryRoot,
		TargetPaths:           []string{"new/tree/file.txt"},
		CreatedDirectoryPaths: []string{"new", "new/tree"},
	}, func(recorder *MutationRecorder) error {
		if err := os.Mkdir(filepath.Join(repositoryRoot, "new"), 0o755); err != nil {
			return err
		}
		if err := recorder.RecordCreatedDirectory("new"); err != nil {
			return err
		}
		if err := os.Mkdir(filepath.Join(repositoryRoot, "new", "tree"), 0o755); err != nil {
			return err
		}
		if err := recorder.RecordCreatedDirectory("new/tree"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "new/tree/file.txt", "created\n")
		if err := recorder.RecordCreated("new/tree/file.txt"); err != nil {
			return err
		}
		return errors.New("forced failure")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("result = %#v", result)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "new")); !os.IsNotExist(err) {
		t.Fatalf("created directory remains: %v", err)
	}
}

func newRepository(t *testing.T) string {
	t.Helper()
	// Fixtures measure exactly what git writes to each stream, so an ambient global or
	// system config must not be able to add or suppress a warning.
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	repositoryRoot := t.TempDir()
	runFixtureGit(t, repositoryRoot, "init", "-q")
	runFixtureGit(t, repositoryRoot, "config", "user.name", "Do Work Test")
	runFixtureGit(t, repositoryRoot, "config", "user.email", "do-work@example.invalid")
	return repositoryRoot
}

func commitAll(t *testing.T, repositoryRoot, message string) {
	t.Helper()
	runFixtureGit(t, repositoryRoot, "add", "-A")
	runFixtureGit(t, repositoryRoot, "commit", "-q", "-m", message)
}

func runFixtureGit(t *testing.T, repositoryRoot string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repositoryRoot}, args...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func writeFile(t *testing.T, repositoryRoot, relativePath, content string) {
	t.Helper()
	absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolutePath, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, repositoryRoot, relativePath string) string {
	t.Helper()
	return readPath(t, filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)))
}

func readPath(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func commitPaths(t *testing.T, repositoryRoot, commitSHA string) []string {
	t.Helper()
	output := runFixtureGit(t, repositoryRoot, "diff-tree", "--no-commit-id", "--name-only", "-r", commitSHA)
	paths := strings.Fields(output)
	sort.Strings(paths)
	return paths
}

// REQ-406 built the committing path but registered no command, so nothing observed a
// SUCCESSFUL --commit end to end. This drives a real repository: the commit must land, hold
// exactly the declared targets, leave an empty index, and report a revert command.
func TestSuccessfulCommitLandsExactlyTheDeclaredTargets(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "original\n")
	writeFile(t, repositoryRoot, "untouched.txt", "leave me\n")
	commitAll(t, repositoryRoot, "seed")
	headBeforeCommit := runFixtureGit(t, repositoryRoot, "rev-parse", "HEAD")

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"tracked.txt", "created.txt"},
		Commit:         true,
		CommitMessage:  "exact-path commit fixture",
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "tracked.txt", "updated\n")
		if err := recorder.RecordTouched("tracked.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created.txt", "brand new\n")
		return recorder.RecordCreated("created.txt")
	})

	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %q, failure = %#v", result.Outcome, result.Failure)
	}
	if result.CommitSHA == "" || result.CommitSHA == headBeforeCommit {
		t.Fatalf("commit SHA = %q, want a new commit", result.CommitSHA)
	}
	if want := []string{"created.txt", "tracked.txt"}; !equalStrings(commitPaths(t, repositoryRoot, result.CommitSHA), want) {
		t.Errorf("committed paths = %v, want %v", commitPaths(t, repositoryRoot, result.CommitSHA), want)
	}
	if len(result.RevertArgv) != 3 || result.RevertArgv[1] != "revert" || result.RevertArgv[2] != result.CommitSHA {
		t.Errorf("revert argv = %v, want git revert %s", result.RevertArgv, result.CommitSHA)
	}
	if result.Rollback.Status != resultmodel.RollbackNotNeeded {
		t.Errorf("rollback status = %q, want %q", result.Rollback.Status, resultmodel.RollbackNotNeeded)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--porcelain"); status != "" {
		t.Errorf("worktree is not clean after a successful commit: %q", status)
	}
	if readFile(t, repositoryRoot, "untouched.txt") != "leave me\n" {
		t.Errorf("an undeclared path was changed by the commit")
	}
	commandResult := BuildCommandResult("apply", result)
	if len(commandResult.Changes) != 2 {
		t.Fatalf("changes = %#v, want both declared targets", commandResult.Changes)
	}
	for _, change := range commandResult.Changes {
		if change.Detail != "committed in "+result.CommitSHA {
			t.Errorf("change %q detail = %q, want it to name the commit", change.Path, change.Detail)
		}
	}
}

// commit_failed had a remediation template but no behavioural test. A commit hook that
// refuses makes git commit fail for real, so the transaction must roll back every declared
// target and report the kind rather than a generic mutation failure.
func TestRefusedCommitRollsBackAndReportsCommitFailed(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "original\n")
	commitAll(t, repositoryRoot, "seed")
	hooksDirectory := runFixtureGit(t, repositoryRoot, "rev-parse", "--git-path", "hooks")
	if !filepath.IsAbs(hooksDirectory) {
		hooksDirectory = filepath.Join(repositoryRoot, hooksDirectory)
	}
	if err := os.MkdirAll(hooksDirectory, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hooksDirectory, "pre-commit"),
		[]byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"tracked.txt", "created.txt"},
		Commit:         true,
		CommitMessage:  "this commit is refused by a hook",
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "tracked.txt", "updated\n")
		if err := recorder.RecordTouched("tracked.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created.txt", "brand new\n")
		return recorder.RecordCreated("created.txt")
	})

	if result.Outcome != resultmodel.OutcomeRolledBack {
		t.Fatalf("outcome = %q, want %q (failure %#v)", result.Outcome, resultmodel.OutcomeRolledBack, result.Failure)
	}
	if result.Failure == nil || result.Failure.Kind != FailureCommit {
		t.Fatalf("failure = %#v, want kind %q", result.Failure, FailureCommit)
	}
	if result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("rollback status = %q, errors %v", result.Rollback.Status, result.Rollback.Errors)
	}
	if readFile(t, repositoryRoot, "tracked.txt") != "original\n" {
		t.Errorf("a refused commit left the tracked target modified")
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "created.txt")); !os.IsNotExist(err) {
		t.Errorf("a refused commit left the created target behind")
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--porcelain"); status != "" {
		t.Errorf("worktree is not clean after rollback: %q", status)
	}
	finding := BuildCommandResult("apply", result).Findings[0]
	if finding.Code != FindingCode(FailureCommit) {
		t.Errorf("finding code = %q, want %q", finding.Code, FindingCode(FailureCommit))
	}
}

func TestRemediationTrackedRollbackPreservesConcurrentReplacement(t *testing.T) {
	repositoryRoot := newRepository(t)
	target := filepath.Join(repositoryRoot, "tracked.txt")
	if err := os.WriteFile(target, []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runFixtureGit(t, repositoryRoot, "add", "tracked.txt")
	runFixtureGit(t, repositoryRoot, "commit", "-m", "baseline")
	hooksDirectory := runFixtureGit(t, repositoryRoot, "rev-parse", "--git-path", "hooks")
	if !filepath.IsAbs(hooksDirectory) {
		hooksDirectory = filepath.Join(repositoryRoot, strings.TrimSpace(hooksDirectory))
	}
	if err := os.MkdirAll(strings.TrimSpace(hooksDirectory), 0o755); err != nil {
		t.Fatal(err)
	}
	hook := "#!/bin/sh\nprintf 'second writer\\n' > tracked.txt\nexit 1\n"
	if err := os.WriteFile(filepath.Join(strings.TrimSpace(hooksDirectory), "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"tracked.txt"}, Commit: true, CommitMessage: "fail",
	}, func(recorder *MutationRecorder) error {
		if err := os.WriteFile(target, []byte("ours\n"), 0o644); err != nil {
			return err
		}
		return recorder.RecordTouched("tracked.txt")
	})
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("result=%+v", result)
	}
	if contents, err := os.ReadFile(target); err != nil || string(contents) != "second writer\n" {
		t.Fatalf("replacement=%q err=%v", contents, err)
	}
}

// A path the mutation created but recorded only as touched used to report success, so the
// result described a creation the transaction never saw. The success path now consults
// state.existed and treats it as an unrecorded mutation.
func TestAnUnrecordedCreationIsRolledBackRatherThanReportedAsSuccess(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "original\n")
	commitAll(t, repositoryRoot, "seed")

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created.txt"},
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "created.txt", "brand new\n")
		return recorder.RecordTouched("created.txt")
	})

	if result.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("an unrecorded creation reported success: %#v", result)
	}
	if result.Failure == nil || result.Failure.Kind != FailureMutation {
		t.Fatalf("failure = %#v, want kind %q", result.Failure, FailureMutation)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "created.txt")); err != nil {
		t.Logf("the unrecorded creation was removed by rollback, which is acceptable")
	}
}

func TestExistingDirtyTargetOptInRestoresExactPreimageAndRefusesStagedInput(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "parent.md", "committed\n")
	commitAll(t, repositoryRoot, "seed")
	dirtyPath := filepath.Join(repositoryRoot, "parent.md")
	if err := os.WriteFile(dirtyPath, []byte("intentional dirty\n"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dirtyPath, 0o750); err != nil {
		t.Fatal(err)
	}
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot:           repositoryRoot,
		TargetPaths:              []string{"parent.md", "created.md"},
		ExistingDirtyTargetPaths: []string{"parent.md"},
	}, func(recorder *MutationRecorder) error {
		if err := os.Remove(dirtyPath); err != nil {
			return err
		}
		if err := recorder.RecordTouched("parent.md"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created.md", "created\n")
		if err := recorder.RecordCreated("created.md"); err != nil {
			return err
		}
		return errors.New("injected after every mutation")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "parent.md"); got != "intentional dirty\n" {
		t.Fatalf("dirty preimage = %q", got)
	}
	if info, err := os.Stat(dirtyPath); err != nil || info.Mode().Perm() != 0o750 {
		t.Fatalf("dirty mode = %v, err=%v", info, err)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "created.md")); !os.IsNotExist(err) {
		t.Fatalf("created target survived rollback: %v", err)
	}

	runFixtureGit(t, repositoryRoot, "add", "parent.md")
	staged := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"parent.md"}, ExistingDirtyTargetPaths: []string{"parent.md"},
	}, func(*MutationRecorder) error { return nil })
	if staged.Outcome != resultmodel.OutcomeRefused || staged.Failure == nil || staged.Failure.Kind != FailureDirtyIndex {
		t.Fatalf("staged dirty opt-in = %#v", staged)
	}
}

func TestDirtyTargetPostimageCommitIsExplicitAndPreservesUnrelatedWork(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "queue.md", "pending before claim\n")
	writeFile(t, repositoryRoot, "unrelated.txt", "committed\n")
	commitAll(t, repositoryRoot, "seed")
	if err := os.Remove(filepath.Join(repositoryRoot, "queue.md")); err != nil {
		t.Fatal(err)
	}
	writeFile(t, repositoryRoot, "unrelated.txt", "committed\nuncommitted implementation\n")

	defaultResult := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"queue.md"}, ExistingDirtyTargetPaths: []string{"queue.md"},
		Commit: true, CommitMessage: "must refuse",
	}, func(*MutationRecorder) error { return nil })
	if defaultResult.Outcome != resultmodel.OutcomeRefused || defaultResult.Failure == nil || defaultResult.Failure.Kind != FailureDirtyTarget {
		t.Fatalf("default dirty commit guard = %#v", defaultResult)
	}

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"queue.md"}, ExistingDirtyTargetPaths: []string{"queue.md"},
		CommitExistingDirtyTargets: true, Commit: true, CommitMessage: "commit recovered postimage",
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "queue.md", "pending after recovery\n")
		return recorder.RecordCreated("queue.md")
	})
	if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA == "" {
		t.Fatalf("dirty postimage commit = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "queue.md"); got != "pending after recovery\n" {
		t.Fatalf("committed postimage = %q", got)
	}
	if got := readFile(t, repositoryRoot, "unrelated.txt"); got != "committed\nuncommitted implementation\n" {
		t.Fatalf("unrelated bytes changed = %q", got)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--porcelain"); status != "M unrelated.txt" {
		t.Fatalf("unexpected post-commit status = %q", status)
	}
	if paths := runFixtureGit(t, repositoryRoot, "show", "--format=", "--name-only", result.CommitSHA); strings.TrimSpace(paths) != "queue.md" {
		t.Fatalf("commit escaped exact recovered target: %q", paths)
	}
}

func TestDirtyDeletedTargetCommitFailureRestoresTheExactDeletedPreimage(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "queue.md", "committed queue bytes\n")
	commitAll(t, repositoryRoot, "seed")
	if err := os.Remove(filepath.Join(repositoryRoot, "queue.md")); err != nil {
		t.Fatal(err)
	}
	hookPath := filepath.Join(repositoryRoot, ".git", "hooks", "pre-commit")
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot, TargetPaths: []string{"queue.md"}, ExistingDirtyTargetPaths: []string{"queue.md"},
		CommitExistingDirtyTargets: true, Commit: true, CommitMessage: "must roll back",
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "queue.md", "recovered queue bytes\n")
		return recorder.RecordCreated("queue.md")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded || result.Failure == nil || result.Failure.Kind != FailureCommit {
		t.Fatalf("commit failure rollback = %#v", result)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "queue.md")); !os.IsNotExist(err) {
		t.Fatalf("rollback did not restore the exact deleted preimage: %v", err)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--porcelain"); status != "D queue.md" {
		t.Fatalf("rollback changed the original dirty deletion: %q", status)
	}
}

// A created path used to be removed by pathname alone: nothing proved the object standing
// there at rollback was the one this invocation published. Deleting and recreating a file in
// the same directory commonly reuses its inode, so inode identity alone is not enough either.
func TestCreatedTargetRollbackPreservesAnotherWritersReplacement(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	createdPath := filepath.Join(repositoryRoot, "created.txt")

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created.txt"},
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "created.txt", "ours\n")
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		if err := os.Remove(createdPath); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created.txt", "second writer\n")
		return errors.New("forced mutation failure")
	})

	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("result = %#v", result)
	}
	if got := readPath(t, createdPath); got != "second writer\n" {
		t.Fatalf("rollback deleted another writer's replacement: %q", got)
	}
	if !strings.Contains(strings.Join(result.Rollback.Errors, "\n"), "created target changed after created-object capture; preserved replacement: created.txt") {
		t.Fatalf("rollback errors = %#v", result.Rollback.Errors)
	}
}

// Acceptance criterion 6: a foreign swap of a created path is caught by the next recorder
// call, so the mutation stops at a mutation point instead of only surfacing at rollback.
func TestCreatedTargetSwapFailsTheNextRecorderCall(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	createdPath := filepath.Join(repositoryRoot, "created.txt")

	var nextRecorderCallError error
	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created.txt", "later.txt"},
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "created.txt", "ours\n")
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		// Another writer publishes a different object under the same name.
		if err := os.Remove(createdPath); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "created.txt", "second writer\n")
		nextRecorderCallError = recorder.RecordTouched("later.txt")
		return nextRecorderCallError
	})

	if nextRecorderCallError == nil || !strings.Contains(nextRecorderCallError.Error(), `created target "created.txt" changed after publication`) {
		t.Fatalf("next recorder call error = %v", nextRecorderCallError)
	}
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("result = %#v", result)
	}
	if got := readPath(t, createdPath); got != "second writer\n" {
		t.Fatalf("rollback deleted another writer's replacement: %q", got)
	}
}

// Our own republication renames over the created name, so the inode changes. The recorder
// re-captures the binding at that mutation, which is why rollback still owns the object.
func TestCreatedTargetRepublishedByRenameIsStillRolledBack(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	createdPath := filepath.Join(repositoryRoot, "created.txt")

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created.txt"},
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "created.txt", "first bytes\n")
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		stagingPath := filepath.Join(repositoryRoot, "created.txt.staging")
		if err := os.WriteFile(stagingPath, []byte("republished bytes\n"), 0o644); err != nil {
			return err
		}
		if err := os.Rename(stagingPath, createdPath); err != nil {
			return err
		}
		if err := recorder.RecordTouched("created.txt"); err != nil {
			return err
		}
		return errors.New("forced mutation failure")
	})

	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("result = %#v", result)
	}
	if joined := strings.Join(result.Rollback.Errors, "\n"); joined != "" {
		t.Fatalf("rollback errors = %q", joined)
	}
	if _, err := os.Stat(createdPath); !os.IsNotExist(err) {
		t.Fatalf("rollback left our own republished creation behind: %v", err)
	}
}

// A transaction that removes its own creation and makes no further recorder call leaves a
// recorded identity pointing at an absent path. That is a completed removal, not a foreign
// replacement, and must not turn a clean rollback into committed_state_risk.
func TestCreatedTargetRemovedByTheTransactionRollsBackCleanly(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "tracked.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	createdPath := filepath.Join(repositoryRoot, "created.txt")

	result := ExecuteTransaction(context.Background(), TransactionOptions{
		RepositoryRoot: repositoryRoot,
		TargetPaths:    []string{"created.txt"},
	}, func(recorder *MutationRecorder) error {
		writeFile(t, repositoryRoot, "created.txt", "ours\n")
		if err := recorder.RecordCreated("created.txt"); err != nil {
			return err
		}
		if err := os.Remove(createdPath); err != nil {
			return err
		}
		return errors.New("forced mutation failure")
	})

	if result.Outcome != resultmodel.OutcomeRolledBack || result.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("result = %#v", result)
	}
	if joined := strings.Join(result.Rollback.Errors, "\n"); joined != "" {
		t.Fatalf("absent created target reported a rollback error: %q", joined)
	}
	if _, err := os.Stat(createdPath); !os.IsNotExist(err) {
		t.Fatalf("absent created target reappeared: %v", err)
	}
	if status := runFixtureGit(t, repositoryRoot, "status", "--porcelain"); status != "" {
		t.Fatalf("rollback left repository state behind: %q", status)
	}
}

func TestCreationIntentPreservesForeignIndexBeforeTransactionStaging(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "seed.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	result := ExecuteTransaction(t.Context(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{"destination.txt"}}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordCreationIntent("destination.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "destination.txt", "foreign\n")
		runFixtureGit(t, repositoryRoot, "add", "--", "destination.txt")
		return os.ErrExist
	})
	if staged := runFixtureGit(t, repositoryRoot, "diff", "--cached", "--name-only"); staged != "destination.txt" {
		t.Errorf("foreign staging removed: %q", staged)
	}
	if contents, err := os.ReadFile(filepath.Join(repositoryRoot, "destination.txt")); err != nil || string(contents) != "foreign\n" {
		t.Errorf("foreign contents changed: %q %v", contents, err)
	}
	if result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Errorf("foreign state must remain unresolved: %+v", result.Rollback)
	}
}

// Sharing one identity record between target kinds let a private file pass that the caller
// never published, so nobody noticed whose bytes stood there.
func TestPrivateTargetChangedWithoutRecordPublishedIsRefused(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "memory/logs/existing.md", "old\n")
	paths := []string{"memory/logs/existing.md", "memory/logs/created.md"}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			result := ExecuteTransaction(t.Context(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{path}, PrivateUntrackedTargetPaths: []string{path}}, func(recorder *MutationRecorder) error {
				writeFile(t, repositoryRoot, path, "new\n")
				if path == paths[0] {
					return recorder.RecordTouched(path)
				}
				return recorder.RecordCreated(path)
			})
			if result.Outcome != resultmodel.OutcomeRisk || result.Failure == nil || !strings.Contains(result.Failure.Reason, "was not identity-recorded") {
				t.Fatalf("result = %#v", result)
			}
			if got := readFile(t, repositoryRoot, path); got != "new\n" {
				t.Fatalf("unrecorded private bytes were not preserved: %q", got)
			}
		})
	}
}

// requeststate, publication and the toolbox commands opt untracked files in. A changed file mode
// alone is no change there; counting it would roll a harmless run back.
func TestModeOnlyChangeOfUntrackedTargetIsNoChange(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "do-work/queue/REQ-001.md", "request\n")
	result := ExecuteTransaction(t.Context(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{"do-work/queue/REQ-001.md"}, ExistingUntrackedTargetPaths: []string{"do-work/queue/REQ-001.md"}}, func(*MutationRecorder) error {
		return os.Chmod(filepath.Join(repositoryRoot, "do-work/queue/REQ-001.md"), 0o600)
	})
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.ChangedPaths) != 0 {
		t.Fatalf("result = %#v", result)
	}
}

// A caller that reports a publication which is not on disk must hear it at once.
func TestRecordPublishedFailsOnAMissingFile(t *testing.T) {
	repositoryRoot := newRepository(t)
	result := ExecuteTransaction(t.Context(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{"memory/logs/created.md"}, PrivateUntrackedTargetPaths: []string{"memory/logs/created.md"}}, func(recorder *MutationRecorder) error {
		return recorder.RecordPublished("memory/logs/created.md")
	})
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Failure == nil || !strings.Contains(result.Failure.Reason, "memory/logs/created.md") {
		t.Fatalf("result = %#v", result)
	}
}

// A path that is only announced belongs to nobody. Adopting whatever stood there at the end of
// the mutation deleted another writer's file and reported a successful rollback.
func TestFailedCommitPreservesForeignFileAtAnAnnouncedPath(t *testing.T) {
	repositoryRoot := newRepository(t)
	writeFile(t, repositoryRoot, "seed.txt", "seed\n")
	commitAll(t, repositoryRoot, "seed")
	writeFile(t, repositoryRoot, ".git/hooks/pre-commit", "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(filepath.Join(repositoryRoot, ".git/hooks/pre-commit"), 0o755); err != nil {
		t.Fatal(err)
	}
	result := ExecuteTransaction(t.Context(), TransactionOptions{RepositoryRoot: repositoryRoot, TargetPaths: []string{"announced.txt"}, Commit: true, CommitMessage: "announced"}, func(recorder *MutationRecorder) error {
		if err := recorder.RecordCreationIntent("announced.txt"); err != nil {
			return err
		}
		writeFile(t, repositoryRoot, "announced.txt", "foreign\n")
		return nil
	})
	if result.Outcome != resultmodel.OutcomeRisk || result.Rollback.Status != resultmodel.RollbackIncomplete {
		t.Fatalf("result = %#v", result)
	}
	if got := readFile(t, repositoryRoot, "announced.txt"); got != "foreign\n" {
		t.Fatalf("foreign bytes = %q", got)
	}
}

func TestParseDirtyTargetsMatchesExactRenamedAndChildPaths(t *testing.T) {
	statusOutput := strings.Join([]string{
		" M do-work/queue/REQ-1.md",
		"R  moved/new.md",
		"moved/old.md",
		"C  copied/dst.md",
		"copied/src.md",
		"?? reports/item.txt",
		"?? reports-other/item.txt",
		"",
	}, "\x00")
	targets := []string{
		"do-work/queue/REQ-1.md",
		"do-work/queue/REQ-2.md",
		"moved/new.md",
		"moved/old.md",
		"copied/dst.md",
		"copied/src.md",
		"reports",
		"reports-clean",
	}
	got := parseDirtyTargets(statusOutput, targets)
	want := map[string]bool{
		"do-work/queue/REQ-1.md": true,
		"moved/new.md":           true,
		"moved/old.md":           true,
		"copied/dst.md":          true,
		"copied/src.md":          true,
		"reports":                true,
	}
	if len(got) != len(want) {
		t.Fatalf("dirty targets = %#v, want %#v", got, want)
	}
	for path, wantDirty := range want {
		if got[path] != wantDirty {
			t.Errorf("dirty[%q] = %v, want %v", path, got[path], wantDirty)
		}
	}
	if empty := parseDirtyTargets("", targets); len(empty) != 0 {
		t.Fatalf("empty status produced %#v", empty)
	}
}
