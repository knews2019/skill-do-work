package gittransaction

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/ownedprocess"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/rootedfs"
)

type FailureKind string

var errRepositoryRootMismatch = errors.New("supplied repository root does not identify the Git worktree root")

const (
	FailureInvalidOptions FailureKind = "invalid_options"
	FailureNotGit         FailureKind = "not_git_repository"
	FailureDirtyTarget    FailureKind = "dirty_target"
	FailureDirtyIndex     FailureKind = "dirty_index"
	FailureMutation       FailureKind = "mutation_failed"
	FailureRollback       FailureKind = "rollback_incomplete"
	FailureCommit         FailureKind = "commit_failed"
	FailureCommittedRisk  FailureKind = "committed_state_risk"
)

type TransactionFailure struct {
	Kind   FailureKind
	Reason string
	Paths  []string
}

// TransactionResult reports an outcome, not a number. resultmodel.ExitCode is the only
// place an outcome becomes a process status.
type TransactionResult struct {
	Outcome            resultmodel.CommandOutcome
	RepositoryRoot     string
	ChangedPaths       []string
	CreatedPaths       []string
	CreatedDirectories []string
	CommitSHA          string
	RevertArgv         []string
	Rollback           resultmodel.RollbackResult
	Failure            *TransactionFailure
}

type TransactionOptions struct {
	RepositoryRoot string
	TargetPaths    []string
	// ExistingDirtyTargetPaths is a narrow opt-in for exact tracked files whose
	// unstaged bytes are intentional transaction input. Staged targets remain
	// refused. A tracked deletion is also an eligible exact preimage. The exact
	// presence, bytes, mode, and identity are restored on rollback.
	ExistingDirtyTargetPaths []string
	// CommitExistingDirtyTargets permits a semantic transaction owner to commit
	// only the postimages it produced from ExistingDirtyTargetPaths. The default
	// remains refusal so ordinary callers cannot launder arbitrary dirty bytes.
	CommitExistingDirtyTargets bool
	// ExistingUntrackedTargetPaths is a narrow opt-in for exact durable state
	// that is intentionally untracked in some consumer repositories. Each path
	// must also be a target. Its bytes and mode are snapshotted for rollback;
	// every existing untracked target not named here retains the default refusal.
	ExistingUntrackedTargetPaths []string
	// PrivateUntrackedTargetPaths declares exact intentionally-untracked durable
	// files which participate in change detection and rollback but must never be
	// staged. Unlike ExistingUntrackedTargetPaths, these targets may be absent and
	// ignored before the transaction.
	PrivateUntrackedTargetPaths []string
	CreatedDirectoryPaths       []string
	DryRun                      bool
	Commit                      bool
	CommitMessage               string
	PostCommitVerify            func(context.Context, string) error
}

type MutationRecorder struct {
	allowedPaths              map[string]struct{}
	creatablePaths            map[string]struct{}
	touchedPaths              map[string]struct{}
	createdPaths              map[string]struct{}
	allowedCreatedDirectories map[string]struct{}
	createdDirectories        map[string]struct{}
	repositoryRoot            string
	published                 map[string]publishedState
	createdObjects            map[string]publishedState
	publishedDirectories      map[string]os.FileInfo
	targetKinds               map[string]targetKind
	stagingPaths              map[string]struct{}
}

// publishedState binds a path to the exact filesystem object this invocation left there, or to
// its absence. Inode identity alone is not enough: removing a file and recreating it under the
// same name commonly reuses the inode, so the content digest is part of the binding.
//
// The recorder keeps two maps. createdObjects holds what this run created and is bound at the
// creation. published holds every other target. A private target enters published only through
// RecordPublished, so a private file nobody reported is never adopted.
type publishedState struct {
	existed bool
	info    os.FileInfo
	digest  [sha256.Size]byte
}

func capturePublishedState(root *os.Root, path string) (publishedState, error) {
	info, digest, err := rootedRegularSnapshot(root, path)
	if isMissingPathError(err) {
		return publishedState{}, nil
	}
	if err != nil {
		return publishedState{}, fmt.Errorf("identity-record target: %w", err)
	}
	return publishedState{existed: true, info: info, digest: digest}, nil
}

func (published publishedState) stillOwned(root *os.Root, path string) bool {
	if !published.existed {
		_, err := root.Lstat(filepath.FromSlash(path))
		return os.IsNotExist(err)
	}
	info, digest, err := rootedRegularSnapshot(root, path)
	return err == nil && os.SameFile(published.info, info) && published.digest == digest
}

// privateTransactionTestHook is nil outside deterministic adversarial tests.
// Stage names describe identity boundaries, never production behavior.
var privateTransactionTestHook func(stage, path string)

// RecordCreatedDirectory records an exact directory created by this invocation.
// Rollback removes it only if it is empty, deepest first.
func (recorder *MutationRecorder) RecordCreatedDirectory(path string) error {
	normalized, err := normalizeTargetPath(path)
	if err != nil {
		return err
	}
	if _, allowed := recorder.allowedCreatedDirectories[normalized]; !allowed {
		return fmt.Errorf("directory %q is outside the declared transaction directories", path)
	}
	recorder.createdDirectories[normalized] = struct{}{}
	root, rootError := os.OpenRoot(recorder.repositoryRoot)
	if rootError != nil {
		return fmt.Errorf("open transaction root: %w", rootError)
	}
	defer root.Close()
	info, statError := root.Lstat(filepath.FromSlash(normalized))
	if os.IsNotExist(statError) {
		// Legacy callers declare the directory immediately before rooted creation.
		// Its identity is captured by the first subsequently recorded child.
		return nil
	}
	if statError != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("created directory %q is not an owned real directory", normalized)
	}
	recorder.publishedDirectories[normalized] = info
	return nil
}

// TargetPreflight is a read-only exact-path eligibility check used to keep one
// dirty operation group from blocking unrelated cleanup repairs.
type TargetPreflight struct {
	RepositoryRoot string
	TargetPaths    []string
	Failure        *TransactionFailure
}

