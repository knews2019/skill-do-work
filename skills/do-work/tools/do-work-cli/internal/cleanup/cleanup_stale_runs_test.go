package cleanup

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const staleFixtureAge = 20 * 24 * time.Hour

// staleRunFixture is the REQ-781 acceptance fixture. Every run is unchanged
// for 20 days. A and C qualify; B (manifest names a queued REQ), D (a
// structural checkpoint claim) and E (a working REQ names the run) are held.
type staleRunFixture struct {
	repositoryRoot string
	runFiles       map[string]map[string]string
}

func newStaleRunFixture(t *testing.T) staleRunFixture {
	t.Helper()
	fixture := staleRunFixture{repositoryRoot: cleanupRepository(t), runFiles: map[string]map[string]string{
		"run-a": {
			"manifest.md":                "# Run A\nStatus: synthesized\n\n| REQ-101 | done |\n",
			"lanes/one/output.log":       "lane output\n",
			".hidden-scratch":            "hidden bytes count too\n",
			"lanes/two/deeper/trace.txt": "nested trace\n",
		},
		"run-b": {"manifest.md": "Status: in-progress\nRequests: REQ-102\n"},
		"run-c": {"manifest.md": "Status: consumed  # note about REQ-103\n", "result.md": "integrated\n"},
		"run-d": {"manifest.md": "Status: synthesized\nRequests: REQ-104\n"},
		"run-e": {"manifest.md": "Status: synthesized\nRequests: REQ-105\n"},
	}}
	root := fixture.repositoryRoot
	writeCleanupFile(t, root, "README.md", "tracked\n")
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-101-a.md", cleanupRequest("REQ-101", "completed", ""))
	writeCleanupFile(t, root, "do-work/queue/REQ-102-b.md", cleanupRequest("REQ-102", "pending", ""))
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-103-c.md", cleanupRequest("REQ-103", "cancelled", ""))
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-104-d.md", cleanupRequest("REQ-104", "completed", ""))
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-105-e.md", cleanupRequest("REQ-105", "completed", ""))
	writeCleanupFile(t, root, "do-work/working/REQ-106-e-owner.md",
		"---\nid: REQ-106\nstatus: claimed\n---\nBuilder notes live in do-work/runs/run-e/ until integration.\n")
	writeCleanupFile(t, root, "do-work/CHECKPOINT.md",
		"# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-104: resume the run — claimed 2026-11-01T00:00:00Z — writer: other-host:/checkout\n")
	commitCleanupFixture(t, root)
	for runName, files := range fixture.runFiles {
		for relativePath, contents := range files {
			writeCleanupFile(t, root, "do-work/runs/"+runName+"/"+relativePath, contents)
		}
		ageRunTree(t, root, "do-work/runs/"+runName, staleFixtureAge)
	}
	return fixture
}

func (fixture staleRunFixture) byteCount(runName string) int {
	total := 0
	for _, contents := range fixture.runFiles[runName] {
		total += len(contents)
	}
	return total
}

// ageRunTree sets every entry's mtime after the tree is written, deepest
// first, so no later write in the fixture refreshes a directory time.
func ageRunTree(t *testing.T, repositoryRoot, relativeDirectory string, age time.Duration) {
	t.Helper()
	oldTime := time.Now().Add(-age)
	var paths []string
	if err := filepath.WalkDir(filepath.Join(repositoryRoot, filepath.FromSlash(relativeDirectory)), func(path string, _ fs.DirEntry, err error) error {
		paths = append(paths, path)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	sort.Slice(paths, func(left, right int) bool { return len(paths[left]) > len(paths[right]) })
	for _, path := range paths {
		if err := os.Chtimes(path, oldTime, oldTime); err != nil {
			t.Fatal(err)
		}
	}
}

func runCleanupCommand(t *testing.T, repositoryRoot string, arguments ...string) (int, resultmodel.CommandResult) {
	t.Helper()
	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	exitCode := runtime.Run(append([]string{"--repo-root", repositoryRoot, "--format", "json", "cleanup"}, arguments...))
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("cleanup output is not JSON: %v\n%s", err, output.String())
	}
	return exitCode, result
}

func staleFindingFor(result resultmodel.CommandResult, code, runPath string) (resultmodel.CommandFinding, bool) {
	for _, finding := range result.Findings {
		if finding.Code == code && len(finding.AffectedPaths) == 1 && finding.AffectedPaths[0] == runPath {
			return finding, true
		}
	}
	return resultmodel.CommandFinding{}, false
}

func assertRunIntact(t *testing.T, repositoryRoot, runName string, files map[string]string) {
	t.Helper()
	for relativePath, want := range files {
		got, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "runs", runName, filepath.FromSlash(relativePath)))
		if err != nil || string(got) != want {
			t.Errorf("run %s file %s = %q, %v; want %q", runName, relativePath, got, err, want)
		}
	}
}

