package cleanup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/markdownlinks"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/schemanormalization"
)

// retiredListPath is the lookup list every retire run appends to.
const retiredListPath = "do-work/archive/retired.md"

// retiredListHeader starts a new list. No line starts with "- REQ-" or "- UR-", so the
// header never parses as a record (REQ-777 D-01).
const retiredListHeader = "# Retired requests\n\n" +
	"Each line names a work item file that `do-work retire` removed; Git keeps it at the commit in the heading above the line.\n" +
	"Print one with `do-work-cli --format text show <id>`.\n"

var retireUserRequestFolderPattern = regexp.MustCompile(`^UR-[0-9]+$`)
var retireSourceAttributePattern = regexp.MustCompile(`src\s*=\s*(?:"([^"]*)"|'([^']*)')`)

// retireDryRunArgv is the read-only next step every plan finding offers. The deleting call is
// named only in the RETIRE-PLAN stop reason (lesson family destructive-next-argv).
var retireDryRunArgv = []string{"do-work-cli", "--format", "json", "retire", "--dry-run"}

// retireCandidate is one UR folder directly under do-work/archive/ or do-work/archive/hold/.
type retireCandidate struct {
	userRequestID string
	folderPath    string // repo-relative, no trailing slash
	inHoldFolder  bool
	title         string
	members       []*repositorymodel.RequestFile
	inventory     []string // every tracked file the run deletes, sorted
	newestDone    time.Time
	areaNames     []string
	holds         map[string]*resultmodel.CommandFinding
}

// retirePlan is everything one retire run reads, decided before any change. The apply step
// compares a fresh plan with this one immediately before it mutates (D-11).
type retirePlan struct {
	now              time.Time
	olderThanDays    int
	repositoryRoot   string
	batchCommit      string
	candidates       []*retireCandidate
	eligible         []*retireCandidate
	retiredExisted   bool
	retiredKeys      []string // ids already listed, as RetiredRecords.IDKeys
	retiredAfter     []byte
	deletePaths      []string
	documentRewrites map[string][]byte
	documentPaths    []string
	blobPrefix       string // first-party blob-URL prefix from the origin remote, or ""
}

// buildRetirePlan reads the snapshot, the area map and Git, and plans without writing.
// A non-nil refusal means nothing can be planned safely.
func buildRetirePlan(ctx context.Context, repositoryRoot string, now time.Time, olderThanDays int) (*retirePlan, *resultmodel.CommandFinding) {
	snapshot, discoveryError := repositorymodel.DiscoverRepository(repositoryRoot)
	if discoveryError != nil {
		return nil, retireRefusal("RETIRE-DISCOVERY-FAILED", nil, discoveryError.Error())
	}
	if unreadable := retireUnreadableInputs(snapshot); len(unreadable) > 0 {
		refusal := retireRefusal("RETIRE-INPUT-UNREADABLE", nil, unreadable...)
		refusal.AutomationStopReason = "a record retire cannot read could be a hidden member, so nothing is planned; fix each listed warning (do-work-cli doctor shows the same set)"
		return nil, refusal
	}
	areaMap, areaRefusal := readRetireAreaMap(snapshot.RepositoryRoot)
	if areaRefusal != nil {
		return nil, areaRefusal
	}
	gitState, gitError := readRetireGitState(ctx, snapshot.RepositoryRoot)
	if gitError != nil {
		return nil, retireRefusal("RETIRE-REFERENCE-SCAN-FAILED", nil, gitError.Error())
	}
	candidates, listError := listRetireCandidates(snapshot.RepositoryRoot)
	if listError != nil {
		return nil, retireRefusal("RETIRE-DISCOVERY-FAILED", nil, listError.Error())
	}
	plan := &retirePlan{repositoryRoot: snapshot.RepositoryRoot, batchCommit: gitState.head, candidates: candidates,
		retiredKeys: snapshot.Retired.IDKeys(), documentRewrites: map[string][]byte{},
		blobPrefix: markdownlinks.BlobPrefixFromOrigin(ctx, snapshot.RepositoryRoot)}
	cutoff := now.UTC().AddDate(0, 0, -olderThanDays)
	archived := []*retireCandidate{}
	for _, candidate := range candidates {
		if candidate.inHoldFolder {
			candidate.hold("RETIRE-HELD-IN-HOLD-FOLDER", nil, []string{candidate.folderPath + "/"}, "the UR folder is under do-work/archive/hold/; retire reports it and never touches it")
			continue
		}
		evaluateRetireCandidate(snapshot, areaMap, gitState, candidate, cutoff)
		archived = append(archived, candidate)
	}
	references, scanError := scanRetireReferences(snapshot.RepositoryRoot, plan.blobPrefix, gitState.trackedPaths, archived)
	if scanError != nil {
		return nil, retireRefusal("RETIRE-REFERENCE-SCAN-FAILED", nil, scanError.Error())
	}
	for _, candidate := range archived {
		if len(candidate.holds) == 0 {
			plan.eligible = append(plan.eligible, candidate)
		}
	}
	plan.now, plan.olderThanDays = now, olderThanDays
	if len(plan.eligible) == 0 {
		return plan, nil
	}
	if planError := plan.planChanges(references); planError != nil {
		return nil, retireRefusal("RETIRE-INPUT-UNREADABLE", nil, planError.Error())
	}
	if indexRefusal := plan.planLessonsIndexRefresh(); indexRefusal != nil {
		return nil, indexRefusal
	}
	return plan, nil
}

