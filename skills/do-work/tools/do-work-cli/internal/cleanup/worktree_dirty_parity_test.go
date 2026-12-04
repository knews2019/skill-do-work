package cleanup

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// hidden-flag-fixture:begin
var hiddenFlagFixture = []struct {
	name         string
	tag          string
	worktreeFile string
	wantDirty    bool
}{
	{"ordinary-clean", "H", "unchanged", false},
	{"assume-unchanged-edited", "h", "edited", true},
	{"assume-unchanged-present", "h", "unchanged", true},
	{"assume-unchanged-deleted", "h", "missing", true},
	{"skip-worktree-present", "S", "unchanged", true},
	{"skip-worktree-missing", "S", "missing", false},
	{"both-flags-present", "s", "unchanged", true},
	{"both-flags-missing", "s", "missing", false},
	{"owned-link-only", "H", "owned-link-only", false},
}

// hidden-flag-fixture:end

func TestWorktreeDirtyPathsMatchesHiddenFlagFixture(t *testing.T) {
	const trackedPath = "tracked file.txt"
	for _, test := range hiddenFlagFixture {
		t.Run(test.name, func(t *testing.T) {
			mainRoot := lifecycleRepository(t)
			writeCleanupFile(t, mainRoot, trackedPath, "tracked contents\n")
			runCleanupGit(t, mainRoot, "add", "--", trackedPath)
			runCleanupGit(t, mainRoot, "commit", "-q", "-m", "track fixture file")
			worktreePath := lifecycleWorktreePath(mainRoot, test.name)
			runCleanupGit(t, mainRoot, "worktree", "add", "-qb", test.name, worktreePath)

			if test.tag == "h" || test.tag == "s" {
				runCleanupGit(t, worktreePath, "update-index", "--assume-unchanged", "--", trackedPath)
			}
			if test.tag == "S" || test.tag == "s" {
				runCleanupGit(t, worktreePath, "update-index", "--skip-worktree", "--", trackedPath)
			}
			wantStatus := ""
			switch test.worktreeFile {
			case "edited":
				writeCleanupFile(t, worktreePath, trackedPath, "hidden edit\n")
			case "missing":
				if err := os.Remove(filepath.Join(worktreePath, trackedPath)); err != nil {
					t.Fatal(err)
				}
			case "owned-link-only":
				const linkPath = "shared-deps"
				if err := os.Symlink(filepath.Join(mainRoot, linkPath), filepath.Join(worktreePath, linkPath)); err != nil {
					t.Fatal(err)
				}
				wantStatus = "?? " + linkPath + "\x00"
			}
			if listing := runCleanupGit(t, worktreePath, "ls-files", "-v", "-z", "--", trackedPath); listing != test.tag+" "+trackedPath+"\x00" {
				t.Fatalf("git ls-files fixture = %q, want tag %s for %s", listing, test.tag, trackedPath)
			}
			if status := runCleanupGit(t, worktreePath, "status", "--porcelain", "-z", "--untracked-files=all"); status != wantStatus {
				t.Fatalf("fixture status = %q, want %q", status, wantStatus)
			}

			dirtyPaths, flagTags, err := WorktreeDirtyPaths(context.Background(), mainRoot, worktreePath)
			if err != nil {
				t.Fatal(err)
			}
			if test.wantDirty {
				if len(dirtyPaths) != 1 || dirtyPaths[0] != trackedPath || len(flagTags) != 1 || flagTags[trackedPath] != test.tag {
					t.Errorf("dirty paths = %q, flag tags = %v; want %q with tag %s", dirtyPaths, flagTags, trackedPath, test.tag)
				}
			} else if len(dirtyPaths) != 0 || len(flagTags) != 0 {
				t.Errorf("dirty paths = %q, flag tags = %v; want both empty", dirtyPaths, flagTags)
			}
		})
	}
}
