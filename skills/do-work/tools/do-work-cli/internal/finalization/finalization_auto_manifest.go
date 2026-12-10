package finalization

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

// autoManifestOptions are the inputs of finalize --auto-manifest. The judged
// fields (transition, terminal status, message, provenance, release manifest,
// failure fields) always come from the action; the command never invents them.
// The release part comes from one of two inputs: a hand-built --release-manifest,
// or --changelog-entry, from which the command builds the release itself.
// Writer and extra paths are mechanical overrides; --emit is required. Extra
// paths and earlier merge hashes repeat, one value per flag.
type autoManifestOptions struct {
	RequestID          string
	Transition         string
	TerminalStatus     string
	MessageFile        string
	Provenance         string
	ImplementationHash string
	ReleaseManifest    string
	ChangelogEntry     string
	FailureType        string
	FailureErrorFile   string
	Writer             string
	EmitPath           string
	ExtraPaths         []string
	EarlierMergeHashes []string
}

func parseAutoManifestArguments(arguments []string) (autoManifestOptions, error) {
	options := autoManifestOptions{}
	singleValueFlags := map[string]*string{
		"--auto-manifest": &options.RequestID, "--transition": &options.Transition, "--terminal-status": &options.TerminalStatus,
		"--message-file": &options.MessageFile, "--provenance": &options.Provenance, "--implementation-hash": &options.ImplementationHash,
		"--release-manifest": &options.ReleaseManifest, "--changelog-entry": &options.ChangelogEntry, "--failure-type": &options.FailureType, "--failure-error-file": &options.FailureErrorFile,
		"--writer": &options.Writer, "--emit": &options.EmitPath,
	}
	for index := 0; index < len(arguments); index++ {
		flag := arguments[index]
		target, known := singleValueFlags[flag]
		if flag == "--manifest" {
			return autoManifestOptions{}, fmt.Errorf("--auto-manifest and --manifest are mutually exclusive")
		}
		if !known && flag != "--extra-path" && flag != "--earlier-merge-hash" {
			return autoManifestOptions{}, fmt.Errorf("unknown finalize option %q", flag)
		}
		index++
		if index >= len(arguments) {
			return autoManifestOptions{}, fmt.Errorf("%s requires one value", flag)
		}
		if flag == "--extra-path" {
			options.ExtraPaths = append(options.ExtraPaths, arguments[index])
			continue
		}
		if flag == "--earlier-merge-hash" {
			options.EarlierMergeHashes = append(options.EarlierMergeHashes, arguments[index])
			continue
		}
		if *target != "" {
			return autoManifestOptions{}, fmt.Errorf("%s may be supplied only once", flag)
		}
		*target = arguments[index]
	}
	return options, nil
}

// judgedInputProblem names the first missing or contradictory judged input, so
// the refusal tells the action which flag to supply. Field values the manifest
// validator already checks (terminal status words, failure types, hash shape)
// are left to validateManifest.
func judgedInputProblem(options autoManifestOptions) string {
	switch {
	case !requestIDPattern.MatchString(options.RequestID):
		return "--auto-manifest requires an exact REQ-NNN id"
	case options.Transition != "complete" && options.Transition != "fail":
		return "--transition complete or --transition fail is required"
	case options.Transition == "complete" && options.TerminalStatus == "":
		return "--terminal-status is required for --transition complete"
	case options.Transition == "complete" && (options.FailureType != "" || options.FailureErrorFile != ""):
		return "--failure-type and --failure-error-file apply only to --transition fail"
	case options.Transition == "fail" && options.TerminalStatus != "":
		return "--terminal-status applies only to --transition complete"
	case options.Transition == "fail" && (options.FailureType == "" || options.FailureErrorFile == ""):
		return "--failure-type and --failure-error-file are required for --transition fail"
	case options.MessageFile == "":
		return "--message-file is required: the commit message is judged by the action"
	case options.Provenance == "":
		return "--provenance primary_commit or --provenance supplied_commit is required"
	case options.Provenance == ProvenanceSuppliedCommit && options.ImplementationHash == "":
		return "--implementation-hash is required with --provenance supplied_commit"
	case options.Transition == "fail" && options.ChangelogEntry != "":
		return "--changelog-entry applies only to --transition complete: failed work carries no release"
	case options.ReleaseManifest != "" && options.ChangelogEntry != "":
		return "--release-manifest and --changelog-entry are mutually exclusive: pass a hand-built release manifest or an entry file, not both"
	case options.EmitPath == "":
		return "--emit <path> is required: pass the emitted manifest to advance --finalization-manifest"
	}
	return ""
}

