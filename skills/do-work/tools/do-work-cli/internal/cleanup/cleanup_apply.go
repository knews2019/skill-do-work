package cleanup

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/atomicfile"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/gittransaction"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/markdownlinks"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/rootedfs"
)

type ApplyOptions struct {
	DryRun           bool
	Commit           bool
	CommitMessage    string
	PostCommitVerify func(context.Context, string) error
}

func ApplyPlan(ctx context.Context, plan CleanupPlan, options ApplyOptions) resultmodel.CommandResult {
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, RepositoryRoot: plan.RepositoryRoot,
		Findings: append([]resultmodel.CommandFinding(nil), plan.Findings...), Changes: []resultmodel.RecordedChange{}, SkippedWork: []resultmodel.SkippedWork{},
		Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded}}
	if plan.RepositoryRoot == "" {
		result.Outcome = resultmodel.OutcomeFailure
		return result
	}
	groupCodeCounts := map[string]int{}
	groupIndexByCode := map[string]int{}
	for groupIndex, group := range plan.Groups {
		if group.Code == "" {
			continue
		}
		groupCodeCounts[group.Code]++
		groupIndexByCode[group.Code] = groupIndex
	}
	directlyEligible := make([]bool, len(plan.Groups))
	scratchCandidates := make([]bool, len(plan.Groups))
	for groupIndex, group := range plan.Groups {
		if group.Code != "" && groupCodeCounts[group.Code] > 1 {
			result.Findings = append(result.Findings, refusedGroupFinding(group, "", "group code is duplicated in the cleanup plan"))
			continue
		}
		if group.StaleRun != nil {
			// A stale run is routed by its planned tracked/untracked split; the
			// listing already ran this preflight on its tracked files, and the
			// final revalidation reruns it.
			directlyEligible[groupIndex] = true
			continue
		}
		if err := validateMetadataPreimages(plan.RepositoryRoot, []OperationGroup{group}); err != nil {
			result.Findings = append(result.Findings, refusedGroupFinding(group, "", err.Error()))
			continue
		}
		targetPaths := groupTargetPaths(group)
		if collisionPath := existingDestination(plan.RepositoryRoot, group); collisionPath != "" {
			result.Findings = append(result.Findings, refusedGroupFinding(group, collisionPath, "destination already exists; cleanup never overwrites"))
			continue
		}
		preflight := gittransaction.PreflightTargets(ctx, plan.RepositoryRoot, targetPaths, false)
		if preflight.Failure != nil {
			if preflight.Failure.Kind == gittransaction.FailureDirtyTarget && isUntrackedConsumedScratch(ctx, plan.RepositoryRoot, group) {
				if options.Commit {
					result.Findings = append(result.Findings, consumedScratchCommitRefusedFinding(group))
					continue
				}
				directlyEligible[groupIndex] = true
				scratchCandidates[groupIndex] = true
				continue
			}
			result.Findings = append(result.Findings, preflightRefusedGroupFinding(group, preflight))
			continue
		}
		directlyEligible[groupIndex] = true
	}

	eligibleGroups := make([]OperationGroup, 0, len(plan.Groups))
	scratchGroups := []OperationGroup{}
	staleScratchGroups := []OperationGroup{}
	staleTrackedGroups := []OperationGroup{}
	proposedChanges := []resultmodel.RecordedChange{}
	for groupIndex, group := range plan.Groups {
		if !directlyEligible[groupIndex] {
			continue
		}
		// Prerequisites are one level deep: UR closure needs its member moves, and a
		// member may need its parent's metadata repair. Each required code must name
		// a directly eligible group. A duplicated
		// code is never directly eligible.
		if blockerIndex := slices.IndexFunc(group.RequiredGroupCodes, func(requiredCode string) bool {
			requiredIndex, found := groupIndexByCode[requiredCode]
			return !found || !directlyEligible[requiredIndex]
		}); blockerIndex >= 0 {
			result.Findings = append(result.Findings, dependencyRefusedGroupFinding(group, group.RequiredGroupCodes[blockerIndex]))
			continue
		}
		switch {
		case scratchCandidates[groupIndex]:
			scratchGroups = append(scratchGroups, group)
		case group.StaleRun != nil:
			trackedPart, untrackedPart := splitStaleRunGroup(group)
			if options.Commit && len(untrackedPart.Operations) > 0 {
				result.Findings = append(result.Findings, refusedGroupFinding(group, group.StaleRun.RunDirectory, "--commit cannot include untracked stale-run files"))
				continue
			}
			// Order: the full revalidation for every run before the transaction,
			// so a refused run keeps every file; the transaction deletes tracked
			// files; the untracked part is removed after it, each run checked
			// against its planned remainder first.
			if !options.DryRun {
				if reason := revalidateStaleRun(ctx, plan.RepositoryRoot, group.StaleRun); reason != "" {
					result.Findings = append(result.Findings, refusedGroupFinding(group, group.StaleRun.RunDirectory, reason))
					continue
				}
			}
			if len(trackedPart.Operations) > 0 {
				staleTrackedGroups = append(staleTrackedGroups, trackedPart)
				eligibleGroups = append(eligibleGroups, trackedPart)
			}
			if len(untrackedPart.Operations) > 0 {
				staleScratchGroups = append(staleScratchGroups, untrackedPart)
			}
		default:
			eligibleGroups = append(eligibleGroups, group)
		}
		for _, operation := range group.Operations {
			proposedChanges = append(proposedChanges, changeForOperation(operation, true))
		}
	}
	if len(eligibleGroups) == 0 && len(scratchGroups) == 0 && len(staleScratchGroups) == 0 {
		if len(result.Findings) > 0 {
			result.Outcome = resultmodel.OutcomeFindings
		}
		return result
	}
	transactionResult := gittransaction.TransactionResult{Outcome: resultmodel.OutcomeSuccess, Rollback: resultmodel.RollbackResult{Status: resultmodel.RollbackNotNeeded}}
	if len(eligibleGroups) > 0 {
		targetPaths := groupsTargetPaths(eligibleGroups)
		createdDirectories := plannedCreatedDirectories(plan.RepositoryRoot, eligibleGroups)
		transactionResult = gittransaction.ExecuteTransaction(ctx, gittransaction.TransactionOptions{
			RepositoryRoot: plan.RepositoryRoot, TargetPaths: targetPaths, CreatedDirectoryPaths: createdDirectories,
			DryRun: options.DryRun, Commit: options.Commit, CommitMessage: options.CommitMessage, PostCommitVerify: options.PostCommitVerify,
		}, func(recorder *gittransaction.MutationRecorder) error {
			if err := validateMetadataPreimages(plan.RepositoryRoot, eligibleGroups); err != nil {
				return err
			}
			repositoryHandle, rootError := os.OpenRoot(plan.RepositoryRoot)
			if rootError != nil {
				return fmt.Errorf("open rooted repository for cleanup: %w", rootError)
			}
			defer repositoryHandle.Close()
			for _, directory := range createdDirectories {
				if err := repositoryHandle.Mkdir(filepath.FromSlash(directory), 0o755); err != nil {
					return err
				}
				if err := recorder.RecordCreatedDirectory(directory); err != nil {
					return err
				}
			}
			for _, group := range eligibleGroups {
				for _, operation := range group.Operations {
					if err := applyOperation(plan.RepositoryRoot, recorder, operation); err != nil {
						return fmt.Errorf("%s: %w", group.Code, err)
					}
				}
			}
			return nil
		})
	}
	result.Rollback = transactionResult.Rollback
	// A commit that landed with a known id is a success plus a warning, not a failure.
	commitWarnings, commitWarningIndex := 0, 0
	if transactionResult.Failure != nil && transactionResult.CommitSHA != "" {
		commitWarningIndex = len(result.Findings)
		result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "CLEANUP-COMMIT-WARNING", Severity: resultmodel.SeverityWarning,
			AffectedPaths: transactionResult.Failure.Paths, Evidence: []string{transactionResult.Failure.Reason, "commit=" + transactionResult.CommitSHA},
			Fixability: resultmodel.FixabilityManual, AutomationStopReason: "the cleanup commit landed, but a check after it failed. To undo it, run git revert " + transactionResult.CommitSHA,
			NextArgv: []string{"git", "revert", transactionResult.CommitSHA}, VerificationArgv: []string{"git", "show", "--stat", transactionResult.CommitSHA}})
		commitWarnings = 1
	} else if transactionResult.Failure != nil {
		result.Outcome = transactionResult.Outcome
		changeState := "not applied"
		if transactionResult.Outcome == resultmodel.OutcomeRolledBack {
			changeState = "rolled back"
		} else if transactionResult.Outcome == resultmodel.OutcomeRisk {
			changeState = "rollback incomplete"
		}
		result.Changes = relabelChanges(proposedChanges, changeState)
		markGroupChangeState(result.Changes, scratchGroups, "not applied")
		markGroupChangeState(result.Changes, staleScratchGroups, "not applied")
		nextArgv := []string{"do-work-cli", "cleanup", "--dry-run"}
		result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "CLEANUP-TRANSACTION-" + strings.ToUpper(string(transactionResult.Failure.Kind)),
			Severity: resultmodel.SeverityError, AffectedPaths: transactionResult.Failure.Paths, Evidence: []string{transactionResult.Failure.Reason, "commit=" + transactionResult.CommitSHA},
			Fixability: resultmodel.FixabilityManual, AutomationStopReason: "the guarded cleanup transaction did not complete",
			NextArgv: nextArgv, VerificationArgv: []string{"git", "status", "--short"}})
		return result
	}
	if options.DryRun {
		result.Changes = proposedChanges
	} else {
		result.Changes = relabelChanges(proposedChanges, "applied")
		if commitWarnings > 0 {
			markUnappliedMoves(ctx, plan.RepositoryRoot, eligibleGroups, result.Changes, &result.Findings[commitWarningIndex])
		}
	}
	markStaleRunChanges(result.Changes, staleTrackedGroups, "stale-run deletion", options.DryRun)
	markStaleRunChanges(result.Changes, staleScratchGroups, "non-rollback stale-run deletion", options.DryRun)
	if len(scratchGroups) > 0 {
		markConsumedScratchChanges(result.Changes, scratchGroups, options.DryRun)
		if !options.DryRun {
			if scratchError := applyConsumedScratch(plan.RepositoryRoot, scratchGroups); scratchError != nil {
				result.Outcome = resultmodel.OutcomeRisk
				markGroupChangeState(result.Changes, scratchGroups, "non-rollback outcome requires verification")
				markGroupChangeState(result.Changes, staleScratchGroups, "not applied")
				nextArgv := []string{"do-work-cli", "cleanup", "--dry-run"}
				if len(transactionResult.RevertArgv) > 0 {
					nextArgv = transactionResult.RevertArgv
				}
				result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "CONSUMED-SCRATCH-DELETE-RISK", Severity: resultmodel.SeverityError,
					Evidence: []string{scratchError.Error()}, Fixability: resultmodel.FixabilityManual, AutomationStopReason: "spent scratch deletion stopped after a non-rollback mutation",
					NextArgv: nextArgv, VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"}})
				return result
			}
		}
	}
	if len(staleScratchGroups) > 0 && !options.DryRun {
		refusals, groupStates, staleError := applyStaleRunScratch(plan.RepositoryRoot, staleScratchGroups)
		result.Findings = append(result.Findings, refusals...)
		for _, group := range staleScratchGroups {
			markGroupChangeState(result.Changes, []OperationGroup{group}, groupStates[group.Code])
		}
		if staleError != nil {
			result.Outcome = resultmodel.OutcomeRisk
			result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "STALE-RUN-SCRATCH-DELETE-RISK", Severity: resultmodel.SeverityError,
				Evidence: []string{staleError.Error()}, Fixability: resultmodel.FixabilityManual, AutomationStopReason: "stale run deletion stopped after a non-rollback mutation",
				NextArgv: []string{"do-work-cli", "cleanup", "--dry-run"}, VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"}})
			return result
		}
	}
	if !options.DryRun {
		removeEmptySourceDirectories(plan.RepositoryRoot, eligibleGroups)
		removeTrackedStaleRunDirectories(plan.RepositoryRoot, staleTrackedGroups)
	}
	if len(result.Findings) > commitWarnings {
		result.Outcome = resultmodel.OutcomeFindings
	}
	return result
}

