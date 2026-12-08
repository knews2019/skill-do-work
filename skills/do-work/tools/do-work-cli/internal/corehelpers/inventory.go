package corehelpers

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

type inventoryRow struct{ Classification, Path, Origin string }

// ProtectedInventoryRow exposes the canonical commit-action classification to
// other mutation owners without making them parse compatibility text.
type ProtectedInventoryRow struct{ Classification, Path, Origin string }

// ReadProtectedInventory returns the complete Git inventory used by the
// commit action, including X and XD secret handling.
func ReadProtectedInventory(repositoryRoot string) ([]ProtectedInventoryRow, error) {
	rows, err := readInventory(repositoryRoot)
	if err != nil {
		return nil, err
	}
	result := make([]ProtectedInventoryRow, 0, len(rows))
	for _, row := range rows {
		result = append(result, ProtectedInventoryRow(row))
	}
	return result, nil
}

// ProtectedDeclaredPaths applies the inventory to a literal Git path selection.
// Status omits clean and ignored files, so also classify the declared names.
func ProtectedDeclaredPaths(rows []ProtectedInventoryRow, declared map[string]bool) []string {
	var protected []string
	for path := range declared {
		if secretPath(path) {
			protected = append(protected, path)
		}
	}
	for _, row := range rows {
		if row.Classification != "X" && row.Classification != "XD" {
			continue
		}
		// Git also selects descendants of a literal directory pathspec.
		for candidate := row.Path; candidate != "."; candidate = filepath.ToSlash(filepath.Dir(candidate)) {
			if declared[candidate] {
				protected = append(protected, row.Path)
				break
			}
		}
	}
	return sharedprimitives.UniqueSortedStrings(protected)
}

func handleInventory(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	if len(arguments) != 0 {
		return usageResult(CommandInventory, "uncommitted-inventory accepts no options")
	}
	rows, err := readInventory(executionContext.RepositoryRoot)
	if err != nil {
		if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
			exact := "STATUS-FAILED: git status could not read the working tree\n"
			return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, ExactTextOutput: &exact, ExitCodeOverride: 2}
		}
		return usageResult(CommandInventory, err.Error())
	}
	findings := inventoryFindings(rows)
	result := successResult(nil, findings)
	if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
		var output strings.Builder
		for _, row := range rows {
			fmt.Fprintf(&output, "%s\t%s\n", row.Classification, row.Path)
		}
		exact := output.String()
		result.ExactTextOutput = &exact
	}
	if len(rows) == 0 {
		result.Outcome = resultmodel.OutcomeFindings
		result.Findings = []resultmodel.CommandFinding{helperFinding("INVENTORY-CLEAN", resultmodel.SeverityInfo, nil, "no uncommitted files", resultmodel.FixabilityAutomatic, "", nil, []string{"git", "status", "--short"})}
		if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
			exact := ""
			result.ExactTextOutput = &exact
			result.Outcome = resultmodel.OutcomeSuccess
			result.ExitCodeOverride = 1
		}
	}
	return result
}

func inventoryFindings(rows []inventoryRow) []resultmodel.CommandFinding {
	findings := make([]resultmodel.CommandFinding, 0, len(rows))
	for _, row := range rows {
		evidence := row.Classification
		if row.Origin != "" {
			evidence += " from " + row.Origin
		}
		findings = append(findings, helperFinding("INVENTORY-"+row.Classification, resultmodel.SeverityInfo, []string{row.Path}, evidence, resultmodel.FixabilityManual, "", nil, []string{"git", "status", "--short", "--", row.Path}))
	}
	return findings
}

func readInventory(repositoryRoot string) ([]inventoryRow, error) {
	output, err := gitOutput(repositoryRoot, "--no-optional-locks", "-c", "status.renames=copies", "status", "--porcelain=v1", "--untracked-files=all", "-z")
	if err != nil {
		return nil, err
	}
	return parseInventoryBytes(output)
}

