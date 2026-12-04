package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// verifyFixtureFile is one file to seed into a synthetic repo: a path relative to
// the repo root plus its literal content.
type verifyFixtureFile struct {
	RelativePath string
	Content      string
}

// writeVerifyFixture seeds a synthetic repo root. Every fixture gets do-work/queue/
// so the tree walk has something to walk.
func writeVerifyFixture(t *testing.T, files []verifyFixtureFile) string {
	t.Helper()
	repoRoot := t.TempDir()
	if mkdirError := os.MkdirAll(filepath.Join(repoRoot, "do-work", "queue"), 0o755); mkdirError != nil {
		t.Fatalf("mkdir do-work/queue: %v", mkdirError)
	}
	for _, fixtureFile := range files {
		absolutePath := filepath.Join(repoRoot, fixtureFile.RelativePath)
		if mkdirError := os.MkdirAll(filepath.Dir(absolutePath), 0o755); mkdirError != nil {
			t.Fatalf("mkdir for %s: %v", fixtureFile.RelativePath, mkdirError)
		}
		if writeError := os.WriteFile(absolutePath, []byte(fixtureFile.Content), 0o644); writeError != nil {
			t.Fatalf("write %s: %v", fixtureFile.RelativePath, writeError)
		}
	}
	return repoRoot
}

// findingsMentioning returns the findings whose Category matches, so assertions
// name the probe rather than counting anonymous strings.
func findingsMentioning(report VerifyReport, category string) []VerifyFinding {
	var matched []VerifyFinding
	for _, finding := range report.Findings {
		if finding.Category == category {
			matched = append(matched, finding)
		}
	}
	return matched
}

// A healthy repo's version file AGREES with the newest changelog entry — the
// steady state after a release lands. See verify.go's release probes on why
// "strictly greater" is a mid-release condition, not a checkable invariant.
const cleanVersionFile = "# Version Action\n\n**Current version**: 0.163.3\n"

const cleanChangelog = `# Changelog

---

## 0.163.3 — Board Copy Includes the REQ Id (2026-08-02)

Lead.

## 0.163.2 — Audit Sweep (2026-08-01)

Lead.
`

func TestVerifyPassesOnACleanTree(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		// A clean REQ carries its user_request upward pointer. Both clean-base
		// fixtures omitted it until the structural probe landed, which made
		// "clean" mean something no captured REQ actually looks like.
		{"do-work/queue/REQ-071-only-one.md", "---\nid: REQ-071\nstatus: pending\ntitle: fixture\nuser_request: UR-071\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if len(report.Findings) != 0 {
		t.Errorf("clean tree produced %d findings, want 0:\n%s", len(report.Findings), renderVerifyReport(report))
	}
	if report.ExitCode() != 0 {
		t.Errorf("clean tree exit code = %d, want 0", report.ExitCode())
	}
}

// Worktree builders may share declared files without a success dependency.
// Overlap remains a board hint; it must neither fail verify nor hide real defects.
func TestVerifyAllowsWriteSetOverlapWithoutMutatingRequests(t *testing.T) {
	for _, testCase := range []struct {
		name              string
		leftWriteSet      string
		rightWriteSet     string
		unrecognizedState bool
	}{
		{"literal overlap", "web/board.js", "web/board.js", false},
		{"glob and literal overlap", "web/*.js", "web/board.js", false},
		{"overlap with an unrelated defect", "web/board.js", "web/board.js", true},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			fixtureFiles := []verifyFixtureFile{
				{"actions/version.md", cleanVersionFile},
				{"CHANGELOG.md", cleanChangelog},
				{"do-work/queue/REQ-901-first.md", "---\nid: REQ-901\ntitle: First\nstatus: pending\nuser_request: UR-901\ndepends_on: []\nwrite_set: [" + testCase.leftWriteSet + "]\n---\n\nKeep this body exactly.\n"},
				{"do-work/queue/REQ-902-second.md", "---\nid: REQ-902\ntitle: Second\nstatus: pending\nuser_request: UR-901\ndepends_on: []\nwrite_set: [" + testCase.rightWriteSet + "]\n---\n\nKeep this body too.\n"},
				{"unrelated.txt", "Not queue state.\n"},
			}
			if testCase.unrecognizedState {
				fixtureFiles = append(fixtureFiles, verifyFixtureFile{
					"do-work/queue/REQ-903-invalid.md",
					"---\nid: REQ-903\ntitle: Invalid status\nstatus: pendng\nuser_request: UR-901\n---\n",
				})
			}
			repoRoot := writeVerifyFixture(t, fixtureFiles)
			report, verifyError := runVerifyProbes(repoRoot, time.Now())
			if verifyError != nil {
				t.Fatalf("runVerifyProbes: %v", verifyError)
			}
			if testCase.unrecognizedState {
				if len(report.Findings) != 1 || report.Findings[0].Category != verifyCategoryUnrecognizedRequestStatus || report.ExitCode() != 1 {
					t.Errorf("overlap must leave the unrelated status finding intact, exit=%d:\n%s", report.ExitCode(), renderVerifyReport(report))
				}
			} else if len(report.Findings) != 0 || report.ExitCode() != 0 {
				t.Errorf("declared overlap must not fail a healthy queue, exit=%d:\n%s", report.ExitCode(), renderVerifyReport(report))
			}
			for _, fixtureFile := range fixtureFiles {
				actualBytes, readError := os.ReadFile(filepath.Join(repoRoot, fixtureFile.RelativePath))
				if readError != nil {
					t.Fatalf("read %s after verify: %v", fixtureFile.RelativePath, readError)
				}
				if string(actualBytes) != fixtureFile.Content {
					t.Errorf("verify changed %s", fixtureFile.RelativePath)
				}
			}
		})
	}
}

