package lifecycleadvance

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/dependencygraph"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/nextselection"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const (
	queueFrozenMemberOption  = "--frozen-member"
	queueDispatchBoundOption = "--dispatch-bound"
	// queueActiveCeilingOption carries a --fan-out run's ceiling through its
	// continuation. Unlike the dispatch bound, which limits one pass, the
	// ceiling limits the unfinished claims this checkout holds in total.
	queueActiveCeilingOption = "--active-ceiling"
	// queueContinuousOption opts a run in to admitting queue work that became
	// eligible after its first selection. Without it membership is fixed.
	queueContinuousOption = "--continuous"
)

type queueAdvanceOptions struct {
	selection     nextselection.SelectionOptions
	dispatchBound int
	activeCeiling int
	continuous    bool
	frozenMembers []resultmodel.QueueAdvanceMember
	continuation  bool
}

func handleQueueAdvance(executionContextRoot string, arguments []string) resultmodel.CommandResult {
	options, parseError := parseQueueAdvanceOptions(arguments)
	if parseError != nil {
		return advanceFailure("ADVANCE-USAGE", parseError.Error())
	}
	snapshot, discoveryError := discoverAdvanceRepository(executionContextRoot)
	if discoveryError != nil {
		return advanceFailure("ADVANCE-DISCOVERY-FAILED", discoveryError.Error())
	}
	ownedUnfinished := ownedUnfinishedClaims(executionContextRoot, snapshot)
	if refusal, refused := refuseFreshSelectionOverUnfinishedClaims(executionContextRoot, options, ownedUnfinished); refused {
		return refusal
	}
	unboundedObservation := options.continuation || options.continuous || len(options.selection.TargetTokens) > 0 || options.selection.WaveDepth != nil || options.selection.FanOutLimit != nil || options.selection.SimpleOnly
	selectionResult := selectQueueAdvance(snapshot, options.selection, unboundedObservation)
	selectionResult.RepositoryRoot = executionContextRoot
	if selectionResult.Outcome == resultmodel.OutcomeFailure {
		return selectionResult
	}
	graph := dependencygraph.BuildGraph(snapshot)
	if !options.continuation {
		options.frozenMembers = freezeQueueMembers(snapshot, selectionResult, options.selection)
	} else {
		holdDeferredParents(snapshot, graph, &selectionResult)
		options.frozenMembers = reopenReturnedMembers(snapshot, options.frozenMembers)
		if options.continuous {
			options.frozenMembers = admitQueueMembers(options.frozenMembers, freezeQueueMembers(snapshot, selectionResult, options.selection))
		}
		options.frozenMembers = admitQueueMembers(options.frozenMembers, gateRepairsForMembers(snapshot, selectionResult, options.frozenMembers))
	}
	queueResult := &resultmodel.QueueAdvanceResult{
		TargetTokens: append([]string(nil), options.selection.TargetTokens...),
		WaveDepth:    options.selection.WaveDepth, SkipImpactNegligible: options.selection.SkipImpactNegligible,
		SimpleOnly: options.selection.SimpleOnly, DispatchBound: options.dispatchBound, Continuous: options.continuous,
		FrozenMembers:    append([]resultmodel.QueueAdvanceMember(nil), options.frozenMembers...),
		OutsideScope:     readyRequestsOutsideScope(selectionResult, options.frozenMembers),
		VerificationArgv: []string{"git", "status", "--short", "--", "do-work"},
	}
	// The ceiling bounds what this checkout holds unfinished, so a pass may
	// claim only into the room that is left. Without --fan-out there is none.
	claimBound := options.dispatchBound
	if options.activeCeiling > 0 {
		if available := options.activeCeiling - len(ownedUnfinished); available < claimBound {
			claimBound = max(available, 0)
		}
	}
	result := resultmodel.CommandResult{
		Command: CommandAdvance, Outcome: resultmodel.OutcomeSuccess, RepositoryRoot: executionContextRoot,
		Selected:         append([]resultmodel.SelectionRecord(nil), selectionResult.Selected...),
		Excluded:         append([]resultmodel.SelectionExclusion(nil), selectionResult.Excluded...),
		SelectionSummary: selectionResult.SelectionSummary, Findings: append([]resultmodel.CommandFinding(nil), selectionResult.Findings...),
		QueueAdvance: queueResult,
	}
	if len(queueResult.OutsideScope) > 0 {
		result.Findings = append(result.Findings, resultmodel.CommandFinding{
			Code: "QUEUE-OUTSIDE-RUN-SCOPE", Severity: resultmodel.SeverityInfo,
			AffectedIDs: append([]string(nil), queueResult.OutsideScope...),
			Evidence:    []string{"ready in the queue but not a member of this run: its membership was fixed at the first selection"},
			Fixability:  resultmodel.FixabilityManual, AutomationStopReason: "these requests wait for the next run; " + queueContinuousOption + " is the mode that admits them mid-run",
			NextArgv: []string{"do-work", "run"}, VerificationArgv: []string{"do-work-cli", "--format", "json", "next"},
		})
	}
	if len(options.frozenMembers) == 0 {
		queueResult.ContinuationArgv = []string{}
		queueResult.StopReason = resultmodel.QueueStopNothingSelected
		queueResult.Capacity = queueCapacity(options.activeCeiling, ownedUnfinished)
		return result
	}

	selectedByID := map[string]resultmodel.SelectionRecord{}
	excludedByID := map[string]resultmodel.SelectionExclusion{}
	for _, record := range selectionResult.Selected {
		selectedByID[record.RequestID] = record
	}
	for _, exclusion := range selectionResult.Excluded {
		excludedByID[exclusion.RequestID] = exclusion
	}

	// Collision and cycle holds are terminal work for this queue pass. They are
	// handled before dispatch so one bad record never livelocks the next scan.
	holdRefused := false
	for memberIndex := range queueResult.FrozenMembers {
		member := &queueResult.FrozenMembers[memberIndex]
		if member.Consumed {
			continue
		}
		freshSnapshot, freshError := discoverAdvanceRepository(executionContextRoot)
		if freshError != nil {
			appendQueueFailure(&result, queueResult, member.RequestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
			break
		}
		queueTarget := queueRequestAtPath(freshSnapshot, member.RequestID, member.RequestPath)
		archivePaths := archiveCollisionPaths(freshSnapshot, member.RequestID)
		transition := requeststate.Transition("")
		phase := ""
		if queueTarget != nil && len(archivePaths) > 0 {
			transition = requeststate.TransitionHoldArchiveCollision
			phase = "archive-collision-hold"
		} else if exclusion, found := excludedByID[member.RequestID]; found && exclusion.Code == "DEPENDENCY-CYCLE" && queueTarget != nil {
			transition = requeststate.TransitionHoldDependencyCycle
			phase = "dependency-cycle-hold"
		}
		if transition == "" {
			continue
		}
		holdResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
			Transition: transition, RequestID: member.RequestID, RequestPath: member.RequestPath,
			ResolvedTarget: queueTarget, OriginalStatus: "pending", Commit: true, Now: time.Now().UTC(),
		})
		if len(archivePaths) > 0 && holdResult.Outcome == resultmodel.OutcomeSuccess {
			holdResult.Findings = append(holdResult.Findings, resultmodel.CommandFinding{
				Code: "QUEUE-ARCHIVE-COLLISION-HELD", Severity: resultmodel.SeverityWarning,
				AffectedIDs: []string{member.RequestID}, AffectedPaths: append([]string{member.RequestPath}, archivePaths...),
				Evidence:   []string{"recursive repository discovery found an archived record with the same request id"},
				Fixability: resultmodel.FixabilityManual, AutomationStopReason: "the duplicate needs user judgment",
			})
		}
		appendQueuePhase(&result, queueResult, member.RequestID, phase, holdResult)
		if holdResult.Outcome == resultmodel.OutcomeSuccess {
			member.Consumed = true
			continue
		}
		holdRefused = true
		break
	}

	claimedCount := 0
	for memberIndex := range queueResult.FrozenMembers {
		if holdRefused {
			break
		}
		if claimedCount >= claimBound {
			break
		}
		member := &queueResult.FrozenMembers[memberIndex]
		if member.Consumed {
			continue
		}
		selection, selected := selectedByID[member.RequestID]
		if !selected {
			// One unavailable member is not a verdict on the members behind it.
			// It stays unconsumed so a later pass can reconsider it, while this
			// pass keeps examining the frozen ledger: stopping here strands a
			// sibling the just-claimed prerequisite made ready, on this pass and
			// on every replay of the same continuation.
			if exclusion, excluded := excludedByID[member.RequestID]; excluded {
				appendQueueSelectionBlocker(&result, queueResult, *member, exclusion)
			}
			continue
		}
		freshSnapshot, freshError := discoverAdvanceRepository(executionContextRoot)
		if freshError != nil {
			appendQueueFailure(&result, queueResult, member.RequestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
			break
		}
		if selection.UnblockRequired {
			queueTarget := queueRequestAtPath(freshSnapshot, member.RequestID, member.RequestPath)
			unblockResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
				Transition: requeststate.TransitionUnblock, RequestID: member.RequestID, RequestPath: member.RequestPath,
				ResolvedTarget: queueTarget, OriginalStatus: selection.OriginalStatus, ProbeStatus: selection.ProbeStatus,
				UnblockRequired: true, UnblockSource: requeststate.UnblockProbe, Commit: true, Now: time.Now().UTC(),
			})
			appendQueuePhase(&result, queueResult, member.RequestID, "unblock", unblockResult)
			if unblockResult.Outcome != resultmodel.OutcomeSuccess {
				break
			}
			freshSnapshot, freshError = discoverAdvanceRepository(executionContextRoot)
			if freshError != nil {
				appendQueueFailure(&result, queueResult, member.RequestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
				break
			}
		}
		queueTarget := queueRequestAtPath(freshSnapshot, member.RequestID, member.RequestPath)
		claimResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
			Transition: requeststate.TransitionClaim, RequestID: member.RequestID, RequestPath: member.RequestPath,
			ResolvedTarget: queueTarget, OriginalStatus: "pending", Provenance: stateProvenance(member.Provenance),
			WriterLabel: queueWriterLabel(executionContextRoot), Commit: true, Now: time.Now().UTC(),
		})
		appendQueuePhase(&result, queueResult, member.RequestID, "claim", claimResult)
		if queueTarget == nil {
			// The record is gone or no longer carries its id: nothing was
			// attempted, so this is one unavailable member, as above.
			continue
		}
		if claimResult.Outcome != resultmodel.OutcomeSuccess {
			break
		}
		member.Consumed = true
		member.RequestPath = filepath.ToSlash(filepath.Join("do-work", "working", filepath.Base(member.RequestPath)))
		queueResult.Claimed = append(queueResult.Claimed, *member)
		ownedUnfinished = append(ownedUnfinished, member.RequestID)
		claimedCount++
	}
	sort.Strings(ownedUnfinished)
	queueResult.Capacity = queueCapacity(options.activeCeiling, ownedUnfinished)
	hasUnconsumed := hasUnconsumedQueueMember(queueResult.FrozenMembers)
	// The claims this run waits for: its members that are claimed here and not
	// finished, and any claim here that an unclaimed member depends on. A run
	// has not ended while this is not empty; the checkout's other claims fill
	// the ceiling but are not this run's business.
	membersInFlight := claimsRunWaitsFor(queueResult.FrozenMembers, ownedUnfinished, graph)
	if len(queueResult.Claimed) == 0 {
		switch {
		case claimBound == 0 && !holdRefused && claimableMemberRemains(queueResult.FrozenMembers, selectedByID):
			queueResult.StopReason = resultmodel.QueueStopCapacityPaused
			result.Findings = append(result.Findings, resultmodel.CommandFinding{
				Code: "QUEUE-CAPACITY-PAUSED", Severity: resultmodel.SeverityInfo,
				AffectedIDs: append([]string(nil), ownedUnfinished...),
				Evidence: []string{fmt.Sprintf("ceiling %d, %d unfinished claims held by this checkout", options.activeCeiling, len(ownedUnfinished)),
					"the queue is not empty: a frozen member is claimable once a claim finishes"},
				Fixability: resultmodel.FixabilityManual, AutomationStopReason: "finish an unfinished claim, then replay the continuation; nothing was claimed and nothing was changed",
				NextArgv:         []string{"do-work-cli", "--format", "json", CommandAdvance, ownedUnfinished[0]},
				VerificationArgv: []string{"do-work-cli", "--format", "json", CommandRecover},
			})
		case len(membersInFlight) > 0:
			queueResult.StopReason = resultmodel.QueueStopMembersInFlight
			result.Findings = append(result.Findings, resultmodel.CommandFinding{
				Code: "QUEUE-MEMBERS-IN-FLIGHT", Severity: resultmodel.SeverityInfo,
				AffectedIDs: append([]string(nil), membersInFlight...),
				Evidence:    []string{"unfinished claims this run waits for: its own members in do-work/working/, or a claim one of its members depends on"},
				Fixability:  resultmodel.FixabilityManual, AutomationStopReason: "wait for these claims to finish, or continue one, then replay the continuation; nothing was claimed and nothing was changed",
				NextArgv:         []string{"do-work-cli", "--format", "json", CommandAdvance, membersInFlight[0]},
				VerificationArgv: []string{"do-work-cli", "--format", "json", CommandRecover},
			})
		case hasUnconsumed:
			queueResult.StopReason = resultmodel.QueueStopNoClaimableMember
		case options.continuous:
			queueResult.StopReason = resultmodel.QueueStopNothingSelected
		default:
			queueResult.StopReason = resultmodel.QueueStopScopeComplete
		}
	}
	// A blocker recorded before the first successful claim would otherwise report
	// a hard refusal for a pass that did claim work. This is the same rule
	// appendQueuePhase applies when a claim precedes the blocker, restated here
	// because skipping an unavailable member makes either order possible.
	if len(queueResult.Claimed) > 0 && result.Outcome == resultmodel.OutcomeRefused {
		result.Outcome = resultmodel.OutcomeFindings
	}
	queueResult.Partial = len(queueResult.Claimed) > 0 && result.Outcome != resultmodel.OutcomeSuccess
	queueResult.ContinuationArgv = continuationArgv(queueAdvanceOptions{
		selection: options.selection, dispatchBound: options.dispatchBound,
		activeCeiling: options.activeCeiling, continuous: options.continuous,
		frozenMembers: queueResult.FrozenMembers, continuation: true,
	})
	// The continuation is the run's handle on its unfinished work, so it stays
	// while a member is unclaimed or in flight: a member a gate deferral returns
	// to the queue, or a request a continuous run admits, arrives through it.
	// It is empty once no member is left to claim and none is in flight. The
	// serial loop ends its ledger on the pass that claims its last member, and
	// its next boundary selects afresh.
	serialLastClaim := options.activeCeiling == 0 && !options.continuous && len(queueResult.Claimed) > 0
	if !hasUnconsumed && (len(membersInFlight) == 0 || serialLastClaim) {
		queueResult.ContinuationArgv = []string{}
	}
	return result
}

