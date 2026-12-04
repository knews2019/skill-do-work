package finalization

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestRecoverFinalizationResumesJournalAfterLifecycleInterruption(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	queuePath := "do-work/queue/REQ-700.md"
	requestPath := "do-work/working/REQ-700.md"
	checkpointPath := "do-work/CHECKPOINT.md"
	writeFinalizationFile(t, repositoryRoot, queuePath, "---\nid: REQ-700\ntitle: Fixture\nstatus: pending\n---\nBody\n")
	writeFinalizationFile(t, repositoryRoot, checkpointPath, "# Session Checkpoint\n\n## In Progress (interrupted)\n")
	writeFinalizationFile(t, repositoryRoot, "implementation.txt", "before\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	claim := requeststate.Handlers()["claim"](commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{
		"REQ-700", "--request-path", queuePath, "--provenance", "default", "--writer", "host:/repo", "--commit", "--at", "2026-09-02T08:00:00Z",
	})
	if claim.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("claim result = %#v", claim)
	}
	if subject := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "log", "-1", "--format=%s")); subject != "[REQ-700] claim request lifecycle" {
		t.Fatalf("claim commit subject = %q", subject)
	}
	writeFinalizationFile(t, repositoryRoot, "implementation.txt", "after\n")
	writeFinalizationFile(t, repositoryRoot, requestPath, readFinalizationFile(t, repositoryRoot, requestPath)+"\n## Review\n\nApproved after the claim commit.\n")

	manifest := Manifest{
		RequestID: "REQ-700", RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "complete",
		TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z",
		ExpectedRequestSHA256: digestFile(t, repositoryRoot, requestPath), ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath),
		CommitPaths:    []string{requestPath, "do-work/archive/REQ-700.md", checkpointPath, "implementation.txt"},
		CommitMessage:  "[REQ-700] finalize fixture",
		ProvenanceMode: ProvenancePrimaryCommit,
	}
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, manifestBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	previousHook := afterFinalizationPhase
	afterFinalizationPhase = func(phase Phase) error {
		if phase == PhaseLifecycleApplied {
			return context.Canceled
		}
		return nil
	}
	first := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
	afterFinalizationPhase = previousHook
	t.Cleanup(func() { afterFinalizationPhase = previousHook })
	if first.Outcome != resultmodel.OutcomeRolledBack || first.Finalization == nil || first.Rollback.Status != resultmodel.RollbackSucceeded {
		t.Fatalf("interrupted result = %#v", first)
	}

	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if recovered.Outcome != resultmodel.OutcomeSuccess || recovered.Finalization == nil || !recovered.Finalization.Resumed {
		t.Fatalf("recovered result = %#v", recovered)
	}
	primary := recovered.Finalization.PrimaryCommit
	metadata := recovered.Finalization.MetadataCommit
	if primary == "" || metadata == "" || primary == metadata {
		t.Fatalf("commit hashes primary=%q metadata=%q", primary, metadata)
	}
	archived := readFinalizationFile(t, repositoryRoot, "do-work/archive/REQ-700.md")
	if !strings.Contains(archived, "status: completed") || !strings.Contains(archived, "commit: "+primary) {
		t.Fatalf("archived request lacks terminal provenance:\n%s", archived)
	}
	if got := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "show", primary+":implementation.txt")); got != "after" {
		t.Fatalf("primary implementation bytes = %q", got)
	}
	journalPath, _, err := journalLocations(repositoryRoot, "REQ-700")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(journalPath); !os.IsNotExist(err) {
		t.Fatalf("journal remains after recovery: %v", err)
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain=v1"); status != "" {
		t.Fatalf("recovery left dirt: %q", status)
	}
}

