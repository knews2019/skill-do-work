package cleanup

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestDocumentationLinkRewritePreservesAnchorAndBareMention(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "docs/prime.md", "[lesson](../do-work/queue/REQ-106-done.md#lessons) and REQ-106-done.md\n")
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-106-done.md", cleanupRequest("REQ-106", "done", ""))
	commitCleanupFixture(t, repositoryRoot)
	plan := CleanupPlan{RepositoryRoot: repositoryRoot, Groups: []OperationGroup{{Code: "move", Operations: []CleanupOperation{{Kind: OperationMove, SourcePath: "do-work/queue/REQ-106-done.md", DestinationPath: "do-work/archive/REQ-106-done.md"}}}}}
	EnrichDocumentationLinks(context.Background(), &plan)
	if len(plan.Groups[0].Operations) != 2 || plan.Groups[0].Operations[1].Kind != OperationRewriteLinks {
		t.Fatalf("link operation missing: %#v", plan.Groups[0].Operations)
	}
	result := ApplyPlan(context.Background(), plan, ApplyOptions{})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %s; findings = %#v", result.Outcome, result.Findings)
	}
	updated, readError := os.ReadFile(filepath.Join(repositoryRoot, "docs/prime.md"))
	if readError != nil {
		t.Fatal(readError)
	}
	if string(updated) != "[lesson](../do-work/archive/REQ-106-done.md#lessons) and REQ-106-done.md\n" {
		t.Fatalf("rewritten doc = %q", updated)
	}
}

// Pins the gap behind the UR-201 and UR-202 closures that broke 6 lesson links (fixed by
// hand in a9c03529 and 7b8c388b): shipped satellites link records by first-party blob URL,
// and cleanup's relative-only link pass left those URLs naming the old path.
func TestDocumentationLinkRewriteRepointsBlobURL(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	runCleanupGit(t, repositoryRoot, "remote", "add", "origin", "git@github.com:example-owner/example-repo.git")
	blobPrefix := "https://github.com/example-owner/example-repo/blob/main/"
	writeCleanupFile(t, repositoryRoot, "skills/x/lessons-x.md", "[lesson]("+blobPrefix+"do-work/queue/REQ-106-done.md#lessons-learned)\n")
	writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-106-done.md", cleanupRequest("REQ-106", "done", ""))
	commitCleanupFixture(t, repositoryRoot)
	plan := CleanupPlan{RepositoryRoot: repositoryRoot, Groups: []OperationGroup{{Code: "move", Operations: []CleanupOperation{{Kind: OperationMove, SourcePath: "do-work/queue/REQ-106-done.md", DestinationPath: "do-work/archive/REQ-106-done.md"}}}}}
	EnrichDocumentationLinks(context.Background(), &plan)
	if len(plan.Groups[0].Operations) != 2 || plan.Groups[0].Operations[1].Kind != OperationRewriteLinks {
		t.Fatalf("blob-URL link operation missing: %#v", plan.Groups[0].Operations)
	}
	result := ApplyPlan(context.Background(), plan, ApplyOptions{})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %s; findings = %#v", result.Outcome, result.Findings)
	}
	updated, readError := os.ReadFile(filepath.Join(repositoryRoot, "skills/x/lessons-x.md"))
	if readError != nil {
		t.Fatal(readError)
	}
	if want := "[lesson](" + blobPrefix + "do-work/archive/REQ-106-done.md#lessons-learned)\n"; string(updated) != want {
		t.Fatalf("rewritten doc = %q, want %q", updated, want)
	}
}

func TestDocumentationRewritesComposeTwoMovesOnce(t *testing.T) {
	testCases := []struct {
		name            string
		dirtySource     string
		wantOutcome     resultmodel.CommandOutcome
		wantDocument    string
		wantFirstMoved  bool
		wantSecondMoved bool
	}{
		{
			name:            "first owner refused",
			dirtySource:     "do-work/queue/REQ-207.md",
			wantOutcome:     resultmodel.OutcomeFindings,
			wantDocument:    "[one](../do-work/queue/REQ-207.md#anchor) [two](../do-work/archive/REQ-208.md) and REQ-208.md\n",
			wantSecondMoved: true,
		},
		{
			name:           "second owner refused",
			dirtySource:    "do-work/queue/REQ-208.md",
			wantOutcome:    resultmodel.OutcomeFindings,
			wantDocument:   "[one](../do-work/archive/REQ-207.md#anchor) [two](../do-work/queue/REQ-208.md) and REQ-208.md\n",
			wantFirstMoved: true,
		},
		{
			name:            "all safe rewrites compose",
			wantOutcome:     resultmodel.OutcomeSuccess,
			wantDocument:    "[one](../do-work/archive/REQ-207.md#anchor) [two](../do-work/archive/REQ-208.md) and REQ-208.md\n",
			wantFirstMoved:  true,
			wantSecondMoved: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot := cleanupRepository(t)
			writeCleanupFile(t, repositoryRoot, "docs/prime.md", "[one](../do-work/queue/REQ-207.md#anchor) [two](../do-work/queue/REQ-208.md) and REQ-208.md\n")
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-207.md", cleanupRequest("REQ-207", "done", ""))
			writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-208.md", cleanupRequest("REQ-208", "done", ""))
			commitCleanupFixture(t, repositoryRoot)
			plan := CleanupPlan{RepositoryRoot: repositoryRoot, Groups: []OperationGroup{
				{Code: "one", Operations: []CleanupOperation{{Kind: OperationMove, SourcePath: "do-work/queue/REQ-207.md", DestinationPath: "do-work/archive/REQ-207.md"}}},
				{Code: "two", Operations: []CleanupOperation{{Kind: OperationMove, SourcePath: "do-work/queue/REQ-208.md", DestinationPath: "do-work/archive/REQ-208.md"}}},
			}}
			EnrichDocumentationLinks(context.Background(), &plan)
			if testCase.dirtySource != "" {
				writeCleanupFile(t, repositoryRoot, testCase.dirtySource, cleanupRequest(filepath.Base(testCase.dirtySource)[:7], "done", "")+"user edit\n")
			}

			result := ApplyPlan(context.Background(), plan, ApplyOptions{})
			if result.Outcome != testCase.wantOutcome {
				t.Fatalf("outcome = %s, want %s; findings = %#v", result.Outcome, testCase.wantOutcome, result.Findings)
			}
			documentBytes, readError := os.ReadFile(filepath.Join(repositoryRoot, "docs/prime.md"))
			if readError != nil {
				t.Fatal(readError)
			}
			if string(documentBytes) != testCase.wantDocument {
				t.Fatalf("document = %q, want %q", documentBytes, testCase.wantDocument)
			}
			assertCleanupMoveState(t, repositoryRoot, "REQ-207.md", testCase.wantFirstMoved)
			assertCleanupMoveState(t, repositoryRoot, "REQ-208.md", testCase.wantSecondMoved)
		})
	}
}