// ownedUnfinishedClaims lists the claims that occupy this checkout's ceiling:
// claimed requests in do-work/working/ that the checkpoint does not attribute
// to another writer and that are not already merged and held for heavy lanes.
// A claim with no writer evidence counts, because nothing names another owner.
func ownedUnfinishedClaims(repositoryRoot string, snapshot *repositorymodel.RepositorySnapshot) []string {
	writerLabel := queueWriterLabel(repositoryRoot)
	owned := []string{}
	for _, request := range snapshot.RequestFiles {
		if request.TreeSection != "working" || request.TypedRecord.RequestStatus != "claimed" {
			continue
		}
		namedWriter, namedHere := false, false
		for _, claim := range snapshot.CheckpointClaimsByID[request.TypedRecord.RequestID] {
			if claim.HasWriter {
				namedWriter = true
				namedHere = namedHere || sameQueueWriter(claim.Writer, writerLabel)
			}
		}
		if namedWriter && !namedHere {
			continue
		}
		if heldForHeavyLanes(repositoryRoot, request) {
			continue
		}
		owned = append(owned, request.TypedRecord.RequestID)
	}
	sort.Strings(owned)
	return owned
}

// sameQueueWriter compares two host:root writer labels with the root resolved
// through symlinks. Reaching one checkout by two paths must not make its own
// claims look foreign: a claim that looks foreign frees a slot it still holds.
func sameQueueWriter(left, right string) bool {
	if left == right {
		return true
	}
	leftHost, leftRoot, leftSplit := strings.Cut(left, ":")
	rightHost, rightRoot, rightSplit := strings.Cut(right, ":")
	if !leftSplit || !rightSplit || leftHost != rightHost {
		return false
	}
	leftResolved, leftError := filepath.EvalSymlinks(leftRoot)
	rightResolved, rightError := filepath.EvalSymlinks(rightRoot)
	return leftError == nil && rightError == nil && leftResolved == rightResolved
}

