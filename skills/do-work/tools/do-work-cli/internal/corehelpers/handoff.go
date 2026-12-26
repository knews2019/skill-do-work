package corehelpers

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/cleanup"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type handoffWorktreeRecord struct {
	path   string
	head   string
	branch string
}

// handoffCommitListLimit caps the commits listed per worktree, so one long branch cannot push
// the main checkout's dirty files past an agent's tool-output limit. The ahead count stays exact.
const handoffCommitListLimit = 20

type handoffCommitRecord struct {
	sha     string
	subject string
}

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
	porcelain, err := gitOutput(executionContext.RepositoryRoot, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return usageResult(CommandHandoffSurvey, err.Error())
	}
	worktrees := parseWorktreeRecords(porcelain)
	mainRoot := ""
	if len(worktrees) > 0 {
		mainRoot = worktrees[0].path // the first porcelain record is the main tree
	}

	findings := []resultmodel.CommandFinding{helperFinding("HANDOFF-INTEGRATION-BRANCH", resultmodel.SeverityInfo, nil, integrationBranch, resultmodel.FixabilityAutomatic, "", nil, []string{"git", "rev-parse", "--verify", "refs/heads/" + integrationBranch})}

	// Emit linked worktrees first (commits ahead + status) so they are never buried
	// behind the 15 main-branch commits or main-tree dirty files.
	for _, linked := range worktrees[min(1, len(worktrees)):] {
		findings = append(findings, surveyWorktree(executionContext.RepositoryRoot, mainRoot, integrationBranch, linked)...)
	}

	// Keep the worktree-agent-* branch check for orphaned branches whose worktree folder is gone.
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

	history, err := gitOutput(executionContext.RepositoryRoot, "log", "-15", "-z", "--format=%H%x1f%s", "refs/heads/"+integrationBranch)
	if err != nil {
		return usageResult(CommandHandoffSurvey, err.Error())
	}
	for _, commit := range parseCommitRecords(history) {
		findings = append(findings, resultmodel.CommandFinding{Code: "HANDOFF-RECENT-COMMIT", Severity: resultmodel.SeverityInfo, AffectedIDs: []string{commit.sha}, Evidence: []string{"subject=" + commit.subject}, Fixability: resultmodel.FixabilityAutomatic, VerificationArgv: []string{"git", "show", "--stat", commit.sha}})
	}

	// The main checkout gets the same survey as a linked one, printed last.
	if len(worktrees) > 0 {
		findings = append(findings, surveyWorktree(executionContext.RepositoryRoot, mainRoot, integrationBranch, worktrees[0])...)
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: findings}
}

func parseWorktreeRecords(porcelain []byte) []handoffWorktreeRecord {
	records := []handoffWorktreeRecord{}
	for _, block := range strings.Split(string(porcelain), "\x00\x00") {
		record := handoffWorktreeRecord{}
		for _, line := range strings.Split(block, "\x00") {
			switch {
			case strings.HasPrefix(line, "worktree "):
				record.path = strings.TrimPrefix(line, "worktree ")
			case strings.HasPrefix(line, "HEAD "):
				record.head = strings.TrimPrefix(line, "HEAD ")
			case strings.HasPrefix(line, "branch "):
				record.branch = strings.TrimPrefix(line, "branch refs/heads/")
			}
		}
		if record.path != "" {
			records = append(records, record)
		}
	}
	return records
}

func parseCommitRecords(contents []byte) []handoffCommitRecord {
	commits := []handoffCommitRecord{}
	for _, record := range strings.Split(string(contents), "\x00") {
		if record == "" {
			continue
		}
		sha, subject, ok := strings.Cut(record, "\x1f")
		sha = strings.TrimSpace(sha)
		if !ok || sha == "" {
			continue
		}
		commits = append(commits, handoffCommitRecord{sha: sha, subject: singleLineText(subject)})
	}
	return commits
}

