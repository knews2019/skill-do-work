package cleanup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/atomicfile"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/gittransaction"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// Test seams. Production leaves the two hooks nil.
var (
	// retireNow is the clock that ages every UR (D-04).
	retireNow = time.Now
	// beforeRetireDelete runs before each file deletion inside the transaction; an error
	// rolls the whole run back.
	beforeRetireDelete func(path string) error
	// afterRetirePlan runs between the plan and the transaction, where a concurrent writer
	// could change the repository.
	afterRetirePlan func()
)

var errRetirePlanChanged = errors.New("the repository changed after the plan")

// commitRetirePlan deletes, writes the lookup lines, rewrites links and commits in one
// gittransaction (never ApplyPlan, whose groups apply independently). Any error inside the
// mutation rolls every change back, so no line exists without its deletion and no deletion
// without its line (D-10). The plan is checked again on a fresh read before the first change
// (D-11).
func commitRetirePlan(ctx context.Context, plan *retirePlan, result resultmodel.CommandResult) resultmodel.CommandResult {
	if afterRetirePlan != nil {
		afterRetirePlan()
	}
	targetPaths := append(append(slices.Clone(plan.deletePaths), retiredListPath), plan.documentPaths...)
	candidateIDs := []string{}
	for _, candidate := range plan.eligible {
		candidateIDs = append(candidateIDs, candidate.candidateID)
	}
	planChange := ""
	checked := false
	transaction := gittransaction.ExecuteTransaction(ctx, gittransaction.TransactionOptions{
		RepositoryRoot: plan.repositoryRoot, TargetPaths: targetPaths, Commit: true,
		CommitMessage: fmt.Sprintf("do-work: retire %d archived candidates (%s)", len(candidateIDs), strings.Join(candidateIDs, ", ")),
	}, func(recorder *gittransaction.MutationRecorder) error {
		checked = true
		if planChange = plan.recheck(ctx); planChange != "" {
			return errRetirePlanChanged
		}
		root, err := os.OpenRoot(plan.repositoryRoot)
		if err != nil {
			return err
		}
		defer root.Close()
		if err := writeRetiredList(plan, recorder); err != nil {
			return err
		}
		for _, deletePath := range plan.deletePaths {
			if beforeRetireDelete != nil {
				if err := beforeRetireDelete(deletePath); err != nil {
					return err
				}
			}
			if expected := plan.deliverableFiles[deletePath]; expected != nil {
				info, err := root.Lstat(filepath.FromSlash(deletePath))
				if err != nil || !os.SameFile(info, expected) || info.Mode() != expected.Mode() || info.Size() != expected.Size() || !info.ModTime().Equal(expected.ModTime()) {
					planChange = deletePath + " changed before removal"
					return errRetirePlanChanged
				}
			}
			if err := recorder.RecordTouched(deletePath); err != nil {
				return err
			}
			if err := root.Remove(filepath.FromSlash(deletePath)); err != nil {
				return err
			}
		}
		for _, documentPath := range plan.documentPaths {
			if err := recorder.RecordTouched(documentPath); err != nil {
				return err
			}
			if err := atomicfile.ReplaceExisting(filepath.Join(plan.repositoryRoot, filepath.FromSlash(documentPath)), plan.documentRewrites[documentPath]); err != nil {
				return err
			}
		}
		return verifyRetiredList(plan)
	})
	result.Rollback = transaction.Rollback
	// A commit that landed with a known id is a success, even when a check after it failed.
	if transaction.CommitSHA == "" {
		// A newly dirty target can fail Git preflight before the callback.
		if !checked && len(plan.deliverableFiles) > 0 {
			planChange = plan.recheck(ctx)
		}
		reason := "the transaction made no commit"
		var failedPaths []string
		if transaction.Failure != nil {
			reason, failedPaths = transaction.Failure.Reason, transaction.Failure.Paths
		}
		finding := resultmodel.CommandFinding{Code: "RETIRE-TRANSACTION-FAILED", Severity: resultmodel.SeverityError, AffectedIDs: candidateIDs,
			AffectedPaths: failedPaths, Evidence: []string{reason}, Fixability: resultmodel.FixabilityManual,
			AutomationStopReason: "retire changed nothing it could not roll back; read the reason, fix it, and plan again",
			NextArgv:             []string{"git", "status", "--short"}, VerificationArgv: retireDryRunArgv}
		result.Outcome = transaction.Outcome
		if planChange != "" {
			finding.Code, finding.Evidence = "RETIRE-PLAN-CHANGED", []string{planChange}
			finding.AutomationStopReason = "the repository changed between the plan and the first deletion; nothing was changed"
			if transaction.Outcome == resultmodel.OutcomeRolledBack {
				result.Outcome = resultmodel.OutcomeRefused
			}
		}
		if transaction.Failure != nil && transaction.Failure.Kind == gittransaction.FailureCommittedRisk {
			finding.AutomationStopReason = "retire could not identify its commit. Inspect the repository history before recovery."
			finding.NextArgv = []string{"git", "reflog"}
		}
		if result.Outcome == resultmodel.OutcomeSuccess {
			result.Outcome = resultmodel.OutcomeFailure
		}
		result.Findings = append(result.Findings, finding)
		return result
	}
	for _, candidate := range plan.eligible {
		if !candidate.singleRecord {
			removeEmptyRetiredDirectories(filepath.Join(plan.repositoryRoot, filepath.FromSlash(candidate.boundaryPath)))
		}
	}
	plan.removeEmptyDeliverableDirectories()
	// A known commit id does not prove each deletion applied: after a failed check, a deletion
	// counts as applied only when the path is gone from HEAD and the worktree.
	unapplied := []string{}
	for index := range result.Changes {
		change := &result.Changes[index]
		if transaction.Failure != nil && change.Kind == "delete" && pathPresentInHeadOrWorktree(ctx, plan.repositoryRoot, change.Path) {
			change.Detail = "not applied"
			unapplied = append(unapplied, change.Path)
			continue
		}
		change.Detail = "applied"
	}
	result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "RETIRE-COMMITTED", Severity: resultmodel.SeverityInfo,
		AffectedIDs: candidateIDs, AffectedPaths: []string{retiredListPath},
		Evidence: []string{"commit=" + transaction.CommitSHA, "heading=" + repositorymodel.FormatRetiredBatchHeading(plan.batchCommit, plan.now),
			"undo: git revert " + transaction.CommitSHA},
		Fixability: resultmodel.FixabilityAutomatic, NextArgv: []string{"git", "show", "--stat", transaction.CommitSHA}, VerificationArgv: retireDryRunArgv})
	if transaction.Failure != nil {
		result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "RETIRE-COMMIT-WARNING", Severity: resultmodel.SeverityWarning,
			AffectedIDs: candidateIDs, AffectedPaths: append(slices.Clone(transaction.Failure.Paths), unapplied...),
			Evidence:   append([]string{transaction.Failure.Reason, "commit=" + transaction.CommitSHA}, unappliedEvidence(unapplied)...),
			Fixability: resultmodel.FixabilityManual, AutomationStopReason: "the retire commit landed, but a check after it failed. To undo it, run git revert " + transaction.CommitSHA,
			NextArgv: []string{"git", "revert", transaction.CommitSHA}, VerificationArgv: []string{"git", "show", "--stat", transaction.CommitSHA}})
	}
	return result
}

