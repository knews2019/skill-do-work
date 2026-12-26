package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Verify probe categories. Each finding carries one so callers (and tests) can
// name a probe instead of matching report prose.
const (
	verifyCategoryStructurallyDamagedRequest   = "structurally-damaged-req"
	verifyCategoryMergedWorktreeLeftover       = "merged-worktree-leftover"
	verifyCategoryUnmergedWorktreeLeftover     = "unmerged-worktree-leftover"
	verifyCategoryUndeterminedWorktreeLeftover = "worktree-merge-state-undetermined"
	// The three states in which a worktree-agent-* worktree is PRESENT rather
	// than leftover: its branch is merged, but something the repository records
	// says the worktree itself is not disposable. None of them is fixable.
	verifyCategoryWorktreePresentUncommittedWork = "worktree-present-uncommitted-work"
	verifyCategoryWorktreePresentRunInFlight     = "worktree-present-run-in-flight"
	verifyCategoryWorktreePresentStateUnknown    = "worktree-present-state-unknown"
	verifyCategoryWorktreeWroteQueueState        = "worktree-wrote-queue-state"
	verifyCategoryWorktreeCommittedQueueState    = "worktree-committed-queue-state"
	verifyCategoryCheckpointGhostRequest         = "checkpoint-names-missing-req"
	verifyCategoryClaimNeedsAttention            = "claim-needs-attention"
	verifyCategoryClaimsWithoutRecentFinish      = "claims-without-recent-finish"
	verifyCategoryStrandedFinishedRequest        = "stranded-finished-req"
	verifyCategoryAssignedElsewhereClaimedHere   = "assigned-elsewhere-claimed-here"
	verifyCategoryArchivedUserRequestLiveMember  = "ur-archived-with-live-member"
	verifyCategoryCompletionAnomaly              = "completion-anomaly"
	verifyCategoryTimestampOrdering              = "timestamp-ordering"
	verifyCategoryCalibrationLogMismatch         = "calibration-log-mismatch"
	verifyCategoryCalibrationRowUnreconcilable   = "calibration-row-unreconcilable"
	verifyCategoryLowDiskSpace                   = "low-disk-space"
)

// maxNamedItemsInFindingDetail caps unbounded lists in findings, which are
// printed in full on the board, terminal and static snapshot.
const maxNamedItemsInFindingDetail = 5

// joinCappedItemList renders a list for a finding detail: the first
// maxNamedItemsInFindingDetail entries, then the exact number it did not name.
// A list at or under the bound is joined unchanged, so a short detail reads
// exactly as it always has.
func joinCappedItemList(items []string) string {
	if len(items) <= maxNamedItemsInFindingDetail {
		return strings.Join(items, ", ")
	}
	return fmt.Sprintf("%s, and %d more",
		strings.Join(items[:maxNamedItemsInFindingDetail], ", "), len(items)-maxNamedItemsInFindingDetail)
}

// staleClaimThreshold is how long a `claimed` REQ may sit before verify reports
// it on its own line. It bounds how long a dead claim goes unnoticed while other
// REQs keep finishing; the finish-gap finding covers the case where nothing
// finishes. It is NOT a liveness test — a REQ with two reviews and a remediation
// loop can legitimately run for hours — so this probe reports and never
// authorizes anything.
const staleClaimThreshold = 8 * time.Hour

// finishGapThreshold is how long the queue may hold claims with no REQ completed
// before verify reports it once for the whole run. Like staleClaimThreshold it
// reports and never authorizes anything: nothing in recovery, cleanup or
// takeover may read it.
const finishGapThreshold = 2 * time.Hour

// worktreeAgentNamePrefix is the naming convention worktree dispatch mode uses
// for a builder's worktree directory and branch (both share the string). Only
// names carrying it are in scope; a developer's own worktrees are never touched
// or reported.
const worktreeAgentNamePrefix = "worktree-agent-"

// requestIdMentionPattern finds every REQ-NNN token in free text — used to read
// the ids a CHECKPOINT.md names.
var requestIdMentionPattern = regexp.MustCompile(`REQ-\d+`)

// VerifyFinding is one thing verify found wrong.
//
// Fixable means specifically: `do-work cleanup` can mechanically resolve it.
// Everything else is a human decision, and must not be advertised otherwise.
// Subject is the thing the finding is about (a worktree name, a REQ id, a file
// path), so the board can group findings about one thing. It stays empty when a
// probe has no natural subject. The board groups on an exact string match and
// never parses it out of Detail, which is prose and free to change.
type VerifyFinding struct {
	Category string
	Detail   string
	Subject  string
	Fixable  bool
	Remedy   string
}

// VerifyReport is the whole read-only result: what was wrong and which probes could not
// run. A skipped probe is reported, never silently dropped — silence would read as
// "checked and clean."
type VerifyReport struct {
	RepoRoot      string
	Findings      []VerifyFinding
	SkippedProbes []string
	// RepoRootDiskSpace is the disk-space probe's reading of the repo root,
	// kept healthy or not so the board can show free space before it becomes a
	// finding. Nil only when the probe never ran.
	RepoRootDiskSpace *diskSpaceReading
}

// FixableCount is how many findings `do-work cleanup` can resolve mechanically.
func (report VerifyReport) FixableCount() int {
	fixableCount := 0
	for _, finding := range report.Findings {
		if finding.Fixable {
			fixableCount++
		}
	}
	return fixableCount
}

// ExitCode is 1 when there are findings, 0 otherwise. Skipped probes do not fail the
// run — a missing git binary is not a repo defect.
func (report VerifyReport) ExitCode() int {
	if len(report.Findings) > 0 {
		return 1
	}
	return 0
}

// runVerifyProbes checks the queue invariants that are otherwise verified by hand, and reports. It is strictly READ-ONLY: it opens
// files and shells out to git for read commands, and writes nothing anywhere —
// repairs belong to actions/cleanup.md, which asks before it acts.
//
// `now` is injected so claim-age assertions are deterministic in tests.
func runVerifyProbes(repoRootOverride string, now time.Time) (VerifyReport, error) {
	repoRoot, resolveError := resolveRepoRootOrDefault(repoRootOverride)
	if resolveError != nil {
		return VerifyReport{}, resolveError
	}

	board, buildError := buildBoard(repoRoot, now, defaultRecentWindow, lookupGitCommitDate)
	if buildError != nil {
		return VerifyReport{}, buildError
	}

	return collectVerifyFindings(repoRoot, board, now), nil
}

// collectVerifyFindings reuses the board already built by the caller. The caller
// supplies now for deterministic tests and fresh claim-age findings, even when
// no file has changed and the server uses its mtime cache.
func collectVerifyFindings(repoRoot string, board *Board, now time.Time) VerifyReport {
	return collectVerifyFindingsFromGitState(repoRoot, board, now, readWorktreeAgentGitState(repoRoot, runGitCommand))
}

// collectVerifyFindingsFromGitState is collectVerifyFindings over a worktree and
// branch read the caller already made, so a served response that also collects
// request activity lists git once for both.
func collectVerifyFindingsFromGitState(repoRoot string, board *Board, now time.Time, gitState worktreeAgentGitState) VerifyReport {
	report := VerifyReport{RepoRoot: repoRoot}

	appendStructuralDamageFindings(&report, board)
	appendCompletionAnomalyFindings(&report, repoRoot, board)
	appendTimestampOrderingFindings(&report, board)
	appendCalibrationLogFindings(&report, repoRoot, board)
	appendCheckpointGhostFindings(&report, repoRoot, board)
	appendClaimFindings(&report, board, now)
	appendFinishGapFinding(&report, board, now)
	appendStrandedFinishedFindings(&report, board)
	appendAssignedElsewhereFindings(&report, board)
	appendArchivedUserRequestLiveMemberFindings(&report, board)
	appendWorktreeFindings(&report, repoRoot, board, gitState)

	appendDiskSpaceFindings(&report, repoRoot, diskSpaceMeasurer)

	return report
}

// Low-disk-space thresholds, in bytes of space this user can still write. Fixed
// sizes, not percentages: on a 20 GB disk a 10 % warning would sit below the
// critical line. "Below" is strict, so exactly 3 GiB free is a warning and
// exactly 10 GiB free is clean. Builders, gates and git fail in confusing ways
// at zero bytes free, which is what the critical line leaves room before.
const (
	lowDiskSpaceWarningBytes  uint64 = 10 << 30
	lowDiskSpaceCriticalBytes uint64 = 3 << 30
)

// diskSpaceMeasurement is one filesystem's free and total space. Each platform
// file fills it; every per-OS field conversion stays in that file.
type diskSpaceMeasurement struct {
	freeBytes  uint64
	totalBytes uint64
}

// diskSpaceReading is one directory's measurement as the board shows it: free
// and total bytes, or — when the directory could not be measured — why not.
type diskSpaceReading struct {
	directory  string
	freeBytes  uint64
	totalBytes uint64
	skipReason string
}

// errDiskSpaceUnsupported is what measureDiskSpace wraps on a platform without
// a free-space call; the probe reports it as skipped, never as clean.
var errDiskSpaceUnsupported = errors.New("disk-space measurement is unsupported on this platform")