func assertCleanupMoveState(t *testing.T, repositoryRoot, baseName string, wantMoved bool) {
	t.Helper()
	sourcePath := filepath.Join(repositoryRoot, "do-work", "queue", baseName)
	destinationPath := filepath.Join(repositoryRoot, "do-work", "archive", baseName)
	_, sourceError := os.Stat(sourcePath)
	_, destinationError := os.Stat(destinationPath)
	if wantMoved {
		if !os.IsNotExist(sourceError) || destinationError != nil {
			t.Fatalf("%s move state: source error=%v destination error=%v", baseName, sourceError, destinationError)
		}
		return
	}
	if sourceError != nil || !os.IsNotExist(destinationError) {
		t.Fatalf("%s retained state: source error=%v destination error=%v", baseName, sourceError, destinationError)
	}
}

func TestBlankedRestorationRequiresExactConsentAndUsesGitHistory(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	relativePath := "do-work/archive/REQ-107-done.md"
	writeCleanupFile(t, repositoryRoot, relativePath, cleanupRequest("REQ-107", "completed", ""))
	commitCleanupFixture(t, repositoryRoot)
	if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	commitCleanupFixture(t, repositoryRoot)
	plan := CleanupPlan{RepositoryRoot: repositoryRoot}
	AddBlankedRepairs(context.Background(), &plan, nil)
	if len(plan.Groups) != 0 || len(plan.Findings) != 1 || plan.Findings[0].Code != "BLANKED-RECORD-REQUIRES-CONSENT" {
		t.Fatalf("default blank result = %#v", plan)
	}
	plan = CleanupPlan{RepositoryRoot: repositoryRoot}
	AddBlankedRepairs(context.Background(), &plan, []string{relativePath})
	if len(plan.Groups) != 1 || len(plan.Groups[0].Operations[0].Contents) == 0 {
		t.Fatalf("approved restore plan = %#v", plan)
	}
	if strings.Contains(string(plan.Groups[0].Operations[0].Contents), "commit:") {
		t.Fatal("restore fabricated commit provenance when the blanking commit recorded none")
	}
}

// Pins the consumer report where 49 evidence files under archived UR assets/
// folders came back as BLANKED-RECORD-UNRECOVERABLE and cleanup exited 1:
// an assets/REQ-*.md file is evidence without frontmatter, not a record.
// A blanked sibling record in the same UR folder must still be reported, so
// the skip cannot widen to the UR folder without failing here.
func TestBlankedScanSkipsEvidenceFilesInAssetsFolders(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	blankedSibling := "do-work/archive/UR-001/REQ-002-done.md"
	writeCleanupFile(t, repositoryRoot, "do-work/archive/UR-001/assets/REQ-001-evidence.md", "plain evidence text, no frontmatter\n")
	writeCleanupFile(t, repositoryRoot, blankedSibling, cleanupRequest("REQ-002", "completed", "UR-001"))
	commitCleanupFixture(t, repositoryRoot)
	if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(blankedSibling)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	commitCleanupFixture(t, repositoryRoot)
	plan := CleanupPlan{RepositoryRoot: repositoryRoot}
	AddBlankedRepairs(context.Background(), &plan, nil)
	if len(plan.Groups) != 0 || len(plan.Findings) != 1 || plan.Findings[0].Code != "BLANKED-RECORD-REQUIRES-CONSENT" ||
		len(plan.Findings[0].AffectedPaths) != 1 || plan.Findings[0].AffectedPaths[0] != blankedSibling {
		t.Fatalf("want one consent finding for %s and none for the assets evidence file: %#v", blankedSibling, plan)
	}
}

func TestMergedCleanBuilderWorktreeIsAutomaticButUnmergedNeedsExactConsent(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "README.md", "fixture\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-111-merged.md", cleanupRequest("REQ-111", "completed", ""))
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-112-unmerged.md", cleanupRequest("REQ-112", "completed", ""))
	commitCleanupFixture(t, repositoryRoot)
	mergedName := "worktree-agent-REQ-111-merged"
	mergedPath := filepath.Join(t.TempDir(), mergedName)
	runCleanupGit(t, repositoryRoot, "worktree", "add", "-q", "-b", mergedName, mergedPath)
	changes, findings := ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{})
	if len(findings) != 0 || len(changes) != 1 {
		t.Fatalf("merged cleanup changes=%#v findings=%#v", changes, findings)
	}
	if _, err := os.Stat(mergedPath); !os.IsNotExist(err) {
		t.Fatalf("merged worktree remains: %v", err)
	}

	unmergedName := "worktree-agent-REQ-112-unmerged"
	unmergedPath := filepath.Join(t.TempDir(), unmergedName)
	runCleanupGit(t, repositoryRoot, "worktree", "add", "-q", "-b", unmergedName, unmergedPath)
	writeCleanupFile(t, unmergedPath, "builder.txt", "unmerged\n")
	commitCleanupFixture(t, unmergedPath)
	changes, findings = ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{})
	if len(changes) != 0 || len(findings) != 1 || findings[0].Code != "WORKTREE-REQUIRES-CONSENT" {
		t.Fatalf("unmerged default changes=%#v findings=%#v", changes, findings)
	}
	if _, err := os.Stat(unmergedPath); err != nil {
		t.Fatalf("unmerged worktree was deleted: %v", err)
	}
	changes, findings = ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{DiscardNames: []string{unmergedName}})
	if len(findings) != 0 || len(changes) != 1 {
		t.Fatalf("explicit discard changes=%#v findings=%#v", changes, findings)
	}
	if _, err := os.Stat(unmergedPath); !os.IsNotExist(err) {
		t.Fatalf("discarded worktree remains: %v", err)
	}
}