// The version file and the newest changelog entry must agree. A mismatch is the
// finding, and each direction has its own cause. The mid-release form of the rule is
// "strictly greater than the entry that already exists", which becomes equality the
// moment the entry is written.
func TestVerifyFlagsVersionAheadOfNewestChangelogEntry(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.164.0\n"}, // bumped, entry not written yet
		{"CHANGELOG.md", cleanChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	versionFindings := findingsMentioning(report, verifyCategoryVersionChangelogMismatch)
	if len(versionFindings) != 1 {
		t.Fatalf("got %d version-mismatch findings, want 1:\n%s", len(versionFindings), renderVerifyReport(report))
	}
	if !strings.Contains(versionFindings[0].Detail, "0.164.0") || !strings.Contains(versionFindings[0].Detail, "0.163.3") {
		t.Errorf("finding must name both versions, got: %s", versionFindings[0].Detail)
	}
	if !strings.Contains(versionFindings[0].Detail, "ahead") {
		t.Errorf("finding must name the direction so the cause is legible, got: %s", versionFindings[0].Detail)
	}
	if versionFindings[0].Fixable {
		t.Error("a version mismatch is a human decision — it must not be advertised as cleanup-fixable")
	}
	if report.ExitCode() == 0 {
		t.Error("verify must exit non-zero when it has findings")
	}
}

func TestVerifyFlagsVersionBehindNewestChangelogEntry(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.163.2\n"}, // entry written, version file never bumped
		{"CHANGELOG.md", cleanChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	versionFindings := findingsMentioning(report, verifyCategoryVersionChangelogMismatch)
	if len(versionFindings) != 1 {
		t.Fatalf("got %d version-mismatch findings, want 1:\n%s", len(versionFindings), renderVerifyReport(report))
	}
	if !strings.Contains(versionFindings[0].Detail, "behind") {
		t.Errorf("finding must name the direction so the cause is legible, got: %s", versionFindings[0].Detail)
	}
}

// The "strictly greater" ordering that survives into the committed state is
// within the changelog itself — this is the duplicate-version-number failure that
// has already happened in this repo more than once.
func TestVerifyFlagsDuplicateChangelogVersion(t *testing.T) {
	duplicateVersionChangelog := `# Changelog

## 0.163.3 — A Newer Thing (2026-08-02)

Lead.

## 0.163.3 — The Same Number Reused (2026-08-01)

Lead.
`
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.163.3\n"},
		{"CHANGELOG.md", duplicateVersionChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	orderingFindings := findingsMentioning(report, verifyCategoryChangelogVersionNotAhead)
	if len(orderingFindings) != 1 {
		t.Fatalf("got %d changelog-ordering findings, want 1:\n%s", len(orderingFindings), renderVerifyReport(report))
	}
	if !strings.Contains(orderingFindings[0].Detail, "0.163.3") {
		t.Errorf("finding must name the duplicated version, got: %s", orderingFindings[0].Detail)
	}
}

// The newest changelog entry's title must not already be in use — the second of the
// two release invariants the commit ritual verifies by eye.
func TestVerifyFlagsReusedChangelogTitle(t *testing.T) {
	reusedTitleChangelog := `# Changelog

## 0.163.3 — Audit Sweep (2026-08-02)

Lead.

## 0.120.0 — Audit Sweep (2026-07-01)

The earlier entry that already used this title.
`
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.163.3\n"},
		{"CHANGELOG.md", reusedTitleChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	titleFindings := findingsMentioning(report, verifyCategoryReusedChangelogTitle)
	if len(titleFindings) != 1 {
		t.Fatalf("got %d reused-title findings, want 1:\n%s", len(titleFindings), renderVerifyReport(report))
	}
	if !strings.Contains(titleFindings[0].Detail, "0.120.0") {
		t.Errorf("finding must name the earlier entry that already used the title, got: %s", titleFindings[0].Detail)
	}
}

func TestVerifyFlagsDuplicateRequestIds(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-071-first-slug.md", "---\nid: REQ-071\nstatus: pending\ntitle: first\n---\n"},
		{"do-work/queue/REQ-071-second-slug.md", "---\nid: REQ-071\nstatus: pending\ntitle: second\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	duplicateFindings := findingsMentioning(report, verifyCategoryDuplicateRequestId)
	if len(duplicateFindings) == 0 {
		t.Fatalf("two REQ-071 files under different slugs produced no duplicate finding:\n%s", renderVerifyReport(report))
	}
	if !strings.Contains(duplicateFindings[0].Detail, "REQ-071") {
		t.Errorf("finding must name the duplicated id, got: %s", duplicateFindings[0].Detail)
	}
}

func TestVerifyFlagsCheckpointNamingAMissingRequest(t *testing.T) {
	checkpointBody := `---
session_ended: 2026-08-03T09:00:00Z
last_completed: REQ-070
---

# Session Checkpoint

## In Progress (interrupted)
- REQ-999: a REQ that does not exist anywhere — stopped at implementing
`
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/CHECKPOINT.md", checkpointBody},
		{"do-work/archive/REQ-070-real.md", "---\nid: REQ-070\nstatus: completed\ntitle: real\ncompleted_at: 2026-08-02T10:00:00Z\ncommit: abc1234\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	checkpointFindings := findingsMentioning(report, verifyCategoryCheckpointGhostRequest)
	if len(checkpointFindings) != 1 {
		t.Fatalf("got %d checkpoint-ghost findings, want 1:\n%s", len(checkpointFindings), renderVerifyReport(report))
	}
	if !strings.Contains(checkpointFindings[0].Detail, "REQ-999") {
		t.Errorf("finding must name the ghost id, got: %s", checkpointFindings[0].Detail)
	}
	// REQ-070 exists, so it must not be flagged.
	for _, finding := range checkpointFindings {
		if strings.Contains(finding.Detail, "REQ-070") {
			t.Errorf("REQ-070 exists in the archive and must not be flagged: %s", finding.Detail)
		}
	}
}

func TestVerifyFlagsStaleAndMalformedClaims(t *testing.T) {
	fixedNow := time.Date(2026, 8, 3, 12, 0, 0, 0, time.UTC)
	staleStamp := fixedNow.Add(-(staleClaimThreshold + time.Hour)).Format(time.RFC3339)
	freshStamp := fixedNow.Add(-20 * time.Minute).Format(time.RFC3339)
	futureStamp := fixedNow.Add(3 * time.Hour).Format(time.RFC3339)

	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/working/REQ-101-stale-claim.md", "---\nid: REQ-101\nstatus: claimed\ntitle: stale\nclaimed_at: " + staleStamp + "\n---\n"},
		{"do-work/working/REQ-102-fresh-claim.md", "---\nid: REQ-102\nstatus: claimed\ntitle: fresh\nclaimed_at: " + freshStamp + "\n---\n"},
		{"do-work/working/REQ-103-future-claim.md", "---\nid: REQ-103\nstatus: claimed\ntitle: future\nclaimed_at: " + futureStamp + "\n---\n"},
		{"do-work/working/REQ-104-unparseable-claim.md", "---\nid: REQ-104\nstatus: claimed\ntitle: unparseable\nclaimed_at: not-a-timestamp\n---\n"},
		{"do-work/working/REQ-105-missing-claim-stamp.md", "---\nid: REQ-105\nstatus: claimed\ntitle: no stamp\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, fixedNow)
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	claimFindings := findingsMentioning(report, verifyCategoryClaimNeedsAttention)
	flaggedIds := map[string]bool{}
	for _, finding := range claimFindings {
		// The id is the finding's Subject, not a substring of its detail (REQ-588).
		flaggedIds[finding.Subject] = true
	}
	for _, shouldFlag := range []string{"REQ-101", "REQ-103", "REQ-104", "REQ-105"} {
		if !flaggedIds[shouldFlag] {
			t.Errorf("%s should be flagged (stale, future-dated, unparseable, or absent claimed_at):\n%s", shouldFlag, renderVerifyReport(report))
		}
	}
	if flaggedIds["REQ-102"] {
		t.Error("REQ-102 was claimed 20 minutes ago and is inside the threshold — it must not be flagged")
	}
}

// finishGapCategory is the wire name of the run-level finish-gap finding. The
// tests spell it out instead of reading the producer constant, because callers
// (the board payload, scripts reading verify) match this string.
const finishGapCategory = "claims-without-recent-finish"

// finishGapClaimFixture is a claimed REQ in working/ claimed at the given instant.
func finishGapClaimFixture(requestNumber int, claimedAt time.Time) verifyFixtureFile {
	return verifyFixtureFile{
		fmt.Sprintf("do-work/working/REQ-%d-claimed.md", requestNumber),
		fmt.Sprintf("---\nid: REQ-%d\ntitle: fixture\nstatus: claimed\nuser_request: UR-950\nclaimed_at: %s\n---\n",
			requestNumber, claimedAt.Format(time.RFC3339)),
	}
}

// finishGapResolvedFixture is an archived REQ with the given terminal status,
// claimed an hour before it resolved.
func finishGapResolvedFixture(requestNumber int, status string, resolvedAt time.Time) verifyFixtureFile {
	return verifyFixtureFile{
		fmt.Sprintf("do-work/archive/REQ-%d-%s.md", requestNumber, status),
		fmt.Sprintf("---\nid: REQ-%d\ntitle: fixture\nstatus: %s\nuser_request: UR-950\nclaimed_at: %s\ncompleted_at: %s\n---\n",
			requestNumber, status, resolvedAt.Add(-time.Hour).Format(time.RFC3339), resolvedAt.Format(time.RFC3339)),
	}
}

func runFinishGapFixture(t *testing.T, now time.Time, queueFiles ...verifyFixtureFile) VerifyReport {
	t.Helper()
	repoRoot := writeVerifyFixture(t, append([]verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
	}, queueFiles...))
	report, verifyError := runVerifyProbes(repoRoot, now)
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	return report
}

// T1, the consumer run's 13:50 state: six claims, nothing completed for 2h24m.
// The panel must say that once for the run, and name only the two claims past
// the per-claim threshold (A and B), not all five past 3 hours. A cancelled REQ
// 30 minutes ago released a claim but finished no work, so it must not reset
// the clock.
func TestVerifyFinishGapReportsOnceWhenClaimsWaitAndNothingFinishes(t *testing.T) {
	now := time.Date(2026, 12, 4, 13, 50, 0, 0, time.UTC)
	report := runFinishGapFixture(t, now,
		finishGapClaimFixture(951, now.Add(-(17*time.Hour+26*time.Minute))),
		finishGapClaimFixture(952, now.Add(-(14*time.Hour+33*time.Minute))),
		finishGapClaimFixture(953, now.Add(-(7*time.Hour+14*time.Minute))),
		finishGapClaimFixture(954, now.Add(-(5*time.Hour+6*time.Minute))),
		finishGapClaimFixture(955, now.Add(-(3*time.Hour+40*time.Minute))),
		finishGapClaimFixture(956, now.Add(-(1*time.Hour+10*time.Minute))),
		finishGapResolvedFixture(957, "completed", now.Add(-(2*time.Hour+24*time.Minute))),
		finishGapResolvedFixture(958, "completed", now.Add(-(5*time.Hour))),
		finishGapResolvedFixture(959, "cancelled", now.Add(-30*time.Minute)),
	)

	gapFindings := findingsMentioning(report, finishGapCategory)
	if len(gapFindings) != 1 {
		t.Fatalf("got %d finish-gap findings, want exactly 1:\n%s", len(gapFindings), renderVerifyReport(report))
	}
	wantDetail := "6 requests claimed, none finished for 2h24m (threshold 2h0m) — reported, not judged stalled"
	if gapFindings[0].Detail != wantDetail {
		t.Errorf("finish-gap detail = %q, want %q", gapFindings[0].Detail, wantDetail)
	}
	if gapFindings[0].Fixable || gapFindings[0].Subject != "" || gapFindings[0].Remedy == "" {
		t.Errorf("finish-gap finding must be unfixable, subjectless and carry a remedy: %+v", gapFindings[0])
	}

	flaggedClaims := map[string]bool{}
	for _, finding := range findingsMentioning(report, verifyCategoryClaimNeedsAttention) {
		flaggedClaims[finding.Subject] = true
	}
	if len(flaggedClaims) != 2 || !flaggedClaims["REQ-951"] || !flaggedClaims["REQ-952"] {
		t.Errorf("claim findings name %v, want exactly REQ-951 and REQ-952:\n%s", flaggedClaims, renderVerifyReport(report))
	}
	if len(report.Findings) != 3 {
		t.Errorf("got %d findings, want 3 (the run-level line plus A and B):\n%s", len(report.Findings), renderVerifyReport(report))
	}
}

// T2: with no claim there is nothing waiting, however old the last completion.
func TestVerifyFinishGapSilentWithoutClaims(t *testing.T) {
	now := time.Date(2026, 12, 4, 13, 50, 0, 0, time.UTC)
	report := runFinishGapFixture(t, now,
		finishGapResolvedFixture(961, "completed", now.Add(-72*time.Hour)),
	)
	if gapFindings := findingsMentioning(report, finishGapCategory); len(gapFindings) != 0 {
		t.Errorf("no REQ is claimed, yet verify reports a finish gap:\n%s", renderVerifyReport(report))
	}
}

// T3, the morning after a quiet night: the last completion is 14 hours old, but
// the only claim is 30 minutes old, so the clock starts at the claim.
func TestVerifyFinishGapSilentForTheFirstClaimAfterAQuietNight(t *testing.T) {
	now := time.Date(2026, 12, 4, 7, 0, 0, 0, time.UTC)
	report := runFinishGapFixture(t, now,
		finishGapClaimFixture(971, now.Add(-30*time.Minute)),
		finishGapResolvedFixture(972, "completed", now.Add(-14*time.Hour)),
	)
	if len(report.Findings) != 0 {
		t.Errorf("the first claim of the morning raised findings:\n%s", renderVerifyReport(report))
	}
}

// T4, a healthy day: a 3-hour claim while REQs keep finishing is normal and
// must raise no finding at all.
func TestVerifyFinishGapAndClaimSilentOnAHealthyDay(t *testing.T) {
	now := time.Date(2026, 12, 4, 12, 0, 0, 0, time.UTC)
	report := runFinishGapFixture(t, now,
		finishGapClaimFixture(981, now.Add(-3*time.Hour)),
		finishGapResolvedFixture(982, "completed", now.Add(-20*time.Minute)),
	)
	if len(report.Findings) != 0 {
		t.Errorf("a healthy day raised findings:\n%s", renderVerifyReport(report))
	}
}

// T5 pins the failure a consumer hit: a completed_at written in local
// wall-clock time with a Z suffix lands hours in the future, became the clock
// start, and hid the run-level line until the stamp was 2 hours in the past.
// The completion loop must skip it, as the claim loop skips a future claim.
func TestVerifyFinishGapIgnoresAFutureDatedCompletion(t *testing.T) {
	now := time.Date(2026, 12, 4, 13, 50, 0, 0, time.UTC)
	report := runFinishGapFixture(t, now,
		finishGapClaimFixture(991, now.Add(-6*time.Hour)),
		finishGapResolvedFixture(992, "completed", now.Add(-3*time.Hour)),
		finishGapResolvedFixture(993, "completed", now.Add(4*time.Hour)),
	)

	gapFindings := findingsMentioning(report, finishGapCategory)
	if len(gapFindings) != 1 {
		t.Fatalf("got %d finish-gap findings, want exactly 1:\n%s", len(gapFindings), renderVerifyReport(report))
	}
	wantDetail := "1 request claimed, none finished for 3h0m (threshold 2h0m) — reported, not judged stalled"
	if gapFindings[0].Detail != wantDetail {
		t.Errorf("finish-gap detail = %q, want %q", gapFindings[0].Detail, wantDetail)
	}
}

func TestVerifyFlagsStrandedFinishedRequests(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-060-finished-but-queued.md", "---\nid: REQ-060\nstatus: completed\ntitle: stranded\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	strandedFindings := findingsMentioning(report, verifyCategoryStrandedFinishedRequest)
	if len(strandedFindings) != 1 {
		t.Fatalf("got %d stranded-finished findings, want 1:\n%s", len(strandedFindings), renderVerifyReport(report))
	}
	if !strandedFindings[0].Fixable {
		t.Error("a stranded finished REQ is exactly what cleanup Pass 0 sweeps — it must be marked fixable")
	}
}

func TestVerifyFlagsStrayRequestFiles(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/user-requests/UR-095/input.md", "---\nid: UR-095\ntitle: open UR with misplaced REQs\nrequests: []\n---\n"},
		{"do-work/user-requests/UR-095/REQ-090-pending-stray.md",
			"---\nid: REQ-090\nstatus: pending\ntitle: pending stray\nuser_request: UR-095\n---\n"},
		{"do-work/user-requests/UR-095/REQ-091-completed-stray.md",
			"---\nid: REQ-091\nstatus: completed\ntitle: completed stray\nuser_request: UR-095\ncompleted_at: 2026-08-01T10:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	strayFindings := findingsMentioning(report, "stray-req-file")
	if len(strayFindings) != 2 {
		t.Fatalf("got %d stray-REQ findings, want 2 (pending and completed):\n%s",
			len(strayFindings), renderVerifyReport(report))
	}
	for _, expectedPath := range []string{
		"do-work/user-requests/UR-095/REQ-090-pending-stray.md",
		"do-work/user-requests/UR-095/REQ-091-completed-stray.md",
	} {
		matchingCount := 0
		for _, finding := range strayFindings {
			// The path is the finding's Subject, which is what the board groups on
			// and prints as the row heading (REQ-588).
			if finding.Subject == expectedPath {
				matchingCount++
			}
			if finding.Fixable {
				t.Errorf("stray relocation is a human decision and must not be cleanup-fixable: %+v", finding)
			}
		}
		if matchingCount != 1 {
			t.Errorf("path %s appeared in %d stray findings, want exactly 1", expectedPath, matchingCount)
		}
	}
	if strandedFindings := findingsMentioning(report, verifyCategoryStrandedFinishedRequest); len(strandedFindings) != 0 {
		t.Fatalf("a completed stray must remain outside normal request probes, got %d stranded findings:\n%s",
			len(strandedFindings), renderVerifyReport(report))
	}
}

func TestAppendStrayRequestFileFindingsUsesStructuredEvidence(t *testing.T) {
	structuredPath := "user-requests/UR-096/REQ-095-structured-only.md"
	board := &Board{
		RepoRoot: filepath.Join(t.TempDir(), "missing-repo"),
		StrayRequestFiles: []strayRequestFile{
			{RelativePath: structuredPath},
		},
		Warnings: nil,
	}
	var report VerifyReport
	if _, statError := os.Stat(board.RepoRoot); !os.IsNotExist(statError) {
		t.Fatalf("fixture repo root must remain absent so a filesystem re-walk has no evidence; stat error = %v", statError)
	}

	appendStrayRequestFileFindings(&report, board)

	if len(report.Findings) != 1 {
		t.Fatalf("got %d findings from structured stray evidence, want exactly 1: %+v",
			len(report.Findings), report.Findings)
	}
	finding := report.Findings[0]
	if finding.Category != verifyCategoryStrayRequestFile {
		t.Errorf("category = %q, want %q", finding.Category, verifyCategoryStrayRequestFile)
	}
	if finding.Subject != "do-work/"+structuredPath {
		t.Errorf("subject %q does not name structured path %q", finding.Subject, structuredPath)
	}
	if finding.Fixable {
		t.Errorf("structured stray finding must remain non-fixable: %+v", finding)
	}
}

// A terminally-resolved member stranded in queue/ under an ARCHIVED UR used to
// trip both probes, and the archived-UR remedy then told the user to run or
// abandon a REQ that was already resolved. The stranded-finished probe owns that
// state (it is fixable, and cleanup Pass 0 sweeps it), so the archived-UR probe
// must stay silent on it. Both halves of the terminal set are covered here —
// `completed` and `cancelled` — because the carve-out keys on
// isTerminalResolvedStatus, not on completion alone. The converse case (an
// archived UR whose queued member is genuinely unresolved must still be flagged)
// is TestVerifyFlagsArchivedUserRequestWithALiveMember, below.
func TestVerifyStrandedFinishedMemberOfAnArchivedUserRequestFiresOnlyTheStrandedProbe(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-094/input.md", "---\nid: UR-094\ntitle: archived with stranded members\nrequests: [REQ-086, REQ-088]\n---\n"},
		{"do-work/queue/REQ-086-finished-but-queued.md",
			"---\nid: REQ-086\nstatus: completed\ntitle: stranded completed member\nuser_request: UR-094\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
		{"do-work/queue/REQ-088-cancelled-but-queued.md",
			"---\nid: REQ-088\nstatus: cancelled\ntitle: stranded cancelled member\nuser_request: UR-094\ncompleted_at: 2026-08-01T11:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	strandedFindings := findingsMentioning(report, verifyCategoryStrandedFinishedRequest)
	if len(strandedFindings) != 2 {
		t.Fatalf("got %d stranded-finished findings, want 2 (one completed, one cancelled):\n%s",
			len(strandedFindings), renderVerifyReport(report))
	}
	if found := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember); len(found) != 0 {
		t.Fatalf("a terminally-resolved member is not live — the archived-UR probe must not double-fire, got %d findings:\n%s",
			len(found), renderVerifyReport(report))
	}
}

// Requirement 5: the report names how many findings cleanup can mechanically
// resolve and points at it. It must not claim a human-decision finding is fixable.
func TestVerifyReportRoutesFixableFindingsToCleanup(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.164.0\n"}, // mismatch — not fixable
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-060-finished-but-queued.md", "---\nid: REQ-060\nstatus: completed\ntitle: stranded\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"}, // fixable
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if report.FixableCount() != 1 {
		t.Errorf("FixableCount = %d, want 1 (the stranded REQ only)", report.FixableCount())
	}
	renderedReport := renderVerifyReport(report)
	if !strings.Contains(renderedReport, "1 fixable: run do-work cleanup") {
		t.Errorf("report must route fixable findings to cleanup, got:\n%s", renderedReport)
	}
}

// Requirement 4 / the Constraints: verify is read-only. Nothing it touches may
// change on disk — least of all CHANGELOG.md.
func TestVerifyWritesNothing(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "**Current version**: 0.164.0\n"},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-060-finished-but-queued.md", "---\nid: REQ-060\nstatus: completed\ntitle: stranded\ncompleted_at: 2026-08-01T10:00:00Z\n---\n"},
	})

	snapshotBefore := snapshotTreeContents(t, repoRoot)
	if _, verifyError := runVerifyProbes(repoRoot, time.Now()); verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	snapshotAfter := snapshotTreeContents(t, repoRoot)

	if len(snapshotBefore) != len(snapshotAfter) {
		t.Fatalf("file count changed from %d to %d — verify must be read-only", len(snapshotBefore), len(snapshotAfter))
	}
	for relativePath, beforeContent := range snapshotBefore {
		if snapshotAfter[relativePath] != beforeContent {
			t.Errorf("verify modified %s — it must be read-only", relativePath)
		}
	}
}

// snapshotTreeContents maps every file under repoRoot to its content, so a
// read-only assertion can compare the whole tree rather than a sampled file.
func snapshotTreeContents(t *testing.T, repoRoot string) map[string]string {
	t.Helper()
	contentsByPath := map[string]string{}
	walkError := filepath.Walk(repoRoot, func(path string, info os.FileInfo, walkError error) error {
		if walkError != nil || info.IsDir() {
			return nil
		}
		relativePath, relativeError := filepath.Rel(repoRoot, path)
		if relativeError != nil {
			return nil
		}
		fileBytes, readError := os.ReadFile(path)
		if readError != nil {
			return nil
		}
		contentsByPath[relativePath] = string(fileBytes)
		return nil
	})
	if walkError != nil {
		t.Fatalf("walk: %v", walkError)
	}
	return contentsByPath
}

// runGitInFixture runs one git command while building a worktree fixture. Setup
// only — the probes under test do their own shelling out.
func runGitInFixture(t *testing.T, workingDirectory string, arguments ...string) string {
	t.Helper()
	command := exec.Command("git", arguments...)
	command.Dir = workingDirectory
	output, runError := command.CombinedOutput()
	if runError != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(arguments, " "), runError, output)
	}
	return string(output)
}

// newWorktreeFixtureRepo seeds a real single-commit git repo whose release files
// are already clean, so the only findings a worktree test sees are the ones it
// planted. Skips when git is unavailable, matching how the probe itself degrades.
func newWorktreeFixtureRepo(t *testing.T) string {
	t.Helper()
	if _, lookupError := exec.LookPath("git"); lookupError != nil {
		t.Skip("git is not on PATH — the worktree probes skip for the same reason")
	}
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		// A clean REQ carries its user_request upward pointer. Both clean-base
		// fixtures omitted it until the structural probe landed, which made
		// "clean" mean something no captured REQ actually looks like.
		{"do-work/queue/REQ-071-only-one.md", "---\nid: REQ-071\nstatus: pending\ntitle: fixture\nuser_request: UR-071\n---\n"},
	})
	runGitInFixture(t, repoRoot, "init", "--quiet")
	runGitInFixture(t, repoRoot, "config", "user.email", "fixture@example.test")
	runGitInFixture(t, repoRoot, "config", "user.name", "Verify Fixture")
	runGitInFixture(t, repoRoot, "add", "-A")
	runGitInFixture(t, repoRoot, "commit", "--quiet", "-m", "fixture base")
	return repoRoot
}

// addFixtureWorktree creates a branch and its worktree under a parent directory
// OUTSIDE the repo, the way worktree dispatch mode requires.
func addFixtureWorktree(t *testing.T, repoRoot string, worktreeParent string, name string) string {
	t.Helper()
	worktreePath := filepath.Join(worktreeParent, name)
	runGitInFixture(t, repoRoot, "worktree", "add", "--quiet", "-b", name, worktreePath)
	return worktreePath
}

// commitFixtureWork puts a commit on whatever branch workingDirectory has checked
// out — what makes a builder branch genuinely unmerged.
func commitFixtureWork(t *testing.T, workingDirectory string, fileName string) {
	t.Helper()
	if writeError := os.WriteFile(filepath.Join(workingDirectory, fileName), []byte("builder work\n"), 0o644); writeError != nil {
		t.Fatalf("write %s: %v", fileName, writeError)
	}
	runGitInFixture(t, workingDirectory, "add", fileName)
	runGitInFixture(t, workingDirectory, "commit", "--quiet", "-m", "builder work")
}

// The contract assertion, not just the finding: an unmerged builder branch is
// cleanup Pass 5's consent-gated path, so it must never be counted as something
// `do-work cleanup` will mechanically resolve. This is the assertion that stops
// the Fixable contract regressing — the finding's presence is the easy half.
func TestVerifyDoesNotAdvertiseAnUnmergedWorktreeAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	unmergedWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-001-unmerged")
	commitFixtureWork(t, unmergedWorktree, "builder-output.txt")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if report.FixableCount() != 0 {
		t.Errorf("FixableCount = %d, want 0 — unmerged builder work is a human decision:\n%s",
			report.FixableCount(), renderVerifyReport(report))
	}
	unmergedFindings := findingsMentioning(report, verifyCategoryUnmergedWorktreeLeftover)
	if len(unmergedFindings) != 1 {
		t.Fatalf("got %d unmerged-leftover findings, want 1:\n%s", len(unmergedFindings), renderVerifyReport(report))
	}
	if unmergedFindings[0].Fixable {
		t.Error("cleanup Pass 5 asks before discarding unmerged work — it must not be marked fixable")
	}
	// verify cannot tell a live builder from a dead one, so the remedy has to say
	// so rather than let the reader assume the leftover is abandoned.
	if !strings.Contains(unmergedFindings[0].Remedy, "in flight") {
		t.Errorf("the remedy must name the still-running case verify cannot rule out, got: %s", unmergedFindings[0].Remedy)
	}
	if strings.Contains(renderVerifyReport(report), "fixable: run do-work cleanup") {
		t.Errorf("a lone unmerged leftover must not route the user to cleanup:\n%s", renderVerifyReport(report))
	}
}