func parseInventoryBytes(output []byte) ([]inventoryRow, error) {
	records := bytes.Split(output, []byte{0})
	rows := []inventoryRow{}
	hasExcluded := false
	for index := 0; index < len(records); index++ {
		record := records[index]
		if len(record) == 0 {
			continue
		}
		if len(record) < 4 {
			return nil, fmt.Errorf("short porcelain record")
		}
		status, path := string(record[:2]), string(record[3:])
		if untrackedDoWorkMetadata(status, path) {
			continue
		}
		origin := ""
		if strings.ContainsAny(status, "RC") {
			index++
			if index >= len(records) || len(records[index]) == 0 {
				return nil, fmt.Errorf("rename origin missing")
			}
			origin = string(records[index])
		}
		if strings.Contains(status, "R") && secretPath(origin) {
			rows = append(rows, inventoryRow{"XD", origin, ""})
			hasExcluded = true
		}
		classification := classifyInventory(status, path, origin)
		if classification == "X" || classification == "XD" {
			hasExcluded = true
		}
		rows = append(rows, inventoryRow{classification, path, origin})
	}
	if hasExcluded {
		for index := range rows {
			if rows[index].Classification == "A" {
				rows[index].Classification = "X"
			}
		}
	}
	return rows, nil
}

// untrackedDoWorkMetadata drops an untracked hidden file under do-work/ from
// the inventory. do-work writes no hidden files there, so such a path is
// operating-system or editor metadata (Finder's .DS_Store, an editor swapfile),
// never pipeline state. Dropping it at this one chokepoint keeps every
// consumer — finalization discovery, commit safety, the inventory command —
// from reading a stray as interrupted finalization and stopping the run.
// A secret-shaped hidden file such as .env is kept, so it is still excluded
// and still makes new additions ambiguous. An editor's hidden copy of a
// credential-named REQ is dropped anyway, because its name is the record's.
// Hidden directories are untouched: do-work/.req-reservations/NNN markers are
// queue metadata that still must be listed and committed.
func untrackedDoWorkMetadata(status, path string) bool {
	return status == "??" && strings.HasPrefix(path, "do-work/") && strings.HasPrefix(filepath.Base(path), ".") &&
		(!secretPath(path) || requestRecordEditorCopyPattern.MatchString(path))
}

func classifyInventory(status, path, origin string) string {
	classification := "M"
	// Porcelain reports the index and worktree independently. A deletion in
	// either column means the path is not a readable addition, even when the
	// other column says it was newly staged (AD). Only index-column A and ?? are
	// additions; worktree-column A is an unmerged/combined state.
	if strings.Contains(status, "D") {
		classification = "D"
	} else if status == "??" || len(status) > 0 && status[0] == 'A' {
		classification = "A"
	}
	if secretPath(path) || secretPath(origin) {
		if classification == "D" {
			return "XD"
		}
		return "X"
	}
	return classification
}

// Git porcelain reports repository-relative, slash-separated paths.
const requestRecordFolders = `^do-work/(queue|working|archive|user-requests)/([^/]+/)*`

var requestRecordPathPattern = regexp.MustCompile(requestRecordFolders + `REQ-[0-9]+-[^/]+\.md$`)

// requestRecordEditorCopyPattern matches an editor's hidden working copy of a
// request record, such as vim's .REQ-123-rotate-the-api-credential.md.swp.
var requestRecordEditorCopyPattern = regexp.MustCompile(requestRecordFolders + `\.REQ-[0-9]+-[^/]+\.md[^/]*$`)

func secretPath(path string) bool {
	if path == "" || requestRecordPathPattern.MatchString(path) {
		return false
	}
	base := strings.ToLower(filepath.Base(path))
	if strings.HasPrefix(base, ".env") || strings.HasSuffix(base, ".env") || strings.HasSuffix(base, ".pem") || strings.HasSuffix(base, ".key") || strings.HasSuffix(base, ".p12") || strings.HasSuffix(base, ".pfx") || strings.Contains(base, "credential") || strings.Contains(base, "secret") {
		return true
	}
	return false
}

