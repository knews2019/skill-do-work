package cleanup

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const lifecycleOperativeName = "worktree-agent-REQ-41-lifecycle-demo"

// lifecycleRepository is a main tree at <tempdir>/repo, so the sibling repo-worktrees/
// directory `worktree new` creates also lands inside the test's temporary directory. It
// holds a queued REQ-41, a link config naming one existing ignored directory and one
// missing path, and one commit.
func lifecycleRepository(t *testing.T) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	temporaryRoot, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mainRoot := filepath.Join(temporaryRoot, "repo")
	runCleanupGit(t, temporaryRoot, "init", "-q", mainRoot)
	runCleanupGit(t, mainRoot, "config", "user.name", "Lifecycle Test")
	runCleanupGit(t, mainRoot, "config", "user.email", "lifecycle@example.invalid")
	writeCleanupFile(t, mainRoot, "do-work/queue/REQ-41-lifecycle-demo.md", cleanupRequest("REQ-41", "pending", ""))
	writeCleanupFile(t, mainRoot, "do-work/worktree-links", "shared-deps\n\nmissing-env.vars\n")
	writeCleanupFile(t, mainRoot, ".gitignore", "shared-deps/\n")
	writeCleanupFile(t, mainRoot, "README.md", "fixture\n")
	commitCleanupFixture(t, mainRoot)
	writeCleanupFile(t, mainRoot, "shared-deps/package.txt", "dependency\n")
	return mainRoot
}

func runWorktreeCommand(t *testing.T, mainRoot string, arguments ...string) (resultmodel.CommandResult, int) {
	t.Helper()
	var output bytes.Buffer
	exitCode := commandruntime.NewRuntime(&output, Handlers()).Run(append([]string{"--repo-root", mainRoot, "--format", "json", "worktree"}, arguments...))
	var result resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &result); err != nil {
		t.Fatalf("worktree %v output is not JSON: %v\n%s", arguments, err, output.String())
	}
	if result.Worktree == nil {
		t.Fatalf("worktree %v carried no typed worktree result: exit %d\n%s", arguments, exitCode, output.String())
	}
	return result, exitCode
}

func lifecycleWorktreePath(mainRoot, operativeName string) string {
	return filepath.Join(filepath.Dir(mainRoot), "repo-worktrees", operativeName)
}

