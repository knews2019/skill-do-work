package cleanup

import (
	"context"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// retireDefaultOlderThanDays is the age limit when --older-than is not given (D-04).
const retireDefaultOlderThanDays = 30

var retireAgePattern = regexp.MustCompile(`^[0-9]+d$`)
var showIDPattern = regexp.MustCompile(`^(?:REQ|UR)-[0-9]+$`)

type retireOptions struct {
	commit        bool
	expectedPlan  string
	olderThanDays int
}

// handleRetire plans by default; only --commit deletes, and it commits once (D-05).
func handleRetire(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	options, parseError := parseRetireOptions(arguments)
	if parseError != nil {
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, Findings: []resultmodel.CommandFinding{*retireRefusal("RETIRE-USAGE",
			[]string{"do-work-cli", "help"}, parseError.Error(), "usage: do-work-cli retire [--older-than <N>d] [--dry-run | --commit]")}}
	}
	ctx := context.Background()
	plan, refusal := buildRetirePlan(ctx, executionContext.RepositoryRoot, retireNow(), options.olderThanDays)
	if refusal != nil {
		outcome := resultmodel.OutcomeRefused
		if refusal.Code == "RETIRE-DISCOVERY-FAILED" {
			outcome = resultmodel.OutcomeFailure
		}
		return resultmodel.CommandResult{Outcome: outcome, Findings: []resultmodel.CommandFinding{*refusal}}
	}
	if options.expectedPlan != "" && options.expectedPlan != plan.expectedPlan() {
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{*retireRefusal("RETIRE-PLAN-CHANGED", retireDryRunArgv, "the approved file list changed. Preview the new plan before confirming again")}}
	}
	result := plan.planResult(options.commit)
	if !options.commit || len(plan.eligible) == 0 {
		return result
	}
	return commitRetirePlan(ctx, plan, result)
}

func parseRetireOptions(arguments []string) (retireOptions, error) {
	options := retireOptions{olderThanDays: retireDefaultOlderThanDays}
	dryRun, ageGiven := false, false
	for index := 0; index < len(arguments); index++ {
		switch arguments[index] {
		case "--dry-run":
			dryRun = true
		case "--commit":
			options.commit = true
		case "--expected-plan":
			index++
			if options.expectedPlan != "" || index >= len(arguments) || arguments[index] == "" {
				return options, fmt.Errorf("--expected-plan requires one preview value")
			}
			options.expectedPlan = arguments[index]
		case "--older-than":
			index++
			if ageGiven || index >= len(arguments) {
				return options, fmt.Errorf("--older-than takes one value such as 30d, given once")
			}
			ageGiven = true
			days, err := strconv.Atoi(strings.TrimSuffix(arguments[index], "d"))
			if !retireAgePattern.MatchString(arguments[index]) || err != nil || days <= 0 {
				return options, fmt.Errorf("--older-than %q is not a positive whole number of days such as 30d", arguments[index])
			}
			options.olderThanDays = days
		default:
			return options, fmt.Errorf("unknown retire argument %q", arguments[index])
		}
	}
	if options.expectedPlan != "" && !options.commit {
		return options, fmt.Errorf("--expected-plan requires --commit")
	}
	if dryRun && options.commit {
		return options, fmt.Errorf("--dry-run and --commit cannot be combined")
	}
	return options, nil
}

