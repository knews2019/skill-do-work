package cleanup

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

// Old parentless records must be visible, while the deletion boundary excludes
// sibling evidence and records held for coverage or an embed.
func TestRetireStandalonePreviewCommitAndRecovery(t *testing.T) {
	installRetireClock(t)
	root := cleanupRepository(t)
	writeCleanupFile(t, root, retireAreaMapPath, retireAreaMapText)
	const eligiblePath = "do-work/archive/legacy/REQ-000901-old.md"
	for _, row := range []struct {
		id, file string
		primes   []string
	}{
		{"REQ-901", eligiblePath, retireAlphaPrime},
		{"REQ-902", "do-work/archive/legacy/REQ-902-uncovered.md", retireBetaPrime},
		{"REQ-903", "do-work/archive/legacy/REQ-903-embedded.md", retireAlphaPrime},
	} {
		writeCleanupFile(t, root, row.file, retireRequest(row.id, "completed", "", strings.Split(retireOldTime, "T")[0], row.primes, ""))
	}
	writeCleanupFile(t, root, "do-work/archive/legacy/evidence.png", "keep these bytes")
	writeCleanupFile(t, root, "docs/guide.md", "[old](../"+eligiblePath+")\n<img src='../do-work/archive/legacy/REQ-903-embedded.md'>\n[image](../do-work/archive/legacy/evidence.png)\n")
	commitCleanupFixture(t, root)
	before := retireTreeBytes(t, root)
	head := runCleanupGit(t, root, "rev-parse", "HEAD")
	result, _, output := runRetireCLI(t, root, "json", "retire")
	if got := retireFindingsFor(result, "RETIRE-ELIGIBLE", "REQ-901"); len(got) != 1 || !slices.Equal(got[0].AffectedPaths, []string{eligiblePath}) || !slices.Equal(got[0].AffectedIDs, []string{"REQ-901"}) {
		t.Fatalf("standalone candidate missing or owns siblings: %s", output)
	}
	for id, code := range map[string]string{"REQ-902": "RETIRE-HELD-NOT-COVERED", "REQ-903": "RETIRE-HELD-ASSET-LINK"} {
		if len(retireFindingsFor(result, code, id)) != 1 {
			t.Errorf("missing %s for %s: %s", code, id, output)
		}
	}
	for _, value := range []string{"parent_groups=0", "standalone_candidates=3", "work_items=3", "eligible_candidates=1", "held_candidates=2"} {
		findings := retireFindingsFor(result, "RETIRE-SUMMARY", "")
		if len(findings) != 1 || !slices.Contains(findings[0].Evidence, value) {
			t.Errorf("missing summary %s: %s", value, output)
		}
	}
	requireNoDeletingNextArgv(t, result)
	requireSameTree(t, "preview", before, retireTreeBytes(t, root))
	result, _, output = runRetireCLI(t, root, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-COMMITTED", "REQ-901")) != 1 {
		t.Fatalf("commit failed: %s", output)
	}
	after := retireTreeBytes(t, root)
	if _, exists := after[eligiblePath]; exists {
		t.Fatal("eligible record survived")
	}
	for name, content := range before {
		if name != eligiblePath && name != "docs/guide.md" && after[name] != content {
			t.Errorf("unowned path changed: %s", name)
		}
	}
	records := repositorymodel.ParseRetiredRecords(after[retiredListPath])
	if !slices.Equal(records.IDKeys(), []string{"REQ-901"}) {
		t.Fatalf("unexpected lookup IDs: %v", records.IDKeys())
	}
	if lookup, ok := records.Lookup("REQ-000901"); !ok || lookup.Path != eligiblePath || lookup.Commit != head {
		t.Fatalf("bad lookup: %+v", lookup)
	}
	_, exit, shown := runRetireCLI(t, root, "text", "show", "REQ-901")
	if exit != 0 || string(shown) != before[eligiblePath] {
		t.Errorf("show lost original bytes: %s", shown)
	}
	if !strings.Contains(after["docs/guide.md"], "retired.md#req-901") {
		t.Errorf("link not rewritten: %s", after["docs/guide.md"])
	}
	runCleanupGit(t, root, "revert", "--no-edit", "HEAD")
	requireSameTree(t, "revert", before, retireTreeBytes(t, root))
	if _, err := os.Stat(filepath.Join(root, eligiblePath)); err != nil {
		t.Fatal(err)
	}
}

func retireStandaloneFixture(t *testing.T) string {
	t.Helper()
	installRetireClock(t)
	root := cleanupRepository(t)
	writeCleanupFile(t, root, retireAreaMapPath, retireAreaMapText)
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-901-old.md", retireRequest("REQ-901", "completed", "", retireOldTime, retireAlphaPrime, ""))
	return root
}