// The full state table REQ-072 deferred. One fixture, five leftovers, so the
// merged/unmerged split is proved to be a classification rather than a blanket
// demotion — and a developer's own worktree is proved to stay invisible.
func TestVerifyClassifiesWorktreeLeftoversByMergeState(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	// 1. Unmerged, worktree still present — the in-flight-or-dead case.
	unmergedWithWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-001-unmerged-live")
	commitFixtureWork(t, unmergedWithWorktree, "one.txt")

	// 2. Unmerged, worktree already gone — the branch outlived its worktree.
	unmergedBranchOnly := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-002-unmerged-branch")
	commitFixtureWork(t, unmergedBranchOnly, "two.txt")
	runGitInFixture(t, repoRoot, "worktree", "remove", unmergedBranchOnly)

	// 3. Merged, worktree still present — pure residue Pass 5 removes mechanically.
	mergedWithWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-003-merged-live")
	commitFixtureWork(t, mergedWithWorktree, "three.txt")
	runGitInFixture(t, repoRoot, "merge", "--no-ff", "--no-edit", "--quiet", "worktree-agent-REQ-003-merged-live")

	// 4. Merged, branch only — points at HEAD, so it is trivially contained.
	runGitInFixture(t, repoRoot, "branch", "worktree-agent-REQ-004-merged-branch")

	// 5. A worktree that is not a builder's. It must be ignored entirely.
	runGitInFixture(t, repoRoot, "worktree", "add", "--quiet", "-b", "my-own-feature",
		filepath.Join(worktreeParent, "my-own-feature"))

	// Both merged leftovers name a REQ that reached the archive. REQ-458 made
	// merged-ness necessary and not sufficient, so "finished" is now read from
	// the request index rather than assumed: an id the board has never seen is
	// unknowable, and routes to state-unknown instead of to removable residue.
	// These files supply that second axis, which is what keeps merge state the
	// axis this test's assertions discriminate on.
	for _, archivedRequest := range []struct{ requestId, fileName string }{
		{"REQ-003", "REQ-003-merged-live.md"},
		{"REQ-004", "REQ-004-merged-branch.md"},
	} {
		writeFixtureFile(t, repoRoot, "do-work/archive/"+archivedRequest.fileName,
			"---\nid: "+archivedRequest.requestId+"\nstatus: completed\ntitle: finished work\nuser_request: UR-086\ncompleted_at: 2026-08-30T10:00:00Z\n---\n")
	}

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	renderedReport := renderVerifyReport(report)

	categoryByLeftover := map[string]string{}
	for _, category := range []string{verifyCategoryMergedWorktreeLeftover, verifyCategoryUnmergedWorktreeLeftover, verifyCategoryUndeterminedWorktreeLeftover} {
		for _, finding := range findingsMentioning(report, category) {
			// The worktree name is the finding's Subject (REQ-588).
			categoryByLeftover[finding.Subject] = category
		}
	}

	expectedCategoryByLeftover := map[string]string{
		"worktree-agent-REQ-001-unmerged-live":   verifyCategoryUnmergedWorktreeLeftover,
		"worktree-agent-REQ-002-unmerged-branch": verifyCategoryUnmergedWorktreeLeftover,
		"worktree-agent-REQ-003-merged-live":     verifyCategoryMergedWorktreeLeftover,
		"worktree-agent-REQ-004-merged-branch":   verifyCategoryMergedWorktreeLeftover,
	}
	for leftoverName, wantCategory := range expectedCategoryByLeftover {
		if gotCategory := categoryByLeftover[leftoverName]; gotCategory != wantCategory {
			t.Errorf("%s classified as %q, want %q:\n%s", leftoverName, gotCategory, wantCategory, renderedReport)
		}
	}

	if strings.Contains(renderedReport, "my-own-feature") {
		t.Errorf("a developer's own worktree must never be reported:\n%s", renderedReport)
	}
	// Exactly the two merged leftovers are fixable — proof this is a
	// classification, not a blanket demotion of the whole probe.
	if report.FixableCount() != 2 {
		t.Errorf("FixableCount = %d, want 2 (the merged leftovers only):\n%s", report.FixableCount(), renderedReport)
	}
}

// A worktree whose name matches the convention but has no branch behind it (a
// detached checkout) is git declining to answer, not an answer. Reporting an
// unanswered question as "unmerged" would be the same class of defect this probe
// was fixed for, so it gets its own state — and, like unmerged, it is never
// advertised as something cleanup can mechanically resolve.
func TestVerifyReportsAnUndeterminedMergeStateSeparately(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	runGitInFixture(t, repoRoot, "worktree", "add", "--quiet", "--detach",
		filepath.Join(worktreeParent, "worktree-agent-REQ-005-detached"))

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	undeterminedFindings := findingsMentioning(report, verifyCategoryUndeterminedWorktreeLeftover)
	if len(undeterminedFindings) != 1 {
		t.Fatalf("got %d undetermined-state findings, want 1:\n%s", len(undeterminedFindings), renderVerifyReport(report))
	}
	if undeterminedFindings[0].Fixable {
		t.Error("verify could not establish a merge target — it must not be advertised as cleanup-fixable")
	}
	if report.FixableCount() != 0 {
		t.Errorf("FixableCount = %d, want 0:\n%s", report.FixableCount(), renderVerifyReport(report))
	}
}

// One fact must produce one row. The branch a detached worktree does not have is
// what defeats the merge probe AND `git diff <ref>...<name>`, so running the
// committed-queue-state probe here only re-prints the same missing branch as a
// skipped-probe line under the finding that already reported it. The probe is
// skipped instead, and the fact it could not run moves into the undetermined
// finding's remedy — dropping it would let silence read as "checked and clean".
//
// The control is TestVerifyFlagsQueueStateCommittedOnABuilderBranch: a leftover
// whose merge state git CAN determine still runs the probe and reports what it
// found, so this skip stays keyed to the undetermined case alone.
func TestVerifyDoesNotProbeCommittedQueueStateForAnUndeterminedWorktree(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const detachedLeftoverName = "worktree-agent-REQ-005-detached"
	runGitInFixture(t, repoRoot, "worktree", "add", "--quiet", "--detach",
		filepath.Join(worktreeParent, detachedLeftoverName))

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	renderedReport := renderVerifyReport(report)

	var findingsNamingTheLeftover []VerifyFinding
	for _, finding := range report.Findings {
		if strings.Contains(finding.Detail, detachedLeftoverName) {
			findingsNamingTheLeftover = append(findingsNamingTheLeftover, finding)
		}
	}
	if len(findingsNamingTheLeftover) != 1 {
		t.Fatalf("got %d findings naming %s, want 1 row per worktree:\n%s",
			len(findingsNamingTheLeftover), detachedLeftoverName, renderedReport)
	}
	if findingsNamingTheLeftover[0].Category != verifyCategoryUndeterminedWorktreeLeftover {
		t.Errorf("the one row must be the undetermined-merge-state finding, got category %q",
			findingsNamingTheLeftover[0].Category)
	}
	for _, skippedProbe := range report.SkippedProbes {
		if strings.Contains(skippedProbe, detachedLeftoverName) {
			t.Errorf("no skipped-probe line may repeat the same missing branch, got: %s", skippedProbe)
		}
	}
	// The probe not running is still a reported fact, carried by the finding that
	// replaced the skipped line.
	remedy := findingsNamingTheLeftover[0].Remedy
	if !strings.Contains(remedy, "committed-queue-state") {
		t.Errorf("the remedy must name the check that could not run, got: %s", remedy)
	}
	if !strings.Contains(remedy, "unknown") {
		t.Errorf("an unrun check must read as unknown, never as clean, got: %s", remedy)
	}
}

// mergeFixtureBranchIntoIntegration merges a builder branch into the repo-root
// checkout, which is what makes `git merge-base --is-ancestor <branch> HEAD`
// answer "merged". Setup only.
func mergeFixtureBranchIntoIntegration(t *testing.T, repoRoot string, branchName string) {
	t.Helper()
	runGitInFixture(t, repoRoot, "merge", "--no-ff", "--no-edit", "--quiet", branchName)
}

// assertNotAdvertisedAsMechanicallyFixable holds the whole claim REQ-458 is
// about, for one leftover: present, not fixable, and — because the marker the
// board prints and the promise the remedy makes are two separate surfaces —
// neither the `[fixable]` routing nor the "nothing is lost" sentence appears.
func assertNotAdvertisedAsMechanicallyFixable(t *testing.T, report VerifyReport, category string, leftoverName string) VerifyFinding {
	t.Helper()
	renderedReport := renderVerifyReport(report)
	findings := findingsMentioning(report, category)
	if len(findings) != 1 {
		t.Fatalf("got %d %s findings, want 1:\n%s", len(findings), category, renderedReport)
	}
	finding := findings[0]
	if !strings.Contains(finding.Detail, leftoverName) {
		t.Errorf("the finding must name the worktree it is about, got: %s", finding.Detail)
	}
	if finding.Fixable {
		t.Errorf("%s must not be marked fixable — cleanup cannot resolve it mechanically", category)
	}
	if len(findingsMentioning(report, verifyCategoryMergedWorktreeLeftover)) != 0 {
		t.Errorf("a merged branch tip alone must not classify this as removable residue:\n%s", renderedReport)
	}
	if report.FixableCount() != 0 {
		t.Errorf("FixableCount = %d, want 0:\n%s", report.FixableCount(), renderedReport)
	}
	// "cleanup can fix" is the board's marker for Fixable (web/board-cards.js);
	// the rendered report spells the same routing this way. Neither may appear.
	if strings.Contains(renderedReport, "fixable: run do-work cleanup") {
		t.Errorf("the report must not route the user to cleanup for this finding:\n%s", renderedReport)
	}
	if strings.Contains(finding.Remedy, "nothing is lost") {
		t.Errorf("the remedy must not claim nothing is lost, got: %s", finding.Remedy)
	}
	if strings.Contains(finding.Remedy, "cleanup can fix") {
		t.Errorf("the remedy must not advertise cleanup as the fix, got: %s", finding.Remedy)
	}
	return finding
}

// REQ-412's real shape: the builder's branch was merged, but its worktree still
// holds uncommitted implementation edits. Merged-ness proves the COMMITS are
// contained in HEAD, never that the working tree is disposable — and cleanup
// Pass 5's `git worktree remove` runs without --force, so it would refuse this
// worktree outright. Advertising it as mechanically fixable contradicts the very
// command the remedy names.
func TestVerifyDoesNotAdvertiseADirtyMergedWorktreeAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-REQ-412-dirty-after-merge"
	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, "builder-output.txt")
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)

	// An ordinary source-file edit, uncommitted and outside do-work/, so this is
	// the dirtiness question and not the "state stays home" probe.
	writeFixtureFile(t, builderWorktree, "builder-output.txt", "builder work, still being edited\n")

	// The REQ reached the archive, so finishedness is established and the dirt is
	// the only thing standing between this worktree and mechanical removal — which
	// is what this test is about. REQ-458's classifier reads finishedness before
	// cleanliness, so a fixture with no REQ file at all would be answering the
	// earlier question (an id the board never saw) instead of this one.
	writeFixtureFile(t, repoRoot, "do-work/archive/REQ-412-dirty-after-merge.md",
		"---\nid: REQ-412\nstatus: completed\ntitle: finished work\nuser_request: UR-086\ncompleted_at: 2026-08-30T10:00:00Z\n---\n")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	finding := assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentUncommittedWork, leftoverName)
	// The two non-fixable merged cases must be tellable apart by the reader who
	// has to act on one of them, so each remedy names its own evidence.
	if !strings.Contains(finding.Remedy, "uncommitted") {
		t.Errorf("the remedy must name the uncommitted changes as what blocks removal, got: %s", finding.Remedy)
	}
	if findings := findingsMentioning(report, verifyCategoryWorktreeWroteQueueState); len(findings) != 0 {
		t.Errorf("an ordinary source edit is not a queue-state write — got %d findings:\n%s", len(findings), renderVerifyReport(report))
	}
}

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

func TestVerifyMatchesHiddenFlagFixture(t *testing.T) {
	const trackedPath = "tracked file.txt"
	for _, test := range hiddenFlagFixture {
		t.Run(test.name, func(t *testing.T) {
			repoRoot, builderWorktree := finishedVerifyWorktree(t, trackedPath)

			if test.tag == "h" || test.tag == "s" {
				runGitInFixture(t, builderWorktree, "update-index", "--assume-unchanged", "--", trackedPath)
			}
			if test.tag == "S" || test.tag == "s" {
				runGitInFixture(t, builderWorktree, "update-index", "--skip-worktree", "--", trackedPath)
			}
			wantStatus := ""
			switch test.worktreeFile {
			case "edited":
				writeFixtureFile(t, builderWorktree, trackedPath, "hidden edit\n")
			case "missing":
				if err := os.Remove(filepath.Join(builderWorktree, trackedPath)); err != nil {
					t.Fatal(err)
				}
			case "owned-link-only":
				const linkPath = "shared-deps"
				writeFixtureFile(t, repoRoot, "do-work/worktree-links", linkPath+"\n")
				writeFixtureFile(t, repoRoot, linkPath+"/package.txt", "dependency\n")
				mainWorktree, err := filepath.EvalSymlinks(repoRoot)
				if err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(filepath.Join(mainWorktree, linkPath), filepath.Join(builderWorktree, linkPath)); err != nil {
					t.Fatal(err)
				}
				wantStatus = "?? " + linkPath + "\x00"
			}
			if listing := runGitInFixture(t, builderWorktree, "ls-files", "-v", "-z", "--", trackedPath); listing != test.tag+" "+trackedPath+"\x00" {
				t.Fatalf("git ls-files fixture = %q, want tag %s for %s", listing, test.tag, trackedPath)
			}
			if status := runGitInFixture(t, builderWorktree, "status", "--porcelain", "-z", "--untracked-files=all"); status != wantStatus {
				t.Fatalf("fixture status = %q, want %q", status, wantStatus)
			}

			report, err := runVerifyProbes(repoRoot, time.Now())
			if err != nil {
				t.Fatal(err)
			}
			wantCategory := verifyCategoryMergedWorktreeLeftover
			if test.wantDirty {
				wantCategory = verifyCategoryWorktreePresentUncommittedWork
			}
			var findings []VerifyFinding
			for _, finding := range report.Findings {
				if finding.Subject == filepath.Base(builderWorktree) {
					findings = append(findings, finding)
				}
			}
			if len(findings) != 1 || findings[0].Category != wantCategory || findings[0].Fixable == test.wantDirty || !strings.Contains(findings[0].Detail, builderWorktree) {
				t.Errorf("worktree findings = %+v; want one %s finding for %s with Fixable=%t", findings, wantCategory, builderWorktree, !test.wantDirty)
			}
		})
	}
}