// planLessonsIndexRefresh adds the lessons-index Tokens refresh of the rewritten satellites to
// the planned documents, through the helper the lifecycle moves use, so the index change gets
// the same plan check, transaction target, rollback and commit as every rewritten document.
func (plan *retirePlan) planLessonsIndexRefresh() *resultmodel.CommandFinding {
	if len(plan.documentPaths) == 0 {
		return nil
	}
	rewrites := make([]markdownlinks.DocumentRewrite, 0, len(plan.documentPaths))
	for _, documentPath := range plan.documentPaths {
		rewrites = append(rewrites, markdownlinks.DocumentRewrite{Path: documentPath, Bytes: plan.documentRewrites[documentPath]})
	}
	indexRewrite, refusal := markdownlinks.RefreshLessonsIndexTokens(plan.repositoryRoot, rewrites)
	if refusal != nil {
		finding := retireRefusal("RETIRE-LESSONS-INDEX-BLOCKED", nil, refusal.Reason)
		finding.AffectedPaths = refusal.Paths
		return finding
	}
	if indexRewrite != nil {
		plan.documentRewrites[markdownlinks.LessonsIndexPath] = indexRewrite.Bytes
		plan.documentPaths = append(plan.documentPaths, markdownlinks.LessonsIndexPath)
		sort.Strings(plan.documentPaths)
	}
	return nil
}

func retireRefusal(code string, nextArgv []string, evidence ...string) *resultmodel.CommandFinding {
	if nextArgv == nil {
		nextArgv = []string{"git", "status", "--short"}
	}
	return &resultmodel.CommandFinding{Code: code, Severity: resultmodel.SeverityError, Evidence: evidence,
		Fixability: resultmodel.FixabilityManual, AutomationStopReason: "retire cannot plan safely; nothing was changed",
		NextArgv: nextArgv, VerificationArgv: retireDryRunArgv}
}

func retireUnreadableInputs(snapshot *repositorymodel.RepositorySnapshot) []string {
	unreadable := append([]string(nil), snapshot.WarningMessages...)
	if len(unreadable) == 0 {
		for _, damaged := range snapshot.DamagedRecords {
			unreadable = append(unreadable, "damaged record "+damaged.RelativePath+": "+damaged.ParseFailure)
		}
		if snapshot.RetiredReadError != "" {
			unreadable = append(unreadable, "retired list: "+snapshot.RetiredReadError)
		}
	}
	return unreadable
}