// Each row isolates one hold, so another hold cannot hide a missing safeguard.
func TestRetireStandaloneSharesMemberSafeguards(t *testing.T) {
	const recordPath = "do-work/archive/legacy/REQ-901-old.md"
	for _, row := range []struct {
		name, code  string
		prepare     func(*testing.T, string)
		afterCommit func(*testing.T, string)
	}{
		{name: "unfinished", code: "RETIRE-HELD-MEMBER-OPEN", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "failed", "", retireOldTime, retireAlphaPrime, ""))
		}},
		{name: "missing time", code: "RETIRE-HELD-NO-COMPLETION-TIME", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "completed", "", "", retireAlphaPrime, ""))
		}},
		{name: "too recent", code: "RETIRE-HELD-TOO-RECENT", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "completed", "", retireRecentTime, retireAlphaPrime, ""))
		}},
		{name: "unmapped", code: "RETIRE-HELD-UNMAPPED", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "completed", "", retireOldTime, nil, ""))
		}},
		{name: "cancelled dependency", code: "RETIRE-HELD-CANCELLED-DEPENDENCY", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "cancelled", "", retireOldTime, retireAlphaPrime, ""))
			writeCleanupFile(t, root, "do-work/queue/REQ-902-dependent.md", retireRequest("REQ-902", "pending", "", "", nil, "depends_on: [REQ-000901]\n"))
		}},
		{name: "failed original", code: "RETIRE-HELD-FAILED-ORIGINAL", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "completed", "", retireOldTime, retireAlphaPrime, "addendum_to: REQ-902\n"))
			writeCleanupFile(t, root, "do-work/queue/REQ-902-original.md", retireRequest("REQ-902", "failed", "", "", nil, ""))
		}},
		{name: "alias collision", code: "RETIRE-HELD-ID-COLLISION", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, "do-work/queue/REQ-000901-collision.md", retireRequest("REQ-901", "pending", "", "", nil, ""))
		}},
		{name: "already retired", code: "RETIRE-HELD-ALREADY-RETIRED", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, retiredListPath, "- REQ-901\n")
		}},
		{name: "dirty", code: "RETIRE-HELD-UNCOMMITTED", afterCommit: func(t *testing.T, root string) {
			writeCleanupFile(t, root, recordPath, retireRequest("REQ-901", "completed", "", retireOldTime, retireAlphaPrime, "")+"local note\n")
		}},
		{name: "ignored", code: "RETIRE-HELD-UNCOMMITTED", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, ".gitignore", recordPath+"\n")
		}},
		{name: "embed", code: "RETIRE-HELD-ASSET-LINK", prepare: func(t *testing.T, root string) {
			writeCleanupFile(t, root, "docs/guide.md", "<img src='../"+recordPath+"'>\n")
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			root := retireStandaloneFixture(t)
			if row.prepare != nil {
				row.prepare(t, root)
			}
			commitCleanupFixture(t, root)
			if row.afterCommit != nil {
				row.afterCommit(t, root)
			}
			before := retireTreeBytes(t, root)
			for _, mode := range []string{"--dry-run", "--commit"} {
				result, exit, output := runRetireCLI(t, root, "json", "retire", mode)
				var holds []string
				for _, finding := range result.Findings {
					if strings.HasPrefix(finding.Code, "RETIRE-HELD-") && slices.Contains(finding.AffectedIDs, "REQ-901") {
						holds = append(holds, finding.Code)
					}
				}
				if exit != 1 || !slices.Equal(holds, []string{row.code}) || len(result.Changes) != 0 {
					t.Fatalf("%s: holds %v: %s", mode, holds, output)
				}
				summary := retireFindingsFor(result, "RETIRE-SUMMARY", "")
				if len(summary) != 1 || !slices.Contains(summary[0].Evidence, "eligible_candidates=0") || !slices.Contains(summary[0].Evidence, "held_candidates=1") {
					t.Errorf("all-held run lost counts: %s", output)
				}
			}
			requireSameTree(t, "held", before, retireTreeBytes(t, root))
		})
	}
}

