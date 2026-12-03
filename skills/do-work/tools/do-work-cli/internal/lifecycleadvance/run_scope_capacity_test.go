package lifecycleadvance

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// These tests pin one incident: a `--fan-out 5` run ended with thirteen
// claimed, unintegrated requests. The per-invocation claim counter started at
// zero on every call, so replaying a continuation (or a fresh selection)
// before any claim finished claimed another full bound each time, and a fresh
// selection also took requests captured after the run began.

type runScopeResult struct {
	Outcome  string                  `json:"outcome"`
	Findings []advanceCommandFinding `json:"findings"`
	Selected []struct {
		RequestID string `json:"request_id"`
	} `json:"selected"`
	// A pointer, so a result without the summary is not read as zero totals.
	SelectionSummary *struct {
		TotalEstimatedMinutes int `json:"total_estimated_minutes"`
		UnknownEstimateCount  int `json:"unknown_estimate_count"`
	} `json:"selection_summary"`
	QueueAdvance *runScopeEvidence `json:"queue_advance"`
}

type runScopeEvidence struct {
	FrozenMembers    []string             `json:"frozen_members"`
	Claimed          []advanceQueueMember `json:"claimed"`
	ContinuationArgv []string             `json:"continuation_argv"`
	Continuous       bool                 `json:"continuous"`
	StopReason       string               `json:"stop_reason"`
	OutsideScope     []string             `json:"outside_scope"`
	Capacity         *struct {
		Ceiling         int      `json:"ceiling"`
		OwnedUnfinished []string `json:"owned_unfinished"`
		Available       int      `json:"available"`
	} `json:"capacity"`
}

func runScopeJSON(t *testing.T, repositoryRoot string, arguments ...string) (runScopeResult, int) {
	t.Helper()
	commandArguments := append([]string{"--repo-root", repositoryRoot, "--format", "json", "advance"}, arguments...)
	output, err := exec.Command(advanceCLIBinary(t), commandArguments...).CombinedOutput()
	status := 0
	if err != nil {
		exitError, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("advance launch: %v", err)
		}
		status = exitError.ExitCode()
	}
	var result runScopeResult
	if decodeError := json.Unmarshal(output, &result); decodeError != nil {
		t.Fatalf("decode advance result: %v\n%s", decodeError, output)
	}
	if result.QueueAdvance == nil {
		t.Fatalf("no queue_advance in result (status %d):\n%s", status, output)
	}
	return result, status
}

func runScopeContinuation(t *testing.T, repositoryRoot string, continuationArgv []string) (runScopeResult, int) {
	t.Helper()
	if len(continuationArgv) < 5 {
		t.Fatalf("no continuation to replay: %#v", continuationArgv)
	}
	return runScopeJSON(t, repositoryRoot, continuationArgv[4:]...)
}

func runScopeFindingCodes(result runScopeResult) []string {
	codes := []string{}
	for _, finding := range result.Findings {
		codes = append(codes, finding.Code)
	}
	return codes
}

func runScopeHasFinding(result runScopeResult, code string) bool {
	for _, finding := range result.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func runScopeFinish(t *testing.T, repositoryRoot, message string, requestIDs ...string) {
	t.Helper()
	for _, requestID := range requestIDs {
		completeClaimedFixture(t, repositoryRoot, requestID)
	}
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", message)
}

func runScopeWorkingIDs(t *testing.T, repositoryRoot string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(repositoryRoot, "do-work", "working"))
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	requestIDs := []string{}
	for _, entry := range entries {
		requestIDs = append(requestIDs, strings.TrimSuffix(entry.Name(), "-fixture.md"))
	}
	return requestIDs
}

// Replaying before any claim finishes must not claim another full bound, and
// finishing one claim releases exactly one slot.
func TestFanOutCeilingCountsUnfinishedClaimsAcrossReplays(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-901", "REQ-902", "REQ-903", "REQ-904", "REQ-905"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "", "")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, status := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	if status != 0 || len(first.QueueAdvance.Claimed) != 2 || len(first.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("first wave: status=%d %#v", status, first.QueueAdvance)
	}

	replay, replayStatus := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if replayStatus != 0 || replay.Outcome != "success" || len(replay.QueueAdvance.Claimed) != 0 {
		t.Fatalf("replay before completion claimed more work: status=%d outcome=%s claimed=%#v", replayStatus, replay.Outcome, replay.QueueAdvance.Claimed)
	}
	if replay.QueueAdvance.StopReason != "wait" || !runScopeHasFinding(replay, "QUEUE-CAPACITY-PAUSED") || len(replay.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("capacity pause was not typed: stop=%q findings=%v continuation=%v", replay.QueueAdvance.StopReason, runScopeFindingCodes(replay), replay.QueueAdvance.ContinuationArgv)
	}
	capacity := replay.QueueAdvance.Capacity
	if capacity == nil || capacity.Ceiling != 2 || capacity.Available != 0 || !reflect.DeepEqual(capacity.OwnedUnfinished, []string{"REQ-901", "REQ-902"}) {
		t.Fatalf("capacity evidence = %#v", capacity)
	}
	if got := runScopeWorkingIDs(t, repositoryRoot); !reflect.DeepEqual(got, []string{"REQ-901", "REQ-902"}) {
		t.Fatalf("working claims after replay = %v", got)
	}

	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-901")
	released, releasedStatus := runScopeContinuation(t, repositoryRoot, replay.QueueAdvance.ContinuationArgv)
	if releasedStatus != 0 || !reflect.DeepEqual(queueMemberIDs(released.QueueAdvance.Claimed), []string{"REQ-903"}) {
		t.Fatalf("one finished claim must release one slot: status=%d claimed=%#v", releasedStatus, released.QueueAdvance.Claimed)
	}
}

// A request captured after the run's first selection waits for the next run,
// and the pass that sees it says so. The end of the run is not an empty queue.
func TestFixedScopeRunLeavesNewlyCapturedRequestQueued(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-911", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-912", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-911"}) || first.QueueAdvance.Continuous {
		t.Fatalf("first wave = %#v", first.QueueAdvance)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-911")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-919", "pending", "", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate first, capture a new request")

	second, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(second.QueueAdvance.Claimed), []string{"REQ-912"}) {
		t.Fatalf("frozen member was not claimed: %#v", second.QueueAdvance.Claimed)
	}
	if !reflect.DeepEqual(second.QueueAdvance.OutsideScope, []string{"REQ-919"}) || !runScopeHasFinding(second, "QUEUE-OUTSIDE-RUN-SCOPE") {
		t.Fatalf("new request entered or left the scope silently: outside=%v findings=%v", second.QueueAdvance.OutsideScope, runScopeFindingCodes(second))
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-919-fixture.md")); err != nil {
		t.Fatalf("newly captured request left the queue: %v", err)
	}

	// A finished scope and an empty selection both report done. The
	// outside_scope list is what tells "this run is done, more is queued"
	// from "there is nothing to do".
	runScopeFinish(t, repositoryRoot, "integrate second", "REQ-912")
	finished, _ := runScopeContinuation(t, repositoryRoot, second.QueueAdvance.ContinuationArgv)
	if len(finished.QueueAdvance.Claimed) != 0 || finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 || !reflect.DeepEqual(finished.QueueAdvance.OutsideScope, []string{"REQ-919"}) {
		t.Fatalf("finished scope = %#v", finished.QueueAdvance)
	}
	// An older saved continuation, replayed after a restart, agrees.
	stale, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(stale.QueueAdvance.Claimed) != 0 || stale.QueueAdvance.StopReason != "done" || len(stale.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("stale continuation = %#v", stale.QueueAdvance)
	}
	emptyRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, emptyRoot, "archive", "REQ-910", "completed", "", "")
	commitAdvanceQueueFixture(t, emptyRoot)
	empty, _ := runScopeJSON(t, emptyRoot, "--fan-out", "2")
	if empty.QueueAdvance.StopReason != "done" || len(empty.QueueAdvance.OutsideScope) != 0 {
		t.Fatalf("empty selection: stop=%q outside=%v", empty.QueueAdvance.StopReason, empty.QueueAdvance.OutsideScope)
	}
}

