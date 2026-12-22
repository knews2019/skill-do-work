package cleanup

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/gittransaction"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/schemanormalization"
)

// Stale run scratch is Pass 4's second branch, beside the exact-consumed
// sweep. A run directory under do-work/runs/ is stale when every REQ id written
// in its root manifest.md resolves to one stopped archived REQ, no queue or
// working REQ names the run or one of those ids, no checkpoint claim holds one
// of those ids, and nothing in the tree changed for 14 days. Time alone never
// qualifies a run, and every missing or unreadable input holds it. Cleanup
// reports stale runs; it deletes them only with --sweep-stale-runs.

const staleRunIdleDuration = 14 * 24 * time.Hour

var manifestRequestIDPattern = regexp.MustCompile(`\bREQ-([0-9]+)\b`)
var requestIDNumberPattern = regexp.MustCompile(`(?i)^REQ-0*([0-9]+)`)

// staleRunEntry is one lstat'ed path of a run tree, kept so the final check
// can prove the tree it deletes is the tree it planned.
type staleRunEntry struct {
	relativePath string
	isDirectory  bool
	info         fs.FileInfo
}

// StaleRunEvaluation is one run directory's stale verdict at one instant.
type StaleRunEvaluation struct {
	RunDirectory string // repository-relative, such as do-work/runs/work-2026-11-01
	EvaluatedAt  time.Time
	Eligible     bool
	ReportHeld   bool // an old or unreadable run whose hold reason is worth listing
	Reason       string
	ByteCount    int64
	inventory    []staleRunEntry
	// The run's regular files split by Git, set once every other hold reason
	// passed. Apply deletes tracked files in the Git transaction and untracked
	// files (ignored or not) after it.
	trackedFiles   []string
	untrackedFiles []string
}

// EvaluateStaleRuns judges every run directory except exact-consumed runs,
// which keep their existing sweep. Its Git reads use context.Background(), as
// every other cleanup Git call does.
func EvaluateStaleRuns(snapshot *repositorymodel.RepositorySnapshot, now time.Time) []StaleRunEvaluation {
	if snapshot == nil || snapshot.DoWorkRoot == "" {
		return nil
	}
	doWorkHandle, rootError := os.OpenRoot(snapshot.DoWorkRoot)
	if rootError != nil {
		return nil
	}
	defer doWorkHandle.Close()
	entries, readError := fs.ReadDir(doWorkHandle.FS(), "runs")
	if readError != nil {
		return nil
	}
	consumedRuns := map[string]bool{}
	for _, manifest := range snapshot.RunManifestFiles {
		if manifest.Status == "consumed" {
			consumedRuns[manifest.RunDirectory] = true
		}
	}
	var evaluations []StaleRunEvaluation
	for _, entry := range entries {
		if !entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || strings.HasPrefix(entry.Name(), ".") || consumedRuns["runs/"+entry.Name()] {
			continue
		}
		evaluations = append(evaluations, evaluateStaleRun(context.Background(), snapshot, doWorkHandle, entry.Name(), now))
	}
	return evaluations
}

func evaluateStaleRun(ctx context.Context, snapshot *repositorymodel.RepositorySnapshot, doWorkHandle *os.Root, runName string, now time.Time) StaleRunEvaluation {
	evaluation := StaleRunEvaluation{RunDirectory: "do-work/runs/" + runName, EvaluatedAt: now}
	inventory, newest, byteCount, inventoryError := inventoryRunTree(doWorkHandle, "runs/"+runName)
	evaluation.inventory, evaluation.ByteCount = inventory, byteCount
	if inventoryError != nil {
		evaluation.ReportHeld = true
		evaluation.Reason = "held: the file inventory cannot be read safely: " + inventoryError.Error()
		return evaluation
	}
	idle := now.Sub(newest)
	if idle < staleRunIdleDuration {
		evaluation.Reason = fmt.Sprintf("held: changed %s ago, within the 14-day idle window", idle.Round(time.Second))
		return evaluation
	}
	evaluation.ReportHeld = true
	requestSummary, holdReason := staleRunHoldReason(snapshot, runName, inventory)
	if holdReason != "" {
		evaluation.Reason = "held: " + holdReason
		return evaluation
	}
	// Last, because it spawns Git per tracked file: only a run that passed
	// every other check pays for it.
	var classifyReason string
	evaluation.trackedFiles, evaluation.untrackedFiles, classifyReason = classifyStaleRunFiles(ctx, snapshot.RepositoryRoot, evaluation.RunDirectory, inventory)
	if classifyReason != "" {
		evaluation.Reason = "held: " + classifyReason
		return evaluation
	}
	evaluation.Eligible = true
	evaluation.Reason = fmt.Sprintf("stale for %d days: its requests are archived (%s), and no queue, working request or checkpoint claim names them",
		int(idle/(24*time.Hour)), requestSummary)
	return evaluation
}

