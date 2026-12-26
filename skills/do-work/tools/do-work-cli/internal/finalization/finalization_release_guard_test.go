package finalization

import (
	"strings"
	"testing"
)

// seedMaintainerSuite makes the fixture repository a maintainer checkout: a module
// declaration and the core module's own VERSION, which is what makes the checkout a
// maintainer suite. The second module carries no VERSION of its own and rides the
// core's, exactly like the board package.
func seedMaintainerSuite(t *testing.T, repositoryRoot string) {
	t.Helper()
	writeFinalizationFile(t, repositoryRoot, "suite/modules.tsv", "source\tdestination\nskills/do-work\t.claude/skills/do-work\nskills/do-work-board\t.claude/skills/do-work-board\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work-board/SKILL.md", "# board\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/VERSION", "1.0.0\n")
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/CHANGELOG.md", "# Changelog\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed maintainer suite")
}

func commitTouching(t *testing.T, repositoryRoot string, paths ...string) string {
	t.Helper()
	for _, path := range paths {
		content := "changed by " + path + "\n"
		if path == "suite/modules.tsv" {
			// The declaration must stay readable: an unreadable one fails closed as
			// RELEASE-SHIPPED-CHANGE-UNVERIFIABLE, which is not what this case tests.
			content = "source\tdestination\nskills/do-work\t.claude/skills/do-work\nskills/do-work-board\t.claude/skills/do-work-board\nskills/do-work-extra\t.claude/skills/do-work-extra\n"
		}
		writeFinalizationFile(t, repositoryRoot, path, content)
	}
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "implementation")
	return strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
}

// The failure this pins: four versions (0.305.17, .21, .22, .23) were released for
// commits that changed only _dev/tests, and nothing refused them.
func TestReleaseRefusedWhenTheImplementationShipsNothing(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedMaintainerSuite(t, repositoryRoot)

	cases := []struct {
		name    string
		paths   []string
		refused bool
	}{
		{"maintainer-only test change", []string{"_dev/tests/some-probe.sh"}, true},
		{"release metadata alone is not a shipped change", []string{"skills/do-work/VERSION", "skills/do-work/CHANGELOG.md"}, true},
		{"a shipped action file", []string{"_dev/tests/some-probe.sh", "skills/do-work/actions/work.md"}, false},
		{"the suite declaration", []string{"suite/modules.tsv"}, false},
		// The failure this pins: REQ-625 changed only the board package, which is
		// declared but carries no VERSION, and the guard refused the release.
		{"a declared module without its own VERSION", []string{"skills/do-work-board/tools/queue-kanban/verify.go"}, false},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			hash := commitTouching(t, repositoryRoot, testCase.paths...)
			err := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: hash})
			if testCase.refused && (err == nil || !strings.Contains(err.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE")) {
				t.Fatalf("expected RELEASE-WITHOUT-SHIPPED-CHANGE, got %v", err)
			}
			if !testCase.refused && err != nil {
				t.Fatalf("shipped change refused: %v", err)
			}
		})
	}
}