func (plan *retirePlan) recheck(ctx context.Context) string {
	fresh, refusal := buildRetirePlan(ctx, plan.repositoryRoot, plan.now, plan.olderThanDays)
	if refusal != nil {
		return refusal.Code + ": " + strings.Join(refusal.Evidence, "; ")
	}
	return plan.differenceFrom(fresh)
}

// differenceFrom names the first way a fresh plan differs from this one, or "" when the
// commit, the eligible set, the inventories, the lookup text and every rewrite still match.
func (plan *retirePlan) differenceFrom(fresh *retirePlan) string {
	eligibleIDs := func(candidates []*retireCandidate) []string {
		ids := []string{}
		for _, candidate := range candidates {
			ids = append(ids, candidate.candidateID)
		}
		return ids
	}
	switch {
	case fresh.batchCommit != plan.batchCommit:
		return "HEAD moved from " + plan.batchCommit + " to " + fresh.batchCommit
	case !slices.Equal(eligibleIDs(plan.eligible), eligibleIDs(fresh.eligible)):
		return fmt.Sprintf("the eligible candidates changed from %v to %v", eligibleIDs(plan.eligible), eligibleIDs(fresh.eligible))
	case !slices.Equal(plan.deletePaths, fresh.deletePaths):
		return "the file inventory of the eligible candidates changed"
	case !bytes.Equal(plan.retiredAfter, fresh.retiredAfter):
		return retiredListPath + " changed"
	case !slices.Equal(plan.documentPaths, fresh.documentPaths):
		return "the documents whose links point into the candidates changed"
	}
	if plan.expectedPlan() != fresh.expectedPlan() {
		return "the deliverable inventory changed"
	}
	for i, entry := range plan.deliverables {
		if entry.hold != "" {
			continue
		}
		if i >= len(fresh.deliverables) || fresh.deliverables[i].path != entry.path {
			return "the deliverable entries changed"
		}
		if reason := inventoryDifference(entry.inventory, fresh.deliverables[i].inventory); reason != "" {
			return reason
		}
	}
	for _, documentPath := range plan.documentPaths {
		if !bytes.Equal(plan.documentRewrites[documentPath], fresh.documentRewrites[documentPath]) {
			return documentPath + " changed"
		}
	}
	return ""
}

