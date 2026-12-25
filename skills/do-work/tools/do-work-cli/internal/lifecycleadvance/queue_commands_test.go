package lifecycleadvance

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
)

func TestQueueCommandsRejectRetiredOptions(t *testing.T) {
	for _, test := range []struct {
		name      string
		arguments []string
		code      string
		option    string
	}{
		{"next", []string{"next", "--fan-out", "2"}, "NEXT-USAGE", "--fan-out"},
		{"advance", []string{"advance", "--fan-out", "2"}, "ADVANCE-USAGE", "--fan-out"},
		{"advance saved member", []string{"advance", "--run-member", "REQ-001", "--active-ceiling", "2"}, "ADVANCE-USAGE", "--active-ceiling"},
	} {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			const requestPath = "do-work/queue/REQ-001-fixture.md"
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-001", "pending", "", "")
			commitAdvanceQueueFixture(t, repositoryRoot)
			beforeHead := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD"))
			beforeIndex := readAdvanceQueueFile(t, repositoryRoot, ".git/index")
			beforeRequest := readAdvanceQueueFile(t, repositoryRoot, requestPath)

			arguments := append([]string{"--repo-root", repositoryRoot, "--format", "json"}, test.arguments...)
			output, err := exec.Command(advanceCLIBinary(t), arguments...).CombinedOutput()
			var result struct {
				Outcome  string                  `json:"outcome"`
				Findings []advanceCommandFinding `json:"findings"`
			}
			if decodeError := json.Unmarshal(output, &result); decodeError != nil {
				t.Fatalf("decode CLI result: %v\n%s", decodeError, output)
			}
			exitError, exited := err.(*exec.ExitError)
			wantEvidence := []string{fmt.Sprintf("unrecognized argument %q; expected REQ-NNN or UR-NNN", test.option), commandruntime.CommandUsage[test.arguments[0]]}
			if !exited || exitError.ExitCode() != 2 || result.Outcome != "failure" || len(result.Findings) != 1 ||
				result.Findings[0].Code != test.code || !reflect.DeepEqual(result.Findings[0].Evidence, wantEvidence) {
				t.Fatalf("expected exit 2 with %s and %q, got %v\n%s", test.code, wantEvidence, err, output)
			}
			if afterIndex := readAdvanceQueueFile(t, repositoryRoot, ".git/index"); afterIndex != beforeIndex {
				t.Error("usage refusal changed the Git index")
			}
			if afterHead := string(runAdvanceGit(t, repositoryRoot, "rev-parse", "HEAD")); afterHead != beforeHead {
				t.Error("usage refusal changed HEAD")
			}
			if afterRequest := readAdvanceQueueFile(t, repositoryRoot, requestPath); afterRequest != beforeRequest {
				t.Error("usage refusal changed the queued request")
			}
			if dirty := string(runAdvanceGit(t, repositoryRoot, "--no-optional-locks", "status", "--porcelain=v1", "--untracked-files=all")); dirty != "" {
				t.Errorf("usage refusal left repository changes: %q", dirty)
			}
		})
	}
}