func TestRetireStandaloneNeverEscapesParentOwnership(t *testing.T) {
	for _, row := range []struct{ name, folder, parent, inputFolder string }{
		{"missing parent", "legacy", "UR-005", ""},
		{"invalid parent", "legacy", "unknown", ""},
		{"list parent", "legacy", "[UR-005]", ""},
		{"active parent", "legacy", "UR-005", "user-requests/UR-005"},
		{"misplaced member", "legacy", "UR-0005", "archive/UR-005"},
		{"physical parent", "UR-005", "", "archive/UR-005"},
		{"missing input", "UR-005", "", ""},
		{"lowercase missing input", "ur-005", "", ""},
		{"mixed case legacy missing input", "user-requests/uR-0005", "", ""},
		{"nested missing input", "legacy/UR-005", "", ""},
		{"legacy parent", "user-requests/UR-005", "", "archive/user-requests/UR-005"},
		{"nonstandard parent folder", "legacy/old", "", "archive/legacy/old"},
		{"held standalone", "hold", "", ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			installRetireClock(t)
			root := cleanupRepository(t)
			writeCleanupFile(t, root, retireAreaMapPath, retireAreaMapText)
			writeCleanupFile(t, root, "do-work/archive/"+row.folder+"/REQ-901-old.md", retireRequest("REQ-901", "completed", row.parent, retireOldTime, retireAlphaPrime, ""))
			if row.inputFolder != "" {
				writeCleanupFile(t, root, "do-work/"+row.inputFolder+"/input.md", retireInput("UR-005"))
			}
			commitCleanupFixture(t, root)
			before := retireTreeBytes(t, root)
			result, exit, output := runRetireCLI(t, root, "json", "retire", "--commit")
			if exit != 1 || len(result.Changes) != 0 || len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "")) != 0 {
				t.Fatalf("parent escaped: %s", output)
			}
			summary := retireFindingsFor(result, "RETIRE-SUMMARY", "")
			if len(summary) != 1 || !slices.Contains(summary[0].Evidence, "work_items=1") {
				t.Errorf("lost held member count: %s", output)
			}
			requireSameTree(t, "parent hold", before, retireTreeBytes(t, root))
		})
	}
}

// Both directory spellings claim ownership even when one has no input.md.
func TestRetireAmbiguousParentDirectoryWithoutInput(t *testing.T) {
	root := retireBaseFixture(t)
	if err := os.Mkdir(filepath.Join(root, "do-work/archive/UR-0001"), 0755); err != nil {
		t.Fatal(err)
	}
	commitCleanupFixture(t, root)
	result, _, output := runRetireCLI(t, root, "json", "retire")
	if len(retireFindingsFor(result, "RETIRE-ELIGIBLE", "")) != 0 || len(retireFindingsFor(result, "RETIRE-HELD-UR-RECORD", "UR-001")) != 1 {
		t.Fatalf("ambiguous parent eligible: %s", output)
	}
}

func TestRetireMixedSummaryKeepsCandidateKinds(t *testing.T) {
	root := retireBaseFixture(t)
	writeCleanupFile(t, root, "do-work/archive/UR-001/REQ-002-x.md", retireRequest("REQ-002", "completed", "UR-001", retireOldTime, retireBetaPrime, ""))
	if err := os.Remove(filepath.Join(root, "do-work/archive/UR-001/REQ-001-x.md")); err != nil {
		t.Fatal(err)
	}
	writeCleanupFile(t, root, "do-work/archive/legacy/REQ-001-x.md", retireRequest("REQ-001", "completed", "", retireOldTime, retireBetaPrime, ""))
	writeCleanupFile(t, root, "do-work/archive/hold/UR-003/input.md", retireInput("UR-003"))
	writeCleanupFile(t, root, "do-work/archive/hold/UR-003/REQ-003-x.md", retireRequest("REQ-003", "completed", "UR-003", retireOldTime, retireAlphaPrime, ""))
	commitCleanupFixture(t, root)
	result, _, output := runRetireCLI(t, root, "json", "retire")
	steps := retireFindingsFor(result, "RETIRE-NEXT-STEP", "")
	if len(steps) != 1 || !slices.Contains(steps[0].Evidence, "requests_touched=2") || !slices.Contains(steps[0].Evidence, "only_hold=2") {
		t.Fatalf("REQ/UR suffixes collided: %s", output)
	}
	summary := retireFindingsFor(result, "RETIRE-SUMMARY", "")
	for _, value := range []string{"parent_groups=2", "standalone_candidates=1", "work_items=3", "eligible_candidates=0", "held_candidates=3"} {
		if len(summary) != 1 || !slices.Contains(summary[0].Evidence, value) {
			t.Errorf("missing summary %s: %s", value, output)
		}
	}
}