// PreflightTargets applies the transaction's Git and dirty-target guards without mutating.
func PreflightTargets(ctx context.Context, repositoryRoot string, targetPaths []string, requireEmptyIndex bool) TargetPreflight {
	result := TargetPreflight{}
	resolvedRoot, err := resolveRepositoryRoot(ctx, repositoryRoot)
	if err != nil {
		result.Failure = &TransactionFailure{Kind: repositoryRootFailureKind(err), Reason: err.Error()}
		return result
	}
	result.RepositoryRoot = resolvedRoot
	normalizedPaths, err := normalizeTargetPaths(targetPaths)
	if err != nil || len(normalizedPaths) == 0 {
		if err == nil {
			err = errors.New("at least one exact target path is required")
		}
		result.Failure = &TransactionFailure{Kind: FailureInvalidOptions, Reason: err.Error()}
		return result
	}
	result.TargetPaths = normalizedPaths
	if requireEmptyIndex {
		empty, indexError := indexIsEmpty(ctx, resolvedRoot)
		if indexError != nil || !empty {
			reason := "--commit requires an empty existing index"
			if indexError != nil {
				reason = indexError.Error()
			}
			result.Failure = &TransactionFailure{Kind: FailureDirtyIndex, Reason: reason}
			return result
		}
	}
	states, err := inspectTargets(ctx, resolvedRoot, normalizedPaths)
	if err != nil {
		result.Failure = &TransactionFailure{Kind: FailureInvalidOptions, Reason: err.Error(), Paths: normalizedPaths}
		return result
	}
	dirtySet, statusError := dirtyTargets(ctx, resolvedRoot, normalizedPaths)
	if statusError != nil {
		result.Failure = &TransactionFailure{Kind: FailureInvalidOptions, Reason: statusError.Error(), Paths: normalizedPaths}
		return result
	}
	for _, state := range states {
		if dirtySet[state.path] || (state.existed && !state.tracked) {
			result.Failure = &TransactionFailure{Kind: FailureDirtyTarget, Reason: fmt.Sprintf("target path %q is already dirty or not restorable from Git", state.path), Paths: []string{state.path}}
			return result
		}
	}
	return result
}

func (recorder *MutationRecorder) RecordTouched(path string) error {
	normalized, err := normalizeTargetPath(path)
	if err != nil {
		return err
	}
	if _, allowed := recorder.allowedPaths[normalized]; !allowed {
		return fmt.Errorf("path %q is outside the declared transaction targets", path)
	}
	recorder.touchedPaths[normalized] = struct{}{}
	root, rootError := os.OpenRoot(recorder.repositoryRoot)
	if rootError != nil {
		return rootError
	}
	defer root.Close()
	if recorder.targetKinds[normalized] == dirtyTarget {
		state, captureError := capturePublishedState(root, normalized)
		if captureError != nil {
			return captureError
		}
		recorder.published[normalized] = state
	}
	// This transaction is told about each of its own later mutations, so re-capturing the
	// recorded path here keeps ownership across our own republication (which renames, and
	// therefore changes the inode). A foreign writer's swap never routes through the
	// recorder, which is what makes the remaining mismatch below a real swap.
	if _, created := recorder.createdPaths[normalized]; created {
		if captureError := recorder.captureCreatedObject(root, normalized); captureError != nil {
			return captureError
		}
	}
	return recorder.revalidateCreatedObjects(root, normalized)
}

// captureCreatedObject binds the object now standing at a created path to this
// invocation. An absent path records no binding, and rollback then preserves
// whatever it finds there instead of removing it by pathname.
func (recorder *MutationRecorder) captureCreatedObject(root *os.Root, path string) error {
	state, err := capturePublishedState(root, path)
	if err != nil {
		return err
	}
	if state.existed {
		recorder.createdObjects[path] = state
	} else {
		delete(recorder.createdObjects, path)
	}
	return nil
}

// revalidateCreatedObjects proves every other already-created path still holds the object
// this invocation published there, so a swap surfaces at the next mutation point instead of
// only at rollback. Paths are checked in sorted order so two simultaneous swaps always
// report the same path.
func (recorder *MutationRecorder) revalidateCreatedObjects(root *os.Root, excludedPath string) error {
	recordedPaths := make([]string, 0, len(recorder.createdObjects))
	for path := range recorder.createdObjects {
		recordedPaths = append(recordedPaths, path)
	}
	sort.Strings(recordedPaths)
	for _, path := range recordedPaths {
		if path == excludedPath {
			continue
		}
		if !recorder.createdObjects[path].stillOwned(root, path) {
			return fmt.Errorf("created target %q changed after publication", path)
		}
	}
	return nil
}

// RecordCreationIntent makes an intended publication visible to rollback without
// claiming any object already at that path. RecordPublishedCreation supplies the
// identity obtained from the successful exclusive creation.
func (recorder *MutationRecorder) RecordCreationIntent(path string) error {
	normalized, err := normalizeTargetPath(path)
	if err != nil {
		return err
	}
	if _, allowed := recorder.allowedPaths[normalized]; !allowed {
		return fmt.Errorf("path %q is outside the declared transaction targets", path)
	}
	if _, creatable := recorder.creatablePaths[normalized]; !creatable {
		return fmt.Errorf("path %q existed before the transaction and cannot be recorded as created", path)
	}
	recorder.touchedPaths[normalized] = struct{}{}
	recorder.createdPaths[normalized] = struct{}{}
	return nil
}

// RecordPublishedCreation binds rollback to the handle identity returned by exclusive
// creation, even if a foreign object has replaced its pathname before recording.
func (recorder *MutationRecorder) RecordPublishedCreation(path string, createdInfo os.FileInfo, contents []byte) error {
	if err := recorder.bindPublishedCreation(path, createdInfo, contents); err != nil {
		return err
	}
	root, err := os.OpenRoot(recorder.repositoryRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	return recorder.revalidateCreatedObjects(root, "")
}

func (recorder *MutationRecorder) bindPublishedCreation(path string, createdInfo os.FileInfo, contents []byte) error {
	if err := recorder.RecordCreationIntent(path); err != nil {
		return err
	}
	if createdInfo == nil || !createdInfo.Mode().IsRegular() {
		return fmt.Errorf("created target %q has no regular-file identity", path)
	}
	normalized, _ := normalizeTargetPath(path)
	recorder.createdObjects[normalized] = publishedState{existed: true, info: createdInfo, digest: sha256.Sum256(contents)}
	return nil
}

// RecordPublishedMove binds both completed mutations before cross-object validation
// can fail, so rollback can restore a dirty source even when a created path was replaced.
func (recorder *MutationRecorder) RecordPublishedMove(sourcePath, destinationPath string, createdInfo os.FileInfo, contents []byte) error {
	if err := recorder.bindPublishedCreation(destinationPath, createdInfo, contents); err != nil {
		return err
	}
	return recorder.RecordTouched(sourcePath)
}

func (recorder *MutationRecorder) RecordCreated(path string) error {
	if err := recorder.RecordTouched(path); err != nil {
		return err
	}
	normalized, _ := normalizeTargetPath(path)
	if _, creatable := recorder.creatablePaths[normalized]; !creatable {
		return fmt.Errorf("path %q existed before the transaction and cannot be recorded as created", path)
	}
	recorder.createdPaths[normalized] = struct{}{}
	root, rootError := os.OpenRoot(recorder.repositoryRoot)
	if rootError != nil {
		return fmt.Errorf("open transaction root: %w", rootError)
	}
	defer root.Close()
	// The binding is captured last so a failing directory capture cannot leave a recorded
	// identity behind for a creation this call never finished registering.
	if err := recorder.captureCreatedDirectoryIdentities(); err != nil {
		return err
	}
	return recorder.captureCreatedObject(root, normalized)
}

func (recorder *MutationRecorder) captureCreatedDirectoryIdentities() error {
	root, err := os.OpenRoot(recorder.repositoryRoot)
	if err != nil {
		return err
	}
	defer root.Close()
	for path := range recorder.createdDirectories {
		if _, captured := recorder.publishedDirectories[path]; captured {
			continue
		}
		info, statError := root.Lstat(filepath.FromSlash(path))
		if os.IsNotExist(statError) {
			continue
		}
		if statError != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("created directory %q is not an owned real directory", path)
		}
		recorder.publishedDirectories[path] = info
	}
	return nil
}