// readRetireAreaMap reads docs/product-requirements/areas.md as a regular file under the
// repository root and parses it with the one shared parser (D-02).
func readRetireAreaMap(repositoryRoot string) (repositorymodel.AreaMap, *resultmodel.CommandFinding) {
	invalid := func(reason string) (repositorymodel.AreaMap, *resultmodel.CommandFinding) {
		return repositorymodel.AreaMap{}, retireRefusal("RETIRE-AREA-MAP-INVALID", nil, repositorymodel.AreaMapRelativePath+": "+reason)
	}
	root, rootError := os.OpenRoot(repositoryRoot)
	if rootError != nil {
		return invalid(rootError.Error())
	}
	defer root.Close()
	mapPath := filepath.FromSlash(repositorymodel.AreaMapRelativePath)
	info, statError := root.Lstat(mapPath)
	if errors.Is(statError, fs.ErrNotExist) {
		refusal := retireRefusal("RETIRE-AREA-MAP-MISSING", []string{"do-work-cli", "--format", "json", "baseline-areas"},
			repositorymodel.AreaMapRelativePath+" does not exist")
		refusal.AutomationStopReason = "retire removes only URs whose areas the baseline covers; write the area map with the do-work-knowledge baseline action first"
		return repositorymodel.AreaMap{}, refusal
	}
	if statError != nil {
		return invalid(statError.Error())
	}
	if !info.Mode().IsRegular() {
		return invalid("not a regular file")
	}
	file, openError := root.Open(mapPath)
	if openError != nil {
		return invalid(openError.Error())
	}
	defer file.Close()
	text, readError := io.ReadAll(file)
	if readError != nil {
		return invalid(readError.Error())
	}
	areaMap, parseError := repositorymodel.ParseAreaMap(string(text))
	if parseError != nil {
		return invalid(parseError.Error())
	}
	return areaMap, nil
}

type retireGitState struct {
	repositoryRoot string
	head           string
	trackedPaths   map[string]bool // the index, from git ls-files
	headPaths      map[string]bool // HEAD's tree under do-work/archive
	dirtyPaths     []string        // the shared dirt reader's answer
}

func readRetireGitState(ctx context.Context, repositoryRoot string) (retireGitState, error) {
	state := retireGitState{repositoryRoot: repositoryRoot}
	topLevel, err := cleanupGit(ctx, repositoryRoot, "rev-parse", "--show-toplevel")
	if err != nil {
		return state, err
	}
	resolvedTop, topError := filepath.EvalSymlinks(strings.TrimSpace(topLevel))
	resolvedRoot, rootError := filepath.EvalSymlinks(repositoryRoot)
	if topError != nil || rootError != nil || resolvedTop != resolvedRoot {
		return state, fmt.Errorf("the repository root %s is not the Git top level %s", repositoryRoot, strings.TrimSpace(topLevel))
	}
	head, err := cleanupGit(ctx, repositoryRoot, "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return state, err
	}
	state.head = strings.TrimSpace(head)
	tracked, err := cleanupGit(ctx, repositoryRoot, "ls-files", "-z")
	if err != nil {
		return state, err
	}
	state.trackedPaths = map[string]bool{}
	for _, trackedPath := range splitZero(tracked) {
		state.trackedPaths[trackedPath] = true
	}
	inHead, err := cleanupGit(ctx, repositoryRoot, "ls-tree", "-r", "-z", "--name-only", state.head, "--", "do-work/archive")
	if err != nil {
		return state, err
	}
	state.headPaths = map[string]bool{}
	for _, headPath := range splitZero(inHead) {
		state.headPaths[headPath] = true
	}
	state.dirtyPaths, _, err = worktreeDirtyPaths(ctx, repositoryRoot, nil)
	return state, err
}

func listRetireCandidates(repositoryRoot string) ([]*retireCandidate, error) {
	candidates := []*retireCandidate{}
	for _, parent := range []struct {
		folder string
		hold   bool
	}{{"do-work/archive", false}, {"do-work/archive/hold", true}} {
		entries, err := os.ReadDir(filepath.Join(repositoryRoot, filepath.FromSlash(parent.folder)))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() && retireUserRequestFolderPattern.MatchString(entry.Name()) {
				candidates = append(candidates, &retireCandidate{userRequestID: entry.Name(), folderPath: parent.folder + "/" + entry.Name(),
					inHoldFolder: parent.hold, holds: map[string]*resultmodel.CommandFinding{}})
			}
		}
	}
	sort.SliceStable(candidates, func(left, right int) bool {
		return retireIDLess(candidates[left].userRequestID, candidates[right].userRequestID)
	})
	return candidates, nil
}