// A fresh untargeted --fan-out selection while this checkout still holds
// unfinished claims is how a resumed run grew: it re-froze the whole queue on
// top of the claims it was meant to finish.
func TestFreshFanOutSelectionRefusesOverUnfinishedClaims(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-921", "REQ-922", "REQ-923"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "user_request: UR-920\n", "")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if len(first.QueueAdvance.Claimed) != 1 {
		t.Fatalf("first wave = %#v", first.QueueAdvance)
	}
	headBefore := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD"))

	fresh, freshStatus := runScopeJSON(t, repositoryRoot, "--fan-out", "5")
	if freshStatus == 0 || fresh.Outcome != "findings" || len(fresh.QueueAdvance.Claimed) != 0 || !runScopeHasFinding(fresh, "QUEUE-UNFINISHED-CLAIMS-FIRST") || fresh.QueueAdvance.StopReason != "wait" {
		t.Fatalf("fresh selection over an unfinished claim: status=%d outcome=%s stop=%q findings=%v claimed=%#v", freshStatus, fresh.Outcome, fresh.QueueAdvance.StopReason, runScopeFindingCodes(fresh), fresh.QueueAdvance.Claimed)
	}
	if headAfter := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD")); headAfter != headBefore {
		t.Fatalf("refused selection committed something")
	}

	// Naming the scope is the way through, and the ceiling still holds.
	targeted, targetedStatus := runScopeJSON(t, repositoryRoot, "UR-920", "--fan-out", "2")
	if targetedStatus != 0 || !reflect.DeepEqual(queueMemberIDs(targeted.QueueAdvance.Claimed), []string{"REQ-922"}) {
		t.Fatalf("targeted selection under the ceiling: status=%d claimed=%#v", targetedStatus, targeted.QueueAdvance.Claimed)
	}
}

// Thirteen claims under a ceiling of five is the consumer's state. Resuming
// must claim nothing, change nothing, and name every claim to finish.
func TestOverCapacityClaimsDrainWithoutNewClaims(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-931", "REQ-932", "REQ-933", "REQ-934", "REQ-935"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "user_request: UR-930\n", "## Plan\n\nKeep this plan.\n")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "UR-930", "--fan-out", "3")
	if len(first.QueueAdvance.Claimed) != 3 {
		t.Fatalf("setup claims = %#v", first.QueueAdvance.Claimed)
	}
	headBefore := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD"))

	resumed, status := runScopeJSON(t, repositoryRoot, "UR-930", "--fan-out", "1")
	if status != 0 || len(resumed.QueueAdvance.Claimed) != 0 || resumed.QueueAdvance.StopReason != "wait" {
		t.Fatalf("over-capacity resume: status=%d %#v", status, resumed.QueueAdvance)
	}
	if capacity := resumed.QueueAdvance.Capacity; capacity == nil || capacity.Available != 0 || !reflect.DeepEqual(capacity.OwnedUnfinished, []string{"REQ-931", "REQ-932", "REQ-933"}) {
		t.Fatalf("capacity evidence = %#v", resumed.QueueAdvance.Capacity)
	}
	if headAfter := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD")); headAfter != headBefore {
		t.Fatalf("an over-capacity resume wrote a commit")
	}
	for _, requestID := range []string{"REQ-931", "REQ-932", "REQ-933"} {
		contents := readAdvanceQueueFile(t, repositoryRoot, "do-work/working/"+requestID+"-fixture.md")
		if !strings.Contains(contents, "status: claimed") || !strings.Contains(contents, "Keep this plan.") {
			t.Fatalf("%s claim or plan was lost:\n%s", requestID, contents)
		}
	}

	// Draining to one below the ceiling is not enough room; draining all is.
	runScopeFinish(t, repositoryRoot, "integrate two", "REQ-931", "REQ-932")
	stillFull, _ := runScopeContinuation(t, repositoryRoot, resumed.QueueAdvance.ContinuationArgv)
	if len(stillFull.QueueAdvance.Claimed) != 0 || stillFull.QueueAdvance.StopReason != "wait" {
		t.Fatalf("claimed while still at the ceiling: %#v", stillFull.QueueAdvance)
	}
	runScopeFinish(t, repositoryRoot, "integrate third", "REQ-933")
	drained, _ := runScopeContinuation(t, repositoryRoot, resumed.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(drained.QueueAdvance.Claimed), []string{"REQ-934"}) {
		t.Fatalf("drained ceiling did not release: %#v", drained.QueueAdvance.Claimed)
	}
}

// Another writer's claim and a claim already merged and held for heavy lanes
// occupy no builder here: neither counts, and neither is touched.
func TestCeilingIgnoresForeignAndHeldClaims(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-941", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-942", "pending", "", "")
	foreignPath := writeAdvanceRequest(t, repositoryRoot, "working", "REQ-948", "claimed", "claimed_at: 2026-11-01T10:00:00Z\n", "")
	writeAdvanceFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-948: Fixture REQ-948 — claimed 2026-11-01T10:00:00Z — writer: other-host:/somewhere/else\n")
	commitAdvanceQueueFixture(t, repositoryRoot)
	baseCommit := strings.TrimSpace(string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD")))
	writeAdvanceRequest(t, repositoryRoot, "working", "REQ-949", "claimed", "claimed_at: 2026-11-01T10:00:00Z\ncommit: "+baseCommit+"\n", "## Heavy Verification Plan\n\nLanes wait for the drain.\n")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "held claim")
	foreignBefore := readAdvanceQueueFile(t, repositoryRoot, foreignPath)

	result, status := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if status != 0 || !reflect.DeepEqual(queueMemberIDs(result.QueueAdvance.Claimed), []string{"REQ-941"}) {
		t.Fatalf("foreign or held claim consumed the ceiling: status=%d outcome=%s findings=%v %#v", status, result.Outcome, runScopeFindingCodes(result), result.QueueAdvance)
	}
	if foreignAfter := readAdvanceQueueFile(t, repositoryRoot, foreignPath); foreignAfter != foreignBefore {
		t.Fatalf("foreign claim changed:\n%s", foreignAfter)
	}
	if checkpoint := readAdvanceQueueFile(t, repositoryRoot, "do-work/CHECKPOINT.md"); !strings.Contains(checkpoint, "REQ-948: Fixture REQ-948 — claimed 2026-11-01T10:00:00Z — writer: other-host:/somewhere/else") {
		t.Fatalf("foreign checkpoint entry was rewritten:\n%s", checkpoint)
	}
	paused, _ := runScopeContinuation(t, repositoryRoot, result.QueueAdvance.ContinuationArgv)
	if paused.QueueAdvance.StopReason != "wait" || !reflect.DeepEqual(paused.QueueAdvance.Capacity.OwnedUnfinished, []string{"REQ-941"}) {
		t.Fatalf("only this checkout's own unfinished claim counts: %#v", paused.QueueAdvance)
	}
}

// --continuous is the explicit mode that keeps the old behaviour: requests
// captured mid-run join it, and it may start over unfinished claims. The
// ceiling still bounds it.
func TestContinuousRunAdmitsNewlyCapturedRequests(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-951", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, status := runScopeJSON(t, repositoryRoot, "--fan-out", "1", "--continuous")
	if status != 0 || !first.QueueAdvance.Continuous || !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-951"}) || len(first.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("continuous start: status=%d %#v", status, first.QueueAdvance)
	}
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-959", "pending", "", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "capture mid-run")

	paused, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(paused.QueueAdvance.Claimed) != 0 || paused.QueueAdvance.StopReason != "wait" || !reflect.DeepEqual(paused.QueueAdvance.FrozenMembers, []string{"REQ-951", "REQ-959"}) {
		t.Fatalf("continuous run must admit the new request yet respect the ceiling: %#v", paused.QueueAdvance)
	}
	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-951")
	second, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(second.QueueAdvance.Claimed), []string{"REQ-959"}) || len(second.QueueAdvance.OutsideScope) != 0 {
		t.Fatalf("continuous run did not claim the newly captured request: %#v", second.QueueAdvance)
	}

	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-958", "pending", "", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "capture again")
	fresh, freshStatus := runScopeJSON(t, repositoryRoot, "--fan-out", "2", "--continuous")
	if freshStatus != 0 || !reflect.DeepEqual(queueMemberIDs(fresh.QueueAdvance.Claimed), []string{"REQ-958"}) {
		t.Fatalf("explicit continuous selection over an unfinished claim: status=%d outcome=%s %#v", freshStatus, fresh.Outcome, fresh.QueueAdvance)
	}
	// A continuous run that finished everything it admitted hands back no continuation.
	runScopeFinish(t, repositoryRoot, "integrate the rest", "REQ-959", "REQ-958")
	idle, _ := runScopeContinuation(t, repositoryRoot, fresh.QueueAdvance.ContinuationArgv)
	if idle.QueueAdvance.StopReason != "done" || len(idle.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("finished continuous run: stop=%q continuation=%v", idle.QueueAdvance.StopReason, idle.QueueAdvance.ContinuationArgv)
	}
}