func hasFindingCode(result resultmodel.CommandResult, code string) bool {
	for _, finding := range result.Findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func commitInWorktree(t *testing.T, worktreePath, relativePath string) {
	t.Helper()
	writeCleanupFile(t, worktreePath, relativePath, "builder work\n")
	runCleanupGit(t, worktreePath, "add", "--", relativePath)
	runCleanupGit(t, worktreePath, "commit", "-q", "-m", "[REQ-41] builder work")
}

// Pins the GREEN condition: new then cleanup leaves no worktree, branch or link behind, and the
// merge in between is a real two-parent [REQ-N] merge whose reported range matches git.
func TestWorktreeLifecycleNewMergeCleanupLeavesNothingBehind(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	worktreePath := lifecycleWorktreePath(mainRoot, lifecycleOperativeName)

	created, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41")
	if exitCode != 0 || created.Worktree.OperativeName != lifecycleOperativeName || created.Worktree.WorktreePath != worktreePath {
		t.Fatalf("new: exit %d result %#v findings %#v", exitCode, created.Worktree, created.Findings)
	}
	if strings.Join(created.Worktree.LinksCreated, ",") != "shared-deps" || strings.Join(created.Worktree.LinksSkipped, ",") != "missing-env.vars" || !hasFindingCode(created, "WORKTREE-LINK-SKIPPED") {
		t.Fatalf("new links: created %v skipped %v findings %#v", created.Worktree.LinksCreated, created.Worktree.LinksSkipped, created.Findings)
	}
	linkPath := filepath.Join(worktreePath, "shared-deps")
	if target, err := os.Readlink(linkPath); err != nil || target != filepath.Join(mainRoot, "shared-deps") {
		t.Fatalf("link target %q, %v", target, err)
	}

	commitInWorktree(t, worktreePath, "feature.txt")
	status, exitCode := runWorktreeCommand(t, mainRoot, "status")
	if exitCode != 0 || len(status.Worktree.StatusRows) != 1 {
		t.Fatalf("status: exit %d rows %#v findings %#v", exitCode, status.Worktree.StatusRows, status.Findings)
	}
	if row := status.Worktree.StatusRows[0]; row.OperativeName != lifecycleOperativeName || row.Ahead != 1 || row.Behind != 0 || row.Dirty || row.LastCommitUnix == 0 {
		t.Fatalf("status row %#v", row)
	}

	merged, exitCode := runWorktreeCommand(t, mainRoot, "merge", "REQ-41")
	if exitCode != 0 || merged.Worktree.Pre == "" || merged.Worktree.MergeHash == "" {
		t.Fatalf("merge: exit %d result %#v findings %#v", exitCode, merged.Worktree, merged.Findings)
	}
	if subject := runCleanupGit(t, mainRoot, "log", "-1", "--format=%s"); subject != "[REQ-41] merge builder branch "+lifecycleOperativeName {
		t.Fatalf("merge subject %q", subject)
	}
	parents := strings.Fields(runCleanupGit(t, mainRoot, "log", "-1", "--format=%p", "--abbrev=40"))
	if len(parents) != 2 || runCleanupGit(t, mainRoot, "rev-parse", "--short", parents[0]) != merged.Worktree.Pre {
		t.Fatalf("merge parents %v, pre %s", parents, merged.Worktree.Pre)
	}
	if head := runCleanupGit(t, mainRoot, "rev-parse", "--short", "HEAD"); head != merged.Worktree.MergeHash {
		t.Fatalf("HEAD %s, merge_hash %s", head, merged.Worktree.MergeHash)
	}

	cleaned, exitCode := runWorktreeCommand(t, mainRoot, "cleanup", "REQ-41")
	if exitCode != 0 {
		t.Fatalf("cleanup: exit %d findings %#v", exitCode, cleaned.Findings)
	}
	if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); strings.Contains(listing, lifecycleOperativeName) {
		t.Fatalf("worktree still registered:\n%s", listing)
	}
	if branches := runCleanupGit(t, mainRoot, "branch", "--list", lifecycleOperativeName); branches != "" {
		t.Fatalf("branch still present: %q", branches)
	}
	if _, err := os.Lstat(worktreePath); !os.IsNotExist(err) {
		t.Fatalf("worktree directory still present: %v", err)
	}
}

// Pins the queue guard: a builder commit under do-work/ must refuse before git merge runs, so
// nothing lands and no merge is left in progress.
func TestWorktreeMergeRefusesBuilderCommitUnderDoWork(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	if _, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41"); exitCode != 0 {
		t.Fatalf("new exit %d", exitCode)
	}
	commitInWorktree(t, lifecycleWorktreePath(mainRoot, lifecycleOperativeName), "do-work/queue/REQ-99-builder-wrote-queue.md")
	headBefore := runCleanupGit(t, mainRoot, "rev-parse", "HEAD")

	refused, exitCode := runWorktreeCommand(t, mainRoot, "merge", "REQ-41")
	if exitCode == 0 || refused.Outcome != resultmodel.OutcomeRefused || !hasFindingCode(refused, "WORKTREE-QUEUE-GUARD") {
		t.Fatalf("merge: exit %d outcome %s findings %#v", exitCode, refused.Outcome, refused.Findings)
	}
	if !strings.Contains(strings.Join(refused.Findings[0].AffectedPaths, ","), "do-work/queue/REQ-99-builder-wrote-queue.md") {
		t.Fatalf("refusal does not name the queue path: %#v", refused.Findings)
	}
	if headAfter := runCleanupGit(t, mainRoot, "rev-parse", "HEAD"); headAfter != headBefore {
		t.Fatalf("HEAD moved from %s to %s", headBefore, headAfter)
	}
	if _, err := os.Stat(filepath.Join(mainRoot, ".git", "MERGE_HEAD")); !os.IsNotExist(err) {
		t.Fatalf("MERGE_HEAD present: %v", err)
	}
}