func TestReadJournalRejectsNoncanonicalPayloadDirectory(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	journalPath, _, err := journalLocations(repositoryRoot, "REQ-701")
	if err != nil {
		t.Fatal(err)
	}
	journal := Journal{
		Version: journalVersion, Phase: PhasePrepared, JournalPath: journalPath, PayloadDirectory: repositoryRoot,
		Manifest: Manifest{
			RequestID: "REQ-701", RequestPath: "do-work/working/REQ-701.md", WriterLabel: "writer", Transition: "complete",
			TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: strings.Repeat("a", 64),
			ExpectedCheckpointSHA256: strings.Repeat("b", 64), CommitPaths: []string{"one"}, CommitMessage: "commit",
			ProvenanceMode: ProvenancePrimaryCommit,
		},
	}
	journal.ImageSetSHA256 = journalImageDigest(&journal)
	contents, _ := json.Marshal(journal)
	if err := os.WriteFile(journalPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readJournal(repositoryRoot, journalPath); err == nil || !strings.Contains(err.Error(), "payload directory") {
		t.Fatalf("unsafe journal error = %v", err)
	}
}

// finalizationRepositoryTemplate is an initialized, configured, empty repository built
// once for the whole test binary and copied per fixture.
//
// This package calls newFinalizationRepository 55 times. Building each fixture with
// `git init` and two `git config` runs cost three subprocess spawns every time, and
// subprocess spawning — not the assertions — is what put this package's largest test
// files near the gate's 30s per-file duration budget. One directory copy over the ten
// small files a template-free `git init` produces replaces all three (REQ-574).
var (
	finalizationRepositoryTemplate string

	semanticLegacyTemplateOnce sync.Once
	semanticLegacyTemplateRoot string
	semanticLegacyOwnedPaths   []string

	plannedFinalizationTemplateOnce     sync.Once
	plannedFinalizationTemplateRoot     string
	plannedFinalizationSeedCommit       string
	plannedFinalizationRequestSHA256    string
	plannedFinalizationCheckpointSHA256 string
)

func TestMain(m *testing.M) {
	templateRoot, err := os.MkdirTemp("", "finalization-git-template-")
	if err != nil {
		fmt.Fprintf(os.Stderr, "finalization fixture template: %v\n", err)
		os.Exit(1)
	}
	finalizationRepositoryTemplate = templateRoot
	// `--template=` empty skips the sample hooks git would otherwise copy in, which is
	// most of the files a fresh .git holds and none of what these tests read.
	for _, arguments := range [][]string{
		{"init", "-q", "--template=", "-b", "main"},
		{"config", "user.name", "Finalization Fixture"},
		{"config", "user.email", "finalization@example.invalid"},
	} {
		command := exec.Command("git", append([]string{"-C", templateRoot}, arguments...)...)
		if output, err := command.CombinedOutput(); err != nil {
			fmt.Fprintf(os.Stderr, "finalization fixture template: git %v: %v: %s\n", arguments, err, output)
			os.RemoveAll(templateRoot)
			os.Exit(1)
		}
	}
	// `--template=` also skips .git/hooks, which an ordinary `git init` always creates
	// and which TestRecoverFinalizationResumesAfterRealPreCommitHookFailure writes a
	// real hook into. Recreate the empty directory so a copied fixture is shaped like
	// a repository git made.
	if err := os.MkdirAll(filepath.Join(templateRoot, ".git", "hooks"), 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "finalization fixture template hooks: %v\n", err)
		os.RemoveAll(templateRoot)
		os.Exit(1)
	}
	code := m.Run()
	for _, root := range lazyFinalizationTempRoots() {
		_ = os.RemoveAll(root)
	}
	os.RemoveAll(templateRoot)
	os.Exit(code)
}

// finalizationTempRoots lists the folders the lazy fixtures create after TestMain starts: the
// shared CLI build folder and both repository templates. A root is registered right after
// os.MkdirTemp returns, before any copy or seeding that can t.Fatal, so TestMain removes a
// half-built folder too (REQ-783). The template path variables stay unset until seeding
// succeeds, so tests never read a partial template.
var (
	finalizationTempRootsMutex sync.Mutex
	finalizationTempRoots      []string
)

func registerFinalizationTempRoot(root string) {
	finalizationTempRootsMutex.Lock()
	defer finalizationTempRootsMutex.Unlock()
	finalizationTempRoots = append(finalizationTempRoots, root)
}

func lazyFinalizationTempRoots() []string {
	finalizationTempRootsMutex.Lock()
	defer finalizationTempRootsMutex.Unlock()
	return append([]string(nil), finalizationTempRoots...)
}

func initSemanticLegacyTemplate(t testing.TB) {
	semanticLegacyTemplateOnce.Do(func() {
		root, err := os.MkdirTemp("", "finalization-semantic-legacy-template-")
		if err != nil {
			t.Fatalf("create semantic legacy template dir: %v", err)
		}
		registerFinalizationTempRoot(root)
		if err := os.CopyFS(root, os.DirFS(finalizationRepositoryTemplate)); err != nil {
			t.Fatalf("copy base repo template to semantic legacy template: %v", err)
		}
		fixture := buildSemanticLegacyFixture(t, root)
		semanticLegacyTemplateRoot = root
		semanticLegacyOwnedPaths = fixture.ownedPaths
	})
}

