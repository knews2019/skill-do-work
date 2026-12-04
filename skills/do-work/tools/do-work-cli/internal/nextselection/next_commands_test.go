package nextselection

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

var (
	cliBinaryOnce sync.Once
	cliBinaryPath string
	cliBinaryDir  string
	cliBinaryErr  error
)

// TestMain removes the shared CLI build folder once every test has run, whatever the status.
// The binary is shared through cliBinaryOnce, so no single test's t.TempDir owns it.
func TestMain(m *testing.M) {
	code := m.Run()
	if cliBinaryDir != "" {
		_ = os.RemoveAll(cliBinaryDir)
	}
	os.Exit(code)
}

func testCLIBinary(t *testing.T) string {
	t.Helper()
	cliBinaryOnce.Do(func() {
		dir, err := os.MkdirTemp("", "do-work-cli-test-*")
		if err != nil {
			cliBinaryErr = err
			return
		}
		cliBinaryDir = dir
		bin := filepath.Join(dir, "do-work-cli")
		cmd := exec.Command("go", "build", "-o", bin, "../../cmd/do-work-cli")
		if output, buildErr := cmd.CombinedOutput(); buildErr != nil {
			cliBinaryErr = fmt.Errorf("build test CLI: %w\n%s", buildErr, output)
			return
		}
		cliBinaryPath = bin
	})
	if cliBinaryErr != nil {
		t.Fatalf("resolve test CLI binary: %v", cliBinaryErr)
	}
	return cliBinaryPath
}

type commandSelectionRecord struct {
	RequestID         string `json:"request_id"`
	Code              string `json:"code"`
	SelectionPriority string `json:"selection_priority"`
	RequestPriority   string `json:"priority"`
}

func TestNextCommandProjectsGateSelectionPriority(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	t.Parallel()
	cli := testCLIBinary(t)
	repositoryRoot := t.TempDir()
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-811-ordinary.md", "REQ-811", "pending", "priority: now\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-812-deferred.md", "REQ-812", "pending", "gate_deferred: true\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-813-repair.md", "REQ-813", "pending", "repository_gate_repair: true\n")
	command := exec.Command(cli, "--repo-root", repositoryRoot, "--format", "json", "next", "--fan-out", "3")
	output, runError := command.CombinedOutput()
	if runError != nil {
		t.Fatalf("next command returned %v:\n%s", runError, output)
	}
	var result commandSelectionResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	if got := selectedRequestIDs(result.Selected); !equalStrings(got, []string{"REQ-813", "REQ-812", "REQ-811"}) {
		t.Fatalf("priority ids = %v", got)
	}
	if result.Selected[0].SelectionPriority != PriorityRepositoryGateRepair || result.Selected[1].SelectionPriority != PriorityDeferredParent || result.Selected[2].SelectionPriority != PriorityOrdinary {
		t.Fatalf("priority evidence = %#v", result.Selected)
	}
	if result.Selected[0].RequestPriority != RequestPriorityNext || result.Selected[1].RequestPriority != RequestPriorityNext || result.Selected[2].RequestPriority != RequestPriorityNow {
		t.Fatalf("request priority evidence = %#v", result.Selected)
	}
}

func TestNextCommandProjectsPriorityOnSelectedAndFanOutExcluded(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	t.Parallel()
	cli := testCLIBinary(t)
	repositoryRoot := t.TempDir()
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-821-later.md", "REQ-821", "pending", "priority: later\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-822-now.md", "REQ-822", "pending", "priority: now\n")
	command := exec.Command(cli, "--repo-root", repositoryRoot, "--format", "json", "next", "--fan-out", "1")
	output, runError := command.CombinedOutput()
	if runError != nil {
		t.Fatalf("next command returned %v:\n%s", runError, output)
	}
	var result commandSelectionResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Selected) != 1 || result.Selected[0].RequestID != "REQ-822" || result.Selected[0].RequestPriority != RequestPriorityNow {
		t.Fatalf("selected priority projection = %#v", result.Selected)
	}
	if len(result.Excluded) != 1 || result.Excluded[0].RequestID != "REQ-821" || result.Excluded[0].Code != "FAN-OUT-LIMIT" || result.Excluded[0].RequestPriority != RequestPriorityLater {
		t.Fatalf("excluded priority projection = %#v", result.Excluded)
	}
}

type commandSelectionResult struct {
	Selected []commandSelectionRecord `json:"selected"`
	Excluded []commandSelectionRecord `json:"excluded"`
}

