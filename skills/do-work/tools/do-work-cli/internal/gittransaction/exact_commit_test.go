package gittransaction

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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

// A hook or another session can stage a FILE at an ancestor path of an owned path. Restoring the
// owned entry would evict that staged file from the index, so the resync must leave the index alone
// and report the committed-state risk with the conflicting path named.
func TestOwnedIndexResyncKeepsForeignStagedAncestorFile(t *testing.T) {
	for _, mode := range []string{"transaction", "exact"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "reports/candidate/index.html", "original\n")
			commitAll(t, root, "seed")
			hook := "#!/bin/sh\nrm -rf reports/candidate && printf 'staged file\\n' >reports/candidate && git add -- reports/candidate && printf 'later bytes\\n' >reports/candidate\n"
			if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "post-commit"), []byte(hook), 0o755); err != nil {
				t.Fatal(err)
			}
			targets := []string{"reports/candidate/index.html"}
			var result TransactionResult
			if mode == "exact" {
				writeFile(t, root, "reports/candidate/index.html", "edit\n")
				result = CommitExactPaths(t.Context(), root, targets, "edit", nil)
			} else {
				result = ExecuteTransaction(t.Context(), TransactionOptions{
					RepositoryRoot: root, TargetPaths: targets, Commit: true, CommitMessage: "edit",
				}, func(recorder *MutationRecorder) error {
					writeFile(t, root, "reports/candidate/index.html", "edit\n")
					return recorder.RecordTouched("reports/candidate/index.html")
				})
			}
			if result.Outcome != resultmodel.OutcomeRisk || result.Failure == nil || result.Failure.Kind != FailureCommittedRisk {
				t.Fatalf("conflicting staged ancestor must report committed risk: %+v", result)
			}
			if !strings.Contains(result.Failure.Reason, "reports/candidate") {
				t.Errorf("reason does not name the conflicting path: %q", result.Failure.Reason)
			}
			if result.CommitSHA == "" || result.CommitSHA != runFixtureGit(t, root, "rev-parse", "HEAD") {
				t.Errorf("commit id = %q, want HEAD", result.CommitSHA)
			}
			if got := runFixtureGit(t, root, "show", ":reports/candidate"); got != "staged file" {
				t.Errorf("foreign staged file bytes = %q", got)
			}
			if got := runFixtureGit(t, root, "ls-files", "--stage", "--", "reports"); !strings.HasSuffix(got, "\treports/candidate") {
				t.Errorf("index entries under reports = %q", got)
			}
		})
	}
}

// The commit id comes from git plumbing, so an output encoding that changes the text
// `git commit` prints cannot make a landed commit unidentifiable.
func TestCommitIdSurvivesUTF16LogOutputEncoding(t *testing.T) {
	for _, mode := range []string{"transaction", "exact"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "owned.txt", "original\n")
			commitAll(t, root, "seed")
			runFixtureGit(t, root, "config", "i18n.logOutputEncoding", "UTF-16")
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
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
				t.Fatalf("outcome = %s, commit = %q, want %q, failure = %+v", result.Outcome, result.CommitSHA, head, result.Failure)
			}
		})
	}
}

// The transaction deletes the owned path `reports/candidate`; a hook stages a new file below it.
// The child is foreign: the commit holds no entry for the owned path, so the index step has
// nothing to write for it, and the child must stay staged. (Before REQ-862 a pathspec restore
// would have evicted it; the helper then reported a risk for the path it was about to damage.)
func TestOwnedIndexResyncKeepsForeignEntryBelowDeletedOwnedPath(t *testing.T) {
	for _, mode := range []string{"transaction", "exact"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "reports/candidate", "original\n")
			commitAll(t, root, "seed")
			installHook(t, root, "post-commit", "mkdir -p reports/candidate && printf 'child\\n' >reports/candidate/child && git add -- reports/candidate/child\n")
			result := commitOwnedPath(t, root, mode, "reports/candidate", "", "delete")
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
				t.Fatalf("deleting the owned path must succeed with id %s: %+v", head, result)
			}
			if got := runFixtureGit(t, root, "show", ":reports/candidate/child"); got != "child" {
				t.Errorf("foreign staged child bytes = %q", got)
			}
		})
	}
}

