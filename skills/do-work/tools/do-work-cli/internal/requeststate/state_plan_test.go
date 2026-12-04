package requeststate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/dependencygraph"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestSixLifecycleTransitionsProduceRunnablePlans(t *testing.T) {
	now := time.Date(2026, 8, 31, 20, 30, 0, 0, time.UTC)
	tests := []struct {
		name, path, status, extra string
		options                   StateOptions
	}{
		{"claim", "do-work/queue/REQ-101.md", "pending", "", StateOptions{Transition: TransitionClaim, RequestID: "REQ-101", Provenance: ProvenanceDefault, Now: now}},
		{"recover", "do-work/working/REQ-106.md", "claimed", "claimed_at: 2026-08-31T20:00:00Z\n", StateOptions{Transition: TransitionRecover, RequestID: "REQ-106", CheckpointAbsent: true, AssumeSoleWriter: true, DryRun: true, Now: now}},
		{"unblock", "do-work/queue/REQ-102.md", "blocked", "blocked_by: service ready\nblocked_check: test -e ready\n", StateOptions{Transition: TransitionUnblock, RequestID: "REQ-102", OriginalStatus: "blocked", ProbeStatus: resultmodel.ProbeSucceeded, UnblockRequired: true, UnblockSource: UnblockProbe, Now: now}},
		{"complete", "do-work/working/REQ-103.md", "claimed", "claimed_at: 2026-08-31T20:00:00Z\n", StateOptions{Transition: TransitionComplete, RequestID: "REQ-103", TerminalStatus: "completed", ImplementationHash: "abcdef0", WriterLabel: "host:/repo", Now: now}},
		{"fail", "do-work/working/REQ-104.md", "claimed", "claimed_at: 2026-08-31T20:00:00Z\n", StateOptions{Transition: TransitionFail, RequestID: "REQ-104", FailureError: "tests failed", FailureType: "code", WriterLabel: "host:/repo", Now: now}},
		{"cancel", "do-work/queue/REQ-105.md", "pending", "", StateOptions{Transition: TransitionCancel, RequestID: "REQ-105", CancellationConfirmed: true, DependentDisposition: "leave", CancellationReason: "superseded", Now: now}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			writeStateRequest(t, repositoryRoot, test.path, test.options.RequestID, test.status, test.extra)
			snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
			if err != nil {
				t.Fatal(err)
			}
			plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), test.options)
			if !plan.Runnable() {
				t.Fatalf("plan refusal = %#v", plan.Refusal)
			}
			if len(plan.TargetPaths) == 0 || len(plan.Changes) == 0 {
				t.Fatalf("incomplete plan: %#v", plan)
			}
		})
	}
}

func TestRecoveryPlanAcceptsAllCheckpointEntriesAuthority(t *testing.T) {
	repositoryRoot := t.TempDir()
	writeStateRequest(t, repositoryRoot, "do-work/working/REQ-107.md", "REQ-107", "claimed", "claimed_at: 2026-08-31T20:00:00Z\n")
	writeStateCheckpoint(t, repositoryRoot, "- REQ-107: first — writer: one:/repo\n- REQ-107: second\n")
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{
		Transition: TransitionRecover, RequestID: "REQ-107", AssumeSoleWriter: true,
		CheckpointAllEntries: true, DryRun: true, Now: time.Date(2026, 8, 31, 21, 0, 0, 0, time.UTC),
	})
	if !plan.Runnable() || strings.Contains(string(plan.CheckpointBytes), "REQ-107") {
		t.Fatalf("all-entry recovery plan = %#v checkpoint=%s", plan.Refusal, plan.CheckpointBytes)
	}
}

func TestClaimPreservesExplicitDependencyBypassButGatesURExpansion(t *testing.T) {
	repositoryRoot := t.TempDir()
	writeStateRequest(t, repositoryRoot, "do-work/queue/REQ-201.md", "REQ-201", "pending", "depends_on: [REQ-999]\nassigned_to: other\n")
	snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
	graph := dependencygraph.BuildGraph(snapshot)
	explicit := BuildPlan(snapshot, graph, StateOptions{Transition: TransitionClaim, RequestID: "REQ-201", Provenance: ProvenanceExplicit})
	if !explicit.Runnable() {
		t.Fatalf("explicit claim lost override: %#v", explicit.Refusal)
	}
	expanded := BuildPlan(snapshot, graph, StateOptions{Transition: TransitionClaim, RequestID: "REQ-201", Provenance: ProvenanceURExpanded})
	if expanded.Refusal == nil || expanded.Refusal.Code != "CLAIM-DEPENDENCY-FAILED" {
		t.Fatalf("UR-expanded dependency gate = %#v", expanded.Refusal)
	}
}

