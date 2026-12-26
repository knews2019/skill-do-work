package hookcommands

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestSessionStartRendersExactBanner(t *testing.T) {
	repository := t.TempDir()
	skillRoot := filepath.Join(t.TempDir(), "skill")
	if err := os.MkdirAll(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 9.8.7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(repository, "do-work", "queue"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"REQ-001-one.md", "REQ-002-two.md"} {
		if err := os.WriteFile(filepath.Join(repository, "do-work", "queue", name), []byte("---\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
	want := "do-work v9.8.7 loaded. 2 pending REQ(s). Say 'do-work help' for commands.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
		t.Fatalf("output=%#v, want %q", result.ProtocolOutput, want)
	}
}

const sessionStartFixtureBanner = "do-work v9.8.7 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n"

// One transcript record per compaction, in the shape Claude Code 2.1.358 writes to disk.
const compactionRecord = `{"parentUuid":null,"isSidechain":false,"type":"system","subtype":"compact_boundary","content":"Conversation compacted","isMeta":false,"level":"info","compactMetadata":{"trigger":"auto","preTokens":155000}}` + "\n"

// The hook runs before the newest compaction is on disk, so a session with two compactions
// has one record and a session with three has two.
func TestSessionStartNamesSessionHandoffFromTheThirdCompaction(t *testing.T) {
	for _, testCase := range []struct {
		name            string
		recordsOnDisk   int
		wantHandoffLine string
	}{
		{name: "two compactions", recordsOnDisk: 1},
		{name: "three compactions", recordsOnDisk: 2, wantHandoffLine: "do-work: tell the user in your next reply: the history of this session has been shortened 3 times. To continue in a fresh session, the user can say 'session-handoff'.\n"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			transcriptPath := writeSessionTranscript(t, strings.Repeat(compactionRecord, testCase.recordsOnDisk))
			output := sessionStartOutput(t, strings.NewReader(sessionStartInput("compact", transcriptPath)))
			if want := sessionStartFixtureBanner + testCase.wantHandoffLine; output != want {
				t.Fatalf("output=%q, want %q", output, want)
			}
		})
	}
}

// The transcripts that exist hold enough marker text for three compactions, so a skipped source,
// type or read-error check would print the line.
func TestSessionStartStaysSilentWithoutAReliableCompactionCount(t *testing.T) {
	twoRecords := strings.Repeat(compactionRecord, 2)
	compactedTranscript := writeSessionTranscript(t, twoRecords)
	quotedMarkers := compactionRecord +
		`{"type":"user","message":{"role":"user","content":"{\"type\":\"system\",\"subtype\":\"compact_boundary\"}"}}` + "\n" +
		`{"type":"user","toolUseResult":{"type":"system","subtype":"compact_boundary"}}` + "\n" +
		`{"type":"system","subtype":"compact_boundary"` + "\n"
	overlongLine := `{"type":"user","message":"` + strings.Repeat("x", 16*1024*1024) + `"}` + "\n"

	for _, testCase := range []struct {
		name  string
		input string
	}{
		{name: "no input", input: ""},
		{name: "bad JSON", input: `{"source":"compact","transcript_path":"` + compactedTranscript + `"`},
		{name: "another source", input: sessionStartInput("resume", compactedTranscript)},
		{name: "no transcript path", input: `{"source":"compact"}`},
		{name: "missing transcript", input: sessionStartInput("compact", compactedTranscript+".missing")},
		{name: "quoted, nested and cut-off markers", input: sessionStartInput("compact", writeSessionTranscript(t, quotedMarkers))},
		{name: "line too long to read", input: sessionStartInput("compact", writeSessionTranscript(t, twoRecords+overlongLine))},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			if output := sessionStartOutput(t, strings.NewReader(testCase.input)); output != sessionStartFixtureBanner {
				t.Fatalf("output=%q, want only the banner", output)
			}
		})
	}
}