func TestAdvanceQueueModeClaimsDefaultAndExplicitTargets(t *testing.T) {
	for _, test := range []struct {
		name      string
		arguments []string
		wantID    string
	}{
		{name: "default", wantID: "REQ-801"},
		{name: "explicit", arguments: []string{"REQ-802"}, wantID: "REQ-802"},
		{name: "skip negligible", arguments: []string{"--skip-impact-negligible"}, wantID: "REQ-802"},
		{name: "explicit overrides skip", arguments: []string{"REQ-801", "--skip-impact-negligible"}, wantID: "REQ-801"},
	} {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := newAdvanceQueueRepository(t)
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-801", "pending", "priority: now\nimpact: impact-negligible\n", "")
			writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-802", "pending", "priority: later\n", "")
			commitAdvanceQueueFixture(t, repositoryRoot)

			result, status := runAdvanceQueueJSON(t, repositoryRoot, test.arguments...)
			if status != 0 || result.Outcome != "success" || result.QueueAdvance == nil {
				t.Fatalf("status=%d result=%#v", status, result)
			}
			if len(result.QueueAdvance.Claimed) != 1 || result.QueueAdvance.Claimed[0].RequestID != test.wantID {
				t.Fatalf("claimed=%#v, want %s", result.QueueAdvance.Claimed, test.wantID)
			}
			if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "working", test.wantID+"-fixture.md")); err != nil {
				t.Fatalf("working request missing: %v", err)
			}
			if dirty := string(runAdvanceGit(t, repositoryRoot, "status", "--porcelain=v1")); dirty != "" {
				t.Fatalf("claim left dirty tree: %q", dirty)
			}
			assertAdvanceCommitPaths(t, repositoryRoot, []string{
				"do-work/CHECKPOINT.md",
				"do-work/queue/" + test.wantID + "-fixture.md",
				"do-work/working/" + test.wantID + "-fixture.md",
			})
			if len(result.QueueAdvance.TargetTokens) == 0 && (len(result.QueueAdvance.FrozenMembers) != 1 || len(result.QueueAdvance.ContinuationArgv) != 0) {
				t.Fatalf("plain selection = %#v, want one member and no continuation", result.QueueAdvance)
			}
		})
	}
}

type advanceQueueCommandResult struct {
	Outcome      string                `json:"outcome"`
	QueueAdvance *advanceQueueEvidence `json:"queue_advance"`
}

type advanceQueueEvidence struct {
	TargetTokens     []string             `json:"target_tokens"`
	FrozenMembers    []string             `json:"frozen_members"`
	Claimed          []advanceQueueMember `json:"claimed"`
	Phases           []advanceQueuePhase  `json:"phases"`
	Partial          bool                 `json:"partial"`
	StopReason       string               `json:"stop_reason"`
	ContinuationArgv []string             `json:"continuation_argv"`
}

type advanceQueueMember struct {
	RequestID   string `json:"request_id"`
	RequestPath string `json:"request_path"`
	Provenance  string `json:"provenance"`
}

type advanceQueuePhase struct {
	RequestID string                  `json:"request_id"`
	Phase     string                  `json:"phase"`
	Outcome   string                  `json:"outcome"`
	Findings  []advanceCommandFinding `json:"findings"`
}

func TestAdvanceQueueTargetLedgerProjectsBeforeClaiming(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-821", "pending", "user_request: UR-820\npriority: now\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-829", "pending", "user_request: UR-820\npriority: later\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, status := runAdvanceQueueJSON(t, repositoryRoot, "UR-820")
	if status != 0 || first.QueueAdvance == nil || len(first.QueueAdvance.Claimed) != 1 || first.QueueAdvance.Claimed[0].RequestID != "REQ-821" {
		t.Fatalf("first queue advance = status %d %#v", status, first)
	}
	if !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-821", "REQ-829"}) {
		t.Fatalf("frozen ledger = %#v", first.QueueAdvance)
	}
	wantContinuation := []string{"do-work-cli", "--format", "json", "advance", "UR-820", "--run-member", "REQ-821", "--run-member", "REQ-829"}
	if !reflect.DeepEqual(first.QueueAdvance.ContinuationArgv, wantContinuation) {
		t.Fatalf("continuation argv = %v, want %v", first.QueueAdvance.ContinuationArgv, wantContinuation)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-821")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-801", "pending", "user_request: UR-820\npriority: now\n", "")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate first and add later UR member")

	second, secondStatus := runAdvanceContinuationJSON(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if secondStatus != 0 || second.QueueAdvance == nil || len(second.QueueAdvance.Claimed) != 1 || second.QueueAdvance.Claimed[0].RequestID != "REQ-829" {
		t.Fatalf("continuation did not project frozen members before claiming: status=%d %#v", secondStatus, second)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-801-fixture.md")); err != nil {
		t.Fatalf("later out-of-ledger UR member was consumed: %v", err)
	}
}