// A path that only shares a name prefix with an owned path, and an ordinary staged file of another
// session, are not conflicts: the formatter repair still runs and leaves both alone.
func TestOwnedIndexResyncIgnoresSiblingPrefixAndUnrelatedStagedFiles(t *testing.T) {
	root := newRepository(t)
	writeFile(t, root, "reports/candidate/index.html", "original\n")
	writeFile(t, root, "reports/candidate2", "sibling\n")
	writeFile(t, root, "other.txt", "other\n")
	commitAll(t, root, "seed")
	writeFile(t, root, "reports/candidate2", "sibling staged\n")
	writeFile(t, root, "other.txt", "other staged\n")
	runFixtureGit(t, root, "add", "reports/candidate2", "other.txt")
	hook := "#!/bin/sh\nprintf 'formatted\\n' >reports/candidate/index.html && git add -- reports/candidate/index.html\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "reports/candidate/index.html", "edit\n")
	result := CommitExactPaths(t.Context(), root, []string{"reports/candidate/index.html"}, "edit", nil)
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %s, failure = %+v", result.Outcome, result.Failure)
	}
	if got := runFixtureGit(t, root, "show", ":reports/candidate2"); got != "sibling staged" {
		t.Errorf("sibling staged bytes = %q", got)
	}
	if got := runFixtureGit(t, root, "show", ":other.txt"); got != "other staged" {
		t.Errorf("unrelated staged bytes = %q", got)
	}
}

// The commit id must be the transaction's own commit. A foreign commit that landed after the
// recorded head, and a hook that rewrites the commit out of HEAD's history, must never make the
// helper name a commit it did not make or a revert target that is no longer in history.
func TestOwnCommitIdIgnoresForeignAndRewrittenCommits(t *testing.T) {
	seed := func(t *testing.T) string {
		root := newRepository(t)
		writeFile(t, root, "owned.txt", "original\n")
		writeFile(t, root, "foreign.txt", "original\n")
		commitAll(t, root, "seed")
		return root
	}
	t.Run("foreign commit between the recorded head and the commit", func(t *testing.T) {
		root := seed(t)
		recorded := runFixtureGit(t, root, "rev-parse", "HEAD")
		writeFile(t, root, "foreign.txt", "other session\n")
		runFixtureGit(t, root, "commit", "-q", "-m", "foreign", "--", "foreign.txt")
		writeFile(t, root, "owned.txt", "edit\n")
		runFixtureGit(t, root, "add", "--", "owned.txt")
		result, err := commitStagedPaths(t.Context(), TransactionResult{RepositoryRoot: root, Outcome: resultmodel.OutcomeSuccess}, []string{"owned.txt"}, "edit", recorded, nil)
		head := runFixtureGit(t, root, "rev-parse", "HEAD")
		if err != nil || result.CommitSHA != head || result.Failure != nil {
			t.Fatalf("own commit not named: err = %v, result = %+v, head = %s", err, result, head)
		}
	})
	// Before 0.344.1 the hook's reset entry, tagged with the helper's action and pointing at the
	// foreign commit, was taken as the own commit, and the foreign commit was named for revert.
	t.Run("foreign commit and a resetting pre-commit hook", func(t *testing.T) {
		root := seed(t)
		recorded := runFixtureGit(t, root, "rev-parse", "HEAD")
		writeFile(t, root, "foreign.txt", "other session\n")
		runFixtureGit(t, root, "commit", "-q", "-m", "foreign", "--", "foreign.txt")
		foreign := runFixtureGit(t, root, "rev-parse", "HEAD")
		installHook(t, root, "pre-commit", "git reset -q --soft HEAD\n")
		writeFile(t, root, "owned.txt", "edit\n")
		runFixtureGit(t, root, "add", "--", "owned.txt")
		result, err := commitStagedPaths(t.Context(), TransactionResult{RepositoryRoot: root, Outcome: resultmodel.OutcomeSuccess}, []string{"owned.txt"}, "edit", recorded, nil)
		head := runFixtureGit(t, root, "rev-parse", "HEAD")
		if err != nil || result.CommitSHA != head || head == foreign || result.Failure != nil {
			t.Fatalf("own commit not named: err = %v, result = %+v, head = %s, foreign = %s", err, result, head, foreign)
		}
	})
	hooks := map[string]string{
		"hook amends the message":  "git -c core.hooksPath=/dev/null commit -q --amend -m rewritten\n",
		"hook resets and replaces": "git -c core.hooksPath=/dev/null reset -q --soft HEAD^ && git -c core.hooksPath=/dev/null commit -q -m replacement -- owned.txt\n",
	}
	for name, body := range hooks {
		t.Run(name, func(t *testing.T) {
			root := seed(t)
			// A post-commit hook that rewrites its own commit must not recurse.
			guard := "#!/bin/sh\n[ -e .git/rewritten ] && exit 0\n: >.git/rewritten\n" + body
			if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "post-commit"), []byte(guard), 0o755); err != nil {
				t.Fatal(err)
			}
			writeFile(t, root, "owned.txt", "edit\n")
			result := CommitExactPaths(t.Context(), root, []string{"owned.txt"}, "edit", nil)
			if result.Outcome != resultmodel.OutcomeRisk || result.CommitSHA != "" || len(result.RevertArgv) != 0 {
				t.Fatalf("rewritten commit must give the unknown-id outcome: %+v", result)
			}
			if result.Failure == nil || !strings.Contains(result.Failure.Reason, "identify") {
				t.Errorf("failure = %+v", result.Failure)
			}
		})
	}
}