// Pins the link guard (REQ-660 review F1): a `shared-deps/` ignore line does not match the
// symlink `new` creates, so a builder's `git add -A` commits it, and merging that commit made
// git delete the main tree's ignored shared-deps/ directory. `new` warns, and merge refuses
// before git merge runs.
func TestWorktreeMergeRefusesCommittedLinkBeforeItReplacesTheMainTreePath(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	created, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41")
	if exitCode != 0 || !hasFindingCode(created, "WORKTREE-LINK-NOT-IGNORED") {
		t.Fatalf("new: exit %d findings %#v", exitCode, created.Findings)
	}
	worktreePath := lifecycleWorktreePath(mainRoot, lifecycleOperativeName)
	writeCleanupFile(t, worktreePath, "feature.txt", "builder work\n")
	runCleanupGit(t, worktreePath, "add", "-A")
	runCleanupGit(t, worktreePath, "commit", "-q", "-m", "[REQ-41] builder work")
	headBefore := runCleanupGit(t, mainRoot, "rev-parse", "HEAD")

	refused, exitCode := runWorktreeCommand(t, mainRoot, "merge", "REQ-41")
	if exitCode == 0 || refused.Outcome != resultmodel.OutcomeRefused || !hasFindingCode(refused, "WORKTREE-LINK-COMMITTED") {
		t.Fatalf("merge: exit %d outcome %s findings %#v", exitCode, refused.Outcome, refused.Findings)
	}
	if headAfter := runCleanupGit(t, mainRoot, "rev-parse", "HEAD"); headAfter != headBefore {
		t.Fatalf("HEAD moved from %s to %s", headBefore, headAfter)
	}
	if _, err := os.Stat(filepath.Join(mainRoot, "shared-deps", "package.txt")); err != nil {
		t.Fatalf("main tree shared-deps/ lost: %v", err)
	}
}

// Pins the empty hand-back: git merge says "Already up to date." and exits 0, so the command
// must detect the empty branch itself and refuse instead of fabricating a commit.
func TestWorktreeMergeReportsEmptyHandBackWithoutCommit(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	if _, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41"); exitCode != 0 {
		t.Fatalf("new exit %d", exitCode)
	}
	headBefore := runCleanupGit(t, mainRoot, "rev-parse", "HEAD")

	empty, exitCode := runWorktreeCommand(t, mainRoot, "merge", "REQ-41")
	if exitCode == 0 || !empty.Worktree.EmptyHandBack || empty.Worktree.MergeHash != "" {
		t.Fatalf("merge: exit %d result %#v findings %#v", exitCode, empty.Worktree, empty.Findings)
	}
	if headAfter := runCleanupGit(t, mainRoot, "rev-parse", "HEAD"); headAfter != headBefore {
		t.Fatalf("HEAD moved from %s to %s", headBefore, headAfter)
	}
}

// Pins cleanup's preflight: builder dirt refuses before the owned link, the worktree or the
// branch is touched.
func TestWorktreeCleanupRefusesDirtyWorktreeBeforeAnySideEffect(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	if _, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41"); exitCode != 0 {
		t.Fatalf("new exit %d", exitCode)
	}
	worktreePath := lifecycleWorktreePath(mainRoot, lifecycleOperativeName)
	writeCleanupFile(t, worktreePath, "uncommitted.txt", "builder dirt\n")

	refused, exitCode := runWorktreeCommand(t, mainRoot, "cleanup", "REQ-41")
	if exitCode == 0 || refused.Outcome != resultmodel.OutcomeRefused || !hasFindingCode(refused, "WORKTREE-DIRTY") {
		t.Fatalf("cleanup: exit %d outcome %s findings %#v", exitCode, refused.Outcome, refused.Findings)
	}
	if _, err := os.Readlink(filepath.Join(worktreePath, "shared-deps")); err != nil {
		t.Fatalf("owned link removed before refusal: %v", err)
	}
	if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); !strings.Contains(listing, worktreePath) {
		t.Fatalf("worktree unregistered before refusal:\n%s", listing)
	}
	if branches := runCleanupGit(t, mainRoot, "branch", "--list", lifecycleOperativeName); branches == "" {
		t.Fatal("branch deleted before refusal")
	}
}