// RecordPublished binds the current private target identity and bytes to this
// transaction. Rollback will remove or replace only this exact object; a later
// writer's replacement is preserved and reported as incomplete rollback.
func (recorder *MutationRecorder) RecordPublished(path string) error {
	normalized, err := normalizeTargetPath(path)
	if err != nil {
		return err
	}
	if _, allowed := recorder.allowedPaths[normalized]; !allowed {
		return fmt.Errorf("path %q is outside the declared transaction targets", path)
	}
	root, err := os.OpenRoot(recorder.repositoryRoot)
	if err != nil {
		return fmt.Errorf("open transaction root: %w", err)
	}
	defer root.Close()
	info, digest, err := rootedRegularSnapshot(root, normalized)
	if err != nil {
		return err
	}
	if recorder.targetKinds[normalized] == privateTarget {
		recorder.published[normalized] = publishedState{existed: true, info: info, digest: digest}
	}
	return nil
}

// targetKind says which opt-in a target uses. Its text names the target in messages.
type targetKind string

const (
	ordinaryTarget  targetKind = ""
	untrackedTarget targetKind = "existing untracked target"
	privateTarget   targetKind = "private target"
	dirtyTarget     targetKind = "dirty tracked target"
)

type targetState struct {
	path           string
	tracked        bool
	existed        bool
	kind           targetKind
	originalBytes  []byte
	originalDigest [sha256.Size]byte
	originalMode   os.FileMode
}

// declaredTargetKinds maps every opted-in path to its kind. A path uses at most one opt-in.
func declaredTargetKinds(options TransactionOptions, targetPaths []string) (map[string]targetKind, error) {
	targetSet := stringSet(targetPaths)
	kinds := map[string]targetKind{}
	for _, optIn := range []struct {
		kind  targetKind
		paths []string
	}{
		{untrackedTarget, options.ExistingUntrackedTargetPaths},
		{privateTarget, options.PrivateUntrackedTargetPaths},
		{dirtyTarget, options.ExistingDirtyTargetPaths},
	} {
		paths, err := normalizeTargetPaths(optIn.paths)
		if err != nil {
			return nil, err
		}
		for _, path := range paths {
			if _, targeted := targetSet[path]; !targeted {
				return nil, fmt.Errorf("%s %q is not a declared target", optIn.kind, path)
			}
			if kinds[path] != ordinaryTarget {
				return nil, fmt.Errorf("%s %q is already opted in as %s", optIn.kind, path, kinds[path])
			}
			kinds[path] = optIn.kind
		}
	}
	return kinds, nil
}

// captureOriginal saves what rollback needs to restore an opted-in target without Git.
func (state *targetState) captureOriginal(root *os.Root) error {
	fileInfo, digest, originalBytes, err := rootedRegularPreimage(root, state.path)
	if err != nil {
		return err
	}
	state.originalBytes = originalBytes
	state.originalMode = completeRegularFileMode(fileInfo.Mode())
	state.originalDigest = digest
	return nil
}