// Before 0.344.1 a repository with core.logAllRefUpdates=false and no HEAD reflog got every commit
// reported as unidentified, with no revert command, although the commit landed.
func TestOwnCommitIdWithReflogDisabled(t *testing.T) {
	for _, mode := range []string{"exact", "transaction"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "owned.txt", "before\n")
			commitAll(t, root, "seed")
			runFixtureGit(t, root, "config", "core.logAllRefUpdates", "false")
			if err := os.RemoveAll(filepath.Join(root, ".git", "logs")); err != nil {
				t.Fatal(err)
			}
			result := commitOwnedPath(t, root, mode, "owned.txt", "after\n", "edit")
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
				t.Fatalf("commit not identified: %+v, head = %s", result, head)
			}
		})
	}
}

// A hook that adds a path to the transaction's own commit leaves that commit identified, so the
// caller still gets a revert command for it together with the committed-state risk.
func TestOwnCommitStaysIdentifiedWhenHookAddsAPath(t *testing.T) {
	root := newRepository(t)
	writeFile(t, root, "owned.txt", "original\n")
	writeFile(t, root, "extra.txt", "original\n")
	commitAll(t, root, "seed")
	hook := "#!/bin/sh\nprintf 'hook\\n' >extra.txt && git add -- extra.txt\n"
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "owned.txt", "edit\n")
	result := CommitExactPaths(t.Context(), root, []string{"owned.txt"}, "edit", nil)
	head := runFixtureGit(t, root, "rev-parse", "HEAD")
	if result.Outcome != resultmodel.OutcomeRisk || result.CommitSHA != head || len(result.RevertArgv) != 3 {
		t.Fatalf("hook-added path: %+v", result)
	}
}

// installHook writes an executable hook script into the repository.
func installHook(t *testing.T, root, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, ".git", "hooks", name), []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
}

// commitOwnedPath runs one owned path through the helper named by mode. A non-empty content is
// written first; an empty content deletes the file.
func commitOwnedPath(t *testing.T, root, mode, path, content, message string) TransactionResult {
	t.Helper()
	return commitOwnedPaths(t, root, mode, []string{path}, func() {
		if content == "" {
			if err := os.Remove(filepath.Join(root, path)); err != nil {
				t.Fatal(err)
			}
			return
		}
		writeFile(t, root, path, content)
	}, message)
}

// commitOwnedPaths runs several owned paths through the helper named by mode; change edits the worktree.
func commitOwnedPaths(t *testing.T, root, mode string, paths []string, change func(), message string) TransactionResult {
	t.Helper()
	if mode == "exact" {
		change()
		return CommitExactPaths(t.Context(), root, paths, message, nil)
	}
	return ExecuteTransaction(t.Context(), TransactionOptions{
		RepositoryRoot: root, TargetPaths: paths, Commit: true, CommitMessage: message,
	}, func(recorder *MutationRecorder) error {
		change()
		for _, path := range paths {
			if err := recorder.RecordTouched(path); err != nil {
				return err
			}
		}
		return nil
	})
}