// handleAutoManifest builds the mechanical manifest fields from the working REQ,
// the live files and the finalization planner, preflights the tree before any
// write, and emits the manifest. It never finalizes: the action passes the
// emitted file to advance --finalization-manifest, whose phase gate refuses a
// REQ that has not reached finalization.
func handleAutoManifest(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	repositoryRoot := executionContext.RepositoryRoot
	options, err := parseAutoManifestArguments(arguments)
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-USAGE", err.Error())
	}
	requestID := options.RequestID
	if problem := judgedInputProblem(options); problem != "" {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", problem)
	}
	commitMessage, err := readJudgedText(repositoryRoot, options.MessageFile)
	if err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", "--message-file: "+err.Error())
	}
	failureError := ""
	if options.FailureErrorFile != "" {
		if failureError, err = readJudgedText(repositoryRoot, options.FailureErrorFile); err != nil {
			return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", "--failure-error-file: "+err.Error())
		}
	}

	// Preflight (a): the finalizer commits from an empty index, so name what is staged.
	staged, err := exec.Command("git", "-C", repositoryRoot, "diff", "--cached", "--name-only").Output()
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-PREPARE", "list staged paths: "+err.Error())
	}
	if stagedPaths := strings.FieldsFunc(string(staged), func(character rune) bool { return character == '\n' }); len(stagedPaths) > 0 {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-INDEX-NOT-EMPTY", "finalization requires an empty index; staged: "+strings.Join(stagedPaths, ", "), stagedPaths...)
	}
	// Preflight (b): a fresh manifest carries a new completed_at, so it can never
	// match the digest an unfinished journal recorded; only recovery resumes it.
	journalPath, _, err := journalLocations(repositoryRoot, requestID)
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-PREPARE", err.Error())
	}
	if _, statError := os.Lstat(journalPath); statError == nil {
		refusal := autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-JOURNAL-UNFINISHED", "an unfinished finalization journal exists for "+requestID+"; resume it with recover-finalization", journalPath)
		refusal.Findings[0].NextArgv = []string{"do-work-cli", CommandRecoverFinalization}
		return refusal
	}

	// Discovery reads request records and the checkpoint to build the draft.
	// An explicit extra path can itself name one of those records.
	if len(options.ExtraPaths) != 0 {
		if _, err := checkedManifestInventory(repositoryRoot, requestID, options.ExtraPaths); err != nil {
			return withPrepareRefusal(autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", err.Error()), err)
		}
	}
	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-PREPARE", err.Error())
	}
	requestFile, stateRefusal := requeststate.ResolveTarget(snapshot, requestID, "")
	if stateRefusal != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-REQUEST-NOT-WORKING", stateRefusal.Code+": "+stateRefusal.Reason)
	}
	requestPath := "do-work/" + requestFile.RelativePath
	if requestFile.TreeSection != "working" {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-REQUEST-NOT-WORKING", fmt.Sprintf("%s is in %s, not do-work/working/", requestID, requestFile.TreeSection), requestPath)
	}
	requestBytes, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(requestPath)))
	if err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-REQUEST-NOT-WORKING", err.Error(), requestPath)
	}
	checkpointBytes, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "CHECKPOINT.md"))
	if err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", "read do-work/CHECKPOINT.md: "+err.Error(), "do-work/CHECKPOINT.md")
	}

	// The same instant source as do-work-cli now.
	completedAt := time.Now().UTC().Truncate(time.Second).Format("2006-01-02T15:04:05Z")
	writerLabel := options.Writer
	if writerLabel == "" {
		writerLabel = requeststate.DefaultWriterLabel(snapshot.RepositoryRoot)
	}
	manifest := Manifest{
		RequestID: requestID, RequestPath: requestPath, WriterLabel: writerLabel, Transition: options.Transition,
		TerminalStatus: options.TerminalStatus, FailureError: failureError, FailureType: options.FailureType,
		CompletedAt: completedAt, ExpectedRequestSHA256: digestBytes(requestBytes), ExpectedCheckpointSHA256: digestBytes(checkpointBytes),
		CommitPaths: options.ExtraPaths, CommitMessage: commitMessage,
		ProvenanceMode: options.Provenance, ImplementationHash: options.ImplementationHash, EarlierMergeHashes: options.EarlierMergeHashes,
		ReleaseManifestPath: options.ReleaseManifest,
	}
	if options.ReleaseManifest != "" {
		manifest.ReleaseAt = completedAt
	}

	if err := validateProvenance(repositoryRoot, manifest); err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", err.Error())
	}
	// The built release folder is output of this command: a refusal after it is
	// written removes it, so a refusal leaves nothing behind.
	builtReleaseFolder, manifestEmitted := "", false
	defer func() {
		if builtReleaseFolder != "" && !manifestEmitted {
			_ = os.RemoveAll(builtReleaseFolder)
		}
	}()
	if options.ChangelogEntry != "" {
		releasePath, refusal := buildReleaseFromChangelogEntry(repositoryRoot, requestID, options.ChangelogEntry, options.EmitPath)
		if refusal != nil {
			return *refusal
		}
		builtReleaseFolder = filepath.Dir(releasePath)
		manifest.ReleaseManifestPath, manifest.ReleaseAt = releasePath, completedAt
	}
	// Preflight (c): the draft runs the shared planner core dry to learn the
	// required commit paths. Nil manifest bytes never match a journal digest.
	_, _, requiredPaths, err := prepareManifestJournal(repositoryRoot, manifest, nil, true)
	if requiredPaths == nil {
		return withPrepareRefusal(autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", err.Error()), err)
	}
	if manifest.CommitPaths, err = normalizeRepositoryPaths(append(requiredPaths, options.ExtraPaths...)); err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", "--extra-path: "+err.Error())
	}
	if err := validateManifest(repositoryRoot, manifest); err != nil {
		return autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-AUTO-INPUT", err.Error())
	}
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-PREPARE", err.Error())
	}

	if _, _, _, err := prepareManifestJournal(repositoryRoot, manifest, manifestBytes, true); err != nil {
		return withPrepareRefusal(autoManifestRefusal(repositoryRoot, requestID, "FINALIZATION-PREPARE-REFUSED", err.Error()), err)
	}
	emitPath, err := containedOrAbsolute(repositoryRoot, options.EmitPath)
	if err == nil {
		err = os.WriteFile(emitPath, manifestBytes, 0o600)
	}
	if err != nil {
		return commandFailure(repositoryRoot, CommandFinalize, "FINALIZATION-EMIT", err.Error())
	}
	manifestEmitted = true
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, RepositoryRoot: repositoryRoot, Findings: []resultmodel.CommandFinding{{
		Code: "FINALIZATION-MANIFEST-EMITTED", Severity: resultmodel.SeverityInfo, AffectedIDs: []string{requestID}, AffectedPaths: []string{emitPath},
		Evidence:   []string{"emitted " + emitPath + " after every finalize check passed without a journal", "commit_paths: " + strings.Join(manifest.CommitPaths, ", ")},
		Fixability: resultmodel.FixabilityAutomatic,
	}}}
}