// stillOriginal reports whether an opted-in target stands as it did before the mutation. For an
// existing untracked target only the bytes count, not the file mode.
func (state targetState) stillOriginal(root *os.Root) (bool, error) {
	if !state.existed {
		_, err := root.Lstat(filepath.FromSlash(state.path))
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}
	info, digest, err := rootedRegularSnapshot(root, state.path)
	if isMissingPathError(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	sameMode := state.kind == untrackedTarget || completeRegularFileMode(info.Mode()) == state.originalMode
	return digest == state.originalDigest && sameMode, nil
}

func ExecuteTransaction(ctx context.Context, options TransactionOptions, mutate func(*MutationRecorder) error) TransactionResult {
	// CommandOutcome's zero value is the empty string, which resultmodel.ExitCode reads as a
	// failure. Every success path returns this construction unchanged, so it names success here.
	result := TransactionResult{
		Outcome:  resultmodel.OutcomeSuccess,
		Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded, Actions: []string{}, Errors: []string{}},
	}
	if options.DryRun && options.Commit {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "--dry-run and --commit cannot be combined")
	}
	if len(options.TargetPaths) == 0 {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "at least one exact target path is required")
	}
	repositoryRoot, err := resolveRepositoryRoot(ctx, options.RepositoryRoot)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, repositoryRootFailureKind(err), err.Error())
	}
	result.RepositoryRoot = repositoryRoot
	targetPaths, err := normalizeTargetPaths(options.TargetPaths)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error())
	}
	states, err := inspectTargets(ctx, repositoryRoot, targetPaths)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error(), targetPaths...)
	}
	kinds, err := declaredTargetKinds(options, targetPaths)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error())
	}
	root, rootErr := os.OpenRoot(repositoryRoot)
	if rootErr != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, rootErr.Error())
	}
	defer root.Close()
	dirtySet, err := dirtyTargets(ctx, repositoryRoot, targetPaths)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error(), targetPaths...)
	}
	var dirtyOptIns []string
	for stateIndex := range states {
		state := &states[stateIndex]
		state.kind = kinds[state.path]
		switch state.kind {
		case dirtyTarget:
			dirtyOptIns = append(dirtyOptIns, state.path)
			if !state.tracked {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions,
					fmt.Sprintf("existing dirty opt-in path %q must be tracked", state.path), state.path)
			}
			indexEmpty, indexError := indexIsEmpty(ctx, repositoryRoot, state.path)
			if indexError != nil || !indexEmpty {
				reason := fmt.Sprintf("existing dirty opt-in path %q must not be staged", state.path)
				if indexError != nil {
					reason = indexError.Error()
				}
				return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyIndex, reason, state.path)
			}
			if !dirtySet[state.path] {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions,
					fmt.Sprintf("existing dirty opt-in path %q is not dirty", state.path), state.path)
			}
		case privateTarget:
			if state.tracked {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions,
					fmt.Sprintf("private target %q is tracked by Git", state.path), state.path)
			}
		case untrackedTarget:
			if !state.existed || state.tracked {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions,
					fmt.Sprintf("existing untracked opt-in path %q must exist and be untracked", state.path), state.path)
			}
		}
		if state.kind != ordinaryTarget && state.existed {
			if captureError := state.captureOriginal(root); captureError != nil {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, captureError.Error(), state.path)
			}
		}
	}
	for _, state := range states {
		if state.kind != ordinaryTarget {
			continue
		}
		if dirtySet[state.path] {
			return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyTarget, fmt.Sprintf("target path %q is already dirty", state.path), state.path)
		}
		if state.existed && !state.tracked {
			return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyTarget, fmt.Sprintf("target path %q exists but cannot be restored from Git", state.path), state.path)
		}
	}
	if options.Commit {
		if len(dirtyOptIns) > 0 && !options.CommitExistingDirtyTargets {
			return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyTarget, "--commit cannot include pre-existing dirty target bytes", dirtyOptIns...)
		}
		if options.CommitExistingDirtyTargets && len(dirtyOptIns) == 0 {
			return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "dirty-target commit authority requires at least one exact dirty target")
		}
		// An opted-in untracked target can have a staged deletion. Rollback must preserve it.
		// When batched status returned empty output for all target paths, none of them has
		// a staged or worktree change, so diff --cached is guaranteed clean.
		if len(dirtySet) > 0 {
			empty, indexErr := indexIsEmpty(ctx, repositoryRoot, targetPaths...)
			if indexErr != nil {
				return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, indexErr.Error())
			}
			if !empty {
				return failTransaction(result, resultmodel.OutcomeRefused, FailureDirtyIndex, "a transaction target already has staged changes", targetPaths...)
			}
		}
		if strings.TrimSpace(options.CommitMessage) == "" {
			return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "--commit requires a non-empty commit message")
		}
	}
	if options.DryRun {
		return result
	}
	if mutate == nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, "mutation callback is required")
	}
	createdDirectories, err := normalizeCreatedDirectories(options.CreatedDirectoryPaths, repositoryRoot)
	if err != nil {
		return failTransaction(result, resultmodel.OutcomeFailure, FailureInvalidOptions, err.Error())
	}
	recorder := newMutationRecorder(repositoryRoot, states, createdDirectories)
	if mutationErr := mutate(recorder); mutationErr != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation, mutationErr)
	}
	if captureError := recorder.captureRemainingPublications(root); captureError != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation, captureError)
	}
	changedPaths, verifiedGitDirty, err := changedTargets(ctx, repositoryRoot, states)
	if err != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation, err)
	}
	result.ChangedPaths = changedPaths
	result.CreatedPaths = sortedKeys(recorder.createdPaths)
	result.CreatedDirectories = sortedKeys(recorder.createdDirectories)
	// A changed path must have been recorded, and a path that did NOT exist beforehand must
	// have been recorded as CREATED. Without the second half, a file the mutation brought
	// into existence through RecordTouched alone reports success, and the transaction claims
	// to describe a creation it never saw.
	existedBefore := make(map[string]bool, len(states))
	for _, state := range states {
		existedBefore[state.path] = state.existed
	}
	for _, path := range changedPaths {
		if _, recorded := recorder.touchedPaths[path]; !recorded {
			return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation,
				fmt.Errorf("changed path %q was not recorded by the mutation", path))
		}
		if _, created := recorder.createdPaths[path]; !created && !existedBefore[path] {
			return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation,
				fmt.Errorf("changed path %q was created but was not recorded as created", path))
		}
	}
	if verifyError := verifyPublishedPrivateTargets(root, states, recorder, changedPaths); verifyError != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureMutation, verifyError)
	}
	if !options.Commit || len(changedPaths) == 0 {
		return result
	}
	commitPaths, err := committableChangedPaths(repositoryRoot, states, changedPaths, verifiedGitDirty)
	if err != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureCommit, err)
	}
	if len(commitPaths) == 0 {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureCommit, errors.New("the transaction changed no paths Git can commit"))
	}
	// Git add can partially stage before failing; remember its exact scope first.
	recorder.stagingPaths = stringSet(commitPaths)
	if _, err := runGit(ctx, repositoryRoot, append([]string{"add", "-A", "--"}, commitPaths...)...); err != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureCommit, err)
	}
	headBefore := currentHeadDespiteCancellation(ctx, repositoryRoot)
	result, err = commitStagedPaths(ctx, result, commitPaths, options.CommitMessage, headBefore, options.PostCommitVerify)
	if err != nil {
		return rollbackFailure(ctx, result, root, repositoryRoot, states, recorder, FailureCommit, err)
	}
	if result.Failure != nil {
		return result
	}
	if verifyError := verifyPublishedPrivateTargets(root, states, recorder, changedPaths); verifyError != nil {
		return committedRisk(result, verifyError.Error(), result.CommitSHA)
	}
	return result
}

// captureRemainingPublications binds every touched target the mutation did not bind itself.
// Private and created paths are read, so a special file still fails, but never adopted: what
// stands there without a record may belong to another writer.
func (recorder *MutationRecorder) captureRemainingPublications(root *os.Root) error {
	for path := range recorder.touchedPaths {
		if _, captured := recorder.published[path]; captured {
			continue
		}
		state, err := capturePublishedState(root, path)
		if err != nil {
			return err
		}
		kind := recorder.targetKinds[path]
		_, created := recorder.createdPaths[path]
		if kind == privateTarget || created && kind == ordinaryTarget {
			continue
		}
		recorder.published[path] = state
	}
	return nil
}

func verifyPublishedPrivateTargets(root *os.Root, states []targetState, recorder *MutationRecorder, changedPaths []string) error {
	changed := stringSet(changedPaths)
	for _, state := range states {
		if state.kind != privateTarget {
			continue
		}
		if _, isChanged := changed[state.path]; !isChanged {
			continue
		}
		published, recorded := recorder.published[state.path]
		if !recorded {
			return fmt.Errorf("changed private target %q was not identity-recorded", state.path)
		}
		if privateTransactionTestHook != nil {
			privateTransactionTestHook("before-private-final-verify", state.path)
		}
		if !published.stillOwned(root, state.path) {
			return fmt.Errorf("private target %q changed after publication", state.path)
		}
	}
	return nil
}

func committableChangedPaths(repositoryRoot string, states []targetState, changedPaths []string, verifiedGitDirty map[string]bool) ([]string, error) {
	stateByPath := make(map[string]targetState, len(states))
	for _, state := range states {
		stateByPath[state.path] = state
	}
	candidates := make([]string, 0, len(changedPaths))
	needsStatusCheck := make([]string, 0, len(changedPaths))
	for _, path := range changedPaths {
		state := stateByPath[path]
		if state.kind == privateTarget {
			continue
		}
		if state.kind == untrackedTarget {
			_, statError := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(path)))
			if os.IsNotExist(statError) {
				// This path never existed in the index, so its disappearance has no Git
				// deletion to stage. A moved destination remains a separate exact target.
				continue
			}
			if statError != nil {
				return nil, statError
			}
		}
		candidates = append(candidates, path)
		if !verifiedGitDirty[path] {
			needsStatusCheck = append(needsStatusCheck, path)
		}
	}
	extraDirty, statusError := dirtyTargets(context.Background(), repositoryRoot, needsStatusCheck)
	if statusError != nil {
		return nil, statusError
	}
	paths := make([]string, 0, len(candidates))
	for _, path := range candidates {
		if !verifiedGitDirty[path] && !extraDirty[path] {
			continue
		}
		paths = append(paths, path)
	}
	return paths, nil
}