// claimsRunWaitsFor returns this checkout's unfinished claims that a run
// waits for: its frozen members among them, and any of them that an unclaimed
// member depends on. A claim outside both groups is not this run's business.
func claimsRunWaitsFor(members []resultmodel.QueueAdvanceMember, ownedUnfinished []string, graph *dependencygraph.DependencyGraph) []string {
	unfinished := map[string]bool{}
	for _, requestID := range ownedUnfinished {
		unfinished[requestID] = true
	}
	waitedFor := map[string]bool{}
	for _, member := range members {
		if unfinished[member.RequestID] {
			waitedFor[member.RequestID] = true
		}
		node := graph.NodesByID[member.RequestID]
		if member.Consumed || node == nil {
			continue
		}
		for _, dependencyID := range node.UnmetDependencies {
			if unfinished[dependencyID] {
				waitedFor[dependencyID] = true
			}
		}
	}
	waited := make([]string, 0, len(waitedFor))
	for requestID := range waitedFor {
		waited = append(waited, requestID)
	}
	sort.Strings(waited)
	return waited
}

func queueCapacity(ceiling int, ownedUnfinished []string) *resultmodel.QueueAdvanceCapacity {
	if ceiling < 1 {
		return nil
	}
	return &resultmodel.QueueAdvanceCapacity{
		Ceiling: ceiling, OwnedUnfinished: append([]string{}, ownedUnfinished...), Available: max(ceiling-len(ownedUnfinished), 0),
	}
}