func TestAdvanceQueueClaimsURChainAndForkAcrossStatelessContinuation(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-831", "pending", "user_request: UR-830\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-832", "pending", "user_request: UR-830\ndepends_on: [REQ-831]\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-833", "pending", "user_request: UR-830\ndepends_on: [REQ-831]\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, status := runAdvanceQueueJSON(t, repositoryRoot, "UR-830")
	if status != 0 || first.QueueAdvance == nil || !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-831", "REQ-832", "REQ-833"}) || first.QueueAdvance.Claimed[0].Provenance != "ur-expanded" {
		t.Fatalf("UR chain was not frozen: status=%d %#v", status, first)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-831")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate prerequisite")
	second, secondStatus := runAdvanceContinuationJSON(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if secondStatus != 0 || len(second.QueueAdvance.Claimed) != 1 || second.QueueAdvance.Claimed[0].RequestID != "REQ-832" || second.QueueAdvance.Claimed[0].Provenance != "ur-expanded" || len(second.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("UR continuation = status %d %#v", secondStatus, second)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-832")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate first fork")
	third, thirdStatus := runAdvanceContinuationJSON(t, repositoryRoot, second.QueueAdvance.ContinuationArgv)
	if thirdStatus != 0 || len(third.QueueAdvance.Claimed) != 1 || third.QueueAdvance.Claimed[0].RequestID != "REQ-833" || len(third.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("UR fork continuation = status %d %#v", thirdStatus, third)
	}
	// A targeted run keeps its continuation on the last claim. Replayed while
	// REQ-833 is still being built, it waits and stays replayable.
	building, buildingStatus := runAdvanceContinuationJSON(t, repositoryRoot, third.QueueAdvance.ContinuationArgv)
	if buildingStatus != 0 || len(building.QueueAdvance.Claimed) != 0 || building.QueueAdvance.StopReason != "wait" || len(building.QueueAdvance.ContinuationArgv) == 0 {
		t.Fatalf("continuation during the last build = status %d %#v", buildingStatus, building.QueueAdvance)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-833")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate last fork")
	finished, finishedStatus := runAdvanceContinuationJSON(t, repositoryRoot, building.QueueAdvance.ContinuationArgv)
	if finishedStatus != 0 || len(finished.QueueAdvance.Claimed) != 0 || finished.QueueAdvance.StopReason != "done" || len(finished.QueueAdvance.ContinuationArgv) != 0 {
		t.Fatalf("continuation after the last member finished = status %d %#v", finishedStatus, finished.QueueAdvance)
	}
}

func TestAdvanceQueueRunsBlockedProbeThenUnblocksAndClaims(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-841", "blocked", "blocked_by: waiting\nblocked_check: exit 0\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	result, status := runAdvanceQueueJSON(t, repositoryRoot, "REQ-841")
	if status != 0 || result.QueueAdvance == nil || !reflect.DeepEqual(queuePhaseNames(result.QueueAdvance.Phases), []string{"unblock", "claim"}) {
		t.Fatalf("successful probe advance = status %d %#v", status, result)
	}
	if subjects := strings.Fields(string(runAdvanceGit(t, repositoryRoot, "log", "-2", "--format=%s"))); len(subjects) == 0 {
		t.Fatal("unblock and claim commits were not created")
	}

	failingRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, failingRoot, "queue", "REQ-842", "blocked", "blocked_by: waiting\nblocked_check: exit 9\n", "")
	commitAdvanceQueueFixture(t, failingRoot)
	failure, failureStatus := runAdvanceQueueJSON(t, failingRoot, "REQ-842")
	if failureStatus != 1 || failure.QueueAdvance == nil || len(failure.QueueAdvance.Claimed) != 0 || len(failure.QueueAdvance.Phases) != 1 || failure.QueueAdvance.Phases[0].Phase != "selection" {
		t.Fatalf("failed probe advance = status %d %#v", failureStatus, failure)
	}
	if contents := readAdvanceQueueFile(t, failingRoot, "do-work/queue/REQ-842-fixture.md"); !strings.Contains(contents, "status: blocked") {
		t.Fatalf("failed probe changed request:\n%s", contents)
	}
}