func newMutationRecorder(repositoryRoot string, states []targetState, createdDirectories []string) *MutationRecorder {
	allowed := make(map[string]struct{}, len(states))
	creatable := make(map[string]struct{}, len(states))
	kinds := make(map[string]targetKind)
	for _, state := range states {
		allowed[state.path] = struct{}{}
		if !state.existed {
			creatable[state.path] = struct{}{}
		}
		if state.kind != ordinaryTarget {
			kinds[state.path] = state.kind
		}
	}
	return &MutationRecorder{
		allowedPaths:              allowed,
		creatablePaths:            creatable,
		touchedPaths:              map[string]struct{}{},
		createdPaths:              map[string]struct{}{},
		allowedCreatedDirectories: stringSet(createdDirectories),
		createdDirectories:        map[string]struct{}{},
		repositoryRoot:            repositoryRoot,
		published:                 map[string]publishedState{},
		createdObjects:            map[string]publishedState{},
		publishedDirectories:      map[string]os.FileInfo{},
		targetKinds:               kinds,
	}
}

func normalizeCreatedDirectories(paths []string, repositoryRoot string) ([]string, error) {
	normalized, err := normalizeTargetPaths(paths)
	if err != nil {
		return nil, err
	}
	for _, path := range normalized {
		info, statError := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(path)))
		if statError == nil {
			if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
				return nil, fmt.Errorf("created directory target %q is not a real directory", path)
			}
			return nil, fmt.Errorf("created directory target %q already exists", path)
		}
		if !os.IsNotExist(statError) {
			return nil, fmt.Errorf("inspect created directory target %q: %w", path, statError)
		}
	}
	return normalized, nil
}

func resolveRepositoryRoot(ctx context.Context, suppliedRoot string) (string, error) {
	if suppliedRoot == "" {
		var err error
		suppliedRoot, err = os.Getwd()
		if err != nil {
			return "", fmt.Errorf("read working directory: %w", err)
		}
	}
	absoluteRoot, err := filepath.Abs(suppliedRoot)
	if err != nil {
		return "", fmt.Errorf("resolve repository root: %w", err)
	}
	output, err := runGit(ctx, absoluteRoot, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", errors.New("mutating commands require a Git repository")
	}
	gitRoot := filepath.Clean(strings.TrimSpace(output))
	suppliedInfo, suppliedError := os.Stat(absoluteRoot)
	gitInfo, gitError := os.Stat(gitRoot)
	if suppliedError != nil || gitError != nil || !suppliedInfo.IsDir() || !gitInfo.IsDir() {
		return "", fmt.Errorf("inspect supplied repository root %q and Git worktree root %q", absoluteRoot, gitRoot)
	}
	if !os.SameFile(suppliedInfo, gitInfo) {
		return "", fmt.Errorf("%w: supplied=%q git=%q", errRepositoryRootMismatch, absoluteRoot, gitRoot)
	}
	return gitRoot, nil
}

func repositoryRootFailureKind(err error) FailureKind {
	if errors.Is(err, errRepositoryRootMismatch) {
		return FailureInvalidOptions
	}
	return FailureNotGit
}

func normalizeTargetPaths(paths []string) ([]string, error) {
	seen := map[string]struct{}{}
	normalized := make([]string, 0, len(paths))
	for _, path := range paths {
		cleaned, err := normalizeTargetPath(path)
		if err != nil {
			return nil, err
		}
		if _, duplicate := seen[cleaned]; duplicate {
			continue
		}
		seen[cleaned] = struct{}{}
		normalized = append(normalized, cleaned)
	}
	sort.Strings(normalized)
	return normalized, nil
}

func normalizeTargetPath(path string) (string, error) {
	if path == "" || filepath.IsAbs(path) {
		return "", fmt.Errorf("target path %q must be a non-empty repository-relative path", path)
	}
	cleaned := filepath.Clean(path)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("target path %q escapes or names the repository root", path)
	}
	return filepath.ToSlash(cleaned), nil
}

func inspectTargets(ctx context.Context, repositoryRoot string, paths []string) ([]targetState, error) {
	states := make([]targetState, 0, len(paths))
	for _, path := range paths {
		absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(path))
		info, statErr := os.Lstat(absolutePath)
		existed := statErr == nil
		if statErr != nil && !os.IsNotExist(statErr) {
			return nil, fmt.Errorf("inspect target %q: %w", path, statErr)
		}
		if existed && !info.Mode().IsRegular() {
			return nil, fmt.Errorf("target %q is not a regular file; declare exact regular files instead", path)
		}
		states = append(states, targetState{path: path, existed: existed})
	}
	if len(paths) == 0 {
		return states, nil
	}
	trackedOutput, trackedErr := runGit(ctx, repositoryRoot, append([]string{"ls-files", "-z", "--"}, paths...)...)
	if trackedErr != nil {
		return nil, fmt.Errorf("inspect tracked targets: %w", trackedErr)
	}
	trackedSet := map[string]bool{}
	for _, entry := range strings.Split(trackedOutput, "\x00") {
		if entry != "" {
			trackedSet[filepath.ToSlash(filepath.Clean(entry))] = true
		}
	}
	for index := range states {
		states[index].tracked = trackedSet[states[index].path]
	}
	return states, nil
}

func targetIsDirty(ctx context.Context, repositoryRoot, path string) (bool, error) {
	dirty, err := dirtyTargets(ctx, repositoryRoot, []string{path})
	if err != nil {
		return false, err
	}
	return dirty[path], nil
}