// inventoryRunTree lists every entry under the run root, the root included,
// and sums regular-file sizes. A symlink or special file is unsafe to delete,
// so it returns an error, but the entries read so far stay available.
func inventoryRunTree(doWorkHandle *os.Root, runRelativePath string) ([]staleRunEntry, time.Time, int64, error) {
	var inventory []staleRunEntry
	var newest time.Time
	var byteCount int64
	walkError := fs.WalkDir(doWorkHandle.FS(), runRelativePath, func(path string, entry fs.DirEntry, entryError error) error {
		if entryError != nil {
			return entryError
		}
		info, infoError := entry.Info()
		if infoError != nil {
			return infoError
		}
		if info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		if entry.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink do-work/%s", path)
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			return fmt.Errorf("special file do-work/%s", path)
		}
		if entry.Type().IsRegular() {
			byteCount += info.Size()
		}
		inventory = append(inventory, staleRunEntry{relativePath: "do-work/" + path, isDirectory: entry.IsDir(), info: info})
		return nil
	})
	return inventory, newest, byteCount, walkError
}

func unreadableClaimReason(snapshot *repositorymodel.RepositorySnapshot) string {
	if !snapshot.CheckpointExists {
		if _, statError := os.Lstat(filepath.Join(snapshot.DoWorkRoot, "CHECKPOINT.md")); !os.IsNotExist(statError) {
			return "do-work/CHECKPOINT.md exists but could not be read, so a checkpoint claim cannot be ruled out"
		}
	}
	for _, warning := range snapshot.WarningMessages {
		for _, section := range []string{"queue", "working"} {
			if strings.HasPrefix(warning, "cannot inspect "+filepath.Join(snapshot.DoWorkRoot, section)) {
				return "do-work/" + section + " could not be fully read: " + warning
			}
		}
	}
	return ""
}

// A filename and frontmatter may disagree. Count both claims, but count a
// single record only once when its two IDs agree.
func pass4RequestClaims(snapshot *repositorymodel.RepositorySnapshot) map[string][]*repositorymodel.RequestFile {
	requestsByID := map[string][]*repositorymodel.RequestFile{}
	for _, requestFile := range snapshot.RequestFiles {
		identities := map[string]bool{}
		for _, idText := range []string{requestFile.FilenameID, requestFile.TypedRecord.RequestID} {
			if requestID := normalizeRequestID(idText); requestID != "" {
				identities[requestID] = true
			}
		}
		for requestID := range identities {
			requestsByID[requestID] = append(requestsByID[requestID], requestFile)
		}
	}
	return requestsByID
}

