package cleanup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestCleanupListsOldDeliverablesWithoutSweepingThem(t *testing.T) {
	root := cleanupRepository(t)
	for id, status := range map[string]string{"REQ-090": "completed", "REQ-091": "cancelled", "REQ-092": "failed"} {
		writeCleanupFile(t, root, "do-work/archive/legacy/"+id+"-done.md", cleanupRequest(id, status, ""))
	}
	writeCleanupFile(t, root, "do-work/archive/retired.md", "- REQ-093 retired\n")
	writeCleanupFile(t, root, "do-work/queue/REQ-094-more.md", cleanupRequest("REQ-094", "pending", "")+"See REQ-0900.\n")
	commitCleanupFixture(t, root)
	const folder = "do-work/deliverables/"
	code, before := runCleanupCommand(t, root, "--dry-run")
	files := map[string]string{
		"REQ-090-review.md":             "notes",
		"REQ-091-logs/trace":            "trace",
		"REQ-091-logs/.hidden/log":      strings.Repeat("x", 1300),
		"REQ-092_REQ-093.md":            "both",
		"periodic-check/REQ-090-report": "never",
		"notREQ-090.md":                 "never",
		"REQ-090extra":                  "never",
	}
	for path, body := range files {
		writeCleanupFile(t, root, folder+path, body)
	}
	if gotCode, got := runCleanupCommand(t, root, "--dry-run"); gotCode != code || len(got.Findings) != len(before.Findings) {
		t.Fatalf("recent entries changed output: %+v", got)
	}
	ageRunTree(t, root, folder, staleFixtureAge)
	writeCleanupFile(t, root, "do-work/runs/old/manifest.md", "Status: synthesized\nREQ-090\n")
	ageRunTree(t, root, "do-work/runs/old", staleFixtureAge)
	for _, args := range [][]string{{"--dry-run"}, {"--sweep-stale-runs"}} {
		gotCode, got := runCleanupCommand(t, root, args...)
		if gotCode != code || got.Outcome != before.Outcome {
			t.Fatalf("report changed outcome: %d %+v", gotCode, got)
		}
		want := map[string]int{"REQ-090-review.md": 5, "REQ-091-logs": 1305, "REQ-092_REQ-093.md": 4}
		listed := 0
		for _, finding := range got.Findings {
			if finding.Code == "CLEANUP-STALE-RUN" && listed != 0 {
				t.Error("deliverables listed before runs")
			}
			if finding.Code != "CLEANUP-OLD-DELIVERABLE" {
				continue
			}
			listed++
			name := strings.TrimPrefix(finding.AffectedPaths[0], folder)
			size, ok := want[name]
			evidence := strings.Join(finding.Evidence, " ")
			if !ok || !strings.Contains(evidence, fmt.Sprintf("%d bytes", size)) || !strings.Contains(evidence, "days") || len(finding.NextArgv) > 0 {
				t.Errorf("unexpected report: %+v", finding)
			}
			delete(want, name)
		}
		if len(want) != 0 {
			t.Errorf("missing old entries for %v: %v", args, want)
		}
		for path, body := range files {
			if data, err := os.ReadFile(filepath.Join(root, folder, path)); err != nil || string(data) != body {
				t.Errorf("changed %s: %v", path, err)
			}
		}
	}
}

func TestCleanupProtectsDeliverablesWithOpenOrUncertainOwners(t *testing.T) {
	root := newStaleRunFixture(t).repositoryRoot
	writeCleanupFile(t, root, "do-work/queue/REQ-107-other.md", cleanupRequest("REQ-107", "pending", "")+"Follow up on REQ-0101.\n")
	writeCleanupFile(t, root, "do-work/working/REQ-108-active.md", cleanupRequest("REQ-108", "claimed", "")+"See logs_REQ-103_today.\n")
	writeCleanupFile(t, root, "do-work/archive/hold/REQ-109-old.md", cleanupRequest("REQ-109", "completed", ""))
	const folder = "do-work/deliverables/"
	for _, name := range []string{"REQ-101", "REQ-102", "REQ-103", "REQ-104", "REQ-105", "REQ-106", "REQ-109", "REQ-105_REQ-102", "REQ-105-REQ-999", "REQ-105-video/.cache/new"} {
		writeCleanupFile(t, root, folder+name, "data")
	}
	ageRunTree(t, root, folder, staleFixtureAge)
	// WalkDir follows a link used as its starting point. The target's age
	// and size must never qualify the link itself.
	if err := os.Symlink("REQ-105", filepath.Join(root, folder, "REQ-105-link")); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := os.Chtimes(filepath.Join(root, folder, "REQ-105-video/.cache/new"), now, now); err != nil {
		t.Fatal(err)
	}
	_, result := runCleanupCommand(t, root, "--dry-run")
	var paths []string
	for _, f := range result.Findings {
		if f.Code == "CLEANUP-OLD-DELIVERABLE" {
			paths = append(paths, f.AffectedPaths...)
		}
	}
	if !slices.Equal(paths, []string{folder + "REQ-105"}) {
		t.Fatalf("expected only the unmentioned archived entry, got %v", paths)
	}
}