func dirtyTargets(ctx context.Context, repositoryRoot string, paths []string) (map[string]bool, error) {
	if len(paths) == 0 {
		return map[string]bool{}, nil
	}
	output, err := runGit(ctx, repositoryRoot, append([]string{"status", "--porcelain=v1", "-z", "--untracked-files=all", "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	return parseDirtyTargets(output, paths), nil
}

func parseDirtyTargets(statusOutput string, paths []string) map[string]bool {
	dirty := map[string]bool{}
	if len(statusOutput) == 0 || len(paths) == 0 {
		return dirty
	}
	entries := strings.Split(statusOutput, "\x00")
	reported := make([]string, 0, len(entries))
	exact := make(map[string]struct{}, len(entries))
	recordPath := func(raw string) {
		cleaned := filepath.ToSlash(filepath.Clean(raw))
		reported = append(reported, cleaned)
		exact[cleaned] = struct{}{}
	}
	for index := 0; index < len(entries); index++ {
		entry := entries[index]
		if len(entry) < 4 {
			continue
		}
		recordPath(entry[3:])
		if entry[0] == 'R' || entry[0] == 'C' || entry[1] == 'R' || entry[1] == 'C' {
			if index+1 < len(entries) && entries[index+1] != "" {
				recordPath(entries[index+1])
				index++
			}
		}
	}
	for _, target := range paths {
		if _, found := exact[target]; found {
			dirty[target] = true
			continue
		}
		prefix := target + "/"
		for _, item := range reported {
			if strings.HasPrefix(item, prefix) {
				dirty[target] = true
				break
			}
		}
	}
	return dirty
}

// indexIsEmpty answers whether anything is staged. With no pathspecs it asks about the
// whole index; with pathspecs it asks only about those paths, which is what a post-rollback
// check needs — the user's unrelated staged work is dirt this transaction must leave alone,
// not evidence that the rollback failed.
func indexIsEmpty(ctx context.Context, repositoryRoot string, pathspecs ...string) (bool, error) {
	commandArgs := append([]string{
		"-C", repositoryRoot, "--literal-pathspecs",
		"diff", "--cached", "--quiet", "--exit-code", "--",
	}, pathspecs...)
	command := exec.CommandContext(ctx, "git", commandArgs...)
	configureCancellableProcessGroup(command)
	err := command.Run()
	if err == nil {
		return true, nil
	}
	var exitError *exec.ExitError
	if errors.As(err, &exitError) && exitError.ExitCode() == 1 {
		return false, nil
	}
	return false, fmt.Errorf("inspect Git index: %w", err)
}

func changedTargets(ctx context.Context, repositoryRoot string, states []targetState) ([]string, map[string]bool, error) {
	changed := make([]string, 0, len(states))
	root, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return nil, nil, rootError
	}
	defer root.Close()
	ordinaryPaths := make([]string, 0, len(states))
	for _, state := range states {
		if state.kind == ordinaryTarget {
			ordinaryPaths = append(ordinaryPaths, state.path)
		}
	}
	ordinaryDirty, statusErr := dirtyTargets(ctx, repositoryRoot, ordinaryPaths)
	if statusErr != nil {
		return nil, nil, statusErr
	}
	for _, state := range states {
		if state.kind == ordinaryTarget {
			if ordinaryDirty[state.path] {
				changed = append(changed, state.path)
			}
			continue
		}
		original, err := state.stillOriginal(root)
		if err != nil {
			return nil, nil, err
		}
		if !original {
			changed = append(changed, state.path)
		}
	}
	return changed, ordinaryDirty, nil
}

// rollbackFailure restores under the root ExecuteTransaction opened and still holds, so
// the rooted half of rollback never sees a handle that failed to open.
func rollbackFailure(ctx context.Context, result TransactionResult, root *os.Root, repositoryRoot string, states []targetState, recorder *MutationRecorder, failureKind FailureKind, operationError error) TransactionResult {
	// Cancellation stops the requested operation, never the cleanup needed to
	// restore or safely preserve exact targets.
	ctx = context.WithoutCancel(ctx)
	rollback := resultmodel.RollbackResult{Status: resultmodel.RollbackSucceeded, Actions: []string{}, Errors: []string{}}
	rollbackWithRoot(ctx, root, repositoryRoot, states, recorder, &rollback)
	rolledBackPaths := make([]string, 0, len(states))
	for _, state := range states {
		rolledBackPaths = append(rolledBackPaths, state.path)
	}
	if empty, err := indexIsEmpty(ctx, repositoryRoot, rolledBackPaths...); err != nil {
		rollback.Errors = append(rollback.Errors, err.Error())
	} else if !empty {
		rollback.Errors = append(rollback.Errors, "the declared target paths are still staged after rollback")
	}
	result.Rollback = rollback
	if len(rollback.Errors) > 0 {
		result.Rollback.Status = resultmodel.RollbackIncomplete
		return failTransaction(result, resultmodel.OutcomeRisk, FailureRollback, operationError.Error(), rolledBackPaths...)
	}
	return failTransaction(result, resultmodel.OutcomeRolledBack, failureKind, operationError.Error(), rolledBackPaths...)
}

// rollbackWithRoot restores and removes under a handle whose open succeeded. rollbackFailure
// hands it nothing else, so neither this function nor any helper it calls tests the handle.
func rollbackWithRoot(ctx context.Context, root *os.Root, repositoryRoot string, states []targetState, recorder *MutationRecorder, rollback *resultmodel.RollbackResult) {
	for _, state := range states {
		if state.kind == dirtyTarget {
			if _, unstageError := runGit(ctx, repositoryRoot, "restore", "--staged", "--", state.path); unstageError != nil {
				rollback.Errors = append(rollback.Errors, fmt.Sprintf("unstage dirty tracked target %s: %v", state.path, unstageError))
				continue
			}
		}
		if state.kind == dirtyTarget || state.kind == privateTarget {
			published, recorded := recorder.published[state.path]
			if !recorded {
				if original, err := state.stillOriginal(root); err != nil || !original {
					rollback.Errors = append(rollback.Errors, fmt.Sprintf("%s was not identity-recorded: %s", state.kind, state.path))
				}
				continue
			}
			action, restoreError := quarantineAndRestore(root, state, published)
			if restoreError != nil {
				rollback.Errors = append(rollback.Errors, restoreError.Error())
				continue
			}
			rollback.Actions = append(rollback.Actions, action)
			continue
		}
		if state.kind == untrackedTarget {
			restoreExistingUntracked(ctx, repositoryRoot, state, rollback)
			continue
		}
		if !state.tracked {
			continue
		}
		dirty, err := targetIsDirty(ctx, repositoryRoot, state.path)
		if err != nil {
			rollback.Errors = append(rollback.Errors, err.Error())
			continue
		}
		if !dirty {
			continue
		}
		published, recorded := recorder.published[state.path]
		if recorded && !published.stillOwned(root, state.path) {
			if _, unstageError := runGit(ctx, repositoryRoot, "restore", "--staged", "--", state.path); unstageError != nil {
				rollback.Errors = append(rollback.Errors, unstageError.Error())
			}
			rollback.Errors = append(rollback.Errors, "tracked target changed after publication; preserved replacement: "+state.path)
			continue
		}
		restoreTrackedFromHead(ctx, repositoryRoot, state.path, rollback)
	}
	for _, path := range deepestFirst(mapKeys(recorder.createdPaths)) {
		// The loop above already restored every opted-in target.
		if recorder.targetKinds[path] != ordinaryTarget {
			continue
		}
		if _, staged := recorder.stagingPaths[path]; staged {
			if _, err := runGit(ctx, repositoryRoot, "rm", "--cached", "--ignore-unmatch", "--", path); err != nil {
				rollback.Errors = append(rollback.Errors, fmt.Sprintf("unstage created target %s: %v", path, err))
			}
		}
		// An absent path holds nothing this invocation could wrongly remove. An object standing
		// there that is not provably ours is preserved and reported.
		if _, statError := root.Lstat(filepath.FromSlash(path)); os.IsNotExist(statError) {
			continue
		}
		identity, recorded := recorder.createdObjects[path]
		if !recorded {
			rollback.Errors = append(rollback.Errors, "created target was not identity-recorded; preserved object: "+path)
			continue
		}
		if !identity.stillOwned(root, path) {
			rollback.Errors = append(rollback.Errors, "created target changed after created-object capture; preserved replacement: "+path)
			continue
		}
		if err := root.Remove(filepath.FromSlash(path)); err != nil && !os.IsNotExist(err) {
			rollback.Errors = append(rollback.Errors, fmt.Sprintf("remove created target %s: %v", path, err))
		} else {
			rollback.Actions = append(rollback.Actions, "removed created target "+path)
		}
	}
	for _, path := range deepestFirst(mapKeys(recorder.createdDirectories)) {
		ownedInfo, recorded := recorder.publishedDirectories[path]
		if !recorded {
			rollback.Errors = append(rollback.Errors, "created directory was not identity-recorded: "+path)
			continue
		}
		currentInfo, statError := root.Lstat(filepath.FromSlash(path))
		if statError != nil || !os.SameFile(ownedInfo, currentInfo) {
			rollback.Errors = append(rollback.Errors, "created directory changed after publication; preserved replacement: "+path)
			continue
		}
		if err := root.Remove(filepath.FromSlash(path)); err != nil && !os.IsNotExist(err) {
			rollback.Errors = append(rollback.Errors, fmt.Sprintf("remove owned created directory %s: %v", path, err))
		} else {
			rollback.Actions = append(rollback.Actions, "removed owned created directory "+path)
		}
	}
}

// restoreExistingUntracked puts an opted-in existing untracked target back by pathname. It
// needs no rooted handle: the bytes and mode were snapshotted before the mutation, and Git
// only ever held the path in the index.
func restoreExistingUntracked(ctx context.Context, repositoryRoot string, state targetState, rollback *resultmodel.RollbackResult) {
	if _, err := runGit(ctx, repositoryRoot, "rm", "--cached", "--ignore-unmatch", "--", state.path); err != nil {
		rollback.Errors = append(rollback.Errors, fmt.Sprintf("unstage existing untracked target %s: %v", state.path, err))
	}
	absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(state.path))
	if removeError := os.Remove(absolutePath); removeError != nil && !os.IsNotExist(removeError) {
		rollback.Errors = append(rollback.Errors, fmt.Sprintf("remove changed existing untracked target %s: %v", state.path, removeError))
		return
	}
	if makeError := os.MkdirAll(filepath.Dir(absolutePath), 0o755); makeError != nil {
		rollback.Errors = append(rollback.Errors, fmt.Sprintf("recreate parent for existing untracked target %s: %v", state.path, makeError))
		return
	}
	if writeError := os.WriteFile(absolutePath, state.originalBytes, state.originalMode.Perm()); writeError != nil {
		rollback.Errors = append(rollback.Errors, fmt.Sprintf("restore existing untracked target %s: %v", state.path, writeError))
	} else if chmodError := os.Chmod(absolutePath, state.originalMode); chmodError != nil {
		rollback.Errors = append(rollback.Errors, fmt.Sprintf("restore mode for existing untracked target %s: %v", state.path, chmodError))
	} else {
		rollback.Actions = append(rollback.Actions, "restored existing untracked target "+state.path)
	}
}

func restoreTrackedFromHead(ctx context.Context, repositoryRoot, path string, rollback *resultmodel.RollbackResult) {
	if _, err := runGit(ctx, repositoryRoot, "restore", "--source=HEAD", "--staged", "--worktree", "--", path); err != nil {
		rollback.Errors = append(rollback.Errors, err.Error())
	} else {
		rollback.Actions = append(rollback.Actions, "restored "+path+" from HEAD")
	}
}

// deepestFirst orders paths so a child is handled before its parent directory.
func deepestFirst(paths []string) []string {
	sort.Slice(paths, func(first, second int) bool {
		return strings.Count(paths[first], "/") > strings.Count(paths[second], "/")
	})
	return paths
}

// quarantineAndRestore moves the published object aside, proves it is ours, and puts the
// original bytes back. Another writer's replacement is preserved and reported.
func quarantineAndRestore(root *os.Root, state targetState, published publishedState) (string, error) {
	if !published.existed {
		if !published.stillOwned(root, state.path) {
			return "", fmt.Errorf("%s changed after publication; preserved replacement: %s", state.kind, state.path)
		}
		if err := rootedCreateRegular(root, state.path, state.originalBytes, state.originalMode); err != nil {
			return "", fmt.Errorf("restore %s %s: %w", state.kind, state.path, err)
		}
		return fmt.Sprintf("restored %s %s", state.kind, state.path), nil
	}
	if privateTransactionTestHook != nil {
		privateTransactionTestHook("before-private-rollback-quarantine", state.path)
	}
	random := make([]byte, 12)
	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("allocate rollback quarantine: %w", err)
	}
	directory := ".do-work-private-rollback-" + hex.EncodeToString(random)
	if err := root.Mkdir(directory, 0o700); err != nil {
		return "", fmt.Errorf("create rollback quarantine: %w", err)
	}
	quarantined := filepath.Join(directory, "object")
	cleanupDirectory := func() { _ = root.Remove(directory) }
	if err := rootedfs.Rename(root, filepath.FromSlash(state.path), quarantined); err != nil {
		cleanupDirectory()
		return "", fmt.Errorf("quarantine %s %s: %w", state.kind, state.path, err)
	}
	if !published.stillOwned(root, quarantined) {
		if _, targetError := root.Lstat(filepath.FromSlash(state.path)); os.IsNotExist(targetError) {
			if restoreError := rootedfs.Rename(root, quarantined, filepath.FromSlash(state.path)); restoreError != nil {
				return "", fmt.Errorf("%s changed after publication; replacement retained at %s: %v", state.kind, quarantined, restoreError)
			}
			cleanupDirectory()
			return "", fmt.Errorf("%s changed after publication; preserved replacement: %s", state.kind, state.path)
		}
		return "", fmt.Errorf("%s changed after publication; replacements preserved at %s and %s", state.kind, state.path, quarantined)
	}
	if state.existed {
		if err := rootedCreateRegular(root, state.path, state.originalBytes, state.originalMode); err != nil {
			return "", fmt.Errorf("restore %s %s (published bytes retained at %s): %w", state.kind, state.path, quarantined, err)
		}
	}
	if err := root.Remove(quarantined); err != nil {
		return "", fmt.Errorf("remove quarantined publication %s: %w", quarantined, err)
	}
	cleanupDirectory()
	if state.existed {
		return fmt.Sprintf("restored %s %s", state.kind, state.path), nil
	}
	return fmt.Sprintf("removed owned %s %s", state.kind, state.path), nil
}