func worktreeHeaderFinding(record handoffWorktreeRecord) resultmodel.CommandFinding {
	return resultmodel.CommandFinding{
		Code:             "HANDOFF-WORKTREE",
		Severity:         resultmodel.SeverityInfo,
		AffectedIDs:      nonemptyStrings(record.branch, record.head),
		AffectedPaths:    []string{record.path},
		Evidence:         []string{"path=" + record.path, "head=" + record.head, "branch=" + record.branch},
		Fixability:       resultmodel.FixabilityAutomatic,
		VerificationArgv: []string{"git", "-C", record.path, "rev-parse", "HEAD"},
	}
}

// surveyWorktree is the one survey every checkout gets: header, commits ahead, then status.
func surveyWorktree(repositoryRoot, mainRoot, integrationBranch string, record handoffWorktreeRecord) []resultmodel.CommandFinding {
	findings := []resultmodel.CommandFinding{worktreeHeaderFinding(record)}
	findings = append(findings, surveyWorktreeCommits(repositoryRoot, integrationBranch, record)...)
	return append(findings, surveyWorktreeStatus(repositoryRoot, mainRoot, record)...)
}

func surveyWorktreeCommits(repositoryRoot, integrationBranch string, record handoffWorktreeRecord) []resultmodel.CommandFinding {
	if record.head == "" || strings.Trim(record.head, "0") == "" {
		return []resultmodel.CommandFinding{{
			Code:             "HANDOFF-WORKTREE-AHEAD",
			Severity:         resultmodel.SeverityInfo,
			AffectedIDs:      nonemptyStrings(record.branch, record.head),
			AffectedPaths:    []string{record.path},
			Evidence:         []string{"worktree=" + record.path, "ahead=0", "integration_branch=" + integrationBranch},
			Fixability:       resultmodel.FixabilityAutomatic,
			VerificationArgv: []string{"git", "-C", record.path, "rev-parse", "HEAD"},
		}}
	}
	commitRange := "refs/heads/" + integrationBranch + ".." + record.head
	output, err := gitOutput(repositoryRoot, "log", "-z", "--format=%H%x1f%s", commitRange)
	if err != nil {
		return []resultmodel.CommandFinding{{
			Code:                 "HANDOFF-WORKTREE-COMMITS-ERROR",
			Severity:             resultmodel.SeverityWarning,
			AffectedIDs:          nonemptyStrings(record.branch, record.head),
			AffectedPaths:        []string{record.path},
			Evidence:             []string{"worktree=" + record.path, "error=" + singleLineText(err.Error())},
			Fixability:           resultmodel.FixabilityManual,
			AutomationStopReason: "worktree commits could not be read; inspect before handoff",
			NextArgv:             []string{"git", "log", "--oneline", commitRange},
			VerificationArgv:     []string{"git", "rev-list", "--count", commitRange},
		}}
	}
	commits := parseCommitRecords(output)
	aheadCount := len(commits)
	aheadFinding := resultmodel.CommandFinding{
		Code:             "HANDOFF-WORKTREE-AHEAD",
		Severity:         resultmodel.SeverityInfo,
		AffectedIDs:      nonemptyStrings(record.branch, record.head),
		AffectedPaths:    []string{record.path},
		Evidence:         []string{"worktree=" + record.path, "ahead=" + strconv.Itoa(aheadCount), "integration_branch=" + integrationBranch},
		Fixability:       resultmodel.FixabilityAutomatic,
		VerificationArgv: []string{"git", "rev-list", "--count", commitRange},
	}
	if aheadCount > 0 {
		aheadFinding.Severity = resultmodel.SeverityWarning
		aheadFinding.Fixability = resultmodel.FixabilityManual
		aheadFinding.AutomationStopReason = "worktree has unmerged commits ahead of " + integrationBranch
		aheadFinding.NextArgv = []string{"git", "log", "--oneline", commitRange}
		// git log lists newest first, so the cap keeps the newest commits; NextArgv lists them all.
		commits = commits[:min(aheadCount, handoffCommitListLimit)]
		aheadFinding.Evidence = append(aheadFinding.Evidence, "listed="+strconv.Itoa(len(commits)))
	}
	findings := make([]resultmodel.CommandFinding, 0, 1+len(commits))
	findings = append(findings, aheadFinding)
	for _, commit := range commits {
		findings = append(findings, resultmodel.CommandFinding{
			Code:             "HANDOFF-WORKTREE-COMMIT",
			Severity:         resultmodel.SeverityInfo,
			AffectedIDs:      []string{commit.sha},
			AffectedPaths:    []string{record.path},
			Evidence:         []string{"worktree=" + record.path, "subject=" + commit.subject},
			Fixability:       resultmodel.FixabilityAutomatic,
			VerificationArgv: []string{"git", "show", "--stat", commit.sha},
		})
	}
	return findings
}