func TestCleanupRetainsActiveOrAmbiguousBuilderRequests(t *testing.T) {
	testCases := []struct {
		name      string
		requestID string
		seed      func(*testing.T, string)
		wantState string
	}{
		{
			name:      "working request remains active",
			requestID: "REQ-114",
			seed: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, "do-work/working/REQ-114-active.md", cleanupRequest("REQ-114", "claimed", ""))
			},
			wantState: "working",
		},

		{
			name:      "request identity is ambiguous",
			requestID: "REQ-116",
			seed: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, "do-work/queue/REQ-116-one.md", cleanupRequest("REQ-116", "pending", ""))
				writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-116-two.md", cleanupRequest("REQ-116", "completed", ""))
			},
			wantState: "ambiguous",
		},
		{
			name:      "request identity is malformed",
			requestID: "REQ-117",
			seed: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-117-malformed.md", "not frontmatter\n")
			},
			wantState: "malformed",
		},
		{
			name:      "request identity is unreadable",
			requestID: "REQ-118",
			seed: func(t *testing.T, repositoryRoot string) {
				writeCleanupFile(t, repositoryRoot, "do-work/archive/target.md", cleanupRequest("REQ-118", "completed", ""))
				linkPath := filepath.Join(repositoryRoot, "do-work", "archive", "REQ-118-linked.md")
				if err := os.Symlink("target.md", linkPath); err != nil {
					t.Fatal(err)
				}
			},
			wantState: "unreadable",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			repositoryRoot := cleanupRepository(t)
			writeCleanupFile(t, repositoryRoot, "README.md", "fixture\n")
			testCase.seed(t, repositoryRoot)
			commitCleanupFixture(t, repositoryRoot)
			worktreeName := "worktree-agent-" + testCase.requestID + "-leftover"
			worktreePath := filepath.Join(t.TempDir(), worktreeName)
			runCleanupGit(t, repositoryRoot, "worktree", "add", "-q", "-b", worktreeName, worktreePath)

			changes, findings := ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{})
			if len(changes) != 0 || len(findings) != 1 || findings[0].Code != "WORKTREE-REQUIRES-CONSENT" {
				t.Fatalf("default cleanup changes=%#v findings=%#v", changes, findings)
			}
			if len(findings[0].AffectedIDs) != 1 || findings[0].AffectedIDs[0] != testCase.requestID {
				t.Fatalf("affected ids = %#v", findings[0].AffectedIDs)
			}
			if len(findings[0].Evidence) != 1 || !strings.Contains(findings[0].Evidence[0], "request_state="+testCase.wantState) {
				t.Fatalf("evidence = %#v", findings[0].Evidence)
			}
			if _, err := os.Stat(worktreePath); err != nil {
				t.Fatalf("worktree was removed without consent: %v", err)
			}
			if !strings.Contains(runCleanupGit(t, repositoryRoot, "branch", "--list", worktreeName), worktreeName) {
				t.Fatal("branch was removed without consent")
			}

			changes, findings = ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{DiscardNames: []string{worktreeName}})
			if len(findings) != 0 || len(changes) != 1 {
				t.Fatalf("explicit discard changes=%#v findings=%#v", changes, findings)
			}
			if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
				t.Fatalf("explicitly discarded worktree remains: %v", err)
			}
		})
	}
}

func TestDetachedAttributedWorktreeIsStillEnumerated(t *testing.T) {
	parsed := allWorktrees([]byte("worktree /repo\x00HEAD abc\x00branch refs/heads/main\x00\x00worktree /tmp/worktree-agent-REQ-113-detached\x00HEAD def\x00detached\x00\x00"))
	if len(parsed) != 2 || parsed[1].Name != "worktree-agent-REQ-113-detached" || parsed[1].Path != "/tmp/worktree-agent-REQ-113-detached" || !parsed[1].Detached {
		t.Fatalf("parsed worktrees = %#v", parsed)
	}
}

