package lifecycleadvance

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/finalization"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// REQ-515: the same `recover --assume-sole-authority` call that sets a REQ
// aside must not then release that REQ's claim. A released claim returns the
// REQ to `do-work/queue/`, the same run selects it again, a builder redoes the
// work, and the finalize tail refuses on the unfinished journal still on disk.
// The unrelated claim in the same run is still recovered, so the exclusion
// stays one REQ wide.
func TestRecoverPreservesTheClaimOfARequestFinalizationSetAside(t *testing.T) {
	repositoryRoot := seedSetAsideRecoveryFixture(t)
	executionContext := commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}

	recovered := handleRecover(executionContext, []string{"--assume-sole-authority"})
	if recovered.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("recovery did not settle: %#v", recovered)
	}
	if !carriesSetAsideRecord(recovered.Finalizations, "REQ-730") {
		t.Fatalf("the fixture must produce a set-aside record for REQ-730: %#v", recovered.Finalizations)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "working", "REQ-730.md")); err != nil {
		t.Fatalf("the set-aside REQ lost its claim: %v", err)
	}
	queued, _ := filepath.Glob(filepath.Join(repositoryRoot, "do-work", "queue", "REQ-730*"))
	if len(queued) != 0 {
		t.Fatalf("the set-aside REQ was released back into the queue: %v", queued)
	}
	setAsideClaim, unrelatedClaim := recoveryClaimFor(t, recovered, "REQ-730"), recoveryClaimFor(t, recovered, "REQ-731")
	if setAsideClaim.Recovered {
		t.Fatalf("claim recovery ran on a REQ this run excluded: %#v", setAsideClaim)
	}
	if !unrelatedClaim.Recovered {
		t.Fatalf("one REQ's exclusion stopped an unrelated claim from recovering: %#v", unrelatedClaim)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "working", "REQ-731.md")); !os.IsNotExist(err) {
		t.Fatalf("the unrelated claim was not released: %v", err)
	}
}

func carriesSetAsideRecord(records []resultmodel.FinalizationResult, requestID string) bool {
	for _, record := range records {
		if record.RequestID != requestID {
			continue
		}
		for _, reasonCode := range record.ReasonCodes {
			if reasonCode == finalization.SetAsideReasonCode {
				return true
			}
		}
	}
	return false
}

func recoveryClaimFor(t *testing.T, result resultmodel.CommandResult, requestID string) resultmodel.RecoveryClaimResult {
	t.Helper()
	if result.Recovery == nil {
		t.Fatalf("recovery result is missing: %#v", result)
	}
	for _, claim := range result.Recovery.Claims {
		if claim.RequestID == requestID {
			return claim
		}
	}
	t.Fatalf("no claim record for %s: %#v", requestID, result.Recovery.Claims)
	return resultmodel.RecoveryClaimResult{}
}