// markUnappliedMoves undoes the "applied" label of a move whose postcondition fails after a
// landed commit with a failed check: the source must be gone from HEAD and the worktree and the
// destination must exist. Each such move is named in the warning.
func markUnappliedMoves(ctx context.Context, repositoryRoot string, groups []OperationGroup, changes []resultmodel.RecordedChange, warning *resultmodel.CommandFinding) {
	unapplied := []string{}
	for _, group := range groups {
		for _, operation := range group.Operations {
			if operation.Kind != OperationMove {
				continue
			}
			_, destinationError := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(operation.DestinationPath)))
			if destinationError == nil && !pathPresentInHeadOrWorktree(ctx, repositoryRoot, operation.SourcePath) {
				continue
			}
			for index := range changes {
				if changes[index].Kind == string(OperationMove) && changes[index].Path == operation.DestinationPath {
					changes[index].Detail = "not applied" + strings.TrimPrefix(changes[index].Detail, "applied")
				}
			}
			unapplied = append(unapplied, operation.DestinationPath)
		}
	}
	warning.AffectedPaths = append(warning.AffectedPaths, unapplied...)
	warning.Evidence = append(warning.Evidence, unappliedEvidence(unapplied)...)
}

// pathPresentInHeadOrWorktree reports whether a repository path still exists in the
// worktree or in HEAD.
func pathPresentInHeadOrWorktree(ctx context.Context, repositoryRoot, relativePath string) bool {
	if _, statError := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))); statError == nil {
		return true
	}
	return gitExitSuccess(ctx, repositoryRoot, "cat-file", "-e", "HEAD:"+relativePath)
}