func TestBlankedRecoveryUsesRecordedImplementationHashAcrossAllLiveLayouts(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	relativePath := "do-work/queue/REQ-206-blanked.md"
	writeCleanupFile(t, repositoryRoot, relativePath, cleanupRequest("REQ-206", "completed", ""))
	commitCleanupFixture(t, repositoryRoot)
	implementationSHA := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	writeCleanupFile(t, repositoryRoot, relativePath, strings.ReplaceAll(cleanupRequest("REQ-206", "completed", ""), "Body", "Later parseable body"))
	commitCleanupFixture(t, repositoryRoot)
	recoverySourceSHA := runCleanupGit(t, repositoryRoot, "rev-parse", "HEAD")
	if implementationSHA == recoverySourceSHA {
		t.Fatal("fixture did not separate implementation and recovery-source commits")
	}
	if err := os.WriteFile(filepath.Join(repositoryRoot, filepath.FromSlash(relativePath)), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	runCleanupGit(t, repositoryRoot, "add", relativePath)
	runCleanupGit(t, repositoryRoot, "commit", "-q", "-m", "[REQ-206] record commit hash "+implementationSHA)
	recoveryEvidence, recoveryError := RecoverGitContent(context.Background(), repositoryRoot, relativePath)
	if recoveryError != nil {
		t.Fatalf("RecoverGitContent: %v", recoveryError)
	}
	if recoveryEvidence.SourceCommit != recoverySourceSHA || recoveryEvidence.ImplementationCommit != implementationSHA || !strings.Contains(string(recoveryEvidence.ContentBytes), "Later parseable body") {
		t.Fatalf("reusable recovery evidence = %#v", recoveryEvidence)
	}
	plan := CleanupPlan{RepositoryRoot: repositoryRoot}
	AddBlankedRepairs(context.Background(), &plan, []string{relativePath})
	if len(plan.Groups) != 1 {
		t.Fatalf("live blanked record was not recovered: %#v", plan)
	}
	recovered := string(plan.Groups[0].Operations[0].Contents)
	if !strings.Contains(recovered, "Later parseable body") || !strings.Contains(recovered, "commit: "+implementationSHA[:7]) {
		t.Fatalf("recovered content/provenance = %q", recovered)
	}
}

func TestWorktreeEnumerationHandlesNULNewlineDetachedAndAbsentConsent(t *testing.T) {
	repositoryRoot := cleanupRepository(t)
	writeCleanupFile(t, repositoryRoot, "README.md", "fixture\n")
	writeCleanupFile(t, repositoryRoot, "do-work/archive/REQ-209-detached.md", cleanupRequest("REQ-209", "completed", ""))
	commitCleanupFixture(t, repositoryRoot)
	detachedPath := filepath.Join(t.TempDir(), "worktree-agent-REQ-209-detached\nline")
	runCleanupGit(t, repositoryRoot, "worktree", "add", "-q", "--detach", detachedPath, "HEAD")
	changes, findings := ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{})
	if len(findings) != 0 || len(changes) != 1 {
		t.Fatalf("detached merged worktree changes=%#v findings=%#v", changes, findings)
	}
	if _, err := os.Stat(detachedPath); !os.IsNotExist(err) {
		t.Fatalf("detached merged worktree remains: %v", err)
	}
	changes, findings = ApplyWorktreeRepairs(context.Background(), repositoryRoot, WorktreeRepairOptions{DiscardNames: []string{"worktree-agent-REQ-999-absent"}})
	if len(changes) != 0 || len(findings) != 1 || findings[0].Code != "WORKTREE-DISCARD-NOT-FOUND" {
		t.Fatalf("absent discard changes=%#v findings=%#v", changes, findings)
	}
	_, findings = ApplyWorktreeRepairs(context.Background(), t.TempDir(), WorktreeRepairOptions{})
	if len(findings) != 1 || findings[0].Code != "WORKTREE-ENUMERATION-FAILED" {
		t.Fatalf("enumeration errors hidden: %#v", findings)
	}
}

func TestCleanupIncludesUnprefixedWorktreesAndContentMergedT3Branches(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "base", "original\n")
	writeCleanupFile(t, root, "do-work/CHECKPOINT.md", "# Fixture\n")
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")

	newTree := func(name string) string {
		path := filepath.Join(t.TempDir(), "linked")
		runCleanupGit(t, root, "worktree", "add", "-qb", name, path)
		return path
	}
	squashed := newTree("feature/squashed")
	writeCleanupFile(t, squashed, "shipped", "delivered\n")
	commitCleanupFixture(t, squashed)
	runCleanupGit(t, root, "branch", "t3/no-checkout", "feature/squashed")
	runCleanupGit(t, root, "config", "branch.t3/no-checkout.description", "temporary lane")
	runCleanupGit(t, root, "branch", "personal/keep")
	runCleanupGit(t, root, "branch", "worktree-agent-REQ-115-orphan")
	runCleanupGit(t, root, "merge", "--squash", "feature/squashed")
	runCleanupGit(t, root, "commit", "-qm", "squash delivery")
	writeCleanupFile(t, root, "later", "main advanced\n")
	commitCleanupFixture(t, root)

	detached := filepath.Join(t.TempDir(), "detached")
	runCleanupGit(t, root, "worktree", "add", "-q", "--detach", detached)
	ignored := newTree("t3/local-files")
	writeCleanupFile(t, root, ".git/info/exclude", "local.env\n")
	writeCleanupFile(t, ignored, "local.env", "local settings")
	missing := newTree("feature/vanished")
	if err := os.RemoveAll(missing); err != nil {
		t.Fatal(err)
	}
	stagedMissing := newTree("feature/vanished-staged")
	writeCleanupFile(t, stagedMissing, "saved", "staged only")
	runCleanupGit(t, stagedMissing, "add", "saved")
	if err := os.RemoveAll(stagedMissing); err != nil {
		t.Fatal(err)
	}
	dirty := newTree("t3/dirty")
	writeCleanupFile(t, dirty, "untracked", "work in progress")
	locked := newTree("release/locked")
	runCleanupGit(t, root, "worktree", "lock", locked)
	conflict := newTree("t3/conflict")
	writeCleanupFile(t, conflict, "base", "branch version\n")
	commitCleanupFixture(t, conflict)
	writeCleanupFile(t, root, "base", "main version\n")
	commitCleanupFixture(t, root)
	pending := newTree("t3/pending")
	writeCleanupFile(t, pending, "unpublished", "keep me")
	commitCleanupFixture(t, pending)
	// Running from a linked tree must preserve the caller and the primary checkout.
	caller := newTree("t3/caller")

	for _, dry := range []bool{true, false} {
		changes, findings := ApplyWorktreeRepairs(context.Background(), caller, WorktreeRepairOptions{DryRun: dry})
		if len(changes) != 5 || len(findings) != 6 {
			t.Fatalf("dry=%v changes=%#v findings=%#v", dry, changes, findings)
		}
		for _, path := range []string{detached, squashed} {
			_, err := os.Stat(path)
			if dry && err != nil || !dry && !os.IsNotExist(err) {
				t.Fatalf("dry=%v path=%s err=%v", dry, path, err)
			}
		}
	}
	if gitExitSuccess(context.Background(), root, "config", "--local", "--get", "branch.t3/no-checkout.description") {
		t.Fatal("branch configuration survived deletion")
	}
	for _, name := range []string{"t3/no-checkout", "feature/squashed", "feature/vanished", "worktree-agent-REQ-115-orphan"} {
		if gitExitSuccess(context.Background(), root, "show-ref", "--verify", "--quiet", "refs/heads/"+name) {
			t.Fatal("retained stale branch", name)
		}
	}
	for _, name := range []string{"main", "personal/keep", "feature/vanished-staged", "t3/local-files", "t3/conflict", "t3/dirty", "release/locked", "t3/pending", "t3/caller"} {
		if !gitExitSuccess(context.Background(), root, "show-ref", "--verify", "--quiet", "refs/heads/"+name) {
			t.Fatal("lost branch", name)
		}
	}
}

