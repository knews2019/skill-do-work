package nextselection

import (
	"fmt"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/dependencygraph"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func resolveTargets(snapshot *repositorymodel.RepositorySnapshot, graph *dependencygraph.DependencyGraph, options SelectionOptions) ([]selectionCandidate, []resultmodel.SelectionExclusion) {
	if len(options.TargetTokens) == 0 {
		candidates := queueCandidates(snapshot, ProvenanceDefault)
		if options.SimpleOnly {
			for index := range candidates {
				candidates[index].Provenance = ProvenanceSimple
			}
		}
		return candidates, nil
	}

	requestByNumber := map[int]*repositorymodel.RequestFile{}
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection != "queue" {
			continue
		}
		if number, valid := numericID(requestID(requestFile), "REQ-"); valid {
			requestByNumber[number] = requestFile
		}
	}
	ordered := []selectionCandidate{}
	indexByID := map[string]int{}
	exclusions := []resultmodel.SelectionExclusion{}
	explicitNumbers := map[int]bool{}
	for _, token := range options.TargetTokens {
		if !hasIDPrefix(token, "REQ-") {
			continue
		}
		number, _ := numericID(token, "REQ-")
		explicitNumbers[number] = true
	}
	for _, token := range options.TargetTokens {
		switch {
		case hasIDPrefix(token, "REQ-"):
			number, _ := numericID(token, "REQ-")
			requestFile := requestByNumber[number]
			canonical, _ := canonicalToken(token, "REQ-")
			if collisionPaths := queueCollisionPaths(snapshot, number); len(collisionPaths) > 1 {
				exclusions = append(exclusions, targetAmbiguous(canonical, collisionPaths))
				continue
			}
			if requestFile == nil {
				exclusions = append(exclusions, targetNotFound(canonical, ProvenanceExplicit))
				continue
			}
			identifier := requestID(requestFile)
			if _, found := indexByID[identifier]; found {
				continue
			}
			indexByID[identifier] = len(ordered)
			ordered = append(ordered, selectionCandidate{RequestFile: requestFile, RequestID: identifier, Provenance: ProvenanceExplicit, SourceToken: canonical, Priority: selectionPriority(requestFile)})
		case hasIDPrefix(token, "UR-"):
			userRequestNumber, _ := numericID(token, "UR-")
			canonical, _ := canonicalToken(token, "UR-")
			members := []*repositorymodel.RequestFile{}
			for _, requestFile := range snapshot.RequestFiles {
				if requestFile.TreeSection != "queue" {
					continue
				}
				memberNumber, valid := numericID(requestFile.TypedRecord.UserRequestID, "UR-")
				if valid && memberNumber == userRequestNumber {
					members = append(members, requestFile)
				}
			}
			members = appendFoldedGateRepairs(members, requestByNumber, explicitNumbers)
			sort.SliceStable(members, func(leftIndex, rightIndex int) bool {
				leftPriority := priorityRank(selectionPriority(members[leftIndex]))
				rightPriority := priorityRank(selectionPriority(members[rightIndex]))
				if leftPriority != rightPriority {
					return leftPriority < rightPriority
				}
				if selectionPriority(members[leftIndex]) == PriorityOrdinary {
					leftRequestPriority := requestPriorityRank(members[leftIndex].TypedRecord.RequestPriorityValue)
					rightRequestPriority := requestPriorityRank(members[rightIndex].TypedRecord.RequestPriorityValue)
					if leftRequestPriority != rightRequestPriority {
						return leftRequestPriority < rightRequestPriority
					}
				}
				leftID := requestID(members[leftIndex])
				rightID := requestID(members[rightIndex])
				leftDepth := graphDepth(graph, leftID)
				rightDepth := graphDepth(graph, rightID)
				if leftDepth != rightDepth {
					return leftDepth < rightDepth
				}
				return repositorymodel.RequestIDLess(leftID, rightID)
			})
			if len(members) == 0 {
				exclusions = append(exclusions, targetNotFound(canonical, ProvenanceUserRequest))
			}
			for _, requestFile := range members {
				identifier := requestID(requestFile)
				memberNumber, valid := numericID(identifier, "REQ-")
				if valid && explicitNumbers[memberNumber] {
					continue
				}
				if _, found := indexByID[identifier]; found {
					continue
				}
				indexByID[identifier] = len(ordered)
				ordered = append(ordered, selectionCandidate{RequestFile: requestFile, RequestID: identifier, Provenance: ProvenanceUserRequest, SourceToken: canonical, Priority: selectionPriority(requestFile)})
			}
		}
	}
	return ordered, exclusions
}

