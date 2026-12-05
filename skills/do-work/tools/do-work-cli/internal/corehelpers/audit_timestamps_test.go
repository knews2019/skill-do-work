package corehelpers

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// A report-only archive audit that prints FAILED to repair must end with outcome findings
// (exit 1), the same as --fix does, so a caller that gates on the exit code sees a stamp Git
// cannot source. Before REQ-811 the run exited 0 whenever no repair was planned.
func TestAuditArchiveTimestampsReportOnlyFailsOnUnrepairableStamp(t *testing.T) {
	repository := newGitFixture(t)
	archiveRoot := filepath.Join(repository, "do-work", "archive")
	if err := os.MkdirAll(archiveRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	cleanRequest := "---\nid: REQ-903\nstatus: completed\ncreated_at: 2026-08-01T09:00:00Z\nclaimed_at: 2026-08-02T09:00:00Z\ncompleted_at: 2026-08-03T09:00:00Z\n---\nbody\n"
	if err := os.WriteFile(filepath.Join(archiveRoot, "REQ-903-clean.md"), []byte(cleanRequest), 0o600); err != nil {
		t.Fatal(err)
	}
	runFixtureGitCommand(t, repository, "add", "do-work/archive/REQ-903-clean.md")
	runFixtureGitCommand(t, repository, "commit", "-qm", "clean archived request")

	clean := handleAuditTimestamps(testContext(repository), nil)
	if clean.Outcome != resultmodel.OutcomeSuccess || clean.ExactTextOutput == nil || !strings.Contains(*clean.ExactTextOutput, "archive audit clean") {
		t.Fatalf("clean archive: outcome=%q text=%v findings=%#v", clean.Outcome, clean.ExactTextOutput, clean.Findings)
	}

	// Uncommitted, so git blame has no introducing commit to source the future stamp from.
	blamelessPath := filepath.Join(archiveRoot, "REQ-906-untracked.md")
	blamelessBytes := []byte("---\nid: REQ-906\nstatus: completed\ncreated_at: 2093-07-07T07:07:07Z\n---\nbody\n")
	if err := os.WriteFile(blamelessPath, blamelessBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	report := handleAuditTimestamps(testContext(repository), nil)
	if report.ExactTextOutput == nil || !strings.Contains(*report.ExactTextOutput, "FAILED to repair do-work/archive/REQ-906-untracked.md") {
		t.Fatalf("report-only text lost the unrepairable stamp: %v", report.ExactTextOutput)
	}
	// The defect needs no repair to be planned; a pending plan would set findings on its own.
	if hasFinding(report, "TIMESTAMP-REPAIR-PENDING") {
		t.Fatalf("fixture planned a repair, so it no longer pins the no-plan case: %#v", report.Findings)
	}
	if report.Outcome != resultmodel.OutcomeFindings {
		t.Fatalf("report-only run printed FAILED to repair but ended with outcome %q", report.Outcome)
	}
	if after, err := os.ReadFile(blamelessPath); err != nil || string(after) != string(blamelessBytes) {
		t.Fatalf("report-only run changed bytes: %q err=%v", after, err)
	}
}