// diskSpaceMeasurer is the measurement collectVerifyFindings uses. It is a
// variable only so tests can install fakes: real free space changes under them.
var diskSpaceMeasurer = measureDiskSpace

// appendDiskSpaceFindings reports the filesystem holding the repo root running
// out of space — a long run with browser QA can fill a disk in hours.
// It measures the repo root only: the incident that earned the probe was growth
// inside the repo. It measures and reports; it deletes nothing. The reading is
// kept healthy or not, so the board's readout costs no second measurement.
func appendDiskSpaceFindings(report *VerifyReport, repoRoot string, measure func(directory string) (diskSpaceMeasurement, error)) {
	measurement, measureError := measure(repoRoot)
	repoRootReading := diskSpaceReading{directory: repoRoot, freeBytes: measurement.freeBytes, totalBytes: measurement.totalBytes}
	switch {
	case errors.Is(measureError, errDiskSpaceUnsupported):
		report.RepoRootDiskSpace = &diskSpaceReading{directory: repoRoot, skipReason: "not measured on " + runtime.GOOS}
		report.SkippedProbes = append(report.SkippedProbes, "disk-space probe: unsupported on "+runtime.GOOS)
		return
	case measureError != nil:
		report.RepoRootDiskSpace = &diskSpaceReading{directory: repoRoot, skipReason: fmt.Sprintf("not measured: %v", measureError)}
		report.SkippedProbes = append(report.SkippedProbes,
			fmt.Sprintf("disk-space probe for %s: %v", repoRoot, measureError))
		return
	}
	report.RepoRootDiskSpace = &repoRootReading

	var thresholdBytes uint64
	thresholdName := diskSpaceLevelFor(measurement.freeBytes)
	switch thresholdName {
	case "critical":
		thresholdBytes = lowDiskSpaceCriticalBytes
	case "warning":
		thresholdBytes = lowDiskSpaceWarningBytes
	default:
		return
	}
	freePercent := 0.0
	if measurement.totalBytes > 0 {
		freePercent = float64(measurement.freeBytes) / float64(measurement.totalBytes) * 100
	}
	report.Findings = append(report.Findings, VerifyFinding{
		Category: verifyCategoryLowDiskSpace,
		Subject:  repoRoot,
		Detail: fmt.Sprintf("%s free of %s (%.1f%%) — below the %s threshold (%s)",
			formatGibibytes(measurement.freeBytes), formatGibibytes(measurement.totalBytes), freePercent,
			thresholdName, formatGibibytes(thresholdBytes)),
		Remedy: "free space: clear regenerable QA output, finished builder worktrees (do-work cleanup), browser caches; " +
			"`du -sh * | sort -h` at the repo root shows the largest directories",
	})
}

// diskSpaceLevelFor is the one place the thresholds become a level: the
// finding's threshold name and the Testing page's colour both read it.
func diskSpaceLevelFor(freeBytes uint64) string {
	switch {
	case freeBytes < lowDiskSpaceCriticalBytes:
		return "critical"
	case freeBytes < lowDiskSpaceWarningBytes:
		return "warning"
	default:
		return "neutral"
	}
}

// formatGibibytes renders a byte count the way a disk-space finding reads it.
func formatGibibytes(byteCount uint64) string {
	return fmt.Sprintf("%.1f GiB", float64(byteCount)/(1<<30))
}

// appendStructuralDamageFindings reports a REQ file whose frontmatter no longer
// holds the fields the whole pipeline reads off it. The parser recovers from
// every shape below, so the damage shows only as EMPTY FIELDS on a card that still
// renders. This probe changes nothing about that leniency.
//
// It forwards what buildBoard already produced: the ticket's parsed fields and
// its retained frontmatter bytes. No second walk of the tree.
//
// A file with no leading fence reports ONE finding and stops: its empty id,
// status and user_request are a CONSEQUENCE of the missing fence.
func appendStructuralDamageFindings(report *VerifyReport, board *Board) {
	for _, ticket := range board.AllRequests {
		if ticket.FrontmatterMarkdown == "" {
			missingFenceDetail := "has no leading frontmatter fence, so id, status, user_request and every other field parsed empty (the id named here was recovered from the filename)"
			missingFenceRemedy := "restore the opening `---` as the file's very first line and the closing `---` after the last field, then re-check the fields it was hiding"
			if bodyStartsWithOpeningFrontmatterFence(ticket.BodyMarkdown) {
				missingFenceDetail = "has an opening frontmatter fence but no closing fence, so id, status, user_request and every other field parsed empty (the id named here was recovered from the filename)"
				missingFenceRemedy = "restore the closing `---` after the last frontmatter field, then re-check the fields it was hiding"
			}
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryStructurallyDamagedRequest,
				Subject:  ticket.RequestId,
				Detail:   missingFenceDetail,
				Remedy:   missingFenceRemedy,
			})
			continue
		}

		frontmatterFields := requestFrontmatterFields(ticket)
		if coerceScalarToString(frontmatterFields["id"]) == "" {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryStructurallyDamagedRequest,
				Subject:  ticket.RequestId,
				Detail:   "has an empty or absent id: field — caution: its id was recovered from the filename, so renaming the file silently renumbers the REQ",
				Remedy:   fmt.Sprintf("write `id: %s` into the frontmatter", ticket.RequestId),
			})
		}

		if ticket.UserRequestId != "" {
			continue
		}
		if userRequestMayBeAbsent(frontmatterFields) {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryStructurallyDamagedRequest,
			Subject:  ticket.RequestId,
			Detail:   "carries no user_request: pointer, so it belongs to no UR — nothing links it to the input that asked for it, and UR closure cannot see it",
			Remedy:   "write `user_request: UR-NNN` naming the UR this REQ was captured under (do-work/user-requests/); documented stakeholder, code-review, scoped review-generated, and context_ref shapes are exempt",
		})
	}
}

// bodyStartsWithOpeningFrontmatterFence recognizes the exact first physical line
// that splitFrontmatter accepts as an opening fence, including BOM and CRLF forms.
// When no closing fence exists splitFrontmatter leaves the whole raw file in
// BodyMarkdown, so this can name the missing closing delimiter without a second
// filesystem walk. A hand-built ticket with an empty body remains a missing-opening
// case, preserving the structured-evidence test seam.
func bodyStartsWithOpeningFrontmatterFence(bodyMarkdown string) bool {
	if strings.HasPrefix(bodyMarkdown, "\ufeff") {
		bodyMarkdown = strings.TrimPrefix(bodyMarkdown, "\ufeff")
	}
	return strings.HasPrefix(bodyMarkdown, "---\n") || strings.HasPrefix(bodyMarkdown, "---\r\n")
}

// stakeholderMarkerFieldName is the frontmatter key that marks a stakeholder REQ —
// the fold discriminator in actions/work-reference.md → Stakeholder REQ Template,
// and the only positive evidence that a missing user_request is deliberate rather
// than damage.
const stakeholderMarkerFieldName = "stakeholder"

// userRequestMayBeAbsent identifies the documented REQ schemas that deliberately
// lack UR membership. Each exemption requires affirmative frontmatter evidence,
// never a directory name: a damaged ordinary REQ cannot cheaply look like one of
// these shapes by merely being archived.
func userRequestMayBeAbsent(frontmatterFields map[string]any) bool {
	if coerceScalarToString(frontmatterFields[stakeholderMarkerFieldName]) != "" {
		return true
	}
	if coerceScalarToString(frontmatterFields["source"]) == "code-review" {
		return true
	}
	if coerceScalarToString(frontmatterFields["review_generated"]) == "true" &&
		coerceScalarToString(frontmatterFields["scope"]) != "" {
		return true
	}
	return coerceScalarToString(frontmatterFields["context_ref"]) != ""
}

// requestFrontmatterFields re-reads one ticket's retained frontmatter bytes
// (RequestTicket.FrontmatterMarkdown) through the same two parsers buildBoard
// used.
//
// The ticket cannot answer for two of the fields this probe needs:
// RequestTicket.RequestId falls back to the filename, which hides an empty `id:`,
// and `stakeholder:` is not parsed onto the ticket at all.
//
// parseFrontmatterFields never returns an error, so a block strict YAML rejects
// still yields whatever the lenient line scan recovered.
func requestFrontmatterFields(ticket *RequestTicket) map[string]any {
	yamlText, _, _, hasFrontmatter := splitFrontmatter(ticket.FrontmatterMarkdown)
	if !hasFrontmatter {
		return nil
	}
	frontmatterFields, _ := parseFrontmatterFields(yamlText)
	return frontmatterFields
}