// The serial loop passes no --fan-out. It claims one request per finished
// request, so it has no ceiling, and a claim set aside by recovery must not
// stop it (the one-broken-pipe rule).
func TestSerialDefaultHasNoCeiling(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-961", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-962", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot)
	second, status := runScopeJSON(t, repositoryRoot)
	if status != 0 || len(first.QueueAdvance.Claimed) != 1 || !reflect.DeepEqual(queueMemberIDs(second.QueueAdvance.Claimed), []string{"REQ-962"}) || second.QueueAdvance.Capacity != nil {
		t.Fatalf("serial default: status=%d first=%#v second=%#v", status, first.QueueAdvance, second.QueueAdvance)
	}
}

// A fixed scope still finishes the work it authorized. A member that went back
// to the queue (a gate deferral, a takeover reset) is claimed again, and the
// repair request its deferral minted joins; an unrelated new request does not.
func TestFixedScopeReclaimsReturnedMemberAndItsGateRepair(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-971", "pending", "user_request: UR-970\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-971"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}

	// What defer-gate leaves: the parent pending behind a minted repair.
	if err := os.Remove(filepath.Join(repositoryRoot, "do-work", "working", "REQ-971-fixture.md")); err != nil {
		t.Fatal(err)
	}
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-971", "pending", "user_request: UR-970\ngate_deferred: true\ndepends_on: [REQ-978]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-978", "pending", "user_request: UR-970\nrepository_gate_repair: true\nrelated: [REQ-971]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-979", "pending", "", "")
	writeAdvanceFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral and an unrelated capture")

	repair, status := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(repair.QueueAdvance.Claimed), []string{"REQ-978"}) {
		t.Fatalf("gate repair did not join the scope: status=%d outcome=%s findings=%v %#v", status, repair.Outcome, runScopeFindingCodes(repair), repair.QueueAdvance)
	}
	if !reflect.DeepEqual(repair.QueueAdvance.OutsideScope, []string{"REQ-979"}) {
		t.Fatalf("outside scope = %v", repair.QueueAdvance.OutsideScope)
	}
	runScopeFinish(t, repositoryRoot, "integrate repair", "REQ-978")
	parent, _ := runScopeContinuation(t, repositoryRoot, repair.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(parent.QueueAdvance.Claimed), []string{"REQ-971"}) {
		t.Fatalf("returned member was not claimed again: %#v", parent.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-979-fixture.md")); err != nil {
		t.Fatalf("unrelated new request left the queue: %v", err)
	}
}

// One checkout reached through a symlink is still one writer. Reading its own
// claim as foreign would free the slot the claim holds.
func TestCeilingCountsOwnClaimThroughSymlinkedRoot(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-981", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-982", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if len(first.QueueAdvance.Claimed) != 1 {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	linkedRoot := filepath.Join(t.TempDir(), "linked-checkout")
	if err := os.Symlink(repositoryRoot, linkedRoot); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}
	replay, _ := runScopeContinuation(t, linkedRoot, first.QueueAdvance.ContinuationArgv)
	if len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "wait" {
		t.Fatalf("own claim read as foreign through a symlink: %#v", replay.QueueAdvance)
	}
}

// A continuation saved by a release without the ceiling carries only
// --dispatch-bound. An in-flight run that upgrades must stay bounded.
func TestLegacyFanOutContinuationKeepsCeiling(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-986", "REQ-987", "REQ-988", "REQ-989"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "", "")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	legacy := []string{}
	for index := 0; index < len(first.QueueAdvance.ContinuationArgv); index++ {
		if first.QueueAdvance.ContinuationArgv[index] == "--active-ceiling" {
			index++
			continue
		}
		legacy = append(legacy, first.QueueAdvance.ContinuationArgv[index])
	}
	replay, _ := runScopeContinuation(t, repositoryRoot, legacy)
	if len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "wait" {
		t.Fatalf("legacy continuation claimed past two unfinished claims: %#v", replay.QueueAdvance)
	}
}

// An explicitly named REQ bypasses depends_on, so a gate-deferred parent named
// that way must not be claimed again while its repair is still open.
func TestReturnedExplicitMemberWaitsForItsDependency(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-991", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-992", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "REQ-991", "REQ-992", "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-991"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	if err := os.Remove(filepath.Join(repositoryRoot, "do-work", "working", "REQ-991-fixture.md")); err != nil {
		t.Fatal(err)
	}
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-991", "pending", "gate_deferred: true\ndepends_on: [REQ-998]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-998", "pending", "repository_gate_repair: true\n", "")
	writeAdvanceFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral")

	replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(replay.QueueAdvance.Claimed), []string{"REQ-992"}) {
		t.Fatalf("deferred parent must wait behind its open repair: %#v", replay.QueueAdvance.Claimed)
	}
}

// Members that are blocked, with nothing in flight, end the run: no claim here
// can free them, so this is done and not a wait. The continuation stays,
// because the blocked member is still the run's work.
func TestRunWithOnlyBlockedMembersLeftIsDone(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-995", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-996", "blocked", "blocked_by: an operator\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	runScopeFinish(t, repositoryRoot, "integrate", "REQ-995")
	last, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if last.QueueAdvance.StopReason != "done" || len(last.QueueAdvance.ContinuationArgv) == 0 || last.QueueAdvance.Capacity == nil || len(last.QueueAdvance.Capacity.OwnedUnfinished) != 0 {
		t.Fatalf("blocked remainder = %#v", last.QueueAdvance)
	}
}

// A replay while members are claimed and none is finished is a wait, not the
// end of the run: the work loop exits on done, and a coordinator replays the
// continuation while its builders are still working.
func TestMembersInFlightIsAWaitNotTheEnd(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-701", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-702", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-703", "pending", "depends_on: [REQ-701]\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "3")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-701", "REQ-702"}) || len(first.QueueAdvance.FrozenMembers) != 3 {
		t.Fatalf("setup claims = %#v", first.QueueAdvance)
	}

	// REQ-703 waits on REQ-701, which is being built: a free slot and no
	// claimable member is still a wait, because a build in flight frees it.
	waiting, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(waiting.QueueAdvance.Claimed) != 0 || waiting.QueueAdvance.StopReason != "wait" || len(waiting.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("waiting member behind a build in flight = %#v", waiting.QueueAdvance)
	}
	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-701")
	third, _ := runScopeContinuation(t, repositoryRoot, waiting.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(third.QueueAdvance.Claimed), []string{"REQ-703"}) {
		t.Fatalf("freed dependent was not claimed: %#v", third.QueueAdvance)
	}

	// Every member is now claimed and two are unfinished.
	replay, status := runScopeContinuation(t, repositoryRoot, third.QueueAdvance.ContinuationArgv)
	if status != 0 || replay.Outcome != "success" || len(replay.QueueAdvance.Claimed) != 0 {
		t.Fatalf("replay mid-build: status=%d outcome=%s %#v", status, replay.Outcome, replay.QueueAdvance)
	}
	if replay.QueueAdvance.StopReason != "wait" || !runScopeHasFinding(replay, "QUEUE-MEMBERS-IN-FLIGHT") || len(replay.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("a run with unfinished members reported its end: stop=%q findings=%v continuation=%v", replay.QueueAdvance.StopReason, runScopeFindingCodes(replay), replay.QueueAdvance.ContinuationArgv)
	}
	runScopeFinish(t, repositoryRoot, "integrate second", "REQ-702")
	oneLeft, _ := runScopeContinuation(t, repositoryRoot, replay.QueueAdvance.ContinuationArgv)
	if oneLeft.QueueAdvance.StopReason != "wait" {
		t.Fatalf("one unfinished member left: stop=%q", oneLeft.QueueAdvance.StopReason)
	}
	runScopeFinish(t, repositoryRoot, "integrate third", "REQ-703")
	done, _ := runScopeContinuation(t, repositoryRoot, oneLeft.QueueAdvance.ContinuationArgv)
	if done.QueueAdvance.StopReason != "done" || len(done.QueueAdvance.ContinuationArgv) != 0 || runScopeHasFinding(done, "QUEUE-MEMBERS-IN-FLIGHT") {
		t.Fatalf("finished run = %#v findings=%v", done.QueueAdvance, runScopeFindingCodes(done))
	}
}