// staleRunHoldReason returns the first reason the run must stay, or a summary
// of the requests that make it stale. The queue/working and checkpoint reads
// are independent guards: either alone holds the run.
func staleRunHoldReason(snapshot *repositorymodel.RepositorySnapshot, runName string, inventory []staleRunEntry) (string, string) {
	if reason := unreadableClaimReason(snapshot); reason != "" {
		return "", reason
	}
	var manifest *repositorymodel.RunManifestFile
	for index := range snapshot.RunManifestFiles {
		if snapshot.RunManifestFiles[index].RunDirectory == "runs/"+runName {
			manifest = &snapshot.RunManifestFiles[index]
		}
	}
	if manifest == nil {
		for _, entry := range inventory {
			if entry.relativePath == "do-work/runs/"+runName+"/manifest.md" {
				return "", "the root manifest.md could not be read"
			}
		}
		return "", "no root manifest.md, so cleanup cannot tell which requests the run served"
	}
	manifestIDs := manifestRequestIDs(manifest.ContentBytes)
	if len(manifestIDs) == 0 {
		return "", "the root manifest.md names no REQ id"
	}

	collidingIDs := map[string]bool{}
	for _, collision := range snapshot.CollisionEntries {
		collidingIDs[normalizeRequestID(collision.RequestID)] = true
	}
	requestsByID := pass4RequestClaims(snapshot)
	for _, requestFile := range snapshot.RequestFiles {
		if requestFile.TreeSection != "queue" && requestFile.TreeSection != "working" {
			continue
		}
		requestPath := "do-work/" + requestFile.RelativePath
		if requestFile.ContentBytes == nil {
			return "", requestPath + " could not be read, so it may name the run"
		}
		if containsWholeName(string(requestFile.ContentBytes), runName) {
			return "", requestPath + " (in " + requestFile.TreeSection + ") names the run"
		}
	}

	// One entry per status in first-seen order, such as "REQ-1, REQ-2 completed".
	var statusOrder []string
	idsByStatus := map[string][]string{}
	addSummary := func(requestID, status string) {
		if _, seen := idsByStatus[status]; !seen {
			statusOrder = append(statusOrder, status)
		}
		idsByStatus[status] = append(idsByStatus[status], requestID)
	}
	for _, requestID := range manifestIDs {
		files := requestsByID[requestID]
		switch {
		case collidingIDs[requestID] || len(files) > 1:
			return "", requestID + " has more than one record"
		case len(files) == 0 && snapshot.IsRetiredID(requestID):
			// A retired REQ is terminally resolved; only a live claim still holds its run.
			if claims := snapshot.CheckpointClaimsByID[requestID]; len(claims) > 0 {
				return "", fmt.Sprintf("%s has a checkpoint claim (do-work/%s line %d)", requestID, claims[0].RelativePath, claims[0].SourceLine)
			}
			addSummary(requestID, "retired")
			continue
		case len(files) == 0:
			return "", requestID + " was not found in queue, working or archive"
		}
		requestFile := files[0]
		status := requestFile.TypedRecord.RequestStatus
		switch {
		case requestFile.TreeSection == "queue" || requestFile.TreeSection == "working":
			return "", requestID + " is still in " + requestFile.TreeSection + " (do-work/" + requestFile.RelativePath + ")"
		case strings.HasPrefix(requestFile.RelativePath, "archive/hold/"):
			return "", requestID + " is held in do-work/archive/hold"
		case requestFile.ParsedDocument == nil:
			return "", requestID + " has a damaged record"
		case !schemanormalization.IsStopped(status):
			return "", requestID + " has status " + strconv.Quote(status) + ", which is not stopped"
		case len(snapshot.CheckpointClaimsByID[requestID]) > 0:
			claim := snapshot.CheckpointClaimsByID[requestID][0]
			return "", fmt.Sprintf("%s has a checkpoint claim (do-work/%s line %d)", requestID, claim.RelativePath, claim.SourceLine)
		}
		addSummary(requestID, status)
	}
	summaries := make([]string, 0, len(statusOrder))
	for _, status := range statusOrder {
		summaries = append(summaries, strings.Join(idsByStatus[status], ", ")+" "+status)
	}
	return strings.Join(summaries, "; "), ""
}

// classifyStaleRunFiles splits the run's regular files into tracked and
// untracked (ignored or not) and runs the sweep transaction's own preflight on
// the tracked part. The listing, the plan and the final revalidation all call
// it, so the listing cannot offer a run the sweep refuses at plan time. It
// returns the hold reason, or "" when the sweep accepts the run. A tracked
// file missing from disk or not a regular file fails the preflight too.
func classifyStaleRunFiles(ctx context.Context, repositoryRoot, runDirectory string, inventory []staleRunEntry) ([]string, []string, string) {
	listing, gitError := cleanupGit(ctx, repositoryRoot, "ls-files", "-z", "--", runDirectory)
	if gitError != nil {
		return nil, nil, "cannot classify the run's files with Git: " + gitError.Error()
	}
	trackedFiles := splitZero(listing)
	tracked := map[string]bool{}
	for _, path := range trackedFiles {
		tracked[path] = true
	}
	var untrackedFiles []string
	for _, entry := range inventory {
		if !entry.isDirectory && !tracked[entry.relativePath] {
			untrackedFiles = append(untrackedFiles, entry.relativePath)
		}
	}
	if len(trackedFiles) == 0 {
		return nil, untrackedFiles, ""
	}
	if preflight := gittransaction.PreflightTargets(ctx, repositoryRoot, trackedFiles, false); preflight.Failure != nil {
		return trackedFiles, untrackedFiles, "the sweep's Git preflight refuses a tracked file: " + preflight.Failure.Reason
	}
	return trackedFiles, untrackedFiles, ""
}