// Pins the collision rule: an existing derived name gets -2, and the leftover branch is neither
// deleted nor moved.
func TestWorktreeNewAppendsNumericSuffixOnCollision(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	runCleanupGit(t, mainRoot, "branch", lifecycleOperativeName)
	leftoverTip := runCleanupGit(t, mainRoot, "rev-parse", lifecycleOperativeName)

	created, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41")
	variantName := lifecycleOperativeName + "-2"
	if exitCode != 0 || created.Worktree.OperativeName != variantName || created.Worktree.WorktreePath != lifecycleWorktreePath(mainRoot, variantName) {
		t.Fatalf("new: exit %d result %#v findings %#v", exitCode, created.Worktree, created.Findings)
	}
	if !hasFindingCode(created, "WORKTREE-NAME-COLLISION") {
		t.Fatalf("coexistence not reported: %#v", created.Findings)
	}
	if tip := runCleanupGit(t, mainRoot, "rev-parse", lifecycleOperativeName); tip != leftoverTip {
		t.Fatalf("leftover branch moved from %s to %s", leftoverTip, tip)
	}
}

// Pins review F4: a builder worktree folder deleted by hand made `worktree status` and
// `worktree cleanup` exit with WORKTREE-GIT-FAILED instead of listing the row as missing.
func TestWorktreeStatusAndCleanupSurviveMissingWorktreeFolder(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	worktreePath := lifecycleWorktreePath(mainRoot, lifecycleOperativeName)
	if _, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-41"); exitCode != 0 {
		t.Fatalf("new exit %d", exitCode)
	}
	commitInWorktree(t, worktreePath, "feature.txt")
	if merged, exitCode := runWorktreeCommand(t, mainRoot, "merge", "REQ-41"); exitCode != 0 {
		t.Fatalf("merge: exit %d findings %#v", exitCode, merged.Findings)
	}
	if err := os.RemoveAll(worktreePath); err != nil {
		t.Fatal(err)
	}

	status, exitCode := runWorktreeCommand(t, mainRoot, "status")
	if exitCode != 0 || len(status.Worktree.StatusRows) != 1 {
		t.Fatalf("status: exit %d rows %#v findings %#v", exitCode, status.Worktree.StatusRows, status.Findings)
	}
	if row := status.Worktree.StatusRows[0]; row.OperativeName != lifecycleOperativeName || !row.Missing || row.Dirty || row.LastCommitUnix == 0 {
		t.Fatalf("status row %#v", row)
	}

	cleaned, exitCode := runWorktreeCommand(t, mainRoot, "cleanup", "REQ-41")
	if exitCode != 0 {
		t.Fatalf("cleanup: exit %d findings %#v", exitCode, cleaned.Findings)
	}
	if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); strings.Contains(listing, lifecycleOperativeName) {
		t.Fatalf("worktree still registered:\n%s", listing)
	}
	if branches := runCleanupGit(t, mainRoot, "branch", "--list", lifecycleOperativeName); branches != "" {
		t.Fatalf("branch still present: %q", branches)
	}
}

