package cleanup

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type retireStepKey struct {
	action  string
	subject string // area or unlisted guide; empty for work items without a guide
}

type retireNextStep struct {
	retireStepKey
	requests  map[string]bool // first on-disk spelling of each UR; true when this step is its only hold
	workItems map[string]bool
}

func (plan *retirePlan) nextStepFindings() []resultmodel.CommandFinding {
	rows := map[retireStepKey]*retireNextStep{}
	record := func(action, subject, request string, onlyHold bool, members []string) {
		key := retireStepKey{action, subject}
		row := rows[key]
		if row == nil {
			row = &retireNextStep{retireStepKey: key, requests: map[string]bool{}, workItems: map[string]bool{}}
			rows[key] = row
		}
		_, alreadySeen := row.requests[request]
		row.requests[request] = onlyHold && !alreadySeen
		for _, id := range members {
			row.workItems[id] = true
		}
	}
	// The planner visits folders in numeric ID order, so aliases are adjacent.
	// Keep an on-disk spelling for references while counting one logical UR.
	var requestID string
	for _, candidate := range plan.candidates {
		if !retireSameID(requestID, candidate.userRequestID) {
			requestID = candidate.userRequestID
		}
		// areaNames includes covered areas and every uncovered dependency of this UR.
		var uncovered []string
		for _, area := range candidate.areaNames {
			if plan.areaMap.AreaState(area) != "covered" {
				uncovered = append(uncovered, area)
			}
		}
		for _, area := range uncovered {
			action := "finish"
			if plan.areaMap.AreaRequirements(area) == "none" {
				action = "create"
			}
			record(action, area, requestID, len(candidate.holds) == 1 && len(uncovered) == 1, nil)
		}

		// Assigning a group's work items resolves the mapping hold only if the
		// group contains every unmapped member. Groups can overlap.
		groups := map[string][]string{}
		for _, member := range candidate.unmappedMembers {
			guides := plan.areaMap.UnlistedPrimes(member.TypedRecord.FieldEvidenceByName["prime_files"].ListValues)
			if len(guides) == 0 {
				guides = []string{""}
			}
			for _, guide := range guides {
				groups[guide] = append(groups[guide], retireRequestID(member))
			}
		}
		for guide, members := range groups {
			record("assign", guide, requestID, len(candidate.holds) == 1 && len(members) == len(candidate.unmappedMembers), members)
		}
	}
	if len(rows) == 0 {
		return []resultmodel.CommandFinding{{Code: "RETIRE-NEXT-NONE", Severity: resultmodel.SeverityInfo, Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv}}
	}
	ranked := slices.Collect(maps.Values(rows))
	slices.SortFunc(ranked, func(a, b *retireNextStep) int {
		return cmp.Or(cmp.Compare(len(b.requests), len(a.requests)), cmp.Compare(a.action, b.action), cmp.Compare(a.subject, b.subject))
	})
	findings := make([]resultmodel.CommandFinding, 0, len(ranked))
	for _, row := range ranked {
		findings = append(findings, plan.nextStepFinding(row))
	}
	return findings
}

func (plan *retirePlan) nextStepFinding(row *retireNextStep) resultmodel.CommandFinding {
	ids := slices.Sorted(maps.Keys(row.requests))
	onlyHold := 0
	for _, exclusive := range row.requests {
		if exclusive {
			onlyHold++
		}
	}
	evidence := []string{
		"action=" + row.action,
		fmt.Sprintf("requests_touched=%d", len(row.requests)),
		fmt.Sprintf("only_hold=%d", onlyHold),
		fmt.Sprintf("with_other_holds=%d", len(row.requests)-onlyHold),
	}
	if row.action == "assign" {
		evidence = append(evidence, "guide="+row.subject, fmt.Sprintf("work_items=%d", len(row.workItems)))
		ids = append(ids, slices.Sorted(maps.Keys(row.workItems))...)
	} else {
		evidence = append(evidence, "area="+row.subject)
		if row.action == "finish" {
			// Coverage remains the area map's decision. Reading the baseline
			// only explains that decision when there is visible evidence.
			body, err := plan.areaMap.ReadAreaRequirements(plan.repositoryRoot, row.subject)
			if err == nil {
				questions := 0
				for _, section := range requestmodel.VisibleSections(body) {
					if strings.EqualFold(section.Name, "Pending questions") {
						questions += section.UncheckedItems
					}
				}
				evidence = append(evidence, fmt.Sprintf("open_questions=%d", questions))
			}
		}
	}
	return resultmodel.CommandFinding{Code: "RETIRE-NEXT-STEP", Severity: resultmodel.SeverityInfo, AffectedIDs: ids, Evidence: evidence, Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv}
}