func unappliedEvidence(paths []string) []string {
	evidence := []string{}
	for _, path := range paths {
		evidence = append(evidence, "not applied: "+path)
	}
	return evidence
}

// splitStaleRunGroup divides a stale-run group by its planned split: tracked
// deletions for the Git transaction, untracked ones for the removal after it.
func splitStaleRunGroup(group OperationGroup) (OperationGroup, OperationGroup) {
	tracked := map[string]bool{}
	for _, path := range group.StaleRun.trackedFiles {
		tracked[path] = true
	}
	trackedPart, untrackedPart := group, group
	trackedPart.Operations, untrackedPart.Operations = nil, nil
	for _, operation := range group.Operations {
		if tracked[operation.SourcePath] {
			trackedPart.Operations = append(trackedPart.Operations, operation)
		} else {
			untrackedPart.Operations = append(untrackedPart.Operations, operation)
		}
	}
	return trackedPart, untrackedPart
}

func markConsumedScratchChanges(changes []resultmodel.RecordedChange, groups []OperationGroup, dryRun bool) {
	state := "applied non-rollback spent-scratch deletion"
	if dryRun {
		state = "planned non-rollback spent-scratch deletion"
	}
	markGroupChangeState(changes, groups, state)
}

func markStaleRunChanges(changes []resultmodel.RecordedChange, groups []OperationGroup, label string, dryRun bool) {
	state := "applied " + label
	if dryRun {
		state = "planned " + label
	}
	markGroupChangeState(changes, groups, state)
}