func TestAdvanceQueueCommitsNestedArchiveCollisionAndCycleHolds(t *testing.T) {
	collisionRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, collisionRoot, "queue", "REQ-851", "pending", "", "")
	writeAdvanceRequest(t, collisionRoot, "archive/UR-850", "REQ-851", "completed", "commit: abc1234\n", "")
	commitAdvanceQueueFixture(t, collisionRoot)
	collision, collisionStatus := runAdvanceQueueJSON(t, collisionRoot, "REQ-851")
	if collisionStatus != 0 || collision.QueueAdvance == nil || !reflect.DeepEqual(queuePhaseNames(collision.QueueAdvance.Phases), []string{"archive-collision-hold"}) {
		t.Fatalf("collision hold = status %d %#v", collisionStatus, collision)
	}
	if contents := readAdvanceQueueFile(t, collisionRoot, "do-work/queue/REQ-851-fixture.md"); !strings.Contains(contents, "status: blocked-archive-collision") {
		t.Fatalf("collision status not held:\n%s", contents)
	}

	cycleRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, cycleRoot, "queue", "REQ-861", "pending", "user_request: UR-860\ndepends_on: [REQ-862]\n", "")
	writeAdvanceRequest(t, cycleRoot, "queue", "REQ-862", "pending", "user_request: UR-860\ndepends_on: [REQ-861]\n", "")
	commitAdvanceQueueFixture(t, cycleRoot)
	cycle, cycleStatus := runAdvanceQueueJSON(t, cycleRoot)
	if cycleStatus != 0 || cycle.QueueAdvance == nil || !reflect.DeepEqual(queuePhaseNames(cycle.QueueAdvance.Phases), []string{"dependency-cycle-hold", "dependency-cycle-hold"}) {
		t.Fatalf("cycle holds = status %d %#v", cycleStatus, cycle)
	}
	for _, requestID := range []string{"REQ-861", "REQ-862"} {
		if contents := readAdvanceQueueFile(t, cycleRoot, "do-work/queue/"+requestID+"-fixture.md"); !strings.Contains(contents, "status: blocked-dependency-cycle") {
			t.Fatalf("%s cycle status not held:\n%s", requestID, contents)
		}
	}
}

func TestPlainAdvanceHoldsLowerRankedArchiveCollisionBeforeClaim(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-001", "pending", "priority: now\n", "")
	collisionPath := writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-002", "pending", "priority: later\n", "")
	archivePath := writeAdvanceRequest(t, repositoryRoot, "archive/UR-002", "REQ-002", "completed", "commit: abc1234\n", "")
	readyPath := writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-003", "pending", "priority: next\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	archived := readAdvanceQueueFile(t, repositoryRoot, archivePath)

	result, status := runAdvanceQueueJSON(t, repositoryRoot)
	queue := result.QueueAdvance
	if status != 0 || queue == nil || !reflect.DeepEqual(queueMemberIDs(queue.Claimed), []string{"REQ-001"}) ||
		!reflect.DeepEqual(queue.FrozenMembers, []string{"REQ-001", "REQ-002"}) || len(queue.ContinuationArgv) != 0 {
		t.Fatalf("plain pass = status %d queue=%#v", status, queue)
	}
	if !reflect.DeepEqual(queuePhaseNames(queue.Phases), []string{"archive-collision-hold", "claim"}) ||
		!queuePhaseReportsFinding(queue.Phases, "REQ-002", "archive-collision-hold", "QUEUE-ARCHIVE-COLLISION-HELD") {
		t.Fatalf("archive collision was not held before claiming: %#v", queue.Phases)
	}
	if contents := readAdvanceQueueFile(t, repositoryRoot, collisionPath); !strings.Contains(contents, "status: blocked-archive-collision") {
		t.Fatalf("collision still open:\n%s", contents)
	}
	if contents := readAdvanceQueueFile(t, repositoryRoot, readyPath); !strings.Contains(contents, "status: pending") {
		t.Fatalf("second eligible request was changed:\n%s", contents)
	}
	if contents := readAdvanceQueueFile(t, repositoryRoot, archivePath); contents != archived {
		t.Fatalf("archived request changed:\n%s", contents)
	}
}