// appendCompletionAnomalyFindings lifts the board's completion-anomaly tickets
// into findings, so a broken terminal record fails the mechanical check. It
// forwards buildBoard's structured evidence; the per-ticket reason already names
// the broken field(s) and the fix, so the remedy stays generic routing.
//
// One class is environment-sensitive: a ticket whose ONLY problem is a commit
// hash git could not date (completed_at absent) looks the same as a healthy record
// when git is missing or the tree is not a repository. Per the ExitCode contract,
// availability gaps are skipped probes, never findings. Every other class is a
// genuine on-disk defect regardless of git.
func appendCompletionAnomalyFindings(report *VerifyReport, repoRoot string, board *Board) {
	commitDatingUsable := gitBinaryAvailable()
	if commitDatingUsable {
		if _, gitDirProbeError := exec.Command("git", "-C", repoRoot, "rev-parse", "--git-dir").Output(); gitDirProbeError != nil {
			commitDatingUsable = false
		}
	}
	for _, anomalousTicket := range board.Columns.CompletionAnomalies {
		if !commitDatingUsable && anomalousTicket.CompletedAt == "" && anomalousTicket.CommitHash != "" {
			report.SkippedProbes = append(report.SkippedProbes, fmt.Sprintf(
				"completion-anomaly probe: %s carries only a commit hash and git/the repository is unavailable — cannot distinguish a bad hash from an undatable valid one",
				anomalousTicket.RequestId))
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryCompletionAnomaly,
			Subject:  anomalousTicket.RequestId,
			Detail: fmt.Sprintf("(status %s) %s",
				anomalousTicket.Status, anomalousTicket.CompletionAnomalyReason),
			Remedy: "repair the named frontmatter field(s) in the archived REQ — the reason states which stamp or hash is wrong and what to write instead",
		})
	}
}

// appendTimestampOrderingFindings reports a REQ whose stamps cannot describe a
// real sequence of events: created_at after claimed_at, or claimed_at after
// completed_at. detectCompletionAnomaly (model.go) covers only the second pair, and
// only for terminal tickets. This probe covers queue, working AND archive: the
// SessionStart repairer never touches the archive.
//
// The predicate, created_at <= claimed_at <= completed_at, is the one the Go
// SessionStart repair enforces; if either changes, change both. Both sides compare
// strictly (equal stamps are legal, because two steps can read the same instant),
// and leave an absent or unparseable stamp to other checks.
//
// Each violated pair is its own finding, or half the repair is hidden. Not
// Fixable: `do-work cleanup` does not rewrite stamps. The remedy names the tool
// that does, which differs by where the file lives.
func appendTimestampOrderingFindings(report *VerifyReport, board *Board) {
	for _, ticket := range board.AllRequests {
		createdInstant, createdParsed := parseTimestamp(ticket.CreatedAt)
		claimedInstant, claimedParsed := parseTimestamp(ticket.ClaimedAt)
		completedInstant, completedParsed := parseTimestamp(ticket.CompletedAt)

		if createdParsed && claimedParsed && claimedInstant.Before(createdInstant) {
			report.Findings = append(report.Findings, timestampOrderingFinding(
				ticket, "created_at", ticket.CreatedAt, "claimed_at", ticket.ClaimedAt,
				"claimed before it was created"))
		}
		if claimedParsed && completedParsed && completedInstant.Before(claimedInstant) {
			report.Findings = append(report.Findings, timestampOrderingFinding(
				ticket, "claimed_at", ticket.ClaimedAt, "completed_at", ticket.CompletedAt,
				"completed before it was claimed"))
		}
		// The outer pair, checked ONLY when claimed_at cannot carry the comparison.
		// created_at <= completed_at is implied transitively whenever claimed_at
		// parses, so checking it there would report a third finding for the same
		// defect; with claimed_at absent or unparseable the implication has nothing
		// to travel through, and an impossible ordering would otherwise pass. That
		// gap is the same shape as the one this whole probe closes — a real
		// violation invisible because the checked pairs did not span it.
		if !claimedParsed && createdParsed && completedParsed &&
			completedInstant.Before(createdInstant) {
			report.Findings = append(report.Findings, timestampOrderingFinding(
				ticket, "created_at", ticket.CreatedAt, "completed_at", ticket.CompletedAt,
				"completed before it was created, and no parseable claimed_at sits between them"))
		}
	}
}

// timestampOrderingFinding names both fields and both raw values, and routes the
// remedy by where the file actually lives — a reader must never be sent to do by
// hand what an installed script already does. The archive repair is deliberately a
// conscious invocation and is never hook-wired, which is why the two halves of this
// remedy differ.
func timestampOrderingFinding(
	ticket *RequestTicket, earlierField string, earlierValue string,
	laterField string, laterValue string, plainSummary string,
) VerifyFinding {
	remedy := "queue/ and working/ stamps are repaired mechanically by the registered Go SessionStart hook owner on the next session — no hand edit needed; run `skills/do-work/tools/do-work-cli.sh --format text repair-req-timestamps` for immediate recovery"
	if ticket.TreeSection == "archive" {
		remedy = "run `skills/do-work/tools/do-work-cli.sh --format text audit-archive-timestamps` to report, and add --fix to " +
			"repair from the stamp's own git history — the SessionStart repairer deliberately never " +
			"touches the archive, so this one is a conscious invocation"
	}
	return VerifyFinding{
		Category: verifyCategoryTimestampOrdering,
		Subject:  ticket.RequestId,
		Detail: fmt.Sprintf("(status %s) %s %q is later than %s %q — %s",
			ticket.Status, earlierField, earlierValue, laterField, laterValue, plainSummary),
		Fixable: false,
		Remedy:  remedy,
	}
}

// appendCheckpointGhostFindings flags any REQ id do-work/CHECKPOINT.md names that
// no longer exists anywhere in the tree. The checkpoint is read by the next
// session — and since it is now Crash Recovery's input (actions/work-reference.md
// → Crash Recovery (Step 1)), a dangling id there is a stale premise, not just
// cosmetic staleness.
func appendCheckpointGhostFindings(report *VerifyReport, repoRoot string, board *Board) {
	checkpointPath := filepath.Join(repoRoot, "do-work", "CHECKPOINT.md")
	checkpointBytes, readError := os.ReadFile(checkpointPath)
	if readError != nil {
		return // no checkpoint is normal, not a finding
	}

	for _, mentionedId := range checkpointMentionedRequestIds(string(checkpointBytes)) {
		if _, exists := board.RequestsById[mentionedId]; exists || board.isRetiredId(mentionedId) {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryCheckpointGhostRequest,
			Subject:  mentionedId,
			Detail:   fmt.Sprintf("do-work/CHECKPOINT.md names %s, which does not exist in queue/, working/, or archive/", mentionedId),
			Remedy:   "edit that id's own entry out of the checkpoint rather than deleting the file — the file may also hold entries under another checkout's writer: label, which are live claims there; a later session reads it, and crash recovery classifies against it",
		})
	}
}

// checkpointMentionedRequestIds returns the distinct REQ ids a checkpoint's
// free text names, in first-mention order. A match whose digit run continues
// straight into `[` is skipped: that is a quoted shell glob
// (`REQ-0[0-9][0-9]-*.md`), not a REQ id. RE2 has no lookahead, so the boundary is
// checked here. Only `[` counts, because `*` and `?` legitimately follow real ids
// in prose (`**REQ-093**`, "…REQ-093?").
func checkpointMentionedRequestIds(checkpointText string) []string {
	var mentionedIds []string
	seenIds := map[string]bool{}
	for _, matchSpan := range requestIdMentionPattern.FindAllStringIndex(checkpointText, -1) {
		if matchSpan[1] < len(checkpointText) && checkpointText[matchSpan[1]] == '[' {
			continue
		}
		mentionedId := checkpointText[matchSpan[0]:matchSpan[1]]
		if seenIds[mentionedId] {
			continue
		}
		seenIds[mentionedId] = true
		mentionedIds = append(mentionedIds, mentionedId)
	}
	return mentionedIds
}

// appendClaimFindings reports a claim that has sat past the threshold, and any
// claimed REQ whose claimed_at cannot be trusted. A bad stamp is reported rather
// than ignored for the same reason actions/work-reference.md's takeover guard
// treats it as immediately eligible: a meaningless age must push toward a human
// looking, not toward silence.
func appendClaimFindings(report *VerifyReport, board *Board, now time.Time) {
	skewHorizon := now.Add(futureTimestampSkewAllowance)
	for _, claimedTicket := range board.Columns.Claimed {
		rawClaimStamp := strings.TrimSpace(claimedTicket.ClaimedAt)
		if rawClaimStamp == "" {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryClaimNeedsAttention,
				Subject:  claimedTicket.RequestId,
				Detail:   "is claimed but carries no claimed_at — its age cannot be known",
				Remedy:   "run `do-work run`; actions/work-reference.md -> Crash Recovery (Step 1) owns the human reset decision",
			})
			continue
		}
		claimInstant, parsedOk := parseTimestamp(rawClaimStamp)
		if !parsedOk {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryClaimNeedsAttention,
				Subject:  claimedTicket.RequestId,
				Detail:   fmt.Sprintf("has an unparseable claimed_at (%q)", rawClaimStamp),
				Remedy:   "fix the stamp to a UTC ISO-8601 instant, or run `do-work run` and use actions/work-reference.md -> Crash Recovery (Step 1) for the reset decision",
			})
			continue
		}
		if claimInstant.After(skewHorizon) {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryClaimNeedsAttention,
				Subject:  claimedTicket.RequestId,
				Detail: fmt.Sprintf("has a future-dated claimed_at (%s) — usually %s",
					rawClaimStamp, futureStampCauseClause),
				Remedy: "re-stamp it with the current UTC instant — `skills/do-work/tools/do-work-cli.sh --format text now` prints exactly that shape on any platform (the Timestamp rule in actions/work-reference.md)",
			})
			continue
		}
		if claimAge := now.Sub(claimInstant); claimAge >= staleClaimThreshold {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryClaimNeedsAttention,
				Subject:  claimedTicket.RequestId,
				Detail: fmt.Sprintf("has been claimed for %s (threshold %s) — reported, not judged dead",
					formatApproximateDuration(claimAge), formatApproximateDuration(staleClaimThreshold)),
				Remedy: "a long build can legitimately exceed this; run `do-work run` and use actions/work-reference.md -> Crash Recovery (Step 1) to decide whether to take it over",
			})
		}
	}
}