func TestVerifyReportsUnreadableWorktreeIndexFlags(t *testing.T) {
	repoRoot, builderWorktree := finishedVerifyWorktree(t, "tracked file.txt")
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	wrapperDirectory := t.TempDir()
	wrapper := `#!/bin/sh
if [ "$#" -eq 6 ] && [ "$1" = --no-optional-locks ] && [ "$2" = -C ] &&
   [ "$3" = "$VERIFY_FIXTURE_WORKTREE" ] && [ "$4" = ls-files ] &&
   [ "$5" = -v ] && [ "$6" = -z ]; then
    exit 1
fi
exec "$VERIFY_FIXTURE_GIT" "$@"
`
	if err := os.WriteFile(filepath.Join(wrapperDirectory, "git"), []byte(wrapper), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VERIFY_FIXTURE_GIT", gitPath)
	t.Setenv("VERIFY_FIXTURE_WORKTREE", builderWorktree)
	t.Setenv("PATH", wrapperDirectory+string(os.PathListSeparator)+os.Getenv("PATH"))
	if status := runGitInFixture(t, repoRoot, "--no-optional-locks", "-C", builderWorktree, "status", "--porcelain", "-z", "--untracked-files=all"); status != "" {
		t.Fatalf("fixture status = %q, want empty", status)
	}

	report, err := runVerifyProbes(repoRoot, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	leftoverName := filepath.Base(builderWorktree)
	assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentStateUnknown, leftoverName)
	assertRemovabilityProbeSkipped(t, report, leftoverName, "git ls-files", builderWorktree)
}

func finishedVerifyWorktree(t *testing.T, trackedPath string) (repoRoot, builderWorktree string) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	const leftoverName = "worktree-agent-REQ-782-finished"
	repoRoot = newWorktreeFixtureRepo(t)
	worktreeParent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	builderWorktree = addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, trackedPath)
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)
	writeFixtureFile(t, repoRoot, "do-work/archive/REQ-782-finished.md",
		"---\nid: REQ-782\nstatus: completed\ntitle: finished work\nuser_request: UR-086\ncompleted_at: 2026-08-30T10:00:00Z\n---\n")
	return repoRoot, builderWorktree
}

// REQ-436's real shape: clean worktree, merged branch, and a REQ still sitting in
// do-work/working/ before review and any remediation. The run owns the worktree
// until its REQ reaches its final path, so this is present-and-non-fixable rather
// than residue. The evidence is where the REQ file is, not whether any process is
// alive — REQ-073 forbids asking that.
func TestVerifyDoesNotAdvertiseAMergedWorktreeOfAnInFlightRequestAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-REQ-436-still-claimed"
	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, "builder-output.txt")
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)

	// Claimed recently enough that the stale-claim probe stays quiet: the subject
	// here is where the REQ file sits, not how long it has sat there.
	verifyInstant := time.Now().UTC()
	writeFixtureFile(t, repoRoot, "do-work/working/REQ-436-still-claimed.md",
		"---\nid: REQ-436\nstatus: claimed\ntitle: still in flight\nuser_request: UR-086\ncreated_at: "+
			verifyInstant.Add(-2*time.Hour).Format("2006-01-02T15:04:05Z")+"\nclaimed_at: "+
			verifyInstant.Add(-30*time.Minute).Format("2006-01-02T15:04:05Z")+"\n---\n")

	report, verifyError := runVerifyProbes(repoRoot, verifyInstant)
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	finding := assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentRunInFlight, leftoverName)
	if !strings.Contains(finding.Remedy, "REQ-436") {
		t.Errorf("the remedy must name the REQ whose run still owns this worktree, got: %s", finding.Remedy)
	}
	if !strings.Contains(finding.Remedy, "do-work/working/") {
		t.Errorf("the remedy must name the evidence it used, got: %s", finding.Remedy)
	}
}

// The other half of the correction: making merged-ness necessary must not make it
// useless. A clean worktree whose REQ has reached the archive is genuinely
// finished residue, and stays the one state cleanup Pass 5 resolves mechanically.
func TestVerifyStillAdvertisesCleanFinishedMergedResidueAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-REQ-413-finished"
	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, "builder-output.txt")
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)

	// The REQ reached its final path — present in the tree, and not in working/.
	writeFixtureFile(t, repoRoot, "do-work/archive/REQ-413-finished.md",
		"---\nid: REQ-413\nstatus: completed\ntitle: finished work\nuser_request: UR-086\ncompleted_at: 2026-08-30T10:00:00Z\n---\n")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	renderedReport := renderVerifyReport(report)
	mergedFindings := findingsMentioning(report, verifyCategoryMergedWorktreeLeftover)
	if len(mergedFindings) != 1 {
		t.Fatalf("got %d merged-leftover findings, want 1:\n%s", len(mergedFindings), renderedReport)
	}
	if !strings.Contains(mergedFindings[0].Detail, leftoverName) {
		t.Errorf("the finding must name the worktree it is about, got: %s", mergedFindings[0].Detail)
	}
	if !mergedFindings[0].Fixable {
		t.Errorf("clean merged residue from finished work is exactly what cleanup Pass 5 resolves mechanically:\n%s", renderedReport)
	}
	if !strings.Contains(renderedReport, "fixable: run do-work cleanup") {
		t.Errorf("the report must still route genuinely fixable residue to cleanup:\n%s", renderedReport)
	}
	for _, unwantedCategory := range []string{
		verifyCategoryWorktreePresentUncommittedWork,
		verifyCategoryWorktreePresentRunInFlight,
		verifyCategoryWorktreePresentStateUnknown,
	} {
		if findings := findingsMentioning(report, unwantedCategory); len(findings) != 0 {
			t.Errorf("finished residue must not be reported as %s — got %d findings:\n%s", unwantedCategory, len(findings), renderedReport)
		}
	}
}

// assertRemovabilityProbeSkipped pins the half of the fail-safe the category
// alone does not cover: an unestablished state must also be REPORTED as
// unverified. Without this line the report reads as "checked and clean" for a
// question nobody answered, and the state-unknown remedy points the reader at a
// skipped-probes list that never names the read that failed.
func assertRemovabilityProbeSkipped(t *testing.T, report VerifyReport, leftoverName string, evidenceFragments ...string) {
	t.Helper()
	var matchingProbes []string
	for _, skippedProbe := range report.SkippedProbes {
		if strings.Contains(skippedProbe, "worktree removability probe for "+leftoverName) {
			matchingProbes = append(matchingProbes, skippedProbe)
		}
	}
	if len(matchingProbes) != 1 {
		t.Fatalf("got %d skipped removability probes for %s, want 1:\n%s",
			len(matchingProbes), leftoverName, renderVerifyReport(report))
	}
	for _, evidenceFragment := range evidenceFragments {
		if !strings.Contains(matchingProbes[0], evidenceFragment) {
			t.Errorf("the skipped probe must name %q as the read that failed, got: %s",
				evidenceFragment, matchingProbes[0])
		}
	}
}

// The defect REQ-458's review reproduced twice at the CLI: a merged, clean
// worktree whose REQ id the board has never seen printed as fixable residue,
// with a remedy asserting the REQ "has left do-work/working/" — which verify had
// not read. Absence is not archival. The id may name a REQ that was never
// written, was renamed, or sits where the walk reports it as a stray, and none
// of those says the run that created the worktree finished.
func TestVerifyDoesNotAdvertiseAMergedWorktreeOfARequestTheBoardNeverSawAsFixable(t *testing.T) {
	const leftoverName = "worktree-agent-REQ-777-unknown"
	for _, fixtureCase := range []struct {
		name             string
		plantRequestFile func(t *testing.T, repoRoot string)
	}{
		{
			name:             "no REQ file anywhere in the tree",
			plantRequestFile: func(*testing.T, string) {},
		},
		{
			// The board already warns about this shape on its own
			// (stray-req-file): a REQ parked outside queue/working/archive never
			// reaches the request index, so its `status: claimed` is unreadable
			// here no matter what it says.
			name: "the REQ file is parked outside the scanned sections",
			plantRequestFile: func(t *testing.T, repoRoot string) {
				writeFixtureFile(t, repoRoot, "do-work/user-requests/UR-086/REQ-777-unknown.md",
					"---\nid: REQ-777\nstatus: claimed\ntitle: parked outside the queue\nuser_request: UR-086\n---\n")
			},
		},
	} {
		t.Run(fixtureCase.name, func(t *testing.T) {
			repoRoot := newWorktreeFixtureRepo(t)
			worktreeParent := t.TempDir()

			builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
			commitFixtureWork(t, builderWorktree, "builder-output.txt")
			mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)
			fixtureCase.plantRequestFile(t, repoRoot)

			report, verifyError := runVerifyProbes(repoRoot, time.Now())
			if verifyError != nil {
				t.Fatalf("runVerifyProbes: %v", verifyError)
			}
			assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentStateUnknown, leftoverName)
			assertRemovabilityProbeSkipped(t, report, leftoverName, "REQ-777")
		})
	}
}

// The first path into the fail-safe: a name that follows the worktree-agent-*
// convention but carries no REQ id, so there is no request to look up at all.
func TestVerifyDoesNotAdvertiseAMergedWorktreeWithoutARequestIdAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-hotfix-without-an-id"
	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, "builder-output.txt")
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentStateUnknown, leftoverName)
	assertRemovabilityProbeSkipped(t, report, leftoverName, "carries no REQ-NNN id")
}

// The third path: the REQ is on the board and archived, but `git status` inside
// the worktree cannot answer, so cleanliness is unestablished. Deleting the
// worktree directory produces exactly that — `git worktree list` still reports
// the worktree (nothing has pruned it), while a status run in a path that is not
// there fails.
func TestVerifyDoesNotAdvertiseAMergedWorktreeWithAnUnreadableStatusAsFixable(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-REQ-778-status-unreadable"
	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, builderWorktree, "builder-output.txt")
	mergeFixtureBranchIntoIntegration(t, repoRoot, leftoverName)

	// Archived, so the run is genuinely finished: the ONLY unestablished fact
	// here is whether the worktree is clean.
	writeFixtureFile(t, repoRoot, "do-work/archive/REQ-778-status-unreadable.md",
		"---\nid: REQ-778\nstatus: completed\ntitle: finished work\nuser_request: UR-086\ncompleted_at: 2026-08-30T10:00:00Z\n---\n")

	if removeError := os.RemoveAll(builderWorktree); removeError != nil {
		t.Fatalf("remove worktree directory: %v", removeError)
	}

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	assertNotAdvertisedAsMechanicallyFixable(t, report, verifyCategoryWorktreePresentStateUnknown, leftoverName)
	assertRemovabilityProbeSkipped(t, report, leftoverName, "git status")
}

// writeFixtureFile writes one file under a checkout, creating parents. Used to
// plant queue state where it does or does not belong.
func writeFixtureFile(t *testing.T, checkoutPath string, relativePath string, content string) {
	t.Helper()
	absolutePath := filepath.Join(checkoutPath, relativePath)
	if mkdirError := os.MkdirAll(filepath.Dir(absolutePath), 0o755); mkdirError != nil {
		t.Fatalf("mkdir for %s: %v", relativePath, mkdirError)
	}
	if writeError := os.WriteFile(absolutePath, []byte(content), 0o644); writeError != nil {
		t.Fatalf("write %s: %v", relativePath, writeError)
	}
}

const forgedQueueRequest = "---\nid: REQ-999\nstatus: pending\ntitle: forged by a builder\n---\n"

// The gap REQ-072 requirement 3 actually asked about: a builder that wrote queue
// state and then COMMITTED it on its own branch. That is the likely shape, since
// a builder commits its work by design — and it leaves the worktree clean, so a
// porcelain-only probe sees nothing.
func TestVerifyFlagsQueueStateCommittedOnABuilderBranch(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-010-impersonator")
	writeFixtureFile(t, builderWorktree, "do-work/queue/REQ-999-forged.md", forgedQueueRequest)
	runGitInFixture(t, builderWorktree, "add", "do-work/queue/REQ-999-forged.md")
	runGitInFixture(t, builderWorktree, "commit", "--quiet", "-m", "builder wrote queue state")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	committedFindings := findingsMentioning(report, verifyCategoryWorktreeCommittedQueueState)
	if len(committedFindings) != 1 {
		t.Fatalf("got %d committed-queue-state findings, want 1:\n%s", len(committedFindings), renderVerifyReport(report))
	}
	if !strings.Contains(committedFindings[0].Detail, "REQ-999-forged.md") {
		t.Errorf("finding must name the path the builder wrote, got: %s", committedFindings[0].Detail)
	}
	// The two states need different remedies — one is inside the branch about to
	// be merged, the other is loose in a working tree — so the detail must say
	// which was found rather than leaving the reader to guess.
	if !strings.Contains(committedFindings[0].Detail, "committed") {
		t.Errorf("finding must say the edits are committed on the branch, got: %s", committedFindings[0].Detail)
	}
	if committedFindings[0].Fixable {
		t.Error("discarding a builder's commits is never mechanical — this must not be marked fixable")
	}
}

// Requirement 1: the merge-base comparison is added ALONGSIDE the porcelain
// check, not in place of it. A merge-base diff cannot see uncommitted edits.
func TestVerifyStillFlagsUncommittedQueueStateInAWorktree(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-011-loose-edit")
	writeFixtureFile(t, builderWorktree, "do-work/queue/REQ-999-forged.md", forgedQueueRequest)

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	dirtyFindings := findingsMentioning(report, verifyCategoryWorktreeWroteQueueState)
	if len(dirtyFindings) != 1 {
		t.Fatalf("got %d uncommitted-queue-state findings, want 1:\n%s", len(dirtyFindings), renderVerifyReport(report))
	}
	if dirtyFindings[0].Fixable {
		t.Error("uncommitted builder queue edits are a human decision — not fixable")
	}
}

// Requirement 4, and the regression test that makes widening the probe safe: a
// worktree whose do-work/ is merely BEHIND the main tree is the legitimate stale
// snapshot the original narrowing was protecting. Three-dot diff semantics are
// what keep it silent — the orchestrator's later queue commits are on the
// integration branch's side of the merge base, not the builder's.
//
// It also pins requirement 6: REQ-082 grants a builder exactly one main-tree
// write, its own REQ-NNN-handback.md, absolute and never committed. Planted here
// in the main tree, it must be invisible to both states.
func TestVerifyIgnoresAStaleQueueSnapshotAndTheHandBackFile(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	// Branch point: the builder's worktree is created here and never touches do-work/.
	addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-012-innocent")

	// The orchestrator then moves the main tree on, exactly as a live run does.
	writeFixtureFile(t, repoRoot, "do-work/archive/REQ-071-archived-later.md",
		"---\nid: REQ-071\nstatus: completed\ntitle: archived after the branch point\ncompleted_at: 2026-08-03T10:00:00Z\ncommit: abc1234\n---\n")
	runGitInFixture(t, repoRoot, "add", "-A")
	runGitInFixture(t, repoRoot, "commit", "--quiet", "-m", "orchestrator archived a REQ")

	// REQ-082's one permitted main-tree write by the builder: absolute path, never
	// committed. It must not read as an owner impersonation.
	writeFixtureFile(t, repoRoot, "do-work/runs/work-2026-08-03-120000/REQ-012-handback.md",
		"# Hand-back\n\nbranch: worktree-agent-REQ-012-innocent\n")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if committedFindings := findingsMentioning(report, verifyCategoryWorktreeCommittedQueueState); len(committedFindings) != 0 {
		t.Errorf("a stale snapshot is not an impersonation — got %d findings:\n%s", len(committedFindings), renderVerifyReport(report))
	}
	if dirtyFindings := findingsMentioning(report, verifyCategoryWorktreeWroteQueueState); len(dirtyFindings) != 0 {
		t.Errorf("the main tree's uncommitted hand-back file must not be read as a worktree write — got %d findings:\n%s", len(dirtyFindings), renderVerifyReport(report))
	}
}

// A repo whose changelog does not follow the house entry key must not produce
// bogus release findings — the Changelog Entry Procedure's precedence rule says
// match the existing format, so these two probes skip with a note instead.
func TestVerifySkipsReleaseProbesOnAForeignChangelogFormat(t *testing.T) {
	keepAChangelogBody := `# Changelog

## [Unreleased]
### Added
- Something.
`
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", keepAChangelogBody},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if len(findingsMentioning(report, verifyCategoryVersionChangelogMismatch)) != 0 {
		t.Error("a foreign changelog format must not yield a version-ordering finding")
	}
	if len(findingsMentioning(report, verifyCategoryReusedChangelogTitle)) != 0 {
		t.Error("a foreign changelog format must not yield a reused-title finding")
	}
	// The skip must be reported and must name the changelog — silence would read
	// as "checked and clean," and a generic skip line would not tell the user
	// which invariant went unverified.
	skippedChangelogProbe := false
	for _, skippedProbe := range report.SkippedProbes {
		if strings.Contains(skippedProbe, "CHANGELOG.md") {
			skippedChangelogProbe = true
		}
	}
	if !skippedChangelogProbe {
		t.Errorf("the changelog-format skip must be reported by name, got: %v", report.SkippedProbes)
	}
}