// refuseFreshSelectionOverUnfinishedClaims stops the one call that can widen a
// run without anyone naming its members: a fresh --fan-out selection with no
// REQ or UR token (with or without --wave) while this checkout still holds
// unfinished claims. It froze the
// whole current queue on top of the claims a resumed run was meant to finish.
// A continuation and targeting tokens name the members, --continuous asks for
// the queue, and the serial loop claims one at a time: none of them is refused.
func refuseFreshSelectionOverUnfinishedClaims(repositoryRoot string, options queueAdvanceOptions, ownedUnfinished []string) (resultmodel.CommandResult, bool) {
	if options.continuation || options.continuous || options.activeCeiling < 1 || len(options.selection.TargetTokens) > 0 || len(ownedUnfinished) == 0 {
		return resultmodel.CommandResult{}, false
	}
	result := advanceRefusal(ownedUnfinished[0], nil, "QUEUE-UNFINISHED-CLAIMS-FIRST",
		fmt.Sprintf("this checkout holds %d unfinished claims (%s); a fresh untargeted --fan-out selection would add the whole current queue to them. Finish them with advance REQ-NNN, replay the run's saved continuation, name REQ or UR targets, or pass %s",
			len(ownedUnfinished), strings.Join(ownedUnfinished, " "), queueContinuousOption), nil)
	result.Command, result.RepositoryRoot = CommandAdvance, repositoryRoot
	for findingIndex := range result.Findings {
		result.Findings[findingIndex].AffectedIDs = append([]string(nil), ownedUnfinished...)
		result.Findings[findingIndex].AutomationStopReason = "unfinished claims come before a new untargeted selection"
		result.Findings[findingIndex].NextArgv = []string{"do-work-cli", "--format", "json", CommandAdvance, ownedUnfinished[0]}
	}
	result.QueueAdvance = &resultmodel.QueueAdvanceResult{
		TargetTokens: []string{}, WaveDepth: options.selection.WaveDepth, SkipImpactNegligible: options.selection.SkipImpactNegligible,
		SimpleOnly: options.selection.SimpleOnly, DispatchBound: options.dispatchBound,
		FrozenMembers: []resultmodel.QueueAdvanceMember{}, Claimed: []resultmodel.QueueAdvanceMember{}, Phases: []resultmodel.QueueAdvancePhase{},
		StopReason: resultmodel.QueueStopUnfinishedClaims, OutsideScope: []string{},
		Capacity:         queueCapacity(options.activeCeiling, ownedUnfinished),
		ContinuationArgv: []string{}, VerificationArgv: []string{"git", "status", "--short", "--", "do-work"},
	}
	return result, true
}