// appendFinishGapFinding reports, once for the run, that REQs are claimed and
// none has completed for finishGapThreshold. The clock starts at the later of
// the newest completion and the oldest usable claim, so the first claim after a
// quiet night does not trip it. Cancelled REQs finish no work, so only completed
// ones reset the clock. A claim stamp that is missing, unparseable or future-dated
// is skipped: appendClaimFindings already reports it. A future-dated completion is
// skipped too, or it would become the clock start and hide the line.
func appendFinishGapFinding(report *VerifyReport, board *Board, now time.Time) {
	claimedCount := len(board.Columns.Claimed)
	if claimedCount == 0 {
		return
	}
	var clockStart time.Time
	skewHorizon := now.Add(futureTimestampSkewAllowance)
	for _, claimedTicket := range board.Columns.Claimed {
		claimInstant, parsedOk := parseTimestamp(strings.TrimSpace(claimedTicket.ClaimedAt))
		if !parsedOk || claimInstant.After(skewHorizon) {
			continue
		}
		if clockStart.IsZero() || claimInstant.Before(clockStart) {
			clockStart = claimInstant
		}
	}
	for _, doneTicket := range board.Columns.RecentlyDone {
		if isCompletedStatus(doneTicket.Status) && !doneTicket.CompletionTime.After(skewHorizon) && doneTicket.CompletionTime.After(clockStart) {
			clockStart = doneTicket.CompletionTime
		}
	}
	if clockStart.IsZero() {
		return
	}
	finishGap := now.Sub(clockStart)
	if finishGap < finishGapThreshold {
		return
	}
	claimedNoun := "requests"
	if claimedCount == 1 {
		claimedNoun = "request"
	}
	report.Findings = append(report.Findings, VerifyFinding{
		Category: verifyCategoryClaimsWithoutRecentFinish,
		Detail: fmt.Sprintf("%d %s claimed, none finished for %s (threshold %s) — reported, not judged stalled",
			claimedCount, claimedNoun, formatApproximateDuration(finishGap), formatApproximateDuration(finishGapThreshold)),
		Remedy: "run `do-work status` to see what each claim waits on; a long gate or a full merge line can legitimately exceed this",
	})
}

// appendStrandedFinishedFindings reports a REQ with a terminal status still
// sitting in queue/ or working/ — doctor's STRANDED-TERMINAL-REQUEST definition, and
// the one finding class besides orphan worktrees that cleanup resolves
// mechanically (Pass 0 sweeps it into the archive).
func appendStrandedFinishedFindings(report *VerifyReport, board *Board) {
	for _, ticket := range board.AllRequests {
		if !isTerminalResolvedStatus(ticket.Status) {
			continue
		}
		treeSection := ticket.TreeSection
		if treeSection != "queue" && treeSection != "working" {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryStrandedFinishedRequest,
			Subject:  ticket.RequestId,
			Detail:   fmt.Sprintf("has terminal status %q but still sits in do-work/%s/", ticket.Status, treeSection),
			Fixable:  true,
			Remedy:   "cleanup Pass 0 moves it into do-work/archive/",
		})
	}
}

// appendAssignedElsewhereFindings flags a REQ that reached do-work/working/ while
// still carrying assigned_to. Step 2's claim clears that field (actions/work.md),
// so either the claim skipped the clear or a session claimed work earmarked for
// another one. The marker now tells every other checkout to skip a REQ this one is
// building.
//
// A terminally-resolved REQ stranded in working/ is NOT reported here:
// appendStrandedFinishedFindings owns that state, and this probe's remedy would
// tell the user to release a claim on work that is already done.
//
// Not fixable: whose claim wins is a human call, and cleanup asks.
func appendAssignedElsewhereFindings(report *VerifyReport, board *Board) {
	for _, ticket := range board.AllRequests {
		if ticket.AssignedTo == "" || ticket.TreeSection != "working" {
			continue
		}
		// Stranded, not being built — see the carve-out in this function's doc comment.
		if isTerminalResolvedStatus(ticket.Status) {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryAssignedElsewhereClaimedHere,
			Subject:  ticket.RequestId,
			Detail: fmt.Sprintf("sits in do-work/working/ but is still assigned to %q — the claim did not clear the marker",
				ticket.AssignedTo),
			Remedy: "cleanup asks before touching it: clear assigned_to if this checkout is the one building it, or release the claim if the earmark should stand",
		})
	}
}

// appendArchivedUserRequestLiveMemberFindings flags an archived UR that still has a
// member REQ sitting in do-work/queue/ or do-work/working/. A UR is archived only
// once every member is terminally resolved (actions/work.md Step 8), so the live
// REQ is now orphaned from the input.md that records why it exists.
//
// Membership is the UR's RequestIds, which linkRequestsToUserRequests fills from
// each REQ's `user_request:` frontmatter, NOT the UR's own `requests:` array. That
// array is written once at capture, so a follow-up REQ captured later is absent
// from it. Step 8's closure predicate scans frontmatter for the same reason.
//
// A terminally-resolved member stranded in queue/ or working/ is NOT reported
// here: appendStrandedFinishedFindings owns that state, and this probe's remedy
// would tell the user to run or abandon a resolved REQ.
//
// An exact review_generated: true marker exempts a non-terminal member: such a
// follow-up stays on the same closed UR without reopening it.
//
// Not fixable: the archived UR stays closed while a human resolves or abandons the
// live REQ, or corrects its user_request association.
func appendArchivedUserRequestLiveMemberFindings(report *VerifyReport, board *Board) {
	for _, userRequestTicket := range board.UserRequests {
		if !isArchivedUserRequestPath(userRequestTicket.FilePath) {
			continue
		}
		var liveMemberIds []string
		for _, memberRequestId := range userRequestTicket.RequestIds {
			memberTicket, memberFound := board.RequestsById[memberRequestId]
			if !memberFound {
				continue
			}
			// Stranded, not live — see the carve-out in this function's doc comment.
			if isTerminalResolvedStatus(memberTicket.Status) {
				continue
			}
			if memberTicket.TreeSection != "queue" && memberTicket.TreeSection != "working" {
				continue
			}
			if memberTicket.ReviewGenerated {
				continue
			}
			liveMemberIds = append(liveMemberIds, memberRequestId)
		}
		if len(liveMemberIds) == 0 {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryArchivedUserRequestLiveMember,
			Subject:  userRequestTicket.UserRequestId,
			Detail: fmt.Sprintf("is archived but still has live member(s) %s in do-work/queue/ or do-work/working/",
				joinCappedItemList(liveMemberIds)),
			Remedy: "keep the UR archived; resolve or abandon each ordinary live member, or correct its user_request association if it does not belong to this UR",
		})
	}
}

// isArchivedUserRequestPath reports whether a UR's input.md lives under
// do-work/archive/. The UR ticket carries no TreeSection, so the path is the only
// evidence.
//
// Do NOT require a leading separator: `verify --repo-root .` yields relative ticket
// paths like "do-work/archive/UR-090/input.md". The trailing separator keeps out a
// directory merely named "archive", and the explicit prefix case keeps out a path
// like "my-do-work/archive/".
func isArchivedUserRequestPath(userRequestFilePath string) bool {
	normalizedPath := filepath.ToSlash(userRequestFilePath)
	const archiveSegment = "do-work/archive/"
	return strings.HasPrefix(normalizedPath, archiveSegment) ||
		strings.Contains(normalizedPath, "/"+archiveSegment)
}

// worktreeMergeState is what verify can honestly say about a worktree-agent-*
// leftover: its branch is already contained in the integration branch, it is
// not, or git could not answer. It says nothing about whether a builder is still
// running — see classifyWorktreeMergeState.
type worktreeMergeState int

const (
	worktreeMergeStateMerged worktreeMergeState = iota
	worktreeMergeStateUnmerged
	worktreeMergeStateUndetermined
)

