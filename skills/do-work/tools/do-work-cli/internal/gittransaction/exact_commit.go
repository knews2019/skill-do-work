package gittransaction

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// CommitExactPaths commits the current changes at an explicit path allowlist.
// It is intentionally separate from ExecuteTransaction: the caller already
// owns the worktree mutations and needs Git to commit them without treating
// those bytes as a fresh transaction target. Rollback unstages these paths, so they must
// have no staged changes at entry.
func CommitExactPaths(ctx context.Context, repositoryRoot string, paths []string, message string, postCommitVerify func(context.Context, string) error) TransactionResult {
	result := TransactionResult{
		Outcome:  resultmodel.OutcomeSuccess,
		Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded, Actions: []string{}, Errors: []string{}},
	}
	resolvedRoot, err := resolveRepositoryRoot(ctx, repositoryRoot)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, repositoryRootFailureKind(err), err.Error())
	}
	result.RepositoryRoot = resolvedRoot
	normalizedPaths, err := normalizeTargetPaths(paths)
	if err != nil || len(normalizedPaths) == 0 {
		if err == nil {
			err = errors.New("at least one exact commit path is required")
		}
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error())
	}
	if strings.TrimSpace(message) == "" {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "an exact-path commit requires a non-empty message")
	}
	empty, err := indexIsEmpty(ctx, resolvedRoot, normalizedPaths...)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error())
	}
	if !empty {
		return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyIndex, "an exact commit path already has staged changes", normalizedPaths...)
	}

	dirtySet, statusError := dirtyTargets(ctx, resolvedRoot, normalizedPaths)
	if statusError != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, statusError.Error(), normalizedPaths...)
	}
	dirtyPaths := make([]string, 0, len(normalizedPaths))
	for _, path := range normalizedPaths {
		if dirtySet[path] {
			dirtyPaths = append(dirtyPaths, path)
		}
	}
	if len(dirtyPaths) == 0 {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "none of the exact commit paths has a pending change", normalizedPaths...)
	}
	if _, err := runGit(ctx, resolvedRoot, append([]string{"add", "-A", "--"}, dirtyPaths...)...); err != nil {
		unstageExactPaths(ctx, resolvedRoot, dirtyPaths)
		return rolledBackExactCommit(result, FailureCommit, err, dirtyPaths)
	}
	beforeCommit, err := runGit(ctx, resolvedRoot, "rev-parse", "HEAD")
	if err != nil {
		unstageExactPaths(ctx, resolvedRoot, dirtyPaths)
		return rolledBackExactCommit(result, FailureCommit, err, dirtyPaths)
	}
	result, err = commitStagedPaths(ctx, result, dirtyPaths, message, strings.TrimSpace(beforeCommit), postCommitVerify)
	if err != nil {
		unstageExactPaths(ctx, resolvedRoot, dirtyPaths)
		return rolledBackExactCommit(result, FailureCommit, err, dirtyPaths)
	}
	if result.Failure != nil {
		return result
	}
	result.ChangedPaths = append([]string(nil), dirtyPaths...)
	return result
}

// The transaction's own commit is the OLDEST HEAD reflog entry under its unique GIT_REFLOG_ACTION
// that points at a commit that did not exist before the call: not headBefore and not reachable
// from it. A hook inherits the action, so a formatter's `git reset` or `git stash` writes an entry
// of its own, but it points at the commit that was already HEAD, so it repeats the id of the entry
// just before it. That also holds when another session committed after headBefore was read: the
// hook's entry repeats that foreign commit, and a commit never repeats its predecessor's id. Git
// writes the commit's entry before any post-commit hook runs, a hook's own later commits come
// after it, and another session's commits carry another action. The message, the printed summary
// and the shape of history are never read, so message hooks, message cleanup and an output
// encoding cannot hide the commit. The result is named for revert only while it is still in HEAD's
// history. An unreadable or missing entry (reflog expired) or a rewritten-away commit returns "".
// commitStagedPaths forces the reflog on for its commit, so a repository that disables it still
// records the entry.
func ownCommitID(ctx context.Context, root, reflogAction, headBefore, headAfter string) string {
	ctx = context.WithoutCancel(ctx)
	reflog, err := runGit(ctx, root, "log", "-g", "--encoding=UTF-8", "--format=%H%x00%P%x00%gs", "HEAD", "--")
	if err != nil || headAfter == "" {
		return ""
	}
	entries := strings.Split(reflog, "\n")
	previousID := ""
	for index := len(entries) - 1; index >= 0; index-- {
		parts := strings.SplitN(strings.TrimRight(entries[index], "\r"), "\x00", 3)
		if len(parts) != 3 {
			continue
		}
		id, parents, subject := parts[0], parts[1], parts[2]
		repeatsPrevious := id == previousID
		previousID = id
		if repeatsPrevious || !strings.HasPrefix(subject, reflogAction+":") {
			continue
		}
		// A direct child of headBefore cannot be its ancestor in Git's commit DAG.
		if headBefore != "" && !slices.Contains(strings.Fields(parents), headBefore) {
			if _, err := runGit(ctx, root, "merge-base", "--is-ancestor", id, headBefore); err == nil {
				continue
			}
		}
		if id != headAfter {
			if _, err := runGit(ctx, root, "merge-base", "--is-ancestor", id, headAfter); err != nil {
				return ""
			}
		}
		return id
	}
	return ""
}