// holdDeferredParents moves a gate-deferred request with an unmet dependency
// from the selected list to the excluded list of a replayed selection. An
// explicitly named REQ bypasses depends_on at selection; a gate deferral adds
// the repair dependency after that choice was made, so without this the parent
// would be claimed again ahead of its repair, or behind a repair that failed.
// Held here, it waits and is reported like any member behind a dependency.
func holdDeferredParents(snapshot *repositorymodel.RepositorySnapshot, graph *dependencygraph.DependencyGraph, selection *resultmodel.CommandResult) {
	selected := []resultmodel.SelectionRecord{}
	for _, record := range selection.Selected {
		requestFile := queueRequestAtPath(snapshot, record.RequestID, record.RequestPath)
		node := graph.NodesByID[record.RequestID]
		if requestFile == nil || requestFile.TypedRecord.GateDeferredValue != "true" || node == nil || len(node.UnmetDependencies) == 0 {
			selected = append(selected, record)
			continue
		}
		selection.Excluded = append(selection.Excluded, resultmodel.SelectionExclusion{
			RequestID: record.RequestID, RequestPath: record.RequestPath, Title: record.Title, Provenance: record.Provenance,
			SelectionPriority: record.SelectionPriority, RequestPriority: record.RequestPriority,
			OriginalStatus: record.OriginalStatus, ProbeStatus: record.ProbeStatus, ProbeAttempted: record.ProbeAttempted, ProbeExitCode: record.ProbeExitCode,
			Code: "DEPENDENCIES-UNMET", Reason: "gate-deferred parent waits on " + strings.Join(node.UnmetDependencies, ", "),
			NextArgv:         []string{"do-work", "run", node.UnmetDependencies[0]},
			VerificationArgv: []string{"do-work-cli", "--format", "json", "next", record.RequestID},
		})
	}
	selection.Selected = selected
}

// reopenReturnedMembers reconciles a replayed ledger with the queue as it is
// now. A consumed member that is back in the queue (a gate deferral or a
// takeover reset returned it) is unconsumed: it is still work this run was
// authorized to do, and whether it is claimable now is selection's answer. A
// member held by an archive collision or a dependency cycle keeps a hold
// status and stays consumed, and so does any id that also exists outside the
// queue. An unconsumed member with no record left in the queue is consumed,
// so replaying an older continuation cannot keep a finished scope open; one
// whose queue file is still there stays, even unparseable, and is reported.
func reopenReturnedMembers(snapshot *repositorymodel.RepositorySnapshot, members []resultmodel.QueueAdvanceMember) []resultmodel.QueueAdvanceMember {
	reopened := append([]resultmodel.QueueAdvanceMember(nil), members...)
	for memberIndex := range reopened {
		member := &reopened[memberIndex]
		records := snapshot.RequestsByID[member.RequestID]
		if !member.Consumed {
			member.Consumed = !hasQueueRecord(records)
			continue
		}
		if !returnedToQueue(records) {
			continue
		}
		member.Consumed = false
		member.RequestPath = queueRequestPath(records[0])
	}
	return reopened
}