func TestRetireStandaloneTransactionGuards(t *testing.T) {
	for _, mode := range []string{"rollback", "stale ownership", "dirty document", "staged unrelated"} {
		t.Run(mode, func(t *testing.T) {
			root := retireStandaloneFixture(t)
			const recordPath = "do-work/archive/legacy/REQ-901-old.md"
			writeCleanupFile(t, root, "do-work/archive/legacy/REQ-902-old.md", retireRequest("REQ-902", "completed", "", retireOldTime, retireAlphaPrime, ""))
			writeCleanupFile(t, root, "docs/guide.md", "[old](../"+recordPath+")\n")
			commitCleanupFixture(t, root)
			wantCode := "RETIRE-TRANSACTION-FAILED"
			deleteCalls := 0
			switch mode {
			case "rollback":
				beforeRetireDelete = func(name string) error {
					deleteCalls++
					if deleteCalls == 2 {
						return errors.New("injected second standalone deletion failure")
					}
					return nil
				}
			case "stale ownership":
				wantCode = "RETIRE-PLAN-CHANGED"
				afterRetirePlan = func() {
					// A newly discovered parent folder makes the previously standalone
					// record a physical member without changing the deletion target bytes.
					writeCleanupFile(t, root, "do-work/archive/legacy/input.md", retireInput("UR-005"))
				}
			case "dirty document":
				writeCleanupFile(t, root, "docs/guide.md", "[old](../"+recordPath+")\nlocal note\n")
			case "staged unrelated":
				writeCleanupFile(t, root, "local.txt", "keep staged\n")
				runCleanupGit(t, root, "add", "local.txt")
			}
			t.Cleanup(func() { beforeRetireDelete = nil; afterRetirePlan = nil })
			before := retireTreeBytes(t, root)
			head := runCleanupGit(t, root, "rev-parse", "HEAD")
			indexBefore := runCleanupGit(t, root, "diff", "--cached")
			result, exit, output := runRetireCLI(t, root, "json", "retire", "--commit")
			if exit == 0 || len(retireFindingsFor(result, wantCode, "")) != 1 {
				t.Fatalf("missing %s: %s", wantCode, output)
			}
			if mode == "rollback" && deleteCalls != 2 {
				t.Fatalf("rollback did not follow one completed deletion: %d", deleteCalls)
			}
			after := retireTreeBytes(t, root)
			if mode == "stale ownership" {
				delete(after, "do-work/archive/legacy/input.md")
			}
			requireSameTree(t, mode, before, after)
			if runCleanupGit(t, root, "rev-parse", "HEAD") != head || runCleanupGit(t, root, "diff", "--cached") != indexBefore {
				t.Fatal("refusal changed HEAD or staged content")
			}
		})
	}
}

func TestRetireMixedAliasesPreservePhysicalPaths(t *testing.T) {
	root := retireStandaloneFixture(t)
	const parentPath = "do-work/archive/UR-0005"
	writeCleanupFile(t, root, parentPath+"/input.md", retireInput("UR-005"))
	writeCleanupFile(t, root, parentPath+"/REQ-0002-old.md", retireRequest("REQ-002", "completed", "UR-5", retireOldTime, retireAlphaPrime, ""))
	writeCleanupFile(t, root, "do-work/archive/legacy/evidence.md", "retained sibling\n")
	writeCleanupFile(t, root, "consumer.txt", "do-work/archive/legacy/REQ-901-old.md\n")
	commitCleanupFixture(t, root)
	// Untracked and ignored siblings must not enter the standalone inventory.
	writeCleanupFile(t, root, "do-work/archive/legacy/scratch.txt", "keep untracked\n")
	result, _, output := runRetireCLI(t, root, "json", "retire", "--commit")
	if len(retireFindingsFor(result, "RETIRE-COMMITTED", "")) != 1 {
		t.Fatalf("mixed commit failed: %s", output)
	}
	if len(retireFindingsFor(result, "RETIRE-WARN-CODE-REFERENCE", "REQ-901")) != 1 {
		t.Errorf("standalone code reference warning missing: %s", output)
	}
	if !pathAbsent(t, root, parentPath) || !pathAbsent(t, root, "do-work/archive/legacy/REQ-901-old.md") {
		t.Fatal("mixed candidates not deleted")
	}
	contents, err := os.ReadFile(filepath.Join(root, retiredListPath))
	if err != nil {
		t.Fatal(err)
	}
	records := repositorymodel.ParseRetiredRecords(string(contents))
	if records.HighestRequestNumber() != 901 || records.HighestUserRequestNumber() != 5 {
		t.Fatalf("retired ID maxima lost: %v", records.IDKeys())
	}
	if lookup, found := records.Lookup("UR-005"); !found || lookup.Path != parentPath+"/" {
		t.Fatalf("canonical identity replaced physical path: %+v", lookup)
	}
	for _, name := range []string{"evidence.md", "scratch.txt"} {
		if pathAbsent(t, root, "do-work/archive/legacy/"+name) {
			t.Errorf("deleted sibling %s", name)
		}
	}
}