func TestAdvanceQueueWaveClaimsOnceAndRejectsHostileTokens(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-881", "pending", "", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-882", "pending", "", "")
	commitAdvanceQueueFixture(t, repositoryRoot)
	result, status := runAdvanceQueueJSON(t, repositoryRoot, "--wave", "0")
	if status != 0 || result.QueueAdvance == nil || !reflect.DeepEqual(queueMemberIDs(result.QueueAdvance.Claimed), []string{"REQ-881"}) ||
		!reflect.DeepEqual(result.QueueAdvance.FrozenMembers, []string{"REQ-881", "REQ-882"}) {
		t.Fatalf("wave advance = status %d %#v", status, result)
	}

	hostileRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, hostileRoot, "queue", "REQ-891", "pending", "", "")
	commitAdvanceQueueFixture(t, hostileRoot)
	hostile, hostileStatus := runAdvanceQueueJSON(t, hostileRoot, "REQ-891;touch-owned")
	if hostileStatus != 2 || hostile.Outcome != "failure" {
		t.Fatalf("hostile token accepted: status %d %#v", hostileStatus, hostile)
	}
	if _, err := os.Stat(filepath.Join(hostileRoot, "touch-owned")); !os.IsNotExist(err) {
		t.Fatalf("hostile token reached shell: %v", err)
	}
}

func newAdvanceQueueRepository(t *testing.T) string {
	t.Helper()
	repositoryRoot := t.TempDir()
	runAdvanceGit(t, repositoryRoot, "init", "-q")
	runAdvanceGit(t, repositoryRoot, "config", "user.name", "Advance Queue Test")
	runAdvanceGit(t, repositoryRoot, "config", "user.email", "advance-queue@example.invalid")
	return repositoryRoot
}

func commitAdvanceQueueFixture(t *testing.T, repositoryRoot string) {
	t.Helper()
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "fixture")
}

func assertAdvanceCommitPaths(t *testing.T, repositoryRoot string, want []string) {
	t.Helper()
	got := strings.Fields(string(runAdvanceGit(t, repositoryRoot, "diff-tree", "--no-commit-id", "--name-only", "-r", "HEAD")))
	sort.Strings(got)
	sort.Strings(want)
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("committed paths = %#v, want %#v", got, want)
	}
}

func runAdvanceQueueJSON(t *testing.T, repositoryRoot string, arguments ...string) (advanceQueueCommandResult, int) {
	t.Helper()
	commandArguments := []string{"--repo-root", repositoryRoot, "--format", "json", "advance"}
	commandArguments = append(commandArguments, arguments...)
	command := exec.Command(advanceCLIBinary(t), commandArguments...)
	output, err := command.CombinedOutput()
	status := 0
	if err != nil {
		if exitError, ok := err.(*exec.ExitError); ok {
			status = exitError.ExitCode()
		} else {
			t.Fatalf("advance launch: %v", err)
		}
	}
	var result advanceQueueCommandResult
	if decodeError := json.Unmarshal(output, &result); decodeError != nil {
		t.Fatalf("decode advance result: %v\n%s", decodeError, output)
	}
	return result, status
}

func runAdvanceContinuationJSON(t *testing.T, repositoryRoot string, continuationArgv []string) (advanceQueueCommandResult, int) {
	t.Helper()
	if len(continuationArgv) < 4 || continuationArgv[0] != "do-work-cli" || continuationArgv[3] != "advance" {
		t.Fatalf("invalid continuation argv: %#v", continuationArgv)
	}
	return runAdvanceQueueJSON(t, repositoryRoot, continuationArgv[4:]...)
}