// classifyWorktreeMergeState answers whether leftoverName is already contained in
// the integration branch, which it reads as the repo-root checkout's HEAD.
//
// Merged-ness is HEAD-relative: asked from an unrelated checkout, a merged branch
// can read unmerged and the reverse
// (../../../do-work/actions/worktree-isolation-reference.md → Worktree Dispatch Mode, "Cleanup — happy path").
// `git -C repoRoot` pins the question to the main checkout, never to a builder's
// worktree.
//
// It CANNOT tell a running builder from one that died. There is no lock,
// heartbeat, or claim registry to ask, and none may be added; a time threshold is
// not a stand-in either (see staleClaimThreshold). So the unmerged case names the
// still-in-flight possibility in its remedy instead of guessing.
func classifyWorktreeMergeState(repoRoot string, leftoverName string) worktreeMergeState {
	command := exec.Command("git", "-C", repoRoot, "merge-base", "--is-ancestor", leftoverName, "HEAD")
	runError := command.Run()
	if runError == nil {
		return worktreeMergeStateMerged
	}
	// Exit 1 is git's answer "not an ancestor". Anything else — most often exit
	// 128 for a worktree whose branch is gone — is git declining to answer, which
	// is not the same claim and must not be reported as one.
	if exitError, isExitError := runError.(*exec.ExitError); isExitError && exitError.ExitCode() == 1 {
		return worktreeMergeStateUnmerged
	}
	return worktreeMergeStateUndetermined
}

// worktreeLeftoverDisposition is the verdict for one worktree-agent-* name once
// every probe has run. A merged branch tip is NECESSARY for mechanical removal
// and never sufficient: `git merge-base --is-ancestor` proves the COMMITS are
// contained in the integration branch, and says nothing about the worktree
// holding them or about the run that created it (REQ-458). Two repository facts
// finish the question, and neither is a liveness signal.
type worktreeLeftoverDisposition int

const (
	// Merged, clean, and its REQ has left do-work/working/ — the one state
	// cleanup Pass 5 resolves mechanically.
	worktreeLeftoverFinishedResidue worktreeLeftoverDisposition = iota
	// Merged, but the worktree holds uncommitted work. Pass 5's `git worktree
	// remove` runs without --force and refuses exactly this, so calling it
	// fixable would contradict the command the remedy names.
	worktreeLeftoverUncommittedWork
	// Merged and clean, but the REQ the name carries is still in
	// do-work/working/ — the run owns the worktree until its REQ reaches its
	// final path, which is after review and any remediation.
	worktreeLeftoverRunInFlight
	// A probe could not answer, so neither cleanliness nor finishedness is
	// established. Fail safe: unestablished is never advertised as fixable.
	worktreeLeftoverStateUnknown
	worktreeLeftoverUnmergedBranch
	worktreeLeftoverMergeStateUndetermined
)

// worktreeAgentRequestIdPattern reads a leftover's own REQ id out of the
// worktree-agent-REQ-NNN-<suffix> convention (../../../do-work/actions/worktree-isolation-reference.md →
// Worktree Dispatch Mode, "Naming"). Anchored at the prefix on purpose: a suffix
// derived from the REQ's title slug can mention another REQ id, and that mention
// is not this worktree's owner.
var worktreeAgentRequestIdPattern = regexp.MustCompile(`^` + worktreeAgentNamePrefix + `(REQ-\d+)`)

// requestIdFromWorktreeName returns the REQ id the name carries, or "" when the
// name does not follow the convention closely enough to name one.
func requestIdFromWorktreeName(leftoverName string) string {
	match := worktreeAgentRequestIdPattern.FindStringSubmatch(leftoverName)
	if match == nil {
		return ""
	}
	return match[1]
}

// requestPipelineState is what the board can honestly say about the REQ a
// worktree name carries. Three answers, not a boolean, which would fold "the board
// has never seen this id" into "this REQ has moved on". A missing REQ file can be
// deleted, renamed, or parked where the walk reports a stray; none of that is
// evidence that the run which created the worktree finished.
type requestPipelineState int

const (
	// The REQ sits in do-work/working/, where the pipeline keeps a request from
	// its claim until it reaches its final path.
	requestPipelineStateInFlight requestPipelineState = iota
	// The REQ has left do-work/working/ or has a retired record.
	requestPipelineStateSettled
	// Neither the board's request index nor the retired list carries this REQ.
	requestPipelineStateAbsentFromBoard
)

// classifyRequestPipelineState reads the board's already-parsed request index
// rather than walking the tree a second time — the same reuse
// appendStrandedFinishedFindings makes of TreeSection, and one reader means one
// answer. This is a question about where a file is, not about whether a builder
// process is running: REQ-073 forbids the latter, and nothing here approaches it.
func classifyRequestPipelineState(board *Board, requestId string) requestPipelineState {
	ticket, exists := board.RequestsById[requestId]
	switch {
	case !exists && board.isRetiredId(requestId):
		return requestPipelineStateSettled
	case !exists:
		return requestPipelineStateAbsentFromBoard
	case ticket.TreeSection == "working":
		return requestPipelineStateInFlight
	default:
		return requestPipelineStateSettled
	}
}

// noOptionalLocksFlag keeps `git status` from refreshing the index it read.
// Without it, a status run can rewrite .git/worktrees/<name>/index, and verify's
// contract is that it writes nothing anywhere.
//
// It is a top-level git option, so it must come BEFORE -C and before the
// subcommand; git rejects it after the subcommand name.
const noOptionalLocksFlag = "--no-optional-locks"

// worktreeHasUncommittedWork reports whether a builder's worktree holds any
// uncommitted change at all: modified tracked files, staged edits, or untracked
// files. It covers the WHOLE worktree, not the do-work/ subset
// worktreeDirtyQueueState asks about, because Pass 5's non-forced `git worktree
// remove` refuses for dirt anywhere.
//
// The symlinks `worktree new` created from do-work/worktree-links are not
// uncommitted work: Pass 5 removes them before its `git worktree remove`.
//
// A non-nil error means the question went unanswered. Callers must not read that
// as clean.
func worktreeHasUncommittedWork(worktreePath string, mainWorktreePath string) (bool, error) {
	command := exec.Command("git", noOptionalLocksFlag, "-C", worktreePath, "status", "--porcelain", "-z", "--untracked-files=all")
	output, runError := command.Output()
	if runError != nil {
		return false, fmt.Errorf("`git status` in %s failed, so whether it holds uncommitted work is unknown", worktreePath)
	}
	ownedLinks := ownedWorktreeLinkPaths(mainWorktreePath, worktreePath)
	statusEntries := strings.Split(string(output), "\x00")
	for index := 0; index < len(statusEntries); index++ {
		statusEntry := statusEntries[index]
		if statusEntry == "" {
			continue
		}
		if len(statusEntry) < 4 {
			return true, nil // an entry this probe cannot read is never clean
		}
		if statusEntry[0] == 'R' || statusEntry[0] == 'C' {
			index++ // the rename or copy source follows as its own NUL field
		}
		if !ownedLinks[statusEntry[3:]] {
			return true, nil
		}
	}

	command = exec.Command("git", noOptionalLocksFlag, "-C", worktreePath, "ls-files", "-v", "-z")
	listing, runError := command.Output()
	if runError != nil {
		return false, fmt.Errorf("`git ls-files` in %s failed, so whether it holds uncommitted work is unknown: %w", worktreePath, runError)
	}
	// Match cleanup.WorktreeDirtyPaths in skills/do-work/tools/do-work-cli/internal/cleanup/worktree_lifecycle.go.
	// TestVerifyMatchesHiddenFlagFixture pins parity across the two modules.
	for record := range strings.SplitSeq(string(listing), "\x00") {
		tag, path, _ := strings.Cut(record, " ")
		switch tag {
		case "h":
			return true, nil // a missing assume-unchanged file can be a hidden deletion
		case "S", "s":
			// Only a confirmed absence is a sparse gap. An uncertain read counts as dirt.
			if _, statError := os.Lstat(filepath.Join(worktreePath, filepath.FromSlash(path))); !errors.Is(statError, os.ErrNotExist) {
				return true, nil
			}
		}
	}
	return false, nil
}

// ownedWorktreeLinkPaths is the board's copy of the owned-link rule whose twin is
// readWorktreeLinkConfig and ownedWorktreeLinks in do-work-cli's
// internal/cleanup/worktree_lifecycle.go; this module cannot import it, so change
// both together. A link is owned when do-work/worktree-links in the main tree
// lists its path and it is a symlink to that same path in the main tree. A config
// with an absolute or .. line is invalid as a whole. An unknown main tree, or an
// unreadable or invalid config, owns nothing, so its links count as dirt.
func ownedWorktreeLinkPaths(mainWorktreePath string, worktreePath string) map[string]bool {
	ownedLinks := map[string]bool{}
	if mainWorktreePath == "" {
		return ownedLinks
	}
	contents, readError := os.ReadFile(filepath.Join(mainWorktreePath, "do-work", "worktree-links"))
	if readError != nil {
		return ownedLinks
	}
	linkPaths := []string{}
	for _, line := range strings.Split(string(contents), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cleaned := filepath.ToSlash(filepath.Clean(line))
		if filepath.IsAbs(line) || cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains("/"+line+"/", "/../") {
			return ownedLinks
		}
		linkPaths = append(linkPaths, cleaned)
	}
	for _, linkPath := range linkPaths {
		target, linkError := os.Readlink(filepath.Join(worktreePath, filepath.FromSlash(linkPath)))
		if linkError == nil && target == filepath.Join(mainWorktreePath, filepath.FromSlash(linkPath)) {
			ownedLinks[linkPath] = true
		}
	}
	return ownedLinks
}