// Display-quoted or whitespace-trimmed Git paths can refuse shipped files or
// mistake an outside-root filename for a shipped one.
func TestReleaseGuardPreservesExactSuppliedCommitPaths(t *testing.T) {
	for _, testCase := range []struct {
		name, path     string
		initial, merge bool
		refused        bool
	}{
		{name: "ordinary", path: "skills/do-work/docs/plain.md"},
		{name: "unicode", path: "skills/do-work/docs/café.md"},
		{name: "tab", path: "skills/do-work/docs/tab\tname.md"},
		{name: "newline", path: "skills/do-work/docs/line\nbreak.md"},
		{name: "quote", path: "skills/do-work/docs/quote\"name.md"},
		{name: "leaf spaces", path: "skills/do-work/docs/ edge.md "},
		{name: "leading path space", path: " skills/do-work/docs/not-shipped.md", refused: true},
		{name: "initial commit", path: "skills/do-work/docs/root\nchange.md", initial: true},
		{name: "merge commit", path: "skills/do-work/docs/merged\tchange.md", merge: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot := newFinalizationRepository(t)
			runFinalizationGit(t, repositoryRoot, "config", "core.quotePath", "true")
			if !testCase.initial {
				seedMaintainerSuite(t, repositoryRoot)
			}
			if testCase.merge {
				runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-b", "shipped-change")
			}
			writeFinalizationFile(t, repositoryRoot, testCase.path, "shipped content\n")
			runFinalizationGit(t, repositoryRoot, "add", "--", testCase.path)
			runFinalizationGit(t, repositoryRoot, "commit", "-qm", "special filename")
			hash := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
			if testCase.initial {
				// Topology belongs to HEAD, while this initial implementation must
				// contain only the special path so metadata cannot make it pass.
				seedMaintainerSuite(t, repositoryRoot)
			}
			if testCase.merge {
				runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-")
				commitTouching(t, repositoryRoot, "_dev/tests/main-only.md")
				runFinalizationGit(t, repositoryRoot, "merge", "-q", "--no-ff", "-m", "merge shipped change", "shipped-change")
				hash = strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
			}
			manifest := Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: hash}
			paths, err := implementationPathsForRelease(repositoryRoot, manifest)
			if err != nil {
				t.Fatal(err)
			}
			if len(paths) != 1 || paths[0] != testCase.path {
				t.Errorf("implementation paths = %q, want [%q]", paths, testCase.path)
			}
			err = releaseShippedChangeError(repositoryRoot, manifest)
			if testCase.refused {
				if err == nil || !strings.Contains(err.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
					t.Fatalf("outside-root path: expected release refusal, got %v", err)
				}
			} else if err != nil {
				t.Fatalf("shipped path %q refused: %v", testCase.path, err)
			}
		})
	}
}

// A merge is judged by what it brought in (its first-parent diff), not by the union
// across both parents, which would credit the merge with main's own shipped changes.
func TestReleaseGuardReadsAMergeByItsFirstParent(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedMaintainerSuite(t, repositoryRoot)
	base := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	commitTouching(t, repositoryRoot, "skills/do-work/actions/shipped-on-main.md")
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-b", "maintainer-only", base)
	commitTouching(t, repositoryRoot, "_dev/tests/branch-probe.sh")
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-")
	runFinalizationGit(t, repositoryRoot, "merge", "-q", "--no-ff", "-m", "merge maintainer-only", "maintainer-only")
	merge := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))

	err := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: merge})
	if err == nil || !strings.Contains(err.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
		t.Fatalf("a merge bringing in only _dev/tests was accepted as a release: %v", err)
	}
}

func TestReleaseGuardUsesCommitPathsUnderPrimaryCommitProvenance(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedMaintainerSuite(t, repositoryRoot)
	refused := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenancePrimaryCommit, CommitPaths: []string{"do-work/archive/REQ-1.md", "skills/do-work/VERSION"}})
	if refused == nil || !strings.Contains(refused.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
		t.Fatalf("record plus metadata accepted as a release: %v", refused)
	}
	writeFinalizationFile(t, repositoryRoot, "skills/do-work/actions/work.md", "shipped implementation\n")
	if err := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenancePrimaryCommit, CommitPaths: []string{"do-work/archive/REQ-1.md", "skills/do-work/actions/work.md"}}); err != nil {
		t.Fatalf("shipped change refused: %v", err)
	}
}

// A consumer project declares no modules; its releases are its own package's and the
// guard must stay out of the way.
func TestReleaseGuardIgnoresARepositoryWithoutAModuleDeclaration(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	hash := commitTouching(t, repositoryRoot, "src/app.js")
	if err := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: hash}); err != nil {
		t.Fatalf("consumer release refused: %v", err)
	}
}