func completeClaimedFixture(t *testing.T, repositoryRoot, requestID string) {
	t.Helper()
	workingPath := filepath.Join(repositoryRoot, "do-work", "working", requestID+"-fixture.md")
	contents, readError := os.ReadFile(workingPath)
	if readError != nil {
		t.Fatal(readError)
	}
	updated := strings.Replace(string(contents), "status: claimed", "status: completed", 1)
	archivePath := filepath.Join(repositoryRoot, "do-work", "archive", requestID+"-fixture.md")
	if makeError := os.MkdirAll(filepath.Dir(archivePath), 0o755); makeError != nil {
		t.Fatal(makeError)
	}
	if writeError := os.WriteFile(workingPath, []byte(updated), 0o644); writeError != nil {
		t.Fatal(writeError)
	}
	if renameError := os.Rename(workingPath, archivePath); renameError != nil {
		t.Fatal(renameError)
	}
}

func queueMemberIDs(members []advanceQueueMember) []string {
	requestIDs := make([]string, len(members))
	for memberIndex, member := range members {
		requestIDs[memberIndex] = member.RequestID
	}
	return requestIDs
}

func queuePhaseNames(phases []advanceQueuePhase) []string {
	names := make([]string, len(phases))
	for phaseIndex, phase := range phases {
		names[phaseIndex] = phase.Phase
	}
	return names
}

func readAdvanceQueueFile(t *testing.T, repositoryRoot, relativePath string) string {
	t.Helper()
	contents, readError := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)))
	if readError != nil {
		t.Fatalf("read %s: %v", relativePath, readError)
	}
	return string(contents)
}

// An unavailable frozen member must not hide the members behind it. The frozen
// ledger keeps queue order, so a member awaiting answers sits between a claimed
// prerequisite and the sibling that prerequisite unblocks; stopping at the
// unavailable one strands that sibling on every replay of the same continuation.
func TestAdvanceQueueContinuationSkipsUnavailableMemberAndClaimsReadySibling(t *testing.T) {
	repositoryRoot := newAdvanceQueueRepository(t)
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-841", "pending", "user_request: UR-840\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-842", "pending-answers", "user_request: UR-840\n", "")
	writeAdvanceRequest(t, repositoryRoot, "queue", "REQ-843", "pending", "user_request: UR-840\ndepends_on: [REQ-841]\n", "")
	commitAdvanceQueueFixture(t, repositoryRoot)

	first, status := runAdvanceQueueJSON(t, repositoryRoot, "UR-840")
	if status != 0 || first.QueueAdvance == nil || !reflect.DeepEqual(first.QueueAdvance.FrozenMembers, []string{"REQ-841", "REQ-842", "REQ-843"}) {
		t.Fatalf("unavailable member was not frozen between its siblings: status=%d %#v", status, first)
	}
	completeClaimedFixture(t, repositoryRoot, "REQ-841")
	runAdvanceGit(t, repositoryRoot, "add", "do-work")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "integrate prerequisite")

	second, secondStatus := runAdvanceContinuationJSON(t, repositoryRoot, first.QueueAdvance.ContinuationArgv)
	if len(second.QueueAdvance.Claimed) != 1 || second.QueueAdvance.Claimed[0].RequestID != "REQ-843" {
		t.Fatalf("ready sibling was stranded behind the unavailable member: status=%d %#v", secondStatus, second.QueueAdvance)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-842-fixture.md")); err != nil {
		t.Fatalf("unavailable member was consumed instead of preserved: %v", err)
	}
	if !queuePhaseReportsFinding(second.QueueAdvance.Phases, "REQ-842", "selection", "STATUS-NOT-PENDING") {
		t.Fatalf("the unavailable member's exclusion was not reported: %#v", second.QueueAdvance.Phases)
	}
	if second.Outcome != "findings" || !second.QueueAdvance.Partial ||
		!reflect.DeepEqual(queuePhaseNames(second.QueueAdvance.Phases), []string{"selection", "claim"}) {
		t.Fatalf("partial progress was misreported: outcome=%q partial=%v", second.Outcome, second.QueueAdvance.Partial)
	}
}

func queuePhaseReportsFinding(phases []advanceQueuePhase, requestID, phaseName, findingCode string) bool {
	for _, phase := range phases {
		if phase.RequestID != requestID || phase.Phase != phaseName {
			continue
		}
		for _, finding := range phase.Findings {
			if finding.Code == findingCode {
				return true
			}
		}
	}
	return false
}