// hold adds one reason to the candidate; a second cause with the same code joins its finding.
func (candidate *retireCandidate) hold(code string, ids, paths []string, evidence string) {
	finding, exists := candidate.holds[code]
	if !exists {
		finding = &resultmodel.CommandFinding{Code: code, Severity: resultmodel.SeverityInfo, AffectedIDs: []string{candidate.userRequestID},
			AffectedPaths: []string{}, Fixability: resultmodel.FixabilityManual,
			AutomationStopReason: "retire holds this UR until the reason is gone", NextArgv: retireDryRunArgv, VerificationArgv: retireDryRunArgv}
		candidate.holds[code] = finding
	}
	for _, id := range ids {
		if !slices.Contains(finding.AffectedIDs, id) {
			finding.AffectedIDs = append(finding.AffectedIDs, id)
		}
	}
	for _, affectedPath := range paths {
		if !slices.Contains(finding.AffectedPaths, affectedPath) {
			finding.AffectedPaths = append(finding.AffectedPaths, affectedPath)
		}
	}
	finding.Evidence = append(finding.Evidence, evidence)
}

func retireRequestID(requestFile *repositorymodel.RequestFile) string {
	if requestFile.TypedRecord.RequestID != "" {
		return requestFile.TypedRecord.RequestID
	}
	return requestFile.FilenameID
}

// retireIDNumber reads the number of a REQ-<n> or UR-<n> id; ok is false for anything else.
func retireIDNumber(id string) (kind string, number int, ok bool) {
	kind, digits, found := strings.Cut(strings.TrimSpace(id), "-")
	if !found || (kind != "REQ" && kind != "UR") || digits == "" || strings.Trim(digits, "0123456789") != "" {
		return "", 0, false
	}
	number, err := strconv.Atoi(digits)
	return kind, number, err == nil
}

func retireSameID(leftID, rightID string) bool {
	leftKind, leftNumber, leftOK := retireIDNumber(leftID)
	rightKind, rightNumber, rightOK := retireIDNumber(rightID)
	return leftOK && rightOK && leftKind == rightKind && leftNumber == rightNumber
}

func retireIDLess(leftID, rightID string) bool {
	_, leftNumber, leftOK := retireIDNumber(leftID)
	_, rightNumber, rightOK := retireIDNumber(rightID)
	if leftOK && rightOK && leftNumber != rightNumber {
		return leftNumber < rightNumber
	}
	return leftID < rightID
}