// manifestRequestIDs returns each distinct whole REQ-<digits> id in the
// manifest, normalized and sorted.
func manifestRequestIDs(contents []byte) []string {
	seen := map[string]bool{}
	for _, match := range manifestRequestIDPattern.FindAllString(string(contents), -1) {
		seen[normalizeRequestID(match)] = true
	}
	ids := make([]string, 0, len(seen))
	for requestID := range seen {
		ids = append(ids, requestID)
	}
	sort.Slice(ids, func(left, right int) bool { return repositorymodel.RequestIDLess(ids[left], ids[right]) })
	return ids
}

func normalizeRequestID(text string) string {
	match := requestIDNumberPattern.FindStringSubmatch(text)
	if match == nil {
		return ""
	}
	number, err := strconv.Atoi(match[1])
	if err != nil {
		return ""
	}
	return fmt.Sprintf("REQ-%03d", number)
}

// containsWholeName reports an occurrence of name not glued to another name
// character, so "run-1" does not match inside "run-10".
func containsWholeName(text, name string) bool {
	isNameCharacter := func(character byte) bool {
		return character == '-' || character == '_' || character >= '0' && character <= '9' ||
			character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z'
	}
	for offset := 0; ; {
		index := strings.Index(text[offset:], name)
		if index < 0 {
			return false
		}
		start, end := offset+index, offset+index+len(name)
		if (start == 0 || !isNameCharacter(text[start-1])) && (end == len(text) || !isNameCharacter(text[end])) {
			return true
		}
		offset = start + 1
	}
}

// AddStaleRunSweeps adds one deletion group per eligible stale run. It is
// called only when the user passed --sweep-stale-runs.
func AddStaleRunSweeps(plan *CleanupPlan, evaluations []StaleRunEvaluation) {
	for index := range evaluations {
		evaluation := &evaluations[index]
		if !evaluation.Eligible {
			continue
		}
		var operations []CleanupOperation
		for _, entry := range evaluation.inventory {
			if !entry.isDirectory {
				operations = append(operations, CleanupOperation{Kind: OperationDelete, SourcePath: entry.relativePath})
			}
		}
		plan.Groups = append(plan.Groups, OperationGroup{Code: "SWEEP-STALE-RUN-" + filepath.Base(evaluation.RunDirectory), PassNumber: 4,
			Operations: operations, StaleRun: evaluation})
	}
	sortPlan(plan)
}

// revalidateStaleRun reruns the stale predicate on a fresh discovery at the
// planned instant and proves the tree and its tracked/untracked split still
// match the plan. It returns the refusal reason, or "" when deletion may start.
func revalidateStaleRun(ctx context.Context, repositoryRoot string, planned *StaleRunEvaluation) string {
	snapshot, discoveryError := repositorymodel.DiscoverRepository(repositoryRoot)
	if discoveryError != nil {
		return "fresh discovery failed: " + discoveryError.Error()
	}
	doWorkHandle, rootError := os.OpenRoot(snapshot.DoWorkRoot)
	if rootError != nil {
		return "cannot open do-work: " + rootError.Error()
	}
	defer doWorkHandle.Close()
	runInfo, statError := doWorkHandle.Lstat(filepath.FromSlash(strings.TrimPrefix(planned.RunDirectory, "do-work/")))
	if statError != nil || !runInfo.IsDir() {
		return "the run directory is no longer a real directory"
	}
	fresh := evaluateStaleRun(ctx, snapshot, doWorkHandle, filepath.Base(planned.RunDirectory), planned.EvaluatedAt)
	if !fresh.Eligible {
		return "no longer stale: " + fresh.Reason
	}
	if difference := inventoryDifference(planned.inventory, fresh.inventory); difference != "" {
		return difference
	}
	if !slices.Equal(planned.trackedFiles, fresh.trackedFiles) {
		return "the run's tracked files changed after planning"
	}
	return ""
}