func rootedRegularSnapshot(root *os.Root, path string) (os.FileInfo, [sha256.Size]byte, error) {
	info, digest, _, err := rootedOpenSnapshot(root, path, "")
	return info, digest, err
}

func rootedRegularPreimage(root *os.Root, path string) (os.FileInfo, [sha256.Size]byte, []byte, error) {
	return rootedOpenSnapshot(root, path, "after-private-preimage-lstat")
}

// rootedOpenSnapshot requires a handle whose open succeeded and does not re-check one.
// Every os.OpenRoot in this file returns on failure, so no caller reaches here without one.
func rootedOpenSnapshot(root *os.Root, path, hookStage string) (os.FileInfo, [sha256.Size]byte, []byte, error) {
	var empty [sha256.Size]byte
	rootPath := filepath.FromSlash(path)
	lstatInfo, err := root.Lstat(rootPath)
	if err != nil {
		return nil, empty, nil, fmt.Errorf("inspect target %q: %w", path, err)
	}
	if !lstatInfo.Mode().IsRegular() {
		return nil, empty, nil, fmt.Errorf("target %q is not a regular file", path)
	}
	if hookStage != "" && privateTransactionTestHook != nil {
		privateTransactionTestHook(hookStage, path)
	}
	file, err := root.Open(rootPath)
	if err != nil {
		return nil, empty, nil, fmt.Errorf("open target %q: %w", path, err)
	}
	defer file.Close()
	openedInfo, err := file.Stat()
	if err != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(lstatInfo, openedInfo) {
		return nil, empty, nil, fmt.Errorf("target %q changed while it was opened", path)
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, empty, nil, fmt.Errorf("read target %q: %w", path, err)
	}
	finalInfo, err := file.Stat()
	if err != nil || !os.SameFile(openedInfo, finalInfo) || openedInfo.Size() != finalInfo.Size() || !openedInfo.ModTime().Equal(finalInfo.ModTime()) || int64(len(data)) != finalInfo.Size() {
		return nil, empty, nil, fmt.Errorf("target %q changed while it was read", path)
	}
	return finalInfo, sha256.Sum256(data), data, nil
}