// evaluateRetireCandidate applies every D-03 hold reason except the reference scan.
func evaluateRetireCandidate(snapshot *repositorymodel.RepositorySnapshot, areaMap repositorymodel.AreaMap, gitState retireGitState, candidate *retireCandidate, cutoff time.Time) {
	userRequestID, folderPath := candidate.userRequestID, candidate.folderPath
	snapshotFolder := strings.TrimPrefix(folderPath, "do-work/") + "/"
	var inputFile *repositorymodel.UserRequestFile
	for _, userRequest := range snapshot.UserRequestFiles {
		inputFolderName := path.Base(path.Dir(userRequest.RelativePath))
		if userRequest.RelativePath == snapshotFolder+"input.md" {
			inputFile = userRequest
			continue
		}
		if inputFolderName == userRequestID || retireSameID(userRequest.TypedRecord.RequestID, userRequestID) {
			candidate.hold("RETIRE-HELD-UR-RECORD", nil, []string{"do-work/" + userRequest.RelativePath}, "another input.md has the same UR id: do-work/"+userRequest.RelativePath)
		}
	}
	switch {
	case inputFile == nil:
		candidate.hold("RETIRE-HELD-UR-RECORD", nil, []string{folderPath + "/"}, "the folder has no input.md")
	case inputFile.ParsedDocument == nil:
		candidate.hold("RETIRE-HELD-UR-RECORD", nil, []string{folderPath + "/input.md"}, "input.md cannot be parsed: "+inputFile.ParseFailure)
	case inputFile.TypedRecord.RequestID != "" && inputFile.TypedRecord.RequestID != userRequestID:
		candidate.hold("RETIRE-HELD-UR-RECORD", nil, []string{folderPath + "/input.md"}, "input.md names "+inputFile.TypedRecord.RequestID+", not the folder's "+userRequestID)
	default:
		candidate.title = inputFile.TypedRecord.RequestTitle
	}
	if snapshot.Retired.HasID(userRequestID) {
		candidate.hold("RETIRE-HELD-ALREADY-RETIRED", nil, []string{retiredListPath}, retiredListPath+" already lists "+userRequestID)
	}

	collidingIDs := map[string]bool{}
	for _, collision := range snapshot.CollisionEntries {
		collidingIDs[collision.RequestID] = true
	}
	for _, requestFile := range snapshot.RequestFiles {
		inFolder := strings.HasPrefix(requestFile.RelativePath, snapshotFolder)
		if inFolder || retireSameID(requestFile.TypedRecord.UserRequestID, userRequestID) {
			candidate.members = append(candidate.members, requestFile)
		}
	}
	if len(candidate.members) == 0 {
		candidate.hold("RETIRE-HELD-NO-COMPLETION-TIME", nil, nil, "no REQ names "+userRequestID+", so the UR has no finish time")
	}
	loosePaths := []string{}
	for _, member := range candidate.members {
		memberID, memberPath := retireRequestID(member), "do-work/"+member.RelativePath
		record := member.TypedRecord
		inFolder := strings.HasPrefix(member.RelativePath, snapshotFolder)
		switch {
		case inFolder && !retireSameID(record.UserRequestID, userRequestID):
			named := record.UserRequestID
			if named == "" {
				named = "no UR"
			}
			candidate.hold("RETIRE-HELD-MEMBER-ELSEWHERE", []string{memberID}, []string{memberPath}, memberID+" sits in the folder but names "+named)
		case inFolder:
		case member.TreeSection != "archive" || strings.HasPrefix(member.RelativePath, "archive/hold/"):
			candidate.hold("RETIRE-HELD-MEMBER-NOT-ARCHIVED", []string{memberID}, []string{memberPath}, memberID+" is not archived: "+memberPath)
		case strings.Count(member.RelativePath, "/") == 1:
			loosePaths = append(loosePaths, memberPath)
		default:
			candidate.hold("RETIRE-HELD-MEMBER-ELSEWHERE", []string{memberID}, []string{memberPath}, memberID+" sits in another archive folder: "+memberPath)
		}
		if !schemanormalization.IsTerminalResolved(record.RequestStatus) {
			candidate.hold("RETIRE-HELD-MEMBER-OPEN", []string{memberID}, []string{memberPath}, memberID+" has status "+record.OriginalStatus)
		}
		if _, number, ok := retireIDNumber(memberID); ok && collidingIDs[fmt.Sprintf("REQ-%03d", number)] {
			candidate.hold("RETIRE-HELD-ID-COLLISION", []string{memberID}, []string{memberPath}, "more than one file claims "+memberID)
		}
		if snapshot.Retired.HasID(memberID) {
			candidate.hold("RETIRE-HELD-ALREADY-RETIRED", []string{memberID}, []string{retiredListPath}, retiredListPath+" already lists "+memberID)
		}
		if completedAt, parseError := requestmodel.ParseTimestamp(record.CompletedAt); parseError != nil {
			candidate.hold("RETIRE-HELD-NO-COMPLETION-TIME", []string{memberID}, []string{memberPath}, memberID+" has no readable completed_at")
		} else if completedAt.After(candidate.newestDone) {
			candidate.newestDone = completedAt
		}
		areaNames, mapped := areaMap.AreasForRequest(memberID, record.FieldEvidenceByName["prime_files"].ListValues)
		if !mapped {
			candidate.hold("RETIRE-HELD-UNMAPPED", []string{memberID}, []string{memberPath},
				memberID+" is unmapped: list each prime_files value in a row of "+repositorymodel.AreaMapRelativePath+", or assign "+memberID+" in its request table")
		}
		for _, areaName := range areaNames {
			if !slices.Contains(candidate.areaNames, areaName) {
				candidate.areaNames = append(candidate.areaNames, areaName)
			}
			if areaMap.AreaState(areaName) != "covered" {
				candidate.hold("RETIRE-HELD-NOT-COVERED", []string{memberID}, []string{memberPath}, memberID+" maps to area "+areaName+", which is not covered")
			}
		}
		if schemanormalization.NormalizeField("status", record.RequestStatus).ResolvedValue == "cancelled" {
			for _, dependent := range snapshot.RequestFiles {
				if dependent.TreeSection != "queue" && dependent.TreeSection != "working" {
					continue
				}
				if slices.ContainsFunc(dependent.TypedRecord.DependsOn, func(dependency string) bool { return retireSameID(dependency, memberID) }) {
					candidate.hold("RETIRE-HELD-CANCELLED-DEPENDENCY", []string{memberID, retireRequestID(dependent)}, []string{"do-work/" + dependent.RelativePath},
						"cancelled "+memberID+" is in the depends_on of "+retireRequestID(dependent))
				}
			}
		}
		if record.AddendumTo != "" {
			for _, original := range snapshot.RequestFiles {
				if retireSameID(retireRequestID(original), record.AddendumTo) && schemanormalization.NormalizeField("status", original.TypedRecord.RequestStatus).ResolvedValue == "failed" {
					candidate.hold("RETIRE-HELD-FAILED-ORIGINAL", []string{memberID, retireRequestID(original)}, []string{"do-work/" + original.RelativePath},
						memberID+" follows up failed "+retireRequestID(original)+"; retire it together with its original once the original is resolved")
				}
			}
		}
	}
	slices.Sort(candidate.areaNames)
	if !candidate.newestDone.IsZero() && !candidate.newestDone.Before(cutoff) {
		candidate.hold("RETIRE-HELD-TOO-RECENT", nil, nil, "newest completed_at "+candidate.newestDone.UTC().Format(time.RFC3339)+" is not older than "+cutoff.Format(time.RFC3339))
	}
	holdUncommittedCandidate(gitState, candidate, loosePaths)
}