// mergeBranchTouching commits the paths on a new branch cut from HEAD and merges it
// back with --no-ff, the way an integrator lands a REQ. It returns the merge and the
// merged branch's tip.
func mergeBranchTouching(t *testing.T, repositoryRoot, branch string, paths ...string) (merge, branchTip string) {
	t.Helper()
	mainBranch := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "--abbrev-ref", "HEAD"))
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-b", branch)
	branchTip = commitTouching(t, repositoryRoot, paths...)
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", mainBranch)
	runFinalizationGit(t, repositoryRoot, "merge", "-q", "--no-ff", "-m", "merge "+branch, branch)
	return strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")), branchTip
}

// The failure this pins: REQ-782 reached main in two merges. The first merge
// 9ccc9ef5 carried every shipped change and the re-merge c366ea2c added only a
// _dev/ test, so the guard refused the last merge and the integrator had to archive
// 9ccc9ef5 instead of the revision the heavy lanes verified. Each listed merge is
// read by its own first-parent diff, so other work between the merges never counts.
func TestReleaseGuardCountsEveryListedMergeOfTheRequest(t *testing.T) {
	for _, testCase := range []struct {
		name                         string
		firstMerge, between, lastAdd string
		listEarlier, refused         bool
	}{
		{name: "shipped-first-merge-then-maintainer-only", firstMerge: "skills/do-work/actions/first-merge.md", between: "_dev/tests/other-work.md", lastAdd: "_dev/tests/last-merge.sh", listEarlier: true},
		{name: "all-merges-maintainer-only", firstMerge: "_dev/tests/first-merge.sh", between: "_dev/tests/other-work.md", lastAdd: "_dev/tests/last-merge.sh", listEarlier: true, refused: true},
		{name: "other-work-shipped-between-merges", firstMerge: "_dev/tests/first-merge.sh", between: "skills/do-work/actions/other-work.md", lastAdd: "_dev/tests/last-merge.sh", listEarlier: true, refused: true},
		{name: "single-merge-unchanged", firstMerge: "skills/do-work/actions/first-merge.md", between: "_dev/tests/other-work.md", lastAdd: "_dev/tests/last-merge.sh", refused: true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot := newFinalizationRepository(t)
			seedMaintainerSuite(t, repositoryRoot)
			firstMerge, _ := mergeBranchTouching(t, repositoryRoot, "req-first", testCase.firstMerge)
			commitTouching(t, repositoryRoot, testCase.between)
			lastMerge, _ := mergeBranchTouching(t, repositoryRoot, "req-again", testCase.lastAdd)

			manifest := Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: lastMerge}
			if testCase.listEarlier {
				manifest.EarlierMergeHashes = []string{firstMerge}
			}
			err := releaseShippedChangeError(repositoryRoot, manifest)
			if !testCase.refused {
				if err != nil {
					t.Fatalf("the REQ's first merge shipped a change, but the release was refused: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
				t.Fatalf("expected RELEASE-WITHOUT-SHIPPED-CHANGE, got %v", err)
			}
			// D-06: the refusal is where an integrator with a twice-merged REQ looks.
			if !strings.Contains(err.Error(), "earlier_merge_hashes") {
				t.Fatalf("refusal does not name earlier_merge_hashes: %v", err)
			}
		})
	}
}