// A parent stays pending behind a failed repair. An explicitly named REQ
// bypasses depends_on at selection, so the replay itself must apply the
// dependency rule selection uses: a dependency that left the queue as failed
// is not a satisfied one.
func TestReturnedExplicitMemberStaysOutBehindFailedDependency(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-711", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-712", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "REQ-711", "REQ-712", "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-711"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	if err := os.Remove(filepath.Join(repositoryRoot, "do-work", "working", "REQ-711-fixture.md")); err != nil {
		t.Fatal(err)
	}
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-711", "pending", "gate_deferred: true\ndepends_on: [REQ-718]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "archive", "REQ-718", "failed", "repository_gate_repair: true\n", "")
	writeAdvanceFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral, then the repair failed")

	replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(replay.QueueAdvance.Claimed), []string{"REQ-712"}) || !runScopeHasFinding(replay, "DEPENDENCIES-UNMET") {
		t.Fatalf("parent behind a failed repair was claimed again or not reported: claimed=%#v findings=%v", replay.QueueAdvance.Claimed, runScopeFindingCodes(replay))
	}
	runScopeFinish(t, repositoryRoot, "integrate the other member", "REQ-712")
	// The run ends with the parent named as waiting, never silently: it is
	// still a member, so the continuation stays and the blocker is reported.
	last, lastStatus := runScopeContinuation(t, repositoryRoot, replay.QueueAdvance.ContinuationArgv)
	if lastStatus == 0 || len(last.QueueAdvance.Claimed) != 0 || last.QueueAdvance.StopReason != "done" || !runScopeHasFinding(last, "DEPENDENCIES-UNMET") || len(last.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("parent behind a failed repair at the end of the run: status=%d stop=%q findings=%v %#v", lastStatus, last.QueueAdvance.StopReason, runScopeFindingCodes(last), last.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-711-fixture.md")); err != nil {
		t.Fatalf("parent left the queue: %v", err)
	}
}

// A member whose queue file stops parsing mid-run is still this run's work.
// Counting it as gone ended the run with no finding. Both
// damaged shapes keep the code they had before the run scope was fixed: a
// file without its id line is refused at the claim, and a file without
// frontmatter is excluded by selection.
func TestUnparseableMemberStaysInRunAndIsReported(t *testing.T) {
	for _, damaged := range []struct{ name, contents, wantCode string }{
		{"lost id line", "---\ntitle: Fixture REQ-722\nstatus: pending\n---\n\n", "REQUEST-SNAPSHOT-STALE"},
		{"lost frontmatter", "no frontmatter here\n", "INVALID-REQUEST"},
	} {
		t.Run(damaged.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-721", "pending", "", "")
			memberPath := writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-722", "pending", "", "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-723", "pending", "", "")
			commitAdvanceQueueFixture(t, repositoryRoot)
			first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
			if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-721"}) {
				t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
			}
			completeClaimedFixture(t, repositoryRoot, "REQ-721")
			writeAdvanceFile(t, repositoryRoot, memberPath, damaged.contents)
			runAdvanceGit(t, repositoryRoot, "add", "do-work")
			runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate first; the second member file is damaged")

			// One damaged member is reported and does not strand the member behind it.
			behind, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
			if !reflect.DeepEqual(queueMemberIDs(behind.QueueAdvance.Claimed), []string{"REQ-723"}) || !runScopeHasFinding(behind, damaged.wantCode) {
				t.Fatalf("member behind the damaged one: claimed=%#v findings=%v", behind.QueueAdvance.Claimed, runScopeFindingCodes(behind))
			}
			runScopeFinish(t, repositoryRoot, "integrate the member behind it", "REQ-723")
			replay, status := runScopeContinuation(t, repositoryRoot, behind.QueueAdvance.ContinuationArgv)
			if status == 0 || len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "done" || !runScopeHasFinding(replay, damaged.wantCode) {
				t.Fatalf("damaged member: status=%d stop=%q findings=%v %#v", status, replay.QueueAdvance.StopReason, runScopeFindingCodes(replay), replay.QueueAdvance)
			}
			if len(replay.QueueAdvance.ContinuationArgv) == 0 || !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-721", "REQ-722", "REQ-723"}) {
				t.Fatalf("damaged member left the run: %#v", replay.QueueAdvance)
			}
		})
	}
}

// The stop reason and the continuation must agree. A claim this run never
// made must not keep a finished run replayable.
func TestFinishedScopeEndsDespiteUnrelatedClaim(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "working", "REQ-739", "claimed", "claimed_at: 2026-11-01T10:00:00Z\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-731", "pending", "user_request: UR-730\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-732", "pending", "user_request: UR-730\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "UR-730", "--fan-out", "3")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-731", "REQ-732"}) {
		t.Fatalf("setup claims = %#v", first.QueueAdvance.Claimed)
	}
	runScopeFinish(t, repositoryRoot, "integrate both", "REQ-731", "REQ-732")
	finished, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("finished scope beside an unrelated claim: stop=%q continuation=%v", finished.QueueAdvance.StopReason, finished.QueueAdvance.ContinuationArgv)
	}
	if capacity := finished.QueueAdvance.Capacity; capacity == nil || !reflect.DeepEqual(capacity.OwnedUnfinished, []string{"REQ-739"}) {
		t.Fatalf("the unrelated claim still holds its slot: %#v", finished.QueueAdvance.Capacity)
	}
}

// A member can wait on a claim this checkout holds that is not a member of the
// run. The run waits for that claim too: reporting done there would end a run
// that the next finished claim lets continue.
func TestRunWaitsForClaimItsMemberDependsOn(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "working", "REQ-749", "claimed", "claimed_at: 2026-11-01T10:00:00Z\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-741", "pending", "user_request: UR-740\ndepends_on: [REQ-749]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-742", "pending", "user_request: UR-740\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "UR-740", "--fan-out", "3")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-742"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	runScopeFinish(t, repositoryRoot, "integrate the free member", "REQ-742")
	waiting, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(waiting.QueueAdvance.Claimed) != 0 || waiting.QueueAdvance.StopReason != "wait" || len(waiting.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("member waiting on a claim outside the run: %#v", waiting.QueueAdvance)
	}
	waitedFor := []string{}
	for _, finding := range waiting.Findings {
		if finding.Code == "QUEUE-MEMBERS-IN-FLIGHT" {
			waitedFor = finding.AffectedIDs
		}
	}
	if !reflect.DeepEqual(waitedFor, []string{"REQ-749"}) {
		t.Fatalf("the claim to wait for is not named: %v", waitedFor)
	}
	runScopeFinish(t, repositoryRoot, "the outside claim finishes", "REQ-749")
	freed, _ := runScopeContinuation(t, repositoryRoot, waiting.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(freed.QueueAdvance.Claimed), []string{"REQ-741"}) {
		t.Fatalf("freed member was not claimed: %#v", freed.QueueAdvance)
	}
}

