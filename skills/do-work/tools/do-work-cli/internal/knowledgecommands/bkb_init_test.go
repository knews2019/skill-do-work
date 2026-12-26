package knowledgecommands

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestBKBInitCreatesExactScaffoldAndNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	result := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb", "--dry-run"})
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Changes) != len(scaffoldFiles) {
		t.Fatalf("dry-run result = %s, %d changes", result.Outcome, len(result.Changes))
	}
	if _, err := os.Stat(filepath.Join(root, "kb")); !os.IsNotExist(err) {
		t.Fatal("dry-run created the target")
	}
	// go:embed skips names that start with "_" unless told otherwise.
	if len(scaffoldFiles) != 15 {
		t.Fatalf("embedded %d scaffold files, want 15", len(scaffoldFiles))
	}

	previous := nowUTC
	nowUTC = func() time.Time { return time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { nowUTC = previous })
	result = handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb"})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("init outcome = %s: %+v", result.Outcome, result.Findings)
	}
	for _, file := range scaffoldFiles {
		data, err := os.ReadFile(filepath.Join(root, "kb", filepath.FromSlash(file.path)))
		if err != nil {
			t.Fatalf("read %s: %v", file.path, err)
		}
		if string(data) != renderScaffold(file.content, "2026-09-01") {
			t.Fatalf("%s bytes differ from canonical scaffold", file.path)
		}
	}

	sentinel := filepath.Join(root, "kb", "wiki", "overview.md")
	if err := os.WriteFile(sentinel, []byte("preserve me\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result = handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb", "--fill-gaps"})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("fill-gaps outcome = %s", result.Outcome)
	}
	data, _ := os.ReadFile(sentinel)
	if string(data) != "preserve me\n" {
		t.Fatal("fill-gaps overwrote an existing file")
	}
}

func runGitFixture(t *testing.T, root string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %s: %v", arguments, output, err)
	}
	return string(output)
}

func TestBKBInitNormalizesSymlinkSpelledTarget(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "kb")); err != nil {
		t.Fatal(err)
	}
	result := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb", "--fill-gaps"})
	if result.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("outcome = %s, want success", result.Outcome)
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) == 0 {
		t.Fatal("physical symlink target was not initialized")
	}
}

func TestBKBInitRefusesNestedScaffoldSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "kb"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "kb", "raw")); err != nil {
		t.Fatal(err)
	}
	result := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb", "--fill-gaps"})
	if result.Outcome != resultmodel.OutcomeRefused {
		t.Fatalf("outcome = %s, want refused", result.Outcome)
	}
	entries, _ := os.ReadDir(outside)
	if len(entries) != 0 {
		t.Fatal("nested symlink target was mutated")
	}
}