// planResult reports one RETIRE-ELIGIBLE finding per eligible candidate and one RETIRE-HELD-*
// finding per (candidate, reason), plus advisory code references and planned changes.
// No finding's next_argv deletes.
func (plan *retirePlan) planResult(commit bool) resultmodel.CommandResult {
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: []resultmodel.CommandFinding{}, Changes: []resultmodel.RecordedChange{}}
	for _, candidate := range plan.candidates {
		if len(candidate.holds) > 0 {
			codes := make([]string, 0, len(candidate.holds))
			for code := range candidate.holds {
				codes = append(codes, code)
			}
			sort.Strings(codes)
			for _, code := range codes {
				result.Findings = append(result.Findings, *candidate.holds[code])
			}
			continue
		}
		ids := []string{}
		if !candidate.singleRecord {
			ids = append(ids, candidate.candidateID)
		}
		memberStart := len(ids)
		for _, member := range candidate.members {
			ids = append(ids, retireRequestID(member))
		}
		sort.SliceStable(ids[memberStart:], func(left, right int) bool { return retireIDLess(ids[memberStart+left], ids[memberStart+right]) })
		ageDays := int(plan.now.Sub(candidate.newestDone).Hours() / 24)
		evidence := []string{"newest_completed_at=" + candidate.newestDone.UTC().Format("2006-01-02T15:04:05Z"), "age_days=" + strconv.Itoa(ageDays),
			"files=" + strconv.Itoa(len(candidate.inventory))}
		if !commit {
			for _, member := range candidate.members {
				record := member.TypedRecord
				if record.RequestStatus != "completed" {
					evidence = append(evidence, fmt.Sprintf("member_status=%s | %s | %s", retireRequestID(member), record.RequestTitle, record.RequestStatus))
				}
			}
		}
		result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "RETIRE-ELIGIBLE", Severity: resultmodel.SeverityInfo,
			AffectedIDs: ids, AffectedPaths: candidate.inventory, Evidence: evidence,
			Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv})
		if len(candidate.codeReferencePaths) > 0 {
			result.Findings = append(result.Findings, resultmodel.CommandFinding{
				Code: "RETIRE-WARN-CODE-REFERENCE", Severity: resultmodel.SeverityWarning,
				AffectedIDs: []string{candidate.candidateID}, AffectedPaths: candidate.codeReferencePaths,
				Evidence:   candidate.codeReferenceEvidence,
				Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv,
			})
		}
	}
	deliverableCount := plan.reportDeliverables(&result)
	parentGroups, standaloneCandidates := 0, 0
	workItems := map[string]bool{}
	for _, candidate := range plan.candidates {
		if candidate.singleRecord {
			standaloneCandidates++
		} else {
			parentGroups++
		}
		for _, member := range candidate.members {
			workItems[member.RelativePath] = true
		}
	}
	result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "RETIRE-SUMMARY", Severity: resultmodel.SeverityInfo,
		Evidence: []string{fmt.Sprintf("parent_groups=%d", parentGroups), fmt.Sprintf("standalone_candidates=%d", standaloneCandidates),
			fmt.Sprintf("work_items=%d", len(workItems)), fmt.Sprintf("eligible_candidates=%d", len(plan.eligible)),
			fmt.Sprintf("held_candidates=%d", len(plan.candidates)-len(plan.eligible))},
		Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv})
	if len(plan.eligible) == 0 {
		return result
	}
	for _, deletePath := range plan.deletePaths {
		result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: deletePath, Kind: "delete", Detail: "planned"})
	}
	listKind := "create"
	if plan.retiredExisted {
		listKind = "append"
	}
	result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: retiredListPath, Kind: listKind, Detail: "planned"})
	for _, documentPath := range plan.documentPaths {
		result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: documentPath, Kind: "rewrite-links", Detail: "planned"})
	}
	if !commit {
		evidence := []string{fmt.Sprintf("%d candidates, %d files, batch commit %s", len(plan.eligible), len(plan.deletePaths), plan.batchCommit)}
		if len(plan.deliverables) > 0 {
			evidence = append(evidence, fmt.Sprintf("deliverables=%d", deliverableCount), "expected_plan="+plan.expectedPlan())
		}
		result.Findings = append(result.Findings, resultmodel.CommandFinding{Code: "RETIRE-PLAN", Severity: resultmodel.SeverityInfo,
			Evidence:   evidence,
			Fixability: resultmodel.FixabilityManual,
			AutomationStopReason: fmt.Sprintf("%d candidates are eligible; `do-work-cli retire --commit` deletes these tracked files and commits; ask the user first",
				len(plan.eligible)),
			NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv})
	}
	return result
}

