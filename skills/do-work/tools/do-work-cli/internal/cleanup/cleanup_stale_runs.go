package cleanup

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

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
}

// EvaluateStaleRuns judges every run directory except exact-consumed runs,
// which keep their existing sweep.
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
		evaluations = append(evaluations, evaluateStaleRun(snapshot, doWorkHandle, entry.Name(), now))
	}
	return evaluations
}

func evaluateStaleRun(snapshot *repositorymodel.RepositorySnapshot, doWorkHandle *os.Root, runName string, now time.Time) StaleRunEvaluation {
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
	evaluation.Eligible = true
	evaluation.Reason = fmt.Sprintf("stale: the manifest names only stopped archived requests (%s); no queue or working request names the run or those requests; no checkpoint claim holds them; unchanged for %d days",
		requestSummary, int(idle/(24*time.Hour)))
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

// staleRunHoldReason returns the first reason the run must stay, or a summary
// of the requests that make it stale. The queue/working and checkpoint reads
// are independent guards: either alone holds the run.
func staleRunHoldReason(snapshot *repositorymodel.RepositorySnapshot, runName string, inventory []staleRunEntry) (string, string) {
	if !snapshot.CheckpointExists {
		if _, statError := os.Lstat(filepath.Join(snapshot.DoWorkRoot, "CHECKPOINT.md")); !os.IsNotExist(statError) {
			return "", "do-work/CHECKPOINT.md exists but could not be read, so a checkpoint claim cannot be ruled out"
		}
	}
	for _, warning := range snapshot.WarningMessages {
		for _, section := range []string{"queue", "working"} {
			if strings.HasPrefix(warning, "cannot inspect "+filepath.Join(snapshot.DoWorkRoot, section)) {
				return "", "do-work/" + section + " could not be fully read: " + warning
			}
		}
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

	summaries := make([]string, 0, len(manifestIDs))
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
			summaries = append(summaries, requestID+" retired")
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
		summaries = append(summaries, requestID+" "+status)
	}
	return strings.Join(summaries, ", "), ""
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
// planned instant and proves the tree still matches the planned inventory. It
// returns the refusal reason, or "" when deletion may start.
func revalidateStaleRun(ctx context.Context, repositoryRoot string, planned *StaleRunEvaluation, requireUntracked bool) string {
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
	fresh := evaluateStaleRun(snapshot, doWorkHandle, filepath.Base(planned.RunDirectory), planned.EvaluatedAt)
	if !fresh.Eligible {
		return "no longer stale: " + fresh.Reason
	}
	if difference := inventoryDifference(planned.inventory, fresh.inventory); difference != "" {
		return difference
	}
	if requireUntracked {
		trackedPaths, gitError := cleanupGit(ctx, repositoryRoot, "ls-files", "--", planned.RunDirectory)
		if gitError != nil {
			return "cannot classify the run with Git: " + gitError.Error()
		}
		if strings.TrimSpace(trackedPaths) != "" {
			return "the run gained tracked paths after planning"
		}
	}
	return ""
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

// applyStaleRunScratch deletes wholly untracked stale runs. Each group is
// revalidated immediately before its first removal; a refused group keeps
// every file and the next group still runs. An error after a removal started
// stops the sweep and is returned so the caller reports risk. groupStates maps
// each group code to the truthful change label.
func applyStaleRunScratch(ctx context.Context, repositoryRoot string, groups []OperationGroup) ([]resultmodel.CommandFinding, map[string]string, error) {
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
		if reason := revalidateStaleRun(ctx, repositoryRoot, group.StaleRun, true); reason != "" {
			refusals = append(refusals, refusedGroupFinding(group, group.StaleRun.RunDirectory, reason))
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
// directory that gained an entry stays.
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
		_ = removeStaleRunDirectories(repositoryHandle, group.StaleRun)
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
	var findings []resultmodel.CommandFinding
	for _, evaluation := range evaluations {
		finding := resultmodel.CommandFinding{Severity: resultmodel.SeverityInfo, AffectedPaths: []string{evaluation.RunDirectory},
			Evidence: []string{evaluation.Reason, fmt.Sprintf("bytes=%d", evaluation.ByteCount)}, Fixability: resultmodel.FixabilityManual,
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
		default:
			continue
		}
		findings = append(findings, finding)
	}
	return findings
}