func assertRunGone(t *testing.T, repositoryRoot, runName string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(repositoryRoot, "do-work", "runs", runName)); !os.IsNotExist(err) {
		t.Errorf("run %s still exists: %v", runName, err)
	}
}

func TestCleanupReportsStaleRunsWithoutDeleting(t *testing.T) {
	for _, mode := range []struct {
		name      string
		arguments []string
	}{{name: "dry run", arguments: []string{"--dry-run"}}, {name: "normal call"}} {
		t.Run(mode.name, func(t *testing.T) {
			fixture := newStaleRunFixture(t)
			exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, mode.arguments...)
			if exitCode != 0 || result.Outcome != resultmodel.OutcomeSuccess {
				t.Errorf("report-only cleanup exit=%d outcome=%s findings=%#v", exitCode, result.Outcome, result.Findings)
			}
			for runName, requestID := range map[string]string{"run-a": "REQ-101", "run-c": "REQ-103"} {
				finding, found := staleFindingFor(result, "CLEANUP-STALE-RUN", "do-work/runs/"+runName)
				if !found {
					t.Errorf("stale candidate %s not reported: %#v", runName, result.Findings)
					continue
				}
				evidence := strings.Join(finding.Evidence, "\n")
				if finding.Severity != resultmodel.SeverityInfo || !strings.Contains(evidence, fmt.Sprintf("bytes=%d", fixture.byteCount(runName))) || !strings.Contains(evidence, requestID) {
					t.Errorf("stale candidate %s report = %#v; want info, bytes=%d and %s", runName, finding, fixture.byteCount(runName), requestID)
				}
				// A loop replays next_argv literally; a deleting argv there would sweep without the user's consent.
				if len(finding.NextArgv) != 0 || !strings.Contains(finding.AutomationStopReason, "--sweep-stale-runs") {
					t.Errorf("stale candidate %s next_argv=%q stop=%q; want no argv and the flag named only in the stop reason", runName, finding.NextArgv, finding.AutomationStopReason)
				}
			}
			for runName, reasonWord := range map[string]string{"run-b": "queue", "run-d": "checkpoint", "run-e": "working"} {
				finding, found := staleFindingFor(result, "CLEANUP-STALE-RUN-HELD", "do-work/runs/"+runName)
				if !found {
					t.Errorf("held run %s not reported: %#v", runName, result.Findings)
					continue
				}
				if !strings.Contains(strings.Join(finding.Evidence, "\n"), reasonWord) {
					t.Errorf("held run %s reason = %#v; want it to mention %q", runName, finding.Evidence, reasonWord)
				}
			}
			for runName, files := range fixture.runFiles {
				assertRunIntact(t, fixture.repositoryRoot, runName, files)
			}
		})
	}
}