// seedSetAsideRecoveryFixture leaves REQ-730 with an unfinished finalization
// journal whose primary commit keeps refusing, and REQ-731 claimed with nothing
// wrong. A `commit-msg` hook rejects only the finalization commit message, so
// the refusal is REQ-scoped, repeatable, and leaves the index clean.
func seedSetAsideRecoveryFixture(t *testing.T) string {
	t.Helper()
	repositoryRoot := t.TempDir()
	checkpointPath := "do-work/CHECKPOINT.md"
	writeAdvanceFile(t, repositoryRoot, checkpointPath, "# Session Checkpoint\n\n## In Progress (interrupted)\n\n"+
		"- REQ-730: Set-aside fixture — claimed now — writer: host:/repo\n"+
		"- REQ-731: Unrelated fixture — claimed now — writer: host:/repo\n")
	for _, requestID := range []string{"REQ-730", "REQ-731"} {
		writeAdvanceFile(t, repositoryRoot, "do-work/working/"+requestID+".md",
			"---\nid: "+requestID+"\ntitle: Fixture "+requestID+"\nstatus: claimed\nclaimed_at: 2026-09-04T12:00:00Z\ncommit:\n---\n\n"+
				"## Implementation Summary\n- `req-730.txt` (modified)\n")
	}
	writeAdvanceFile(t, repositoryRoot, "req-730.txt", "before\n")
	runAdvanceGit(t, repositoryRoot, "init", "-q")
	runAdvanceGit(t, repositoryRoot, "config", "user.name", "Recovery Test")
	runAdvanceGit(t, repositoryRoot, "config", "user.email", "recovery@example.invalid")
	runAdvanceGit(t, repositoryRoot, "add", ".")
	runAdvanceGit(t, repositoryRoot, "commit", "-qm", "fixture")

	hookPath := filepath.Join(repositoryRoot, ".git", "hooks", "commit-msg")
	if err := os.WriteFile(hookPath, []byte("#!/bin/sh\ngrep -q 'finalize set-aside fixture' \"$1\" && exit 1\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeAdvanceFile(t, repositoryRoot, "req-730.txt", "after\n")

	requestPath := "do-work/working/REQ-730.md"
	manifest := map[string]any{
		"request_id": "REQ-730", "request_path": requestPath, "writer_label": "host:/repo",
		"transition": "complete", "terminal_status": "completed", "completed_at": "2026-09-04T13:00:00Z",
		"expected_request_sha256":    advanceFileDigest(t, repositoryRoot, requestPath),
		"expected_checkpoint_sha256": advanceFileDigest(t, repositoryRoot, checkpointPath),
		"commit_paths":               []string{requestPath, "do-work/archive/REQ-730.md", checkpointPath, "req-730.txt"},
		"commit_message":             "[REQ-730] finalize set-aside fixture", "provenance_mode": "primary_commit",
	}
	manifestPath := filepath.Join(t.TempDir(), "REQ-730-manifest.json")
	contents, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	executionContext := commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}
	finalized := finalization.Handlers()[finalization.CommandFinalize](executionContext, []string{"--manifest", manifestPath})
	if finalized.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("the fixture finalization was supposed to refuse: %#v", finalized)
	}
	journalPath := filepath.Join(repositoryRoot, ".git", "do-work-finalization", "REQ-730.json")
	if _, statError := os.Stat(journalPath); statError != nil {
		t.Fatalf("the fixture needs an unfinished journal on disk: %v", statError)
	}
	return repositoryRoot
}