// TestParsePorcelainStatusPathsKeepsSpacesAndRenames pins the porcelain-v1
// parsing contract: the path is everything after the fixed 3-byte prefix, so a
// path containing spaces survives whole (the last-whitespace-field parse used
// to truncate "REQ-12 draft copy.md" to "copy.md" in the dirty-worktree report
// line), a rename keeps its destination side, and git's double-quoting of
// special-character paths is stripped for display.
func TestParsePorcelainStatusPathsKeepsSpacesAndRenames(t *testing.T) {
	statusOutput := strings.Join([]string{
		` M do-work/queue/REQ-12 draft copy.md`,
		`?? do-work/queue/REQ-13-normal.md`,
		`R  do-work/queue/REQ-14-old.md -> do-work/queue/REQ-14-new.md`,
		`?? "do-work/queue/REQ-15 quoted name.md"`,
		``,
	}, "\n")
	got := parsePorcelainStatusPaths(statusOutput)
	want := []string{
		"do-work/queue/REQ-12 draft copy.md",
		"do-work/queue/REQ-13-normal.md",
		"do-work/queue/REQ-14-new.md",
		"do-work/queue/REQ-15 quoted name.md",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parsePorcelainStatusPaths mismatch:\ngot  %q\nwant %q", got, want)
	}
}

// TestCheckpointMentionedRequestIdsSkipsGlobPatterns pins the false positive a
// real CHECKPOINT.md produced: session notes quoting the shell glob
// `REQ-0[0-9][0-9]-*.md` made the scanner report a ghost "REQ-0". A digit run
// continuing into `[` is a pattern, not an id; ids wrapped in markdown
// emphasis or ending a question must still be found.
func TestCheckpointMentionedRequestIdsSkipsGlobPatterns(t *testing.T) {
	checkpointText := strings.Join([]string{
		"last_completed: REQ-093",
		"cleanup ran `rm -f kb/raw/inbox/REQ-0[0-9][0-9]-*.md` over the inbox",
		"**REQ-088** closed; did REQ-074? REQ-093 again.",
	}, "\n")
	got := checkpointMentionedRequestIds(checkpointText)
	want := []string{"REQ-093", "REQ-088", "REQ-074"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("checkpointMentionedRequestIds mismatch:\ngot  %q\nwant %q", got, want)
	}
}

// assigned_to is advisory, and clearing it is part of Step 2's claim
// (actions/work.md). A REQ that reached do-work/working/ still carrying the field
// means either the claim skipped the clear, or a session claimed work earmarked
// for somebody else without meaning to. Either way the marker is now lying to
// every other checkout: it says "skip me", about a REQ already being built here.
func TestVerifyFlagsAssignedRequestClaimedHere(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/working/REQ-070-claimed-but-assigned.md",
			"---\nid: REQ-070\nstatus: claimed\ntitle: claimed but still earmarked\nassigned_to: \"cloud-alpha\"\nclaimed_at: " +
				time.Now().UTC().Format(time.RFC3339) + "\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	assignedFindings := findingsMentioning(report, verifyCategoryAssignedElsewhereClaimedHere)
	if len(assignedFindings) != 1 {
		t.Fatalf("got %d assigned-elsewhere findings, want 1:\n%s", len(assignedFindings), renderVerifyReport(report))
	}
	if !strings.Contains(assignedFindings[0].Detail, "cloud-alpha") {
		t.Errorf("finding must name the assignee verbatim so the reader knows whose marker it is, got %q", assignedFindings[0].Detail)
	}
	if assignedFindings[0].Fixable {
		t.Error("clearing somebody else's claim marker is a human decision — cleanup must not advertise it as mechanical")
	}
}

func TestVerifyIgnoresAnAssignedRequestStillInTheQueue(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		// Earmarked and NOT claimed here: this is the field working exactly as designed.
		{"do-work/queue/REQ-071-earmarked.md",
			"---\nid: REQ-071\nstatus: pending\ntitle: earmarked and left alone\nassigned_to: \"cloud-alpha\"\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if found := findingsMentioning(report, verifyCategoryAssignedElsewhereClaimedHere); len(found) != 0 {
		t.Fatalf("an assigned REQ sitting in the queue is the normal case, got %d findings:\n%s",
			len(found), renderVerifyReport(report))
	}
}