func markGroupChangeState(changes []resultmodel.RecordedChange, groups []OperationGroup, state string) {
	paths := map[string]bool{}
	for _, group := range groups {
		for _, operation := range group.Operations {
			paths[operationPath(operation)] = true
		}
	}
	for index := range changes {
		if paths[changes[index].Path] {
			changes[index].Detail = state
		}
	}
}

func applyOperation(repositoryRoot string, recorder *gittransaction.MutationRecorder, operation CleanupOperation) error {
	sourcePath := filepath.Join(repositoryRoot, filepath.FromSlash(operation.SourcePath))
	if err := validateMetadataPreimages(repositoryRoot, []OperationGroup{{Operations: []CleanupOperation{operation}}}); err != nil {
		return err
	}
	switch operation.Kind {
	case OperationMove:
		if len(operation.Contents) > 0 {
			if err := recorder.RecordTouched(operation.SourcePath); err != nil {
				return err
			}
			if err := atomicfile.ReplaceExisting(sourcePath, operation.Contents); err != nil {
				return err
			}
		}
		if err := recorder.RecordTouched(operation.SourcePath); err != nil {
			return err
		}
		// Ownership of the destination is the successful exclusive create, never the plan.
		// A losing writer receives EEXIST, records nothing, and so cannot roll back over the
		// winner's file.
		return moveWithoutOverwrite(repositoryRoot, operation.SourcePath, operation.DestinationPath, func() error {
			return recorder.RecordCreated(operation.DestinationPath)
		})
	case OperationReplace:
		if err := recorder.RecordTouched(operation.SourcePath); err != nil {
			return err
		}
		return atomicfile.ReplaceExisting(sourcePath, operation.Contents)
	case OperationRewriteLinks:
		contents, err := os.ReadFile(sourcePath)
		if err != nil {
			return fmt.Errorf("read documentation for link rewrite: %w", err)
		}
		// Composed from current bytes, so an earlier group's rewrite of the same document stays.
		updated, _ := markdownlinks.RewriteTargets(contents, operation.SourcePath, operation.LinkMoveTargets, markdownlinks.BlobPrefixFromOrigin(context.Background(), repositoryRoot))
		if err := recorder.RecordTouched(operation.SourcePath); err != nil {
			return err
		}
		return atomicfile.ReplaceExisting(sourcePath, updated)
	case OperationDelete:
		if err := recorder.RecordTouched(operation.SourcePath); err != nil {
			return err
		}
		return os.Remove(sourcePath)
	default:
		return fmt.Errorf("unknown cleanup operation %q", operation.Kind)
	}
}