// Pins the race between the check and the write: git runs in between, and a
// folder that turns into a link meanwhile must not receive any file.
func TestBKBInitRootedPublicationRejectsValidatedParentSwap(t *testing.T) {
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, swap := range []struct{ name, folder, linkTo string }{
		{"parent becomes a link out of the project", "docs", ""},
		{"inner folder becomes a link to a sibling", "docs/kb/wiki", "../notes"},
	} {
		t.Run(swap.name, func(t *testing.T) {
			root, outside, tools := t.TempDir(), t.TempDir(), t.TempDir()
			runGitFixture(t, root, "init")
			for _, directory := range []string{"docs/kb/raw", "docs/kb/wiki", "docs/notes"} {
				if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(directory)), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			folder, linkTo := filepath.Join(root, filepath.FromSlash(swap.folder)), swap.linkTo
			if linkTo == "" {
				linkTo = outside
			}
			fakeGit := fmt.Sprintf("#!/bin/sh\ncase \"$*\" in *status*) [ -L %[1]q ] || { mv %[1]q %[1]q.original && ln -s %[2]q %[1]q; } ;; esac\nexec %[3]q \"$@\"\n", folder, linkTo, realGit)
			if err := os.WriteFile(filepath.Join(tools, "git"), []byte(fakeGit), 0o755); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", tools+string(os.PathListSeparator)+os.Getenv("PATH"))

			result := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "docs/kb", "--fill-gaps"})

			if info, err := os.Lstat(folder); err != nil || info.Mode()&os.ModeSymlink == 0 {
				t.Fatalf("the swap did not happen: %v", err)
			}
			if result.Outcome != resultmodel.OutcomeFailure || !resultHasFindingCode(result, "BKB-INIT-FAILED") || len(result.Changes) != 0 {
				t.Errorf("outcome=%s changes=%d findings=%+v", result.Outcome, len(result.Changes), result.Findings)
			}
			for _, tree := range []string{root, outside} {
				if err := filepath.WalkDir(tree, func(path string, entry fs.DirEntry, walkError error) error {
					if walkError == nil && entry.Name() == ".git" {
						return fs.SkipDir
					}
					if walkError == nil && entry.Type().IsRegular() {
						t.Errorf("file written through the swapped folder: %s", path)
					}
					return walkError
				}); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

// Pins the other race: a file that appears after the inventory is the user's
// file and is never overwritten.
func TestWriteScaffoldNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	writeFixture(t, root, "kb/"+scaffoldFiles[0].path, "mine\n")
	anchor, err := os.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer anchor.Close()
	if written, err := writeScaffold(anchor, "kb", scaffoldFiles, "2026-09-01"); !os.IsExist(err) || written != 0 {
		t.Fatalf("written=%d err=%v, want file-exists", written, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "kb", filepath.FromSlash(scaffoldFiles[0].path))); err != nil || string(data) != "mine\n" {
		t.Fatalf("existing file changed: %q %v", data, err)
	}
}

func TestBKBInitDryRunHonorsGitDirtyTargetPreflight(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	runGitFixture(t, root, "config", "user.email", "fixture@example.invalid")
	runGitFixture(t, root, "config", "user.name", "Fixture")
	writeFixture(t, root, "kb/wiki/overview.md", "tracked\n")
	if err := os.MkdirAll(filepath.Join(root, "kb", "raw"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitFixture(t, root, "add", "kb/wiki/overview.md")
	runGitFixture(t, root, "commit", "-m", "baseline")
	if err := os.Remove(filepath.Join(root, "kb", "wiki", "overview.md")); err != nil {
		t.Fatal(err)
	}
	result := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--kb", "kb", "--fill-gaps", "--dry-run"})
	if result.Outcome != resultmodel.OutcomeRefused {
		t.Fatalf("outcome = %s, want dirty-target refusal: %+v", result.Outcome, result.Findings)
	}
	if _, err := os.Stat(filepath.Join(root, "kb", "wiki", "_master_index.md")); !os.IsNotExist(err) {
		t.Fatal("refused dry-run wrote scaffold bytes")
	}
}

func TestBKBInitOutsideInvocationRepositoryPreservesTargetAndRepository(t *testing.T) {
	parent := t.TempDir()
	repository := filepath.Join(parent, "invocation repo")
	if err := os.MkdirAll(repository, 0o755); err != nil {
		t.Fatal(err)
	}
	runGitFixture(t, repository, "init")
	runGitFixture(t, repository, "config", "user.email", "fixture@example.invalid")
	runGitFixture(t, repository, "config", "user.name", "Fixture")
	writeFixture(t, repository, "tracked.txt", "baseline\n")
	runGitFixture(t, repository, "add", "tracked.txt")
	runGitFixture(t, repository, "commit", "-m", "baseline")
	for _, fixture := range []struct {
		name   string
		target string
	}{
		{"absolute", filepath.Join(parent, "absolute kb")},
		{"parent-relative", filepath.Join("..", "parent kb")},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			before := runGitFixture(t, repository, "status", "--porcelain=v1", "--untracked-files=all")
			cleanTarget := filepath.Clean(fixture.target)
			dryRun := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--kb", fixture.target, "--dry-run"})
			if dryRun.Outcome != resultmodel.OutcomeSuccess || len(dryRun.Changes) == 0 {
				t.Fatalf("dry-run=%#v", dryRun)
			}
			for _, change := range dryRun.Changes {
				if !strings.HasPrefix(filepath.Clean(change.Path), cleanTarget+string(filepath.Separator)) {
					t.Fatalf("dry-run lost target %q in %#v", fixture.target, change)
				}
			}
			created := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--kb", fixture.target})
			if created.Outcome != resultmodel.OutcomeSuccess {
				t.Fatalf("create=%#v", created)
			}
			absolute := fixture.target
			if !filepath.IsAbs(absolute) {
				absolute = filepath.Join(repository, absolute)
			}
			if !isKnowledgeBase(filepath.Clean(absolute)) {
				t.Fatalf("outside knowledge base not initialized at %q", absolute)
			}
			refusal := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--kb", fixture.target})
			if refusal.Outcome != resultmodel.OutcomeRefused || len(refusal.Findings) != 1 {
				t.Fatalf("refusal=%#v", refusal)
			}
			finding := refusal.Findings[0]
			joined := strings.Join(append(append(append([]string{}, finding.NextArgv...), finding.VerificationArgv...), finding.NextJustRecipe), "\x00")
			if !strings.Contains(joined, cleanTarget) {
				t.Fatalf("refusal lost exact target %q: %#v", cleanTarget, finding)
			}
			textOutput, _ := resultmodel.RenderResult(refusal, resultmodel.FormatText)
			jsonOutput, _ := resultmodel.RenderResult(refusal, resultmodel.FormatJSON)
			if !strings.Contains(string(textOutput), cleanTarget) || !strings.Contains(string(jsonOutput), cleanTarget) {
				t.Fatalf("text/json target parity failed: text=%s json=%s", textOutput, jsonOutput)
			}
			if after := runGitFixture(t, repository, "status", "--porcelain=v1", "--untracked-files=all"); after != before {
				t.Fatalf("invocation repository changed: before=%q after=%q", before, after)
			}
		})
	}
}

// Pins the layout gap this default caused: with no --kb, bkb-init wrote a
// root kb/ folder that folder-structure-check reports as a stray root entry.
func TestBKBInitWithoutTargetCreatesDocsKnowledgeBase(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	dryRun := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--dry-run"})
	if dryRun.Outcome != resultmodel.OutcomeSuccess || len(dryRun.Changes) != len(scaffoldFiles) {
		t.Fatalf("dry-run = %s, %d changes: %+v", dryRun.Outcome, len(dryRun.Changes), dryRun.Findings)
	}
	for _, change := range dryRun.Changes {
		if !strings.HasPrefix(change.Path, "docs/kb/") {
			t.Fatalf("default dry-run planned %q outside docs/kb/", change.Path)
		}
	}
	created := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
	if created.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("create = %s: %+v", created.Outcome, created.Findings)
	}
	if !isKnowledgeBase(filepath.Join(root, "docs", "kb")) {
		t.Fatal("default init did not create docs/kb")
	}
	if _, err := os.Lstat(filepath.Join(root, "kb")); !os.IsNotExist(err) {
		t.Fatal("default init created a root kb/ folder")
	}
}

// Pins the consumer regression the new default could cause: a repository that
// already keeps its knowledge base in a root kb/ must be filled in place and
// told the one-line move, never given a second, empty scaffold under docs/.
func TestBKBInitWithoutTargetKeepsLegacyRootKnowledgeBase(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	runGitFixture(t, root, "config", "user.email", "fixture@example.invalid")
	runGitFixture(t, root, "config", "user.name", "Fixture")
	writeFixture(t, root, "kb/wiki/overview.md", "mine\n")
	if err := os.MkdirAll(filepath.Join(root, "kb", "raw"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitFixture(t, root, "add", "kb/wiki/overview.md")
	runGitFixture(t, root, "commit", "-m", "baseline")

	refusal := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
	if refusal.Outcome != resultmodel.OutcomeRefused || !resultHasFindingCode(refusal, "BKB-INIT-EXISTS") {
		t.Fatalf("plain init over a legacy kb/ = %s: %+v", refusal.Outcome, refusal.Findings)
	}
	dryRun := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--fill-gaps", "--dry-run"})
	if dryRun.Outcome != resultmodel.OutcomeSuccess || len(dryRun.Changes) == 0 {
		t.Fatalf("fill-gaps dry-run = %s: %+v", dryRun.Outcome, dryRun.Findings)
	}
	for _, change := range dryRun.Changes {
		if !strings.HasPrefix(change.Path, "kb/") {
			t.Fatalf("fill-gaps planned %q outside the existing kb/", change.Path)
		}
	}
	filled := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--fill-gaps"})
	if filled.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("fill-gaps = %s: %+v", filled.Outcome, filled.Findings)
	}
	if _, err := os.Lstat(filepath.Join(root, "docs")); !os.IsNotExist(err) {
		t.Fatal("init created a second scaffold under docs/ beside the existing kb/")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "kb", "wiki", "overview.md")); string(data) != "mine\n" {
		t.Fatalf("fill-gaps changed existing content: %q", data)
	}
	for name, result := range map[string]resultmodel.CommandResult{"refusal": refusal, "dry-run": dryRun, "fill-gaps": filled} {
		if hint := findingEvidence(result, "BKB-LEGACY-LOCATION"); !strings.Contains(hint, "git mv kb docs/kb") {
			t.Fatalf("%s does not carry the one-line move: %+v", name, result.Findings)
		}
	}
}

// Pins review finding F1: a docs/kb folder that is not a knowledge base (empty,
// or holding unrelated files) hid a real root kb/, so a bare bkb-init returned
// success and wrote a second scaffold under docs/.
func TestBKBInitWithoutTargetIgnoresDocsFolderThatIsNotAKnowledgeBase(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	runGitFixture(t, root, "config", "user.email", "fixture@example.invalid")
	runGitFixture(t, root, "config", "user.name", "Fixture")
	writeFixture(t, root, "kb/wiki/overview.md", "mine\n")
	writeFixture(t, root, "docs/kb/faq.md", "not a knowledge base\n")
	if err := os.MkdirAll(filepath.Join(root, "kb", "raw"), 0o755); err != nil {
		t.Fatal(err)
	}
	runGitFixture(t, root, "add", "kb/wiki/overview.md", "docs/kb/faq.md")
	runGitFixture(t, root, "commit", "-m", "baseline")

	dryRun := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--fill-gaps", "--dry-run"})
	if dryRun.Outcome != resultmodel.OutcomeSuccess || len(dryRun.Changes) == 0 {
		t.Fatalf("fill-gaps dry-run = %s: %+v", dryRun.Outcome, dryRun.Findings)
	}
	for _, change := range dryRun.Changes {
		if !strings.HasPrefix(change.Path, "kb/") {
			t.Fatalf("fill-gaps planned %q outside the existing kb/", change.Path)
		}
	}
	bare := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
	if bare.Outcome != resultmodel.OutcomeRefused || !resultHasFindingCode(bare, "BKB-INIT-EXISTS") {
		t.Fatalf("bare init beside a real kb/ = %s: %+v", bare.Outcome, bare.Findings)
	}
	entries, err := os.ReadDir(filepath.Join(root, "docs", "kb"))
	if err != nil || len(entries) != 1 || entries[0].Name() != "faq.md" {
		t.Fatalf("init wrote into docs/kb beside the real kb/: %v %v", entries, err)
	}
}

// Pins review finding F4: a root kb/ that holds raw/ but no wiki/ yet was
// filled in place by a bare bkb-init before the default moved; the new default
// must not create docs/kb beside it.
func TestBKBInitWithoutTargetFillsPartialLegacyRootFolderInPlace(t *testing.T) {
	root := t.TempDir()
	runGitFixture(t, root, "init")
	writeFixture(t, root, "kb/raw/inbox/note.md", "note\n")
	dryRun := handleBKBInit(commandruntime.ExecutionContext{RepositoryRoot: root}, []string{"--dry-run"})
	if dryRun.Outcome != resultmodel.OutcomeSuccess || len(dryRun.Changes) == 0 {
		t.Fatalf("dry-run = %s: %+v", dryRun.Outcome, dryRun.Findings)
	}
	for _, change := range dryRun.Changes {
		if !strings.HasPrefix(change.Path, "kb/") {
			t.Fatalf("bare init planned %q beside the partial root kb/", change.Path)
		}
	}
}