// holdUncommittedCandidate builds the file inventory from git ls-files and holds the UR when
// any of its paths is not exactly what HEAD tracks: dirty by the shared dirt reader, on disk
// but unlisted (ignored files), or missing from the batch commit.
func holdUncommittedCandidate(gitState retireGitState, candidate *retireCandidate, loosePaths []string) {
	folderPrefix := candidate.folderPath + "/"
	for trackedPath := range gitState.trackedPaths {
		if strings.HasPrefix(trackedPath, folderPrefix) {
			candidate.inventory = append(candidate.inventory, trackedPath)
		}
	}
	for _, loosePath := range loosePaths {
		if !gitState.trackedPaths[loosePath] {
			candidate.hold("RETIRE-HELD-UNCOMMITTED", nil, []string{loosePath}, loosePath+" is not tracked")
			continue
		}
		candidate.inventory = append(candidate.inventory, loosePath)
	}
	sort.Strings(candidate.inventory)
	for _, dirtyPath := range gitState.dirtyPaths {
		if strings.HasPrefix(dirtyPath, folderPrefix) || slices.Contains(loosePaths, dirtyPath) {
			candidate.hold("RETIRE-HELD-UNCOMMITTED", nil, []string{dirtyPath}, dirtyPath+" differs from HEAD")
		}
	}
	for _, inventoryPath := range candidate.inventory {
		if !gitState.headPaths[inventoryPath] {
			candidate.hold("RETIRE-HELD-UNCOMMITTED", nil, []string{inventoryPath}, inventoryPath+" is not in HEAD")
		}
	}
	repositoryRoot := gitState.repositoryRoot
	walkError := filepath.WalkDir(filepath.Join(repositoryRoot, filepath.FromSlash(candidate.folderPath)), func(walkedPath string, entry fs.DirEntry, entryError error) error {
		if entryError != nil {
			return entryError
		}
		if entry.IsDir() {
			return nil
		}
		relativePath := repoRelative(repositoryRoot, walkedPath)
		if !gitState.trackedPaths[relativePath] {
			candidate.hold("RETIRE-HELD-UNCOMMITTED", nil, []string{relativePath}, relativePath+" is on disk but Git does not track it (untracked or ignored)")
		}
		return nil
	})
	if walkError != nil {
		candidate.hold("RETIRE-HELD-UNCOMMITTED", nil, []string{folderPrefix}, "cannot walk the folder: "+walkError.Error())
	}
}

// retireMarkdownReference is one link target or src value in a tracked Markdown file outside
// do-work/, resolved to a repo-relative path; link targets resolve through markdownlinks.
type retireMarkdownReference struct {
	documentPath, resolvedPath string
	fromSourceAttribute        bool
}