// handleShow prints one REQ or UR record: from disk when exactly one record has the id, else
// from Git at the batch commit its retired line names (D-08).
func handleShow(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	showFailure := func(outcome resultmodel.CommandOutcome, code string, evidence ...string) resultmodel.CommandResult {
		return resultmodel.CommandResult{Outcome: outcome, Findings: []resultmodel.CommandFinding{{Code: code, Severity: resultmodel.SeverityError,
			AffectedIDs: arguments, Evidence: evidence, Fixability: resultmodel.FixabilityManual,
			AutomationStopReason: "show prints one record by its exact REQ-<n> or UR-<n> id", NextArgv: []string{"git", "status", "--short"}}}}
	}
	if len(arguments) != 1 || !showIDPattern.MatchString(arguments[0]) {
		return showFailure(resultmodel.OutcomeFailure, "SHOW-USAGE", "usage: do-work-cli show <REQ-N|UR-N>")
	}
	id := arguments[0]
	snapshot, discoveryError := repositorymodel.DiscoverRepository(executionContext.RepositoryRoot)
	if discoveryError != nil {
		return showFailure(resultmodel.OutcomeFailure, "SHOW-DISCOVERY-FAILED", discoveryError.Error())
	}
	type diskRecord struct {
		relativePath string
		contents     []byte
	}
	records := []diskRecord{}
	if strings.HasPrefix(id, "REQ-") {
		for _, requestFile := range snapshot.RequestFiles {
			if retireSameID(retireRequestID(requestFile), id) || retireSameID(requestFile.FilenameID, id) {
				records = append(records, diskRecord{"do-work/" + requestFile.RelativePath, requestFile.ContentBytes})
			}
		}
	} else {
		for _, userRequest := range snapshot.UserRequestFiles {
			if retireSameID(userRequest.TypedRecord.RequestID, id) || retireSameID(path.Base(path.Dir(userRequest.RelativePath)), id) {
				records = append(records, diskRecord{"do-work/" + userRequest.RelativePath, userRequest.ContentBytes})
			}
		}
	}
	source, recordPath, commit := "disk", "", ""
	var contents []byte
	switch {
	case len(records) > 1:
		paths := []string{}
		for _, record := range records {
			paths = append(paths, record.relativePath)
		}
		return showFailure(resultmodel.OutcomeRefused, "SHOW-AMBIGUOUS", "more than one record has this id: "+strings.Join(paths, ", "))
	case len(records) == 1:
		if records[0].contents == nil {
			return showFailure(resultmodel.OutcomeRefused, "SHOW-NOT-FOUND", records[0].relativePath+" cannot be read")
		}
		recordPath, contents = records[0].relativePath, records[0].contents
	case snapshot.IsRetiredID(id):
		lookup, _ := snapshot.Retired.Lookup(id)
		if lookup.Path == "" || lookup.Commit == "" {
			return showFailure(resultmodel.OutcomeRefused, "SHOW-NOT-FOUND", id+" is retired, but its line in "+retiredListPath+" has no path or no batch commit")
		}
		source, recordPath, commit = "git", lookup.Path, lookup.Commit
		if strings.HasPrefix(id, "UR-") {
			recordPath = strings.TrimSuffix(recordPath, "/") + "/input.md"
		}
		blob, gitError := cleanupGitBytes(context.Background(), snapshot.RepositoryRoot, "cat-file", "blob", commit+":"+recordPath)
		if gitError != nil {
			return showFailure(resultmodel.OutcomeFailure, "SHOW-GIT-READ-FAILED", gitError.Error())
		}
		contents = blob
	default:
		evidence := []string{"no record on disk and no readable retired line has " + id}
		return showFailure(resultmodel.OutcomeRefused, "SHOW-NOT-FOUND", append(evidence, snapshot.WarningMessages...)...)
	}
	text := string(contents)
	finding := resultmodel.CommandFinding{Code: "SHOW-RESOLVED", Severity: resultmodel.SeverityInfo, AffectedIDs: []string{id}, AffectedPaths: []string{recordPath},
		Evidence: []string{"source=" + source, "path=" + recordPath, "commit=" + commit}, Fixability: resultmodel.FixabilityAutomatic}
	if source == "git" {
		finding.NextArgv = []string{"git", "cat-file", "blob", commit + ":" + recordPath}
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: []resultmodel.CommandFinding{finding}, ExactTextOutput: &text}
}