// Cleanup used to remove a checkout whose tracked edit was hidden from Git status.
func TestCleanupKeepsCheckoutWithHiddenTrackedEdit(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "tracked.txt", "original\n")
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")

	worktreeParent := t.TempDir()
	for _, flag := range []string{"skip-worktree", "assume-unchanged"} {
		t.Run(flag, func(t *testing.T) {
			name := "feature/" + flag
			path := filepath.Join(worktreeParent, flag)
			runCleanupGit(t, root, "worktree", "add", "-qb", name, path)
			runCleanupGit(t, path, "update-index", "--"+flag, "tracked.txt")
			const edited = "original\nlocal edit\n"
			writeCleanupFile(t, path, "tracked.txt", edited)

			changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{})
			if len(changes) != 0 {
				t.Errorf("cleanup removed a checkout with a hidden edit: %+v", changes)
			}
			if !slices.ContainsFunc(findings, func(finding resultmodel.CommandFinding) bool {
				return finding.Code == "WORKTREE-RETAINED" && len(finding.Evidence) == 1 &&
					strings.HasPrefix(finding.Evidence[0], name+": ") &&
					strings.Contains(finding.Evidence[0], "safe_checkout=false")
			}) {
				t.Errorf("missing retention finding for %s: %+v", name, findings)
			}
			contents, err := os.ReadFile(filepath.Join(path, "tracked.txt"))
			if err != nil || string(contents) != edited {
				t.Errorf("hidden edit did not survive: contents=%q err=%v", contents, err)
			}
		})
	}

	// A skip-worktree file absent from disk is a sparse-checkout gap, not dirt:
	// the clean sparse checkout stays removable.
	t.Run("clean sparse checkout", func(t *testing.T) {
		const name = "feature/sparse"
		path := filepath.Join(worktreeParent, "sparse")
		runCleanupGit(t, root, "worktree", "add", "-qb", name, path)
		runCleanupGit(t, path, "update-index", "--skip-worktree", "tracked.txt")
		if err := os.Remove(filepath.Join(path, "tracked.txt")); err != nil {
			t.Fatal(err)
		}
		changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: true})
		if !slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool {
			return strings.HasPrefix(change.Detail, "planned removal of "+name+" (")
		}) {
			t.Fatalf("clean sparse checkout was not planned for removal: changes=%+v findings=%+v", changes, findings)
		}
	})
}

// Cleanup used to remove a builder checkout whose assume-unchanged file had only a mode
// change or was deleted, because comparing blobs cannot see either. A present flagged file
// now asks for consent even when it equals its index entry.
func TestCleanupAsksConsentForEveryPresentOrDeletedAssumeUnchangedFile(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "a.txt", "mode\n")
	writeCleanupFile(t, root, "b.txt", "deleted\n")
	writeCleanupFile(t, root, "c.txt", "unchanged\n")
	// A readable queue with no record for these lanes, so request state is not the blocker.
	writeCleanupFile(t, root, "do-work/archive/REQ-150-fixture.md", cleanupRequest("REQ-150", "completed", ""))
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")

	worktreeParent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, testCase := range []struct {
		name, flaggedFile string
		hideChange        func(t *testing.T, flaggedPath string)
	}{
		{"worktree-agent-REQ-151-mode-change", "a.txt", func(t *testing.T, flaggedPath string) {
			if err := os.Chmod(flaggedPath, 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{"worktree-agent-REQ-152-deleted-file", "b.txt", func(t *testing.T, flaggedPath string) {
			if err := os.Remove(flaggedPath); err != nil {
				t.Fatal(err)
			}
		}},
		{"worktree-agent-REQ-153-equal-to-index", "c.txt", func(*testing.T, string) {}},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			path := filepath.Join(worktreeParent, testCase.name)
			runCleanupGit(t, root, "worktree", "add", "-qb", testCase.name, path, "main")
			runCleanupGit(t, path, "update-index", "--assume-unchanged", testCase.flaggedFile)
			testCase.hideChange(t, filepath.Join(path, testCase.flaggedFile))

			changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{})
			for _, change := range changes {
				if change.Path == path {
					t.Errorf("cleanup removed a checkout with a hidden change: %+v", change)
				}
			}
			if !slices.ContainsFunc(findings, func(finding resultmodel.CommandFinding) bool {
				return finding.Code == "WORKTREE-REQUIRES-CONSENT" && slices.Equal(finding.AffectedPaths, []string{path}) &&
					len(finding.Evidence) == 1 && strings.Contains(finding.Evidence[0], "safe_checkout=false")
			}) {
				t.Errorf("missing consent finding for %s: %+v", testCase.name, findings)
			}
			if _, err := os.Stat(path); err != nil {
				t.Errorf("checkout folder did not survive a real cleanup: %v", err)
			}
		})
	}
}