// The failure this pins: an earlier-merge list is a judged input, so without a
// topology check an integrator could credit a REQ with a side-branch commit or an
// unrelated commit and pass a maintainer-only release (REQ-782's re-merge is the
// case the field exists for; its first merge 9ccc9ef5 sits on c366ea2c's
// first-parent line).
func TestFinalizationManifestRefusesAnEarlierMergeOffTheFirstParentLine(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "seed.txt", "seed\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	mainBranch := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "--abbrev-ref", "HEAD"))
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-b", "never-merged")
	unreachable := commitTouching(t, repositoryRoot, "src/never-merged.txt")
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", mainBranch)
	firstMerge, sideTip := mergeBranchTouching(t, repositoryRoot, "req-first", "src/first.txt")
	commitTouching(t, repositoryRoot, "src/other-work.txt")
	lastMerge, _ := mergeBranchTouching(t, repositoryRoot, "req-again", "src/again.txt")

	valid := func() Manifest {
		return Manifest{
			RequestID: "REQ-701", RequestPath: "do-work/working/REQ-701.md", WriterLabel: "writer", Transition: "complete",
			TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: strings.Repeat("a", 64),
			ExpectedCheckpointSHA256: strings.Repeat("b", 64), CommitPaths: []string{"seed.txt"}, CommitMessage: "fixture",
			ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: lastMerge,
		}
	}
	accepted := valid()
	accepted.EarlierMergeHashes = []string{firstMerge}
	if err := validateManifest(repositoryRoot, accepted); err != nil {
		t.Fatalf("an earlier merge on the first-parent line was refused: %v", err)
	}

	for _, testCase := range []struct {
		name       string
		earlier    []string
		primary    bool
		wantReason string
	}{
		{name: "merged side-branch commit", earlier: []string{sideTip}},
		{name: "commit not reachable from implementation_hash", earlier: []string{unreachable}},
		{name: "same commit as implementation_hash", earlier: []string{lastMerge[:12]}},
		{name: "duplicate entry", earlier: []string{firstMerge, firstMerge[:9]}},
		{name: "non-hex entry", earlier: []string{"not-a-hash"}},
		{name: "primary_commit provenance", earlier: []string{firstMerge}, primary: true},
		// Review M2 of REQ-784: no test reached the unresolved-commit branch.
		{name: "valid-hex entry that names no commit", earlier: []string{strings.Repeat("deadbeef", 5)}, wantReason: "does not resolve to a commit"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			manifest := valid()
			manifest.EarlierMergeHashes = testCase.earlier
			if testCase.primary {
				manifest.ProvenanceMode = ProvenancePrimaryCommit
				manifest.ImplementationHash = ""
			}
			err := validateManifest(repositoryRoot, manifest)
			if err == nil || !strings.Contains(err.Error(), "earlier_merge_hashes") {
				t.Fatalf("expected a refusal naming earlier_merge_hashes, got %v", err)
			}
			if !strings.Contains(err.Error(), testCase.wantReason) {
				t.Fatalf("expected the refusal reason %q, got %v", testCase.wantReason, err)
			}
		})
	}
}

// Pins review M2 of REQ-784: the metadata rule was tested for one commit, never
// for a listed earlier merge. A version-only package.json edit in the earlier
// merge is release metadata.
func TestReleaseGuardRefusesAnEarlierMergeThatChangesOnlyReleaseMetadata(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	seedMaintainerSuite(t, repositoryRoot)
	path := "skills/do-work/package.json"
	writeFinalizationFile(t, repositoryRoot, path, `{"name":"demo","version":"1.0.0","dependencies":{"dep":"1.0.0"}}`)
	runFinalizationGit(t, repositoryRoot, "add", path)
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed package.json")
	mainBranch := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "--abbrev-ref", "HEAD"))
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", "-b", "req-first")
	writeFinalizationFile(t, repositoryRoot, path, `{"name":"demo","version":"1.0.1","dependencies":{"dep":"1.0.0"}}`)
	runFinalizationGit(t, repositoryRoot, "commit", "-qam", "edit package.json")
	runFinalizationGit(t, repositoryRoot, "checkout", "-q", mainBranch)
	runFinalizationGit(t, repositoryRoot, "merge", "-q", "--no-ff", "-m", "merge req-first", "req-first")
	firstMerge := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	lastMerge, _ := mergeBranchTouching(t, repositoryRoot, "req-again", "_dev/tests/last-merge.sh")

	err := releaseShippedChangeError(repositoryRoot, Manifest{ProvenanceMode: ProvenanceSuppliedCommit, ImplementationHash: lastMerge, EarlierMergeHashes: []string{firstMerge}})
	if err == nil || !strings.Contains(err.Error(), "RELEASE-WITHOUT-SHIPPED-CHANGE") {
		t.Fatalf("expected RELEASE-WITHOUT-SHIPPED-CHANGE, got %v", err)
	}
}