// hasQueueRecord reports whether any record of a request id sits in the queue.
// The snapshot indexes a file that lost its frontmatter id by its filename id,
// so a queue file that no longer parses still counts.
func hasQueueRecord(records []*repositorymodel.RequestFile) bool {
	for _, record := range records {
		if record.TreeSection == "queue" {
			return true
		}
	}
	return false
}

// returnedToQueue reports a request whose only record is a claimable-family
// queue record.
func returnedToQueue(records []*repositorymodel.RequestFile) bool {
	if len(records) != 1 || records[0].TreeSection != "queue" {
		return false
	}
	status := records[0].TypedRecord.RequestStatus
	return status == "pending" || status == "blocked"
}

// gateRepairsForMembers returns the repository-gate repair requests a member
// waiting in the queue depends on. The run minted them to unblock a member it
// already owns, so they join a fixed scope; no other late arrival does.
func gateRepairsForMembers(snapshot *repositorymodel.RepositorySnapshot, selection resultmodel.CommandResult, members []resultmodel.QueueAdvanceMember) []resultmodel.QueueAdvanceMember {
	provenanceByID := map[string]string{}
	for _, record := range selection.Selected {
		provenanceByID[record.RequestID] = record.Provenance
	}
	for _, exclusion := range selection.Excluded {
		provenanceByID[exclusion.RequestID] = exclusion.Provenance
	}
	repairs := []resultmodel.QueueAdvanceMember{}
	for _, member := range members {
		records := snapshot.RequestsByID[member.RequestID]
		if !returnedToQueue(records) {
			continue
		}
		for _, dependencyID := range records[0].TypedRecord.DependsOn {
			provenance, selectable := provenanceByID[dependencyID]
			repairPath := queuePathForID(snapshot, dependencyID)
			repairRecord := queueRequestAtPath(snapshot, dependencyID, repairPath)
			if !selectable || repairRecord == nil || repairRecord.TypedRecord.RepositoryGateRepairValue != "true" {
				continue
			}
			repairs = append(repairs, resultmodel.QueueAdvanceMember{RequestID: dependencyID, RequestPath: repairPath, Provenance: provenance})
		}
	}
	return repairs
}

func admitQueueMembers(members, arrivals []resultmodel.QueueAdvanceMember) []resultmodel.QueueAdvanceMember {
	seen := map[string]bool{}
	for _, member := range members {
		seen[member.RequestID] = true
	}
	for _, arrival := range arrivals {
		if !seen[arrival.RequestID] {
			seen[arrival.RequestID] = true
			members = append(members, arrival)
		}
	}
	return members
}

func readyRequestsOutsideScope(selection resultmodel.CommandResult, members []resultmodel.QueueAdvanceMember) []string {
	inScope := map[string]bool{}
	for _, member := range members {
		inScope[member.RequestID] = true
	}
	outside := []string{}
	for _, record := range selection.Selected {
		if !inScope[record.RequestID] {
			outside = append(outside, record.RequestID)
		}
	}
	return outside
}

func claimableMemberRemains(members []resultmodel.QueueAdvanceMember, selectedByID map[string]resultmodel.SelectionRecord) bool {
	for _, member := range members {
		if _, selected := selectedByID[member.RequestID]; selected && !member.Consumed {
			return true
		}
	}
	return false
}

func parseQueueAdvanceOptions(arguments []string) (queueAdvanceOptions, error) {
	options := queueAdvanceOptions{dispatchBound: 1}
	selectionArguments := []string{}
	for argumentIndex := 0; argumentIndex < len(arguments); argumentIndex++ {
		argument := arguments[argumentIndex]
		switch argument {
		case queueDispatchBoundOption:
			argumentIndex++
			if argumentIndex >= len(arguments) {
				return options, fmt.Errorf("%s requires a positive integer", queueDispatchBoundOption)
			}
			bound, parseError := strconv.Atoi(arguments[argumentIndex])
			if parseError != nil || bound < 1 {
				return options, fmt.Errorf("%s requires a positive integer", queueDispatchBoundOption)
			}
			options.dispatchBound = bound
			options.continuation = true
		case queueActiveCeilingOption:
			argumentIndex++
			if argumentIndex >= len(arguments) {
				return options, fmt.Errorf("%s requires a positive integer", queueActiveCeilingOption)
			}
			ceiling, parseError := strconv.Atoi(arguments[argumentIndex])
			if parseError != nil || ceiling < 1 {
				return options, fmt.Errorf("%s requires a positive integer", queueActiveCeilingOption)
			}
			options.activeCeiling = ceiling
			options.continuation = true
		case queueContinuousOption:
			options.continuous = true
		case queueFrozenMemberOption:
			if argumentIndex+4 >= len(arguments) {
				return options, fmt.Errorf("%s requires id, path, provenance, and consumed state", queueFrozenMemberOption)
			}
			member := resultmodel.QueueAdvanceMember{
				RequestID: arguments[argumentIndex+1], RequestPath: arguments[argumentIndex+2], Provenance: arguments[argumentIndex+3],
			}
			consumed, parseError := strconv.ParseBool(arguments[argumentIndex+4])
			if parseError != nil || !canonicalQueueMember(member) {
				return options, fmt.Errorf("invalid frozen member evidence")
			}
			member.Consumed = consumed
			options.frozenMembers = append(options.frozenMembers, member)
			options.continuation = true
			argumentIndex += 4
		default:
			selectionArguments = append(selectionArguments, argument)
		}
	}
	selectionOptions, parseError := nextselection.ParseOptions(selectionArguments)
	if parseError != nil {
		return options, parseError
	}
	options.selection = selectionOptions
	if !options.continuation && selectionOptions.FanOutLimit != nil {
		options.dispatchBound = *selectionOptions.FanOutLimit
		options.activeCeiling = *selectionOptions.FanOutLimit
	}
	// A serial run's bound is always one, so a bound above one is a --fan-out
	// run. A continuation saved before the ceiling existed carries only the
	// bound; reading it as the ceiling keeps an in-flight run bounded.
	if options.continuation && options.activeCeiling == 0 && options.dispatchBound > 1 {
		options.activeCeiling = options.dispatchBound
	}
	if options.continuation && len(options.frozenMembers) == 0 {
		return options, fmt.Errorf("continuation requires frozen members")
	}
	seen := map[string]bool{}
	for _, member := range options.frozenMembers {
		if seen[member.RequestID] {
			return options, fmt.Errorf("duplicate frozen member %s", member.RequestID)
		}
		seen[member.RequestID] = true
	}
	return options, nil
}