// Run by hand, the hook inherits a terminal or an open pipe that never sends anything.
func TestSessionStartDoesNotWaitForInputThatNeverComes(t *testing.T) {
	openInput, inputWriter := io.Pipe()
	defer inputWriter.Close()
	rescueTimer := time.AfterFunc(10*time.Second, func() { inputWriter.Close() })

	output := sessionStartOutput(t, openInput)
	if !rescueTimer.Stop() {
		t.Fatal("session-start waited until the open input was closed")
	}
	if output != sessionStartFixtureBanner {
		t.Fatalf("output=%q, want only the banner", output)
	}
}

func sessionStartOutput(t *testing.T, input io.Reader) string {
	t.Helper()
	repository, skillRoot := setupSessionStartFixture(t)
	handler := Handlers(input)[CommandSessionStart]
	result := handler(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot})
	return valueOrEmpty(result.ProtocolOutput)
}

func sessionStartInput(source, transcriptPath string) string {
	return fmt.Sprintf(`{"session_id":"a9e8e041","transcript_path":%q,"cwd":"/project","hook_event_name":"SessionStart","source":%q}`, transcriptPath, source)
}

func writeSessionTranscript(t *testing.T, contents string) string {
	t.Helper()
	transcriptPath := filepath.Join(t.TempDir(), "session.jsonl")
	if err := os.WriteFile(transcriptPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return transcriptPath
}

func TestSessionStartProjectsOneUnfinishedFinalizationLineReadOnly(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		requestID string
		wantLine  string
		setupTail func(t *testing.T, repository string) string
	}{
		{
			name:      "journal",
			requestID: "REQ-710",
			wantLine:  "do-work: unfinished finalization for REQ-710 — 'do-work run' resumes it; 'do-work run-with-recovery' if this checkout is the only writer.\n",
			setupTail: func(t *testing.T, repository string) string {
				t.Helper()
				command := exec.Command("git", "-C", repository, "rev-parse", "--git-path", "do-work-finalization")
				output, err := command.Output()
				if err != nil {
					t.Fatal(err)
				}
				journalRoot := strings.TrimSpace(string(output))
				if !filepath.IsAbs(journalRoot) {
					journalRoot = filepath.Join(repository, journalRoot)
				}
				if err := os.MkdirAll(journalRoot, 0o700); err != nil {
					t.Fatal(err)
				}
				journalPath := filepath.Join(journalRoot, "REQ-710.json")
				if err := os.WriteFile(journalPath, []byte("{\"phase\":\"lifecycle_applied\",\"manifest\":{\"request_id\":\"REQ-710\"}}\n"), 0o600); err != nil {
					t.Fatal(err)
				}
				return journalPath
			},
		},
		{
			name:      "archived-without-commit",
			requestID: "REQ-711",
			wantLine:  "do-work: REQ-711 has no recorded commit. Check Git history and verify the hash manually.\n",
			setupTail: func(t *testing.T, repository string) string {
				t.Helper()
				requestPath := filepath.Join(repository, "do-work", "archive", "REQ-711-tail.md")
				if err := os.MkdirAll(filepath.Dir(requestPath), 0o755); err != nil {
					t.Fatal(err)
				}
				contents := "---\nid: REQ-711\nstatus: completed\ncreated_at: 2026-09-01T00:00:00Z\ncommit:\n---\n## Implementation Summary\n- `src/x.go` (modified)\n\n## Qualification\nVerified\n"
				if err := os.WriteFile(requestPath, []byte(contents), 0o600); err != nil {
					t.Fatal(err)
				}
				return requestPath
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repository := t.TempDir()
			skillRoot := filepath.Join(t.TempDir(), "skill")
			if err := os.MkdirAll(filepath.Join(repository, "do-work", "queue"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 9.8.7\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			runHookGit(t, repository, "init", "-q")
			tailPath := testCase.setupTail(t, repository)
			before, err := os.ReadFile(tailPath)
			if err != nil {
				t.Fatal(err)
			}

			result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
			want := "do-work v9.8.7 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n" + testCase.wantLine
			if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
				t.Fatalf("output=%q, want %q", valueOrEmpty(result.ProtocolOutput), want)
			}
			tailFindingCount := 0
			for _, finding := range result.Findings {
				if finding.Code == "UNFINISHED-FINALIZATION" || finding.Code == "ARCHIVED-WITHOUT-COMMIT" {
					tailFindingCount++
				}
			}
			if tailFindingCount != 1 {
				t.Fatalf("typed tail findings = %d: %+v", tailFindingCount, result.Findings)
			}
			after, err := os.ReadFile(tailPath)
			if err != nil || string(after) != string(before) {
				t.Fatalf("session-start changed tail bytes: err=%v before=%q after=%q", err, before, after)
			}
		})
	}
}

func TestSessionStartProjectsMalformedAndUnreadableJournalEvidence(t *testing.T) {
	for _, testCase := range []struct {
		name      string
		requestID string
		writeTail func(t *testing.T, journalPath string)
	}{
		{
			name:      "malformed",
			requestID: "REQ-712",
			writeTail: func(t *testing.T, journalPath string) {
				t.Helper()
				if err := os.WriteFile(journalPath, []byte("{malformed\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
		},
		{
			name:      "unreadable",
			requestID: "REQ-713",
			writeTail: func(t *testing.T, journalPath string) {
				t.Helper()
				if err := os.Symlink("missing-journal", journalPath); err != nil {
					t.Fatal(err)
				}
			},
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			repository, skillRoot := setupSessionStartFixture(t)
			runHookGit(t, repository, "init", "-q")
			journalRoot := runHookGitOutput(t, repository, "rev-parse", "--git-path", "do-work-finalization")
			if !filepath.IsAbs(journalRoot) {
				journalRoot = filepath.Join(repository, journalRoot)
			}
			if err := os.MkdirAll(journalRoot, 0o700); err != nil {
				t.Fatal(err)
			}
			testCase.writeTail(t, filepath.Join(journalRoot, testCase.requestID+".json"))

			result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
			want := "do-work v9.8.7 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n" +
				"do-work: unfinished finalization for " + testCase.requestID + " — 'do-work run' resumes it; 'do-work run-with-recovery' if this checkout is the only writer.\n"
			if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
				t.Fatalf("output=%q, want %q", valueOrEmpty(result.ProtocolOutput), want)
			}
			finding, found := findingForRequest(result, testCase.requestID)
			if !found || finding.Code != "UNFINISHED-FINALIZATION" || !strings.Contains(strings.Join(finding.Evidence, " "), "inspection failed") {
				t.Fatalf("typed malformed/unreadable evidence missing: %+v", result.Findings)
			}
		})
	}
}

func TestSessionStartProjectsArchiveGitInventoryFailure(t *testing.T) {
	repository, skillRoot := setupSessionStartFixture(t)
	runHookGit(t, repository, "init", "-q")
	requestPath := filepath.Join(repository, "do-work", "archive", "REQ-714-tail.md")
	if err := os.MkdirAll(filepath.Dir(requestPath), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "---\nid: REQ-714\nstatus: completed\ncreated_at: 2026-09-01T00:00:00Z\ncommit:\n---\n"
	if err := os.WriteFile(requestPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	gitDirectory := runHookGitOutput(t, repository, "rev-parse", "--git-dir")
	if !filepath.IsAbs(gitDirectory) {
		gitDirectory = filepath.Join(repository, gitDirectory)
	}
	if err := os.WriteFile(filepath.Join(gitDirectory, "index"), []byte("invalid index\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
	want := "do-work v9.8.7 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n" +
		"do-work: unfinished finalization for REQ-714 — 'do-work run' resumes it; 'do-work run-with-recovery' if this checkout is the only writer.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
		t.Fatalf("output=%q, want %q", valueOrEmpty(result.ProtocolOutput), want)
	}
	finding, found := findingForRequest(result, "REQ-714")
	if !found || finding.Code != "FINALIZATION-TAIL-INSPECTION-FAILED" || !strings.Contains(strings.Join(finding.Evidence, " "), "Git inventory failed") {
		t.Fatalf("typed Git-inventory failure missing: %+v", result.Findings)
	}
	after, err := os.ReadFile(requestPath)
	if err != nil || string(after) != contents {
		t.Fatalf("Git-inventory failure changed archived request: err=%v after=%q", err, after)
	}
}

func TestSessionStartOmitsTailLineForCommittedBlankProvenanceArchive(t *testing.T) {
	repository, skillRoot := setupSessionStartFixture(t)
	runHookGit(t, repository, "init", "-q")
	runHookGit(t, repository, "config", "user.email", "fixture@example.invalid")
	runHookGit(t, repository, "config", "user.name", "Fixture")
	requestPath := filepath.Join(repository, "do-work", "archive", "REQ-715-clean.md")
	if err := os.MkdirAll(filepath.Dir(requestPath), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "---\nid: REQ-715\nstatus: completed\ncreated_at: 2026-09-01T00:00:00Z\ncommit:\n---\n"
	if err := os.WriteFile(requestPath, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	runHookGit(t, repository, "add", "do-work/archive/REQ-715-clean.md")
	runHookGit(t, repository, "commit", "-qm", "committed blank provenance")

	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
	want := "do-work v9.8.7 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
		t.Fatalf("output=%q, want %q", valueOrEmpty(result.ProtocolOutput), want)
	}
	if _, found := findingForRequest(result, "REQ-715"); found {
		t.Fatalf("committed blank-provenance archive produced tail finding: %+v", result.Findings)
	}
	if status := runHookGitOutput(t, repository, "status", "--porcelain=v1"); status != "" {
		t.Fatalf("SessionStart changed committed archive fixture: %q", status)
	}
}

func TestSessionStartCombinesReservationAndTimestampHousekeeping(t *testing.T) {
	repository := t.TempDir()
	skillRoot := filepath.Join(t.TempDir(), "skill")
	if err := os.MkdirAll(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 9.8.7\n"), 0o600)
	queueRoot := filepath.Join(repository, "do-work", "queue")
	reservationRoot := filepath.Join(repository, "do-work", ".req-reservations")
	if err := os.MkdirAll(queueRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(reservationRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	requestPath := filepath.Join(queueRoot, "REQ-001-fixture.md")
	requestBytes := []byte("---\nid: REQ-001\nstatus: pending\ncreated_at: 2093-01-01T00:00:00Z\n---\nbody\n")
	_ = os.WriteFile(requestPath, requestBytes, 0o600)
	runHookGit(t, repository, "init", "-q")
	runHookGit(t, repository, "config", "user.email", "fixture@example.invalid")
	runHookGit(t, repository, "config", "user.name", "Fixture")
	runHookGit(t, repository, "add", "do-work/queue/REQ-001-fixture.md")
	runHookGit(t, repository, "commit", "-qm", "land request")
	_ = os.WriteFile(requestPath, append(requestBytes, []byte("dirty\n")...), 0o600)
	_ = os.WriteFile(filepath.Join(reservationRoot, "REQ-001"), nil, 0o600)
	mtime := time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC)
	_ = os.Chtimes(requestPath, mtime, mtime)
	originalClock := hookClock
	hookClock = func() time.Time { return time.Date(2026, 9, 1, 12, 0, 0, 0, time.UTC) }
	t.Cleanup(func() { hookClock = originalClock })

	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
	want := "do-work v9.8.7 loaded. 1 pending REQ(s). Say 'do-work help' for commands.\n" +
		"do-work: removed 1 stale REQ reservation marker(s) from do-work/.req-reservations/ — stage and commit the deletion(s).\n" +
		"do-work: repaired do-work/queue/REQ-001-fixture.md created_at: 2093-01-01T00:00:00Z -> 2026-08-10T12:00:00Z (file mtime)\n" +
		"do-work: repaired 1 detectably wrong timestamp(s) — review and commit the correction(s) with the next housekeeping commit.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
		t.Fatalf("output=%q, want %q", valueOrEmpty(result.ProtocolOutput), want)
	}
	if len(result.Changes) != 2 {
		t.Fatalf("typed JSON seam lost housekeeping changes: %+v", result.Changes)
	}
	if _, err := os.Stat(filepath.Join(reservationRoot, "REQ-001")); !os.IsNotExist(err) {
		t.Fatalf("reservation survived: %v", err)
	}
	updated, _ := os.ReadFile(requestPath)
	if !strings.Contains(string(updated), "created_at: 2026-08-10T12:00:00Z") {
		t.Fatalf("timestamp was not repaired:\n%s", updated)
	}
}

func runHookGit(t *testing.T, repository string, arguments ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repository}, arguments...)...)
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", arguments, err, output)
	}
}

func runHookGitOutput(t *testing.T, repository string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", repository}, arguments...)...)
	output, err := command.Output()
	if err != nil {
		t.Fatalf("git %v: %v", arguments, err)
	}
	return strings.TrimSpace(string(output))
}

func setupSessionStartFixture(t *testing.T) (string, string) {
	t.Helper()
	repository := t.TempDir()
	skillRoot := filepath.Join(t.TempDir(), "skill")
	if err := os.MkdirAll(filepath.Join(repository, "do-work", "queue"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 9.8.7\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return repository, skillRoot
}

func findingForRequest(result resultmodel.CommandResult, requestID string) (resultmodel.CommandFinding, bool) {
	for _, finding := range result.Findings {
		for _, affectedID := range finding.AffectedIDs {
			if affectedID == requestID {
				return finding, true
			}
		}
	}
	return resultmodel.CommandFinding{}, false
}

func TestSessionStartPreservesMultipleVersionLineQuirk(t *testing.T) {
	repository := t.TempDir()
	if err := os.Mkdir(filepath.Join(repository, "do-work"), 0o755); err != nil {
		t.Fatal(err)
	}
	skillRoot := t.TempDir()
	if err := os.Mkdir(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 1\n**Current version**: 2\n"), 0o600)
	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root=" + skillRoot}, strings.NewReader(""))
	want := "do-work v1\n2 loaded. 0 pending REQ(s). Say 'do-work help' for commands.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != want {
		t.Fatalf("output=%#v, want %q", result.ProtocolOutput, want)
	}
}

func TestRetainedSessionStartDifferentialTimestampRefusalShape(t *testing.T) {
	repository := t.TempDir()
	skillRoot := filepath.Join(t.TempDir(), "skill")
	if err := os.MkdirAll(filepath.Join(skillRoot, "actions"), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(skillRoot, "actions", "version.md"), []byte("**Current version**: 9.8.7\n"), 0o600)
	queueRoot := filepath.Join(repository, "do-work", "queue")
	if err := os.MkdirAll(queueRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(filepath.Join(queueRoot, "REQ-009-refused.md"), []byte("---\nid: REQ-009\nstatus: pending\ncreated_at: 2093-01-01T00:00:00.123Z\n---\n"), 0o600)
	result := handleSessionStart(commandruntime.ExecutionContext{RepositoryRoot: repository}, []string{"--skill-root", skillRoot}, strings.NewReader(""))
	wantOutput := "do-work v9.8.7 loaded. 1 pending REQ(s). Say 'do-work help' for commands.\n"
	if result.ProtocolOutput == nil || *result.ProtocolOutput != wantOutput || len(result.Changes) != 0 {
		t.Fatalf("refusal protocol/effects drifted: %+v", result)
	}
	codes := map[string]bool{}
	for _, finding := range result.Findings {
		codes[finding.Code] = true
	}
	if !codes["TIMESTAMP-REPAIR-REFUSED"] || !codes["TIMESTAMP-FUTURE"] {
		t.Fatalf("typed refusal findings missing: %+v", result.Findings)
	}
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