func surveyWorktreeStatus(repositoryRoot, mainRoot string, record handoffWorktreeRecord) []resultmodel.CommandFinding {
	if info, err := os.Stat(record.path); err != nil || !info.IsDir() {
		return []resultmodel.CommandFinding{helperFinding("HANDOFF-WORKTREE-MISSING", resultmodel.SeverityWarning, []string{record.path}, "worktree path is missing or prunable", resultmodel.FixabilityManual, "prune or restore the worktree", []string{"git", "worktree", "prune", "--dry-run"}, []string{"git", "worktree", "list", "--porcelain"})}
	}
	// The dirt reader cleanup uses: status minus the links `worktree new` created, plus
	// the index entries whose changes status hides.
	dirtyPaths, flagTags, err := cleanup.WorktreeDirtyPaths(context.Background(), mainRoot, record.path)
	if err != nil {
		return []resultmodel.CommandFinding{{
			Code:                 "HANDOFF-WORKTREE-STATUS-ERROR",
			Severity:             resultmodel.SeverityWarning,
			AffectedIDs:          nonemptyStrings(record.branch, record.head),
			AffectedPaths:        []string{record.path},
			Evidence:             []string{"worktree=" + record.path, "error=" + singleLineText(err.Error())},
			Fixability:           resultmodel.FixabilityManual,
			AutomationStopReason: "worktree status check failed; inspect this worktree manually before handoff",
			NextArgv:             []string{"git", "-C", record.path, "status", "--short", "--untracked-files=all"},
			VerificationArgv:     []string{"git", "-C", record.path, "status", "--short", "--untracked-files=all"},
		}}
	}
	relative := record.path
	relBase := repositoryRoot
	if resolved, err := filepath.EvalSymlinks(repositoryRoot); err == nil {
		relBase = resolved
	}
	if value, err := filepath.Rel(relBase, record.path); err == nil {
		relative = value
	}
	if len(dirtyPaths) == 0 {
		return []resultmodel.CommandFinding{helperFinding("HANDOFF-WORKTREE-CLEAN", resultmodel.SeverityInfo, []string{relative}, "clean", resultmodel.FixabilityManual, "", nil, []string{"git", "-C", record.path, "status", "--short", "--untracked-files=all"})}
	}
	findings := make([]resultmodel.CommandFinding, 0, len(dirtyPaths))
	for _, dirtyPath := range dirtyPaths {
		evidence := []string{"worktree=" + strconv.Quote(record.path), "path=" + strconv.Quote(dirtyPath)}
		verificationArgv := []string{"git", "-C", record.path, "status", "--short", "--", dirtyPath}
		// Status and diff print nothing for a flagged entry; ls-files -v shows its flag.
		if flagTag := flagTags[dirtyPath]; flagTag != "" {
			evidence = append(evidence, "flag="+flagTag)
			verificationArgv = []string{"git", "-C", record.path, "ls-files", "-v", "--", dirtyPath}
		}
		findings = append(findings, resultmodel.CommandFinding{
			Code:                 "HANDOFF-WORKTREE-DIRTY",
			Severity:             resultmodel.SeverityWarning,
			AffectedPaths:        []string{dirtyPath},
			Evidence:             evidence,
			Fixability:           resultmodel.FixabilityManual,
			AutomationStopReason: "this exact dirty path requires disposition before handoff",
			NextArgv:             []string{"git", "-C", record.path, "diff", "--", dirtyPath},
			VerificationArgv:     verificationArgv,
		})
	}
	return findings
}

func singleLineText(text string) string {
	collapsed := strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(text)
	return strings.TrimSpace(collapsed)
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