// appendFoldedGateRepairs adds to one UR expansion the queued repository-gate
// repairs its gate-deferred members depend on, even when another UR owns one,
// because a deferral can fold into any open repair. The ordinary evaluation and
// sort then apply to them: a ready repair is selected and ranked first, a
// waiting one is excluded with its blocker. Nothing else from the repair's UR is
// added, and a member with no gate deferral adds nothing. A repair already in
// the expansion is not added twice, and a parent named by its own REQ token is
// not part of the expansion, so its repairs do not enter through it.
func appendFoldedGateRepairs(members []*repositorymodel.RequestFile, requestByNumber map[int]*repositorymodel.RequestFile, explicitNumbers map[int]bool) []*repositorymodel.RequestFile {
	inExpansion := map[string]bool{}
	for _, requestFile := range members {
		inExpansion[requestID(requestFile)] = true
	}
	parents := members[:len(members):len(members)]
	for _, parent := range parents {
		parentNumber, _ := numericID(requestID(parent), "REQ-")
		if parent.TypedRecord.GateDeferredValue != "true" || explicitNumbers[parentNumber] {
			continue
		}
		for _, repairID := range parent.TypedRecord.DependsOn {
			repairNumber, valid := numericID(repairID, "REQ-")
			if !valid || inExpansion[repairID] {
				continue
			}
			if repairFile := requestByNumber[repairNumber]; repairFile != nil && requestID(repairFile) == repairID && repairFile.TypedRecord.RepositoryGateRepairValue == "true" {
				inExpansion[repairID] = true
				members = append(members, repairFile)
			}
		}
	}
	return members
}

func queueCollisionPaths(snapshot *repositorymodel.RepositorySnapshot, requestNumber int) []string {
	queuePaths := map[string]string{}
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection == "queue" {
			queuePaths[requestFile.AbsolutePath] = pathForSelection(requestFile)
		}
	}
	for _, collision := range snapshot.CollisionEntries {
		number, valid := numericID(collision.RequestID, "REQ-")
		if !valid || number != requestNumber {
			continue
		}
		paths := []string{}
		for _, claimPath := range collision.ClaimPaths {
			if queuePath := queuePaths[claimPath]; queuePath != "" {
				paths = append(paths, queuePath)
			}
		}
		sort.Strings(paths)
		return paths
	}
	return nil
}

func queueCandidates(snapshot *repositorymodel.RepositorySnapshot, provenance string) []selectionCandidate {
	candidates := []selectionCandidate{}
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection == "queue" {
			candidates = append(candidates, selectionCandidate{RequestFile: requestFile, RequestID: requestID(requestFile), Provenance: provenance, Priority: selectionPriority(requestFile)})
		}
	}
	sort.SliceStable(candidates, func(leftIndex, rightIndex int) bool {
		return repositorymodel.RequestIDLess(candidates[leftIndex].RequestID, candidates[rightIndex].RequestID)
	})
	return candidates
}

func selectionPriority(requestFile *repositorymodel.RequestFile) string {
	if requestFile != nil && requestFile.TypedRecord.RepositoryGateRepairValue == "true" {
		return PriorityRepositoryGateRepair
	}
	if requestFile != nil && requestFile.TypedRecord.GateDeferredValue == "true" {
		return PriorityDeferredParent
	}
	return PriorityOrdinary
}

func hasIDPrefix(token, prefix string) bool {
	_, valid := numericID(token, prefix)
	return valid
}

func graphDepth(graph *dependencygraph.DependencyGraph, requestID string) int {
	if graph == nil || graph.NodesByID[requestID] == nil {
		return -1
	}
	return graph.NodesByID[requestID].DependencyDepth
}

func targetNotFound(identifier, provenance string) resultmodel.SelectionExclusion {
	nextArgv := []string{"do-work", "roadmap"}
	return resultmodel.SelectionExclusion{
		RequestID: identifier, Provenance: provenance, Code: "TARGET-NOT-FOUND",
		Reason:   fmt.Sprintf("%s did not resolve to a queued request", identifier),
		NextArgv: nextArgv, NextJustRecipe: justRecipeFor(nextArgv),
		VerificationArgv: []string{"do-work-cli", "--format", "json", "next", identifier},
	}
}

func targetAmbiguous(identifier string, collisionPaths []string) resultmodel.SelectionExclusion {
	nextArgv := []string{"do-work", "doctor"}
	return resultmodel.SelectionExclusion{
		RequestID: identifier, Provenance: ProvenanceExplicit, Code: "DEPENDENCY-AMBIGUOUS",
		Reason:   "request identity is ambiguous across queue records: " + strings.Join(collisionPaths, ", "),
		NextArgv: nextArgv, NextJustRecipe: justRecipeFor(nextArgv),
		VerificationArgv: []string{"do-work-cli", "--format", "json", "next", identifier},
	}
}

func validateTargetTokens(tokens []string) error {
	for _, token := range tokens {
		if hasIDPrefix(token, "REQ-") || hasIDPrefix(token, "UR-") {
			continue
		}
		return fmt.Errorf("unrecognized argument %q; expected REQ-NNN or UR-NNN", strings.TrimSpace(token))
	}
	return nil
}