// A terminally-resolved REQ stranded in do-work/working/ while still carrying
// assigned_to used to trip both probes, and the assigned-elsewhere remedy then told
// the user to clear or release a claim on work that was already done. The
// stranded-finished probe owns that state (it is fixable, and cleanup Pass 0 sweeps
// it), so the assigned-elsewhere probe must stay silent on it. Both halves of the
// terminal set are covered here — `completed` and `cancelled` — because the
// carve-out keys on isTerminalResolvedStatus, not on completion alone. The converse
// case (a non-terminal assigned REQ in working/ must still be flagged) is
// TestVerifyFlagsAssignedRequestClaimedHere, above.
func TestVerifyStrandedFinishedAssignedRequestFiresOnlyTheStrandedProbe(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/working/REQ-072-finished-but-earmarked.md",
			"---\nid: REQ-072\nstatus: completed\ntitle: stranded completed claim\nassigned_to: \"cloud-alpha\"\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
		{"do-work/working/REQ-073-cancelled-but-earmarked.md",
			"---\nid: REQ-073\nstatus: cancelled\ntitle: stranded cancelled claim\nassigned_to: \"cloud-beta\"\ncompleted_at: 2026-08-01T11:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	strandedFindings := findingsMentioning(report, verifyCategoryStrandedFinishedRequest)
	if len(strandedFindings) != 2 {
		t.Fatalf("got %d stranded-finished findings, want 2 (one completed, one cancelled):\n%s",
			len(strandedFindings), renderVerifyReport(report))
	}
	if found := findingsMentioning(report, verifyCategoryAssignedElsewhereClaimedHere); len(found) != 0 {
		t.Fatalf("a terminally-resolved REQ is not being built here — the assigned-elsewhere probe must not double-fire, got %d findings:\n%s",
			len(found), renderVerifyReport(report))
	}
}

func TestVerifyAllowsReviewGeneratedMemberUnderClosedUserRequest(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-095/input.md", "---\nid: UR-095\ntitle: closed UR with review follow-ups\nrequests: [REQ-090]\n---\n"},
		{"do-work/queue/REQ-090-review-generated.md",
			"---\nid: REQ-090\nstatus: pending\ntitle: legitimate queued review follow-up\nuser_request: UR-095\nreview_generated: true\n---\n"},
		{"do-work/working/REQ-091-review-generated.md",
			"---\nid: REQ-091\nstatus: claimed\ntitle: legitimate working review follow-up\nuser_request: UR-095\nreview_generated: true\nclaimed_at: " + time.Now().UTC().Format(time.RFC3339) + "\n---\n"},
		{"do-work/queue/REQ-092-ordinary.md",
			"---\nid: REQ-092\nstatus: pending\ntitle: ordinary live member\nuser_request: UR-095\nreview_generated: false\n---\n"},
		{"do-work/working/REQ-093-noncanonical-marker.md",
			"---\nid: REQ-093\nstatus: claimed\ntitle: noncanonical marker is ordinary\nuser_request: UR-095\nreview_generated: \"TRUE\"\nclaimed_at: " + time.Now().UTC().Format(time.RFC3339) + "\n---\n"},
		{"do-work/queue/REQ-094-finished-review-generated.md",
			"---\nid: REQ-094\nstatus: completed\ntitle: stranded finished review follow-up\nuser_request: UR-095\nreview_generated: true\ncompleted_at: 2026-08-01T10:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	liveMemberFindings := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember)
	if len(liveMemberFindings) != 1 {
		t.Fatalf("got %d archived-UR-live-member findings, want 1 for the ordinary siblings:\n%s",
			len(liveMemberFindings), renderVerifyReport(report))
	}
	detail := liveMemberFindings[0].Detail
	for _, ordinaryRequestId := range []string{"REQ-092", "REQ-093"} {
		if !strings.Contains(detail, ordinaryRequestId) {
			t.Errorf("ordinary member %s must remain reported, got %q", ordinaryRequestId, detail)
		}
	}
	for _, exemptRequestId := range []string{"REQ-090", "REQ-091", "REQ-094"} {
		if strings.Contains(detail, exemptRequestId) {
			t.Errorf("review-generated or terminal member %s must not be reported as an ordinary live anomaly, got %q", exemptRequestId, detail)
		}
	}
	if liveMemberFindings[0].Fixable {
		t.Error("resolving an ordinary live member under a closed UR is a human decision — not mechanical")
	}
	if strings.Contains(liveMemberFindings[0].Remedy, "user-requests/") ||
		strings.Contains(strings.ToLower(liveMemberFindings[0].Remedy), "bring the ur folder back") {
		t.Errorf("remedy must keep the archived UR closed, got %q", liveMemberFindings[0].Remedy)
	}
	if !strings.Contains(strings.ToLower(liveMemberFindings[0].Remedy), "archived") {
		t.Errorf("remedy must explicitly preserve the UR's archived state, got %q", liveMemberFindings[0].Remedy)
	}

	strandedFindings := findingsMentioning(report, verifyCategoryStrandedFinishedRequest)
	if len(strandedFindings) != 1 || strandedFindings[0].Subject != "REQ-094" {
		t.Fatalf("terminal review-generated member must remain owned by stranded-finished, got %d findings:\n%s",
			len(strandedFindings), renderVerifyReport(report))
	}
}

// A UR moves to do-work/archive/ only once every member REQ is terminally
// resolved (actions/work.md Step 8). A member still in queue/ or working/ after
// the UR was archived means the closure check passed on stale information, or a
// cleanup pass moved the folder by hand — and the live REQ is now orphaned from
// the input.md that explains it.
func TestVerifyFlagsArchivedUserRequestWithALiveMember(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-090/input.md", "---\nid: UR-090\ntitle: archived too early\nrequests: [REQ-080]\n---\n"},
		{"do-work/archive/UR-090/REQ-079-done.md",
			"---\nid: REQ-079\nstatus: completed\ntitle: done\nuser_request: UR-090\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
		{"do-work/queue/REQ-080-still-live.md",
			"---\nid: REQ-080\nstatus: pending\ntitle: still live\nuser_request: UR-090\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	liveMemberFindings := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember)
	if len(liveMemberFindings) != 1 {
		t.Fatalf("got %d archived-UR-live-member findings, want 1:\n%s",
			len(liveMemberFindings), renderVerifyReport(report))
	}
	detail := liveMemberFindings[0].Detail
	// The archived UR is the finding's Subject and the live members are its detail
	// (REQ-588): the board prints the UR once as a heading over its rows.
	if liveMemberFindings[0].Subject != "UR-090" || !strings.Contains(detail, "REQ-080") {
		t.Errorf("finding must name both the archived UR and the live member, got subject %q detail %q",
			liveMemberFindings[0].Subject, detail)
	}
	if strings.Contains(detail, "REQ-079") {
		t.Errorf("the terminally-resolved member is not the problem and must not be listed, got %q", detail)
	}
	if liveMemberFindings[0].Fixable {
		t.Error("un-archiving a UR or force-resolving a live REQ are both human decisions — not mechanical")
	}
}

func TestVerifyIgnoresAnArchivedUserRequestWhoseMembersAreAllResolved(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-091/input.md", "---\nid: UR-091\ntitle: properly closed\nrequests: [REQ-081]\n---\n"},
		{"do-work/archive/UR-091/REQ-081-done.md",
			"---\nid: REQ-081\nstatus: completed\ntitle: done\nuser_request: UR-091\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if found := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember); len(found) != 0 {
		t.Fatalf("a fully-closed archived UR is the normal case, got %d findings:\n%s",
			len(found), renderVerifyReport(report))
	}
}

// The UR's own `requests:` array is capture-time-only and can be wrong in both
// directions; the closure predicate actions/work.md Step 8 evaluates is a scan of
// `user_request:` frontmatter. This fixture makes the two disagree: the array omits
// the live member entirely, so a probe reading the array sees a closed UR.
func TestVerifyLiveMemberProbeScansUserRequestFrontmatterNotTheUrArray(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-092/input.md", "---\nid: UR-092\ntitle: array disagrees with the tree\nrequests: [REQ-082]\n---\n"},
		{"do-work/archive/UR-092/REQ-082-done.md",
			"---\nid: REQ-082\nstatus: completed\ntitle: done\nuser_request: UR-092\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
		// Points at UR-092 by frontmatter, absent from its requests: array.
		{"do-work/working/REQ-083-unlisted-live-member.md",
			"---\nid: REQ-083\nstatus: claimed\ntitle: unlisted but live\nuser_request: UR-092\nclaimed_at: " +
				time.Now().UTC().Format(time.RFC3339) + "\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	liveMemberFindings := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember)
	if len(liveMemberFindings) != 1 {
		t.Fatalf("got %d findings, want 1 — the probe must scan user_request: frontmatter, not the UR's requests: array:\n%s",
			len(liveMemberFindings), renderVerifyReport(report))
	}
	if !strings.Contains(liveMemberFindings[0].Detail, "REQ-083") {
		t.Errorf("finding must name the unlisted live member, got %q", liveMemberFindings[0].Detail)
	}
}

// resolveRepoRootOrDefault returns an explicit --repo-root override verbatim, so
// `verify --repo-root .` produces ticket paths with no leading separator. The
// archived-UR probe used to require a leading "/do-work/archive/" and therefore
// recognized nothing in that mode — silently, which is the worst way for a probe to
// fail. Every other test here builds fixtures under t.TempDir() (absolute), so none
// of them could catch it. Found by review on PR #128.
func TestVerifyFlagsArchivedUserRequestLiveMemberUnderARelativeRepoRoot(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-093/input.md", "---\nid: UR-093\ntitle: archived early\nrequests: [REQ-084]\n---\n"},
		{"do-work/archive/UR-093/REQ-084-done.md",
			"---\nid: REQ-084\nstatus: completed\ntitle: done\nuser_request: UR-093\ncompleted_at: 2026-08-01T10:00:00Z\ncommit: abc1234\n---\n"},
		{"do-work/queue/REQ-085-still-live.md",
			"---\nid: REQ-085\nstatus: pending\ntitle: still live\nuser_request: UR-093\n---\n"},
	})

	originalWorkingDirectory, getwdError := os.Getwd()
	if getwdError != nil {
		t.Fatalf("Getwd: %v", getwdError)
	}
	if chdirError := os.Chdir(repoRoot); chdirError != nil {
		t.Fatalf("Chdir: %v", chdirError)
	}
	t.Cleanup(func() { _ = os.Chdir(originalWorkingDirectory) })

	// "." is the shape actions/forensics.md Check 14 can pass, and the shape the
	// leading-slash match could never satisfy.
	report, verifyError := runVerifyProbes(".", time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	liveMemberFindings := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember)
	if len(liveMemberFindings) != 1 {
		t.Fatalf("got %d findings under a relative repo root, want 1 — the probe must not depend on a leading separator:\n%s",
			len(liveMemberFindings), renderVerifyReport(report))
	}
	if !strings.Contains(liveMemberFindings[0].Detail, "REQ-085") {
		t.Errorf("finding must name the live member, got %q", liveMemberFindings[0].Detail)
	}
}

// The same probe must still refuse a directory merely named "archive" that is not
// this project's do-work archive — the reason the match is separator-anchored.
func TestIsArchivedUserRequestPathRejectsLookalikeDirectories(t *testing.T) {
	for _, archivedPath := range []string{
		"do-work/archive/UR-001/input.md",
		"/abs/repo/do-work/archive/UR-001/input.md",
		"./do-work/archive/UR-001/input.md",
	} {
		if !isArchivedUserRequestPath(archivedPath) {
			t.Errorf("isArchivedUserRequestPath(%q) = false, want true", archivedPath)
		}
	}
	for _, livePath := range []string{
		"do-work/user-requests/UR-001/input.md",
		"/abs/repo/do-work/user-requests/UR-001/input.md",
		"my-do-work/archive/UR-001/input.md", // not this project's do-work/
		"archive/UR-001/input.md",            // bare archive/, no do-work/ segment
		"docs/archive/UR-001/input.md",
	} {
		if isArchivedUserRequestPath(livePath) {
			t.Errorf("isArchivedUserRequestPath(%q) = true, want false", livePath)
		}
	}
}

// verify was blind to completion anomalies until REQ-214: it reported
// "OK: no findings" on a tree whose summary showed a flagged anomaly strip.
// The probe forwards buildBoard's structured evidence, one finding per ticket.
func TestVerifyLiftsCompletionAnomaliesIntoFindings(t *testing.T) {
	board := &Board{}
	board.Columns.CompletionAnomalies = []*RequestTicket{{
		RequestId:               "REQ-9330",
		Status:                  "completed",
		CompletionAnomaly:       true,
		CompletionAnomalyReason: reversedSpanAnomalyReason(t),
	}}
	report := VerifyReport{}
	appendCompletionAnomalyFindings(&report, ".", board)
	if len(report.Findings) != 1 {
		t.Fatalf("findings = %d, want 1", len(report.Findings))
	}
	finding := report.Findings[0]
	if finding.Category != verifyCategoryCompletionAnomaly {
		t.Fatalf("category = %q, want %q", finding.Category, verifyCategoryCompletionAnomaly)
	}
	if finding.Subject != "REQ-9330" || !strings.Contains(finding.Detail, "is earlier than claimed_at") {
		t.Fatalf("subject %q detail %q, want the ticket id and its reason forwarded", finding.Subject, finding.Detail)
	}

	cleanReport := VerifyReport{}
	appendCompletionAnomalyFindings(&cleanReport, ".", &Board{})
	if len(cleanReport.Findings) != 0 {
		t.Fatalf("clean board produced %d findings, want 0", len(cleanReport.Findings))
	}
}

// When git (or the repository) is unavailable, a hash-only anomaly is
// indistinguishable from a healthy record — the same dating probe fails for
// every valid hash — so it routes to SkippedProbes per the ExitCode contract.
// Classes that are on-disk defects regardless of git (a reversed span here)
// still fail the check in the same environment.
func TestHashOnlyAnomalySkippedWhenGitUnavailable(t *testing.T) {
	nonRepoRoot := t.TempDir()
	board := &Board{}
	board.Columns.CompletionAnomalies = []*RequestTicket{
		{
			RequestId:               "REQ-9331",
			Status:                  "completed",
			CommitHash:              "deadbeef",
			CompletionTimeSource:    CompletionUnresolved,
			CompletionAnomalyReason: `commit "deadbeef" could not be dated — the hash is unknown to git, or git/the repository is unavailable`,
		},
		{
			RequestId:               "REQ-9332",
			Status:                  "completed",
			ClaimedAt:               "2026-01-02T10:00:00Z",
			CompletedAt:             "2026-01-01T10:00:00Z",
			CompletionAnomaly:       true,
			CompletionAnomalyReason: reversedSpanAnomalyReason(t),
		},
	}
	report := VerifyReport{}
	appendCompletionAnomalyFindings(&report, nonRepoRoot, board)
	if len(report.Findings) != 1 || report.Findings[0].Subject != "REQ-9332" {
		t.Fatalf("findings = %v, want exactly the reversed-span ticket REQ-9332", report.Findings)
	}
	sawSkip := false
	for _, skippedProbe := range report.SkippedProbes {
		if strings.Contains(skippedProbe, "REQ-9331") {
			sawSkip = true
		}
	}
	if !sawSkip {
		t.Fatalf("SkippedProbes = %v, want the hash-only ticket REQ-9331 routed there", report.SkippedProbes)
	}
}

// The captured RED from REQ-280: an archived REQ claimed before it was created,
// with a forward claimed_at → completed_at span so detectCompletionAnomaly stays
// silent. Before the ordering probe this fixture produced `OK: no findings` and
// exit 0 — a fabricated claimed_at was invisible to every check the suite had
// unless it happened to invert the one pair model.go already compared.
func TestVerifyFlagsCreatedAfterClaimed(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-800-ordering-wedge.md",
			"---\nid: REQ-800\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-18T09:00:00Z\n" +
				"completed_at: 2026-08-19T14:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering)
	if len(orderingFindings) != 1 {
		t.Fatalf("got %d ordering findings, want 1:\n%s", len(orderingFindings), renderVerifyReport(report))
	}
	// Both field names and both raw values, so the reader can repair without reopening the file.
	if orderingFindings[0].Subject != "REQ-800" {
		t.Errorf("ordering finding subject = %q, want the REQ it is about", orderingFindings[0].Subject)
	}
	for _, required := range []string{"created_at", "claimed_at",
		"2026-08-19T12:00:00Z", "2026-08-18T09:00:00Z"} {
		if !strings.Contains(orderingFindings[0].Detail, required) {
			t.Errorf("ordering finding detail %q omits %q", orderingFindings[0].Detail, required)
		}
	}
	// An archived file's remedy must name the archive repair, not hand git archaeology.
	if !strings.Contains(orderingFindings[0].Remedy, "do-work-cli.sh --format text audit-archive-timestamps") {
		t.Errorf("archive remedy %q does not name the canonical audit command", orderingFindings[0].Remedy)
	}
	// `do-work cleanup` cannot rewrite stamps, so the fixable count must not claim it can.
	if orderingFindings[0].Fixable {
		t.Error("ordering finding is marked Fixable, but cleanup does not repair stamps")
	}
	if report.ExitCode() != 1 {
		t.Errorf("ordering violation exit code = %d, want 1", report.ExitCode())
	}
}

// A REQ can be wrong in both pairs. Each is its own finding, because collapsing
// them would show the reader half the repair.
func TestVerifyReportsEachViolatedTimestampPairSeparately(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-801-both-pairs.md",
			"---\nid: REQ-801\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-18T09:00:00Z\n" +
				"completed_at: 2026-08-17T08:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering)
	if len(orderingFindings) != 2 {
		t.Fatalf("got %d ordering findings, want 2 (one per violated pair):\n%s",
			len(orderingFindings), renderVerifyReport(report))
	}
}

// Queue and working files are repaired by the SessionStart hook, so their remedy
// must say so rather than sending the reader to the archive-only tool.
func TestVerifyRoutesQueueOrderingRemedyToTheSessionStartRepairer(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-802-queue-ordering.md",
			"---\nid: REQ-802\ntitle: fixture\nstatus: pending\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-18T09:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering)
	if len(orderingFindings) != 1 {
		t.Fatalf("got %d ordering findings, want 1:\n%s", len(orderingFindings), renderVerifyReport(report))
	}
	if !strings.Contains(orderingFindings[0].Remedy, "do-work-cli.sh --format text repair-req-timestamps") {
		t.Errorf("queue remedy %q does not name the canonical repair command", orderingFindings[0].Remedy)
	}
	if strings.Contains(orderingFindings[0].Remedy, "audit-archive-timestamps.sh") {
		t.Errorf("queue remedy %q sends the reader to the archive-only tool", orderingFindings[0].Remedy)
	}
}

// Equal stamps are legal and must not be reported: Step 2's claim and Step 3.6's
// estimate legitimately read the same instant, and an absent or unparseable stamp
// is other checks' territory — the same carve-out detectCompletionAnomaly holds.
// Without this the probe would fire on a large share of a real queue.
func TestVerifyAcceptsEqualAbsentAndUnparseableTimestamps(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-803-equal.md",
			"---\nid: REQ-803\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-19T12:00:00Z\n" +
				"completed_at: 2026-08-19T12:00:00Z\n---\n"},
		{"do-work/archive/REQ-804-absent.md",
			"---\nid: REQ-804\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\ncompleted_at: 2026-08-19T14:00:00Z\n---\n"},
		{"do-work/archive/REQ-805-unparseable.md",
			"---\nid: REQ-805\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: not-a-timestamp\n" +
				"completed_at: 2026-08-19T14:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering); len(orderingFindings) != 0 {
		t.Errorf("got %d ordering findings, want 0:\n%s", len(orderingFindings), renderVerifyReport(report))
	}
}

// The outer pair: with claimed_at absent, nothing spans created_at and completed_at,
// so an impossible ordering would pass every other comparison. Checked only in that
// case, so a REQ with a parseable claimed_at never gets a third finding for a defect
// the two inner pairs already report.
func TestVerifyFlagsCreatedAfterCompletedWhenClaimedIsAbsent(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-806-outer-pair.md",
			"---\nid: REQ-806\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\ncompleted_at: 2026-08-18T09:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering)
	if len(orderingFindings) != 1 {
		t.Fatalf("got %d ordering findings, want 1:\n%s", len(orderingFindings), renderVerifyReport(report))
	}
	if !strings.Contains(orderingFindings[0].Detail, "created_at") ||
		!strings.Contains(orderingFindings[0].Detail, "completed_at") {
		t.Errorf("outer-pair detail %q does not name both fields", orderingFindings[0].Detail)
	}
}

// The guard: a fully-reversed REQ with a parseable claimed_at reports exactly the
// two inner pairs, never a third for the outer one.
func TestVerifyDoesNotDoubleReportTheOuterPair(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-807-fully-reversed.md",
			"---\nid: REQ-807\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-18T09:00:00Z\n" +
				"completed_at: 2026-08-17T08:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if orderingFindings := findingsMentioning(report, verifyCategoryTimestampOrdering); len(orderingFindings) != 2 {
		t.Errorf("got %d ordering findings, want exactly 2:\n%s",
			len(orderingFindings), renderVerifyReport(report))
	}
}

// The captured RED from REQ-281, the REQ-233 shape observed live in this repo: a
// 10-minute span logged as 70. Before this probe the fixture exited 0 — nothing in
// the suite read calibration-log.tsv except the estimator at recalibration time,
// which re-fits the scoring table from the rows without ever checking them.
// The second row pins the tolerance: it agrees within a minute and must stay silent.
func TestVerifyFlagsCalibrationRowDisagreeingWithFrontmatter(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-233-logged-wrong.md",
			"---\nid: REQ-233\ntitle: fixture\nstatus: completed\n" +
				"claimed_at: 2026-08-18T11:00:00Z\ncompleted_at: 2026-08-18T11:10:30Z\n---\n"},
		{"do-work/archive/REQ-234-logged-right.md",
			"---\nid: REQ-234\ntitle: fixture\nstatus: completed\n" +
				"claimed_at: 2026-08-18T11:00:00Z\ncompleted_at: 2026-08-18T11:30:40Z\n---\n"},
		{"do-work/calibration-log.tsv",
			"req_id\troute\testimated_p50_minutes\twall_minutes\tcompleted_at\n" +
				"REQ-233\tB\t25\t70\t2026-08-18T11:10:30Z\n" +
				"REQ-234\tB\t25\t30\t2026-08-18T11:30:40Z\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	mismatches := findingsMentioning(report, verifyCategoryCalibrationLogMismatch)
	if len(mismatches) != 1 {
		t.Fatalf("got %d calibration mismatches, want 1 (the agreeing row must stay silent):\n%s",
			len(mismatches), renderVerifyReport(report))
	}
	if mismatches[0].Subject != "REQ-233" {
		t.Errorf("calibration mismatch subject = %q, want the REQ whose row disagrees", mismatches[0].Subject)
	}
	for _, required := range []string{"70", "10"} {
		if !strings.Contains(mismatches[0].Detail, required) {
			t.Errorf("calibration mismatch detail %q omits %q", mismatches[0].Detail, required)
		}
	}
	// It must not pick a winner: the frontmatter can legitimately have been rewritten.
	if !strings.Contains(mismatches[0].Remedy, "either record may be the correct one") {
		t.Errorf("calibration remedy %q does not say either record may be correct", mismatches[0].Remedy)
	}
	if mismatches[0].Fixable {
		t.Error("calibration mismatch is marked Fixable, but no cleanup pass resolves it")
	}
	if report.ExitCode() != 1 {
		t.Errorf("calibration mismatch exit code = %d, want 1", report.ExitCode())
	}
}

// A row naming a REQ that exists nowhere, and a row whose REQ cannot yield a span,
// are their own findings — never disagreements. Reporting them as a mismatch would
// print a number next to a value that was never computed.
func TestVerifyReportsUnreconcilableCalibrationRowsSeparately(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-236-no-stamps.md",
			"---\nid: REQ-236\ntitle: fixture\nstatus: completed\n---\n"},
		{"do-work/calibration-log.tsv",
			"req_id\troute\testimated_p50_minutes\twall_minutes\tcompleted_at\n" +
				"REQ-235\tB\t25\t30\t2026-08-18T11:30:00Z\n" + // names no REQ in the tree
				"REQ-236\tB\t25\t30\t2026-08-18T11:30:00Z\n" + // present, but no parseable stamps
				"REQ-237\tB\t25\tnot-a-number\t2026-08-18T11:30:00Z\n" + // malformed wall_minutes
				"REQ-238\tB\n"}, // too few columns
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if unreconcilable := findingsMentioning(report, verifyCategoryCalibrationRowUnreconcilable); len(unreconcilable) != 4 {
		t.Fatalf("got %d unreconcilable-row findings, want 4:\n%s",
			len(unreconcilable), renderVerifyReport(report))
	}
	if mismatches := findingsMentioning(report, verifyCategoryCalibrationLogMismatch); len(mismatches) != 0 {
		t.Errorf("got %d mismatches, want 0 — an unreconcilable row is never a disagreement:\n%s",
			len(mismatches), renderVerifyReport(report))
	}
}

// No log is normal in a repo that has archived nothing yet. It is not a finding —
// but it is also not a verified invariant, so it must be reported as a skipped probe
// rather than passing silently.
func TestVerifySkipsCalibrationProbeWhenTheLogIsAbsent(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if findings := findingsMentioning(report, verifyCategoryCalibrationLogMismatch); len(findings) != 0 {
		t.Errorf("absent log produced %d mismatches, want 0", len(findings))
	}
	skippedMentionsCalibration := false
	for _, skipped := range report.SkippedProbes {
		if strings.Contains(skipped, "calibration-log probe") {
			skippedMentionsCalibration = true
		}
	}
	if !skippedMentionsCalibration {
		t.Errorf("absent log was not reported as a skipped probe:\n%s", renderVerifyReport(report))
	}
}

// The captured RED from REQ-284's first half. collectVerifyFindings takes a board
// the caller already built, and `now` stays a parameter — so the SAME board, with no
// file mtime changing between calls, must start reporting a stale claim once enough
// wall-clock time has passed. That is precisely the case an mtime-keyed cache cannot
// see, and the reason serve calls this outside its cache.
func TestCollectVerifyFindingsSeesAClaimGoStaleWithoutAnyFileChanging(t *testing.T) {
	claimedAt := time.Date(2026, 8, 19, 9, 0, 0, 0, time.UTC)
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/working/REQ-810-in-flight.md",
			"---\nid: REQ-810\ntitle: fixture\nstatus: claimed\n" +
				"claimed_at: 2026-08-19T09:00:00Z\n---\n"},
	})

	// One board, built once, reused for both calls — no re-parse, no mtime change.
	freshMoment := claimedAt.Add(1 * time.Minute)
	board, buildError := buildBoard(repoRoot, freshMoment, defaultRecentWindow, lookupGitCommitDate)
	if buildError != nil {
		t.Fatalf("buildBoard: %v", buildError)
	}

	fresh := collectVerifyFindings(repoRoot, board, freshMoment)
	if claimFindings := findingsMentioning(fresh, verifyCategoryClaimNeedsAttention); len(claimFindings) != 0 {
		t.Fatalf("a one-minute-old claim already needs attention: %s", renderVerifyReport(fresh))
	}

	stale := collectVerifyFindings(repoRoot, board, claimedAt.Add(staleClaimThreshold+time.Hour))
	if claimFindings := findingsMentioning(stale, verifyCategoryClaimNeedsAttention); len(claimFindings) != 1 {
		t.Fatalf("got %d claim findings after advancing now past the threshold, want 1 — the same board must age:\n%s",
			len(claimFindings), renderVerifyReport(stale))
	}
}

// runVerifyProbes keeps its signature and its behavior: it is now the wrapper that
// builds the board and delegates. The CLI contract (non-zero exit, same report)
// depends on this staying true.
func TestRunVerifyProbesStillReportsWhatCollectDoes(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/REQ-811-reversed.md",
			"---\nid: REQ-811\ntitle: fixture\nstatus: completed\n" +
				"created_at: 2026-08-19T12:00:00Z\nclaimed_at: 2026-08-18T09:00:00Z\n" +
				"completed_at: 2026-08-19T14:00:00Z\n---\n"},
	})
	moment := time.Date(2026, 8, 19, 15, 0, 0, 0, time.UTC)

	wrapped, verifyError := runVerifyProbes(repoRoot, moment)
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	board, buildError := buildBoard(repoRoot, moment, defaultRecentWindow, lookupGitCommitDate)
	if buildError != nil {
		t.Fatalf("buildBoard: %v", buildError)
	}
	direct := collectVerifyFindings(repoRoot, board, moment)

	if len(wrapped.Findings) != len(direct.Findings) {
		t.Fatalf("wrapper reported %d findings, direct call %d — they must not diverge",
			len(wrapped.Findings), len(direct.Findings))
	}
	if wrapped.ExitCode() != 1 {
		t.Errorf("runVerifyProbes exit code = %d, want 1 — the CLI contract", wrapped.ExitCode())
	}
	if wrapped.RepoRoot != repoRoot {
		t.Errorf("wrapper RepoRoot = %q, want %q", wrapped.RepoRoot, repoRoot)
	}
}