// Pins review F3: cleanup Pass 5 read the symlink `worktree new` creates from
// do-work/worktree-links as uncommitted work and asked for consent to remove a finished worktree.
// REQ-141, not REQ-41: Pass 5 settles a REQ only when the zero-padded filename id matches.
func TestPass5RemovesMergedWorktreeWhoseOnlyDirtIsAnOwnedLink(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	writeCleanupFile(t, mainRoot, "do-work/queue/REQ-141-owned-link.md", cleanupRequest("REQ-141", "pending", ""))
	commitCleanupFixture(t, mainRoot)
	worktreePath := lifecycleWorktreePath(mainRoot, "worktree-agent-REQ-141-owned-link")
	if created, exitCode := runWorktreeCommand(t, mainRoot, "new", "REQ-141"); exitCode != 0 || created.Worktree.WorktreePath != worktreePath {
		t.Fatalf("new: exit %d result %#v", exitCode, created.Worktree)
	}
	if err := os.Remove(filepath.Join(mainRoot, "do-work/queue/REQ-141-owned-link.md")); err != nil {
		t.Fatal(err)
	}
	writeCleanupFile(t, mainRoot, "do-work/archive/REQ-141-owned-link.md", cleanupRequest("REQ-141", "completed", ""))
	commitCleanupFixture(t, mainRoot)

	changes, findings := ApplyWorktreeRepairs(context.Background(), mainRoot, WorktreeRepairOptions{})
	if len(findings) != 0 || len(changes) != 1 {
		t.Fatalf("Pass 5 changes=%#v findings=%#v", changes, findings)
	}
	if _, err := os.Lstat(worktreePath); !os.IsNotExist(err) {
		t.Fatalf("worktree directory still present: %v", err)
	}
	if _, err := os.Stat(filepath.Join(mainRoot, "shared-deps", "package.txt")); err != nil {
		t.Fatalf("main tree link target was touched: %v", err)
	}
}

// Pins review F3 of REQ-772: hashing a flagged file ran its clean filter, so a skip-worktree
// file under `filter=lfs` with no git-lfs installed failed the whole status report with
// WORKTREE-GIT-FAILED. PATH holds only git, so the result does not depend on the machine.
func TestWorktreeStatusListsFlaggedFileWithUnrunnableFilterAsDirty(t *testing.T) {
	mainRoot := lifecycleRepository(t)
	flaggedName, cleanName := "worktree-agent-REQ-41-flagged-filter", "worktree-agent-REQ-42-clean"
	flaggedPath := lifecycleWorktreePath(mainRoot, flaggedName)
	runCleanupGit(t, mainRoot, "worktree", "add", "-q", "-b", flaggedName, flaggedPath)
	runCleanupGit(t, mainRoot, "worktree", "add", "-q", "-b", cleanName, lifecycleWorktreePath(mainRoot, cleanName))
	// The attribute lives on the flagged branch only, and the filter is configured after
	// both checkouts exist, so no checkout ever needed to run it.
	writeCleanupFile(t, flaggedPath, ".gitattributes", "large.bin filter=lfs\n")
	writeCleanupFile(t, flaggedPath, "large.bin", "pointer\n")
	runCleanupGit(t, flaggedPath, "add", "--", ".gitattributes", "large.bin")
	runCleanupGit(t, flaggedPath, "commit", "-q", "-m", "[REQ-41] filtered file")
	runCleanupGit(t, flaggedPath, "update-index", "--skip-worktree", "large.bin")
	runCleanupGit(t, mainRoot, "config", "filter.lfs.clean", "git-lfs clean -- %f")
	runCleanupGit(t, mainRoot, "config", "filter.lfs.required", "true")
	writeCleanupFile(t, flaggedPath, "large.bin", "hidden local edit\n")

	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	gitOnlyDirectory := t.TempDir()
	if err := os.Symlink(gitPath, filepath.Join(gitOnlyDirectory, "git")); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", gitOnlyDirectory)

	status, exitCode := runWorktreeCommand(t, mainRoot, "status")
	if exitCode != 0 || hasFindingCode(status, "WORKTREE-GIT-FAILED") {
		t.Fatalf("status: exit %d findings %#v", exitCode, status.Findings)
	}
	dirtyByName := map[string]bool{}
	for _, row := range status.Worktree.StatusRows {
		dirtyByName[row.OperativeName] = row.Dirty
	}
	if len(status.Worktree.StatusRows) != 2 || !dirtyByName[flaggedName] || dirtyByName[cleanName] {
		t.Fatalf("status rows %#v, want %s dirty and %s clean", status.Worktree.StatusRows, flaggedName, cleanName)
	}
}