// A run in flight when the checkout upgrades holds a continuation in the
// 0.334.2 shape: a path, a provenance and a consumed flag after each member
// id. Only the id is read from it. The replay must hold the ceiling, claim the
// member that is still queued once a slot frees, and hand back the new shape.
func TestSavedContinuationFromOlderReleaseStillReplays(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-781", "REQ-782", "REQ-783"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "", "")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-781", "REQ-782"}) {
		t.Fatalf("setup claims = %#v", first.QueueAdvance.Claimed)
	}
	older := []string{"do-work-cli", "--format", "json", "advance", "--dispatch-bound", "2", "--active-ceiling", "2",
		"--frozen-member", "REQ-781", "do-work/working/REQ-781-fixture.md", "default", "true",
		"--frozen-member", "REQ-782", "do-work/working/REQ-782-fixture.md", "default", "true",
		"--frozen-member", "REQ-783", "do-work/queue/REQ-783-fixture.md", "default", "false"}
	full, _ := runScopeContinuation(t, repositoryRoot, older)
	if len(full.QueueAdvance.Claimed) != 0 || full.QueueAdvance.StopReason != "wait" || !reflect.DeepEqual(full.QueueAdvance.FrozenMembers, []string{"REQ-781", "REQ-782", "REQ-783"}) {
		t.Fatalf("older continuation at a full ceiling = %#v", full.QueueAdvance)
	}
	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-781")
	freed, _ := runScopeContinuation(t, repositoryRoot, older)
	if !reflect.DeepEqual(queueMemberIDs(freed.QueueAdvance.Claimed), []string{"REQ-783"}) {
		t.Fatalf("older continuation after a slot freed: %#v", freed.QueueAdvance)
	}
	if !containsArgument(freed.QueueAdvance.ContinuationArgv, "--run-member") || containsArgument(freed.QueueAdvance.ContinuationArgv, "--frozen-member") {
		t.Fatalf("continuation was not handed back in the id-only shape: %v", freed.QueueAdvance.ContinuationArgv)
	}
}

// A held member's status is all a replay knows about it. Reading the member
// as still open made every replay after a hold try the hold again and refuse
// with REQUEST-SNAPSHOT-STALE, so the run could neither wait nor end.
func TestRunWithHeldMemberReplaysAndEnds(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-871", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "archive/UR-870", "REQ-871", "completed", "commit: abc1234\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-872", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-872"}) || !runScopeHasFinding(first, "QUEUE-ARCHIVE-COLLISION-HELD") {
		t.Fatalf("setup: claimed=%#v findings=%v", first.QueueAdvance.Claimed, runScopeFindingCodes(first))
	}
	building, buildingStatus := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if buildingStatus != 0 || building.QueueAdvance.StopReason != "wait" || runScopeHasFinding(building, "REQUEST-SNAPSHOT-STALE") {
		t.Fatalf("replay beside a held member: status=%d stop=%q findings=%v", buildingStatus, building.QueueAdvance.StopReason, runScopeFindingCodes(building))
	}
	runScopeFinish(t, repositoryRoot, "integrate", "REQ-872")
	ended, endedStatus := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if endedStatus != 0 || ended.QueueAdvance.StopReason != "done" || len(ended.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("run with only a held member left: status=%d stop=%q continuation=%v", endedStatus, ended.QueueAdvance.StopReason, ended.QueueAdvance.ContinuationArgv)
	}
}

// A pass that stopped early on a refused claim, unblock or hold has neither
// waited nor ended: the member is still in the queue. It reported done, which
// sends the work loop to its exit. The refusal finding is the answer, so the
// pass gives no stop reason, keeps its continuation, and claims no member
// behind the refusal.
func TestRefusedPassReportsNoStopReason(t *testing.T) {
	for _, refusal := range []struct {
		name, status, frontmatter string
		collision                 bool
	}{
		{name: "claim refused", status: "pending"},
		{name: "unblock refused", status: "blocked", frontmatter: "blocked_by: waiting\nblocked_check: exit 0\n"},
		{name: "hold refused", status: "pending", collision: true},
	} {
		t.Run(refusal.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			memberPath := writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-751", refusal.status, refusal.frontmatter, "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-752", "pending", "", "")
			if refusal.collision {
				writeAdvanceRequest(t, repositoryRoot, "archive/UR-750", "REQ-751", "completed", "commit: abc1234\n", "")
			}
			commitAdvanceQueueFixture(t, repositoryRoot)
			writeAdvanceFile(t, repositoryRoot, memberPath, readAdvanceQueueFile(t, repositoryRoot, memberPath)+"\nlocal dirt\n")

			refused, status := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
			if status != 1 || refused.Outcome != "refused" || !runScopeHasFinding(refused, "GIT-DIRTY-TARGET") || len(refused.QueueAdvance.Claimed) != 0 {
				t.Fatalf("setup: status=%d outcome=%s findings=%v claimed=%#v", status, refused.Outcome, runScopeFindingCodes(refused), refused.QueueAdvance.Claimed)
			}
			if refused.QueueAdvance.StopReason != "" || len(refused.QueueAdvance.ContinuationArgv) == 0 {
				t.Fatalf("a refused pass named a stop or dropped its continuation: stop=%q continuation=%v", refused.QueueAdvance.StopReason, refused.QueueAdvance.ContinuationArgv)
			}
		})
	}
}

// A full ceiling stops claims, not reports. The pass ended done with the
// blocked member still in its continuation and no finding that named it, so
// the exit summary had no reason to show for the member left in the queue.
func TestBlockedMemberIsReportedAtFullCeiling(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-761", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-762", "blocked", "blocked_by: an operator\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "REQ-761", "REQ-762", "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-761"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	// The member finishes, and another claim of this checkout takes the one slot.
	completeClaimedFixture(t, repositoryRoot, "REQ-761")
	writeAdvanceRequest(t, repositoryRoot, "working", "REQ-769", "claimed", "claimed_at: 2026-11-01T10:00:00Z\n", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate the member; an unrelated claim fills the ceiling")

	full, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if capacity := full.QueueAdvance.Capacity; capacity == nil || capacity.Available != 0 || len(full.QueueAdvance.Claimed) != 0 {
		t.Fatalf("setup: the ceiling is not full or something was claimed: %#v", full.QueueAdvance)
	}
	blockerNamesMember := false
	for _, finding := range full.Findings {
		if finding.Code != "QUEUE-OUTSIDE-RUN-SCOPE" && reflect.DeepEqual(finding.AffectedIDs, []string{"REQ-762"}) {
			blockerNamesMember = true
		}
	}
	if !blockerNamesMember || full.QueueAdvance.StopReason != "done" || len(full.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("blocked member at a full ceiling: stop=%q findings=%v continuation=%v", full.QueueAdvance.StopReason, runScopeFindingCodes(full), full.QueueAdvance.ContinuationArgv)
	}
	if got := runScopeWorkingIDs(t, repositoryRoot); !reflect.DeepEqual(got, []string{"REQ-769"}) {
		t.Fatalf("a pass at a full ceiling claimed: working = %v", got)
	}
}

// An explicitly named REQ bypasses depends_on. The continuation carries ids
// only, so a replay must claim with the provenance of the selection it just
// ran: with any other value the claim applies the dependency rule and refuses
// a member the user named.
func TestExplicitMemberWithUnmetDependencyIsClaimedOnReplay(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-771", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-772", "pending", "depends_on: [REQ-779]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-779", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "REQ-771", "REQ-772")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-771"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance.Claimed)
	}
	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-771")

	replay, status := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if status != 0 || !reflect.DeepEqual(queueMemberIDs(replay.QueueAdvance.Claimed), []string{"REQ-772"}) || replay.QueueAdvance.Claimed[0].Provenance != "explicit-req" {
		t.Fatalf("named member behind an unmet dependency on a replay: status=%d findings=%v claimed=%#v", status, runScopeFindingCodes(replay), replay.QueueAdvance.Claimed)
	}
	if got := runScopeWorkingIDs(t, repositoryRoot); !reflect.DeepEqual(got, []string{"REQ-772"}) {
		t.Fatalf("working claims after the replay = %v", got)
	}
}

