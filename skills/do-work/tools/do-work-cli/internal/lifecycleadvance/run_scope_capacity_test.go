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
	Outcome      string                  `json:"outcome"`
	Findings     []advanceCommandFinding `json:"findings"`
	QueueAdvance *runScopeEvidence       `json:"queue_advance"`
}

type runScopeEvidence struct {
	FrozenMembers    []advanceQueueMember `json:"frozen_members"`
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
	if replay.QueueAdvance.StopReason != "capacity-paused" || !runScopeHasFinding(replay, "QUEUE-CAPACITY-PAUSED") || len(replay.QueueAdvance.ContinuationArgv) == 0 {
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

	// A finished scope reports scope-complete and an empty selection reports
	// nothing-selected, so a session can tell "this run is done, more is
	// queued" from "there is nothing to do".
	runScopeFinish(t, repositoryRoot, "integrate second", "REQ-912")
	finished, _ := runScopeContinuation(t, repositoryRoot, second.QueueAdvance.ContinuationArgv)
	if len(finished.QueueAdvance.Claimed) != 0 || finished.QueueAdvance.StopReason != "scope-complete" || len(finished.QueueAdvance.ContinuationArgv) != 0 || !reflect.DeepEqual(finished.QueueAdvance.OutsideScope, []string{"REQ-919"}) {
		t.Fatalf("finished scope = %#v", finished.QueueAdvance)
	}
	// An older saved continuation, replayed after a restart, agrees.
	stale, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(stale.QueueAdvance.Claimed) != 0 || stale.QueueAdvance.StopReason != "scope-complete" || len(stale.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("stale continuation = %#v", stale.QueueAdvance)
	}
	emptyRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, emptyRoot, "archive", "REQ-910", "completed", "", "")
	commitAdvanceQueueFixture(t, emptyRoot)
	empty, _ := runScopeJSON(t, emptyRoot, "--fan-out", "2")
	if empty.QueueAdvance.StopReason != "nothing-selected" {
		t.Fatalf("empty selection stop reason = %q", empty.QueueAdvance.StopReason)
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
	if freshStatus == 0 || fresh.Outcome != "findings" || len(fresh.QueueAdvance.Claimed) != 0 || !runScopeHasFinding(fresh, "QUEUE-UNFINISHED-CLAIMS-FIRST") || fresh.QueueAdvance.StopReason != "unfinished-claims" {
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
	if status != 0 || len(resumed.QueueAdvance.Claimed) != 0 || resumed.QueueAdvance.StopReason != "capacity-paused" {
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
	if len(stillFull.QueueAdvance.Claimed) != 0 || stillFull.QueueAdvance.StopReason != "capacity-paused" {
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
	if paused.QueueAdvance.StopReason != "capacity-paused" || !reflect.DeepEqual(paused.QueueAdvance.Capacity.OwnedUnfinished, []string{"REQ-941"}) {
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
	if len(paused.QueueAdvance.Claimed) != 0 || paused.QueueAdvance.StopReason != "capacity-paused" || !reflect.DeepEqual(queueMemberIDs(paused.QueueAdvance.FrozenMembers), []string{"REQ-951", "REQ-959"}) {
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
	if len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "capacity-paused" {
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
	if len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "capacity-paused" {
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

// Members that are blocked or waiting, with nothing in flight, are a typed
// stop the run can exit on: not a capacity pause and not an empty queue.
func TestRunWithOnlyBlockedMembersLeftReportsNoClaimableMember(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-995", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-996", "blocked", "blocked_by: an operator\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	first, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	runScopeFinish(t, repositoryRoot, "integrate", "REQ-995")
	last, _ := runScopeContinuation(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if last.QueueAdvance.StopReason != "no-claimable-member" || last.QueueAdvance.Capacity == nil || len(last.QueueAdvance.Capacity.OwnedUnfinished) != 0 {
		t.Fatalf("blocked remainder = %#v", last.QueueAdvance)
	}
}

// A replay while members are claimed and none is finished is a wait, not the
// end of the run: the work loop exits on scope-complete, and a coordinator
// replays the continuation while its builders are still working.
func TestMembersInFlightIsNotScopeComplete(t *testing.T) {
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
	if len(waiting.QueueAdvance.Claimed) != 0 || waiting.QueueAdvance.StopReason != "members-in-flight" || len(waiting.QueueAdvance.ContinuationArgv) == 0 {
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
	if replay.QueueAdvance.StopReason != "members-in-flight" || !runScopeHasFinding(replay, "QUEUE-MEMBERS-IN-FLIGHT") || len(replay.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("a run with unfinished members reported its end: stop=%q findings=%v continuation=%v", replay.QueueAdvance.StopReason, runScopeFindingCodes(replay), replay.QueueAdvance.ContinuationArgv)
	}
	runScopeFinish(t, repositoryRoot, "integrate second", "REQ-702")
	oneLeft, _ := runScopeContinuation(t, repositoryRoot, replay.QueueAdvance.ContinuationArgv)
	if oneLeft.QueueAdvance.StopReason != "members-in-flight" {
		t.Fatalf("one unfinished member left: stop=%q", oneLeft.QueueAdvance.StopReason)
	}
	runScopeFinish(t, repositoryRoot, "integrate third", "REQ-703")
	done, _ := runScopeContinuation(t, repositoryRoot, oneLeft.QueueAdvance.ContinuationArgv)
	if done.QueueAdvance.StopReason != "scope-complete" || len(done.QueueAdvance.ContinuationArgv) != 0 || runScopeHasFinding(done, "QUEUE-MEMBERS-IN-FLIGHT") {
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
	// The run ends with the parent named as waiting, never as a silent
	// scope-complete: it is still a member, and it is not done.
	last, lastStatus := runScopeContinuation(t, repositoryRoot, replay.QueueAdvance.ContinuationArgv)
	if lastStatus == 0 || len(last.QueueAdvance.Claimed) != 0 || last.QueueAdvance.StopReason != "no-claimable-member" || !runScopeHasFinding(last, "DEPENDENCIES-UNMET") || len(last.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("parent behind a failed repair at the end of the run: status=%d stop=%q findings=%v %#v", lastStatus, last.QueueAdvance.StopReason, runScopeFindingCodes(last), last.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-711-fixture.md")); err != nil {
		t.Fatalf("parent left the queue: %v", err)
	}
}

// A member whose queue file stops parsing mid-run is still this run's work.
// Counting it as gone ended the run as scope-complete with no finding. Both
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
			if status == 0 || len(replay.QueueAdvance.Claimed) != 0 || replay.QueueAdvance.StopReason != "no-claimable-member" || !runScopeHasFinding(replay, damaged.wantCode) {
				t.Fatalf("damaged member: status=%d stop=%q findings=%v %#v", status, replay.QueueAdvance.StopReason, runScopeFindingCodes(replay), replay.QueueAdvance)
			}
			if len(replay.QueueAdvance.ContinuationArgv) == 0 || len(replay.QueueAdvance.FrozenMembers) != 3 || replay.QueueAdvance.FrozenMembers[1].Consumed {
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
	if finished.QueueAdvance.StopReason != "scope-complete" || len(finished.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("finished scope beside an unrelated claim: stop=%q continuation=%v", finished.QueueAdvance.StopReason, finished.QueueAdvance.ContinuationArgv)
	}
	if capacity := finished.QueueAdvance.Capacity; capacity == nil || !reflect.DeepEqual(capacity.OwnedUnfinished, []string{"REQ-739"}) {
		t.Fatalf("the unrelated claim still holds its slot: %#v", finished.QueueAdvance.Capacity)
	}
}

// A member can wait on a claim this checkout holds that is not a member of the
// run. The run waits for that claim too: reporting no-claimable-member there
// would end a run that the next finished claim lets continue.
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
	if len(waiting.QueueAdvance.Claimed) != 0 || waiting.QueueAdvance.StopReason != "members-in-flight" || len(waiting.QueueAdvance.ContinuationArgv) == 0 {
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

// The wait for a build in flight holds in the two other modes that can replay
// a ledger with every member claimed: a continuous run, and a serial targeted
// run whose older continuation is replayed after a restart.
func TestReplayDuringBuildWaitsInContinuousAndSerialRuns(t *testing.T) {
	continuousRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, continuousRoot, "queue", "REQ-751", "pending", "", "")
	commitAdvanceQueueFixture(t, continuousRoot)
	started, _ := runScopeJSON(t, continuousRoot, "--fan-out", "2", "--continuous")
	building, _ := runScopeContinuation(t, continuousRoot, started.QueueAdvance.ContinuationArgv)
	if building.QueueAdvance.StopReason != "members-in-flight" || len(building.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("continuous replay during a build: %#v", building.QueueAdvance)
	}
	runScopeFinish(t, continuousRoot, "integrate", "REQ-751")
	idle, _ := runScopeContinuation(t, continuousRoot, building.QueueAdvance.ContinuationArgv)
	if idle.QueueAdvance.StopReason != "nothing-selected" || len(idle.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("continuous run with nothing left: %#v", idle.QueueAdvance)
	}

	serialRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, serialRoot, "queue", "REQ-761", "pending", "", "")
	writeAdvanceRequest(t, serialRoot, "queue", "REQ-762", "pending", "", "")
	commitAdvanceQueueFixture(t, serialRoot)
	one, _ := runScopeJSON(t, serialRoot, "REQ-761", "REQ-762")
	runScopeFinish(t, serialRoot, "integrate first", "REQ-761")
	two, _ := runScopeContinuation(t, serialRoot, one.QueueAdvance.ContinuationArgv)
	if !reflect.DeepEqual(queueMemberIDs(two.QueueAdvance.Claimed), []string{"REQ-762"}) || len(two.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("the serial loop's last claim must end its ledger: %#v", two.QueueAdvance)
	}
	stale, _ := runScopeContinuation(t, serialRoot, one.QueueAdvance.ContinuationArgv)
	if len(stale.QueueAdvance.Claimed) != 0 || stale.QueueAdvance.StopReason != "members-in-flight" || len(stale.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("stale serial replay during the last build: %#v", stale.QueueAdvance)
	}
	runScopeFinish(t, serialRoot, "integrate second", "REQ-762")
	done, _ := runScopeContinuation(t, serialRoot, stale.QueueAdvance.ContinuationArgv)
	if done.QueueAdvance.StopReason != "scope-complete" || len(done.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("stale serial replay after the last build: %#v", done.QueueAdvance)
	}
}

// A coordinator's periodic check replays the run's continuation while its
// builders work. This walks that replay through every state the check can
// meet. Two real failures are pinned: a check that widened the run (a fresh
// selection claimed work captured mid-run and a second full bound), and a
// check that reported the end of the run during its builds.
func TestPeriodicCheckReplayNeverWidensOrEndsARunMidBuild(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	for _, requestID := range []string{"REQ-771", "REQ-772", "REQ-773"} {
		writeAdvanceRequest(t, repositoryRoot, "queue", requestID, "pending", "", "")
	}
	commitAdvanceQueueFixture(t, repositoryRoot)
	started, _ := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	if !reflect.DeepEqual(queueMemberIDs(started.QueueAdvance.Claimed), []string{"REQ-771", "REQ-772"}) {
		t.Fatalf("first dispatch = %#v", started.QueueAdvance.Claimed)
	}
	continuation := started.QueueAdvance.ContinuationArgv
	tick := func(label string) runScopeResult {
		t.Helper()
		result, _ := runScopeContinuation(t, repositoryRoot, continuation)
		if len(result.QueueAdvance.ContinuationArgv) > 0 {
			continuation = result.QueueAdvance.ContinuationArgv
		}
		if result.QueueAdvance.StopReason == "scope-complete" && len(runScopeWorkingIDs(t, repositoryRoot)) > 0 {
			t.Fatalf("%s: the run was reported finished with claims still in do-work/working/: %v", label, runScopeWorkingIDs(t, repositoryRoot))
		}
		return result
	}

	// Builds running, both slots full: the check claims nothing and writes nothing.
	headBefore := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD"))
	full := tick("builds running")
	if len(full.QueueAdvance.Claimed) != 0 || full.QueueAdvance.StopReason != "capacity-paused" {
		t.Fatalf("check during the builds: %#v", full.QueueAdvance)
	}
	if headAfter := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD")); headAfter != headBefore {
		t.Fatalf("a check that claimed nothing wrote a commit")
	}

	// A request captured mid-run is reported and left alone, slot or no slot.
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-779", "pending", "", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "capture mid-run")
	captured := tick("capture mid-run")
	if len(captured.QueueAdvance.Claimed) != 0 || !reflect.DeepEqual(captured.QueueAdvance.OutsideScope, []string{"REQ-779"}) {
		t.Fatalf("check after a capture: claimed=%#v outside=%v", captured.QueueAdvance.Claimed, captured.QueueAdvance.OutsideScope)
	}

	// A freed slot is filled from the run's own members, never from the capture.
	runScopeFinish(t, repositoryRoot, "integrate first", "REQ-771")
	freed := tick("freed slot")
	if !reflect.DeepEqual(queueMemberIDs(freed.QueueAdvance.Claimed), []string{"REQ-773"}) {
		t.Fatalf("freed slot: %#v", freed.QueueAdvance.Claimed)
	}

	// Every member is claimed and a slot is free after the next integration:
	// the check waits, it neither ends the run nor takes the captured request.
	runScopeFinish(t, repositoryRoot, "integrate second", "REQ-772")
	waiting := tick("last build running")
	if len(waiting.QueueAdvance.Claimed) != 0 || waiting.QueueAdvance.StopReason != "members-in-flight" || len(waiting.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("check during the last build: %#v", waiting.QueueAdvance)
	}

	// A fresh selection at a check is the call that widened the run. It is refused.
	fresh, freshStatus := runScopeJSON(t, repositoryRoot, "--fan-out", "2")
	if freshStatus == 0 || len(fresh.QueueAdvance.Claimed) != 0 || fresh.QueueAdvance.StopReason != "unfinished-claims" {
		t.Fatalf("fresh selection at a check: status=%d %#v", freshStatus, fresh.QueueAdvance)
	}

	runScopeFinish(t, repositoryRoot, "integrate third", "REQ-773")
	done := tick("all integrated")
	if done.QueueAdvance.StopReason != "scope-complete" || len(done.QueueAdvance.ContinuationArgv) != 0 || !reflect.DeepEqual(done.QueueAdvance.OutsideScope, []string{"REQ-779"}) {
		t.Fatalf("check after the last integration: %#v", done.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-779-fixture.md")); err != nil {
		t.Fatalf("the captured request left the queue: %v", err)
	}
}