var (
	changelogEntryHeading = regexp.MustCompile(`^## (\d+\.\d+\.\d+) — (.+) \((\d{4}-\d{2}-\d{2})\)$`)
	changelogVersionLine  = regexp.MustCompile(`^## \d+\.\d+\.\d+(?: .*)?$`)
)

// releaseHeadingOffsets returns the byte offset of every `## X.Y.Z` heading line.
func releaseHeadingOffsets(text string) []int {
	offsets := []int{}
	for offset, rest := 0, text; rest != ""; {
		line, after, _ := strings.Cut(rest, "\n")
		if changelogVersionLine.MatchString(strings.TrimRight(line, "\r")) {
			offsets = append(offsets, offset)
		}
		offset += len(line) + 1
		rest = after
	}
	return offsets
}

// buildReleaseFromChangelogEntry builds the release part from one changelog-entry
// file whose first line is `## X.Y.Z — Title (YYYY-MM-DD)`. The version comes from
// the live root VERSION, the mirror set from the release planner's own discovery
// (so nothing here lists a mirror), and the insertion point is the newest entry
// heading of the root CHANGELOG.md. Payloads and release.json go into a folder
// beside the emitted manifest; the dry run of the shared planner then checks the
// release exactly as it checks a hand-built one. A refusal removes only the
// folder this run created.
func buildReleaseFromChangelogEntry(repositoryRoot, requestID, entryArgument, emitArgument string) (string, *resultmodel.CommandResult) {
	refuse := func(code, reason string, paths ...string) (string, *resultmodel.CommandResult) {
		refusal := autoManifestRefusal(repositoryRoot, requestID, code, reason, paths...)
		return "", &refusal
	}
	entryPath, err := containedOrAbsolute(repositoryRoot, entryArgument)
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "--changelog-entry: "+err.Error())
	}
	entryBytes, err := os.ReadFile(entryPath)
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "--changelog-entry: "+err.Error())
	}
	entryText := strings.TrimRight(string(entryBytes), " \t\r\n")
	headingLine, _, _ := strings.Cut(entryText, "\n")
	heading := changelogEntryHeading.FindStringSubmatch(strings.TrimRight(headingLine, "\r"))
	if heading == nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "the first line of the changelog entry must be `## X.Y.Z — Title (YYYY-MM-DD)`, found: "+headingLine, entryPath)
	}
	if len(releaseHeadingOffsets(entryText)) != 1 {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "the changelog entry file must hold exactly one `## X.Y.Z` release heading, its first line", entryPath)
	}
	newVersion, entryTitle := heading[1], heading[2]

	versionBytes, err := os.ReadFile(filepath.Join(repositoryRoot, "VERSION"))
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-VERSION", "read the live VERSION: "+err.Error(), "VERSION")
	}
	oldVersion := strings.TrimSpace(string(versionBytes))
	if !isNextPatchOrMinor(oldVersion, newVersion) {
		return refuse("FINALIZATION-AUTO-RELEASE-VERSION", fmt.Sprintf("the entry heading names %s, which is not the next patch or minor after the live VERSION %s", newVersion, oldVersion), entryPath, "VERSION")
	}
	changelogPreimage, err := os.ReadFile(filepath.Join(repositoryRoot, "CHANGELOG.md"))
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "read the live CHANGELOG.md: "+err.Error(), "CHANGELOG.md")
	}
	anchorOffsets := releaseHeadingOffsets(string(changelogPreimage))
	if len(anchorOffsets) == 0 {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "CHANGELOG.md has no `## X.Y.Z` entry heading to insert the new entry above", "CHANGELOG.md")
	}
	anchorLine, _, _ := strings.Cut(string(changelogPreimage[anchorOffsets[0]:]), "\n")
	anchor := strings.TrimRight(anchorLine, "\r")
	newChangelog := string(changelogPreimage[:anchorOffsets[0]]) + entryText + "\n\n" + string(changelogPreimage[anchorOffsets[0]:])

	maintainerRoots, rootsError := publication.MaintainerReleaseRoots(repositoryRoot)
	if rootsError != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-MIRRORS", "read the declared maintainer release roots: "+rootsError.Error())
	}
	mirrors, mirrorRefusal := publication.DiscoverReleaseMirrors(repositoryRoot, oldVersion, changelogPreimage)
	if mirrorRefusal != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-MIRRORS", mirrorRefusal.Code+": "+mirrorRefusal.Reason, mirrorRefusal.Paths...)
	}
	if !slices.Contains(mirrors, "VERSION") || !slices.Contains(mirrors, "CHANGELOG.md") {
		return refuse("FINALIZATION-AUTO-RELEASE-MIRRORS", "the root VERSION and CHANGELOG.md must be tracked release files on "+oldVersion+"; discovered: "+strings.Join(mirrors, ", "))
	}

	emitPath, err := containedOrAbsolute(repositoryRoot, emitArgument)
	if err != nil {
		return refuse("FINALIZATION-AUTO-INPUT", "--emit must name a file outside the repository", emitArgument)
	}
	checkPath := emitPath
	info, err := os.Lstat(emitPath)
	switch {
	case os.IsNotExist(err):
		checkPath = filepath.Dir(emitPath)
	case err != nil:
		return refuse("FINALIZATION-AUTO-INPUT", "inspect --emit path: "+err.Error(), emitArgument)
	case info.IsDir() || info.Mode()&os.ModeSymlink != 0:
		return refuse("FINALIZATION-AUTO-INPUT", "--emit cannot name a directory or symlink", emitArgument)
	}
	resolvedEmit, err := filepath.EvalSymlinks(checkPath)
	if err != nil {
		return refuse("FINALIZATION-AUTO-INPUT", "resolve --emit path (its folder must exist): "+err.Error(), emitArgument)
	}
	resolvedRoot, err := filepath.EvalSymlinks(repositoryRoot)
	if err != nil {
		return refuse("FINALIZATION-AUTO-INPUT", "resolve repository root: "+err.Error(), emitArgument)
	}
	rootInfo, err := os.Stat(resolvedRoot)
	if err != nil {
		return refuse("FINALIZATION-AUTO-INPUT", "inspect repository root: "+err.Error(), emitArgument)
	}
	// Resolved paths can still spell the same directory with different case.
	for ancestor := resolvedEmit; ; ancestor = filepath.Dir(ancestor) {
		info, err := os.Stat(ancestor)
		if err != nil {
			return refuse("FINALIZATION-AUTO-INPUT", "inspect --emit path: "+err.Error(), emitArgument)
		}
		if os.SameFile(rootInfo, info) {
			return refuse("FINALIZATION-AUTO-INPUT", "--emit must be outside the repository when building a release from --changelog-entry", emitArgument)
		}
		if filepath.Dir(ancestor) == ancestor {
			break
		}
	}

	// Everything above is a pure check. From here the command writes, into a
	// fresh folder beside the emitted file that only this run owns: an earlier
	// emission or any other file of the same name is never replaced or removed.
	folder, err := os.MkdirTemp(filepath.Dir(emitPath), filepath.Base(emitPath)+".release-")
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "create the release folder beside --emit (its folder must exist): "+err.Error())
	}
	built := false
	defer func() {
		if !built {
			_ = os.RemoveAll(folder)
		}
	}()
	payloadCount := 0
	writePayload := func(label string, contents []byte) (publication.PayloadFile, error) {
		payloadCount++
		path := filepath.Join(folder, fmt.Sprintf("%s-%03d", label, payloadCount))
		return publication.PayloadFile{SourcePath: path, SHA256: digestBytes(contents)}, os.WriteFile(path, contents, 0o600)
	}

	release := publication.ReleaseManifest{OldVersion: oldVersion, NewVersion: newVersion}
	var changelogExpected, changelogNew publication.PayloadFile
	if changelogExpected, err = writePayload("changelog-expected", changelogPreimage); err == nil {
		changelogNew, err = writePayload("changelog-new", []byte(newChangelog))
	}
	for _, path := range mirrors {
		if err != nil {
			break
		}
		if strings.HasPrefix(filepath.Base(path), "CHANGELOG") {
			release.Changelogs = append(release.Changelogs, publication.ChangelogTarget{Path: path, ExpectedPayload: changelogExpected, NewPayload: changelogNew,
				InsertionAnchor: anchor, EntryKey: "## " + newVersion + " ", EntryTitle: entryTitle})
		} else {
			var current []byte
			if current, err = os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(path))); err != nil {
				break
			}
			target := publication.ReleaseTarget{Path: path, OldVersion: oldVersion, NewVersion: newVersion}
			if target.ExpectedPayload, err = writePayload("version-expected", current); err == nil {
				target.NewPayload, err = writePayload("version-new", publication.ReplaceMirrorVersion(path, current, oldVersion, newVersion))
			}
			release.Targets = append(release.Targets, target)
		}
		// A path under a module root declared in suite/modules.tsv is a suite-maintainer
		// mirror; every other discovered path is the project's own.
		if slices.ContainsFunc(maintainerRoots, func(root string) bool { return strings.HasPrefix(path, root+"/") }) {
			release.RequiredMirrors = append(release.RequiredMirrors, path)
		} else {
			release.ProjectOwnedTargets = append(release.ProjectOwnedTargets, path)
		}
	}
	sort.Strings(release.RequiredMirrors)
	release.MaintainerRelease = len(release.RequiredMirrors) > 0
	var releaseBytes []byte
	if err == nil {
		releaseBytes, err = json.Marshal(publication.Manifest{Operation: publication.OperationRelease, Release: &release})
	}
	releasePath := filepath.Join(folder, "release.json")
	if err == nil {
		err = os.WriteFile(releasePath, releaseBytes, 0o600)
	}
	if err != nil {
		return refuse("FINALIZATION-AUTO-RELEASE-ENTRY", "write the release payloads beside --emit: "+err.Error())
	}
	built = true
	return releasePath, nil
}

