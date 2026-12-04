package requeststate

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const linkFixtureBlobPrefix = "https://github.com/example-owner/example-repo/blob/main/"

// seedClosureLinkFixture commits an open UR-020 whose last member REQ-021 is claimed and
// whose other member REQ-020 sits flat in the archive. Two tracked satellites outside
// do-work/ link REQ-020: one relatively, one by first-party blob URL, both with a fragment;
// the lessons index has a row for the blob-linking satellite.
func seedClosureLinkFixture(t *testing.T) (root, seedCommit string) {
	t.Helper()
	root = newStateRepository(t)
	configureStateGit(t, root)
	runStateGit(t, root, "remote", "add", "origin", "https://github.com/example-owner/example-repo.git")
	writeStateRequest(t, root, "do-work/working/REQ-021-last.md", "REQ-021", "claimed", "user_request: UR-020\nclaimed_at: 2026-08-31T20:00:00Z\n")
	writeStateRequest(t, root, "do-work/archive/REQ-020-x.md", "REQ-020", "completed", "user_request: UR-020\ncompleted_at: 2026-08-30T20:00:00Z\ncommit: abcdef0\n")
	writeStateUserRequest(t, root, "UR-020")
	writeLinkFixtureFile(t, root, "_dev/primes/lessons-x.md", "# Lessons\n\n- Relative lesson. [REQ-020](../../do-work/archive/REQ-020-x.md#lessons-learned)\n")
	satellite := "# Lessons\n\n- Shipped lesson. [REQ-020](" + linkFixtureBlobPrefix + "do-work/archive/REQ-020-x.md#lessons-learned)\n"
	writeLinkFixtureFile(t, root, "skills/x/lessons-x.md", satellite)
	writeLinkFixtureFile(t, root, "do-work/lessons-index.md", lessonsIndexFixture(len(satellite)))
	runStateGit(t, root, "add", ".")
	runStateGit(t, root, "commit", "-qm", "fixture")
	return root, strings.TrimSpace(runStateGit(t, root, "rev-parse", "HEAD"))
}

func lessonsIndexFixture(satelliteBytes int) string {
	return "# Lessons Index\n\n| Satellite | When it applies | Families | Tokens | Coverage |\n| --- | --- | --- | ---: | --- |\n" +
		"| `_dev/primes/other.md` | Other work | none | 7 | `slugged: full` |\n" +
		"| `skills/x/lessons-x.md` | Fixture work | none | " + strconv.Itoa((satelliteBytes+3)/4) + " | `slugged: full` |\n"
}