// Pins D-04 of REQ-772 (review F1, F2, F5): Pass 5 integrates into the branch checked out in
// the main tree, read the way the worktree commands read it, so a local main elsewhere, a bare
// main record and a detached main checkout each get a readable answer.
func TestPass5ComparesWithTheBranchCheckedOutInTheMainTree(t *testing.T) {
	plannedRemoval := func(changes []resultmodel.RecordedChange, name string) bool {
		return slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool {
			return strings.HasPrefix(change.Detail, "planned removal of "+name+" (")
		})
	}
	t.Run("main checkout on develop while main exists", func(t *testing.T) {
		root := cleanupRepository(t)
		writeCleanupFile(t, root, "base.txt", "base\n")
		commitCleanupFixture(t, root)
		runCleanupGit(t, root, "branch", "-M", "main")
		runCleanupGit(t, root, "checkout", "-q", "-b", "develop")
		writeCleanupFile(t, root, "develop-only.txt", "only on develop\n")
		commitCleanupFixture(t, root)
		// The lane holds develop's tip: merged into develop, not into main.
		const lane = "t3/on-develop"
		runCleanupGit(t, root, "worktree", "add", "-q", "-b", lane, filepath.Join(t.TempDir(), "lane"), "develop")

		changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: true})
		if !plannedRemoval(changes, lane) {
			t.Fatalf("Pass 5 did not compare with develop: changes=%+v findings=%+v", changes, findings)
		}
	})
	t.Run("bare repository layout", func(t *testing.T) {
		source := cleanupRepository(t)
		writeCleanupFile(t, source, "base.txt", "base\n")
		commitCleanupFixture(t, source)
		runCleanupGit(t, source, "branch", "-M", "main")
		bare := filepath.Join(t.TempDir(), "repo.git")
		runCleanupGit(t, source, "clone", "-q", "--bare", source, bare)
		mainCheckout := filepath.Join(t.TempDir(), "main")
		runCleanupGit(t, bare, "worktree", "add", "-q", mainCheckout, "main")
		const lane = "t3/done"
		runCleanupGit(t, bare, "worktree", "add", "-q", "-b", lane, filepath.Join(t.TempDir(), "done"), "main")

		changes, findings := ApplyWorktreeRepairs(context.Background(), mainCheckout, WorktreeRepairOptions{DryRun: true})
		if !plannedRemoval(changes, lane) || slices.ContainsFunc(findings, func(finding resultmodel.CommandFinding) bool {
			return finding.Code == "WORKTREE-BASE-UNAVAILABLE"
		}) {
			t.Fatalf("Pass 5 did not find the bare main record's branch: changes=%+v findings=%+v", changes, findings)
		}
	})
	t.Run("detached main checkout", func(t *testing.T) {
		root := cleanupRepository(t)
		writeCleanupFile(t, root, "base.txt", "base\n")
		commitCleanupFixture(t, root)
		runCleanupGit(t, root, "branch", "-M", "main")
		runCleanupGit(t, root, "worktree", "add", "-q", "-b", "t3/stale", filepath.Join(t.TempDir(), "stale"), "main")
		runCleanupGit(t, root, "checkout", "-q", "--detach")

		changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: true})
		if len(changes) != 0 || len(findings) != 1 || findings[0].Code != "WORKTREE-BASE-UNAVAILABLE" ||
			!slices.Equal(findings[0].Evidence, []string{"the main tree has no checked-out branch to integrate into"}) {
			t.Fatalf("detached main checkout: changes=%+v findings=%+v", changes, findings)
		}
	})
}

// Pins REQ-817 (G1 of the 0.335.5 review): since Pass 5 compares with the primary checkout's
// branch, a clean linked worktree on main was a merged candidate whenever that branch descended
// from main, and cleanup removed the folder and deleted refs/heads/main.
func TestPass5KeepsMainWorktreeAndBranchWhenMainTreeIsOnAnotherBranch(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "base.txt", "base\n")
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")
	runCleanupGit(t, root, "checkout", "-q", "-b", "feature")
	writeCleanupFile(t, root, "feature.txt", "one commit ahead of main\n")
	commitCleanupFixture(t, root)
	mainTree := filepath.Join(t.TempDir(), "main-tree")
	runCleanupGit(t, root, "worktree", "add", "-q", mainTree, "main")

	changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{})
	if _, err := os.Stat(mainTree); err != nil {
		t.Fatalf("Pass 5 removed the main worktree: err=%v changes=%+v findings=%+v", err, changes, findings)
	}
	if !gitExitSuccess(context.Background(), root, "show-ref", "--verify", "--quiet", "refs/heads/main") {
		t.Fatalf("Pass 5 deleted refs/heads/main: changes=%+v findings=%+v", changes, findings)
	}
	if slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool { return strings.Contains(change.Detail, "main") }) {
		t.Fatalf("Pass 5 recorded a change for main: %+v", changes)
	}
}

// Cleanup used to plan removal of a merged lane when only the invoking checkout held its claim.
func TestCleanupReadsRequestStateFromInvokingCheckout(t *testing.T) {
	root := cleanupRepository(t)
	const requestID = "REQ-121"
	const file = requestID + "-sample.md"
	writeCleanupFile(t, root, "do-work/queue/"+file, cleanupRequest(requestID, "pending", ""))
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")

	coord := filepath.Join(t.TempDir(), "coord")
	runCleanupGit(t, root, "worktree", "add", "-qb", "coord", coord)
	if err := os.Remove(filepath.Join(coord, "do-work", "queue", file)); err != nil {
		t.Fatal(err)
	}
	writeCleanupFile(t, coord, "do-work/working/"+file, cleanupRequest(requestID, "claimed", ""))
	const name = "worktree-agent-" + requestID + "-sample"
	path := filepath.Join(t.TempDir(), name)
	runCleanupGit(t, root, "worktree", "add", "-qb", name, path, "main")

	changes, findings := ApplyWorktreeRepairs(context.Background(), coord, WorktreeRepairOptions{DryRun: true})
	if len(changes) != 0 {
		t.Errorf("cleanup planned removal of the claimed lane: %+v", changes)
	}
	if len(findings) != 1 || findings[0].Code != "WORKTREE-REQUIRES-CONSENT" ||
		!slices.Equal(findings[0].AffectedIDs, []string{requestID}) || len(findings[0].Evidence) != 1 ||
		!strings.Contains(findings[0].Evidence[0], "request_state=working") {
		t.Errorf("missing working-state retention finding: %+v", findings)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("claimed lane folder did not survive: %v", err)
	}
	runCleanupGit(t, root, "show-ref", "--verify", "refs/heads/"+name)
}