// isNextPatchOrMinor reports whether newVersion is the live version's next patch
// (X.Y.Z+1) or next minor (X.Y+1.0). Anything else, including a major bump, is
// not built by the command and goes through a hand-built release manifest.
func isNextPatchOrMinor(oldVersion, newVersion string) bool {
	oldParts, oldParsed := sharedprimitives.ParseSemanticVersion(oldVersion)
	newParts, newParsed := sharedprimitives.ParseSemanticVersion(newVersion)
	if !oldParsed || !newParsed || oldParts[0] != newParts[0] {
		return false
	}
	return newParts[1] == oldParts[1] && newParts[2] == oldParts[2]+1 || newParts[1] == oldParts[1]+1 && newParts[2] == 0
}

// readJudgedText reads an action-authored text input. Trailing newlines are
// dropped so a message file written by an editor or heredoc yields the same
// manifest value a hand-built manifest carries.
func readJudgedText(repositoryRoot, path string) (string, error) {
	absolutePath, err := containedOrAbsolute(repositoryRoot, path)
	if err != nil {
		return "", err
	}
	contents, err := os.ReadFile(absolutePath)
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(contents), "\r\n"), nil
}

func autoManifestRefusal(repositoryRoot, requestID, code, reason string, paths ...string) resultmodel.CommandResult {
	finding := resultmodel.CommandFinding{
		Code: code, Severity: resultmodel.SeverityError, AffectedPaths: paths, Evidence: []string{reason},
		Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "the finalization manifest was not built; nothing was written",
	}
	if requestID != "" {
		finding.AffectedIDs = []string{requestID}
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, RepositoryRoot: repositoryRoot, Findings: []resultmodel.CommandFinding{finding}}
}