// scanRetireReferences reads every tracked file outside do-work/ once (D-09). Markdown
// files yield their link targets and src values; any other file is searched as text for the
// candidate's paths (D-03 CODE-REFERENCE). It returns the Markdown bytes for the link rewrite.
func scanRetireReferences(repositoryRoot, blobPrefix string, trackedPaths map[string]bool, candidates []*retireCandidate) (map[string][]byte, error) {
	markdownContents := map[string][]byte{}
	type codePatterns struct {
		folderPattern *regexp.Regexp
		literals      []string
	}
	patterns := make([]codePatterns, len(candidates))
	for index, candidate := range candidates {
		patterns[index].folderPattern = regexp.MustCompile(regexp.QuoteMeta(candidate.folderPath) + `(?:[^0-9]|$)`)
		for _, member := range candidate.members {
			patterns[index].literals = append(patterns[index].literals, path.Base(member.RelativePath))
			if strings.Count(member.RelativePath, "/") == 1 {
				patterns[index].literals = append(patterns[index].literals, "do-work/"+member.RelativePath)
			}
		}
	}
	documentPaths := make([]string, 0, len(trackedPaths))
	for trackedPath := range trackedPaths {
		if !strings.HasPrefix(trackedPath, "do-work/") {
			documentPaths = append(documentPaths, trackedPath)
		}
	}
	sort.Strings(documentPaths)
	for _, documentPath := range documentPaths {
		absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(documentPath))
		info, statError := os.Lstat(absolutePath)
		if errors.Is(statError, fs.ErrNotExist) {
			continue // a tracked file deleted in the checkout references nothing
		}
		if statError != nil {
			return nil, statError
		}
		if !info.Mode().IsRegular() {
			continue
		}
		contents, readError := os.ReadFile(absolutePath)
		if readError != nil {
			return nil, readError
		}
		if strings.HasSuffix(strings.ToLower(documentPath), ".md") {
			markdownContents[documentPath] = contents
			references := retireMarkdownReferences(contents, documentPath, blobPrefix)
			for _, candidate := range candidates {
				holdLinkedCandidate(candidate, references)
			}
			continue
		}
		for index, candidate := range candidates {
			matched := ""
			if patterns[index].folderPattern.Match(contents) {
				matched = candidate.folderPath
			}
			for _, literal := range patterns[index].literals {
				if matched == "" && bytes.Contains(contents, []byte(literal)) {
					matched = literal
				}
			}
			if matched != "" {
				candidate.hold("RETIRE-HELD-CODE-REFERENCE", nil, []string{documentPath}, documentPath+" names "+matched)
			}
		}
	}
	return markdownContents, nil
}

func retireMarkdownReferences(contents []byte, documentPath, blobPrefix string) []retireMarkdownReference {
	references := []retireMarkdownReference{}
	// Link targets come from the rewriter's own scan, so a target the scan calls
	// rewritable is one the rewriter rewrites, blob URLs included.
	for _, link := range markdownlinks.ScanLinks(contents, documentPath, blobPrefix) {
		references = append(references, retireMarkdownReference{documentPath: documentPath, resolvedPath: link.RepositoryPath})
	}
	resolve := func(target string) {
		resolved := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(filepath.FromSlash(documentPath)), filepath.FromSlash(target))))
		references = append(references, retireMarkdownReference{documentPath: documentPath, resolvedPath: resolved, fromSourceAttribute: true})
	}
	for _, match := range retireSourceAttributePattern.FindAllSubmatch(contents, -1) {
		value := string(match[1]) + string(match[2])
		value, _, _ = strings.Cut(value, "#")
		value, _, _ = strings.Cut(value, "?")
		if value != "" {
			resolve(value)
		}
	}
	return references
}

// holdLinkedCandidate holds the UR for a link the rewriter cannot repoint: a src value into
// the UR, or a link target into the UR that is not a member REQ, the folder or its input.md.
func holdLinkedCandidate(candidate *retireCandidate, references []retireMarkdownReference) {
	rewritable := map[string]bool{candidate.folderPath: true, candidate.folderPath + "/input.md": true}
	for _, member := range candidate.members {
		rewritable["do-work/"+member.RelativePath] = true
	}
	for _, reference := range references {
		inside := reference.resolvedPath == candidate.folderPath || strings.HasPrefix(reference.resolvedPath, candidate.folderPath+"/") || rewritable[reference.resolvedPath]
		if inside && (reference.fromSourceAttribute || !rewritable[reference.resolvedPath]) {
			candidate.hold("RETIRE-HELD-ASSET-LINK", nil, []string{reference.documentPath},
				reference.documentPath+" embeds or links "+reference.resolvedPath+", which the lookup list cannot replace")
		}
	}
}