func writeRetiredList(plan *retirePlan, recorder *gittransaction.MutationRecorder) error {
	if plan.retiredExisted {
		if err := recorder.RecordTouched(retiredListPath); err != nil {
			return err
		}
		return atomicfile.ReplaceExisting(filepath.Join(plan.repositoryRoot, filepath.FromSlash(retiredListPath)), plan.retiredAfter)
	}
	if err := recorder.RecordCreationIntent(retiredListPath); err != nil {
		return err
	}
	archiveRoot, err := os.OpenRoot(filepath.Join(plan.repositoryRoot, "do-work", "archive"))
	if err != nil {
		return err
	}
	defer archiveRoot.Close()
	createdInfo, err := atomicfile.CreateExclusiveAt(archiveRoot, filepath.Base(retiredListPath), plan.retiredAfter, 0o644)
	if err != nil {
		return err
	}
	return recorder.RecordPublishedCreation(retiredListPath, createdInfo, plan.retiredAfter)
}

// verifyRetiredList reads the written list back through the shared parser: it must list
// exactly the old ids plus the retired ones, and each retired id must look up to its planned
// path and the batch commit. A writer that drifted from the grammar fails here, inside the
// transaction, so the run rolls back.
func verifyRetiredList(plan *retirePlan) error {
	written, err := os.ReadFile(filepath.Join(plan.repositoryRoot, filepath.FromSlash(retiredListPath)))
	if err != nil {
		return err
	}
	records := repositorymodel.ParseRetiredRecords(string(written))
	wantKeys := slices.Clone(plan.retiredKeys)
	wantLookups := map[string]string{}
	for _, candidate := range plan.eligible {
		if !candidate.singleRecord {
			wantLookups[candidate.candidateID] = candidate.boundaryPath + "/"
		}
		for _, member := range candidate.members {
			wantLookups[retireRequestID(member)] = "do-work/" + member.RelativePath
		}
	}
	for id, wantPath := range wantLookups {
		kind, number, _ := repositorymodel.ParseRecordID(id)
		wantKeys = append(wantKeys, kind+"-"+strconv.Itoa(number))
		lookup, found := records.Lookup(id)
		if !found || lookup.Path != wantPath || lookup.Commit != plan.batchCommit {
			return fmt.Errorf("%s reads back %s as %+v, want path %s and commit %s", retiredListPath, id, lookup, wantPath, plan.batchCommit)
		}
	}
	gotKeys := records.IDKeys()
	sort.Strings(gotKeys)
	sort.Strings(wantKeys)
	if !slices.Equal(gotKeys, slices.Compact(wantKeys)) {
		return fmt.Errorf("%s reads back ids %v, want %v", retiredListPath, gotKeys, wantKeys)
	}
	return nil
}

// removeEmptyRetiredDirectories removes the directories the deletions left empty, deepest
// first. A directory that still holds anything stays.
func removeEmptyRetiredDirectories(folderPath string) {
	directories := []string{}
	_ = filepath.WalkDir(folderPath, func(walkedPath string, entry fs.DirEntry, entryError error) error {
		if entryError == nil && entry.IsDir() {
			directories = append(directories, walkedPath)
		}
		return nil
	})
	sort.Slice(directories, func(left, right int) bool { return len(directories[left]) > len(directories[right]) })
	for _, directory := range directories {
		_ = os.Remove(directory)
	}
}