// A post-commit hook stages an entry below the owned file that `git diff --cached` never lists: an
// intent-to-add file, or a submodule. The index step must not evict it, and must say so.
func TestOwnedIndexKeepsForeignEntryBelowOwnedFile(t *testing.T) {
	hooks := map[string]string{
		"intent-to-add": "rm -f reports/candidate && mkdir -p reports/candidate && printf 'c\\n' >reports/candidate/child && git add -N -- reports/candidate/child\n",
		"submodule":     "rm -f reports/candidate && git update-index --force-remove -- reports/candidate && git update-index --add --cacheinfo 160000,$(git rev-parse HEAD),reports/candidate/child\n",
	}
	for name, body := range hooks {
		for _, mode := range []string{"transaction", "exact"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				root := newRepository(t)
				writeFile(t, root, "reports/candidate", "original\n")
				commitAll(t, root, "seed")
				installHook(t, root, "post-commit", body)
				result := commitOwnedPath(t, root, mode, "reports/candidate", "edit\n", "edit")
				if result.Outcome != resultmodel.OutcomeRisk || result.Failure == nil || result.Failure.Kind != FailureCommittedRisk {
					t.Fatalf("foreign entry below the owned file must report committed risk: %+v", result)
				}
				if !strings.Contains(result.Failure.Reason, "reports/candidate") {
					t.Errorf("reason does not name the path: %q", result.Failure.Reason)
				}
				if result.CommitSHA != runFixtureGit(t, root, "rev-parse", "HEAD") {
					t.Errorf("commit id = %q, want HEAD", result.CommitSHA)
				}
				if got := runFixtureGit(t, root, "ls-files", "--stage", "--", "reports/candidate/child"); got == "" {
					t.Error("foreign entry below the owned file was evicted from the index")
				}
			})
		}
	}
}

// Git's own message handling must not hide the commit: a commit-msg sign-off, a prepare-commit-msg
// prefix, and the cleanup of blank-line runs and trailing spaces all change the stored message.
func TestCommitIdSurvivesMessageRewrites(t *testing.T) {
	cases := []struct{ name, hook, body, message string }{
		{"commit-msg sign-off", "commit-msg", "printf 'Signed-off-by: A Tester <a@example.invalid>\\n' >>\"$1\"\n", "edit"},
		{"prepare-commit-msg prefix", "prepare-commit-msg", "{ printf 'ISSUE-1 '; cat \"$1\"; } >\"$1.new\" && mv \"$1.new\" \"$1\"\n", "edit"},
		{"git message cleanup", "", "", "title  \n\n\n\nbody with trailing spaces   \n\n\n\nlast é line\n\n"},
	}
	for _, testCase := range cases {
		for _, mode := range []string{"transaction", "exact"} {
			t.Run(testCase.name+"/"+mode, func(t *testing.T) {
				root := newRepository(t)
				writeFile(t, root, "owned.txt", "original\n")
				commitAll(t, root, "seed")
				if testCase.hook != "" {
					installHook(t, root, testCase.hook, testCase.body)
				}
				result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", testCase.message)
				head := runFixtureGit(t, root, "rev-parse", "HEAD")
				if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
					t.Fatalf("outcome = %s, commit = %q, want %q, failure = %+v", result.Outcome, result.CommitSHA, head, result.Failure)
				}
			})
		}
	}
}