// Cleanup used to stop enumerating stale worktrees when a locked checkout's folder was offline.
func TestCleanupPassesOfflineLockedWorktree(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "tracked.txt", "original\n")
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")

	const offlineName = "feature/offline"
	offline := filepath.Join(t.TempDir(), "offline")
	runCleanupGit(t, root, "worktree", "add", "-qb", offlineName, offline)
	admin := runCleanupGit(t, offline, "rev-parse", "--absolute-git-dir")
	runCleanupGit(t, root, "worktree", "lock", offline)
	if err := os.Rename(offline, filepath.Join(t.TempDir(), "offline")); err != nil {
		t.Fatal(err)
	}
	listing := runCleanupGit(t, root, "worktree", "list", "--porcelain", "-z")
	if !slices.ContainsFunc(allWorktrees([]byte(listing)), func(tree worktreeRecord) bool {
		return tree.Name == offlineName && tree.Locked && !tree.Prunable
	}) {
		t.Fatalf("fixture did not register a locked, non-prunable worktree: %q", listing)
	}

	const markerBranch = "t3/offline-rebase"
	runCleanupGit(t, root, "branch", markerBranch)
	writeCleanupFile(t, admin, "rebase-merge/head-name", "refs/heads/"+markerBranch+"\n")
	const staleName = "feature/stale"
	stale := filepath.Join(t.TempDir(), "stale")
	runCleanupGit(t, root, "worktree", "add", "-qb", staleName, stale)

	changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: true})
	for _, finding := range findings {
		if finding.Code == "WORKTREE-ENUMERATION-FAILED" {
			t.Fatalf("offline locked worktree stopped enumeration: %v", finding.Evidence)
		}
	}
	if !slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool {
		return strings.HasPrefix(change.Detail, "planned removal of "+staleName+" (")
	}) {
		t.Errorf("missing planned removal of %s: %+v", staleName, changes)
	}
	if !slices.ContainsFunc(findings, func(finding resultmodel.CommandFinding) bool {
		return finding.Code == "WORKTREE-RETAINED" && len(finding.Evidence) == 1 &&
			strings.HasPrefix(finding.Evidence[0], offlineName+": ") &&
			strings.Contains(finding.Evidence[0], "locked=true")
	}) {
		t.Errorf("missing retention finding for %s: %+v", offlineName, findings)
	}
	for _, change := range changes {
		if strings.Contains(change.Detail, markerBranch) {
			t.Errorf("cleanup planned removal of the offline worktree's rebase branch: %+v", change)
		}
	}
}

func TestBranchDeletionRefusesChangedTips(t *testing.T) {
	root := cleanupRepository(t)
	writeCleanupFile(t, root, "initial", "included")
	commitCleanupFixture(t, root)
	runCleanupGit(t, root, "branch", "-M", "main")
	base := runCleanupGit(t, root, "rev-parse", "HEAD")
	tree := worktreeRecord{Name: "t3/checked", Head: base}
	runCleanupGit(t, root, "branch", tree.Name)
	writeCleanupFile(t, root, "new", "intervening change")
	commitCleanupFixture(t, root)
	newTip := runCleanupGit(t, root, "rev-parse", "HEAD")
	if err := removeCleanupCandidate(context.Background(), root, tree, nil, "refs/heads/main", base, false); err == nil {
		t.Fatal("accepted a changed integration tip")
	}
	runCleanupGit(t, root, "branch", "-f", tree.Name, newTip)
	if err := removeCleanupCandidate(context.Background(), root, tree, nil, "refs/heads/main", newTip, false); err == nil {
		t.Fatal("deleted a branch that changed after discovery")
	}
	if got := runCleanupGit(t, root, "rev-parse", tree.Name); got != newTip {
		t.Fatalf("branch moved: %s", got)
	}
}