// Only a failure before a commit could have landed returns an error to roll back.
func commitStagedPaths(ctx context.Context, result TransactionResult, paths []string, message, headBefore string, verify func(context.Context, string) error) (TransactionResult, error) {
	root := result.RepositoryRoot
	reflogAction := "do-work-commit-" + rand.Text()
	// Without a HEAD reflog the commit could not be found, so this one commit always writes one.
	args := append([]string{"-c", "core.logAllRefUpdates=true", "commit", "--only", "-m", message, "--"}, paths...)
	_, err := runGitWithEnvironment(ctx, root, []string{"GIT_REFLOG_ACTION=" + reflogAction}, args...)
	headAfter := currentHeadDespiteCancellation(ctx, root)
	if err != nil {
		if headAfter != headBefore {
			return committedRisk(result, "Git reported a commit failure after HEAD changed. The transaction could not identify its commit.", ""), nil
		}
		return result, err
	}
	sha := ownCommitID(ctx, root, reflogAction, headBefore, headAfter)
	if sha == "" {
		return committedRisk(result, "Git committed the changes but the transaction could not identify its commit.", ""), nil
	}
	if headAfter != sha {
		return committedRisk(result, "HEAD changed after the transaction committed", sha), nil
	}
	committed, err := committedPaths(ctx, root, sha)
	if err != nil {
		return committedRisk(result, err.Error(), sha), nil
	}
	if !equalStrings(committed, paths) {
		return committedRisk(result, fmt.Sprintf("committed paths %q do not match exact paths %q", committed, paths), sha), nil
	}
	if err := syncOwnedIndexEntries(ctx, root, sha, paths); err != nil {
		return committedRisk(result, err.Error(), sha), nil
	}
	if verify != nil {
		if err := verify(ctx, sha); err != nil {
			return committedRisk(result, err.Error(), sha), nil
		}
	}
	result.CommitSHA = sha
	result.RevertArgv = []string{"git", "revert", sha}
	return result, nil
}

// A formatter hook can update the partial commit's temporary index while the real index retains
// the pre-hook bytes. Each owned path whose index entry differs from the committed one gets exactly
// the committed entry (or loses its entry when the commit has none); no other path is named to
// git, and the worktree is never touched. `update-index --add` without `--replace` refuses an
// entry that conflicts with one at an ancestor or descendant path, so a foreign entry (a staged
// file above, an intent-to-add or submodule entry below) cannot be evicted. One invocation carries
// every removal and addition and git writes the index only when all of them applied, so a refusal
// leaves the index byte-identical. Removals come first (git applies options in order, and a removed
// entry frees its place for an addition); `./` keeps a path that starts with `-` from reading as
// an option.
// `--force-remove` drops only the exact path it is given.
func syncOwnedIndexEntries(ctx context.Context, root, sha string, paths []string) error {
	// Fast path: when no pre-commit hook rewrote committed bytes or modes, the index already
	// matches the committed tree at every owned path, saving one ls-tree/ls-files pair.
	diffArgs := append([]string{"-C", root, "--literal-pathspecs", "diff-index", "--cached", "--quiet", "--exit-code", sha, "--"}, paths...)
	diffCommand := exec.CommandContext(ctx, "git", diffArgs...)
	configureCancellableProcessGroup(diffCommand)
	if diffCommand.Run() == nil {
		return nil
	}
	committedListing, err := runGit(ctx, root, append([]string{"ls-tree", "-r", "-z", sha, "--"}, paths...)...)
	if err != nil {
		return err
	}
	stagedListing, err := runGit(ctx, root, append([]string{"ls-files", "-s", "-z", "--"}, paths...)...)
	if err != nil {
		return err
	}
	committed := entriesByPath(committedListing, 2)
	staged := entriesByPath(stagedListing, 1)
	var removals, additions []string
	for _, path := range paths {
		switch entry, inCommit := committed[path]; {
		case inCommit && staged[path] != entry:
			additions = append(additions, "--cacheinfo", entry+","+path)
		case !inCommit && staged[path] != "":
			removals = append(removals, "./"+path)
		}
	}
	if len(removals) == 0 && len(additions) == 0 {
		return nil
	}
	if currentHeadDespiteCancellation(ctx, root) != sha {
		return errors.New("HEAD changed before the committed index entries could be written")
	}
	args := []string{"update-index", "--add"}
	if len(removals) > 0 {
		args = append(args, "--force-remove")
		args = append(args, removals...)
	}
	if _, err := runGit(ctx, root, append(args, additions...)...); err != nil {
		return fmt.Errorf("the index entries of the owned paths could not be brought in line with the commit; git refuses to replace an entry of another path, and the index was left exactly as it was: %w", err)
	}
	return nil
}

// entriesByPath reads `ls-tree -r -z` (objectField 2) or `ls-files -s -z` (objectField 1) output
// into path -> "mode,object", the form `update-index --cacheinfo` takes before its path.
func entriesByPath(listing string, objectField int) map[string]string {
	entries := map[string]string{}
	for _, record := range strings.Split(listing, "\x00") {
		fields, path, found := strings.Cut(record, "\t")
		if parts := strings.Fields(fields); found && len(parts) > objectField {
			entries[path] = parts[0] + "," + parts[objectField]
		}
	}
	return entries
}

func unstageExactPaths(ctx context.Context, repositoryRoot string, paths []string) {
	_, _ = runGit(ctx, repositoryRoot, append([]string{"restore", "--staged", "--"}, paths...)...)
}

func rolledBackExactCommit(result TransactionResult, kind FailureKind, err error, paths []string) TransactionResult {
	result.Outcome = resultmodel.OutcomeRolledBack
	result.Failure = &TransactionFailure{Kind: kind, Reason: err.Error(), Paths: append([]string(nil), paths...)}
	result.Rollback = resultmodel.RollbackResult{Status: resultmodel.RollbackSucceeded, Actions: []string{"restored the exact paths to the pre-commit index state"}, Errors: []string{}}
	return result
}