func TestNextCommandMixedFixture(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	t.Parallel()
	cli := testCLIBinary(t)
	repositoryRoot := t.TempDir()
	writeCommandRequest(t, repositoryRoot, "do-work/archive/REQ-900-done.md", "REQ-900", "completed", "")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-101-root.md", "REQ-101", "pending", "estimate:\n  p50_active_minutes: 10\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-102-chain.md", "REQ-102", "pending", "depends_on: [REQ-101]\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-103-cycle.md", "REQ-103", "pending", "depends_on: [REQ-104]\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-104-cycle.md", "REQ-104", "pending", "depends_on: [REQ-103]\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-105-assigned.md", "REQ-105", "pending", "assigned_to: cloud-alpha\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-106-negligible.md", "REQ-106", "pending", "impact: impact-negligible\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-107-ready.md", "REQ-107", "pending", "depends_on: [REQ-900]\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-108-missing.md", "REQ-108", "pending", "depends_on: [REQ-999]\n")
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-109-claimed.md", "REQ-109", "claimed", "claimed_at: 2026-08-31T10:00:00Z\n")

	command := exec.Command(cli, "--repo-root", repositoryRoot, "--format", "json", "next", "--fan-out", "2", "--skip-impact-negligible")
	output, runError := command.CombinedOutput()
	if runError != nil {
		t.Fatalf("next command returned %v:\n%s", runError, output)
	}
	var result commandSelectionResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("decode next JSON: %v\n%s", err, output)
	}
	if got := selectedRequestIDs(result.Selected); !equalStrings(got, []string{"REQ-101", "REQ-107"}) {
		t.Fatalf("selected ids = %v, want [REQ-101 REQ-107]", got)
	}
	wantExclusions := map[string]string{
		"REQ-102": "DEPENDENCIES-UNMET",
		"REQ-103": "DEPENDENCY-CYCLE",
		"REQ-104": "DEPENDENCY-CYCLE",
		"REQ-105": "ASSIGNED-ELSEWHERE",
		"REQ-106": "IMPACT-NEGLIGIBLE",
		"REQ-108": "DEPENDENCY-MISSING",
		"REQ-109": "ALREADY-CLAIMED",
	}
	for _, exclusion := range result.Excluded {
		deleteIfEqual(wantExclusions, exclusion.RequestID, exclusion.Code)
	}
	if len(wantExclusions) != 0 {
		t.Fatalf("missing exclusions: %v; result=%#v", wantExclusions, result.Excluded)
	}
}

func TestNextCommandTreatsEmptyInlineDependencyListAsReady(t *testing.T) {
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	t.Parallel()
	cli := testCLIBinary(t)
	repositoryRoot := t.TempDir()
	writeCommandRequest(t, repositoryRoot, "do-work/queue/REQ-110-empty-dependency-list.md", "REQ-110", "pending", "depends_on: []\n")

	command := exec.Command(cli, "--repo-root", repositoryRoot, "--format", "json", "next")
	output, runError := command.CombinedOutput()
	if runError != nil {
		t.Fatalf("next command returned %v:\n%s", runError, output)
	}
	var result commandSelectionResult
	if err := json.Unmarshal(output, &result); err != nil {
		t.Fatalf("decode next JSON: %v\n%s", err, output)
	}
	if got := selectedRequestIDs(result.Selected); !equalStrings(got, []string{"REQ-110"}) {
		t.Fatalf("selected ids = %v, want [REQ-110]; exclusions=%#v", got, result.Excluded)
	}
	for _, exclusion := range result.Excluded {
		if exclusion.RequestID == "REQ-110" && exclusion.Code == "DEPENDENCY-MISSING" {
			t.Fatalf("empty list was treated as a missing dependency: %#v", exclusion)
		}
	}
}

func TestNextCommandUsesInProcessBlockedProbeAuthority(t *testing.T) {
	status, err := RunBlockedProbe([]byte("exit 19"), 2)
	if err != nil || status != 19 {
		t.Fatalf("raw status=%d err=%v", status, err)
	}
}