// runScopeReturnToQueue leaves what defer-gate leaves for a claimed member: the
// record back in the queue with the given frontmatter and no checkpoint claim.
func runScopeReturnToQueue(t *testing.T, repositoryRoot, requestID, frontmatter string) {
	t.Helper()
	if err := os.Remove(filepath.Join(repositoryRoot, "do-work", "working", requestID+"-fixture.md")); err != nil {
		t.Fatal(err)
	}
	writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", frontmatter, "")
	writeAdvanceFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n")
}

// runScopeFindingNames reports whether a finding with this code names exactly
// this one request.
func runScopeFindingNames(result runScopeResult, code, requestID string) bool {
	for _, finding := range result.Findings {
		if finding.Code == code && reflect.DeepEqual(finding.AffectedIDs, []string{requestID}) {
			return true
		}
	}
	return false
}

// A run named by REQ or UR tokens never selects afresh, so a replay is the only
// command that can say done. The pass that claimed its last member returned an
// empty continuation and no stop reason, which left the work loop no way to end.
func TestTargetedSerialContinuationReachesDone(t *testing.T) {
	for _, target := range []struct {
		name   string
		tokens []string
	}{
		{name: "REQ tokens", tokens: []string{"REQ-601", "REQ-602"}},
		{name: "UR token", tokens: []string{"UR-600"}},
	} {
		t.Run(target.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-601", "pending", "user_request: UR-600\n", "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-602", "pending", "user_request: UR-600\n", "")
			commitAdvanceQueueFixture(t, repositoryRoot)
			first, _ := runScopeJSON(t, repositoryRoot, target.tokens...)
			if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-601"}) || len(first.QueueAdvance.ContinuationArgv) == 0 {
				t.Fatalf("setup claim = %#v", first.QueueAdvance)
			}
			urTarget := target.tokens[0] == "UR-600"
			if urTarget {
				// A member of the same UR captured after the run began.
				writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-609", "pending", "user_request: UR-600\n", "")
			}
			runScopeFinish(t, repositoryRoot, "integrate first", "REQ-601")

			last, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
			if !reflect.DeepEqual(queueMemberIDs(last.QueueAdvance.Claimed), []string{"REQ-602"}) || len(last.QueueAdvance.ContinuationArgv) == 0 {
				t.Fatalf("the pass that claims a targeted run's last member must keep its continuation: %#v", last.QueueAdvance)
			}
			building, _ := runScopeContinuation(t, repositoryRoot, last.QueueAdvance.ContinuationArgv)
			if len(building.QueueAdvance.Claimed) != 0 || building.QueueAdvance.StopReason != "wait" || !runScopeHasFinding(building, "QUEUE-MEMBERS-IN-FLIGHT") || len(building.QueueAdvance.ContinuationArgv) == 0 {
				t.Fatalf("replay while the last member is built: stop=%q findings=%v %#v", building.QueueAdvance.StopReason, runScopeFindingCodes(building), building.QueueAdvance)
			}
			runScopeFinish(t, repositoryRoot, "integrate last", "REQ-602")
			finished, _ := runScopeContinuation(t, repositoryRoot, building.QueueAdvance.ContinuationArgv)
			if len(finished.QueueAdvance.Claimed) != 0 || finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 {
				t.Fatalf("replay after the last member finished: %#v", finished.QueueAdvance)
			}
			if !urTarget {
				return
			}
			if !reflect.DeepEqual(finished.QueueAdvance.FrozenMembers, []string{"REQ-601", "REQ-602"}) || !reflect.DeepEqual(finished.QueueAdvance.OutsideScope, []string{"REQ-609"}) || !runScopeHasFinding(finished, "QUEUE-OUTSIDE-RUN-SCOPE") {
				t.Fatalf("the late UR member entered the run or left it silently: findings=%v %#v", runScopeFindingCodes(finished), finished.QueueAdvance)
			}
			if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-609-fixture.md")); err != nil {
				t.Fatalf("the late UR member left the queue: %v", err)
			}
		})
	}

	// For comparison: the untargeted serial loop still ends its run on the pass
	// that claims, because its next boundary selects afresh.
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-611", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-612", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	untargeted, _ := runScopeJSON(t, repositoryRoot)
	if !reflect.DeepEqual(queueMemberIDs(untargeted.QueueAdvance.Claimed), []string{"REQ-611"}) || len(untargeted.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("untargeted serial claim = %#v", untargeted.QueueAdvance)
	}
}

// A gate deferral can fold its repair into an open repair another UR owns. A
// run targeted at the parent's UR never selected that repair, so the replay
// dropped it and said done while the repair that unblocks its member waited.
func TestTargetedURReplayAdmitsFoldedGateRepair(t *testing.T) {
	// deferIntoForeignRepair claims REQ-621 of UR-620, then returns it behind
	// REQ-628, a repair UR-690 owns, and replays the run's continuation.
	deferIntoForeignRepair := func(t *testing.T, repairFrontmatter string, tokens ...string) (string, runScopeResult) {
		t.Helper()
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-621", "pending", "user_request: UR-620\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)
		first, _ := runScopeJSON(t, repositoryRoot, append(tokens, "--fan-out", "1")...)
		if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-621"}) {
			t.Fatalf("setup claim = %#v", first.QueueAdvance)
		}
		runScopeReturnToQueue(t, repositoryRoot, "REQ-621", "user_request: UR-620\ngate_deferred: true\ndepends_on: [REQ-628]\n")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-628", "pending", "user_request: UR-690\nrepository_gate_repair: true\n"+repairFrontmatter, "")
		// Ready work in the repair's UR, and the repair's own prerequisite: neither joins.
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-629", "pending", "user_request: UR-690\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-627", "pending", "", "")
		runAdvanceGit(t, repositoryRoot, "add", "do-work")
		runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral folded into another UR's repair")
		replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		return repositoryRoot, replay
	}
	for _, row := range []struct {
		name              string
		repairFrontmatter string
		repairReady       bool
	}{
		{name: "ready repair", repairReady: true},
		{name: "repair behind its own dependency", repairFrontmatter: "depends_on: [REQ-627]\n"},
	} {
		t.Run(row.name, func(t *testing.T) {
			repositoryRoot, replay := deferIntoForeignRepair(t, row.repairFrontmatter, "UR-620")
			if !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-621", "REQ-628"}) {
				t.Fatalf("only the folded repair joins the run: findings=%v %#v", runScopeFindingCodes(replay), replay.QueueAdvance)
			}
			if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-629-fixture.md")); err != nil {
				t.Fatalf("ready work in the repair's UR was taken: %v", err)
			}
			if row.repairReady {
				if !reflect.DeepEqual(queueMemberIDs(replay.QueueAdvance.Claimed), []string{"REQ-628"}) || replay.QueueAdvance.StopReason == "done" {
					t.Fatalf("a ready folded repair must be claimed, and the run is not done: stop=%q %#v", replay.QueueAdvance.StopReason, replay.QueueAdvance)
				}
				return
			}
			if len(replay.QueueAdvance.Claimed) != 0 || !runScopeFindingNames(replay, "DEPENDENCIES-UNMET", "REQ-628") {
				t.Fatalf("a blocked folded repair stays queued and is reported: findings=%v %#v", runScopeFindingCodes(replay), replay.QueueAdvance)
			}
			if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-628-fixture.md")); err != nil {
				t.Fatalf("the blocked repair left the queue: %v", err)
			}
		})
	}

	// A parent also named by its own REQ token keeps the explicit repair
	// boundary, even beside its UR token: the repair does not join.
	t.Run("parent named by its own REQ token", func(t *testing.T) {
		repositoryRoot, replay := deferIntoForeignRepair(t, "", "UR-620", "REQ-621")
		if !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-621"}) || len(replay.QueueAdvance.Claimed) != 0 || !runScopeFindingNames(replay, "DEPENDENCIES-UNMET", "REQ-621") {
			t.Fatalf("an explicitly named parent admitted its repair: findings=%v %#v", runScopeFindingCodes(replay), replay.QueueAdvance)
		}
		if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-628-fixture.md")); err != nil {
			t.Fatalf("the repair left the queue: %v", err)
		}
	})
}