func writeLinkFixtureFile(t *testing.T, root, relativePath, contents string) {
	t.Helper()
	absolutePath := filepath.Join(root, filepath.FromSlash(relativePath))
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolutePath, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Pins the UR-201 and UR-202 closures that broke 6 lesson links: closing the UR moved
// archived REQs into do-work/archive/UR-NNN/ and left relative and blob-URL links naming
// the flat path, fixed by hand after release in a9c03529 and 7b8c388b.
func TestURClosureRewritesLinksToMovedRecordsInTheSameCommit(t *testing.T) {
	root, seedCommit := seedClosureLinkFixture(t)
	result := handleStateCommand(commandruntime.ExecutionContext{RepositoryRoot: root}, TransitionComplete,
		[]string{"REQ-021", "--request-path", "do-work/working/REQ-021-last.md", "--terminal-status", "completed", "--implementation-hash", seedCommit[:7], "--commit", "--writer", "host:/repo", "--at", "2026-08-31T21:00:00Z"})
	assertStateSuccess(t, result)
	if parent := strings.TrimSpace(runStateGit(t, root, "rev-parse", "HEAD^")); parent != seedCommit {
		t.Fatalf("closure made more than one commit: HEAD^ = %s, seed = %s", parent, seedCommit)
	}
	committed := strings.Fields(runStateGit(t, root, "diff-tree", "--no-commit-id", "-r", "--name-only", "HEAD"))
	for _, path := range []string{"do-work/archive/REQ-020-x.md", "do-work/archive/UR-020/REQ-020-x.md", "_dev/primes/lessons-x.md", "skills/x/lessons-x.md", "do-work/lessons-index.md"} {
		if !strings.Contains(" "+strings.Join(committed, " ")+" ", " "+path+" ") {
			t.Errorf("closure commit does not carry %s; it carries %v", path, committed)
		}
	}
	relative := readStateFile(t, root, "_dev/primes/lessons-x.md")
	if want := "# Lessons\n\n- Relative lesson. [REQ-020](../../do-work/archive/UR-020/REQ-020-x.md#lessons-learned)\n"; relative != want {
		t.Errorf("relative link = %q, want %q", relative, want)
	}
	satellite := readStateFile(t, root, "skills/x/lessons-x.md")
	if want := "# Lessons\n\n- Shipped lesson. [REQ-020](" + linkFixtureBlobPrefix + "do-work/archive/UR-020/REQ-020-x.md#lessons-learned)\n"; satellite != want {
		t.Errorf("blob link = %q, want %q", satellite, want)
	}
	if index := readStateFile(t, root, "do-work/lessons-index.md"); index != lessonsIndexFixture(len(satellite)) {
		t.Errorf("lessons index tokens not refreshed to ceil(%d/4):\n%s", len(satellite), index)
	}
	if status := runStateGit(t, root, "status", "--porcelain"); status != "" {
		t.Fatalf("closure left a dirty tree: %q", status)
	}
}

// Control for the closure rewrite: a linking document with an uncommitted edit cannot be
// rewritten safely, so the transition refuses before any file changes instead of shipping
// the move with a dead link.
func TestURClosureRefusesWhenALinkingDocumentIsDirty(t *testing.T) {
	root, seedCommit := seedClosureLinkFixture(t)
	dirtyPath := filepath.Join(root, "_dev", "primes", "lessons-x.md")
	contents, err := os.ReadFile(dirtyPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dirtyPath, append(contents, "- An uncommitted lesson.\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	before := linkFixtureTreeBytes(t, root)
	result := handleStateCommand(commandruntime.ExecutionContext{RepositoryRoot: root}, TransitionComplete,
		[]string{"REQ-021", "--request-path", "do-work/working/REQ-021-last.md", "--terminal-status", "completed", "--implementation-hash", seedCommit[:7], "--commit", "--writer", "host:/repo", "--at", "2026-08-31T21:00:00Z"})
	if result.Outcome != resultmodel.OutcomeRefused || len(result.Findings) == 0 || result.Findings[0].Code != "LINK-REWRITE-BLOCKED" {
		t.Fatalf("dirty linking document result = %#v", result)
	}
	if !reflect.DeepEqual(result.Findings[0].AffectedPaths, []string{"_dev/primes/lessons-x.md"}) {
		t.Fatalf("refusal names %v, want the dirty document", result.Findings[0].AffectedPaths)
	}
	if evidence := strings.Join(result.Findings[0].Evidence, "\n"); !strings.Contains(evidence, "run the complete command again") || strings.Contains(evidence, "transition") {
		t.Fatalf("refusal evidence %q: want the complete command's retry and no \"transition\"", evidence)
	}
	if after := linkFixtureTreeBytes(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("refused closure changed files:\nbefore %v\nafter  %v", before, after)
	}
	if head := strings.TrimSpace(runStateGit(t, root, "rev-parse", "HEAD")); head != seedCommit {
		t.Fatalf("refused closure moved HEAD to %s", head)
	}
}

// linkFixtureTreeBytes maps every file outside .git to its bytes.
func linkFixtureTreeBytes(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	walkError := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && entry.Name() == ".git" {
			return filepath.SkipDir
		}
		if entry.IsDir() {
			return nil
		}
		contents, readError := os.ReadFile(path)
		if readError != nil {
			return readError
		}
		relativePath, _ := filepath.Rel(root, path)
		files[filepath.ToSlash(relativePath)] = string(contents)
		return nil
	})
	if walkError != nil {
		t.Fatal(walkError)
	}
	return files
}