// classifyWorktreeLeftover decides one leftover's disposition from repository
// reads only: the merge probe, `git status` inside the worktree, and where the
// REQ named by the worktree sits in the do-work tree.
//
// None of the three asks whether a builder is alive, and none may be replaced by
// something that does: no lock, heartbeat, PID check, mtime heuristic or time
// threshold (see staleClaimThreshold's own comment). A dirty worktree is dirty, and
// a REQ in working/ is unfinished, whether or not a builder still runs.
//
// requestId is the REQ id the caller already read out of leftoverName, so one name
// yields one id. mainWorktreePath is the main tree the worktree's owned links
// point into.
//
// The returned error is non-nil exactly when a fact could not be established; the
// disposition is then worktreeLeftoverStateUnknown, never a silent "clean". A REQ
// id the board does not carry is one of those facts, not a quiet "finished".
//
// Precedence among the merged sub-states: an in-flight run is reported first,
// because dirt is expected during a run and the run is the reason to leave the
// worktree alone. Cleanliness is probed last, and only once the board has placed
// the REQ outside working/.
func classifyWorktreeLeftover(repoRoot string, board *Board, leftoverName string, requestId string, worktreePath string, hasWorktree bool, mainWorktreePath string) (worktreeLeftoverDisposition, error) {
	switch classifyWorktreeMergeState(repoRoot, leftoverName) {
	case worktreeMergeStateUnmerged:
		return worktreeLeftoverUnmergedBranch, nil
	case worktreeMergeStateUndetermined:
		return worktreeLeftoverMergeStateUndetermined, nil
	}

	if requestId == "" {
		return worktreeLeftoverStateUnknown, fmt.Errorf(
			"%s carries no REQ-NNN id, so whether the run that created it has finished cannot be read from do-work/working/", leftoverName)
	}
	switch classifyRequestPipelineState(board, requestId) {
	case requestPipelineStateInFlight:
		return worktreeLeftoverRunInFlight, nil
	case requestPipelineStateAbsentFromBoard:
		return worktreeLeftoverStateUnknown, fmt.Errorf(
			"%s names %s, which the board carries no REQ file for in do-work/queue/, working/ or archive/, so whether the run that created it has finished cannot be read from do-work/working/", leftoverName, requestId)
	}

	// A branch whose worktree is already gone has no working tree to be dirty:
	// there is nothing left to hold uncommitted work, and nothing to remove but
	// the branch. Answered explicitly rather than probed, because probing a path
	// that does not exist would fail and be reported as an unanswered question.
	if !hasWorktree {
		return worktreeLeftoverFinishedResidue, nil
	}
	hasUncommittedWork, statusError := worktreeHasUncommittedWork(worktreePath, mainWorktreePath)
	if statusError != nil {
		return worktreeLeftoverStateUnknown, statusError
	}
	if hasUncommittedWork {
		return worktreeLeftoverUncommittedWork, nil
	}
	return worktreeLeftoverFinishedResidue, nil
}

// routeWorktreeLeftover maps a disposition onto the finding it produces.
// requestId is the leftover's own REQ id, used to name the evidence in the
// in-flight remedy; it may be empty for the states that do not cite it.
//
// Fixable is true for finished residue and nothing else, because that is the only
// state actions/cleanup.md → Pass 5 resolves mechanically: `git worktree remove`
// plus `git branch -d`, neither forcing. Every other state needs consent there.
// The two present-and-non-fixable states have separate categories because their
// remedies differ: resolve uncommitted edits, or leave the worktree alone.
//
// An unmerged leftover stays a reported finding during a live run. verify cannot
// know a run is active (see classifyWorktreeMergeState), so suppressing it would
// be a guess that can hide stranded work.
func routeWorktreeLeftover(disposition worktreeLeftoverDisposition, requestId string) (category string, fixable bool, remedy string) {
	switch disposition {
	case worktreeLeftoverFinishedResidue:
		return verifyCategoryMergedWorktreeLeftover, true,
			"cleanup Pass 5 removes it mechanically — the branch is already contained in HEAD, the worktree is clean, and its REQ has left do-work/working/, so nothing is lost"
	case worktreeLeftoverUncommittedWork:
		return verifyCategoryWorktreePresentUncommittedWork, false,
			"this worktree is present, not leftover: its branch is merged, but the worktree holds uncommitted changes that are in no commit. cleanup Pass 5 removes nothing here — its `git worktree remove` runs without --force and refuses a dirty worktree. Inspect the changes and commit or discard them in the worktree before anything is removed"
	case worktreeLeftoverRunInFlight:
		return verifyCategoryWorktreePresentRunInFlight, false,
			"this worktree is present, not leftover: " + requestId + " is still in do-work/working/, so the run that owns it has not reached review, remediation, or its final path. Leave it in place — worktree cleanup happens after the REQ is archived, not before"
	case worktreeLeftoverStateUnknown:
		return verifyCategoryWorktreePresentStateUnknown, false,
			"this worktree is present and verify could not establish that it is both clean and finished — the read that failed is named in this report's own skipped-probes list, which the board shows as a `not checked` row in the same list as this finding. Inspect it by hand; an unestablished state is never advertised as mechanically removable"
	case worktreeLeftoverUnmergedBranch:
		return verifyCategoryUnmergedWorktreeLeftover, false,
			"this is either a builder still in flight or work that outlived a dead run — verify cannot tell those apart. Leave it alone during a run; otherwise cleanup Pass 5 asks before discarding it, because the branch may hold the only copy"
	default:
		return verifyCategoryUndeterminedWorktreeLeftover, false,
			"git could not say whether this is merged (typically a worktree whose branch is gone) — inspect it by hand; cleanup Pass 5 deletes nothing it cannot establish a merge target for. The same unresolved branch stopped the committed-queue-state check, so whether a builder committed queue state under do-work/ on it is unknown, not clean"
	}
}

// appendWorktreeFindings covers the two worktree-dispatch invariants: no
// `worktree-agent-*` leftovers should outlive their run, and a builder must never
// write queue state (../../../do-work/actions/worktree-isolation-reference.md → Worktree Dispatch Mode, "state
// stays home" and "sole integrator").
//
// Each name is classified, so the report routes only the mechanically-resolvable
// ones to cleanup. Where a leftover's REQ sits comes from the board this run
// already built, never a second walk of the tree.
func appendWorktreeFindings(report *VerifyReport, repoRoot string, board *Board, gitState worktreeAgentGitState) {
	if !gitBinaryAvailable() {
		report.SkippedProbes = append(report.SkippedProbes, "worktree probes: git is not on PATH")
		return
	}

	if gitState.worktreeListError != nil {
		report.SkippedProbes = append(report.SkippedProbes,
			fmt.Sprintf("worktree probes: %v", gitState.worktreeListError))
		return
	}
	worktreePathsByBranch := gitState.worktreePathsByName
	agentBranches := gitState.branchNames

	// Resolved once: every builder branch is compared against the same integration
	// point. An unresolvable one disables only the committed-state half, which is
	// reported rather than passed over — silence would read as "checked and clean."
	integrationRef, integrationRefError := gitState.integrationRef, gitState.integrationRefError
	if integrationRefError != nil {
		report.SkippedProbes = append(report.SkippedProbes,
			fmt.Sprintf("committed-queue-state probe: %v", integrationRefError))
	}

	reportedNames := map[string]bool{}
	orderedNames := make([]string, 0, len(worktreePathsByBranch)+len(agentBranches))
	for name := range worktreePathsByBranch {
		orderedNames = append(orderedNames, name)
	}
	for _, branchName := range agentBranches {
		if _, alreadyListed := worktreePathsByBranch[branchName]; !alreadyListed {
			orderedNames = append(orderedNames, branchName)
		}
	}
	sort.Strings(orderedNames)

	for _, leftoverName := range orderedNames {
		if reportedNames[leftoverName] {
			continue
		}
		reportedNames[leftoverName] = true
		worktreePath, hasWorktree := worktreePathsByBranch[leftoverName]
		locationDetail := "exists as a branch only, with no worktree"
		if hasWorktree {
			locationDetail = "exists at " + worktreePath
		}
		requestId := requestIdFromWorktreeName(leftoverName)
		disposition, probeError := classifyWorktreeLeftover(repoRoot, board, leftoverName, requestId, worktreePath, hasWorktree, gitState.mainWorktreePath)
		if probeError != nil {
			report.SkippedProbes = append(report.SkippedProbes,
				fmt.Sprintf("worktree removability probe for %s: %v", leftoverName, probeError))
		}
		category, fixable, remedy := routeWorktreeLeftover(disposition, requestId)
		report.Findings = append(report.Findings, VerifyFinding{
			Category: category,
			Subject:  leftoverName,
			Detail:   locationDetail,
			Fixable:  fixable,
			Remedy:   remedy,
		})

		// Checked before the worktree guard below: a builder's committed queue edits
		// live in the branch, so they are detectable, and just as wrong, after the
		// worktree itself is gone.
		//
		// Not checked when the merge state came back undetermined: `git diff
		// <ref>...<name>` needs the same branch git could not resolve, so it would
		// print a second row for one fact. The undetermined remedy says "this went
		// unchecked" instead, because silence reads as checked-and-clean.
		if integrationRefError == nil && disposition != worktreeLeftoverMergeStateUndetermined {
			committedQueuePaths, committedError := worktreeCommittedQueueState(repoRoot, integrationRef, leftoverName)
			switch {
			case committedError != nil:
				report.SkippedProbes = append(report.SkippedProbes,
					fmt.Sprintf("committed-queue-state probe for %s: %v", leftoverName, committedError))
			case len(committedQueuePaths) > 0:
				report.Findings = append(report.Findings, VerifyFinding{
					Category: verifyCategoryWorktreeCommittedQueueState,
					Subject:  leftoverName,
					Detail: fmt.Sprintf("has committed changes under do-work/ on its branch (%s) — a builder wrote queue state the orchestrator alone owns",
						joinCappedItemList(committedQueuePaths)),
					Remedy: "those commits are in the branch about to be merged — drop or revert them there before integrating; every claim, status flip, and archive move belongs to the main tree",
				})
			}
		}

		if !hasWorktree {
			continue
		}
		if dirtyQueuePaths := worktreeDirtyQueueState(worktreePath); len(dirtyQueuePaths) > 0 {
			report.Findings = append(report.Findings, VerifyFinding{
				Category: verifyCategoryWorktreeWroteQueueState,
				Subject:  leftoverName,
				Detail: fmt.Sprintf("has uncommitted changes under do-work/ in %s (%s) — a builder wrote queue state the orchestrator alone owns",
					worktreePath, joinCappedItemList(dirtyQueuePaths)),
				Remedy: "discard those changes in the worktree; every claim, status flip, and archive move belongs to the main tree",
			})
		}
	}
}