func TestCleanupSweepsStaleRunsOnlyWithExplicitConsent(t *testing.T) {
	t.Run("explicit flag deletes only stale runs", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, "--sweep-stale-runs")
		if exitCode != 0 || result.Outcome != resultmodel.OutcomeSuccess {
			t.Errorf("sweep exit=%d outcome=%s findings=%#v", exitCode, result.Outcome, result.Findings)
		}
		assertRunGone(t, fixture.repositoryRoot, "run-a")
		assertRunGone(t, fixture.repositoryRoot, "run-c")
		// A swept run must not be reported afterwards as still waiting for consent.
		for _, runName := range []string{"run-a", "run-c"} {
			if finding, found := staleFindingFor(result, "CLEANUP-STALE-RUN", "do-work/runs/"+runName); found {
				t.Errorf("swept run %s still reported as a stale candidate: %#v", runName, finding)
			}
		}
		for _, runName := range []string{"run-b", "run-d", "run-e"} {
			assertRunIntact(t, fixture.repositoryRoot, runName, fixture.runFiles[runName])
		}
	})
	t.Run("dry run with flag lists candidates without deleting", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, "--dry-run", "--sweep-stale-runs")
		if exitCode != 0 {
			t.Errorf("dry-run sweep exit=%d findings=%#v", exitCode, result.Findings)
		}
		planned := map[string]bool{}
		for _, change := range result.Changes {
			if strings.HasPrefix(change.Detail, "planned") {
				planned[change.Path] = true
			}
		}
		for _, path := range []string{"do-work/runs/run-a/lanes/two/deeper/trace.txt", "do-work/runs/run-a/.hidden-scratch", "do-work/runs/run-c/manifest.md"} {
			if !planned[path] {
				t.Errorf("dry-run sweep did not plan %s: %#v", path, result.Changes)
			}
		}
		for runName, files := range fixture.runFiles {
			assertRunIntact(t, fixture.repositoryRoot, runName, files)
		}
	})
	t.Run("clean tracked run uses the guarded transaction", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		runCleanupGit(t, fixture.repositoryRoot, "add", "--", "do-work/runs/run-a")
		runCleanupGit(t, fixture.repositoryRoot, "commit", "-q", "-m", "track run-a")
		exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, "--sweep-stale-runs")
		if exitCode != 0 {
			t.Errorf("tracked sweep exit=%d findings=%#v", exitCode, result.Findings)
		}
		assertRunGone(t, fixture.repositoryRoot, "run-a")
		if status := runCleanupGit(t, fixture.repositoryRoot, "status", "--short", "--", "do-work/runs/run-a/manifest.md"); !strings.Contains(status, "D") {
			t.Errorf("tracked deletion not visible to Git: %q", status)
		}
	})
	t.Run("mixed tracked and untracked run is refused intact", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		runCleanupGit(t, fixture.repositoryRoot, "add", "--", "do-work/runs/run-a/manifest.md")
		runCleanupGit(t, fixture.repositoryRoot, "commit", "-q", "-m", "track part of run-a")
		exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, "--sweep-stale-runs")
		if exitCode == 0 {
			t.Errorf("mixed run sweep reported success: %#v", result)
		}
		refused := false
		for _, finding := range result.Findings {
			refused = refused || (finding.Code == "CLEANUP-GROUP-REFUSED" && strings.Contains(strings.Join(finding.Evidence, " "), "run-a"))
		}
		if !refused {
			t.Errorf("mixed run refusal missing: %#v", result.Findings)
		}
		assertRunIntact(t, fixture.repositoryRoot, "run-a", fixture.runFiles["run-a"])
		assertRunGone(t, fixture.repositoryRoot, "run-c")
	})
	t.Run("commit with flag is refused before any mutation", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		exitCode, result := runCleanupCommand(t, fixture.repositoryRoot, "--commit", "--sweep-stale-runs")
		if exitCode == 0 || len(result.Findings) == 0 || result.Findings[0].Code != "CLEANUP-USAGE" {
			t.Errorf("--commit --sweep-stale-runs exit=%d findings=%#v", exitCode, result.Findings)
		}
		for runName, files := range fixture.runFiles {
			assertRunIntact(t, fixture.repositoryRoot, runName, files)
		}
	})
}