// staleRunRemainderDifference proves, immediately before a run's first
// untracked removal, that the tree is the planned inventory minus the tracked
// files the Git transaction just deleted. The full stale predicate is not
// rerun here: it would read a deleted tracked manifest.md as missing.
func staleRunRemainderDifference(repositoryHandle *os.Root, planned *StaleRunEvaluation) string {
	doWorkHandle, rootError := repositoryHandle.OpenRoot("do-work")
	if rootError != nil {
		return "cannot open do-work: " + rootError.Error()
	}
	defer doWorkHandle.Close()
	runRelativePath := strings.TrimPrefix(planned.RunDirectory, "do-work/")
	runInfo, statError := doWorkHandle.Lstat(filepath.FromSlash(runRelativePath))
	if statError != nil || !runInfo.IsDir() {
		return "the run directory is no longer a real directory"
	}
	current, _, _, inventoryError := inventoryRunTree(doWorkHandle, runRelativePath)
	if inventoryError != nil {
		return "the file inventory cannot be read safely: " + inventoryError.Error()
	}
	deleted := map[string]bool{}
	for _, path := range planned.trackedFiles {
		deleted[path] = true
	}
	var expected []staleRunEntry
	for _, entry := range planned.inventory {
		if !deleted[entry.relativePath] {
			expected = append(expected, entry)
		}
	}
	return inventoryDifference(expected, current)
}

func inventoryDifference(planned, current []staleRunEntry) string {
	plannedByPath := map[string]staleRunEntry{}
	for _, entry := range planned {
		plannedByPath[entry.relativePath] = entry
	}
	for _, entry := range current {
		before, found := plannedByPath[entry.relativePath]
		switch {
		case !found:
			return entry.relativePath + " was added after planning"
		case before.isDirectory != entry.isDirectory || !os.SameFile(before.info, entry.info):
			return entry.relativePath + " was replaced after planning"
		case !entry.isDirectory && (before.info.Size() != entry.info.Size() || !before.info.ModTime().Equal(entry.info.ModTime())):
			return entry.relativePath + " changed after planning"
		}
		delete(plannedByPath, entry.relativePath)
	}
	for path := range plannedByPath {
		return path + " is missing after planning"
	}
	return ""
}

// applyStaleRunScratch deletes the untracked part of each stale run after the
// Git transaction deleted its tracked part. Each run is checked against its
// planned remainder immediately before its first removal; a refused run keeps
// every untracked file and its directory, and the next run still runs. An
// error after a removal started stops the sweep and is returned so the caller
// reports risk. groupStates maps each group code to the truthful change label.
func applyStaleRunScratch(repositoryRoot string, groups []OperationGroup) ([]resultmodel.CommandFinding, map[string]string, error) {
	var refusals []resultmodel.CommandFinding
	groupStates := map[string]string{}
	for _, group := range groups {
		groupStates[group.Code] = "not applied"
	}
	repositoryHandle, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return nil, groupStates, rootError
	}
	defer repositoryHandle.Close()
	for _, group := range groups {
		if reason := staleRunRemainderDifference(repositoryHandle, group.StaleRun); reason != "" {
			refusal := refusedGroupFinding(group, group.StaleRun.RunDirectory, reason)
			if trackedCount := len(group.StaleRun.trackedFiles); trackedCount > 0 {
				refusal.Evidence = append(refusal.Evidence, fmt.Sprintf(
					"the Git transaction already deleted the run's %d tracked files; restore them with `git restore --source=HEAD --staged --worktree -- %s`",
					trackedCount, group.StaleRun.RunDirectory))
			}
			refusals = append(refusals, refusal)
			groupStates[group.Code] = "not applied: refused at final revalidation"
			continue
		}
		groupStates[group.Code] = "partial non-rollback stale-run deletion requires verification"
		for _, operation := range group.Operations {
			if removeError := repositoryHandle.Remove(filepath.FromSlash(operation.SourcePath)); removeError != nil {
				return refusals, groupStates, fmt.Errorf("%s: %w", group.StaleRun.RunDirectory, removeError)
			}
		}
		if removeError := removeStaleRunDirectories(repositoryHandle, group.StaleRun); removeError != nil {
			return refusals, groupStates, fmt.Errorf("%s: %w", group.StaleRun.RunDirectory, removeError)
		}
		groupStates[group.Code] = "applied non-rollback stale-run deletion"
	}
	return refusals, groupStates, nil
}

