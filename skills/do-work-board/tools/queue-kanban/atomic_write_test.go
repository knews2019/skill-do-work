package main

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
)

func TestWriteFileAtomicallyPreservesCompleteMode(t *testing.T) {
	for _, test := range []struct {
		name string
		mode os.FileMode
	}{
		{name: "ordinary", mode: 0o640},
		{name: "setuid", mode: 0o4640},
		{name: "setgid", mode: 0o2640},
		{name: "sticky", mode: 0o1640},
	} {
		t.Run(test.name, func(t *testing.T) {
			if runtime.GOOS == "windows" && test.mode&0o7000 != 0 {
				t.Skip("Unix special mode bits are unavailable on Windows")
			}
			targetPath := filepath.Join(t.TempDir(), "request.md")
			if err := os.WriteFile(targetPath, []byte("old contents"), test.mode.Perm()); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(targetPath, queueKanbanGoModeFromUnix(test.mode)); err != nil {
				t.Fatal(err)
			}

			if err := writeFileAtomically(targetPath, []byte("complete replacement")); err != nil {
				t.Fatalf("writeFileAtomically: %v", err)
			}
			contents, err := os.ReadFile(targetPath)
			if err != nil {
				t.Fatal(err)
			}
			if string(contents) != "complete replacement" {
				t.Fatalf("contents = %q, want complete replacement", contents)
			}
			if mode := queueKanbanUnixModeOf(t, targetPath); runtime.GOOS != "windows" && mode != test.mode {
				t.Fatalf("mode = %04o, want %04o", mode, test.mode)
			}
		})
	}
}

// The writer must swap in a finished file, not truncate the original in place: a
// crash mid-write would otherwise leave a half-written request file.
func TestWriteFileAtomicallyReplacesTheFileAndLeavesNoTemporary(t *testing.T) {
	targetPath := filepath.Join(t.TempDir(), "request.md")
	if err := os.WriteFile(targetPath, []byte("old contents"), 0o600); err != nil {
		t.Fatal(err)
	}
	originalInfo, err := os.Stat(targetPath)
	if err != nil {
		t.Fatal(err)
	}

	if err := writeFileAtomically(targetPath, []byte("complete replacement")); err != nil {
		t.Fatalf("writeFileAtomically: %v", err)
	}

	replacedInfo, err := os.Stat(targetPath)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(originalInfo, replacedInfo) {
		t.Error("the original file was rewritten in place; want an atomic replacement")
	}
	assertOnlyDirectoryEntries(t, filepath.Dir(targetPath), "request.md")
}

// A symlinked target was once replaced by the temporary file's rename. Refuse it
// and leave both the link and its target alone.
func TestWriteFileAtomicallyRefusesSymlinkWithoutWriting(t *testing.T) {
	directory := t.TempDir()
	targetPath := filepath.Join(directory, "actual.md")
	linkPath := filepath.Join(directory, "request.md")
	if err := os.WriteFile(targetPath, []byte("old contents"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	if err := writeFileAtomically(linkPath, []byte("complete replacement")); err == nil {
		t.Fatal("writeFileAtomically succeeded through a symlink")
	}

	linkInfo, err := os.Lstat(linkPath)
	if err != nil {
		t.Fatal(err)
	}
	if linkInfo.Mode()&os.ModeSymlink == 0 {
		t.Error("the symlink was replaced")
	}
	contents, err := os.ReadFile(targetPath)
	if err != nil || string(contents) != "old contents" {
		t.Errorf("symlink target = %q, error = %v, want it unchanged", contents, err)
	}
	assertOnlyDirectoryEntries(t, directory, "actual.md", "request.md")
}

func assertOnlyDirectoryEntries(t *testing.T, directory string, wantNames ...string) {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if !slices.Equal(names, wantNames) {
		t.Errorf("directory entries = %v, want %v", names, wantNames)
	}
}

func queueKanbanGoModeFromUnix(mode os.FileMode) os.FileMode {
	goMode := mode.Perm()
	if mode&0o4000 != 0 {
		goMode |= os.ModeSetuid
	}
	if mode&0o2000 != 0 {
		goMode |= os.ModeSetgid
	}
	if mode&0o1000 != 0 {
		goMode |= os.ModeSticky
	}
	return goMode
}

func queueKanbanUnixModeOf(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	mode := info.Mode().Perm()
	if info.Mode()&os.ModeSetuid != 0 {
		mode |= 0o4000
	}
	if info.Mode()&os.ModeSetgid != 0 {
		mode |= 0o2000
	}
	if info.Mode()&os.ModeSticky != 0 {
		mode |= 0o1000
	}
	return mode
}