func handleAssociate(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	pathsFile, parseResult := requiredPathOption(arguments, "--paths-file", CommandAssociate)
	if parseResult != nil {
		return *parseResult
	}
	file, err := os.Open(absoluteFromRoot(executionContext.RepositoryRoot, pathsFile))
	if err != nil {
		return usageResult(CommandAssociate, err.Error())
	}
	defer file.Close()
	candidates := []string{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if value := strings.TrimSpace(scanner.Text()); value != "" {
			candidates = append(candidates, value)
		}
	}
	if err := scanner.Err(); err != nil {
		return usageResult(CommandAssociate, err.Error())
	}
	if len(candidates) == 0 {
		result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeFindings, Findings: []resultmodel.CommandFinding{helperFinding("ASSOCIATION-NO-CANDIDATES", resultmodel.SeverityInfo, nil, "candidate input contains no nonblank paths", resultmodel.FixabilityAutomatic, "", nil, []string{"test", "-s", pathsFile})}}
		if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
			exact := ""
			result.ExactTextOutput = &exact
		}
		return result
	}
	if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
		if info, statErr := os.Stat(filepath.Join(executionContext.RepositoryRoot, "do-work")); statErr != nil || !info.IsDir() {
			exact := "NO-DO-WORK-DIR: nothing to associate against\n"
			return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, ExactTextOutput: &exact, ExitCodeOverride: 2}
		}
	}
	associations, unparsedSummaries, err := AssociateProjectPaths(executionContext.RepositoryRoot, candidates)
	if err != nil {
		return usageResult(CommandAssociate, err.Error())
	}
	findings := []resultmodel.CommandFinding{}
	for _, candidate := range candidates {
		id := associations[candidate]
		code := "ASSOCIATION-UNOWNED"
		severity := resultmodel.SeverityWarning
		evidence := "no active or terminal request claims this path"
		if id != "" {
			code = "ASSOCIATION-FOUND"
			severity = resultmodel.SeverityInfo
			evidence = "owned by " + id
		}
		findings = append(findings, helperFinding(code, severity, []string{candidate}, evidence, resultmodel.FixabilityManual, map[bool]string{true: "assign or quarantine the path", false: ""}[id == ""], nil, nil))
	}
	// A skipped REQ file is a warning, never a failure: in shim text mode the
	// runtime prints it to stderr after the owner rows, so the skip is announced.
	for _, unparsed := range unparsedSummaries {
		findings = append(findings, helperFinding("ASSOCIATION-SUMMARY-UNPARSED", resultmodel.SeverityWarning, []string{unparsed.RequestPath}, unparsed.ParseMessage+"; this REQ file claims no paths", resultmodel.FixabilityManual, "report the skipped REQ file", nil, nil))
	}
	result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Findings: findings}
	if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
		var output strings.Builder
		for _, candidate := range candidates {
			owner := associations[candidate]
			if owner == "" {
				owner = "-"
			}
			fmt.Fprintf(&output, "%s\t%s\n", owner, candidate)
		}
		exact := output.String()
		result.ExactTextOutput = &exact
	}
	return result
}

// UnparsedSummaryRecord names one REQ file the association walk skipped
// because its Implementation Summary did not parse. That file claims no paths.
type UnparsedSummaryRecord struct {
	RequestPath  string // repository-relative, slash-separated
	ParseMessage string
}