// structuralDamageFixture is the user's reported shape, verbatim in structure:
// several REQ files in one queue carrying delimiter/field damage — including one
// whose opening frontmatter fence is broken so its status, title and user_request
// all parse empty — plus the three files that must stay silent (a healthy REQ, a
// stakeholder REQ that omits user_request by design, and a legacy archived REQ
// that predates the field).
//
// Before the structural probes, this exact tree printed `OK: no findings` and
// exited 0.
func structuralDamageFixture(t *testing.T) string {
	t.Helper()
	return writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		// Opening fence broken: `--` instead of `---`, so nothing below it is read.
		{"do-work/queue/REQ-901-broken-opening-fence.md",
			"--\nid: REQ-901\ntitle: \"Broken opening fence\"\nstatus: pending\nuser_request: UR-900\n---\n\n# Broken\n"},
		{"do-work/queue/REQ-902-empty-status.md",
			"---\nid: REQ-902\ntitle: \"Empty status\"\nstatus:\nuser_request: UR-900\n---\n\n# Empty status\n"},
		{"do-work/queue/REQ-903-unrecognized-status.md",
			"---\nid: REQ-903\ntitle: \"Typo status\"\nstatus: pnding\nuser_request: UR-900\n---\n\n# Typo\n"},
		{"do-work/queue/REQ-904-empty-id.md",
			"---\nid:\ntitle: \"Empty id\"\nstatus: pending\nuser_request: UR-900\n---\n\n# Empty id\n"},
		{"do-work/queue/REQ-905-missing-user-request.md",
			"---\nid: REQ-905\ntitle: \"No upward pointer\"\nstatus: pending\n---\n\n# No pointer\n"},
		{"do-work/queue/REQ-906-healthy.md",
			"---\nid: REQ-906\ntitle: \"Healthy\"\nstatus: pending\nuser_request: UR-900\n---\n\n# Healthy\n"},
		// Legitimate absence 1 — actions/work-reference.md → Stakeholder REQ Template
		// omits user_request deliberately, so UR membership cannot hold the source UR open.
		{"do-work/queue/REQ-907-stakeholder-questions-priya.md",
			"---\nid: REQ-907\ntitle: \"Stakeholder questions: Priya (design)\"\nstatus: blocked\n" +
				"stakeholder: \"Priya (design)\"\nblocked_by: \"answers from Priya (design)\"\n---\n\n# Stakeholder Questions\n"},
		// Legitimate absence 2 — source: code-review is a documented UR-less shape.
		{"do-work/archive/legacy/REQ-001-legacy.md",
			"---\nid: REQ-001\ntitle: \"Legacy archived work\"\nstatus: completed\nsource: code-review\ncompleted_at: 2026-05-01T10:00:00Z\n---\n\n# Legacy\n"},
		{"do-work/user-requests/UR-900/input.md", "---\nid: UR-900\ntitle: \"Fixture UR\"\n---\n\n# Fixture UR\n"},
	})
}

// findingsNaming returns every finding about one REQ id, across all categories —
// the question a carve-out assertion actually asks ("did anything at all fire on
// this file?"), which a per-category filter cannot answer.
//
// A subject-bearing finding names the id in Subject and no longer repeats it in
// the detail (REQ-588); the detail is still searched for the probes that set no
// subject, such as the duplicate-id warning forwarded from the parser.
func findingsNaming(report VerifyReport, requestId string) []VerifyFinding {
	var matched []VerifyFinding
	for _, finding := range report.Findings {
		if finding.Subject == requestId || strings.Contains(finding.Detail, requestId) {
			matched = append(matched, finding)
		}
	}
	return matched
}

// The captured RED: verify exited 0 on a queue where structural damage had eaten
// the fields the pipeline routes on. Each damage shape must now produce a finding
// that names the broken field and carries a remedy, so the operator can act
// without opening this file.
func TestVerifyFlagsEachStructuralDamageShape(t *testing.T) {
	report, verifyError := runVerifyProbes(structuralDamageFixture(t), time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	if report.ExitCode() == 0 {
		t.Fatalf("structurally damaged queue still exits 0:\n%s", renderVerifyReport(report))
	}

	for _, damageCase := range []struct {
		requestId      string
		category       string
		detailFragment string
		remedyFragment string
	}{
		{"REQ-901", verifyCategoryStructurallyDamagedRequest, "no leading frontmatter fence", "opening `---`"},
		{"REQ-902", verifyCategoryUnrecognizedRequestStatus, "empty or absent status:", "Schema Read Contract"},
		{"REQ-903", verifyCategoryUnrecognizedRequestStatus, `unrecognized status: value "pnding"`, "Schema Read Contract"},
		{"REQ-904", verifyCategoryStructurallyDamagedRequest, "caution: its id was recovered from the filename", "id: REQ-904"},
		{"REQ-905", verifyCategoryStructurallyDamagedRequest, "carries no user_request:", "user_request: UR-NNN"},
	} {
		matched := findingsNaming(report, damageCase.requestId)
		if len(matched) != 1 {
			t.Errorf("%s produced %d findings, want exactly 1:\n%s",
				damageCase.requestId, len(matched), renderVerifyReport(report))
			continue
		}
		finding := matched[0]
		if finding.Category != damageCase.category {
			t.Errorf("%s category = %q, want %q", damageCase.requestId, finding.Category, damageCase.category)
		}
		if !strings.Contains(finding.Detail, damageCase.detailFragment) {
			t.Errorf("%s detail must name the broken field (%q), got: %s",
				damageCase.requestId, damageCase.detailFragment, finding.Detail)
		}
		if !strings.Contains(finding.Remedy, damageCase.remedyFragment) {
			t.Errorf("%s remedy must tell the operator what to write (%q), got: %s",
				damageCase.requestId, damageCase.remedyFragment, finding.Remedy)
		}
		if finding.Fixable {
			t.Errorf("%s must not advertise `do-work cleanup` as a mechanical fix: %+v",
				damageCase.requestId, finding)
		}
	}
}

// The broken-fence file's id, status and user_request are all empty BECAUSE the
// fence is gone, and the fence remedy repairs all three. Reporting each field
// separately would be four findings for one defect — the double-report the
// timestamp probe's outer-pair carve-out avoids. Pinned separately from the shape
// table above because "exactly one finding" is the property, not an incidental count.
func TestVerifyReportsABrokenFenceOnceNotOncePerEmptiedField(t *testing.T) {
	report, verifyError := runVerifyProbes(structuralDamageFixture(t), time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	fenceFindings := findingsNaming(report, "REQ-901")
	if len(fenceFindings) != 1 {
		t.Fatalf("broken fence produced %d findings, want 1 — its emptied fields must not each report:\n%s",
			len(fenceFindings), renderVerifyReport(report))
	}
	for _, unwantedFragment := range []string{"empty or absent id", "carries no user_request", "unrecognized status"} {
		if strings.Contains(fenceFindings[0].Detail, unwantedFragment) {
			t.Errorf("the fence finding restates a consequence (%q) instead of the cause: %s",
				unwantedFragment, fenceFindings[0].Detail)
		}
	}
}

// The exemptions keep the probe trustworthy. Each is an affirmative documented
// schema shape, rather than an archive location, so an ordinary missing field
// stays visible regardless of where its file lives.
func TestVerifyStaysSilentOnLegitimateAbsenceOfUserRequest(t *testing.T) {
	report, verifyError := runVerifyProbes(structuralDamageFixture(t), time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	for _, mustStaySilent := range []struct {
		requestId string
		why       string
	}{
		{"REQ-906", "a healthy REQ carries every field"},
		{"REQ-907", "a stakeholder REQ omits user_request by design (Stakeholder REQ Template)"},
		{"REQ-001", "source: code-review is a documented UR-less shape"},
	} {
		if matched := findingsNaming(report, mustStaySilent.requestId); len(matched) != 0 {
			t.Errorf("%s was flagged but must not be — %s; got: %+v",
				mustStaySilent.requestId, mustStaySilent.why, matched)
		}
	}
}

func TestVerifyStaysSilentOnEveryDocumentedUserRequestlessSchema(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-908-source-code-review.md",
			"---\nid: REQ-908\ntitle: \"Code review\"\nstatus: pending\nsource: code-review\n---\n"},
		{"do-work/queue/REQ-909-scoped-generated-review.md",
			"---\nid: REQ-909\ntitle: \"Generated review\"\nstatus: pending\nreview_generated: true\nscope: queue-kanban\n---\n"},
		{"do-work/archive/REQ-910-context-reference.md",
			"---\nid: REQ-910\ntitle: \"Context reference\"\nstatus: completed\ncontext_ref: do-work/runs/review.md\ncompleted_at: 2026-05-01T10:00:00Z\n---\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	for _, requestId := range []string{"REQ-908", "REQ-909", "REQ-910"} {
		if matched := findingsNaming(report, requestId); len(matched) != 0 {
			t.Errorf("%s was flagged despite its documented UR-less schema: %+v", requestId, matched)
		}
	}
}

// The exemptions must key on their declared schema discriminators, not merely
// happen to pass because of status or location. Removing each discriminator must
// restore the user_request finding; an ordinary legacy-path file has no exemption.
func TestVerifyUserRequestExemptionsRequireTheirSchemaDiscriminator(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		// Same file as the exempt stakeholder REQ, minus the stakeholder: marker.
		{"do-work/queue/REQ-907-stakeholder-questions-priya.md",
			"---\nid: REQ-907\ntitle: \"Stakeholder questions: Priya (design)\"\nstatus: blocked\n" +
				"blocked_by: \"answers from Priya (design)\"\n---\n\n# Stakeholder Questions\n"},
		// Source discriminator removed.
		{"do-work/archive/REQ-001-code-review.md",
			"---\nid: REQ-001\ntitle: \"Code review\"\nstatus: completed\ncompleted_at: 2026-05-01T10:00:00Z\n---\n\n# Review\n"},
		// review_generated needs its paired nonempty scope discriminator.
		{"do-work/archive/REQ-002-generated-review.md",
			"---\nid: REQ-002\ntitle: \"Generated review\"\nstatus: completed\nreview_generated: true\ncompleted_at: 2026-05-01T10:00:00Z\n---\n\n# Review\n"},
		// context_ref is an affirmative legacy shape even at archive root; this
		// mutation removes it.
		{"do-work/archive/REQ-003-context-reference.md",
			"---\nid: REQ-003\ntitle: \"Context reference\"\nstatus: completed\ncompleted_at: 2026-05-01T10:00:00Z\n---\n\n# Context\n"},
		// Location alone must never exempt a missing pointer.
		{"do-work/archive/legacy/REQ-004-path-only.md",
			"---\nid: REQ-004\ntitle: \"Path-only legacy\"\nstatus: completed\ncompleted_at: 2026-05-01T10:00:00Z\n---\n\n# Legacy\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	for _, mustBeFlagged := range []string{"REQ-907", "REQ-001", "REQ-002", "REQ-003", "REQ-004"} {
		matched := findingsMentioning(report, verifyCategoryStructurallyDamagedRequest)
		found := false
		for _, finding := range matched {
			if finding.Subject == mustBeFlagged && strings.Contains(finding.Detail, "user_request") {
				found = true
			}
		}
		if !found {
			t.Errorf("%s lost its exemption's discriminator and was still not flagged — the carve-out is not keyed on it:\n%s",
				mustBeFlagged, renderVerifyReport(report))
		}
	}
}

// An intact opening fence with no closing fence reaches the parser as raw body
// text. Verify must retain that leniency, inspect only those retained bytes, and
// tell the operator which delimiter is actually missing.
func TestVerifyDistinguishesMissingClosingFrontmatterFence(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-908-missing-closing-fence.md",
			"\ufeff---\r\nid: REQ-908\r\nstatus: pending\r\nuser_request: UR-900\r\n# still parsed as body\r\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	matched := findingsNaming(report, "REQ-908")
	if len(matched) != 1 {
		t.Fatalf("missing closing fence produced %d findings, want 1:\n%s", len(matched), renderVerifyReport(report))
	}
	if !strings.Contains(matched[0].Detail, "opening frontmatter fence but no closing fence") {
		t.Errorf("missing-closing detail = %q, want the missing closing fence named", matched[0].Detail)
	}
	if strings.Contains(matched[0].Detail, "no leading frontmatter fence") {
		t.Errorf("missing-closing detail describes the wrong delimiter: %q", matched[0].Detail)
	}
}

// A bare EOF delimiter is not an opening frontmatter fence under
// splitFrontmatter's contract: an opening fence must be its own newline-terminated
// first line. Keep verifier wording aligned with that parser boundary.
func TestVerifyDoesNotTreatABareEOFDelimiterAsAnOpeningFence(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/queue/REQ-909-bare-delimiter.md", "---"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	matched := findingsNaming(report, "REQ-909")
	if len(matched) != 1 {
		t.Fatalf("bare delimiter produced %d findings, want 1:\n%s", len(matched), renderVerifyReport(report))
	}
	if !strings.Contains(matched[0].Detail, "no leading frontmatter fence") {
		t.Errorf("bare delimiter detail = %q, want no-leading-fence classification", matched[0].Detail)
	}
}

// Detection must not cost the parser its leniency: the point is to REPORT the
// damage, not to start rejecting files. Every one of the eight fixture REQs — the
// broken-fence file included — must still parse and still reach the board.
func TestStructuralDamageStillParsesAndStillReachesTheBoard(t *testing.T) {
	repoRoot := structuralDamageFixture(t)
	board, buildError := buildBoard(repoRoot, time.Now(), defaultRecentWindow, lookupGitCommitDate)
	if buildError != nil {
		t.Fatalf("buildBoard on a damaged tree must not error: %v", buildError)
	}
	if len(board.AllRequests) != 8 {
		t.Fatalf("damaged tree yielded %d tickets, want all 8 — a REQ with one bad line must still appear on the board", len(board.AllRequests))
	}
	for _, requiredId := range []string{"REQ-901", "REQ-902", "REQ-903", "REQ-904", "REQ-905", "REQ-906", "REQ-907", "REQ-001"} {
		if _, present := board.RequestsById[requiredId]; !present {
			t.Errorf("%s did not reach the board — the parser stopped being lenient", requiredId)
		}
	}
}

// Both probes must forward the board's structured evidence rather than re-walking
// the tree or matching warning prose — the rule appendCompletionAnomalyFindings
// states for itself, pinned the way the stray-file probe pins it: an in-memory
// board whose repo root does not exist on disk, so a filesystem re-walk would have
// nothing to find, and an empty Warnings slice, so prose matching would have
// nothing to match.
func TestStructuralProbesUseStructuredEvidenceNotWarningProse(t *testing.T) {
	absentRepoRoot := filepath.Join(t.TempDir(), "missing-repo")
	if _, statError := os.Stat(absentRepoRoot); !os.IsNotExist(statError) {
		t.Fatalf("fixture repo root must remain absent so a re-walk has no evidence; stat error = %v", statError)
	}
	fencelessTicket := &RequestTicket{
		RequestId:           "REQ-911",
		FrontmatterMarkdown: "",
		FilePath:            filepath.Join(absentRepoRoot, "do-work", "queue", "REQ-911-fenceless.md"),
		TreeSection:         "queue",
	}
	typoStatusTicket := &RequestTicket{
		RequestId:           "REQ-912",
		FrontmatterMarkdown: "---\nid: REQ-912\nstatus: pnding\nuser_request: UR-900\n---\n",
		OriginalStatus:      "pnding",
		Status:              "pnding",
		StatusUnrecognized:  true,
		UserRequestId:       "UR-900",
		FilePath:            filepath.Join(absentRepoRoot, "do-work", "queue", "REQ-912-typo.md"),
		TreeSection:         "queue",
	}
	board := &Board{
		RepoRoot:    absentRepoRoot,
		AllRequests: []*RequestTicket{fencelessTicket, typoStatusTicket},
		Warnings:    nil,
	}

	var report VerifyReport
	appendStructuralDamageFindings(&report, board)
	appendUnrecognizedStatusFindings(&report, board)

	if len(findingsNaming(report, "REQ-911")) != 1 {
		t.Errorf("the fenceless ticket produced %d findings from structured evidence alone, want 1: %+v",
			len(findingsNaming(report, "REQ-911")), report.Findings)
	}
	statusFindings := findingsNaming(report, "REQ-912")
	if len(statusFindings) != 1 {
		t.Fatalf("the unrecognized-status ticket produced %d findings from structured evidence alone, want 1: %+v",
			len(statusFindings), report.Findings)
	}
	if statusFindings[0].Category != verifyCategoryUnrecognizedRequestStatus {
		t.Errorf("category = %q, want %q", statusFindings[0].Category, verifyCategoryUnrecognizedRequestStatus)
	}
}

// REQ-579: the board groups finding rows by the thing the finding is about, and
// that grouping key comes from the producer — never from parsing the detail
// sentence, which is prose and changes freely. Two probes are pinned here
// because they are the two the strip's grouping is worth anything for: several
// worktree findings can name one builder worktree, and several release findings
// can name one CHANGELOG.md. The payload leg is asserted through the real JSON
// encoder, because a missing struct tag is invisible to a Go-side field read.
func TestVerifyNamesTheSubjectEachFindingIsAbout(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	const leftoverName = "worktree-agent-REQ-506-focused-evidence"
	leftoverWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, leftoverName)
	commitFixtureWork(t, leftoverWorktree, "builder-output.txt")
	// A second finding about the SAME worktree, so the grouping key is proved to
	// be shared rather than merely present once.
	writeFixtureFile(t, leftoverWorktree, "do-work/queue/REQ-506-builder-wrote-this.md",
		"---\nid: REQ-506\nstatus: pending\n---\n")

	moment := time.Now()
	report, verifyError := runVerifyProbes(repoRoot, moment)
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}

	subjectsByCategory := map[string]string{}
	for _, finding := range report.Findings {
		subjectsByCategory[finding.Category] = finding.Subject
	}
	for _, worktreeCategory := range []string{
		verifyCategoryUnmergedWorktreeLeftover,
		verifyCategoryWorktreeWroteQueueState,
	} {
		subject, found := subjectsByCategory[worktreeCategory]
		if !found {
			t.Fatalf("no %s finding to read a subject off:\n%s", worktreeCategory, renderVerifyReport(report))
		}
		if subject != leftoverName {
			t.Errorf("%s subject = %q, want the worktree name %q", worktreeCategory, subject, leftoverName)
		}
	}

	board, buildError := buildBoard(repoRoot, moment, defaultRecentWindow, lookupGitCommitDate)
	if buildError != nil {
		t.Fatalf("buildBoard: %v", buildError)
	}
	boardData, projectError := buildGeneratedBoardData(board)
	if projectError != nil {
		t.Fatalf("buildGeneratedBoardData: %v", projectError)
	}
	attachVerifyReport(&boardData, board, collectVerifyFindings(board.RepoRoot, board, moment))

	payloadBytes, marshalError := json.Marshal(boardData.VerifyFindings)
	if marshalError != nil {
		t.Fatalf("marshal verifyFindings: %v", marshalError)
	}
	wantSubjectField := `"subject":"` + leftoverName + `"`
	if !strings.Contains(string(payloadBytes), wantSubjectField) {
		t.Errorf("the board payload carries no %s — the page cannot group rows it never received:\n%s",
			wantSubjectField, payloadBytes)
	}
}