func rootedCreateRegular(root *os.Root, path string, contents []byte, mode os.FileMode) error {
	rootPath := filepath.FromSlash(path)
	parent := filepath.Dir(rootPath)
	if parent != "." {
		if err := rootedfs.MkdirAll(root, parent, 0o755); err != nil {
			return err
		}
	}
	file, err := root.OpenFile(rootPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode.Perm())
	if err != nil {
		return err
	}
	keep := false
	defer func() {
		if !keep {
			_ = root.Remove(rootPath)
		}
	}()
	if _, err := file.Write(contents); err != nil {
		file.Close()
		return err
	}
	if err := file.Chmod(mode); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	keep = true
	return nil
}

func completeRegularFileMode(fileMode os.FileMode) os.FileMode {
	return fileMode.Perm() | (fileMode & (os.ModeSetuid | os.ModeSetgid | os.ModeSticky))
}

func isMissingPathError(err error) bool {
	return os.IsNotExist(err) || errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ENOENT)
}

// A cancelled commit may already have advanced HEAD. Read it even during cancellation
// to decide whether rollback is safe. An unborn branch returns an empty string.
func currentHeadDespiteCancellation(ctx context.Context, repositoryRoot string) string {
	output, err := runGit(context.WithoutCancel(ctx), repositoryRoot, "rev-parse", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(output)
}

func committedPaths(ctx context.Context, repositoryRoot, commitSHA string) ([]string, error) {
	output, err := runGit(ctx, repositoryRoot, "diff-tree", "--root", "--no-commit-id", "--name-only", "-r", "-z", commitSHA)
	if err != nil {
		return nil, err
	}
	paths := splitNUL(output)
	sort.Strings(paths)
	return paths, nil
}

func committedRisk(result TransactionResult, reason, commitSHA string) TransactionResult {
	result.CommitSHA = commitSHA
	if commitSHA != "" {
		result.RevertArgv = []string{"git", "revert", commitSHA}
	}
	return failTransaction(result, resultmodel.OutcomeRisk, FailureCommittedRisk, reason)
}

func failTransaction(result TransactionResult, outcome resultmodel.CommandOutcome, kind FailureKind, reason string, paths ...string) TransactionResult {
	result.Outcome = outcome
	result.Failure = &TransactionFailure{Kind: kind, Reason: reason, Paths: paths}
	return result
}

// runGit returns only stdout as the command's answer. git writes warnings — a malformed
// .gitattributes line, for one — to stderr while the porcelain answer stays on stdout, so
// folding the two streams together makes a warning read as content and a clean target
// read as dirty. stderr is kept for the error text and nothing else.
func runGit(ctx context.Context, repositoryRoot string, args ...string) (string, error) {
	return runGitWithEnvironment(ctx, repositoryRoot, nil, args...)
}

// runGitWithEnvironment adds KEY=value entries to the inherited environment of one git call.
func runGitWithEnvironment(ctx context.Context, repositoryRoot string, environment []string, args ...string) (string, error) {
	commandArgs := append([]string{"-C", repositoryRoot, "--literal-pathspecs"}, args...)
	command := exec.CommandContext(ctx, "git", commandArgs...)
	if len(environment) > 0 {
		command.Env = append(os.Environ(), environment...)
	}
	configureCancellableProcessGroup(command)
	var standardOutput bytes.Buffer
	var standardError bytes.Buffer
	command.Stdout = &standardOutput
	command.Stderr = &standardError
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(standardError.String()))
	}
	return standardOutput.String(), nil
}

// configureCancellableProcessGroup gives command its own process group so
// cancellation reaches Git hooks and whatever those hooks spawn, then blocks
// on the teardown so no Git call returns while a descendant it launched is
// still running.
//
// Unlike an image backend, this must not fail closed: every Git transaction in
// this module runs through runGit, so a platform that cannot prove group
// ownership degrades to os/exec's default single-process cancellation instead
// of losing Git entirely.
func configureCancellableProcessGroup(command *exec.Cmd) {
	if !ownedprocess.ConfigureGroup(command) {
		return
	}
	// WaitDelay is a last-resort backstop for an inherited pipe held open by a
	// process the teardown could not reach. os/exec starts this timer only
	// after Cancel returns, so the grace budget never races it.
	command.WaitDelay = 2 * time.Second
	command.Cancel = func() error {
		if command.Process == nil {
			return os.ErrProcessDone
		}
		return ownedprocess.TerminateGroup(command.Process.Pid, ownedprocess.DefaultGracePeriod)
	}
}

func splitNUL(value string) []string {
	parts := strings.Split(value, "\x00")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		if part != "" {
			result = append(result, filepath.ToSlash(part))
		}
	}
	return result
}

func mapKeys(values map[string]struct{}) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	return keys
}

func sortedKeys(values map[string]struct{}) []string {
	keys := mapKeys(values)
	sort.Strings(keys)
	return keys
}

func equalStrings(first, second []string) bool {
	if len(first) != len(second) {
		return false
	}
	for index := range first {
		if first[index] != second[index] {
			return false
		}
	}
	return true
}

func stringSet(values []string) map[string]struct{} {
	result := make(map[string]struct{}, len(values))
	for _, value := range values {
		result[value] = struct{}{}
	}
	return result
}