// Membership is fixed, but the claim order is the selector's. Walking the
// saved members spent the one free slot on an ordinary sibling, which then met
// the same red repository gate the queued repair exists to fix.
func TestReplayClaimsGateRepairBeforeOrdinaryMember(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-631", "pending", "user_request: UR-630\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-632", "pending", "user_request: UR-630\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-631"}) || !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-631", "REQ-632"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance)
	}
	runScopeReturnToQueue(t, repositoryRoot, "REQ-631", "user_request: UR-630\ngate_deferred: true\ndepends_on: [REQ-638]\n")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-638", "pending", "user_request: UR-630\nrepository_gate_repair: true\n", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral")

	replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	selectedIDs := []string{}
	for _, record := range replay.Selected {
		selectedIDs = append(selectedIDs, record.RequestID)
	}
	if !reflect.DeepEqual(selectedIDs, []string{"REQ-638", "REQ-632"}) {
		t.Fatalf("fresh selection must rank the repair first: selected=%v", selectedIDs)
	}
	if !reflect.DeepEqual(queueMemberIDs(replay.QueueAdvance.Claimed), []string{"REQ-638"}) {
		t.Fatalf("the one slot went to an ordinary member ahead of the repair: claimed=%#v", replay.QueueAdvance.Claimed)
	}
	if !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-631", "REQ-632", "REQ-638"}) {
		t.Fatalf("saved membership order changed: %v", replay.QueueAdvance.FrozenMembers)
	}
	if got := runScopeWorkingIDs(t, repositoryRoot); !reflect.DeepEqual(got, []string{"REQ-638"}) {
		t.Fatalf("working claims after the replay = %v", got)
	}
}

// A replay moves a gate-deferred parent named by REQ from selected to
// excluded. The estimate totals were counted before that move, so the result
// reported estimated work beside an empty selected list.
func TestDeferredParentsDoNotCountInSelectionEstimates(t *testing.T) {
	for _, row := range []struct {
		name, estimate        string
		wantSetupMinutes      int
		wantSetupUnknownCount int
	}{
		{name: "known estimate", estimate: "estimate:\n  p50_active_minutes: 30\n", wantSetupMinutes: 30},
		{name: "unknown estimate", wantSetupUnknownCount: 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-641", "pending", row.estimate, "")
			commitAdvanceQueueFixture(t, repositoryRoot)
			first, _ := runScopeJSON(t, repositoryRoot, "REQ-641", "--fan-out", "1")
			if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-641"}) || len(first.QueueAdvance.ContinuationArgv) == 0 {
				t.Fatalf("setup claim = %#v", first.QueueAdvance)
			}
			if summary := first.SelectionSummary; summary == nil || summary.TotalEstimatedMinutes != row.wantSetupMinutes || summary.UnknownEstimateCount != row.wantSetupUnknownCount {
				t.Fatalf("setup estimate was not read: %#v", first.SelectionSummary)
			}
			runScopeReturnToQueue(t, repositoryRoot, "REQ-641", row.estimate+"gate_deferred: true\ndepends_on: [REQ-648]\n")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-648", "pending", "repository_gate_repair: true\n", "")
			runAdvanceGit(t, repositoryRoot, "add", "do-work")
			runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral")

			replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
			if !runScopeFindingNames(replay, "DEPENDENCIES-UNMET", "REQ-641") || len(replay.Selected) != 0 {
				t.Fatalf("setup: the deferred parent was not held: findings=%v selected=%v", runScopeFindingCodes(replay), replay.Selected)
			}
			if summary := replay.SelectionSummary; summary == nil || summary.TotalEstimatedMinutes != 0 || summary.UnknownEstimateCount != 0 {
				t.Fatalf("estimate totals counted a record that is no longer selected: %#v", replay.SelectionSummary)
			}
		})
	}

	// The totals are recounted from what stays selected, not just cleared.
	t.Run("retained sibling", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-641", "pending", "estimate:\n  p50_active_minutes: 30\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-642", "pending", "estimate:\n  p50_active_minutes: 10\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)
		first, _ := runScopeJSON(t, repositoryRoot, "REQ-641", "REQ-642", "--fan-out", "1")
		if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-641"}) {
			t.Fatalf("setup claim = %#v", first.QueueAdvance)
		}
		runScopeReturnToQueue(t, repositoryRoot, "REQ-641", "estimate:\n  p50_active_minutes: 30\ngate_deferred: true\ndepends_on: [REQ-648]\n")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-648", "pending", "repository_gate_repair: true\n", "")
		runAdvanceGit(t, repositoryRoot, "add", "do-work")
		runAdvanceGit(t, repositoryRoot, "commit", "-qm", "gate deferral")

		replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		if len(replay.Selected) != 1 || replay.Selected[0].RequestID != "REQ-642" {
			t.Fatalf("setup: selected = %v", replay.Selected)
		}
		if summary := replay.SelectionSummary; summary == nil || summary.TotalEstimatedMinutes != 10 || summary.UnknownEstimateCount != 0 {
			t.Fatalf("estimate totals must count the retained record only: %#v", replay.SelectionSummary)
		}
	})
}

// The folded repair is the only cross-UR widening, and only a gate deferral
// creates it. A returned member of a UR- run that depends on a repair another
// UR owns, with no gate deferral, must not pull that repair into the run.
func TestTargetedURReplayIgnoresForeignRepairOfUndeferredMember(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-651", "pending", "user_request: UR-650\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "UR-650", "--fan-out", "1")
	if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-651"}) {
		t.Fatalf("setup claim = %#v", first.QueueAdvance)
	}
	runScopeReturnToQueue(t, repositoryRoot, "REQ-651", "user_request: UR-650\ndepends_on: [REQ-658]\n")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-658", "pending", "user_request: UR-690\nrepository_gate_repair: true\n", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "member returned behind another UR's repair without a gate deferral")

	replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-651"}) || len(replay.QueueAdvance.Claimed) != 0 || !runScopeFindingNames(replay, "DEPENDENCIES-UNMET", "REQ-651") {
		t.Fatalf("a repair another UR owns joined without a gate deferral: findings=%v %#v", runScopeFindingCodes(replay), replay.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-658-fixture.md")); err != nil {
		t.Fatalf("the other UR's repair left the queue: %v", err)
	}
}

// A repository-gate repair takes a free slot before an ordinary member in every
// run shape. Selection ranks only inside one UR expansion, so with several
// tokens the repair of a later token waited behind an earlier token's member,
// which then met the gate the repair exists to fix.
func TestTargetedRunClaimsGateRepairBeforeEarlierTokenMember(t *testing.T) {
	for _, row := range []struct {
		name   string
		tokens []string
	}{
		{name: "two UR tokens", tokens: []string{"UR-300", "UR-400"}},
		{name: "REQ token before a UR token", tokens: []string{"REQ-301", "UR-400"}},
	} {
		t.Run(row.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-301", "pending", "user_request: UR-300\n", "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-401", "pending", "user_request: UR-400\ngate_deferred: true\ndepends_on: [REQ-402]\n", "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-402", "pending", "user_request: UR-400\nrepository_gate_repair: true\n", "")
			commitAdvanceQueueFixture(t, repositoryRoot)

			first, _ := runScopeJSON(t, repositoryRoot, append(row.tokens, "--fan-out", "1")...)
			if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-402"}) {
				t.Fatalf("the one slot went to an ordinary member ahead of the repair: findings=%v %#v", runScopeFindingCodes(first), first.QueueAdvance)
			}
			if got := runScopeWorkingIDs(t, repositoryRoot); !reflect.DeepEqual(got, []string{"REQ-402"}) {
				t.Fatalf("working claims = %v", got)
			}
		})
	}
}