func writeCommandRequest(t *testing.T, repositoryRoot, relativePath, requestID, status, extra string) {
	t.Helper()
	requestPath := filepath.Join(repositoryRoot, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(requestPath), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "---\nid: " + requestID + "\ntitle: Fixture " + requestID + "\nstatus: " + status + "\n" + extra + "---\nBody\n"
	if err := os.WriteFile(requestPath, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func selectedRequestIDs(records []commandSelectionRecord) []string {
	requestIDs := make([]string, len(records))
	for index, record := range records {
		requestIDs[index] = record.RequestID
	}
	return requestIDs
}

func deleteIfEqual(values map[string]string, key, actual string) {
	if values[key] == actual {
		delete(values, key)
	}
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

// nextTempCleanupChildVariable names the row a re-executed test binary plays for
// TestNextSelectionCLIBinaryTempDirCleanup. Unset means the process is an ordinary test run.
const nextTempCleanupChildVariable = "REQ783_NEXT_CLI_CLEANUP_ROW"

// TestNextSelectionCLIBinaryTempDirCleanup catches the leak where testCLIBinary builds the
// CLI into a do-work-cli-test-* folder under the temp root and nothing removes it when the
// test binary exits (REQ-783). It re-runs this package's test binary against a private temp
// root, once passing and once failing on purpose, and requires the root to be empty after
// the child exits. The CLI build is heavy, so the parent keeps the package's opt-in.
func TestNextSelectionCLIBinaryTempDirCleanup(t *testing.T) {
	if row := os.Getenv(nextTempCleanupChildVariable); row != "" {
		runNextTempCleanupChild(t, row)
		return
	}
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	rows := []struct {
		name       string
		wantStatus int
		wantOutput []string
	}{
		{"pass", 0, []string{"REQ783-NEXT-BUILD-COMPLETE row=pass", "--- PASS: TestNextSelectionCLIBinaryTempDirCleanup"}},
		{"fail", 1, []string{"REQ783-NEXT-BUILD-COMPLETE row=fail", "REQ783-NEXT-INTENTIONAL-FAILURE", "--- FAIL: TestNextSelectionCLIBinaryTempDirCleanup"}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			privateRoot := t.TempDir()
			runContext, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			executable, err := os.Executable()
			if err != nil {
				t.Fatalf("locate test binary: %v", err)
			}
			command := exec.CommandContext(runContext, executable, "-test.run=^TestNextSelectionCLIBinaryTempDirCleanup$", "-test.v")
			command.Env = append(os.Environ(), "TMPDIR="+privateRoot, nextTempCleanupChildVariable+"="+row.name)
			output, runError := command.CombinedOutput()
			status := 0
			if runError != nil {
				exitError, isExit := runError.(*exec.ExitError)
				if !isExit {
					t.Fatalf("launch child: %v\n%s", runError, output)
				}
				status = exitError.ExitCode()
			}
			if status != row.wantStatus {
				t.Fatalf("child exit status = %d, want %d\n%s", status, row.wantStatus, output)
			}
			for _, marker := range row.wantOutput {
				if !strings.Contains(string(output), marker) {
					t.Fatalf("child output lacks %q\n%s", marker, output)
				}
			}
			entries, readError := os.ReadDir(privateRoot)
			if readError != nil {
				t.Fatalf("read private temp root: %v", readError)
			}
			if len(entries) != 0 {
				names := make([]string, len(entries))
				for index, entry := range entries {
					names[index] = entry.Name()
				}
				t.Fatalf("temp entries left after the test binary exited with status %d: %v", status, names)
			}
		})
	}
}

// runNextTempCleanupChild is the body the re-executed binary runs: build the real CLI,
// prove it landed under the private temp root, then pass or fail on purpose.
func runNextTempCleanupChild(t *testing.T, row string) {
	privateRoot := os.Getenv("TMPDIR")
	if privateRoot == "" {
		t.Fatal("child mode needs the parent's private TMPDIR")
	}
	binary := testCLIBinary(t)
	if _, err := os.Stat(binary); err != nil {
		t.Fatalf("built CLI binary missing: %v", err)
	}
	wantRoot, rootError := filepath.EvalSymlinks(privateRoot)
	gotRoot, binaryError := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(binary)))
	if rootError != nil || binaryError != nil || wantRoot != gotRoot {
		t.Fatalf("CLI binary %s is not in a folder directly under private root %s (%v, %v)", binary, privateRoot, rootError, binaryError)
	}
	fmt.Printf("REQ783-NEXT-BUILD-COMPLETE row=%s\n", row)
	switch row {
	case "pass":
	case "fail":
		t.Fatal("REQ783-NEXT-INTENTIONAL-FAILURE")
	default:
		t.Fatalf("unknown child row %q", row)
	}
}