// moveWithoutOverwrite publishes the destination through an exclusive create, then calls
// registerDestination before deleting the source, so the transaction owns exactly the object
// this process created. A failing registerDestination removes only that object and leaves the
// source in place.
func moveWithoutOverwrite(repositoryRoot, sourceRelativePath, destinationRelativePath string, registerDestination func() error) error {
	sourcePath := filepath.Join(repositoryRoot, filepath.FromSlash(sourceRelativePath))
	destinationPath := filepath.Join(repositoryRoot, filepath.FromSlash(destinationRelativePath))
	sourceInfo, statError := os.Lstat(sourcePath)
	if statError != nil || !sourceInfo.Mode().IsRegular() {
		return fmt.Errorf("move source %s is not a regular file: %v", sourcePath, statError)
	}
	sourceContents, readError := os.ReadFile(sourcePath)
	if readError != nil {
		return fmt.Errorf("read move source %s: %w", sourcePath, readError)
	}
	afterReadInfo, afterReadError := os.Lstat(sourcePath)
	if afterReadError != nil || !afterReadInfo.Mode().IsRegular() || !os.SameFile(sourceInfo, afterReadInfo) {
		return fmt.Errorf("move source %s changed during read", sourcePath)
	}
	repositoryHandle, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return fmt.Errorf("open rooted repository for move: %w", rootError)
	}
	defer repositoryHandle.Close()
	destinationDirectory := filepath.ToSlash(filepath.Dir(filepath.FromSlash(destinationRelativePath)))
	destinationDirectoryInfo, directoryStatError := repositoryHandle.Lstat(filepath.FromSlash(destinationDirectory))
	if directoryStatError != nil || !destinationDirectoryInfo.IsDir() || destinationDirectoryInfo.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("move destination directory %s is not a contained real directory", destinationDirectory)
	}
	destinationHandle, directoryRootError := repositoryHandle.OpenRoot(filepath.FromSlash(destinationDirectory))
	if directoryRootError != nil {
		return fmt.Errorf("open rooted move destination %s: %w", destinationDirectory, directoryRootError)
	}
	defer destinationHandle.Close()
	openedDirectoryInfo, openedStatError := destinationHandle.Stat(".")
	if openedStatError != nil || !os.SameFile(destinationDirectoryInfo, openedDirectoryInfo) {
		return fmt.Errorf("move destination directory %s changed while opening", destinationDirectory)
	}
	destinationName := filepath.Base(destinationRelativePath)
	if _, createError := atomicfile.CreateExclusiveAt(destinationHandle, destinationName, sourceContents, sourceInfo.Mode()); createError != nil {
		return fmt.Errorf("publish move destination %s without overwrite: %w", destinationPath, createError)
	}
	currentDirectoryInfo, currentDirectoryError := repositoryHandle.Lstat(filepath.FromSlash(destinationDirectory))
	if currentDirectoryError != nil || !currentDirectoryInfo.IsDir() || !os.SameFile(destinationDirectoryInfo, currentDirectoryInfo) {
		_ = destinationHandle.Remove(destinationName)
		return fmt.Errorf("move destination directory %s changed before publication", destinationDirectory)
	}
	currentContents, currentReadError := os.ReadFile(sourcePath)
	currentInfo, currentStatError := os.Lstat(sourcePath)
	if currentReadError != nil || currentStatError != nil || !currentInfo.Mode().IsRegular() || !os.SameFile(sourceInfo, currentInfo) || sha256.Sum256(currentContents) != sha256.Sum256(sourceContents) {
		_ = destinationHandle.Remove(destinationName)
		return fmt.Errorf("move source %s changed before deletion", sourcePath)
	}
	destinationRegistered := false
	if registerDestination != nil {
		if registerError := registerDestination(); registerError != nil {
			_ = destinationHandle.Remove(destinationName)
			return registerError
		}
		destinationRegistered = true
	}
	if removeError := os.Remove(sourcePath); removeError != nil {
		if !destinationRegistered {
			_ = destinationHandle.Remove(destinationName)
		}
		// A registered destination is owned by the transaction, whose rollback proves the
		// object is still the one this process published before removing it.
		return fmt.Errorf("remove move source %s: %w", sourcePath, removeError)
	}
	return nil
}