func selectQueueAdvance(snapshot *repositorymodel.RepositorySnapshot, options nextselection.SelectionOptions, unbounded bool) resultmodel.CommandResult {
	selector := nextselection.Select
	if unbounded {
		selector = nextselection.SelectUnbounded
	}
	return selector(snapshot, dependencygraph.BuildGraph(snapshot), options, func(probeBytes []byte, timeoutSeconds int) (int, error) {
		return nextselection.RunBlockedProbeAtRoot(snapshot.RepositoryRoot, probeBytes, timeoutSeconds)
	})
}

func freezeQueueMembers(snapshot *repositorymodel.RepositorySnapshot, selection resultmodel.CommandResult, options nextselection.SelectionOptions) []resultmodel.QueueAdvanceMember {
	includeExcluded := len(options.TargetTokens) > 0 || options.WaveDepth != nil || options.FanOutLimit != nil || options.SimpleOnly
	members := []resultmodel.QueueAdvanceMember{}
	seen := map[string]bool{}
	appendMember := func(requestID, requestPath, provenance string) {
		if requestID == "" || seen[requestID] {
			return
		}
		if requestPath == "" {
			requestPath = queuePathForID(snapshot, requestID)
		}
		if requestPath == "" {
			return
		}
		seen[requestID] = true
		members = append(members, resultmodel.QueueAdvanceMember{RequestID: requestID, RequestPath: requestPath, Provenance: provenance})
	}
	for _, record := range selection.Selected {
		appendMember(record.RequestID, record.RequestPath, record.Provenance)
	}
	if includeExcluded {
		for _, exclusion := range selection.Excluded {
			if exclusion.Code != "TARGET-NOT-FOUND" && exclusion.Code != "FAN-OUT-LIMIT" {
				appendMember(exclusion.RequestID, exclusion.RequestPath, exclusion.Provenance)
			}
		}
	} else {
		for _, exclusion := range selection.Excluded {
			if exclusion.Code == "DEPENDENCY-CYCLE" {
				appendMember(exclusion.RequestID, exclusion.RequestPath, exclusion.Provenance)
			}
		}
	}
	return members
}

func continuationArgv(options queueAdvanceOptions) []string {
	if len(options.frozenMembers) == 0 {
		return []string{}
	}
	arguments := []string{"do-work-cli", "--format", "json", CommandAdvance}
	if options.selection.SimpleOnly {
		arguments = append(arguments, "--simple")
	}
	arguments = append(arguments, options.selection.TargetTokens...)
	if options.selection.WaveDepth != nil {
		arguments = append(arguments, "--wave", strconv.Itoa(*options.selection.WaveDepth))
	}
	if options.selection.SkipImpactNegligible {
		arguments = append(arguments, "--skip-impact-negligible")
	}
	if options.continuous {
		arguments = append(arguments, queueContinuousOption)
	}
	arguments = append(arguments, queueDispatchBoundOption, strconv.Itoa(options.dispatchBound))
	if options.activeCeiling > 0 {
		arguments = append(arguments, queueActiveCeilingOption, strconv.Itoa(options.activeCeiling))
	}
	for _, member := range options.frozenMembers {
		arguments = append(arguments, queueFrozenMemberOption, member.RequestID, member.RequestPath, member.Provenance, strconv.FormatBool(member.Consumed))
	}
	return arguments
}

