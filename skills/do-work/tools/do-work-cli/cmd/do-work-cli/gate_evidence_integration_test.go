package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestGreenGateEvidenceLifecycle(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("binary-building integration is heavy-only")
	}
	binaryPath := filepath.Join(t.TempDir(), "do-work-cli")
	buildCommand := exec.Command("go", "build", "-o", binaryPath, ".")
	if output, err := buildCommand.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}

	repositoryRoot := t.TempDir()
	runGateEvidenceGit(t, repositoryRoot, "init", "-q")
	runGateEvidenceGit(t, repositoryRoot, "config", "user.email", "gate-evidence@example.invalid")
	runGateEvidenceGit(t, repositoryRoot, "config", "user.name", "Gate Evidence")
	writeGateEvidenceFixture(t, repositoryRoot, "project.txt", "initial\n")
	runGateEvidenceGit(t, repositoryRoot, "add", "project.txt")
	runGateEvidenceGit(t, repositoryRoot, "commit", "-qm", "initial")

	gateCommand := []string{"bash", "_dev/tests/maintainer-verify.sh"}
	recorded := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "record-green-gate", append([]string{"--gate-exit-status", "0", "--"}, gateCommand...)...)
	if recorded.Outcome != "success" || recorded.GateEvidence.State != "recorded" {
		t.Fatalf("record result = %#v", recorded)
	}

	exact := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "check-green-gate", append([]string{"--"}, gateCommand...)...)
	if exact.Outcome != "success" || !exact.GateEvidence.Matches || exact.GateEvidence.MatchBasis != "exact_revision" || exact.GateEvidence.BaselineRevision == "" {
		t.Fatalf("exact check = %#v", exact)
	}

	writeGateEvidenceFixture(t, repositoryRoot, "project.txt", "changed\n")
	runGateEvidenceGit(t, repositoryRoot, "commit", "-qam", "project change")
	changed := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "check-green-gate", append([]string{"--"}, gateCommand...)...)
	if changed.Outcome != "success" || changed.GateEvidence.Matches || changed.GateEvidence.State != "invalidated_by_non_gate_log_commit" {
		t.Fatalf("project-change check = %#v", changed)
	}

	runGateEvidenceCLI(t, binaryPath, repositoryRoot, "record-green-gate", append([]string{"--gate-exit-status", "0", "--"}, gateCommand...)...)
	writeGateEvidenceFixture(t, repositoryRoot, "_dev/gate-runs/2026-09-03-full.log", "passed\n")
	runGateEvidenceGit(t, repositoryRoot, "add", "_dev/gate-runs/2026-09-03-full.log")
	runGateEvidenceGit(t, repositoryRoot, "commit", "-qm", "gate log")
	logOnly := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "check-green-gate", append([]string{"--"}, gateCommand...)...)
	if logOnly.Outcome != "success" || !logOnly.GateEvidence.Matches || logOnly.GateEvidence.MatchBasis != "gate_log_only_descendant" || logOnly.GateEvidence.BaselineRevision != logOnly.GateEvidence.HeadRevision {
		t.Fatalf("log-only check = %#v", logOnly)
	}

	// The already-green repair no-op lane: an unrelated commit moves HEAD, and the
	// public CLI must still verify the record at the revision the no-op wrote down.
	recordedRevision := logOnly.GateEvidence.RecordedRevision
	writeGateEvidenceFixture(t, repositoryRoot, "project.txt", "peer edit\n")
	runGateEvidenceGit(t, repositoryRoot, "commit", "-qam", "unrelated peer commit")
	movedHead := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "check-green-gate", append([]string{"--"}, gateCommand...)...)
	if movedHead.Outcome != "success" || movedHead.GateEvidence.Matches {
		t.Fatalf("HEAD-bound check after peer commit = %#v", movedHead)
	}
	targeted := runGateEvidenceCLI(t, binaryPath, repositoryRoot, "check-green-gate", append([]string{"--at-revision", recordedRevision, "--"}, gateCommand...)...)
	if targeted.Outcome != "success" || !targeted.GateEvidence.Matches || targeted.GateEvidence.TargetRevision != recordedRevision || targeted.GateEvidence.BaselineRevision != recordedRevision {
		t.Fatalf("targeted check after peer commit = %#v", targeted)
	}
}

type gateEvidenceCLIResult struct {
	Outcome      string `json:"outcome"`
	GateEvidence struct {
		State            string `json:"state"`
		Matches          bool   `json:"matches"`
		MatchBasis       string `json:"match_basis"`
		BaselineRevision string `json:"baseline_revision"`
		HeadRevision     string `json:"head_revision"`
		TargetRevision   string `json:"target_revision"`
		RecordedRevision string `json:"recorded_revision"`
	} `json:"gate_evidence"`
}

