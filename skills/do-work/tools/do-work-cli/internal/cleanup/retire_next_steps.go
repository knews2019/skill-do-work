package cleanup

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"syscall"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type retireStepKey struct {
	action  string
	subject string // area or unlisted guide; empty for work items without a guide
}

type retireNextStep struct {
	retireStepKey
	requests  map[string]bool // normalized UR number to only-hold status
	paths     []string
	workItems map[string]bool
}

func (plan *retirePlan) nextStepFindings() []resultmodel.CommandFinding {
	rows := map[retireStepKey]*retireNextStep{}
	record := func(action, subject, request string, onlyHold bool, member string) {
		key := retireStepKey{action, subject}
		row := rows[key]
		if row == nil {
			row = &retireNextStep{retireStepKey: key, requests: map[string]bool{}, workItems: map[string]bool{}}
			if action == "baseline" {
				row.action, row.paths = plan.baselineStep(subject)
			}
			rows[key] = row
		}
		previousOnly, seen := row.requests[request]
		row.requests[request] = onlyHold && (!seen || previousOnly)
		if member != "" {
			row.workItems[member] = true
		}
	}
	for _, candidate := range plan.candidates {
		// Candidate folders have numeric UR ids. Key by the digits without
		// padding so aliases count once, independent of traversal order.
		requestID := strings.TrimLeft(strings.TrimPrefix(candidate.userRequestID, "UR-"), "0")
		// areaNames includes covered areas and every uncovered dependency of this UR.
		var uncovered []string
		for _, area := range candidate.areaNames {
			if plan.areaMap.AreaState(area) != "covered" {
				uncovered = append(uncovered, area)
			}
		}
		for _, area := range uncovered {
			record("baseline", area, requestID, len(candidate.holds) == 1 && len(uncovered) == 1, "")
		}

		for _, member := range candidate.unmappedMembers {
			guides := plan.areaMap.UnlistedPrimes(member.TypedRecord.FieldEvidenceByName["prime_files"].ListValues)
			if len(guides) == 0 {
				guides = []string{""}
			}
			for _, guide := range guides {
				record("assign", guide, requestID, len(candidate.holds) == 1, retireRequestID(member))
			}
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
		findings = append(findings, row.finding())
	}
	return findings
}

// baselineStep checks the named path once per area, without reading its contents.
func (plan *retirePlan) baselineStep(area string) (string, []string) {
	path := plan.areaMap.AreaRequirements(area)
	if path == "" || path == "none" {
		return "create", nil
	}
	paths := []string{path}
	root, err := os.OpenRoot(plan.repositoryRoot)
	if err == nil {
		defer root.Close()
		info, err := root.Lstat(path)
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) || (err == nil && !info.Mode().IsRegular()) {
			return "create", paths
		}
	}
	// A failed inspection doesn't establish that a new file is needed.
	return "finish", paths
}

func (row *retireNextStep) finding() resultmodel.CommandFinding {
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
	} else {
		evidence = append(evidence, "area="+row.subject)
	}
	return resultmodel.CommandFinding{Code: "RETIRE-NEXT-STEP", Severity: resultmodel.SeverityInfo, AffectedPaths: row.paths, Evidence: evidence, Fixability: resultmodel.FixabilityManual, NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv}
}