// planChanges plans the lookup lines, the deletions and the link rewrites for the eligible URs.
func (plan *retirePlan) planChanges(markdownContents map[string][]byte) error {
	lines := []string{}
	linkTargets := map[string]string{}
	for _, candidate := range plan.eligible {
		lines = append(lines, repositorymodel.FormatRetiredUserRequestLine(candidate.userRequestID, candidate.title, candidate.folderPath))
		userRequestAnchor := retiredListPath + "#" + strings.ToLower(candidate.userRequestID)
		linkTargets[candidate.folderPath] = userRequestAnchor
		linkTargets[candidate.folderPath+"/input.md"] = userRequestAnchor
		members := slices.Clone(candidate.members)
		sort.SliceStable(members, func(left, right int) bool {
			return retireIDLess(retireRequestID(members[left]), retireRequestID(members[right]))
		})
		for _, member := range members {
			memberID, memberPath := retireRequestID(member), "do-work/"+member.RelativePath
			lines = append(lines, repositorymodel.FormatRetiredRequestLine(memberID, member.TypedRecord.RequestTitle, memberPath, retireWhatSentence(member.ContentBytes)))
			linkTargets[memberPath] = retiredListPath + "#" + strings.ToLower(memberID)
		}
		plan.deletePaths = append(plan.deletePaths, candidate.inventory...)
	}
	sort.Strings(plan.deletePaths)
	before, readError := os.ReadFile(filepath.Join(plan.repositoryRoot, filepath.FromSlash(retiredListPath)))
	switch {
	case errors.Is(readError, fs.ErrNotExist):
	case readError != nil:
		return fmt.Errorf("read %s: %w", retiredListPath, readError)
	default:
		plan.retiredExisted = true
	}
	if len(bytes.TrimSpace(before)) == 0 {
		before = []byte(retiredListHeader)
	}
	after := append([]byte(nil), before...)
	if !bytes.HasSuffix(after, []byte("\n")) {
		after = append(after, '\n')
	}
	after = append(after, "\n"+repositorymodel.FormatRetiredBatchHeading(plan.batchCommit, plan.now)+"\n\n"+strings.Join(lines, "\n")+"\n"...)
	plan.retiredAfter = after
	documentPaths := make([]string, 0, len(markdownContents))
	for documentPath := range markdownContents {
		documentPaths = append(documentPaths, documentPath)
	}
	sort.Strings(documentPaths)
	for _, documentPath := range documentPaths {
		if updated, replacements := markdownlinks.RewriteTargets(markdownContents[documentPath], documentPath, linkTargets, plan.blobPrefix); replacements > 0 {
			plan.documentRewrites[documentPath] = updated
			plan.documentPaths = append(plan.documentPaths, documentPath)
		}
	}
	return nil
}

// retireWhatSentence copies the first sentence of the REQ's own "## What" section: the first
// paragraph after the first column-0 "## What" heading, each line trimmed and joined by one
// space, cut after the first ".", "!" or "?" followed by a space or the paragraph's end.
// The text is copied, never rewritten. No section or an empty one gives "".
func retireWhatSentence(contents []byte) string {
	lines := strings.Split(string(contents), "\n")
	sectionStart := -1
	for lineIndex, line := range lines {
		if strings.TrimRight(line, " \t\r") == "## What" {
			sectionStart = lineIndex + 1
			break
		}
	}
	if sectionStart < 0 {
		return ""
	}
	paragraph := []string{}
	for _, line := range lines[sectionStart:] {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" && len(paragraph) == 0 {
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			break
		}
		paragraph = append(paragraph, trimmed)
	}
	text := strings.Join(paragraph, " ")
	for index := 0; index < len(text); index++ {
		if strings.ContainsRune(".!?", rune(text[index])) && (index+1 == len(text) || text[index+1] == ' ') {
			return text[:index+1]
		}
	}
	return text
}
