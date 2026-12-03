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
	// queueRunMemberOption carries one member id of a run through its
	// continuation. The id is all a replay needs: where the member is now is
	// read from do-work/queue/, do-work/working/ and the archive.
	queueRunMemberOption = "--run-member"
	// queueLegacyMemberOption is the member token of a continuation saved up to
	// 0.334.2: an id, then a path, a provenance and a consumed flag. A run in
	// flight across an upgrade replays one, so it still parses; only the id
	// is read.
	queueLegacyMemberOption  = "--frozen-member"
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
	members       []string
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
	if options.continuation {
		options.selection.FoldedGateRepairs = gateRepairsByDeferredParent(snapshot, options.members)
	}
	unboundedObservation := options.continuation || options.continuous || len(options.selection.TargetTokens) > 0 || options.selection.WaveDepth != nil || options.selection.FanOutLimit != nil || options.selection.SimpleOnly
	selectionResult := selectQueueAdvance(snapshot, options.selection, unboundedObservation)
	selectionResult.RepositoryRoot = executionContextRoot
	if selectionResult.Outcome == resultmodel.OutcomeFailure {
		return selectionResult
	}
	graph := dependencygraph.BuildGraph(snapshot)
	if !options.continuation {
		options.members = freezeQueueMembers(snapshot, selectionResult, options.selection)
	} else {
		holdDeferredParents(snapshot, graph, &selectionResult)
		if options.continuous {
			options.members = admitQueueMembers(options.members, freezeQueueMembers(snapshot, selectionResult, options.selection))
		}
		options.members = admitQueueMembers(options.members, gateRepairsForMembers(snapshot, selectionResult, options.members))
	}
	// The members this pass may still act on, with their queue paths. A hold or
	// a claim below closes a member; nothing else about it is remembered.
	openPaths := map[string]string{}
	for _, requestID := range options.members {
		if record := openQueueRecord(snapshot, requestID); record != nil {
			openPaths[requestID] = queueRequestPath(record)
		}
	}
	queueResult := &resultmodel.QueueAdvanceResult{
		TargetTokens: append([]string(nil), options.selection.TargetTokens...),
		WaveDepth:    options.selection.WaveDepth, SkipImpactNegligible: options.selection.SkipImpactNegligible,
		SimpleOnly: options.selection.SimpleOnly, DispatchBound: options.dispatchBound, Continuous: options.continuous,
		FrozenMembers:    append([]string{}, options.members...),
		OutsideScope:     readyRequestsOutsideScope(selectionResult, options.members),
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
	if len(options.members) == 0 {
		queueResult.ContinuationArgv = []string{}
		queueResult.StopReason = resultmodel.QueueStopDone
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
	//
	// stoppedEarly marks a pass that left a loop on a refusal: a hold, an
	// unblock or a claim was refused, or the repository could not be read
	// again. Such a pass has neither waited nor ended, so it claims no more and
	// gives no stop reason. Its refusal finding is the answer.
	stoppedEarly := false
	for _, requestID := range options.members {
		requestPath, open := openPaths[requestID]
		if !open {
			continue
		}
		freshSnapshot, freshError := discoverAdvanceRepository(executionContextRoot)
		if freshError != nil {
			appendQueueFailure(&result, queueResult, requestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
			stoppedEarly = true
			break
		}
		queueTarget := queueRequestForID(freshSnapshot, requestID)
		archivePaths := archiveCollisionPaths(freshSnapshot, requestID)
		transition := requeststate.Transition("")
		phase := ""
		if queueTarget != nil && len(archivePaths) > 0 {
			transition = requeststate.TransitionHoldArchiveCollision
			phase = "archive-collision-hold"
		} else if exclusion, found := excludedByID[requestID]; found && exclusion.Code == "DEPENDENCY-CYCLE" && queueTarget != nil {
			transition = requeststate.TransitionHoldDependencyCycle
			phase = "dependency-cycle-hold"
		}
		if transition == "" {
			continue
		}
		holdResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
			Transition: transition, RequestID: requestID, RequestPath: requestPath,
			ResolvedTarget: queueTarget, OriginalStatus: "pending", Commit: true, Now: time.Now().UTC(),
		})
		if len(archivePaths) > 0 && holdResult.Outcome == resultmodel.OutcomeSuccess {
			holdResult.Findings = append(holdResult.Findings, resultmodel.CommandFinding{
				Code: "QUEUE-ARCHIVE-COLLISION-HELD", Severity: resultmodel.SeverityWarning,
				AffectedIDs: []string{requestID}, AffectedPaths: append([]string{requestPath}, archivePaths...),
				Evidence:   []string{"recursive repository discovery found an archived record with the same request id"},
				Fixability: resultmodel.FixabilityManual, AutomationStopReason: "the duplicate needs user judgment",
			})
		}
		appendQueuePhase(&result, queueResult, requestID, phase, holdResult)
		if holdResult.Outcome == resultmodel.OutcomeSuccess {
			delete(openPaths, requestID)
			continue
		}
		stoppedEarly = true
		break
	}

	claimedCount := 0
	for _, requestID := range dispatchOrder(options.members, openPaths, selectionResult.Selected) {
		// Claims stop at the bound. A pass at a full ceiling, a bound of zero,
		// still walks its members and claims none, so each member selection
		// excluded gets its blocker finding and no pass ends silent about it.
		if stoppedEarly || (claimBound > 0 && claimedCount >= claimBound) {
			break
		}
		requestPath, open := openPaths[requestID]
		if !open {
			continue
		}
		selection, selected := selectedByID[requestID]
		if !selected {
			// One unavailable member is not a verdict on the members behind it.
			// It stays open so a later pass can reconsider it, while this pass
			// keeps examining the members: stopping here strands a sibling the
			// just-claimed prerequisite made ready, on this pass and on every
			// replay of the same continuation.
			if exclusion, excluded := excludedByID[requestID]; excluded {
				appendQueueSelectionBlocker(&result, queueResult, requestID, requestPath, exclusion)
			}
			continue
		}
		if claimBound == 0 {
			continue
		}
		freshSnapshot, freshError := discoverAdvanceRepository(executionContextRoot)
		if freshError != nil {
			appendQueueFailure(&result, queueResult, requestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
			stoppedEarly = true
			break
		}
		if selection.UnblockRequired {
			queueTarget := queueRequestForID(freshSnapshot, requestID)
			unblockResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
				Transition: requeststate.TransitionUnblock, RequestID: requestID, RequestPath: requestPath,
				ResolvedTarget: queueTarget, OriginalStatus: selection.OriginalStatus, ProbeStatus: selection.ProbeStatus,
				UnblockRequired: true, UnblockSource: requeststate.UnblockProbe, Commit: true, Now: time.Now().UTC(),
			})
			appendQueuePhase(&result, queueResult, requestID, "unblock", unblockResult)
			if unblockResult.Outcome != resultmodel.OutcomeSuccess {
				stoppedEarly = true
				break
			}
			freshSnapshot, freshError = discoverAdvanceRepository(executionContextRoot)
			if freshError != nil {
				appendQueueFailure(&result, queueResult, requestID, "discovery", advanceFailure("ADVANCE-DISCOVERY-FAILED", freshError.Error()))
				stoppedEarly = true
				break
			}
		}
		queueTarget := queueRequestForID(freshSnapshot, requestID)
		claimResult := applyQueueState(freshSnapshot, queueTarget, requeststate.StateOptions{
			Transition: requeststate.TransitionClaim, RequestID: requestID, RequestPath: requestPath,
			ResolvedTarget: queueTarget, OriginalStatus: "pending", Provenance: stateProvenance(selection.Provenance),
			WriterLabel: queueWriterLabel(executionContextRoot), Commit: true, Now: time.Now().UTC(),
		})
		appendQueuePhase(&result, queueResult, requestID, "claim", claimResult)
		if queueTarget == nil {
			// The record is gone or no longer carries its id: nothing was
			// attempted, so this is one unavailable member, as above.
			continue
		}
		if claimResult.Outcome != resultmodel.OutcomeSuccess {
			stoppedEarly = true
			break
		}
		delete(openPaths, requestID)
		queueResult.Claimed = append(queueResult.Claimed, resultmodel.QueueAdvanceMember{
			RequestID: requestID, Provenance: selection.Provenance,
			RequestPath: filepath.ToSlash(filepath.Join("do-work", "working", filepath.Base(requestPath))),
		})
		ownedUnfinished = append(ownedUnfinished, requestID)
		claimedCount++
	}
	sort.Strings(ownedUnfinished)
	queueResult.Capacity = queueCapacity(options.activeCeiling, ownedUnfinished)
	// The claims this run waits for: its members that are claimed here and not
	// finished, and any claim here that an open member depends on. A run has
	// not ended while this is not empty; the checkout's other claims fill the
	// ceiling but are not this run's business.
	membersInFlight := claimsRunWaitsFor(options.members, openPaths, ownedUnfinished, graph)
	if len(queueResult.Claimed) == 0 && !stoppedEarly {
		// A pass that claimed nothing either waits for a claim this checkout
		// holds or is done. The finding says which wait it is. Either pass may
		// also carry a member's blocker finding and exit 1: callers read the
		// stop reason and the findings, not the exit status.
		queueResult.StopReason = resultmodel.QueueStopDone
		switch {
		case claimBound == 0 && claimableMemberRemains(openPaths, selectedByID):
			queueResult.StopReason = resultmodel.QueueStopWait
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
			queueResult.StopReason = resultmodel.QueueStopWait
			result.Findings = append(result.Findings, resultmodel.CommandFinding{
				Code: "QUEUE-MEMBERS-IN-FLIGHT", Severity: resultmodel.SeverityInfo,
				AffectedIDs: append([]string(nil), membersInFlight...),
				Evidence:    []string{"unfinished claims this run waits for: its own members in do-work/working/, or a claim one of its members depends on"},
				Fixability:  resultmodel.FixabilityManual, AutomationStopReason: "wait for these claims to finish, or continue one, then replay the continuation; nothing was claimed and nothing was changed",
				NextArgv:         []string{"do-work-cli", "--format", "json", CommandAdvance, membersInFlight[0]},
				VerificationArgv: []string{"do-work-cli", "--format", "json", CommandRecover},
			})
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
		members: options.members, continuation: true,
	})
	// The continuation is the run's handle on its unfinished work, so it stays
	// while a member is open or in flight: a member a gate deferral returns to
	// the queue, or a request a continuous run admits, arrives through it. It
	// is empty once no member is open and none is in flight. The untargeted
	// serial loop ends its run on the pass that claims its last member, and its
	// next boundary selects afresh. A targeted run never selects afresh, so it
	// keeps the continuation until a replay can say done.
	serialLastClaim := len(options.selection.TargetTokens) == 0 && options.activeCeiling == 0 && !options.continuous && len(queueResult.Claimed) > 0
	if len(openPaths) == 0 && (len(membersInFlight) == 0 || serialLastClaim) {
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
// waits for: its members among them, and any of them that an open member
// depends on. A claim outside both groups is not this run's business.
func claimsRunWaitsFor(members []string, openPaths map[string]string, ownedUnfinished []string, graph *dependencygraph.DependencyGraph) []string {
	unfinished := map[string]bool{}
	for _, requestID := range ownedUnfinished {
		unfinished[requestID] = true
	}
	waitedFor := map[string]bool{}
	for _, requestID := range members {
		if unfinished[requestID] {
			waitedFor[requestID] = true
		}
		node := graph.NodesByID[requestID]
		if _, open := openPaths[requestID]; !open || node == nil {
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
		FrozenMembers: []string{}, Claimed: []resultmodel.QueueAdvanceMember{}, Phases: []resultmodel.QueueAdvancePhase{},
		StopReason: resultmodel.QueueStopWait, OutsideScope: []string{},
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
		requestFile := queueRequestForID(snapshot, record.RequestID)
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
	// The estimate totals describe the selected list, so they follow it.
	selection.SelectionSummary.TotalEstimatedMinutes, selection.SelectionSummary.UnknownEstimateCount = 0, 0
	for _, record := range selected {
		if record.EstimateKnown {
			selection.SelectionSummary.TotalEstimatedMinutes += record.EstimateMinutes
		} else {
			selection.SelectionSummary.UnknownEstimateCount++
		}
	}
}

// gateRepairsByDeferredParent maps each gate-deferred member waiting in the
// queue to the queued repository-gate repairs it depends on. A replay hands the
// map to selection, so a UR expansion holding the parent evaluates those
// repairs like its own requests even when another UR owns one.
func gateRepairsByDeferredParent(snapshot *repositorymodel.RepositorySnapshot, members []string) map[string][]string {
	repairsByParent := map[string][]string{}
	for _, requestID := range members {
		record := openQueueRecord(snapshot, requestID)
		if record == nil || record.TypedRecord.GateDeferredValue != "true" {
			continue
		}
		for _, dependencyID := range record.TypedRecord.DependsOn {
			if repair := queueRequestForID(snapshot, dependencyID); repair != nil && repair.TypedRecord.RepositoryGateRepairValue == "true" {
				repairsByParent[requestID] = append(repairsByParent[requestID], dependencyID)
			}
		}
	}
	return repairsByParent
}

// dispatchOrder is the order a pass walks its members. Membership and the
// place of every member selection did not find ready stay as saved, so each
// blocker is reported where it was; the ready open members fill their own
// places in the order selection ranked them. A repair admitted on a replay is
// appended to membership but ranked first, so it takes a slot before an
// ordinary member that would meet the same red gate.
func dispatchOrder(members []string, openPaths map[string]string, selected []resultmodel.SelectionRecord) []string {
	ranked := []string{}
	isRanked := map[string]bool{}
	for _, record := range selected {
		if _, open := openPaths[record.RequestID]; open {
			ranked = append(ranked, record.RequestID)
			isRanked[record.RequestID] = true
		}
	}
	order := make([]string, 0, len(members))
	for _, requestID := range members {
		if isRanked[requestID] {
			requestID, ranked = ranked[0], ranked[1:]
		}
		order = append(order, requestID)
	}
	return order
}

// openQueueRecord returns a member's record in do-work/queue/, or nil when it
// has none or a hold has set it aside. This is all a pass needs to know about
// a member: a claimed one is in do-work/working/, a finished one is in the
// archive, a member a gate deferral or a takeover reset returned is in the
// queue again, and an archive-collision or dependency-cycle hold keeps its
// status. A member held before the run started is skipped the same way, with
// no finding: selection lists it in excluded with its status. The snapshot
// indexes a file that lost its frontmatter id by its filename id, so a queue
// file that no longer parses still counts.
func openQueueRecord(snapshot *repositorymodel.RepositorySnapshot, requestID string) *repositorymodel.RequestFile {
	for _, record := range snapshot.RequestsByID[requestID] {
		status := record.TypedRecord.RequestStatus
		if record.TreeSection == "queue" && status != "blocked-archive-collision" && status != "blocked-dependency-cycle" {
			return record
		}
	}
	return nil
}

// gateRepairsForMembers returns the repository-gate repair requests a member
// waiting in the queue depends on. The run minted them to unblock a member it
// already owns, so they join a fixed scope; no other late arrival does.
func gateRepairsForMembers(snapshot *repositorymodel.RepositorySnapshot, selection resultmodel.CommandResult, members []string) []string {
	selectable := map[string]bool{}
	for _, record := range selection.Selected {
		selectable[record.RequestID] = true
	}
	for _, exclusion := range selection.Excluded {
		selectable[exclusion.RequestID] = true
	}
	repairs := []string{}
	for _, requestID := range members {
		record := openQueueRecord(snapshot, requestID)
		if record == nil {
			continue
		}
		for _, dependencyID := range record.TypedRecord.DependsOn {
			repair := queueRequestForID(snapshot, dependencyID)
			if selectable[dependencyID] && repair != nil && repair.TypedRecord.RepositoryGateRepairValue == "true" {
				repairs = append(repairs, dependencyID)
			}
		}
	}
	return repairs
}

func admitQueueMembers(members, arrivals []string) []string {
	seen := map[string]bool{}
	for _, requestID := range members {
		seen[requestID] = true
	}
	for _, requestID := range arrivals {
		if !seen[requestID] {
			seen[requestID] = true
			members = append(members, requestID)
		}
	}
	return members
}

func readyRequestsOutsideScope(selection resultmodel.CommandResult, members []string) []string {
	inScope := map[string]bool{}
	for _, requestID := range members {
		inScope[requestID] = true
	}
	outside := []string{}
	for _, record := range selection.Selected {
		if !inScope[record.RequestID] {
			outside = append(outside, record.RequestID)
		}
	}
	return outside
}

func claimableMemberRemains(openPaths map[string]string, selectedByID map[string]resultmodel.SelectionRecord) bool {
	for requestID := range openPaths {
		if _, selected := selectedByID[requestID]; selected {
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
		case queueRunMemberOption:
			argumentIndex++
			if argumentIndex >= len(arguments) || !advanceRequestIDPattern.MatchString(arguments[argumentIndex]) {
				return options, fmt.Errorf("%s requires a request id", queueRunMemberOption)
			}
			options.members = append(options.members, arguments[argumentIndex])
			options.continuation = true
		case queueLegacyMemberOption:
			if argumentIndex+4 >= len(arguments) || !advanceRequestIDPattern.MatchString(arguments[argumentIndex+1]) {
				return options, fmt.Errorf("%s requires id, path, provenance, and consumed state", queueLegacyMemberOption)
			}
			options.members = append(options.members, arguments[argumentIndex+1])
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
	if options.continuation && len(options.members) == 0 {
		return options, fmt.Errorf("continuation requires frozen members")
	}
	seen := map[string]bool{}
	for _, requestID := range options.members {
		if seen[requestID] {
			return options, fmt.Errorf("duplicate frozen member %s", requestID)
		}
		seen[requestID] = true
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

// freezeQueueMembers fixes a run's members: the ids selection chose, plus the
// ids it set aside that the run still owns, in selection order.
func freezeQueueMembers(snapshot *repositorymodel.RepositorySnapshot, selection resultmodel.CommandResult, options nextselection.SelectionOptions) []string {
	includeExcluded := len(options.TargetTokens) > 0 || options.WaveDepth != nil || options.FanOutLimit != nil || options.SimpleOnly
	members := []string{}
	seen := map[string]bool{}
	appendMember := func(requestID, requestPath string) {
		if requestID == "" || seen[requestID] || (requestPath == "" && queueRequestForID(snapshot, requestID) == nil) {
			return
		}
		seen[requestID] = true
		members = append(members, requestID)
	}
	for _, record := range selection.Selected {
		appendMember(record.RequestID, record.RequestPath)
	}
	for _, exclusion := range selection.Excluded {
		owned := exclusion.Code == "DEPENDENCY-CYCLE"
		if includeExcluded {
			owned = exclusion.Code != "TARGET-NOT-FOUND" && exclusion.Code != "FAN-OUT-LIMIT"
		}
		if owned {
			appendMember(exclusion.RequestID, exclusion.RequestPath)
		}
	}
	return members
}

func continuationArgv(options queueAdvanceOptions) []string {
	if len(options.members) == 0 {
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
	for _, requestID := range options.members {
		arguments = append(arguments, queueRunMemberOption, requestID)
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

func appendQueueSelectionBlocker(result *resultmodel.CommandResult, queueResult *resultmodel.QueueAdvanceResult, requestID, requestPath string, exclusion resultmodel.SelectionExclusion) {
	finding := resultmodel.CommandFinding{
		Code: exclusion.Code, Severity: resultmodel.SeverityWarning,
		AffectedIDs: []string{requestID}, AffectedPaths: []string{requestPath}, Evidence: []string{exclusion.Reason},
		Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "a frozen target member is not currently claimable",
		NextArgv: append([]string(nil), exclusion.NextArgv...), VerificationArgv: append([]string(nil), exclusion.VerificationArgv...),
	}
	appendQueuePhase(result, queueResult, requestID, "selection", resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{finding}})
}

func applyQueueState(snapshot *repositorymodel.RepositorySnapshot, target *repositorymodel.RequestFile, options requeststate.StateOptions) resultmodel.CommandResult {
	if target == nil {
		return advanceRefusal(options.RequestID, []string{options.RequestPath}, "REQUEST-SNAPSHOT-STALE", "selected queue request is no longer present", nil)
	}
	return requeststate.ApplyPlan(context.Background(), requeststate.BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), options))
}

// queueRequestForID returns the queue record that carries a request id in its
// frontmatter, or nil. A queue file that lost its id line is not returned, so
// no state change is attempted on it.
func queueRequestForID(snapshot *repositorymodel.RepositorySnapshot, requestID string) *repositorymodel.RequestFile {
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection == "queue" && requestFile.TypedRecord.RequestID == requestID {
			return requestFile
		}
	}
	return nil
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