func TestClaimExplicitGateDeferredParentWaitsForRepair(t *testing.T) {
	const (
		parentID       = "REQ-201"
		queuedParent   = "do-work/queue/REQ-201.md"
		workingParent  = "do-work/working/REQ-201.md"
		checkpointPath = "do-work/CHECKPOINT.md"
	)
	for _, test := range []struct {
		name                                           string
		explicit, deferred, repairCompleted, wantClaim bool
	}{
		{name: "explicit deferred parent", explicit: true, deferred: true},
		{name: "default deferred parent", deferred: true},
		{name: "explicit ordinary parent", explicit: true, wantClaim: true},
		{name: "explicit deferred parent after repair", explicit: true, deferred: true, repairCompleted: true, wantClaim: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			root := newStateRepository(t)
			if test.repairCompleted {
				writeStateRequest(t, root, "do-work/archive/REQ-202.md", "REQ-202", "completed", "")
			} else {
				writeStateRequest(t, root, "do-work/queue/REQ-202.md", "REQ-202", "pending", "")
			}
			parentFields := "depends_on: [REQ-202]\n"
			if test.deferred {
				parentFields += "gate_deferred: true\n"
			}
			writeStateRequest(t, root, queuedParent, parentID, "pending", parentFields)
			writeStateCheckpoint(t, root, "- REQ-999: existing claim — writer: other:/repo\n")
			parentBefore := readStateFile(t, root, queuedParent)
			checkpointBefore := readStateFile(t, root, checkpointPath)

			arguments := []string{parentID, "--writer", "host:/repo", "--at", "2026-08-31T21:00:00Z"}
			if test.explicit {
				arguments = append(arguments, "--provenance", "explicit-req")
			}
			result := Handlers()["claim"](commandruntime.ExecutionContext{RepositoryRoot: root}, arguments)

			if test.wantClaim {
				assertStateSuccess(t, result)
				if _, err := os.Lstat(filepath.Join(root, queuedParent)); !os.IsNotExist(err) {
					t.Errorf("queued parent still exists after claim: %v", err)
				}
				if contents := readStateFile(t, root, workingParent); !strings.Contains(contents, "status: claimed") {
					t.Errorf("working parent was not claimed:\n%s", contents)
				}
				if checkpoint := readStateFile(t, root, checkpointPath); !strings.Contains(checkpoint, parentID) {
					t.Errorf("checkpoint did not record the claim:\n%s", checkpoint)
				}
				return
			}

			if result.Outcome != resultmodel.OutcomeRefused || !hasStateFinding(result, "CLAIM-DEPENDENCY-FAILED") {
				t.Errorf("claim outcome = %s, findings = %+v; want CLAIM-DEPENDENCY-FAILED", result.Outcome, result.Findings)
			}
			if queued, err := os.ReadFile(filepath.Join(root, queuedParent)); err != nil || string(queued) != parentBefore {
				t.Errorf("queued parent bytes changed: %q, read error: %v", queued, err)
			}
			if _, err := os.Lstat(filepath.Join(root, workingParent)); !os.IsNotExist(err) {
				t.Errorf("working parent must be absent after refusal: %v", err)
			}
			if checkpoint := readStateFile(t, root, checkpointPath); checkpoint != checkpointBefore {
				t.Errorf("checkpoint changed after refusal:\n%s", checkpoint)
			}
		})
	}
}

func TestQueueHoldBindsExactResolvedTargetAcrossDuplicateID(t *testing.T) {
	repositoryRoot := t.TempDir()
	writeStateRequest(t, repositoryRoot, "do-work/queue/REQ-211.md", "REQ-211", "pending", "")
	writeStateRequest(t, repositoryRoot, "do-work/archive/UR-210/REQ-211.md", "REQ-211", "completed", "commit: abc1234\n")
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	var queueTarget *repositorymodel.RequestFile
	for _, candidate := range snapshot.RequestsByID["REQ-211"] {
		if candidate.TreeSection == "queue" {
			queueTarget = candidate
		}
	}
	plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{
		Transition: TransitionHoldArchiveCollision, RequestID: "REQ-211", RequestPath: "do-work/queue/REQ-211.md",
		ResolvedTarget: queueTarget, OriginalStatus: "pending", Now: time.Date(2026, 9, 4, 12, 0, 0, 0, time.UTC),
	})
	if !plan.Runnable() || plan.SourcePath != "do-work/queue/REQ-211.md" || plan.DestinationPath != plan.SourcePath {
		t.Fatalf("exact collision hold plan = %#v", plan)
	}
}

func TestFailAcceptsOnlyCanonicalErrorTypes(t *testing.T) {
	for _, errorType := range []string{"intent", "spec", "code", "environment"} {
		t.Run("accepts "+errorType, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			writeStateRequest(t, repositoryRoot, "do-work/working/REQ-220.md", "REQ-220", "claimed", "")
			snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
			plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{Transition: TransitionFail, RequestID: "REQ-220", FailureError: "failed", FailureType: errorType})
			if !plan.Runnable() {
				t.Fatalf("canonical error_type refused: %#v", plan.Refusal)
			}
		})
	}
	for _, errorType := range []string{"", "CODE", "security", "code "} {
		t.Run("refuses "+errorType, func(t *testing.T) {
			repositoryRoot := t.TempDir()
			writeStateRequest(t, repositoryRoot, "do-work/working/REQ-221.md", "REQ-221", "claimed", "")
			snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
			plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{Transition: TransitionFail, RequestID: "REQ-221", FailureError: "failed", FailureType: errorType})
			if plan.Refusal == nil || plan.Refusal.Code != "FAIL-CLASSIFICATION-INVALID" {
				t.Fatalf("noncanonical error_type plan = %#v", plan)
			}
		})
	}
}