// Another session commits the same path with the same message after the helper read HEAD and
// before its own commit, and a sign-off hook makes the own message differ. The foreign commit must
// never be the revert target. A same-message commit made by a hook after the own commit must not be
// named either. Both go through both public helpers.
func TestOwnCommitIdSurvivesSameMessageForeignCommit(t *testing.T) {
	setup := func(t *testing.T) string {
		root := newRepository(t)
		writeFile(t, root, "owned.txt", "original\n")
		commitAll(t, root, "seed")
		installHook(t, root, "commit-msg", "printf 'Signed-off-by: A Tester <a@example.invalid>\\n' >>\"$1\"\n")
		return root
	}
	for _, mode := range []string{"transaction", "exact"} {
		t.Run("between the head read and the own commit/"+mode, func(t *testing.T) {
			root := setup(t)
			// A stand-in git: just before the helper's own `commit --only`, another session lands a
			// same-path, same-message commit (plumbing only, so no hook runs and the worktree is untouched).
			realGit, err := exec.LookPath("git")
			if err != nil {
				t.Fatal(err)
			}
			shimDir := t.TempDir()
			shim := "#!/bin/sh\ncase \"$*\" in *\" commit --only \"*)\n" +
				"  if mkdir \"$SHIM_MARK\" 2>/dev/null; then\n" +
				"    cd \"$SHIM_ROOT\" && export GIT_INDEX_FILE=\"$SHIM_MARK/index\"\n" +
				"    \"$REAL_GIT\" read-tree HEAD && \"$REAL_GIT\" update-index --add --cacheinfo 100644,$(printf 'other session\\n' | \"$REAL_GIT\" hash-object -w --stdin),owned.txt &&\n" +
				"    \"$REAL_GIT\" update-ref HEAD $(\"$REAL_GIT\" commit-tree -p HEAD -m edit $(\"$REAL_GIT\" write-tree))\n" +
				"    unset GIT_INDEX_FILE\n" +
				"  fi;;\nesac\nexec \"$REAL_GIT\" \"$@\"\n"
			if err := os.WriteFile(filepath.Join(shimDir, "git"), []byte(shim), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("REAL_GIT", realGit)
			t.Setenv("SHIM_ROOT", root)
			t.Setenv("SHIM_MARK", filepath.Join(t.TempDir(), "landed"))
			t.Setenv("PATH", shimDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			seedHead := runFixtureGit(t, root, "rev-parse", "HEAD")
			result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", "edit")
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			foreign := runFixtureGit(t, root, "rev-parse", "HEAD^")
			if foreign == seedHead || runFixtureGit(t, root, "log", "-1", "--format=%s", foreign) != "edit" {
				t.Fatalf("the stand-in git did not land the foreign commit: HEAD^ = %s, seed = %s", foreign, seedHead)
			}
			if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head || result.CommitSHA == foreign {
				t.Fatalf("own commit not named: result = %+v, head = %s, foreign = %s", result, head, foreign)
			}
		})
		t.Run("after the own commit/"+mode, func(t *testing.T) {
			root := setup(t)
			installHook(t, root, "post-commit", "[ -e .git/hooked ] && exit 0\n: >.git/hooked\nprintf 'later\\n' >owned.txt && git commit -q --no-verify -m edit -- owned.txt\n")
			result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", "edit")
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			own := runFixtureGit(t, root, "rev-parse", "HEAD^")
			if result.Outcome != resultmodel.OutcomeRisk || result.CommitSHA != own || result.CommitSHA == head {
				t.Fatalf("own commit not named after a later commit: result = %+v, own = %s, head = %s", result, own, head)
			}
		})
	}
}

// A formatter hook that resets the index before it re-stages writes its own HEAD reflog entry under
// the inherited action. That entry points at the commit that was already HEAD, so it must never be
// taken for the new commit: the revert target would be the parent.
func TestFormatterHookReflogEntryIsNotTheOwnCommit(t *testing.T) {
	hooks := map[string]string{
		"reset":            "git reset -q HEAD && git add -- owned.txt\n",
		"stash keep-index": "unset GIT_LITERAL_PATHSPECS && git stash push -q --keep-index && git stash pop -q\n",
		"reset twice":      "git reset -q HEAD && git reset -q HEAD && git add -- owned.txt\n",
	}
	for name, body := range hooks {
		for _, mode := range []string{"transaction", "exact"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				root := newRepository(t)
				writeFile(t, root, "owned.txt", "original\n")
				commitAll(t, root, "seed")
				installHook(t, root, "pre-commit", body)
				parent := runFixtureGit(t, root, "rev-parse", "HEAD")
				result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", "edit")
				head := runFixtureGit(t, root, "rev-parse", "HEAD")
				if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head || result.CommitSHA == parent {
					t.Fatalf("own commit not named: result = %+v, failure = %+v, head = %s, parent = %s", result, result.Failure, head, parent)
				}
				if got := strings.Join(result.RevertArgv, " "); got != "git revert "+head {
					t.Errorf("revert argv = %q, want a revert of %s", got, head)
				}
			})
		}
	}
}

