package toolboxcommands

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseMutationFlags(t *testing.T) {
	rest, dry, commit, err := parseMutationFlags([]string{"--dry-run", "x"})
	if err != nil || !dry || commit || len(rest) != 1 || rest[0] != "x" {
		t.Fatalf("unexpected parse: %v %v %v %v", rest, dry, commit, err)
	}
	if _, _, _, err := parseMutationFlags([]string{"--dry-run", "--commit"}); err == nil {
		t.Fatal("combined flags accepted")
	}
}

func TestRemediationRootedBoundaryRejectsLinkedAncestor(t *testing.T) {
	repository := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(repository, "reports")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := repositoryPath(repository, filepath.Join(repository, "reports", "run", "index.html")); err == nil {
		t.Fatal("linked ancestor passed repository confinement")
	}
	if _, err := os.Stat(filepath.Join(outside, "run")); !os.IsNotExist(err) {
		t.Fatal("confinement validation wrote outside repository")
	}
}

func TestPrivateCopyParentSwapCannotRedirectPublicationOrCleanup(t *testing.T) {
	repository := t.TempDir()
	parent := filepath.Join(repository, "parent")
	held := filepath.Join(repository, "held")
	outside := t.TempDir()
	if err := rootedMkdirAll(repository, "parent", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := rootedPublishFile(repository, "parent/copy", []byte("old"), 0o600, false); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(outside, "copy"), []byte("protected"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := rootedPublishFileChecked(repository, "parent/copy", []byte("new"), 0o600, true, func([]byte) error {
		if err := os.Rename(parent, held); err != nil {
			return err
		}
		return os.Symlink(outside, parent)
	})
	if err != nil {
		t.Fatal(err)
	}
	for folder, want := range map[string]string{held: "new", outside: "protected"} {
		if contents, err := os.ReadFile(filepath.Join(folder, "copy")); err != nil || string(contents) != want {
			t.Fatalf("copy in %s = %q, %v", folder, contents, err)
		}
		if entries, err := os.ReadDir(folder); err != nil || len(entries) != 1 {
			t.Fatalf("unexpected files in %s: %v, %v", folder, entries, err)
		}
	}
}

func TestRootedMkdirRefusesEscapingPaths(t *testing.T) {
	repository := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(repository, "escape")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{filepath.Join(outside, "child"), "escape/child", "../child"} {
		if err := rootedMkdirAll(repository, name, 0o755); err == nil {
			t.Fatalf("created directory outside repository through %q", name)
		}
	}
	if _, err := os.Stat(filepath.Join(outside, "child")); !os.IsNotExist(err) {
		t.Fatalf("outside directory changed: %v", err)
	}
}