func TestCancelReasonPreflightRejectsUnsafeControlBytes(t *testing.T) {
	repositoryRoot := t.TempDir()
	writeStateRequest(t, repositoryRoot, "do-work/queue/REQ-222.md", "REQ-222", "pending", "")
	snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
	plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{Transition: TransitionCancel, RequestID: "REQ-222", CancellationConfirmed: true, DependentDisposition: "leave", CancellationReason: "unsafe\x01text"})
	if plan.Refusal == nil || plan.Refusal.Code != "CANCEL-REASON-UNSAFE" {
		t.Fatalf("unsafe reason plan = %#v", plan)
	}
}

func TestCancelMultilineReasonRequiresSafeSummary(t *testing.T) {
	for _, summary := range []string{"", "unsafe\nsummary", "unsafe\x7fsummary"} {
		repositoryRoot := t.TempDir()
		writeStateRequest(t, repositoryRoot, "do-work/queue/REQ-223.md", "REQ-223", "pending", "")
		snapshot, _ := repositorymodel.DiscoverRepository(repositoryRoot)
		plan := BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), StateOptions{Transition: TransitionCancel, RequestID: "REQ-223", CancellationConfirmed: true, DependentDisposition: "leave", CancellationReason: "line one\nline two", CancellationSummary: summary})
		if plan.Refusal == nil || (plan.Refusal.Code != "CANCEL-REASON-SUMMARY-MISSING" && plan.Refusal.Code != "CANCEL-REASON-UNSAFE") {
			t.Fatalf("unsafe/missing summary %q plan = %#v", summary, plan)
		}
	}
}

func TestBatchedExistingUntrackedAndDirtyTrackedPaths(t *testing.T) {
	repositoryRoot := t.TempDir()
	for _, args := range [][]string{
		{"init", "-q"},
		{"config", "user.name", "Test"},
		{"config", "user.email", "test@test"},
	} {
		cmd := exec.Command("git", append([]string{"-C", repositoryRoot}, args...)...)
		if err := cmd.Run(); err != nil {
			t.Fatal(err)
		}
	}

	cleanFile := "clean.txt"
	modFile := "mod.txt"
	stagedFile := "staged.txt"
	delFile := "del.txt"
	untrackedFile := "untracked.txt"
	untrackedSpaceFile := "untracked with spaces.txt"
	missingFile := "missing.txt"

	writeFile := func(relPath, content string) {
		full := filepath.Join(repositoryRoot, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeFile(cleanFile, "clean\n")
	writeFile(modFile, "mod\n")
	writeFile(stagedFile, "staged\n")
	writeFile(delFile, "del\n")

	gitCmd := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-C", repositoryRoot}, args...)...)
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v: %s", args, err, output)
		}
	}

	gitCmd("add", cleanFile, modFile, stagedFile, delFile)
	gitCmd("commit", "-qm", "initial")

	// Now modify files
	writeFile(modFile, "mod dirty\n")
	writeFile(stagedFile, "staged dirty\n")
	gitCmd("add", stagedFile)
	if err := os.Remove(filepath.Join(repositoryRoot, delFile)); err != nil {
		t.Fatal(err)
	}
	writeFile(untrackedFile, "untracked\n")
	writeFile(untrackedSpaceFile, "untracked spaces\n")

	// Test empty paths
	if got := existingUntrackedPaths(repositoryRoot, nil); len(got) != 0 {
		t.Fatalf("expected nil/empty for nil paths, got %v", got)
	}
	if got := existingDirtyTrackedPaths(repositoryRoot, nil); len(got) != 0 {
		t.Fatalf("expected nil/empty for nil paths, got %v", got)
	}

	allPaths := []string{
		cleanFile,
		modFile,
		delFile,
		stagedFile,
		untrackedFile,
		untrackedSpaceFile,
		missingFile,
	}

	// 1. Untracked paths: must return only untracked files that exist on disk
	untracked := existingUntrackedPaths(repositoryRoot, allPaths)
	expectedUntracked := []string{untrackedFile, untrackedSpaceFile}
	if len(untracked) != len(expectedUntracked) {
		t.Fatalf("existingUntrackedPaths = %v, want %v", untracked, expectedUntracked)
	}
	for i, p := range expectedUntracked {
		if untracked[i] != p {
			t.Errorf("untracked[%d] = %q, want %q", i, untracked[i], p)
		}
	}

	// 2. Dirty tracked paths: must return mod, del, staged (in the order requested)
	dirty := existingDirtyTrackedPaths(repositoryRoot, allPaths)
	expectedDirty := []string{modFile, delFile, stagedFile}
	if len(dirty) != len(expectedDirty) {
		t.Fatalf("existingDirtyTrackedPaths = %v, want %v", dirty, expectedDirty)
	}
	for i, p := range expectedDirty {
		if dirty[i] != p {
			t.Errorf("dirty[%d] = %q, want %q", i, dirty[i], p)
		}
	}
}