func TestRecoverAfterKilledCommitAllowsNextClaim(t *testing.T) {
	for _, scenario := range []string{"primary", "metadata", "hook rejects retry"} {
		t.Run(scenario, func(t *testing.T) {
			root := killFinalizationInHook(t, scenario == "metadata")
			reject := scenario == "hook rejects retry"
			if reject {
				hook := filepath.Join(root, ".git", "hooks", "pre-commit")
				if err := os.WriteFile(hook, []byte("#!/bin/sh\ngit diff --cached --quiet -- implementation.txt\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			recovered := runCheckpointPublicCommand(t, root, "recover")
			if len(recovered.Finalizations) != 1 {
				t.Fatalf("recovery stopped: %+v", recovered.Findings)
			}
			record := recovered.Finalizations[0]
			if reject {
				if !carriesSetAsideRecord(recovered.Finalizations, "REQ-730") || !slices.Contains(record.BlockedPaths, "implementation.txt") || recoveryClaimFor(t, recovered, "REQ-730").Recovered {
					t.Fatalf("failed retry lost its finding or claim: %+v", recovered)
				}
			} else {
				if record.Phase != string(finalization.PhaseCleanupComplete) || record.PrimaryCommit == "" || record.MetadataCommit == "" {
					t.Fatalf("incomplete recovery: %+v", record)
				}
				if again := runCheckpointPublicCommand(t, root, "recover"); len(again.Finalizations) != 0 {
					t.Fatalf("replayed a completed journal: %+v", again.Finalizations)
				}
				if got := string(runAdvanceGit(t, root, "log", "--format=%H", "--grep=REQ-730")); got != record.MetadataCommit+"\n"+record.PrimaryCommit+"\n" {
					t.Fatalf("expected exactly one close and one metadata commit, got %q", got)
				}
			}
			if staged := runAdvanceGit(t, root, "diff", "--cached", "--name-only"); len(staged) != 0 {
				t.Fatalf("left staged: %s", staged)
			}
			next, status := runAdvanceQueueJSON(t, root)
			if status != 0 || next.QueueAdvance == nil || len(next.QueueAdvance.Claimed) != 1 || next.QueueAdvance.Claimed[0].RequestID != "REQ-731" {
				t.Fatalf("next claim: status %d %+v", status, next)
			}
		})
	}
}

func TestRecoverAfterKilledCommitPreservesPrivateWork(t *testing.T) {
	for _, scenario := range []string{"foreign", "restaged archive", "restaged metadata", "worktree only", "recreated source", "both copies", "empty index", "moved HEAD"} {
		t.Run(scenario, func(t *testing.T) {
			root := killFinalizationInHook(t, scenario == "restaged metadata")
			path := "implementation.txt"
			switch scenario {
			case "foreign":
				path = "private 'draft'.txt"
				writeAdvanceFile(t, root, path, "private\n")
				runAdvanceGit(t, root, "add", "--", path)
			case "restaged archive", "restaged metadata":
				path = "do-work/archive/REQ-730-finalize.md"
				original := readAdvanceQueueFile(t, root, path)
				writeAdvanceFile(t, root, path, original+"private\n")
				runAdvanceGit(t, root, "add", "--", path)
				writeAdvanceFile(t, root, path, original)
			case "recreated source":
				writeAdvanceFile(t, root, "do-work/working/REQ-730-finalize.md", "private draft\n")
				writeAdvanceFile(t, root, path, "private\n")
			case "moved HEAD":
				runAdvanceGit(t, root, "commit", "--only", "--allow-empty", "-qm", "unrelated")
			default:
				if scenario == "empty index" {
					runAdvanceGit(t, root, "restore", "--staged", "--", ".")
				}
				writeAdvanceFile(t, root, path, "private\n")
				if scenario == "both copies" {
					runAdvanceGit(t, root, "add", "--", path)
				}
			}
			snapshot := func() string {
				return string(runAdvanceGit(t, root, "rev-parse", "HEAD")) + string(runAdvanceGit(t, root, "ls-files", "-s")) +
					readAdvanceQueueFile(t, root, path) + readAdvanceQueueFile(t, root, ".git/do-work-finalization/REQ-730.json")
			}
			before := snapshot()
			recovered := handleRecover(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
			if before != snapshot() {
				t.Error("refusal changed HEAD, staged bytes, worktree or journal")
			}
			if recovered.Outcome != resultmodel.OutcomeRefused || recovered.Finalization == nil || len(recovered.Findings) != 1 ||
				!slices.Contains(recovered.Finalization.BlockedPaths, path) || !slices.Contains(recovered.Findings[0].AffectedPaths, path) ||
				commandVerb(recovered.Findings[0].NextArgv) != "uncommitted-inventory" {
				t.Fatalf("missing shared refusal or blocked paths: %+v", recovered.Findings)
			}
			if scenario == "recreated source" && !slices.Equal(recovered.Finalization.BlockedPaths, []string{"do-work/working/REQ-730-finalize.md", path}) {
				t.Fatalf("missed a private edit beside a staged deletion: %q", recovered.Finalization.BlockedPaths)
			}
			if scenario == "foreign" || scenario == "restaged archive" || scenario == "worktree only" {
				if !slices.Equal(recovered.Finalization.BlockedPaths, []string{path}) {
					t.Fatalf("named paths outside the conflicting edit: %q", recovered.Finalization.BlockedPaths)
				}
			}
			if scenario == "foreign" {
				evidence := strings.Join(recovered.Findings[0].Evidence, " ")
				if !strings.Contains(evidence, `git --literal-pathspecs restore --staged -- 'private '\''draft'\''.txt'`) {
					t.Fatalf("missing exact clearing command: %s", evidence)
				}
			}
		})
	}
}

// Kill the CLI, leaving Git alive to release its locks on hook rejection.
func killFinalizationInHook(t *testing.T, metadata bool) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("requires POSIX process signals")
	}
	root, _, manifest, _ := seedAdvanceFinalization(t, "REQ-730", "completed", "primary_commit", true, false)
	ready := writeAdvanceRequest(t, root, "queue", "REQ-731", "pending", "", "")
	runAdvanceGit(t, root, "add", "--", ready)
	runAdvanceGit(t, root, "commit", "-qm", "next ready request")
	interruptFinalization(t, root, manifest, metadata)
	staged := string(runAdvanceGit(t, root, "diff", "--cached", "--name-only", "--no-renames"))
	if !strings.Contains(staged, "do-work/archive/REQ-730-finalize.md") || strings.Contains(staged, "implementation.txt") == metadata {
		t.Fatalf("wrong interruption point: %q", staged)
	}
	return root
}

func interruptFinalization(t *testing.T, root, manifest string, metadata bool) {
	t.Helper()
	hook := filepath.Join(root, ".git", "hooks", "pre-commit")
	script := "#!/bin/sh\n"
	if metadata {
		script += "git diff --cached --quiet -- implementation.txt || exit 0\n"
	}
	script += "kill -KILL \"$FINALIZE_PID\"\nexit 1\n"
	if err := os.WriteFile(hook, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", "-c", `export FINALIZE_PID=$$; exec "$@"`, "sh", advanceCLIBinary(t), "--repo-root", root, "finalize", "--manifest", manifest)
	output, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != -1 {
		t.Fatalf("finalize was not killed: %v\n%s", err, output)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, err := os.Stat(filepath.Join(root, ".git", "index.lock")); os.IsNotExist(err) {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("git did not release its index lock")
		}
		time.Sleep(time.Millisecond)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
}

func TestRecoverAfterRejectedRetry(t *testing.T) {
	for _, scenario := range []string{"private edit", "next claim after metadata", "next interrupted close"} {
		t.Run(scenario, func(t *testing.T) {
			metadata := scenario == "next claim after metadata"
			root := killFinalizationInHook(t, metadata)
			hook := filepath.Join(root, ".git", "hooks", "pre-commit")
			if err := os.WriteFile(hook, []byte("#!/bin/sh\nexit 1\n"), 0755); err != nil {
				t.Fatal(err)
			}
			rejected := runCheckpointPublicCommand(t, root, "recover")
			if !carriesSetAsideRecord(rejected.Finalizations, "REQ-730") {
				t.Fatalf("expected rejection: %+v", rejected.Findings)
			}
			if err := os.Remove(hook); err != nil {
				t.Fatal(err)
			}
			if scenario == "private edit" {
				writeAdvanceFile(t, root, "implementation.txt", "private\n")
				again := runCheckpointPublicCommand(t, root, "recover")
				if !carriesSetAsideRecord(again.Finalizations, "REQ-730") || string(runAdvanceGit(t, root, "show", "HEAD:implementation.txt")) != "before\n" || readAdvanceQueueFile(t, root, "implementation.txt") != "private\n" {
					t.Fatal("replayed rejected work with private contents")
				}
				return
			}
			next, status := runAdvanceQueueJSON(t, root)
			if status != 0 || next.QueueAdvance == nil || len(next.QueueAdvance.Claimed) != 1 {
				t.Fatalf("next claim: %+v", next)
			}
			if metadata {
				again := runCheckpointPublicCommand(t, root, "recover")
				if len(again.Finalizations) != 1 || again.Finalizations[0].Phase != string(finalization.PhaseCleanupComplete) {
					t.Fatalf("metadata failed: %+v", again.Findings)
				}
				return
			}
			request := "do-work/working/REQ-731-fixture.md"
			checkpoint := "do-work/CHECKPOINT.md"
			archive := "do-work/archive/REQ-731-fixture.md"
			manifest := filepath.Join(t.TempDir(), "next.json")
			writeAdvanceJSON(t, manifest, advanceFinalizationManifest{
				RequestID: "REQ-731", RequestPath: request, WriterLabel: "host:/repo", Transition: "complete", TerminalStatus: "completed",
				CompletedAt: time.Now().UTC().Format(time.RFC3339), ExpectedRequestSHA256: advanceFileDigest(t, root, request), ExpectedCheckpointSHA256: advanceFileDigest(t, root, checkpoint),
				CommitPaths: []string{request, archive, checkpoint, "do-work/calibration-log.tsv"}, CommitMessage: "[REQ-731] close next request", ProvenanceMode: "primary_commit",
			})
			interruptFinalization(t, root, manifest, false)
			again := runCheckpointPublicCommand(t, root, "recover")
			if !carriesSetAsideRecord(again.Finalizations, "REQ-730") || !strings.Contains(string(runAdvanceGit(t, root, "show", "HEAD:"+archive)), "status: completed") || len(runAdvanceGit(t, root, "diff", "--cached", "--name-only")) != 0 {
				t.Fatalf("second close did not finish: %+v", again.Findings)
			}
			// REQ-731 has now committed a different checkpoint and calibration log.
			saved := readAdvanceQueueFile(t, root, checkpoint)
			writeAdvanceFile(t, root, checkpoint, saved+"private edit\n")
			refused := finalization.Handlers()[finalization.CommandRecoverFinalization](commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--discard-journal", "REQ-730"})
			if refused.Outcome != resultmodel.OutcomeRefused {
				t.Fatal("discard accepted an uncommitted checkpoint")
			}
			writeAdvanceFile(t, root, checkpoint, saved)
			// Git tracks the executable bit but does not store a private umask.
			if err := os.Chmod(filepath.Join(root, checkpoint), 0o600); err != nil {
				t.Fatal(err)
			}
			before := string(runAdvanceGit(t, root, "status", "--porcelain"))
			runCheckpointPublicCommand(t, root, "recover-finalization", "--discard-journal", "REQ-730")
			if before != string(runAdvanceGit(t, root, "status", "--porcelain")) {
				t.Fatal("discard changed the newer request or the working files")
			}
		})
	}
}