// One owned path was deleted and a hook staged a snapshot for it (the index step wants to remove
// that entry); another owned path is refused because of a foreign entry below it. The refusal must
// leave the whole index as it was: the snapshot exists only in the index and must survive.
func TestRefusedIndexStepLeavesWholeIndexUntouched(t *testing.T) {
	for _, mode := range []string{"transaction", "exact"} {
		t.Run(mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "gone.txt", "original\n")
			writeFile(t, root, "reports/candidate", "original\n")
			commitAll(t, root, "seed")
			installHook(t, root, "post-commit", "printf 'snapshot\\n' >gone.txt && git add -- gone.txt\n"+
				"rm -f reports/candidate && mkdir -p reports/candidate && printf 'c\\n' >reports/candidate/child && git add -N -- reports/candidate/child\n")
			result := commitOwnedPaths(t, root, mode, []string{"gone.txt", "reports/candidate"}, func() {
				if err := os.Remove(filepath.Join(root, "gone.txt")); err != nil {
					t.Fatal(err)
				}
				writeFile(t, root, "reports/candidate", "edit\n")
			}, "edit")
			if result.Outcome != resultmodel.OutcomeRisk || result.Failure == nil || result.Failure.Kind != FailureCommittedRisk {
				t.Fatalf("refused index step must report committed risk: %+v", result)
			}
			if got := runFixtureGit(t, root, "show", ":gone.txt"); got != "snapshot" {
				t.Errorf("staged snapshot of the deleted owned path = %q, want it kept", got)
			}
			if got := runFixtureGit(t, root, "ls-files", "--stage", "--", "reports/candidate/child"); got == "" {
				t.Error("foreign entry below the owned file was evicted from the index")
			}
		})
	}
}

// A root commit and a detached HEAD write their reflog entries differently from a branch commit,
// so each gets its own proof that the id is still found.
func TestCommitIdOnRootCommitAndDetachedHead(t *testing.T) {
	t.Run("root commit", func(t *testing.T) {
		root := newRepository(t)
		result := ExecuteTransaction(t.Context(), TransactionOptions{
			RepositoryRoot: root, TargetPaths: []string{"first.txt"}, Commit: true, CommitMessage: "first",
		}, func(recorder *MutationRecorder) error {
			writeFile(t, root, "first.txt", "first\n")
			return recorder.RecordCreated("first.txt")
		})
		head := runFixtureGit(t, root, "rev-parse", "HEAD")
		if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
			t.Fatalf("outcome = %s, commit = %q, want %q, failure = %+v", result.Outcome, result.CommitSHA, head, result.Failure)
		}
	})
	for _, mode := range []string{"transaction", "exact"} {
		t.Run("detached HEAD/"+mode, func(t *testing.T) {
			root := newRepository(t)
			writeFile(t, root, "owned.txt", "original\n")
			commitAll(t, root, "seed")
			runFixtureGit(t, root, "checkout", "-q", "--detach")
			result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", "edit")
			head := runFixtureGit(t, root, "rev-parse", "HEAD")
			if result.Outcome != resultmodel.OutcomeSuccess || result.CommitSHA != head {
				t.Fatalf("outcome = %s, commit = %q, want %q, failure = %+v", result.Outcome, result.CommitSHA, head, result.Failure)
			}
		})
	}
}

// A formatter hook can change the file mode or turn the file into a symlink. The index step copies
// the committed mode and object verbatim, and never touches the worktree.
func TestFormatterHookKeepsCommittedModeInIndex(t *testing.T) {
	hooks := map[string]struct{ body, mode string }{
		"executable": {"chmod +x owned.txt && git add -- owned.txt\n", "100755"},
		"symlink":    {"rm owned.txt && ln -s target.txt owned.txt && git add -- owned.txt\n", "120000"},
	}
	for name, hook := range hooks {
		for _, mode := range []string{"transaction", "exact"} {
			t.Run(name+"/"+mode, func(t *testing.T) {
				root := newRepository(t)
				writeFile(t, root, "owned.txt", "original\n")
				writeFile(t, root, "target.txt", "target\n")
				commitAll(t, root, "seed")
				installHook(t, root, "pre-commit", hook.body)
				result := commitOwnedPath(t, root, mode, "owned.txt", "edit\n", "edit")
				if result.Outcome != resultmodel.OutcomeSuccess {
					t.Fatalf("outcome = %s, failure = %+v", result.Outcome, result.Failure)
				}
				committed := runFixtureGit(t, root, "ls-tree", "HEAD", "--", "owned.txt")
				staged := runFixtureGit(t, root, "ls-files", "--stage", "--", "owned.txt")
				if !strings.HasPrefix(committed, hook.mode+" ") || strings.Fields(committed)[2] != strings.Fields(staged)[1] || strings.Fields(staged)[0] != hook.mode {
					t.Errorf("committed %q, staged %q: index must hold the committed mode and object", committed, staged)
				}
			})
		}
	}
}