func runGateEvidenceCLI(t *testing.T, binaryPath, repositoryRoot, commandName string, commandArguments ...string) gateEvidenceCLIResult {
	t.Helper()
	arguments := []string{"--repo-root", repositoryRoot, "--format", "json", commandName}
	arguments = append(arguments, commandArguments...)
	command := exec.Command(binaryPath, arguments...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("%s failed: %v\n%s", commandName, err, output)
	}
	var result gateEvidenceCLIResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("decode %s result: %v\n%s", commandName, err, output)
	}
	return result
}

func runGateEvidenceGit(t *testing.T, repositoryRoot string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
	return strings.TrimSpace(string(output))
}

func writeGateEvidenceFixture(t *testing.T, repositoryRoot, relativePath, contents string) {
	t.Helper()
	absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolutePath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAdvanceAcceptsGreenFromDetachedCheckoutAfterBranchMoves(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("binary-building integration is heavy-only")
	}
	binaryPath := filepath.Join(t.TempDir(), "do-work-cli")
	if out, err := exec.Command("go", "build", "-o", binaryPath, ".").CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, out)
	}
	root := t.TempDir()
	runGateEvidenceGit(t, root, "init", "-qb", "main")
	runGateEvidenceGit(t, root, "config", "user.email", "gate-evidence@example.invalid")
	runGateEvidenceGit(t, root, "config", "user.name", "Gate Evidence")
	writeGateEvidenceFixture(t, root, "do-work/working/REQ-833-gate.md", "---\nid: REQ-833\ntitle: Gate\nstatus: claimed\nroute: A\nestimate:\n  p50_active_minutes: 5\n---\n## Implementation Summary\n\n- `src/x` (modified)\n\n## Qualification\n\nPassed.\n")
	writeGateEvidenceFixture(t, root, "focused.sh", "exit 0")
	writeGateEvidenceFixture(t, root, "do-work/working/baseline.json", `{"test_command":"exit 0","exit_status":0,"launched":true}`)
	runGateEvidenceGit(t, root, "add", ".")
	runGateEvidenceGit(t, root, "commit", "-qm", "base")
	runGateEvidenceGit(t, root, "checkout", "-qb", "builder")
	writeGateEvidenceFixture(t, root, "src/x", "implementation\n")
	runGateEvidenceGit(t, root, "add", "src/x")
	runGateEvidenceGit(t, root, "commit", "-qm", "build")
	runGateEvidenceGit(t, root, "checkout", "-q", "main")
	runGateEvidenceGit(t, root, "merge", "-q", "--no-ff", "-m", "merge implementation", "builder")
	merge := runGateEvidenceGit(t, root, "rev-parse", "HEAD")
	runGateEvidenceGit(t, root, "commit", "--allow-empty", "-qm", "integrated before gate")
	testedTree := filepath.Join(t.TempDir(), "tested")
	runGateEvidenceGit(t, root, "worktree", "add", "--detach", testedTree, "HEAD")
	writeGateEvidenceFixture(t, root, "src/x", "later product change\n")
	runGateEvidenceGit(t, root, "commit", "-qam", "branch advanced during gate")
	gate := exec.Command("sh", "focused.sh")
	gate.Dir = testedTree
	if err := gate.Run(); err != nil {
		t.Fatal(err)
	}
	recorded := runGateEvidenceCLI(t, binaryPath, testedTree, "record-green-gate", "--gate-exit-status", "0", "--", "sh", "focused.sh")
	cmd := exec.Command(binaryPath, "--repo-root", root, "--format", "json", "advance", "REQ-833",
		"--implementation-hash", merge, "--gate-arg", "sh", "--gate-arg", "focused.sh", "--", "--probe-file", "focused.sh")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("advance after branch moved: %v\n%s", err, out)
	}
	var result resultmodel.CommandResult
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatal(err)
	}
	if result.Advance == nil {
		t.Fatalf("no advance result: %s", out)
	}
	for _, gate := range result.Advance.GateRecords {
		if gate.GateID == "green-gate" && gate.State == resultmodel.AdvanceGateSatisfied && gate.GreenGate != nil && gate.GreenGate.Matches &&
			gate.GreenGate.RecordedRevision == recorded.GateEvidence.RecordedRevision && gate.GreenGate.HeadRevision != gate.GreenGate.RecordedRevision {
			return
		}
	}
	t.Fatalf("detached green record missing: %s", out)
}