// resolveIntegrationBranchRef names the point a builder branch is compared
// against: the repo-root checkout's own branch.
//
// Named explicitly rather than passed as `HEAD`: inside a builder's worktree
// `HEAD` is the builder's own branch, and the comparison would silently become
// branch-against-itself. A detached repo-root checkout has no branch name, so the
// commit id is returned instead.
func resolveIntegrationBranchRef(repoRoot string, runner gitCommandRunner) (string, error) {
	branchOutput, branchError := runner(repoRoot, "rev-parse", "--abbrev-ref", "HEAD")
	if branchError != nil {
		return "", fmt.Errorf("cannot resolve the integration branch at %s", repoRoot)
	}
	integrationRef := strings.TrimSpace(string(branchOutput))
	if integrationRef != "" && integrationRef != "HEAD" {
		return integrationRef, nil
	}
	commitOutput, commitError := runner(repoRoot, "rev-parse", "HEAD")
	if commitError != nil {
		return "", fmt.Errorf("cannot resolve the integration commit at %s (detached checkout with no commits?)", repoRoot)
	}
	return strings.TrimSpace(string(commitOutput)), nil
}

// worktreeCommittedQueueState returns the do-work/ paths a builder's BRANCH has
// added or changed relative to the integration branch: queue writes that survive
// a commit.
//
// Keep the three dots. `A...B` diffs from merge-base(A,B) to B, so it reports only
// the builder's own writes. Where a consumer commits do-work/, the main tree moves
// constantly as the orchestrator claims and archives, and a two-tree comparison
// would fire on nearly every run.
//
// Where do-work/ is untracked, the common install, this returns nothing and the
// porcelain check is the only probe that can see anything. That is correct.
func worktreeCommittedQueueState(repoRoot string, integrationRef string, branchName string) ([]string, error) {
	command := exec.Command("git", "-C", repoRoot, "diff", "--name-only",
		integrationRef+"..."+branchName, "--", "do-work/")
	output, runError := command.Output()
	if runError != nil {
		return nil, fmt.Errorf("`git diff %s...%s -- do-work/` failed (no such branch, or unrelated histories)", integrationRef, branchName)
	}
	var committedPaths []string
	for _, line := range strings.Split(string(output), "\n") {
		trimmedLine := strings.TrimSpace(line)
		if trimmedLine != "" {
			committedPaths = append(committedPaths, trimmedLine)
		}
	}
	return committedPaths, nil
}

// worktreeAgentGitState is one read of the worktree-agent-* worktrees and
// branches. A served board response makes it once and hands it to both the
// verify probes and the request-activity collector, so neither lists git again;
// the read is a fixed number of git commands however many branches exist.
type worktreeAgentGitState struct {
	worktreePathsByName map[string]string
	// The first `worktree` record: the main tree that owned worktree links point into.
	mainWorktreePath    string
	worktreeListError   error
	branchNames         []string
	integrationRef      string
	integrationRefError error
	// Tip commit dates of the branches whose tip is not reachable from the
	// integration ref, by REQ id. A branch with no commits of its own points at
	// the commit it was cut from, which is not evidence for its REQ.
	ownedTipInstantsById map[string][]time.Time
}

// readWorktreeAgentGitState runs the worktree list, the integration-ref
// lookup, the branch list, and one `for-each-ref --no-merged` for the owned
// tips. Each failure is recorded or leaves its part empty; an unresolvable
// integration ref leaves no owned tips, since ownership cannot be shown.
func readWorktreeAgentGitState(repoRoot string, runner gitCommandRunner) worktreeAgentGitState {
	gitState := worktreeAgentGitState{}
	gitState.worktreePathsByName, gitState.mainWorktreePath, gitState.worktreeListError = listWorktreeAgentWorktrees(repoRoot, runner)
	gitState.branchNames = listWorktreeAgentBranches(repoRoot, runner)
	gitState.integrationRef, gitState.integrationRefError = resolveIntegrationBranchRef(repoRoot, runner)
	if gitState.integrationRefError != nil {
		return gitState
	}
	tipOutput, tipError := runner(repoRoot, "for-each-ref", "--no-merged="+gitState.integrationRef,
		"--format=%(refname:short) %(committerdate:iso-strict)", "refs/heads/"+worktreeAgentNamePrefix+"*")
	if tipError != nil {
		return gitState
	}
	gitState.ownedTipInstantsById = map[string][]time.Time{}
	for _, line := range strings.Split(string(tipOutput), "\n") {
		branchName, tipText, found := strings.Cut(strings.TrimSpace(line), " ")
		requestId := requestIdFromWorktreeName(branchName)
		if !found || requestId == "" {
			continue
		}
		if tipInstant, parsed := parseTimestamp(tipText); parsed {
			gitState.ownedTipInstantsById[requestId] = append(gitState.ownedTipInstantsById[requestId], tipInstant)
		}
	}
	return gitState
}

// listWorktreeAgentWorktrees maps each worktree-agent-* name to its worktree
// path, read from `git worktree list --porcelain`. The name is the directory's
// basename, which worktree dispatch mode keeps identical to the branch name. The
// first record is the main tree, returned as mainWorktreePath.
func listWorktreeAgentWorktrees(repoRoot string, runner gitCommandRunner) (map[string]string, string, error) {
	output, runError := runner(repoRoot, "worktree", "list", "--porcelain")
	if runError != nil {
		return nil, "", fmt.Errorf("`git worktree list` failed (no worktree support, or not a git repo)")
	}
	pathsByName := map[string]string{}
	mainWorktreePath := ""
	for _, line := range strings.Split(string(output), "\n") {
		if !strings.HasPrefix(line, "worktree ") {
			continue
		}
		worktreePath := strings.TrimSpace(strings.TrimPrefix(line, "worktree "))
		if mainWorktreePath == "" {
			mainWorktreePath = worktreePath
		}
		worktreeName := filepath.Base(worktreePath)
		if strings.HasPrefix(worktreeName, worktreeAgentNamePrefix) {
			pathsByName[worktreeName] = worktreePath
		}
	}
	return pathsByName, mainWorktreePath, nil
}

// listWorktreeAgentBranches returns every local worktree-agent-* branch name. A
// branch can outlive its worktree (the REQ archived, the branch did not), which
// is why branches are enumerated separately from worktrees.
func listWorktreeAgentBranches(repoRoot string, runner gitCommandRunner) []string {
	output, runError := runner(repoRoot, "branch", "--list", worktreeAgentNamePrefix+"*", "--format=%(refname:short)")
	if runError != nil {
		return nil
	}
	var branchNames []string
	for _, line := range strings.Split(string(output), "\n") {
		branchName := strings.TrimSpace(line)
		if branchName != "" {
			branchNames = append(branchNames, branchName)
		}
	}
	return branchNames
}