func initPlannedFinalizationTemplate(t testing.TB) {
	plannedFinalizationTemplateOnce.Do(func() {
		root, err := os.MkdirTemp("", "finalization-planned-template-")
		if err != nil {
			t.Fatalf("create planned finalization template dir: %v", err)
		}
		registerFinalizationTempRoot(root)
		if err := os.CopyFS(root, os.DirFS(finalizationRepositoryTemplate)); err != nil {
			t.Fatalf("copy base repo template to planned finalization template: %v", err)
		}
		requestPath := "do-work/working/REQ-720.md"
		checkpointPath := "do-work/CHECKPOINT.md"
		writeFinalizationFile(t, root, requestPath, "---\nid: REQ-720\ntitle: Planned fixture\nstatus: claimed\nclaimed_at: 2026-09-02T08:00:00Z\ncommit:\n---\n\n## Implementation Summary\n- `implementation.txt` (modified)\n")
		writeFinalizationFile(t, root, checkpointPath, "# Session Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-720: Planned fixture — claimed now — writer: host:/repo\n")
		writeFinalizationFile(t, root, "implementation.txt", "before\n")
		runFinalizationGit(t, root, "add", ".")
		runFinalizationGit(t, root, "commit", "-qm", "seed")
		seedCommit := strings.TrimSpace(runFinalizationGit(t, root, "rev-parse", "--short=12", "HEAD"))
		writeFinalizationFile(t, root, "implementation.txt", "after\n")

		plannedFinalizationTemplateRoot = root
		plannedFinalizationSeedCommit = seedCommit
		plannedFinalizationRequestSHA256 = digestFile(t, root, requestPath)
		plannedFinalizationCheckpointSHA256 = digestFile(t, root, checkpointPath)
	})
}

func newFinalizationRepository(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(finalizationRepositoryTemplate)); err != nil {
		t.Fatalf("copy finalization fixture template: %v", err)
	}
	return root
}

func runFinalizationGit(t testing.TB, root string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root}, arguments...)...)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", arguments, err, output)
	}
	return string(output)
}

func writeFinalizationFile(t testing.TB, root, path, contents string) {
	t.Helper()
	absolute := filepath.Join(root, filepath.FromSlash(path))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolute, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFinalizationFile(t testing.TB, root, path string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return string(contents)
}

func digestFile(t testing.TB, root, path string) string {
	t.Helper()
	contents, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	return digestBytes(contents)
}

// finalizationTempCleanupChildVariable names the row a re-executed test binary plays for
// TestFinalizationSharedTempDirCleanup. Unset means the process is an ordinary test run.
const finalizationTempCleanupChildVariable = "REQ783_FINALIZATION_CLEANUP_ROW"

// TestFinalizationSharedTempDirCleanup catches three leaks in this package's shared temp
// folders (REQ-783): testCLIBinary's do-work-cli-test-* folder, which TestMain never removed,
// and the two lazy repository templates, whose paths were recorded only after seeding, so a
// failing `git add` left a half-built template behind. Each row re-runs this package's test
// binary against a private temp root and requires the root to be empty after it exits. The
// setup-fail rows break git with GIT_CONFIG_COUNT=invalid after TestMain built its template.
func TestFinalizationSharedTempDirCleanup(t *testing.T) {
	if row := os.Getenv(finalizationTempCleanupChildVariable); row != "" {
		runFinalizationTempCleanupChild(t, row)
		return
	}
	if testing.Short() || os.Getenv("DO_WORK_HEAVY_TESTS") != "1" {
		t.Skip("go-run integration is heavy-only")
	}
	setupFailureMarkers := []string{"git [add .]", "GIT_CONFIG_COUNT", "--- FAIL: TestFinalizationSharedTempDirCleanup"}
	rows := []struct {
		name       string
		wantStatus int
		wantOutput []string
	}{
		{"pass", 0, []string{"REQ783-FINALIZATION-BUILD-COMPLETE row=pass", "REQ783-FINALIZATION-TEMPLATES-READY row=pass", "--- PASS: TestFinalizationSharedTempDirCleanup"}},
		{"fail", 1, []string{"REQ783-FINALIZATION-BUILD-COMPLETE row=fail", "REQ783-FINALIZATION-INTENTIONAL-FAILURE", "--- FAIL: TestFinalizationSharedTempDirCleanup"}},
		{"semantic-setup-fail", 1, setupFailureMarkers},
		{"planned-setup-fail", 1, setupFailureMarkers},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			privateRoot := t.TempDir()
			runContext, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
			defer cancel()
			executable, err := os.Executable()
			if err != nil {
				t.Fatalf("locate test binary: %v", err)
			}
			command := exec.CommandContext(runContext, executable, "-test.run=^TestFinalizationSharedTempDirCleanup$", "-test.v")
			command.Env = append(os.Environ(), "TMPDIR="+privateRoot, "DO_WORK_HEAVY_TESTS=1", finalizationTempCleanupChildVariable+"="+row.name)
			output, runError := command.CombinedOutput()
			status := 0
			if runError != nil {
				exitError, isExit := runError.(*exec.ExitError)
				if !isExit {
					t.Fatalf("launch child: %v\n%s", runError, output)
				}
				status = exitError.ExitCode()
			}
			if status != row.wantStatus {
				t.Fatalf("child exit status = %d, want %d\n%s", status, row.wantStatus, output)
			}
			for _, marker := range row.wantOutput {
				if !strings.Contains(string(output), marker) {
					t.Fatalf("child output lacks %q\n%s", marker, output)
				}
			}
			entries, readError := os.ReadDir(privateRoot)
			if readError != nil {
				t.Fatalf("read private temp root: %v", readError)
			}
			if len(entries) != 0 {
				names := make([]string, len(entries))
				for index, entry := range entries {
					names[index] = entry.Name()
				}
				t.Fatalf("temp entries left after the test binary exited with status %d: %v", status, names)
			}
		})
	}
}