// A fresh UR- run folds in another UR's repair by the same rule a replay
// uses: the run's gate-deferred member depends on it. Only the replay did
// this, so a serial run whose only open member was a deferred parent said
// done on its first pass while the repair was ready. Only a gate deferral
// brings a repair in, on either admission path.
func TestFreshURRunFoldsGateRepairOfDeferredMember(t *testing.T) {
	t.Run("ready foreign repair of a deferred member", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-311", "pending", "user_request: UR-310\ngate_deferred: true\ndepends_on: [REQ-511]\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-511", "pending", "user_request: UR-510\nrepository_gate_repair: true\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-512", "pending", "user_request: UR-510\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)

		first, _ := runScopeJSON(t, repositoryRoot, "UR-310")
		if !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-511", "REQ-311"}) || !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-511"}) {
			t.Fatalf("the folded repair must join on the first pass and be claimed: stop=%q findings=%v %#v", first.QueueAdvance.StopReason, runScopeFindingCodes(first), first.QueueAdvance)
		}
		runScopeFinish(t, repositoryRoot, "integrate the repair", "REQ-511")
		parent, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		if !reflect.DeepEqual(queueMemberIDs(parent.QueueAdvance.Claimed), []string{"REQ-311"}) {
			t.Fatalf("the repaired parent was not claimed: %#v", parent.QueueAdvance)
		}
		if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-512-fixture.md")); err != nil {
			t.Fatalf("ready work in the repair's UR was taken: %v", err)
		}
	})

	// D-10 of REQ-770 on a fresh run: no gate deferral, no fold.
	t.Run("undeferred member on a fresh run", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-311", "pending", "user_request: UR-310\ndepends_on: [REQ-511]\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-511", "pending", "user_request: UR-510\nrepository_gate_repair: true\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)

		first, _ := runScopeJSON(t, repositoryRoot, "UR-310")
		if !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-311"}) || len(first.QueueAdvance.Claimed) != 0 || !runScopeFindingNames(first, "DEPENDENCIES-UNMET", "REQ-311") {
			t.Fatalf("a repair joined without a gate deferral: findings=%v %#v", runScopeFindingCodes(first), first.QueueAdvance)
		}
	})

	// The replay's admission path follows the same rule: a returned member that
	// depends on a repair, with no gate deferral, does not pull it into the run.
	t.Run("undeferred member on an untargeted replay", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-321", "pending", "", "")
		commitAdvanceQueueFixture(t, repositoryRoot)
		first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "1")
		if !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-321"}) {
			t.Fatalf("setup claim = %#v", first.QueueAdvance)
		}
		runScopeReturnToQueue(t, repositoryRoot, "REQ-321", "depends_on: [REQ-328]\n")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-328", "pending", "repository_gate_repair: true\n", "")
		runAdvanceGit(t, repositoryRoot, "add", "do-work")
		runAdvanceGit(t, repositoryRoot, "commit", "-qm", "member returned behind a repair without a gate deferral")

		replay, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		if !reflect.DeepEqual(replay.QueueAdvance.FrozenMembers, []string{"REQ-321"}) || len(replay.QueueAdvance.Claimed) != 0 || !reflect.DeepEqual(replay.QueueAdvance.OutsideScope, []string{"REQ-328"}) {
			t.Fatalf("a repair joined the run without a gate deferral: findings=%v %#v", runScopeFindingCodes(replay), replay.QueueAdvance)
		}
	})
}

// A --simple or --wave run keeps a member list like any run that is not the
// plain serial loop, and its members are what its own filter selected. It froze
// the requests its filter excluded too, so a --simple replay reported them as
// blockers on every pass and never emptied its continuation, and a --wave 0
// run claimed a wave-1 request once its prerequisite finished.
func TestSimpleAndWaveRunsFreezeOnlySelectedRequests(t *testing.T) {
	t.Run("simple", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-201", "pending", "effort_estimate: effort-mechanical\n", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-202", "pending", "", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-203", "pending", "effort_estimate: effort-mechanical\nassigned_to: another session\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)

		first, _ := runScopeJSON(t, repositoryRoot, "--simple")
		if !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-201"}) || !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-201"}) || len(first.QueueAdvance.ContinuationArgv) == 0 {
			t.Fatalf("only the selected request is a member: %#v", first.QueueAdvance)
		}
		building, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		if building.Outcome != "success" || building.QueueAdvance.StopReason != "wait" || len(building.QueueAdvance.Claimed) != 0 {
			t.Fatalf("replay while the member is built: outcome=%s stop=%q findings=%v", building.Outcome, building.QueueAdvance.StopReason, runScopeFindingCodes(building))
		}
		runScopeFinish(t, repositoryRoot, "integrate", "REQ-201")
		finished, _ := runScopeContinuation(t, repositoryRoot, building.QueueAdvance.ContinuationArgv)
		if finished.Outcome != "success" || finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 {
			t.Fatalf("the run must reach done: outcome=%s stop=%q findings=%v %#v", finished.Outcome, finished.QueueAdvance.StopReason, runScopeFindingCodes(finished), finished.QueueAdvance)
		}
	})

	t.Run("wave", func(t *testing.T) {
		repositoryRoot := newAdvanceQueueRepository(t)
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-211", "pending", "", "")
		writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-212", "pending", "depends_on: [REQ-211]\n", "")
		commitAdvanceQueueFixture(t, repositoryRoot)

		first, _ := runScopeJSON(t, repositoryRoot, "--wave", "0")
		if !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-211"}) || !reflect.DeepEqual(queueMemberIDs(first.QueueAdvance.Claimed), []string{"REQ-211"}) {
			t.Fatalf("a wave-1 request joined a --wave 0 run: %#v", first.QueueAdvance)
		}
		// A fresh selection that fixes members, with no token naming them, is
		// refused over unfinished claims, as it is for --fan-out.
		fresh, _ := runScopeJSON(t, repositoryRoot, "--wave", "0")
		if len(fresh.QueueAdvance.Claimed) != 0 || fresh.QueueAdvance.StopReason != "wait" || !runScopeHasFinding(fresh, "QUEUE-UNFINISHED-CLAIMS-FIRST") {
			t.Fatalf("fresh --wave selection over an unfinished claim: stop=%q findings=%v %#v", fresh.QueueAdvance.StopReason, runScopeFindingCodes(fresh), fresh.QueueAdvance)
		}
		runScopeFinish(t, repositoryRoot, "integrate the root", "REQ-211")
		finished, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
		if len(finished.QueueAdvance.Claimed) != 0 || finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 || !reflect.DeepEqual(finished.QueueAdvance.OutsideScope, []string{"REQ-212"}) {
			t.Fatalf("the --wave 0 run must end with the next wave outside it: findings=%v %#v", runScopeFindingCodes(finished), finished.QueueAdvance)
		}
		if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-212-fixture.md")); err != nil {
			t.Fatalf("the wave-1 request left the queue: %v", err)
		}
	})
}

// A gate deferral makes the parent's dependencies binding even when a REQ-
// token names it. A fresh advance REQ-NNN claimed the parent against the gate
// its open repair exists to fix; only a replay held it back.
func TestFreshExplicitDeferredParentWaitsForItsRepair(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-341", "pending", "gate_deferred: true\ndepends_on: [REQ-348]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-348", "pending", "repository_gate_repair: true\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	result, _ := runScopeJSON(t, repositoryRoot, "REQ-341")
	if len(result.QueueAdvance.Claimed) != 0 || !reflect.DeepEqual(result.QueueAdvance.FrozenMembers, []string{"REQ-341"}) {
		t.Fatalf("the deferred parent was claimed ahead of its repair: %#v", result.QueueAdvance)
	}
	waitsOnRepair := false
	for _, finding := range result.Findings {
		if finding.Code == "DEPENDENCIES-UNMET" && reflect.DeepEqual(finding.AffectedIDs, []string{"REQ-341"}) && strings.Contains(strings.Join(finding.Evidence, " "), "REQ-348") {
			waitsOnRepair = true
		}
	}
	if !waitsOnRepair {
		t.Fatalf("the parent is not reported as waiting on its repair: findings=%#v", result.Findings)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-341-fixture.md")); err != nil {
		t.Fatalf("the parent left the queue: %v", err)
	}
}