// worktreeDirtyQueueState returns the do-work/ paths a builder's worktree has
// modified. Uncommitted changes there are the detectable signature of the "state
// stays home" rule being broken; a stale committed snapshot (which a worktree
// legitimately carries where the consumer commits do-work/) is not.
func worktreeDirtyQueueState(worktreePath string) []string {
	command := exec.Command("git", noOptionalLocksFlag, "-C", worktreePath, "status", "--porcelain", "--untracked-files=all", "--", "do-work/")
	output, runError := command.Output()
	if runError != nil {
		return nil
	}
	return parsePorcelainStatusPaths(string(output))
}

// parsePorcelainStatusPaths extracts the path from each `git status --porcelain`
// v1 line: a fixed two-character status, one space, then the path — which may
// itself contain spaces, so the path is everything after the 3-byte prefix, not
// the last whitespace-separated field. Rename lines carry `old -> new`; the
// destination side is kept. Git double-quotes paths with special characters;
// the quotes are stripped for display but inner escapes are left as git printed
// them (these paths feed a report line, not file operations).
func parsePorcelainStatusPaths(statusOutput string) []string {
	var dirtyPaths []string
	for _, line := range strings.Split(statusOutput, "\n") {
		if len(line) < 4 {
			continue
		}
		pathText := line[3:]
		if renameArrowIndex := strings.LastIndex(pathText, " -> "); renameArrowIndex >= 0 {
			pathText = pathText[renameArrowIndex+len(" -> "):]
		}
		pathText = strings.Trim(pathText, `"`)
		if pathText != "" {
			dirtyPaths = append(dirtyPaths, pathText)
		}
	}
	return dirtyPaths
}

// formatApproximateDuration renders a duration as "4h20m" / "35m" — short enough
// for a report line, precise enough to judge a claim by.
func formatApproximateDuration(duration time.Duration) string {
	wholeHours := int(duration.Hours())
	remainingMinutes := int(duration.Minutes()) - wholeHours*60
	if wholeHours == 0 {
		return fmt.Sprintf("%dm", remainingMinutes)
	}
	return fmt.Sprintf("%dh%dm", wholeHours, remainingMinutes)
}

// renderVerifyReport formats the report for a terminal. The fixable count and its
// pointer at `do-work cleanup` are the last line, so a single cheap invocation
// tells the user what to run next without this tool ever repairing anything.
func renderVerifyReport(report VerifyReport) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "queue-kanban verify — %s\n", report.RepoRoot)

	if len(report.Findings) == 0 {
		fmt.Fprintf(&builder, "  OK: no findings\n")
	}
	for _, finding := range report.Findings {
		fixableMarker := ""
		if finding.Fixable {
			fixableMarker = " [fixable]"
		}
		// The board prints Subject as a heading above the rows that share it, so a
		// subject-bearing Detail no longer repeats the name (REQ-588). This report
		// has no heading, so it prints the subject itself — otherwise the line would
		// say what is wrong without ever saying what it is wrong about.
		subjectPrefix := ""
		if finding.Subject != "" {
			subjectPrefix = finding.Subject + " "
		}
		fmt.Fprintf(&builder, "  ! %s%s: %s%s\n", finding.Category, fixableMarker, subjectPrefix, finding.Detail)
		if finding.Remedy != "" {
			fmt.Fprintf(&builder, "      → %s\n", finding.Remedy)
		}
	}
	for _, skippedProbe := range report.SkippedProbes {
		fmt.Fprintf(&builder, "  - skipped %s\n", skippedProbe)
	}
	if fixableCount := report.FixableCount(); fixableCount > 0 {
		fmt.Fprintf(&builder, "  %d fixable: run do-work cleanup\n", fixableCount)
	}
	return builder.String()
}

// calibrationToleranceMinutes absorbs truncation-versus-rounding between the
// writer and this reader, which is noise. Anything past it is a real divergence
// between two records that were supposed to describe the same span.
const calibrationToleranceMinutes = 1

// appendCalibrationLogFindings reconciles do-work/calibration-log.tsv against the
// frontmatter each row was derived from. actions/work.md Step 8 substep 7.5 writes
// a row once as completed_at − claimed_at and never revises it, and
// actions/estimate-reference.md fits the scoring table from those rows, so an
// unnoticed mismatch skews every future estimate.
//
// It reports and never picks a winner, so nothing here is Fixable. Either record
// can be the wrong one: the frontmatter can be rewritten afterwards by the Go
// SessionStart repair, by the audit command's --fix mode, or by a crash-recovery
// pass that re-stamped a claim. Only a human knows which happened.
//
// A row this probe cannot reconcile at all (malformed, naming a REQ that exists
// nowhere, or one whose stamps are absent or unparseable) is its own finding and
// never a disagreement, because no value was computed to compare.
func appendCalibrationLogFindings(report *VerifyReport, repoRoot string, board *Board) {
	logPath := filepath.Join(repoRoot, "do-work", "calibration-log.tsv")
	logBytes, readError := os.ReadFile(logPath)
	if readError != nil {
		// A repo that has archived nothing yet has no log. That is not a defect, but
		// it is also not a verified invariant, so it is reported rather than silent.
		report.SkippedProbes = append(report.SkippedProbes, fmt.Sprintf(
			"calibration-log probe: do-work/calibration-log.tsv is unreadable or absent (%v) — no rows to reconcile", readError))
		return
	}

	for lineNumber, rawLine := range strings.Split(string(logBytes), "\n") {
		trimmedLine := strings.TrimSpace(rawLine)
		if trimmedLine == "" || strings.HasPrefix(trimmedLine, "req_id\t") {
			continue // blank line, or the header
		}
		humanLineNumber := lineNumber + 1
		columns := strings.Split(trimmedLine, "\t")
		if len(columns) < 4 {
			report.Findings = append(report.Findings, calibrationRowFinding(humanLineNumber,
				fmt.Sprintf("has %d tab-separated column(s), want at least 4 (req_id, route, estimated_p50_minutes, wall_minutes)", len(columns))))
			continue
		}
		requestId := strings.TrimSpace(columns[0])
		loggedMinutes, parseError := strconv.Atoi(strings.TrimSpace(columns[3]))
		if parseError != nil {
			report.Findings = append(report.Findings, calibrationRowFinding(humanLineNumber,
				fmt.Sprintf("%s: wall_minutes %q is not an integer", requestId, columns[3])))
			continue
		}

		ticket, ticketFound := board.RequestsById[requestId]
		if !ticketFound {
			if board.isRetiredId(requestId) {
				continue
			}
			report.Findings = append(report.Findings, calibrationRowFinding(humanLineNumber,
				fmt.Sprintf("%s: the log has a row for it, but no such REQ exists in queue/, working/, or archive/", requestId)))
			continue
		}
		claimedInstant, claimedParsed := parseTimestamp(ticket.ClaimedAt)
		completedInstant, completedParsed := parseTimestamp(ticket.CompletedAt)
		if !claimedParsed || !completedParsed {
			report.Findings = append(report.Findings, calibrationRowFinding(humanLineNumber,
				fmt.Sprintf("%s: cannot recompute the span — claimed_at %q and completed_at %q do not both parse",
					requestId, ticket.ClaimedAt, ticket.CompletedAt)))
			continue
		}

		// Integer minutes, truncated, exactly as the write site computes it.
		recomputedMinutes := int(completedInstant.Sub(claimedInstant).Minutes())
		differenceMinutes := recomputedMinutes - loggedMinutes
		if differenceMinutes < 0 {
			differenceMinutes = -differenceMinutes
		}
		if differenceMinutes <= calibrationToleranceMinutes {
			continue
		}
		report.Findings = append(report.Findings, VerifyFinding{
			Category: verifyCategoryCalibrationLogMismatch,
			Subject:  requestId,
			Detail: fmt.Sprintf(
				"do-work/calibration-log.tsv line %d logs wall_minutes %d, but its frontmatter recomputes to %d (claimed_at %q → completed_at %q)",
				humanLineNumber, loggedMinutes, recomputedMinutes, ticket.ClaimedAt, ticket.CompletedAt),
			Fixable: false,
			Remedy: "either record may be the correct one — the log row is written once and never revised, " +
				"while the frontmatter can have been rewritten since by the SessionStart repairer, by " +
				"`<skill-root>/../do-work/tools/do-work-cli.sh audit-archive-timestamps --fix`, or by a crash-recovery re-stamp. Decide which describes " +
				"what actually happened before changing anything; the estimator fits its scoring table from these rows",
		})
	}
}

// calibrationRowFinding is the not-a-disagreement case: the row could not be
// reconciled at all, so no recomputed number exists to compare against. Kept as one
// category with the specific reason in the detail, because the remedy is the same
// question in every case — which record is wrong, the log or the tree.
func calibrationRowFinding(lineNumber int, reason string) VerifyFinding {
	return VerifyFinding{
		Category: verifyCategoryCalibrationRowUnreconcilable,
		Detail:   fmt.Sprintf("do-work/calibration-log.tsv line %d %s", lineNumber, reason),
		Fixable:  false,
		Remedy: "the row cannot be checked against any frontmatter — find the REQ it names, repair its stamps, " +
			"or correct the row. The estimator reads this file as its corpus, so an unreconcilable row is an " +
			"unverifiable input rather than a harmless one",
	}
}