func TestCleanupRevalidatesStaleRunsBeforeDeletion(t *testing.T) {
	t.Run("unsafe inventory and recent nested change keep their runs", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		root := fixture.repositoryRoot
		writeCleanupFile(t, root, "do-work/archive/legacy/REQ-107-f.md", cleanupRequest("REQ-107", "completed", ""))
		writeCleanupFile(t, root, "do-work/runs/run-f/manifest.md", "Status: synthesized\nRequests: REQ-107\n")
		if err := os.Symlink(filepath.Join(root, "README.md"), filepath.Join(root, "do-work/runs/run-f/linked")); err != nil {
			t.Fatal(err)
		}
		ageRunTree(t, root, "do-work/runs/run-f", staleFixtureAge)
		writeCleanupFile(t, root, "do-work/runs/run-a/lanes/one/output.log", "fresh write\n")
		exitCode, result := runCleanupCommand(t, root, "--sweep-stale-runs")
		if exitCode != 0 {
			t.Errorf("sweep exit=%d findings=%#v", exitCode, result.Findings)
		}
		if _, err := os.Lstat(filepath.Join(root, "do-work/runs/run-f/linked")); err != nil {
			t.Errorf("run with unsafe inventory lost its symlink: %v", err)
		}
		if _, err := os.Stat(filepath.Join(root, "do-work/runs/run-a/lanes/one/output.log")); err != nil {
			t.Errorf("recently changed run was deleted: %v", err)
		}
		assertRunGone(t, root, "run-c")
	})

	// Each mutation lands between plan and apply. The tree is re-aged after it,
	// so the refusal comes from the final predicate or inventory check, not
	// from the idle window alone.
	for _, mutation := range []struct {
		name   string
		mutate func(t *testing.T, root string)
	}{
		{name: "late checkpoint claim", mutate: func(t *testing.T, root string) {
			writeCleanupFile(t, root, "do-work/CHECKPOINT.md", "# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-101: resumed — claimed 2026-12-01T00:00:00Z\n")
		}},
		{name: "changed existing file", mutate: func(t *testing.T, root string) {
			writeCleanupFile(t, root, "do-work/runs/run-a/lanes/one/output.log", "rewritten with more bytes\n")
			ageRunTree(t, root, "do-work/runs/run-a", staleFixtureAge)
		}},
		{name: "new nested directory", mutate: func(t *testing.T, root string) {
			if err := os.Mkdir(filepath.Join(root, "do-work/runs/run-a/lanes/two/deeper/late"), 0o755); err != nil {
				t.Fatal(err)
			}
			ageRunTree(t, root, "do-work/runs/run-a", staleFixtureAge)
		}},
		{name: "inventory no longer safe to read", mutate: func(t *testing.T, root string) {
			if err := os.Symlink(filepath.Join(root, "README.md"), filepath.Join(root, "do-work/runs/run-a/lanes/escape")); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run("untracked: "+mutation.name, func(t *testing.T) {
			fixture := newStaleRunFixture(t)
			plan := planStaleSweep(t, fixture.repositoryRoot)
			mutation.mutate(t, fixture.repositoryRoot)
			result := ApplyPlan(context.Background(), plan, ApplyOptions{})
			assertStaleRefusal(t, result, "do-work/runs/run-a")
			if _, err := os.Stat(filepath.Join(fixture.repositoryRoot, "do-work/runs/run-a/manifest.md")); err != nil {
				t.Errorf("refused run lost its manifest: %v", err)
			}
			assertRunIntact(t, fixture.repositoryRoot, "run-a", map[string]string{".hidden-scratch": fixture.runFiles["run-a"][".hidden-scratch"]})
			assertRunGone(t, fixture.repositoryRoot, "run-c")
		})
	}
	t.Run("tracked: late checkpoint claim", func(t *testing.T) {
		fixture := newStaleRunFixture(t)
		runCleanupGit(t, fixture.repositoryRoot, "add", "--", "do-work/runs/run-a")
		runCleanupGit(t, fixture.repositoryRoot, "commit", "-q", "-m", "track run-a")
		plan := planStaleSweep(t, fixture.repositoryRoot)
		writeCleanupFile(t, fixture.repositoryRoot, "do-work/CHECKPOINT.md", "# Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-101: resumed — claimed 2026-12-01T00:00:00Z\n")
		result := ApplyPlan(context.Background(), plan, ApplyOptions{})
		assertStaleRefusal(t, result, "do-work/runs/run-a")
		assertRunIntact(t, fixture.repositoryRoot, "run-a", fixture.runFiles["run-a"])
		assertRunGone(t, fixture.repositoryRoot, "run-c")
	})
}

func planStaleSweep(t *testing.T, repositoryRoot string) CleanupPlan {
	t.Helper()
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	plan := BuildPlan(snapshot)
	AddStaleRunSweeps(&plan, EvaluateStaleRuns(snapshot, time.Now()))
	for _, code := range []string{"SWEEP-STALE-RUN-run-a", "SWEEP-STALE-RUN-run-c"} {
		if !strings.Contains(fmt.Sprint(plan.Groups), code) {
			t.Fatalf("plan lacks %s: %#v", code, plan.Groups)
		}
	}
	return plan
}

func assertStaleRefusal(t *testing.T, result resultmodel.CommandResult, runPath string) {
	t.Helper()
	if result.Outcome != resultmodel.OutcomeFindings {
		t.Errorf("outcome = %s, want findings: %#v", result.Outcome, result.Findings)
	}
	for _, finding := range result.Findings {
		if finding.Code == "CLEANUP-GROUP-REFUSED" && len(finding.AffectedPaths) == 1 && finding.AffectedPaths[0] == runPath {
			return
		}
	}
	t.Errorf("no refusal for %s: %#v", runPath, result.Findings)
}

func TestCleanupKeepsPass4OutputWithoutStaleRuns(t *testing.T) {
	for _, mode := range []struct {
		name      string
		arguments []string
		detail    string
	}{
		{name: "dry run", arguments: []string{"--dry-run"}, detail: "planned non-rollback spent-scratch deletion"},
		{name: "normal call", detail: "applied non-rollback spent-scratch deletion"},
	} {
		t.Run(mode.name, func(t *testing.T) {
			root := cleanupRepository(t)
			writeCleanupFile(t, root, "README.md", "tracked\n")
			writeCleanupFile(t, root, "do-work/archive/legacy/REQ-201-done.md", cleanupRequest("REQ-201", "completed", ""))
			commitCleanupFixture(t, root)
			heldRuns := map[string]map[string]string{
				"recent-nested":    {"manifest.md": "Status: synthesized\nRequests: REQ-201\n", "lanes/out.log": "old\n"},
				"missing-manifest": {"notes.md": "REQ-201 notes without a manifest\n"},
				"no-request-ids":   {"manifest.md": "Status: synthesized\nNo request named here.\n"},
				"unresolved-id":    {"manifest.md": "Status: synthesized\nRequests: REQ-999\n"},
			}
			for runName, files := range heldRuns {
				for relativePath, contents := range files {
					writeCleanupFile(t, root, "do-work/runs/"+runName+"/"+relativePath, contents)
				}
				ageRunTree(t, root, "do-work/runs/"+runName, staleFixtureAge)
			}
			writeCleanupFile(t, root, "do-work/runs/recent-nested/lanes/new.log", "written today\n")
			writeCleanupFile(t, root, "do-work/runs/spent/manifest.md", "Status: consumed\nRequests: REQ-201\n")
			writeCleanupFile(t, root, "do-work/runs/spent/output.txt", "spent\n")
			ageRunTree(t, root, "do-work/runs/spent", staleFixtureAge)

			exitCode, result := runCleanupCommand(t, root, mode.arguments...)
			if exitCode != 0 || result.Outcome != resultmodel.OutcomeSuccess {
				t.Errorf("exit=%d outcome=%s findings=%#v", exitCode, result.Outcome, result.Findings)
			}
			for _, finding := range result.Findings {
				if strings.HasPrefix(finding.Code, "CLEANUP-STALE-RUN") {
					t.Errorf("Pass 4 output changed without a stale candidate: %#v", finding)
				}
			}
			wantChanges := []resultmodel.RecordedChange{
				{Path: "do-work/runs/spent/manifest.md", Kind: "delete", Detail: mode.detail},
				{Path: "do-work/runs/spent/output.txt", Kind: "delete", Detail: mode.detail},
			}
			if fmt.Sprint(result.Changes) != fmt.Sprint(wantChanges) {
				t.Errorf("changes = %#v, want %#v", result.Changes, wantChanges)
			}
			for runName, files := range heldRuns {
				assertRunIntact(t, root, runName, files)
			}
		})
	}
}