func groupTargetPaths(group OperationGroup) []string {
	return groupsTargetPaths([]OperationGroup{group})
}

func groupsTargetPaths(groups []OperationGroup) []string {
	paths := map[string]bool{}
	for _, group := range groups {
		for _, operation := range group.Operations {
			if operation.SourcePath != "" {
				paths[operation.SourcePath] = true
			}
			if operation.DestinationPath != "" {
				paths[operation.DestinationPath] = true
			}
		}
	}
	result := make([]string, 0, len(paths))
	for path := range paths {
		result = append(result, path)
	}
	sort.Strings(result)
	return result
}

func existingDestination(repositoryRoot string, group OperationGroup) string {
	for _, operation := range group.Operations {
		if operation.DestinationPath == "" {
			continue
		}
		if _, err := os.Lstat(filepath.Join(repositoryRoot, filepath.FromSlash(operation.DestinationPath))); err == nil {
			return operation.DestinationPath
		}
	}
	return ""
}

func plannedCreatedDirectories(repositoryRoot string, groups []OperationGroup) []string {
	directories := map[string]bool{}
	for _, group := range groups {
		for _, operation := range group.Operations {
			if operation.DestinationPath == "" {
				continue
			}
			directory := filepath.Dir(filepath.FromSlash(operation.DestinationPath))
			for directory != "." {
				if _, err := os.Lstat(filepath.Join(repositoryRoot, directory)); err == nil {
					break
				}
				directories[filepath.ToSlash(directory)] = true
				directory = filepath.Dir(directory)
			}
		}
	}
	result := make([]string, 0, len(directories))
	for directory := range directories {
		result = append(result, directory)
	}
	sort.Slice(result, func(left, right int) bool {
		leftDepth, rightDepth := strings.Count(result[left], "/"), strings.Count(result[right], "/")
		if leftDepth != rightDepth {
			return leftDepth < rightDepth
		}
		return result[left] < result[right]
	})
	return result
}

func removeEmptySourceDirectories(repositoryRoot string, groups []OperationGroup) {
	directories := map[string]bool{}
	preserved := map[string]bool{}
	for _, relativeRoot := range []string{"do-work", "do-work/queue", "do-work/working", "do-work/user-requests", "do-work/archive", "do-work/runs"} {
		preserved[filepath.Join(repositoryRoot, filepath.FromSlash(relativeRoot))] = true
	}
	for _, group := range groups {
		for _, operation := range group.Operations {
			if operation.Kind != OperationMove && operation.Kind != OperationDelete {
				continue
			}
			directory := filepath.Dir(filepath.Join(repositoryRoot, filepath.FromSlash(operation.SourcePath)))
			for directory != repositoryRoot && strings.HasPrefix(directory, repositoryRoot+string(filepath.Separator)) {
				directories[directory] = true
				directory = filepath.Dir(directory)
			}
		}
	}
	ordered := make([]string, 0, len(directories))
	for directory := range directories {
		ordered = append(ordered, directory)
	}
	sort.Slice(ordered, func(left, right int) bool {
		return strings.Count(ordered[left], string(filepath.Separator)) > strings.Count(ordered[right], string(filepath.Separator))
	})
	for _, directory := range ordered {
		if preserved[directory] {
			continue
		}
		_ = os.Remove(directory)
	}
}