func appendQueuePhase(result *resultmodel.CommandResult, queueResult *resultmodel.QueueAdvanceResult, requestID, phase string, phaseResult resultmodel.CommandResult) {
	queueResult.Phases = append(queueResult.Phases, resultmodel.QueueAdvancePhase{
		RequestID: requestID, Phase: phase, Outcome: phaseResult.Outcome,
		Changes:  append([]resultmodel.RecordedChange(nil), phaseResult.Changes...),
		Findings: append([]resultmodel.CommandFinding(nil), phaseResult.Findings...),
	})
	result.Changes = append(result.Changes, phaseResult.Changes...)
	result.Findings = append(result.Findings, phaseResult.Findings...)
	if phaseResult.Outcome != resultmodel.OutcomeSuccess {
		if len(queueResult.Claimed) > 0 {
			result.Outcome = resultmodel.OutcomeFindings
		} else {
			result.Outcome = phaseResult.Outcome
		}
	}
}

func appendQueueFailure(result *resultmodel.CommandResult, queueResult *resultmodel.QueueAdvanceResult, requestID, phase string, failure resultmodel.CommandResult) {
	appendQueuePhase(result, queueResult, requestID, phase, failure)
}

func appendQueueSelectionBlocker(result *resultmodel.CommandResult, queueResult *resultmodel.QueueAdvanceResult, member resultmodel.QueueAdvanceMember, exclusion resultmodel.SelectionExclusion) {
	finding := resultmodel.CommandFinding{
		Code: exclusion.Code, Severity: resultmodel.SeverityWarning,
		AffectedIDs: []string{member.RequestID}, AffectedPaths: []string{member.RequestPath}, Evidence: []string{exclusion.Reason},
		Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "a frozen target member is not currently claimable",
		NextArgv: append([]string(nil), exclusion.NextArgv...), VerificationArgv: append([]string(nil), exclusion.VerificationArgv...),
	}
	appendQueuePhase(result, queueResult, member.RequestID, "selection", resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{finding}})
}

func applyQueueState(snapshot *repositorymodel.RepositorySnapshot, target *repositorymodel.RequestFile, options requeststate.StateOptions) resultmodel.CommandResult {
	if target == nil {
		return advanceRefusal(options.RequestID, []string{options.RequestPath}, "REQUEST-SNAPSHOT-STALE", "selected queue request is no longer present", nil)
	}
	return requeststate.ApplyPlan(context.Background(), requeststate.BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), options))
}

func canonicalQueueMember(member resultmodel.QueueAdvanceMember) bool {
	if !advanceRequestIDPattern.MatchString(member.RequestID) || !strings.HasPrefix(filepath.ToSlash(filepath.Clean(member.RequestPath)), "do-work/") {
		return false
	}
	switch member.Provenance {
	case nextselection.ProvenanceDefault, nextselection.ProvenanceExplicit, nextselection.ProvenanceUserRequest, nextselection.ProvenanceSimple:
		return true
	default:
		return false
	}
}

func queueRequestAtPath(snapshot *repositorymodel.RepositorySnapshot, requestID, requestPath string) *repositorymodel.RequestFile {
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection == "queue" && requestFile.TypedRecord.RequestID == requestID && queueRequestPath(requestFile) == requestPath {
			return requestFile
		}
	}
	return nil
}

func queuePathForID(snapshot *repositorymodel.RepositorySnapshot, requestID string) string {
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection == "queue" && requestFile.TypedRecord.RequestID == requestID {
			return queueRequestPath(requestFile)
		}
	}
	return ""
}

func queueRequestPath(requestFile *repositorymodel.RequestFile) string {
	return filepath.ToSlash(filepath.Join("do-work", filepath.FromSlash(requestFile.RelativePath)))
}

func archiveCollisionPaths(snapshot *repositorymodel.RepositorySnapshot, requestID string) []string {
	paths := []string{}
	for _, requestFile := range snapshot.RequestsByID[requestID] {
		if requestFile.TreeSection == "archive" {
			paths = append(paths, queueRequestPath(requestFile))
		}
	}
	sort.Strings(paths)
	return paths
}

func stateProvenance(provenance string) requeststate.SelectionProvenance {
	switch provenance {
	case nextselection.ProvenanceExplicit:
		return requeststate.ProvenanceExplicit
	case nextselection.ProvenanceUserRequest:
		return requeststate.ProvenanceURExpanded
	default:
		return requeststate.ProvenanceDefault
	}
}

func queueWriterLabel(repositoryRoot string) string {
	hostname, hostnameError := os.Hostname()
	if hostnameError != nil || strings.TrimSpace(hostname) == "" {
		hostname = "unknown-host"
	}
	return hostname + ":" + repositoryRoot
}

func hasUnconsumedQueueMember(members []resultmodel.QueueAdvanceMember) bool {
	for _, member := range members {
		if !member.Consumed {
			return true
		}
	}
	return false
}
