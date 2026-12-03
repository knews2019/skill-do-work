package corehelpers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/cleanup"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func handleHandoffSurvey(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	integrationBranch := ""
	for index := 0; index < len(arguments); index++ {
		if arguments[index] == "--integration-branch" || strings.HasPrefix(arguments[index], "--integration-branch=") {
			value, err := optionValue(arguments, &index, "--integration-branch")
			if err != nil {
				return usageResult(CommandHandoffSurvey, err.Error())
			}
			integrationBranch = value
		} else {
			return usageResult(CommandHandoffSurvey, "unknown option "+arguments[index])
		}
	}
	if integrationBranch == "" {
		for _, candidate := range []string{"main", "master", "trunk"} {
			if _, err := gitOutput(executionContext.RepositoryRoot, "rev-parse", "--verify", "--quiet", "refs/heads/"+candidate); err == nil {
				integrationBranch = candidate
				break
			}
		}
	}
	if integrationBranch == "" {
		return usageResult(CommandHandoffSurvey, "no integration branch found")
	}
	if _, err := gitOutput(executionContext.RepositoryRoot, "rev-parse", "--verify", "--quiet", "refs/heads/"+integrationBranch); err != nil {
		return usageResult(CommandHandoffSurvey, "integration branch does not resolve")
	}
	findings := []resultmodel.CommandFinding{helperFinding("HANDOFF-INTEGRATION-BRANCH", resultmodel.SeverityInfo, nil, integrationBranch, resultmodel.FixabilityAutomatic, "", nil, []string{"git", "rev-parse", "--verify", "refs/heads/" + integrationBranch})}
	history, err := gitOutput(executionContext.RepositoryRoot, "log", "-15", "-z", "--format=%H%x00%s")
	if err != nil {
		return usageResult(CommandHandoffSurvey, err.Error())
	}
	historyFields := nonemptyNULFields(history)
	for index := 0; index+1 < len(historyFields); index += 2 {
		findings = append(findings, resultmodel.CommandFinding{Code: "HANDOFF-RECENT-COMMIT", Severity: resultmodel.SeverityInfo, AffectedIDs: []string{historyFields[index]}, Evidence: []string{"subject=" + historyFields[index+1]}, Fixability: resultmodel.FixabilityAutomatic, VerificationArgv: []string{"git", "show", "--stat", historyFields[index]}})
	}
	for _, branchSet := range []struct {
		code string
		flag string
	}{{"HANDOFF-MERGED-BUILDER", "--merged"}, {"HANDOFF-UNMERGED-BUILDER", "--no-merged"}} {
		output, branchError := gitOutput(executionContext.RepositoryRoot, "branch", "--format=%(refname:short)", branchSet.flag, integrationBranch, "--list", "worktree-agent-*")
		if branchError != nil {
			return usageResult(CommandHandoffSurvey, branchError.Error())
		}
		for _, branch := range nonblankLines(output) {
			findings = append(findings, resultmodel.CommandFinding{Code: branchSet.code, Severity: resultmodel.SeverityInfo, AffectedIDs: []string{branch}, Evidence: []string{"branch=" + branch}, Fixability: resultmodel.FixabilityAutomatic, VerificationArgv: []string{"git", "branch", branchSet.flag, integrationBranch, "--list", branch}})
		}
	}
	porcelain, err := gitOutput(executionContext.RepositoryRoot, "worktree", "list", "--porcelain")
	if err != nil {
		return usageResult(CommandHandoffSurvey, err.Error())
	}
	mainRoot := ""
	for _, record := range strings.Split(strings.TrimSpace(string(porcelain)), "\n\n") {
		worktreePath, head, branch := "", "", ""
		for _, line := range strings.Split(record, "\n") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				worktreePath = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "HEAD "):
				head = strings.TrimPrefix(line, "HEAD ")
			case strings.HasPrefix(line, "branch "):
				branch = strings.TrimPrefix(line, "branch refs/heads/")
			}
		}
		if worktreePath == "" {
			continue
		}
		if mainRoot == "" {
			mainRoot = worktreePath // the first porcelain record is the main tree
		}
		findings = append(findings, resultmodel.CommandFinding{Code: "HANDOFF-WORKTREE", Severity: resultmodel.SeverityInfo, AffectedIDs: nonemptyStrings(branch, head), AffectedPaths: []string{worktreePath}, Evidence: []string{"path=" + worktreePath, "head=" + head, "branch=" + branch}, Fixability: resultmodel.FixabilityAutomatic, VerificationArgv: []string{"git", "-C", worktreePath, "rev-parse", "HEAD"}})
		if info, err := os.Stat(worktreePath); err != nil || !info.IsDir() {
			findings = append(findings, helperFinding("HANDOFF-WORKTREE-MISSING", resultmodel.SeverityWarning, []string{worktreePath}, "worktree path is missing or prunable", resultmodel.FixabilityManual, "prune or restore the worktree", []string{"git", "worktree", "prune", "--dry-run"}, nil))
			continue
		}
		// The dirt reader cleanup uses: status minus the links `worktree new` created, plus
		// the index entries whose changes status hides.
		dirtyPaths, flagTags, err := cleanup.WorktreeDirtyPaths(context.Background(), mainRoot, worktreePath)
		if err != nil {
			return usageResult(CommandHandoffSurvey, fmt.Sprintf("status %s: %v", worktreePath, err))
		}
		relative := worktreePath
		if value, err := filepath.Rel(executionContext.RepositoryRoot, worktreePath); err == nil {
			relative = value
		}
		if len(dirtyPaths) == 0 {
			findings = append(findings, helperFinding("HANDOFF-WORKTREE-CLEAN", resultmodel.SeverityInfo, []string{relative}, "clean", resultmodel.FixabilityManual, "", nil, []string{"git", "-C", worktreePath, "status", "--short", "--untracked-files=all"}))
			continue
		}
		for _, dirtyPath := range dirtyPaths {
			evidence := []string{"worktree=" + strconv.Quote(worktreePath), "path=" + strconv.Quote(dirtyPath)}
			verificationArgv := []string{"git", "-C", worktreePath, "status", "--short", "--", dirtyPath}
			// Status and diff print nothing for a flagged entry; ls-files -v shows its flag.
			if flagTag := flagTags[dirtyPath]; flagTag != "" {
				evidence = append(evidence, "flag="+flagTag)
				verificationArgv = []string{"git", "-C", worktreePath, "ls-files", "-v", "--", dirtyPath}
			}
			findings = append(findings, resultmodel.CommandFinding{Code: "HANDOFF-WORKTREE-DIRTY", Severity: resultmodel.SeverityWarning, AffectedPaths: []string{dirtyPath}, Evidence: evidence, Fixability: resultmodel.FixabilityManual, AutomationStopReason: "this exact dirty path requires disposition before handoff", NextArgv: []string{"git", "-C", worktreePath, "diff", "--", dirtyPath}, VerificationArgv: verificationArgv})
		}
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: findings}
}

func nonemptyNULFields(contents []byte) []string {
	fields := []string{}
	for _, field := range strings.Split(string(contents), "\x00") {
		if field = strings.TrimSpace(field); field != "" {
			fields = append(fields, field)
		}
	}
	return fields
}

func nonemptyStrings(values ...string) []string {
	result := []string{}
	for _, value := range values {
		if value != "" {
			result = append(result, value)
		}
	}
	return result
}
