package corehelpers

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestAssociationParserRetainsEveryClosedToken(t *testing.T) {
	contents := "## Implementation Summary\n- `one.go` and `two.go` (modified)\n"
	paths, _, err := allBacktickedPaths(t.TempDir(), contents, "Implementation Summary")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "one.go" || paths[1] != "two.go" {
		t.Fatalf("paths=%q", paths)
	}
}

// Before REQ-800 every backticked token on a Summary bullet was a claimed path, so
// a Go identifier or flag beside the real path raised QUALIFY-CLAIMED-PATH-MISSING.
// Each accepted row below is accepted by exactly one rule of backtickedTokenIsPath:
// docs/NOTES only by the slash, missing.go only by the extension, VERSION only by
// existing at the root, so disabling any one rule fails this test.
func TestBacktickedTokenIsPathOnlyWithSlashExtensionOrRootFile(t *testing.T) {
	repository := newGitFixture(t)
	for _, existing := range []string{"VERSION", "justfile", "CHANGELOG.md", ".gitattributes", "skills/x/y.go"} {
		absolute := filepath.Join(repository, filepath.FromSlash(existing))
		if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(absolute, []byte("fixture\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(repository, "build"), 0o755); err != nil {
		t.Fatal(err)
	}
	runFixtureGitCommand(t, repository, "add", ".")
	runFixtureGitCommand(t, repository, "commit", "-qm", "path rule fixture")
	accepted := []string{".gitattributes", "CHANGELOG.md", "VERSION", "docs/NOTES", "justfile", "missing.go", "skills/x/y.go"}
	rejected := []string{"RetryCommand", "renderThing", "--dry-run", "os.Lstat", "path.Match", "0.335.28", "x.Run()", "RETIRE-LESSONS-INDEX-BLOCKED", "LICENSE", "build"}
	requestPath := writeQualificationRequest(t, repository, append(append([]string{}, accepted...), rejected...))
	// The REQ's own example: one path and two prose tokens on a single bullet.
	absoluteRequest := filepath.Join(repository, filepath.FromSlash(requestPath))
	contents, err := os.ReadFile(absoluteRequest)
	if err != nil {
		t.Fatal(err)
	}
	contents = append(contents, "- `skills/x/y.go` (modified): adds `renderThing` and the `--dry-run` flag\n"...)
	if err := os.WriteFile(absoluteRequest, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	claimed := map[string]bool{}
	for _, finding := range result.Findings {
		switch finding.Code {
		case "QUALIFY-CLAIMED-PATH-MISSING", "QUALIFY-PATH-NOT-IN-DIFF":
			claimed[finding.AffectedPaths[0]] = true
		case "QUALIFY-SUMMARY-MALFORMED", "QUALIFY-SUMMARY-MISSING":
			t.Fatalf("summary refused: %#v", finding)
		}
	}
	for _, token := range accepted {
		if !claimed[token] {
			t.Errorf("%q was not read as a path", token)
		}
	}
	for _, token := range rejected {
		if claimed[token] {
			t.Errorf("%q was read as a path", token)
		}
	}
}

// REQ-792's archived Scope bullets (commit 9313114f) held five Go identifiers and
// one finding code in backticks, and its first scope-drift run refused on them.
func TestScopeDriftIgnoresBacktickedIdentifiersInScope(t *testing.T) {
	repository := t.TempDir()
	requestPath := "do-work/working/REQ-999-scope-identifiers.md"
	absolute := filepath.Join(repository, filepath.FromSlash(requestPath))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	contents := "---\nid: REQ-999\nstatus: claimed\n---\n\n## Scope\n\n**Files I will touch:**\n" +
		"- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modify) — rename and export `lessonsIndexRefresh` as `RefreshLessonsIndexTokens`, update its doc comment and the one call in `PlanMoveRewrites`; nothing else\n" +
		"- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modify) — map a helper refusal to `RETIRE-LESSONS-INDEX-BLOCKED`\n" +
		"- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modify) — new test `TestRetireRefreshesLessonsIndexTokensOfRewrittenSatellite` with six subtests\n\n" +
		"## Implementation Summary\n\n" +
		"- `skills/do-work/tools/do-work-cli/internal/markdownlinks/move_rewrites.go` (modified)\n" +
		"- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_plan.go` (modified) — calls `planLessonsIndexRefresh` after `planChanges`\n" +
		"- `skills/do-work/tools/do-work-cli/internal/cleanup/retire_test.go` (modified)\n"
	if err := os.WriteFile(absolute, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	result := handleScopeDrift(testContext(repository), []string{"--request-path", requestPath})
	if result.Outcome != "success" || len(result.Findings) != 0 {
		t.Fatalf("result=%#v", result)
	}
}

func TestQualificationArtifactDetectorFindsEveryMarkerWithoutMatchingItsSource(t *testing.T) {
	markers := []string{
		strings.Join([]string{"de", "bugger"}, ""),
		strings.Join([]string{"TO", "DO"}, ""),
		strings.Join([]string{"FIX", "ME"}, ""),
	}
	for _, marker := range markers {
		if !qualificationDebugArtifactPattern.MatchString("prefix " + marker + " suffix") {
			t.Errorf("marker %q was not detected", marker)
		}
	}
	source, err := os.ReadFile("checks.go")
	if err != nil {
		t.Fatal(err)
	}
	if qualificationDebugArtifactPattern.Match(source) {
		t.Fatal("artifact detector matches its own implementation source")
	}
}

func TestPreflightReportsMissingNodeAndPythonDependencies(t *testing.T) {
	repository := t.TempDir()
	if err := os.WriteFile(filepath.Join(repository, "package.json"), []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(repository, "requirements.txt"), []byte("fixture\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VIRTUAL_ENV", "")
	result := handlePreflight(testContext(repository), nil)
	if result.Outcome != "success" || !hasFinding(result, "PREFLIGHT-NODE-MODULES-MISSING") || !hasFinding(result, "PREFLIGHT-VIRTUALENV-MISSING") {
		t.Fatalf("result=%#v", result)
	}
}

func TestQualificationTreatsMovedMarkerAsWarningAndOrdersPaths(t *testing.T) {
	repository := newGitFixture(t)
	marker := strings.Join([]string{"TO", "DO"}, "")
	sourcePath := filepath.Join(repository, "artifact.go")
	if err := os.WriteFile(sourcePath, []byte(marker+"\nclean\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runFixtureGitCommand(t, repository, "add", "artifact.go")
	runFixtureGitCommand(t, repository, "commit", "-qm", "artifact baseline")
	if err := os.WriteFile(sourcePath, []byte("clean\n"+marker+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	requestPath := writeQualificationRequest(t, repository, []string{"artifact.go"})
	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	if result.Outcome != "success" || !hasFinding(result, "QUALIFY-DEBUG-ARTIFACT-RELOCATED") || hasFinding(result, "QUALIFY-DEBUG-ARTIFACT") {
		t.Fatalf("relocation result=%#v", result)
	}

	for _, path := range []string{"zeta.go", "alpha.go"} {
		if err := os.WriteFile(filepath.Join(repository, path), []byte(marker+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	requestPath = writeQualificationRequest(t, repository, []string{"zeta.go", "alpha.go"})
	result = handleQualify(testContext(repository), []string{"--request-path", requestPath})
	artifactPaths := []string{}
	for _, finding := range result.Findings {
		if finding.Code == "QUALIFY-DEBUG-ARTIFACT" {
			artifactPaths = append(artifactPaths, finding.AffectedPaths[0])
		}
	}
	if strings.Join(artifactPaths, ",") != "alpha.go,zeta.go" {
		t.Fatalf("artifact order=%q result=%#v", artifactPaths, result)
	}
}

func TestQualificationReporterLibraryRenameAndBinaryBoundaries(t *testing.T) {
	repository := newGitFixture(t)
	outputCall := strings.Join([]string{"console.", "log('x')"}, "")
	if err := os.WriteFile(filepath.Join(repository, "library.js"), []byte("export const value = 1;\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	runFixtureGitCommand(t, repository, "add", "library.js")
	runFixtureGitCommand(t, repository, "commit", "-qm", "library baseline")
	runFixtureGitCommand(t, repository, "mv", "library.js", "renamed.js")
	if err := os.WriteFile(filepath.Join(repository, "renamed.js"), []byte("process.exit(0);\n"+outputCall+";\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	reporter := "reporter.py"
	if err := os.WriteFile(filepath.Join(repository, reporter), []byte("sys.exit(0)\n"+strings.Join([]string{"pri", "nt('ok')\n"}, "")), 0o600); err != nil {
		t.Fatal(err)
	}
	binary := "fixture.bin"
	marker := strings.Join([]string{"FIX", "ME"}, "")
	if err := os.WriteFile(filepath.Join(repository, binary), append([]byte{0}, []byte(marker)...), 0o600); err != nil {
		t.Fatal(err)
	}
	requestPath := writeQualificationRequest(t, repository, []string{"renamed.js", reporter, binary})
	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	if !hasFinding(result, "QUALIFY-LIBRARY-OUTPUT") || !hasFinding(result, "QUALIFY-REPORTER-OUTPUT") {
		t.Fatalf("output boundaries=%#v", result)
	}
	for _, finding := range result.Findings {
		if finding.Code == "QUALIFY-DEBUG-ARTIFACT" && len(finding.AffectedPaths) > 0 && finding.AffectedPaths[0] == binary {
			t.Fatalf("binary content was scanned: %#v", finding)
		}
	}
}

func TestQualifyImplementationSummarySectionNotFound(t *testing.T) {
	repository := t.TempDir()
	requestPath := "do-work/working/REQ-999-no-summary.md"
	absolute := filepath.Join(repository, filepath.FromSlash(requestPath))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolute, []byte("---\nid: REQ-999\nstatus: claimed\n---\n\n## What\nNo summary here.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	if len(result.Findings) != 1 || result.Findings[0].Code != "QUALIFY-SUMMARY-MISSING" || strings.Join(result.Findings[0].Evidence, "|") != "Implementation Summary section not found" {
		t.Fatalf("result=%#v", result)
	}
}

func TestQualifyImplementationSummaryListsNoBacktickedPaths(t *testing.T) {
	repository := t.TempDir()
	requestPath := "do-work/working/REQ-999-no-paths.md"
	absolute := filepath.Join(repository, filepath.FromSlash(requestPath))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(absolute, []byte("---\nid: REQ-999\nstatus: claimed\n---\n\n## Implementation Summary\nNone, verification only\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	if len(result.Findings) != 1 || result.Findings[0].Code != "QUALIFY-SUMMARY-MISSING" || strings.Join(result.Findings[0].Evidence, "|") != "Implementation Summary lists no backticked file paths" {
		t.Fatalf("result=%#v", result)
	}
}

func writeQualificationRequest(t *testing.T, repository string, paths []string) string {
	t.Helper()
	relative := "do-work/working/REQ-999-qualification.md"
	absolute := filepath.Join(repository, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(absolute), 0o755); err != nil {
		t.Fatal(err)
	}
	var summary strings.Builder
	for _, path := range paths {
		fmt.Fprintf(&summary, "- `%s` (modified)\n", path)
	}
	contents := "---\nid: REQ-999\nstatus: claimed\n---\n\n## AI Execution State (P-A-U Loop)\n- [x] **[PLAN]:** done\n- [x] **[APPLY]:** done\n- [x] **[UNIFY]:** done\n\n## Implementation Summary\n" + summary.String()
	if err := os.WriteFile(absolute, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return relative
}

// writeCountingBaselineScript writes a baseline command that records every invocation and
// exits with redExitStatus on its first `redRunCount` runs, then zero.
func writeCountingBaselineScript(t *testing.T, repository string, redRunCount int, redExitStatus int) (scriptPath string, counterPath string) {
	t.Helper()
	counterPath = filepath.Join(repository, "baseline-invocation-count.txt")
	scriptPath = filepath.Join(repository, "counting-baseline.sh")
	script := fmt.Sprintf(`#!/usr/bin/env bash
set -u
printf 'x' >> %q
invocation_count=$(( $(wc -c < %q) ))
echo "baseline run $invocation_count"
if [ "$invocation_count" -le %d ]; then
  exit %d
fi
exit 0
`, counterPath, counterPath, redRunCount, redExitStatus)
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return scriptPath, counterPath
}

func readBaselineInvocationCount(t *testing.T, counterPath string) int {
	t.Helper()
	contents, err := os.ReadFile(counterPath)
	if err != nil {
		t.Fatal(err)
	}
	return len(contents)
}

// A missing baseline executable cannot yield a test result on a second launch.
func TestPreflightDoesNotRetryAnUnlaunchableCommand(t *testing.T) {
	repository := t.TempDir()
	result := handlePreflight(testContext(repository), []string{filepath.Join(repository, "missing-test-command")})
	if !hasFinding(result, "PREFLIGHT-BASELINE-NOT-LAUNCHED") || hasFinding(result, "PREFLIGHT-BASELINE-RETRIED") {
		t.Fatalf("unlaunchable baseline findings = %v", result.Findings)
	}
}

// REQ-559: a red baseline is rerun once before anything classifies it, and only the rerun
// is recorded — the transient failure that cost REQ-548 a whole repair lifecycle.
func TestPreflightRerunsRedBaselineOnceAndRecordsOnlyTheRerun(t *testing.T) {
	repository := t.TempDir()
	scriptPath, counterPath := writeCountingBaselineScript(t, repository, 1, 3)

	result := handlePreflight(testContext(repository), []string{"bash", scriptPath})

	if invocations := readBaselineInvocationCount(t, counterPath); invocations != 2 {
		t.Fatalf("baseline command ran %d times, want exactly 2 (one run plus one retry)", invocations)
	}
	if !hasFinding(result, "PREFLIGHT-BASELINE-RETRIED") || hasFinding(result, "PREFLIGHT-BASELINE-RED") {
		t.Fatalf("result=%#v", result)
	}
	var record baselineRecord
	recordBytes, err := os.ReadFile(filepath.Join(repository, "do-work", "working", "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(recordBytes, &record); err != nil {
		t.Fatal(err)
	}
	if record.ExitStatus != 0 || !record.Launched {
		t.Fatalf("baseline.json recorded the first run instead of the rerun: %#v", record)
	}
	if _, err := os.Stat(filepath.Join(repository, "do-work", "working", "baseline-failures.txt")); !os.IsNotExist(err) {
		t.Fatalf("a green rerun must leave no failures file (stat err=%v)", err)
	}
	assertBaselineRetry(t, result, 0)
}

func assertBaselineRetry(t *testing.T, result resultmodel.CommandResult, status int) {
	t.Helper()
	count := 0
	for _, finding := range result.Findings {
		if finding.Code == "PREFLIGHT-BASELINE-RETRIED" {
			count++
			message := strings.Join(finding.Evidence, " ")
			if !strings.Contains(message, "exited 3 on its first run") || !strings.Contains(message, fmt.Sprintf("the rerun exited %d", status)) {
				t.Fatalf("retry evidence = %q", message)
			}
		}
	}
	if count != 1 {
		t.Fatalf("got %d retry findings, want one", count)
	}
}

// REQ-559: a baseline that stays red after its one retry keeps the existing red path, with
// the rerun's status and output as the recorded evidence.
func TestPreflightKeepsRedBaselineWhenTheSingleRetryAlsoFails(t *testing.T) {
	repository := t.TempDir()
	scriptPath, counterPath := writeCountingBaselineScript(t, repository, 2, 3)

	result := handlePreflight(testContext(repository), []string{"bash", scriptPath})

	if invocations := readBaselineInvocationCount(t, counterPath); invocations != 2 {
		t.Fatalf("baseline command ran %d times, want exactly 2 — the retry is bounded at one", invocations)
	}
	if !hasFinding(result, "PREFLIGHT-BASELINE-RETRIED") || !hasFinding(result, "PREFLIGHT-BASELINE-RED") {
		t.Fatalf("result=%#v", result)
	}
	var record baselineRecord
	recordBytes, err := os.ReadFile(filepath.Join(repository, "do-work", "working", "baseline.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(recordBytes, &record); err != nil {
		t.Fatal(err)
	}
	if record.ExitStatus != 3 || !record.Launched {
		t.Fatalf("record=%#v", record)
	}
	failureBytes, err := os.ReadFile(filepath.Join(repository, "do-work", "working", "baseline-failures.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(failureBytes), "baseline run 2") {
		t.Fatalf("failures file must hold the rerun's output, got %q", failureBytes)
	}
	assertBaselineRetry(t, result, 3)
}

// The merge guide passes the range of a finished merge. When that variable is empty, qualify
// must stop and not judge the working tree instead.
func TestQualifyRefusesAnEmptyDiffRange(t *testing.T) {
	for _, arguments := range [][]string{{"--diff-range="}, {"--diff-range", ""}} {
		result := handleQualify(testContext(t.TempDir()), append([]string{"--request-path", "do-work/working/REQ-1.md"}, arguments...))
		if result.Outcome != resultmodel.OutcomeFailure || len(result.Findings) != 1 || result.Findings[0].Code != "HELPER-USAGE" || !slices.Equal(result.Findings[0].Evidence, []string{"--diff-range requires a value"}) {
			t.Errorf("qualify %q = %#v", arguments, result)
		}
	}
}

func TestQualifyPathMismatchFindingsCarryGitInspectionHints(t *testing.T) {
	repository := newGitFixture(t)
	writeMatrixFile(t, repository, "still-here.txt", "kept\n")
	writeMatrixFile(t, repository, "unchanged.txt", "clean\n")
	runFixtureGitCommand(t, repository, "add", "still-here.txt", "unchanged.txt")
	runFixtureGitCommand(t, repository, "commit", "-qm", "seed qualify paths")
	writeMatrixFile(t, repository, "unwired.go", "package unwired\n")
	requestPath := "do-work/working/REQ-897-qualify-hints.md"
	writeMatrixFile(t, repository, requestPath, "---\nid: REQ-897\nstatus: claimed\n---\n\n## AI Execution State (P-A-U Loop)\n- [x] **[PLAN]:** done\n- [x] **[APPLY]:** done\n- [x] **[UNIFY]:** done\n\n## Implementation Summary\n- `missing.go` (modified)\n- `still-here.txt` (deleted)\n- `unchanged.txt` (modified)\n- `unwired.go` (new)\n")

	result := handleQualify(testContext(repository), []string{"--request-path", requestPath})
	byCode := map[string]resultmodel.CommandFinding{}
	for _, finding := range result.Findings {
		byCode[finding.Code] = finding
	}
	for code, path := range map[string]string{
		"QUALIFY-CLAIMED-PATH-MISSING": "missing.go",
		"QUALIFY-DELETED-PATH-PRESENT": "still-here.txt",
		"QUALIFY-PATH-NOT-IN-DIFF":     "unchanged.txt",
	} {
		finding, ok := byCode[code]
		if !ok {
			t.Fatalf("missing finding %s: %#v", code, result.Findings)
		}
		if strings.Join(finding.NextArgv, " ") != "git diff --name-status -- "+path {
			t.Errorf("%s next = %q, want git diff --name-status -- %s", code, finding.NextArgv, path)
		}
		if strings.Join(finding.VerificationArgv, " ") != "git status --short -- "+path {
			t.Errorf("%s verify = %q, want git status --short -- %s", code, finding.VerificationArgv, path)
		}
	}
	unwired, ok := byCode["QUALIFY-NEW-FILE-UNWIRED"]
	if !ok {
		t.Fatalf("missing QUALIFY-NEW-FILE-UNWIRED: %#v", result.Findings)
	}
	if len(unwired.NextArgv) != 0 || len(unwired.VerificationArgv) != 0 {
		t.Errorf("QUALIFY-NEW-FILE-UNWIRED should not carry git diff/status hints: next=%q verify=%q", unwired.NextArgv, unwired.VerificationArgv)
	}
}