// requireUnderPrivateRoot fails the child unless path sits in a folder directly under the
// parent's private TMPDIR, so a child that built elsewhere cannot pass by leaving no residue.
func requireUnderPrivateRoot(t *testing.T, privateRoot, path string) {
	t.Helper()
	wantRoot, rootError := filepath.EvalSymlinks(privateRoot)
	gotRoot, pathError := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(path)))
	if rootError != nil || pathError != nil || wantRoot != gotRoot {
		t.Fatalf("%s is not in a folder directly under private root %s (%v, %v)", path, privateRoot, rootError, pathError)
	}
}

// runFinalizationTempCleanupChild is the body the re-executed binary runs. TestMain has
// already created the primary template inside the private root by the time it starts.
func runFinalizationTempCleanupChild(t *testing.T, row string) {
	privateRoot := os.Getenv("TMPDIR")
	if privateRoot == "" {
		t.Fatal("child mode needs the parent's private TMPDIR")
	}
	switch row {
	case "pass", "fail":
		binary := testCLIBinary(t)
		if _, err := os.Stat(binary); err != nil {
			t.Fatalf("built CLI binary missing: %v", err)
		}
		requireUnderPrivateRoot(t, privateRoot, binary)
		fmt.Printf("REQ783-FINALIZATION-BUILD-COMPLETE row=%s\n", row)
		if row == "fail" {
			t.Fatal("REQ783-FINALIZATION-INTENTIONAL-FAILURE")
		}
		initSemanticLegacyTemplate(t)
		initPlannedFinalizationTemplate(t)
		requireUnderPrivateRoot(t, privateRoot, filepath.Join(semanticLegacyTemplateRoot, "x"))
		requireUnderPrivateRoot(t, privateRoot, filepath.Join(plannedFinalizationTemplateRoot, "x"))
		fmt.Printf("REQ783-FINALIZATION-TEMPLATES-READY row=%s\n", row)
	case "semantic-setup-fail":
		t.Setenv("GIT_CONFIG_COUNT", "invalid")
		initSemanticLegacyTemplate(t)
		t.Fatal("semantic template setup returned although git add must fail")
	case "planned-setup-fail":
		t.Setenv("GIT_CONFIG_COUNT", "invalid")
		initPlannedFinalizationTemplate(t)
		t.Fatal("planned template setup returned although git add must fail")
	default:
		t.Fatalf("unknown child row %q", row)
	}
}