// removeTrackedStaleRunDirectories removes the empty directories a committed
// transaction left behind, including leaf directories that held no file. A
// directory that gained an entry stays. A run with untracked files is skipped:
// applyStaleRunScratch removes its directories after its last file, and keeps
// them when it refuses the run.
func removeTrackedStaleRunDirectories(repositoryRoot string, groups []OperationGroup) {
	if len(groups) == 0 {
		return
	}
	repositoryHandle, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return
	}
	defer repositoryHandle.Close()
	for _, group := range groups {
		if len(group.StaleRun.untrackedFiles) == 0 {
			_ = removeStaleRunDirectories(repositoryHandle, group.StaleRun)
		}
	}
}

// removeStaleRunDirectories removes the planned directories deepest first,
// the run root last. Remove refuses a directory that gained an entry.
func removeStaleRunDirectories(repositoryHandle *os.Root, evaluation *StaleRunEvaluation) error {
	var directories []string
	for _, entry := range evaluation.inventory {
		if entry.isDirectory {
			directories = append(directories, entry.relativePath)
		}
	}
	sort.Slice(directories, func(left, right int) bool {
		return strings.Count(directories[left], "/") > strings.Count(directories[right], "/")
	})
	for _, directory := range directories {
		if removeError := repositoryHandle.Remove(filepath.FromSlash(directory)); removeError != nil && !os.IsNotExist(removeError) {
			return removeError
		}
	}
	return nil
}

// StaleRunReports lists each stale run and, only when one exists, the hold
// reasons of its old companions. With no stale run, Pass 4 output is unchanged.
func StaleRunReports(evaluations []StaleRunEvaluation) []resultmodel.CommandFinding {
	anyEligible := false
	for _, evaluation := range evaluations {
		anyEligible = anyEligible || evaluation.Eligible
	}
	if !anyEligible {
		return nil
	}
	// Stale runs first, held runs after, so each kind renders as one group.
	var findings, heldFindings []resultmodel.CommandFinding
	for _, evaluation := range evaluations {
		finding := resultmodel.CommandFinding{Severity: resultmodel.SeverityInfo, AffectedPaths: []string{evaluation.RunDirectory},
			Evidence: []string{evaluation.Reason, "size " + FormatByteSize(evaluation.ByteCount)}, Fixability: resultmodel.FixabilityManual,
			VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"}}
		switch {
		case evaluation.Eligible:
			finding.Code = "CLEANUP-STALE-RUN"
			// next_argv is followed literally, so the deleting command is named
			// only here: the user, not an agent, decides to pass the flag.
			finding.AutomationStopReason = "the user decides: `do-work-cli cleanup --sweep-stale-runs` deletes every listed stale run, and untracked run files have no Git recovery"
		case evaluation.ReportHeld:
			finding.Code = "CLEANUP-STALE-RUN-HELD"
			finding.AutomationStopReason = "cleanup keeps this old run until the hold reason clears"
			heldFindings = append(heldFindings, finding)
			continue
		default:
			continue
		}
		findings = append(findings, finding)
	}
	return append(findings, heldFindings...)
}

// FormatByteSize renders a byte count for people: "512 B", "4.2 MB".
func FormatByteSize(byteCount int64) string {
	if byteCount < 1024 {
		return fmt.Sprintf("%d B", byteCount)
	}
	size, unit := float64(byteCount)/1024, "KB"
	for _, larger := range []string{"MB", "GB", "TB"} {
		if size < 1024 {
			break
		}
		size, unit = size/1024, larger
	}
	return fmt.Sprintf("%.1f %s", size, unit)
}