// The release probes all describe one file, so they share one subject and the
// strip prints that heading once instead of three times.
func TestVerifyNamesTheChangelogAsTheReleaseFindingSubject(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", "# Version Action\n\n**Current version**: 0.163.9\n"},
		{"CHANGELOG.md", cleanChangelog},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	mismatchFindings := findingsMentioning(report, verifyCategoryVersionChangelogMismatch)
	if len(mismatchFindings) != 1 {
		t.Fatalf("got %d version-vs-changelog findings, want 1:\n%s", len(mismatchFindings), renderVerifyReport(report))
	}
	if mismatchFindings[0].Subject != "CHANGELOG.md" {
		t.Errorf("release finding subject = %q, want %q", mismatchFindings[0].Subject, "CHANGELOG.md")
	}
}

// REQ-588: the board prints the subject as a heading above the rows that share
// it, so a detail that opens with the same name reads as "REQ-581 REQ-581 has
// terminal status …". The producer stops repeating it, and the terminal report
// prints the subject itself so no reader loses the name the detail gave up.
//
// One fixture drives every subject-bearing probe that fires without git, and the
// category coverage is asserted first: a fixture that quietly stopped producing
// findings would satisfy the prefix rule by having nothing to check.
func TestVerifyFindingDetailsDoNotRepeatTheirSubject(t *testing.T) {
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		// Release probes: version ahead of the newest changelog entry.
		{"actions/version.md", "# Version Action\n\n**Current version**: 0.163.9\n"},
		{"CHANGELOG.md", cleanChangelog},
		// A REQ file outside queue/, working/ and archive/.
		{"do-work/REQ-910-stray.md", "---\nid: REQ-910\ntitle: Stray\nstatus: pending\nuser_request: UR-900\n---\n"},
		// Structural damage: no id, and no user_request pointer.
		{"do-work/queue/REQ-911-no-id.md", "---\ntitle: No id\nstatus: pending\nuser_request: UR-900\n---\n"},
		{"do-work/queue/REQ-912-no-user-request.md", "---\nid: REQ-912\ntitle: Unlinked\nstatus: pending\n---\n"},
		// An unrecognized status value.
		{"do-work/queue/REQ-913-bad-status.md", "---\nid: REQ-913\ntitle: Bad status\nstatus: pendng\nuser_request: UR-900\n---\n"},
		// Terminal status still sitting in working/.
		{"do-work/working/REQ-914-stranded.md", "---\nid: REQ-914\ntitle: Stranded\nstatus: completed\nuser_request: UR-900\n---\n"},
		// Claimed here while another checkout's marker still stands.
		{"do-work/working/REQ-915-assigned.md", "---\nid: REQ-915\ntitle: Assigned\nstatus: claimed\nassigned_to: cloud-alpha\nclaimed_at: 2026-09-05T10:00:00Z\nuser_request: UR-900\n---\n"},
		// A claim with no claimed_at at all.
		{"do-work/working/REQ-916-unclaimed-stamp.md", "---\nid: REQ-916\ntitle: No stamp\nstatus: claimed\nuser_request: UR-900\n---\n"},
		// Timestamps out of order.
		{"do-work/archive/REQ-917-out-of-order.md", "---\nid: REQ-917\ntitle: Out of order\nstatus: completed\ncreated_at: 2026-09-05T12:00:00Z\nclaimed_at: 2026-09-05T10:00:00Z\ncompleted_at: 2026-09-05T13:00:00Z\nuser_request: UR-900\n---\n"},
		// An archived UR whose member is still live.
		{"do-work/archive/UR-900/input.md", "---\nid: UR-900\ntitle: Closed early\nrequests: [REQ-913]\n---\n"},
		// A checkpoint naming a REQ that exists nowhere.
		{"do-work/CHECKPOINT.md", "REQ-999 was mid-flight.\n"},
		// A calibration row disagreeing with the frontmatter it was derived from.
		{"do-work/archive/REQ-918-logged-wrong.md", "---\nid: REQ-918\ntitle: Logged wrong\nstatus: completed\nclaimed_at: 2026-08-18T11:00:00Z\ncompleted_at: 2026-08-18T11:10:30Z\nuser_request: UR-900\n---\n"},
		{"do-work/calibration-log.tsv", "req_id\troute\testimated_p50_minutes\twall_minutes\tcompleted_at\nREQ-918\tB\t25\t70\t2026-08-18T11:10:30Z\n"},
	})

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}

	seenCategories := map[string]bool{}
	for _, finding := range report.Findings {
		seenCategories[finding.Category] = true
	}
	for _, wantCategory := range []string{
		verifyCategoryVersionChangelogMismatch,
		verifyCategoryStrayRequestFile,
		verifyCategoryStructurallyDamagedRequest,
		verifyCategoryUnrecognizedRequestStatus,
		verifyCategoryStrandedFinishedRequest,
		verifyCategoryAssignedElsewhereClaimedHere,
		verifyCategoryClaimNeedsAttention,
		verifyCategoryTimestampOrdering,
		verifyCategoryArchivedUserRequestLiveMember,
		verifyCategoryCheckpointGhostRequest,
		verifyCategoryCalibrationLogMismatch,
	} {
		if !seenCategories[wantCategory] {
			t.Fatalf("the fixture no longer produces a %s finding, so this test proves nothing about it:\n%s",
				wantCategory, renderVerifyReport(report))
		}
	}

	subjectBearingFindings := 0
	for _, finding := range report.Findings {
		if finding.Subject == "" {
			continue
		}
		subjectBearingFindings++
		if strings.HasPrefix(finding.Detail, finding.Subject) {
			t.Errorf("%s detail repeats the subject the board already printed as its heading: subject %q, detail %q",
				finding.Category, finding.Subject, finding.Detail)
		}
	}
	if subjectBearingFindings == 0 {
		t.Fatalf("no finding carried a subject, so the rule went unchecked:\n%s", renderVerifyReport(report))
	}

	// The terminal report has no heading above the line, so it prints the subject
	// itself. Without this the ids the details gave up would be lost there.
	renderedReport := renderVerifyReport(report)
	for _, subjectTheReportMustName := range []string{"REQ-914", "REQ-915", "CHANGELOG.md"} {
		if !strings.Contains(renderedReport, subjectTheReportMustName) {
			t.Errorf("the terminal report never names %s:\n%s", subjectTheReportMustName, renderedReport)
		}
	}
}

// REQ-590: a finding detail that spells out an unbounded list is unreadable on
// both surfaces that print it. Observed on 2026-09-05: a builder worktree whose
// do-work/ was untracked expanded to roughly 700 paths under
// `--untracked-files=all`, and the board's findings strip printed all of them,
// pushing every column off the screen. The three probes that join a list must
// name a few entries and then say how many were left unnamed.
//
// The list is located through the finding's Category, never by matching a
// substring of its prose (lessons-do-kanban.md, family
// subject-not-restated-in-detail).

// The number of entries a capped detail spells out. Written here as the test's
// own expectation rather than read from the producer, so a change to the
// production cap fails this lock-in instead of silently moving with it.
const cappedDetailNamedItems = 5

// countNamedListItems returns how many comma-separated entries a capped detail
// spelled out, by counting the marker each fixture entry carries. The overflow
// sentence is not an entry, so it is never counted.
func countNamedListItems(detail string, itemMarker string) int {
	return strings.Count(detail, itemMarker)
}

// The observed case, at the size it was observed: 200 uncommitted paths under
// do-work/ in one builder worktree.
func TestVerifyCapsThePathListForUncommittedQueueState(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-013-many-loose-edits")
	for pathIndex := 0; pathIndex < 200; pathIndex++ {
		writeFixtureFile(t, builderWorktree,
			fmt.Sprintf("do-work/queue/REQ-9%03d-forged-item.md", pathIndex), forgedQueueRequest)
	}

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	dirtyFindings := findingsMentioning(report, verifyCategoryWorktreeWroteQueueState)
	if len(dirtyFindings) != 1 {
		t.Fatalf("got %d uncommitted-queue-state findings, want 1:\n%s", len(dirtyFindings), renderVerifyReport(report))
	}
	detail := dirtyFindings[0].Detail
	if namedCount := countNamedListItems(detail, "-forged-item.md"); namedCount != cappedDetailNamedItems {
		t.Errorf("detail names %d of the 200 dirty paths, want %d:\n%s", namedCount, cappedDetailNamedItems, detail)
	}
	if !strings.Contains(detail, "and 195 more") {
		t.Errorf("detail must say how many paths it did not name, got:\n%s", detail)
	}
}

// The second site, at a size that proves the same cap for a fraction of the
// fixture cost: every path here is committed, so each one costs a git index
// write rather than a file write.
func TestVerifyCapsThePathListForCommittedQueueState(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-014-many-committed-edits")
	for pathIndex := 0; pathIndex < 8; pathIndex++ {
		writeFixtureFile(t, builderWorktree,
			fmt.Sprintf("do-work/queue/REQ-8%03d-forged-item.md", pathIndex), forgedQueueRequest)
	}
	runGitInFixture(t, builderWorktree, "add", "do-work/queue")
	runGitInFixture(t, builderWorktree, "commit", "--quiet", "-m", "builder wrote eight queue files")

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	committedFindings := findingsMentioning(report, verifyCategoryWorktreeCommittedQueueState)
	if len(committedFindings) != 1 {
		t.Fatalf("got %d committed-queue-state findings, want 1:\n%s", len(committedFindings), renderVerifyReport(report))
	}
	detail := committedFindings[0].Detail
	if namedCount := countNamedListItems(detail, "-forged-item.md"); namedCount != cappedDetailNamedItems {
		t.Errorf("detail names %d of the 8 committed paths, want %d:\n%s", namedCount, cappedDetailNamedItems, detail)
	}
	if !strings.Contains(detail, "and 3 more") {
		t.Errorf("detail must say how many paths it did not name, got:\n%s", detail)
	}
}

// The third site. Each member is a parsed REQ file, so eight members prove the
// same cap without building a two-hundred-file board.
func TestVerifyCapsTheMemberListForAnArchivedUserRequest(t *testing.T) {
	fixtureFiles := []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/UR-096/input.md",
			"---\nid: UR-096\ntitle: closed UR with many live members\nrequests: [REQ-201, REQ-202, REQ-203, REQ-204, REQ-205, REQ-206, REQ-207, REQ-208]\n---\n"},
	}
	for memberIndex := 1; memberIndex <= 8; memberIndex++ {
		memberRequestId := fmt.Sprintf("REQ-2%02d", memberIndex)
		fixtureFiles = append(fixtureFiles, verifyFixtureFile{
			fmt.Sprintf("do-work/queue/%s-ordinary-member.md", memberRequestId),
			fmt.Sprintf("---\nid: %s\nstatus: pending\ntitle: ordinary live member\nuser_request: UR-096\n---\n", memberRequestId),
		})
	}
	repoRoot := writeVerifyFixture(t, fixtureFiles)

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	liveMemberFindings := findingsMentioning(report, verifyCategoryArchivedUserRequestLiveMember)
	if len(liveMemberFindings) != 1 {
		t.Fatalf("got %d archived-UR-live-member findings, want 1:\n%s", len(liveMemberFindings), renderVerifyReport(report))
	}
	detail := liveMemberFindings[0].Detail
	if namedCount := countNamedListItems(detail, "REQ-2"); namedCount != cappedDetailNamedItems {
		t.Errorf("detail names %d of the 8 live members, want %d:\n%s", namedCount, cappedDetailNamedItems, detail)
	}
	if !strings.Contains(detail, "and 3 more") {
		t.Errorf("detail must say how many members it did not name, got:\n%s", detail)
	}
}

// A list at or under the cap keeps the text it has always had: no overflow
// sentence, nothing elided.
func TestVerifyLeavesAShortListUncapped(t *testing.T) {
	repoRoot := newWorktreeFixtureRepo(t)
	worktreeParent := t.TempDir()

	builderWorktree := addFixtureWorktree(t, repoRoot, worktreeParent, "worktree-agent-REQ-015-few-loose-edits")
	for pathIndex := 0; pathIndex < cappedDetailNamedItems; pathIndex++ {
		writeFixtureFile(t, builderWorktree,
			fmt.Sprintf("do-work/queue/REQ-7%03d-forged-item.md", pathIndex), forgedQueueRequest)
	}

	report, verifyError := runVerifyProbes(repoRoot, time.Now())
	if verifyError != nil {
		t.Fatalf("runVerifyProbes: %v", verifyError)
	}
	dirtyFindings := findingsMentioning(report, verifyCategoryWorktreeWroteQueueState)
	if len(dirtyFindings) != 1 {
		t.Fatalf("got %d uncommitted-queue-state findings, want 1:\n%s", len(dirtyFindings), renderVerifyReport(report))
	}
	detail := dirtyFindings[0].Detail
	if namedCount := countNamedListItems(detail, "-forged-item.md"); namedCount != cappedDetailNamedItems {
		t.Errorf("detail names %d of the %d dirty paths, want all of them:\n%s", namedCount, cappedDetailNamedItems, detail)
	}
	if strings.Contains(detail, " more") {
		t.Errorf("a list at the cap must carry no overflow sentence, got:\n%s", detail)
	}
}