func relabelChanges(changes []resultmodel.RecordedChange, state string) []resultmodel.RecordedChange {
	result := make([]resultmodel.RecordedChange, len(changes))
	for index, change := range changes {
		change.Detail = state + strings.TrimPrefix(change.Detail, "planned")
		result[index] = change
	}
	return result
}

func isUntrackedConsumedScratch(ctx context.Context, repositoryRoot string, group OperationGroup) bool {
	if group.PassNumber != 4 || len(group.Operations) == 0 {
		return false
	}
	if _, err := cleanupGit(ctx, repositoryRoot, "rev-parse", "--is-inside-work-tree"); err != nil {
		return false
	}
	for _, operation := range group.Operations {
		if operation.Kind != OperationDelete {
			return false
		}
		if _, err := cleanupGit(ctx, repositoryRoot, "ls-files", "--error-unmatch", "--", operation.SourcePath); err == nil {
			return false
		}
	}
	return true
}

func applyConsumedScratch(repositoryRoot string, groups []OperationGroup) error {
	repositoryHandle, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return rootError
	}
	defer repositoryHandle.Close()
	for _, group := range groups {
		if len(group.Operations) == 0 {
			continue
		}
		runDirectory := filepath.Dir(group.Operations[0].SourcePath)
		manifestRelativePath := filepath.Join(runDirectory, "manifest.md")
		manifestBytes, readError := rootedfs.ReadFile(repositoryHandle, filepath.FromSlash(manifestRelativePath))
		if readError != nil || !manifestIsConsumed(manifestBytes) {
			return fmt.Errorf("%s no longer has an exact consumed manifest", runDirectory)
		}
		planned := map[string]bool{}
		for _, operation := range group.Operations {
			planned[operation.SourcePath] = true
		}
		actual := map[string]bool{}
		walkError := fs.WalkDir(repositoryHandle.FS(), filepath.ToSlash(runDirectory), func(path string, entry fs.DirEntry, entryError error) error {
			if entryError != nil {
				return entryError
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("symlink %s entered consumed scratch", path)
			}
			if entry.IsDir() {
				return nil
			}
			if !entry.Type().IsRegular() {
				return fmt.Errorf("special file %s entered consumed scratch", path)
			}
			actual[filepath.ToSlash(path)] = true
			return nil
		})
		if walkError != nil || len(actual) != len(planned) {
			return fmt.Errorf("%s changed after planning: %v", runDirectory, walkError)
		}
		for path := range actual {
			if !planned[path] {
				return fmt.Errorf("%s gained unplanned path %s", runDirectory, path)
			}
		}
		for _, operation := range group.Operations {
			if removeError := repositoryHandle.Remove(filepath.FromSlash(operation.SourcePath)); removeError != nil {
				return removeError
			}
		}
	}
	removeEmptySourceDirectories(repositoryRoot, groups)
	return nil
}

func manifestIsConsumed(contents []byte) bool {
	for _, line := range strings.Split(string(contents), "\n") {
		name, value, found := strings.Cut(strings.TrimSpace(line), ":")
		if found && strings.EqualFold(strings.TrimSpace(name), "status") {
			return strings.EqualFold(strings.TrimSpace(value), "consumed")
		}
	}
	return false
}

func changeForOperation(operation CleanupOperation, dryRun bool) resultmodel.RecordedChange {
	detailPrefix := "applied"
	if dryRun {
		detailPrefix = "planned"
	}
	if operation.MetadataEvidence != "" {
		detailPrefix += " " + operation.MetadataEvidence + ";"
	}
	switch operation.Kind {
	case OperationMove:
		return resultmodel.RecordedChange{Path: operation.DestinationPath, Kind: string(operation.Kind), Detail: detailPrefix + " move from " + operation.SourcePath}
	case OperationReplace:
		return resultmodel.RecordedChange{Path: operation.SourcePath, Kind: string(operation.Kind), Detail: detailPrefix + " atomic replacement"}
	case OperationRewriteLinks:
		return resultmodel.RecordedChange{Path: operation.SourcePath, Kind: string(operation.Kind), Detail: detailPrefix + " documentation link rewrite"}
	default:
		return resultmodel.RecordedChange{Path: operation.SourcePath, Kind: string(operation.Kind), Detail: detailPrefix + " consumed scratch deletion"}
	}
}