// AssociateProjectPaths exposes Implementation Summary ownership for project
// paths only. Shared do-work metadata is deliberately always unowned. A REQ
// file whose Implementation Summary does not parse claims no paths and is
// returned in the skipped list; one record's formatting never fails the walk.
func AssociateProjectPaths(repositoryRoot string, candidates []string) (map[string]string, []UnparsedSummaryRecord, error) {
	claims := map[string]struct {
		id        string
		completed time.Time
	}{}
	unparsedSummaries := []UnparsedSummaryRecord{}
	// A working/ REQ is in flight whatever its status says; an archive/ REQ
	// counts only on a terminal-success alias. Which case applies comes from
	// the root being walked, never from the absolute path: a checkout beneath a
	// directory named "working" must not make every archived REQ look active.
	// A slice, not a map, because walk order decides ties: on an equal
	// completed_at the claim seen first stands, so working/ is read before
	// archive/ on purpose.
	walkedRoots := []struct {
		directory string
		active    bool
	}{
		{filepath.Join(repositoryRoot, "do-work", "working"), true},
		{filepath.Join(repositoryRoot, "do-work", "archive"), false},
	}
	for _, walkedRoot := range walkedRoots {
		walkError := filepath.WalkDir(walkedRoot.directory, func(path string, entry os.DirEntry, walkErr error) error {
			if walkErr != nil {
				if os.IsNotExist(walkErr) {
					return nil
				}
				return walkErr
			}
			if entry.Type()&os.ModeSymlink != 0 {
				if entry.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.IsDir() || !strings.HasPrefix(entry.Name(), "REQ-") || !strings.HasSuffix(entry.Name(), ".md") {
				return nil
			}
			contents, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			document, err := requestmodel.ParseDocument(contents)
			if err != nil {
				return nil
			}
			record := document.TypedRecord()
			status := record.RequestStatus
			if !walkedRoot.active && !terminalSuccessStatus(status) {
				return nil
			}
			paths, found, parseErr := allBacktickedPaths(repositoryRoot, string(contents), "Implementation Summary")
			if parseErr != nil {
				relativePath, relError := filepath.Rel(repositoryRoot, path)
				if relError != nil {
					relativePath = path
				}
				unparsedSummaries = append(unparsedSummaries, UnparsedSummaryRecord{RequestPath: filepath.ToSlash(relativePath), ParseMessage: parseErr.Error()})
				return nil
			}
			if !found {
				return nil
			}
			completed, _ := requestmodel.ParseTimestamp(record.CompletedAt)
			for _, claimed := range paths {
				// Shared lifecycle state requires semantic ownership. It must not
				// inherit this generic latest-completion tie-break merely because
				// an Implementation Summary happened to name it.
				if claimed == "do-work" || strings.HasPrefix(claimed, "do-work/") {
					continue
				}
				current, exists := claims[claimed]
				if !exists || completed.After(current.completed) {
					claims[claimed] = struct {
						id        string
						completed time.Time
					}{record.RequestID, completed}
				}
			}
			return nil
		})
		if walkError != nil {
			return nil, nil, walkError
		}
	}
	output := map[string]string{}
	for _, candidate := range candidates {
		output[candidate] = claims[candidate].id
	}
	return output, unparsedSummaries, nil
}

func terminalSuccessStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "completed", "completed-with-issues", "complete", "done", "finished", "closed":
		return true
	default:
		return false
	}
}