// Pins REQ-773: `worktree cleanup` ran repository-wide `git worktree prune`, so cleaning one
// finished builder worktree also deleted the Git records of unrelated missing worktrees (for
// example one on an unmounted disk). It must remove only the target worktree's own record, both
// when the folder is missing and when it still exists.
func TestWorktreeCleanupPrunesOnlyItsOwnMissingRecord(t *testing.T) {
	// Each subtest gets its own repository, so one pruned record cannot hide a failure in the other.
	repositoryWithOtherMissing := func(t *testing.T) string {
		t.Helper()
		mainRoot := lifecycleRepository(t)
		writeCleanupFile(t, mainRoot, "do-work/queue/REQ-42-existing-demo.md", cleanupRequest("REQ-42", "pending", ""))
		commitCleanupFixture(t, mainRoot)
		otherPath := filepath.Join(filepath.Dir(mainRoot), "other-missing")
		runCleanupGit(t, mainRoot, "worktree", "add", "-q", "-b", "feature/other-missing", otherPath)
		if err := os.RemoveAll(otherPath); err != nil {
			t.Fatal(err)
		}
		if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); !strings.Contains(listing, "prunable") {
			t.Fatalf("fixture should list the unrelated worktree as prunable:\n%s", listing)
		}
		return mainRoot
	}
	requireOtherIntact := func(t *testing.T, mainRoot, after string) {
		t.Helper()
		if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); !strings.Contains(listing, "branch refs/heads/feature/other-missing") {
			t.Fatalf("%s: unrelated missing worktree record was pruned:\n%s", after, listing)
		}
		if !gitExitSuccess(context.Background(), mainRoot, "show-ref", "--verify", "--quiet", "refs/heads/feature/other-missing") {
			t.Fatalf("%s: unrelated branch is gone", after)
		}
	}
	requireGone := func(t *testing.T, mainRoot, name string) {
		t.Helper()
		if listing := runCleanupGit(t, mainRoot, "worktree", "list", "--porcelain"); strings.Contains(listing, name) {
			t.Fatalf("%s worktree still registered:\n%s", name, listing)
		}
		if branches := runCleanupGit(t, mainRoot, "branch", "--list", name); branches != "" {
			t.Fatalf("%s branch still present: %q", name, branches)
		}
	}
	mergeBuilder := func(t *testing.T, mainRoot, requestID, name string) string {
		t.Helper()
		worktreePath := lifecycleWorktreePath(mainRoot, name)
		if _, exitCode := runWorktreeCommand(t, mainRoot, "new", requestID); exitCode != 0 {
			t.Fatalf("new %s exit %d", requestID, exitCode)
		}
		commitInWorktree(t, worktreePath, requestID+".txt")
		if merged, exitCode := runWorktreeCommand(t, mainRoot, "merge", requestID); exitCode != 0 {
			t.Fatalf("merge %s: exit %d findings %#v", requestID, exitCode, merged.Findings)
		}
		return worktreePath
	}

	t.Run("missing-builder-folder", func(t *testing.T) {
		mainRoot := repositoryWithOtherMissing(t)
		worktreePath := mergeBuilder(t, mainRoot, "REQ-41", lifecycleOperativeName)
		if err := os.RemoveAll(worktreePath); err != nil {
			t.Fatal(err)
		}
		if cleaned, exitCode := runWorktreeCommand(t, mainRoot, "cleanup", "REQ-41"); exitCode != 0 {
			t.Fatalf("cleanup: exit %d findings %#v", exitCode, cleaned.Findings)
		}
		requireGone(t, mainRoot, lifecycleOperativeName)
		requireOtherIntact(t, mainRoot, "missing builder folder")
	})
	t.Run("existing-builder-folder", func(t *testing.T) {
		const existingName = "worktree-agent-REQ-42-existing-demo"
		mainRoot := repositoryWithOtherMissing(t)
		worktreePath := mergeBuilder(t, mainRoot, "REQ-42", existingName)
		if cleaned, exitCode := runWorktreeCommand(t, mainRoot, "cleanup", "REQ-42"); exitCode != 0 {
			t.Fatalf("cleanup: exit %d findings %#v", exitCode, cleaned.Findings)
		}
		if _, err := os.Stat(worktreePath); !os.IsNotExist(err) {
			t.Fatalf("builder folder remains: %v", err)
		}
		requireGone(t, mainRoot, existingName)
		requireOtherIntact(t, mainRoot, "existing builder folder")
	})
}