func refusedGroupFinding(group OperationGroup, path, reason string) resultmodel.CommandFinding {
	paths := []string{}
	nextArgv := []string{"git", "status", "--short"}
	if path != "" {
		paths = append(paths, path)
		nextArgv = append(nextArgv, "--", path)
	}
	ids := []string{}
	if group.AffectedID != "" {
		ids = append(ids, group.AffectedID)
	}
	return resultmodel.CommandFinding{Code: "CLEANUP-GROUP-REFUSED", Severity: resultmodel.SeverityWarning, AffectedIDs: ids, AffectedPaths: paths,
		Evidence: []string{group.Code + ": " + reason}, Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "this operation group did not pass exact-target guards",
		NextArgv: nextArgv, VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"}}
}

func consumedScratchCommitRefusedFinding(group OperationGroup) resultmodel.CommandFinding {
	paths := groupTargetPaths(group)
	ids := []string{}
	if group.AffectedID != "" {
		ids = append(ids, group.AffectedID)
	}
	verificationArgv := append([]string{"git", "status", "--short", "--"}, paths...)
	return resultmodel.CommandFinding{Code: "CLEANUP-GROUP-REFUSED", Severity: resultmodel.SeverityWarning, AffectedIDs: ids, AffectedPaths: paths,
		Evidence:   []string{group.Code + ": --commit cannot delete entirely untracked consumed scratch because Git cannot include its deletion in the requested commit"},
		Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "this untracked scratch group cannot participate in commit mode",
		VerificationArgv: verificationArgv}
}

func preflightRefusedGroupFinding(group OperationGroup, preflight gittransaction.TargetPreflight) resultmodel.CommandFinding {
	preflightResult := gittransaction.BuildCommandResult("cleanup", gittransaction.TransactionResult{
		Outcome:        resultmodel.OutcomeRefused,
		RepositoryRoot: preflight.RepositoryRoot,
		Failure:        preflight.Failure,
	})
	finding := preflightResult.Findings[0]
	failureCode := finding.Code
	failureEvidence := strings.Join(finding.Evidence, "; ")
	finding.Code = "CLEANUP-GROUP-REFUSED"
	finding.AffectedIDs = nil
	if group.AffectedID != "" {
		finding.AffectedIDs = []string{group.AffectedID}
	}
	finding.Evidence = []string{group.Code + ": " + failureCode + ": " + failureEvidence}
	return finding
}

func dependencyRefusedGroupFinding(group OperationGroup, blockingCode string) resultmodel.CommandFinding {
	ids := []string{}
	if group.AffectedID != "" {
		ids = append(ids, group.AffectedID)
	}
	if blockingCode == "" {
		blockingCode = "<empty>"
	}
	return resultmodel.CommandFinding{Code: "CLEANUP-GROUP-REFUSED", Severity: resultmodel.SeverityWarning, AffectedIDs: ids,
		Evidence: []string{group.Code + ": prerequisite " + blockingCode + " blocked cleanup: it is not exactly one group that passed direct preflight"}, Fixability: resultmodel.FixabilityRefused,
		AutomationStopReason: "this operation group has a prerequisite that is not eligible",
		NextArgv:             []string{"do-work-cli", "cleanup", "--dry-run"}, VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"}}
}

// Validate the agent's original bytes even when another commit made a stale
// proposal look clean to Git. The transaction repeats this before its first write.
func validateMetadataPreimages(repositoryRoot string, groups []OperationGroup) error {
	for _, group := range groups {
		for _, operation := range group.Operations {
			if operation.ExpectedSHA256 == "" {
				continue
			}
			path := filepath.Join(repositoryRoot, filepath.FromSlash(operation.SourcePath))
			info, err := os.Lstat(path)
			if err != nil || !info.Mode().IsRegular() {
				return fmt.Errorf("metadata source %s is no longer a regular file", operation.SourcePath)
			}
			contents, err := os.ReadFile(path)
			if err != nil || fmt.Sprintf("%x", sha256.Sum256(contents)) != operation.ExpectedSHA256 {
				return fmt.Errorf("metadata source %s changed after planning", operation.SourcePath)
			}
		}
	}
	return nil
}