func handleProtectedInventory(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	if len(arguments) == 0 {
		return usageResult(CommandProtectedInventory, "start or associate is required")
	}
	mode := arguments[0]
	quarantineName := "do-work-commit-secret-quarantine"
	dryRun := false
	for index := 1; index < len(arguments); index++ {
		if arguments[index] == "--dry-run" {
			dryRun = true
		} else if arguments[index] == "--quarantine-name" || strings.HasPrefix(arguments[index], "--quarantine-name=") {
			value, err := optionValue(arguments, &index, "--quarantine-name")
			if err != nil {
				return usageResult(CommandProtectedInventory, err.Error())
			}
			if strings.ContainsAny(value, "/\\\n\r") {
				return usageResult(CommandProtectedInventory, "invalid quarantine name")
			}
			quarantineName = value
		} else {
			return usageResult(CommandProtectedInventory, "unknown option "+arguments[index])
		}
	}
	if mode != "start" && mode != "associate" {
		return usageResult(CommandProtectedInventory, "mode must be start or associate")
	}
	gitPath, err := gitOutput(executionContext.RepositoryRoot, "rev-parse", "--git-path", quarantineName)
	if err != nil {
		return usageResult(CommandProtectedInventory, err.Error())
	}
	quarantinePath := strings.TrimSpace(string(gitPath))
	if !filepath.IsAbs(quarantinePath) {
		quarantinePath = filepath.Join(executionContext.RepositoryRoot, quarantinePath)
	}
	rows, err := readInventory(executionContext.RepositoryRoot)
	if err != nil {
		return usageResult(CommandProtectedInventory, err.Error())
	}
	if len(rows) == 0 {
		changes := []resultmodel.RecordedChange{}
		if mode == "start" {
			if _, statError := os.Lstat(quarantinePath); statError == nil {
				changes = append(changes, resultmodel.RecordedChange{Path: quarantinePath, Kind: "deleted", Detail: map[bool]string{true: "would remove stale clean-run quarantine", false: "removed stale clean-run quarantine"}[dryRun]})
				if !dryRun {
					_ = os.Remove(quarantinePath)
				}
			}
		}
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFindings, Changes: changes, Findings: []resultmodel.CommandFinding{helperFinding("INVENTORY-CLEAN", resultmodel.SeverityInfo, nil, "no uncommitted files", resultmodel.FixabilityAutomatic, "", nil, []string{"git", "status", "--short"})}}
	}
	protected := []string{}
	candidates := []string{}
	for _, row := range rows {
		if row.Classification == "X" {
			protected = append(protected, row.Path)
		} else {
			candidates = append(candidates, row.Path)
		}
	}
	if mode == "start" {
		if !dryRun {
			if err := writePrivateAtomic(quarantinePath, newlineList(protected), 0o600); err != nil {
				return usageResult(CommandProtectedInventory, err.Error())
			}
		}
		detail := fmt.Sprintf("recorded %d X-classified protected paths", len(protected))
		if dryRun {
			detail = fmt.Sprintf("would record %d X-classified protected paths", len(protected))
		}
		result := resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Changes: []resultmodel.RecordedChange{{Path: quarantinePath, Kind: "git-private", Detail: detail}}, Findings: inventoryFindings(rows)}
		if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
			var output strings.Builder
			for _, row := range rows {
				fmt.Fprintf(&output, "%s\t%s\n", row.Classification, row.Path)
			}
			exact := output.String()
			result.ExactTextOutput = &exact
		}
		return result
	}
	quarantineInfo, statError := os.Lstat(quarantinePath)
	if statError != nil || !quarantineInfo.Mode().IsRegular() {
		return usageResult(CommandProtectedInventory, "protected inventory has not been started with a regular Git-private quarantine file")
	}
	existing, readError := os.ReadFile(quarantinePath)
	if readError != nil {
		return usageResult(CommandProtectedInventory, readError.Error())
	}
	union := sharedprimitives.UniqueSortedStrings(append(nonblankLines(existing), protected...))
	if !dryRun {
		if err := writePrivateAtomic(quarantinePath, newlineList(union), 0o600); err != nil {
			return usageResult(CommandProtectedInventory, err.Error())
		}
	}
	quarantined := stringSet(union)
	candidateFile, err := os.CreateTemp("", "do-work-associate-*.txt")
	if err != nil {
		return usageResult(CommandProtectedInventory, err.Error())
	}
	candidatePath := candidateFile.Name()
	defer os.Remove(candidatePath)
	for _, path := range candidates {
		if !quarantined[path] {
			fmt.Fprintln(candidateFile, path)
		}
	}
	_ = candidateFile.Close()
	result := handleAssociate(executionContext, []string{"--paths-file", candidatePath})
	detail := fmt.Sprintf("persisted %d protected paths before association", len(union))
	if dryRun {
		detail = fmt.Sprintf("would persist %d protected paths before association", len(union))
	}
	result.Changes = append([]resultmodel.RecordedChange{{Path: quarantinePath, Kind: "git-private", Detail: detail}}, result.Changes...)
	if os.Getenv("DO_WORK_COMPATIBILITY_SHIM") == "1" {
		if result.Outcome == resultmodel.OutcomeSuccess {
			var output strings.Builder
			for _, finding := range result.Findings {
				if finding.Code != "ASSOCIATION-FOUND" || len(finding.AffectedPaths) == 0 || len(finding.Evidence) == 0 {
					continue
				}
				owner := strings.TrimPrefix(finding.Evidence[0], "owned by ")
				fmt.Fprintf(&output, "%s\t%s\n", owner, finding.AffectedPaths[0])
			}
			exact := output.String()
			result.ExactTextOutput = &exact
		}
	}
	return result
}

func newlineList(values []string) []byte {
	values = sharedprimitives.UniqueSortedStrings(values)
	if len(values) == 0 {
		return nil
	}
	return []byte(strings.Join(values, "\n") + "\n")
}
