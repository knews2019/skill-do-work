package gittransaction

import (
	"context"
	"errors"
	"fmt"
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

	dirtyPaths := make([]string, 0, len(normalizedPaths))
	for _, path := range normalizedPaths {
		dirty, statusError := targetIsDirty(ctx, resolvedRoot, path)
		if statusError != nil {
			return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, statusError.Error(), path)
		}
		if dirty {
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

// A commit is the transaction's own only when the commit proves it: it is new since headBefore
// (reachable from HEAD, not from headBefore), its message is the one passed to `git commit`, and
// it changes every committed path. A hook may add paths to the commit; the caller still reports
// that as a committed-state risk, so the commit stays identified. Exactly one such commit is
// accepted; none or several return "". It is read from git's objects, never from the text `git commit` prints, which an
// output encoding or locale can change.
func ownCommitID(ctx context.Context, root, headBefore, message string, paths []string) string {
	ctx = context.WithoutCancel(ctx)
	revisions := []string{"HEAD"}
	if headBefore != "" {
		revisions = []string{headBefore + "..HEAD"}
	}
	listed, err := runGit(ctx, root, append([]string{"rev-list", "--reverse"}, revisions...)...)
	if err != nil {
		return ""
	}
	own := ""
	for _, candidate := range strings.Fields(listed) {
		raw, err := runGit(ctx, root, "cat-file", "commit", candidate)
		if err != nil {
			return ""
		}
		_, body, _ := strings.Cut(raw, "\n\n")
		if strings.TrimSpace(body) != strings.TrimSpace(message) {
			continue
		}
		if changed, err := committedPaths(ctx, root, candidate); err != nil || !containsAll(changed, paths) {
			continue
		}
		if own != "" {
			return ""
		}
		own = candidate
	}
	return own
}

// Only a failure before a commit could have landed returns an error to roll back.
func commitStagedPaths(ctx context.Context, result TransactionResult, paths []string, message, headBefore string, verify func(context.Context, string) error) (TransactionResult, error) {
	root := result.RepositoryRoot
	args := append([]string{"commit", "--only", "-m", message, "--"}, paths...)
	_, err := runGit(ctx, root, args...)
	headAfter := currentHeadDespiteCancellation(ctx, root)
	if err != nil {
		if headAfter != headBefore {
			return committedRisk(result, "Git reported a commit failure after HEAD changed. The transaction could not identify its commit.", ""), nil
		}
		return result, err
	}
	sha := ownCommitID(ctx, root, headBefore, message, paths)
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
	if err := reconcileCommittedIndex(ctx, root, sha, paths); err != nil {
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

// A formatter hook can update the partial commit's temporary index while the real index
// retains the pre-hook bytes. Repair only differing owned entries and leave the worktree alone.
func reconcileCommittedIndex(ctx context.Context, root, sha string, paths []string) error {
	diffArgs := append([]string{"diff", "--cached", "--no-renames", "--name-only", "-z", sha, "--"}, paths...)
	differences, err := runGit(ctx, root, diffArgs...)
	if err != nil || differences == "" {
		return err
	}
	if currentHeadDespiteCancellation(ctx, root) != sha {
		return errors.New("HEAD changed before the formatted index entries could be restored")
	}
	// Ownership comes from the allowlist, never from what the diff returns: a staged entry below
	// an owned path shows up in a pathspec diff but is not owned.
	restorePaths := splitNUL(differences)
	ownedSet := stringSet(paths)
	for _, path := range restorePaths {
		if _, owned := ownedSet[path]; !owned {
			return fmt.Errorf("staged index entry %q is not one of the owned paths %q; the index was left unchanged", path, paths)
		}
	}
	if err := requireNoForeignIndexEntries(ctx, root, restorePaths); err != nil {
		return err
	}
	restoreArgs := append([]string{"restore", "--staged", "--source=" + sha, "--"}, restorePaths...)
	if _, err := runGit(ctx, root, restoreArgs...); err != nil {
		return err
	}
	differences, err = runGit(ctx, root, diffArgs...)
	if err != nil {
		return err
	}
	if differences != "" {
		return fmt.Errorf("staged paths %q still differ from commit %s", splitNUL(differences), sha)
	}
	return nil
}

// Restoring an owned entry evicts a staged file at one of its ancestor paths, which belongs to
// someone else, so the restore must not run when one exists. Entries below an owned path need no
// check here: the scoped diff reports them and reconcileCommittedIndex refuses them as not owned.
func requireNoForeignIndexEntries(ctx context.Context, root string, ownedPaths []string) error {
	ancestors := map[string]struct{}{}
	for _, owned := range ownedPaths {
		for slash := strings.LastIndex(owned, "/"); slash > 0; slash = strings.LastIndex(owned[:slash], "/") {
			ancestors[owned[:slash]] = struct{}{}
		}
	}
	if len(ancestors) == 0 {
		return nil
	}
	output, err := runGit(ctx, root, append([]string{"ls-files", "-z", "--"}, sortedKeys(ancestors)...)...)
	if err != nil {
		return err
	}
	for _, entry := range splitNUL(output) {
		if _, conflict := ancestors[entry]; conflict {
			return fmt.Errorf("staged index entry %q conflicts with an owned path below it; the index was left unchanged", entry)
		}
	}
	return nil
}

func containsAll(have, want []string) bool {
	haveSet := stringSet(have)
	for _, path := range want {
		if _, ok := haveSet[path]; !ok {
			return false
		}
	}
	return true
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