// Pins REQ-773 R1: a linked worktree whose folder is missing and whose Git records cleanup cannot
// match made Pass 5 return WORKTREE-ENUMERATION-FAILED, so no other worktree was cleaned. The
// unreadable worktree must be retained untouched (consent-required for an unlocked
// worktree-agent-* lane), its branch must stay protected, and clean siblings must still go.
func TestCleanupRetainsMissingWorktreeWithUnreadableRecordsAndCleansOthers(t *testing.T) {
	requireNoEnumerationFailure := func(t *testing.T, findings []resultmodel.CommandFinding) {
		t.Helper()
		for _, finding := range findings {
			if finding.Code == "WORKTREE-ENUMERATION-FAILED" {
				t.Fatalf("an unreadable missing worktree stopped enumeration: %v", finding.Evidence)
			}
		}
	}
	requireFinding := func(t *testing.T, findings []resultmodel.CommandFinding, code, name, want string) {
		t.Helper()
		if !slices.ContainsFunc(findings, func(finding resultmodel.CommandFinding) bool {
			return finding.Code == code && len(finding.Evidence) == 1 &&
				strings.HasPrefix(finding.Evidence[0], name+": ") &&
				strings.Contains(finding.Evidence[0], "safe_checkout=false") &&
				strings.Contains(finding.Evidence[0], want)
		}) {
			t.Errorf("missing %s for %s with %q: %+v", code, name, want, findings)
		}
	}
	requireUntouched := func(t *testing.T, root string, changes []resultmodel.RecordedChange, names ...string) {
		t.Helper()
		listing := runCleanupGit(t, root, "worktree", "list", "--porcelain")
		for _, name := range names {
			for _, change := range changes {
				if strings.Contains(change.Detail, name) {
					t.Errorf("cleanup planned or made a change for %s: %+v", name, change)
				}
			}
			if !strings.Contains(listing, "branch refs/heads/"+name+"\n") && !strings.HasSuffix(listing, "branch refs/heads/"+name) {
				t.Errorf("worktree record for %s is gone:\n%s", name, listing)
			}
			if !gitExitSuccess(context.Background(), root, "show-ref", "--verify", "--quiet", "refs/heads/"+name) {
				t.Errorf("branch %s is gone", name)
			}
		}
	}
	canonicalDir := func(t *testing.T) string {
		t.Helper()
		dir, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		return dir
	}
	committedRoot := func(t *testing.T) string {
		root := cleanupRepository(t)
		writeCleanupFile(t, root, "README.md", "fixture\n")
		writeCleanupFile(t, root, "do-work/archive/REQ-160-rel-missing.md", cleanupRequest("REQ-160", "completed", ""))
		commitCleanupFixture(t, root)
		runCleanupGit(t, root, "branch", "-M", "main")
		return root
	}

	t.Run("relative-paths", func(t *testing.T) {
		root := committedRoot(t)
		// `git worktree add -h` only answers inside a repository.
		help := exec.Command("git", "worktree", "add", "-h")
		help.Dir = root
		if output, _ := help.CombinedOutput(); !strings.Contains(string(output), "relative-paths") {
			t.Skip("this Git has no `worktree add --relative-paths`; the unmatched-gitdir subtest covers the same condition")
		}
		parent := canonicalDir(t)
		addRelative := func(name string) string {
			path := filepath.Join(parent, strings.ReplaceAll(name, "/", "-"))
			runCleanupGit(t, root, "worktree", "add", "-q", "--relative-paths", "-b", name, path)
			return path
		}
		moveAway := func(path string) {
			if err := os.Rename(path, filepath.Join(canonicalDir(t), "moved")); err != nil {
				t.Fatal(err)
			}
		}
		const (
			unlockedName = "t3/rel-missing"
			lockedName   = "feature/rel-locked"
			builderName  = "worktree-agent-REQ-160-rel-missing"
			cleanName    = "feature/other-clean"
		)
		unlocked := addRelative(unlockedName)
		moveAway(unlocked)
		locked := addRelative(lockedName)
		runCleanupGit(t, root, "worktree", "lock", locked)
		moveAway(locked)
		builder := addRelative(builderName)
		moveAway(builder)
		clean := addRelative(cleanName)
		if listing := runCleanupGit(t, root, "worktree", "list", "--porcelain"); strings.Count(listing, "prunable") != 2 {
			t.Fatalf("fixture should list the two unlocked moved worktrees as prunable:\n%s", listing)
		}

		for _, dry := range []bool{true, false} {
			changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: dry})
			requireNoEnumerationFailure(t, findings)
			wantDetail := "removed " + cleanName
			if dry {
				wantDetail = "planned removal of " + cleanName
			}
			if !slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool { return strings.HasPrefix(change.Detail, wantDetail) }) {
				t.Errorf("dry=%v missing %q: %+v", dry, wantDetail, changes)
			}
			requireFinding(t, findings, "WORKTREE-RETAINED", unlockedName, "locked=false")
			requireFinding(t, findings, "WORKTREE-RETAINED", lockedName, "locked=true")
			requireFinding(t, findings, "WORKTREE-REQUIRES-CONSENT", builderName, "locked=false")
			requireUntouched(t, root, changes, unlockedName, lockedName, builderName)
		}
		if _, err := os.Stat(clean); !os.IsNotExist(err) {
			t.Errorf("clean sibling remains after the real run: %v", err)
		}

		changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DiscardNames: []string{builderName}})
		requireNoEnumerationFailure(t, findings)
		if !slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool {
			return strings.HasPrefix(change.Detail, "removed "+builderName)
		}) {
			t.Errorf("explicit discard did not remove %s: changes=%+v findings=%+v", builderName, changes, findings)
		}
		if gitExitSuccess(context.Background(), root, "show-ref", "--verify", "--quiet", "refs/heads/"+builderName) {
			t.Errorf("discarded builder branch %s remains", builderName)
		}
		requireUntouched(t, root, nil, unlockedName, lockedName)
	})

	t.Run("unmatched-gitdir", func(t *testing.T) {
		root := committedRoot(t)
		parent := canonicalDir(t)
		const (
			missingName = "feature/unmatched-missing"
			cleanName   = "feature/clean-sibling"
		)
		missing := filepath.Join(parent, "unmatched-missing")
		runCleanupGit(t, root, "worktree", "add", "-q", "-b", missingName, missing)
		clean := filepath.Join(parent, "clean-sibling")
		runCleanupGit(t, root, "worktree", "add", "-q", "-b", cleanName, clean)
		admin := runCleanupGit(t, missing, "rev-parse", "--absolute-git-dir")
		// A gitdir that names the same folder by a different spelling is listed as prunable but never
		// matches the path cleanup compares against.
		writeCleanupFile(t, admin, "gitdir", missing+"/./.git\n")
		if err := os.RemoveAll(missing); err != nil {
			t.Fatal(err)
		}
		if listing := runCleanupGit(t, root, "worktree", "list", "--porcelain"); !strings.Contains(listing, "prunable") {
			t.Fatalf("fixture should list the missing worktree as prunable:\n%s", listing)
		}

		for _, dry := range []bool{true, false} {
			changes, findings := ApplyWorktreeRepairs(context.Background(), root, WorktreeRepairOptions{DryRun: dry})
			requireNoEnumerationFailure(t, findings)
			wantDetail := "removed " + cleanName
			if dry {
				wantDetail = "planned removal of " + cleanName
			}
			if !slices.ContainsFunc(changes, func(change resultmodel.RecordedChange) bool { return strings.HasPrefix(change.Detail, wantDetail) }) {
				t.Errorf("dry=%v missing %q: %+v", dry, wantDetail, changes)
			}
			requireFinding(t, findings, "WORKTREE-RETAINED", missingName, "locked=false")
			requireUntouched(t, root, changes, missingName)
		}
	})
}
