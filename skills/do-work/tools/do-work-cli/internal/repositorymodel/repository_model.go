// Package repositorymodel discovers do-work repositories into one typed
// snapshot.
package repositorymodel

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
)

var ErrRepositoryNotFound = errors.New("do-work repository not found")

const retiredRecordsRelativePath = "archive/retired.md"

var requestNumberPattern = regexp.MustCompile(`(?i)^REQ-0*([0-9]+)`)
var checkpointClaimPattern = regexp.MustCompile(`^\s*-\s+(REQ-0*[0-9]+)\s*:`)
var checkpointWriterPattern = regexp.MustCompile(`\s+—\s+writer:\s*(\S(?:.*\S)?)\s*$`)
var checkpointClaimedAtPattern = regexp.MustCompile(`\s+—\s+claimed\s+(.*?)(?:\s+—\s+writer:|\s*$)`)

// RequestFile is one discovered REQ document and its exact path evidence.
type RequestFile struct {
	AbsolutePath   string
	RelativePath   string
	TreeSection    string
	FilenameID     string
	TypedRecord    requestmodel.RequestRecord
	ParsedDocument *requestmodel.RequestDocument
	ContentBytes   []byte
	ModifiedAt     time.Time
	ParseFailure   string
}

// RepositoryPath is the record's slash-separated path from the repository root.
// It is empty for a nil record or a record without a path.
func (requestFile *RequestFile) RepositoryPath() string {
	if requestFile == nil || requestFile.RelativePath == "" {
		return ""
	}
	return filepath.ToSlash(filepath.Join("do-work", filepath.FromSlash(requestFile.RelativePath)))
}

// UserRequestFile is one active or archived UR input document.
type UserRequestFile struct {
	AbsolutePath   string
	RelativePath   string
	TreeSection    string
	TypedRecord    requestmodel.RequestRecord
	ParsedDocument *requestmodel.RequestDocument
	ContentBytes   []byte
	ParseFailure   string
}

// DamagedRecordFile is a contained REQ or UR record whose bytes cannot be
// projected into frontmatter. The bytes and parse failure stay first-class so
// diagnostics never have to recover them from a warning string.
type DamagedRecordFile struct {
	AbsolutePath string
	RelativePath string
	RecordKind   string
	ContentBytes []byte
	ParseFailure string
}

// RunManifestFile is one root run manifest. Cleanup sweeps a run on its own
// only when the exact status is "consumed"; any other run is deleted only when
// cleanup lists it as stale and the user passes --sweep-stale-runs.
// ContentBytes keeps the contained read so cleanup can find the REQ ids the
// manifest names without reading the file again.
type RunManifestFile struct {
	AbsolutePath string
	RelativePath string
	RunDirectory string
	Status       string
	ContentBytes []byte
}

// CollisionEvidence retains every exact path claiming one request id.
type CollisionEvidence struct {
	RequestID  string
	ClaimPaths []string
}

// CheckpointClaimEvidence is one checkpoint claim header. It is
// policy-free discovery evidence; callers decide whether a claim blocks work.
type CheckpointClaimEvidence struct {
	RequestID    string
	ClaimedAt    string
	Writer       string
	HasWriter    bool
	RelativePath string
	SourceLine   int
	HeaderText   string
}

// RepositorySnapshot is one complete typed read of a do-work tree.
type RepositorySnapshot struct {
	RepositoryRoot       string
	DoWorkRoot           string
	RequestFiles         []*RequestFile
	RequestsByID         map[string][]*RequestFile
	CheckpointClaimsByID map[string][]CheckpointClaimEvidence
	CheckpointPath       string
	CheckpointBytes      []byte
	CheckpointExists     bool
	UserRequestFiles     []*UserRequestFile
	RunManifestFiles     []RunManifestFile
	CollisionEntries     []CollisionEvidence
	DamagedRecords       []DamagedRecordFile
	StrayRequestPaths    []string
	WarningMessages      []string
	Retired              RetiredRecords
	RetiredReadError     string

	// Repository-relative directories whose contents could hide request numbers.
	UnreadableRequestDirectories []string
}

// DiscoverRepository walks the do-work tree once and returns typed evidence.
func DiscoverRepository(repositoryRoot string) (*RepositorySnapshot, error) {
	absoluteRoot, absoluteError := filepath.Abs(repositoryRoot)
	if absoluteError != nil {
		return nil, fmt.Errorf("resolving repository root %s: %w", repositoryRoot, absoluteError)
	}
	doWorkRoot := filepath.Join(absoluteRoot, "do-work")
	doWorkInfo, statError := os.Lstat(doWorkRoot)
	if statError != nil {
		return nil, fmt.Errorf("%w at %s: %v", ErrRepositoryNotFound, doWorkRoot, statError)
	}
	if !doWorkInfo.IsDir() || doWorkInfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("do-work root %s is not a real directory", doWorkRoot)
	}
	snapshot := &RepositorySnapshot{
		RepositoryRoot:       absoluteRoot,
		DoWorkRoot:           doWorkRoot,
		RequestsByID:         map[string][]*RequestFile{},
		CheckpointClaimsByID: map[string][]CheckpointClaimEvidence{},
	}
	discoveryRoot, rootError := os.OpenRoot(doWorkRoot)
	if rootError != nil {
		return nil, fmt.Errorf("opening rooted do-work tree %s: %w", doWorkRoot, rootError)
	}
	defer discoveryRoot.Close()
	openedRootInfo, openedRootStatError := discoveryRoot.Stat(".")
	if openedRootStatError != nil || !os.SameFile(doWorkInfo, openedRootInfo) {
		return nil, fmt.Errorf("do-work root %s changed while opening its discovery handle", doWorkRoot)
	}
	retiredPath := filepath.Join(doWorkRoot, filepath.FromSlash(retiredRecordsRelativePath))
	walkError := filepath.WalkDir(doWorkRoot, func(absolutePath string, directoryEntry fs.DirEntry, entryError error) error {
		relativePath, relativeError := filepath.Rel(doWorkRoot, absolutePath)
		if relativeError != nil {
			snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot make %s relative to do-work root: %v", absolutePath, relativeError))
			return nil
		}
		relativeSlashPath := filepath.ToSlash(relativePath)
		pathParts := strings.Split(relativeSlashPath, "/")
		topSection := pathParts[0]
		requestSection := topSection == "queue" || topSection == "working" || topSection == "archive"
		if entryError != nil {
			if (relativeSlashPath == "." || requestSection) && (directoryEntry == nil || directoryEntry.IsDir()) {
				snapshot.UnreadableRequestDirectories = append(snapshot.UnreadableRequestDirectories, filepath.ToSlash(filepath.Join("do-work", relativePath)))
			}
			if absolutePath == doWorkRoot || absolutePath == filepath.Dir(retiredPath) || absolutePath == retiredPath {
				snapshot.RetiredReadError = entryError.Error()
				snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot inspect retired records %s: %v", retiredPath, entryError))
				return nil
			}
			snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot inspect %s: %v", absolutePath, entryError))
			return nil
		}
		if relativeSlashPath == retiredRecordsRelativePath {
			fileBytes, _, readError := readContainedRegularFile(discoveryRoot, relativeSlashPath, absolutePath)
			if readError != nil {
				snapshot.RetiredReadError = readError.Error()
				snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read retired records %s: %v", absolutePath, readError))
				if directoryEntry.IsDir() {
					return fs.SkipDir
				}
			} else {
				snapshot.Retired = ParseRetiredRecords(string(fileBytes))
			}
			return nil
		}
		if directoryEntry.IsDir() {
			if absolutePath == doWorkRoot {
				return nil
			}
			if topSection == "deliverables" || directoryEntry.Name() == "assets" {
				return fs.SkipDir
			}
			// Keep walking the reservation directory for nested stray REQ paths.
			if strings.HasPrefix(directoryEntry.Name(), ".") && relativeSlashPath != ".req-reservations" {
				return fs.SkipDir
			}
			return nil
		}

		if topSection == ".req-reservations" && len(pathParts) == 2 {
			return nil
		}
		if relativeSlashPath == "CHECKPOINT.md" {
			fileBytes, _, readError := readContainedRegularFile(discoveryRoot, relativeSlashPath, absolutePath)
			if readError != nil {
				snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read checkpoint %s: %v", absolutePath, readError))
				return nil
			}
			snapshot.CheckpointPath = relativeSlashPath
			snapshot.CheckpointBytes = append([]byte(nil), fileBytes...)
			snapshot.CheckpointExists = true
			projectCheckpointClaims(snapshot, relativeSlashPath, fileBytes)
			return nil
		}

		baseName := directoryEntry.Name()
		if topSection == "runs" && len(pathParts) == 3 && baseName == "manifest.md" {
			fileBytes, _, readError := readContainedRegularFile(discoveryRoot, relativeSlashPath, absolutePath)
			if readError != nil {
				snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read run manifest %s: %v", absolutePath, readError))
				return nil
			}
			snapshot.RunManifestFiles = append(snapshot.RunManifestFiles, RunManifestFile{
				AbsolutePath: absolutePath, RelativePath: relativeSlashPath,
				RunDirectory: filepath.ToSlash(filepath.Dir(relativeSlashPath)), Status: manifestStatus(fileBytes),
				ContentBytes: append([]byte(nil), fileBytes...),
			})
			return nil
		}
		if topSection == "runs" {
			return nil
		}
		if strings.HasPrefix(strings.ToUpper(baseName), "REQ-") && strings.HasSuffix(strings.ToLower(baseName), ".md") {
			if requestSection {
				requestFile := loadRequestFile(snapshot, discoveryRoot, absolutePath, relativeSlashPath, topSection)
				snapshot.RequestFiles = append(snapshot.RequestFiles, requestFile)
			} else {
				snapshot.StrayRequestPaths = append(snapshot.StrayRequestPaths, absolutePath)
			}
			return nil
		}
		if strings.HasPrefix(strings.ToUpper(baseName), "UR-") && strings.HasSuffix(strings.ToLower(baseName), ".md") &&
			requestSection {
			loadStandaloneUserRequestRecord(snapshot, discoveryRoot, absolutePath, relativeSlashPath)
			return nil
		}
		if baseName == "input.md" && (topSection == "user-requests" || topSection == "archive") {
			userRequest := loadUserRequestFile(snapshot, discoveryRoot, absolutePath, relativeSlashPath, topSection)
			snapshot.UserRequestFiles = append(snapshot.UserRequestFiles, userRequest)
		}
		return nil
	})
	if walkError != nil {
		return nil, fmt.Errorf("walking do-work tree %s: %w", doWorkRoot, walkError)
	}

	for _, requestFile := range snapshot.RequestFiles {
		requestID := requestFile.TypedRecord.RequestID
		if requestID == "" {
			requestID = requestFile.FilenameID
		}
		if requestID == "" {
			snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("request path %s has no usable id", requestFile.AbsolutePath))
			continue
		}
		snapshot.RequestsByID[requestID] = append(snapshot.RequestsByID[requestID], requestFile)
	}
	claimedPathsByID := map[string]map[string]bool{}
	for _, requestFile := range snapshot.RequestFiles {
		claimIDs := []string{requestFile.FilenameID, requestFile.TypedRecord.RequestID}
		if claimIDs[0] != "" && claimIDs[1] != "" && claimIDs[0] != claimIDs[1] {
			snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("request path %s claims filename id %s but frontmatter id %s", requestFile.AbsolutePath, claimIDs[0], claimIDs[1]))
		}
		for _, claimID := range claimIDs {
			if claimID == "" {
				continue
			}
			if normalizedID := RequestIDFromText(strings.TrimSpace(claimID)); normalizedID != "" {
				claimID = normalizedID
			}
			if claimedPathsByID[claimID] == nil {
				claimedPathsByID[claimID] = map[string]bool{}
			}
			claimedPathsByID[claimID][requestFile.AbsolutePath] = true
		}
	}
	for requestID, claimedPaths := range claimedPathsByID {
		if len(claimedPaths) < 2 {
			continue
		}
		paths := make([]string, 0, len(claimedPaths))
		for claimedPath := range claimedPaths {
			paths = append(paths, claimedPath)
		}
		sort.Strings(paths)
		snapshot.CollisionEntries = append(snapshot.CollisionEntries, CollisionEvidence{RequestID: requestID, ClaimPaths: paths})
	}
	sort.Slice(snapshot.CollisionEntries, func(leftIndex, rightIndex int) bool {
		return RequestIDLess(snapshot.CollisionEntries[leftIndex].RequestID, snapshot.CollisionEntries[rightIndex].RequestID)
	})
	sort.Slice(snapshot.RequestFiles, func(leftIndex, rightIndex int) bool {
		leftID := snapshot.RequestFiles[leftIndex].TypedRecord.RequestID
		if leftID == "" {
			leftID = snapshot.RequestFiles[leftIndex].FilenameID
		}
		rightID := snapshot.RequestFiles[rightIndex].TypedRecord.RequestID
		if rightID == "" {
			rightID = snapshot.RequestFiles[rightIndex].FilenameID
		}
		if leftID == rightID {
			return snapshot.RequestFiles[leftIndex].AbsolutePath < snapshot.RequestFiles[rightIndex].AbsolutePath
		}
		return RequestIDLess(leftID, rightID)
	})
	sort.Slice(snapshot.UserRequestFiles, func(leftIndex, rightIndex int) bool {
		return snapshot.UserRequestFiles[leftIndex].AbsolutePath < snapshot.UserRequestFiles[rightIndex].AbsolutePath
	})
	sort.Slice(snapshot.RunManifestFiles, func(leftIndex, rightIndex int) bool {
		return snapshot.RunManifestFiles[leftIndex].RunDirectory < snapshot.RunManifestFiles[rightIndex].RunDirectory
	})
	sort.Strings(snapshot.StrayRequestPaths)
	sort.Slice(snapshot.DamagedRecords, func(leftIndex, rightIndex int) bool {
		return snapshot.DamagedRecords[leftIndex].RelativePath < snapshot.DamagedRecords[rightIndex].RelativePath
	})
	return snapshot, nil
}

func manifestStatus(fileBytes []byte) string {
	for _, line := range strings.Split(string(fileBytes), "\n") {
		name, value, found := strings.Cut(strings.TrimSpace(line), ":")
		if found && strings.EqualFold(strings.TrimSpace(name), "status") {
			return strings.ToLower(strings.TrimSpace(value))
		}
	}
	return ""
}

func projectCheckpointClaims(snapshot *RepositorySnapshot, relativePath string, fileBytes []byte) {
	lines := strings.Split(string(fileBytes), "\n")
	headingLine, sectionEnd, _ := CheckpointClaimBounds(lines)
	for lineIndex := headingLine + 1; lineIndex < sectionEnd; lineIndex++ {
		headerText := lines[lineIndex]
		headerText = strings.TrimSuffix(headerText, "\r")
		claimMatch := checkpointClaimPattern.FindStringSubmatch(headerText)
		if claimMatch == nil {
			continue
		}
		requestID := RequestIDFromText(claimMatch[1])
		if requestID == "" {
			continue
		}
		claimedAt := ""
		if claimedMatch := checkpointClaimedAtPattern.FindStringSubmatch(headerText); claimedMatch != nil {
			claimedAt = strings.TrimSpace(claimedMatch[1])
		}
		writer := ""
		hasWriter := false
		if writerMatch := checkpointWriterPattern.FindStringSubmatch(headerText); writerMatch != nil {
			writer = strings.TrimSpace(writerMatch[1])
			hasWriter = writer != ""
		}
		snapshot.CheckpointClaimsByID[requestID] = append(snapshot.CheckpointClaimsByID[requestID], CheckpointClaimEvidence{
			RequestID: requestID, ClaimedAt: claimedAt, Writer: writer, HasWriter: hasWriter,
			RelativePath: relativePath, SourceLine: lineIndex + 1, HeaderText: headerText,
		})
	}
}

// CheckpointClaimBounds returns the canonical claim heading and its section end.
// Without that heading, supported legacy claims occupy the whole document, so
// the heading index is -1. Readers and writers preserve that layout.
func CheckpointClaimBounds(lines []string) (int, int, bool) {
	for lineIndex, line := range lines {
		if strings.TrimSuffix(line, "\r") != "## In Progress (interrupted)" {
			continue
		}
		for sectionEnd := lineIndex + 1; sectionEnd < len(lines); sectionEnd++ {
			if strings.HasPrefix(strings.TrimSuffix(lines[sectionEnd], "\r"), "## ") {
				return lineIndex, sectionEnd, true
			}
		}
		return lineIndex, len(lines), true
	}
	return -1, len(lines), false
}

func loadRequestFile(snapshot *RepositorySnapshot, discoveryRoot *os.Root, absolutePath string, relativePath string, section string) *RequestFile {
	requestFile := &RequestFile{
		AbsolutePath: absolutePath, RelativePath: relativePath, TreeSection: section,
		FilenameID: RequestIDFromText(strings.TrimSpace(filepath.Base(absolutePath))),
	}
	fileBytes, fileInfo, readError := readContainedRegularFile(discoveryRoot, relativePath, absolutePath)
	if readError != nil {
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read request %s: %v", absolutePath, readError))
		return requestFile
	}
	requestFile.ContentBytes = append([]byte(nil), fileBytes...)
	requestFile.ModifiedAt = fileInfo.ModTime().UTC().Truncate(time.Second)
	document, parseError := requestmodel.ParseDocument(fileBytes)
	if parseError != nil {
		requestFile.ParseFailure = parseError.Error()
		snapshot.DamagedRecords = append(snapshot.DamagedRecords, DamagedRecordFile{
			AbsolutePath: absolutePath, RelativePath: relativePath, RecordKind: "REQ",
			ContentBytes: append([]byte(nil), fileBytes...), ParseFailure: parseError.Error(),
		})
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot parse request %s: %v", absolutePath, parseError))
		return requestFile
	}
	requestFile.ParsedDocument = document
	requestFile.TypedRecord = document.TypedRecord()
	for _, warning := range document.ParseWarnings() {
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("%s: %s", absolutePath, warning))
	}
	if requestFile.TypedRecord.StatusEvidence.WarningMessage != "" {
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("%s: %s", absolutePath, requestFile.TypedRecord.StatusEvidence.WarningMessage))
	}
	return requestFile
}

func loadUserRequestFile(snapshot *RepositorySnapshot, discoveryRoot *os.Root, absolutePath string, relativePath string, section string) *UserRequestFile {
	userRequest := &UserRequestFile{AbsolutePath: absolutePath, RelativePath: relativePath, TreeSection: section}
	fileBytes, _, readError := readContainedRegularFile(discoveryRoot, relativePath, absolutePath)
	if readError != nil {
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read user request %s: %v", absolutePath, readError))
		return userRequest
	}
	userRequest.ContentBytes = append([]byte(nil), fileBytes...)
	document, parseError := requestmodel.ParseDocument(fileBytes)
	if parseError != nil {
		userRequest.ParseFailure = parseError.Error()
		if section != "archive" {
			snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot parse user request %s: %v", absolutePath, parseError))
		}
		return userRequest
	}
	userRequest.ParsedDocument = document
	userRequest.TypedRecord = document.TypedRecord()
	return userRequest
}

func loadStandaloneUserRequestRecord(snapshot *RepositorySnapshot, discoveryRoot *os.Root, absolutePath, relativePath string) {
	fileBytes, _, readError := readContainedRegularFile(discoveryRoot, relativePath, absolutePath)
	if readError != nil {
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot read user request record %s: %v", absolutePath, readError))
		return
	}
	if _, parseError := requestmodel.ParseDocument(fileBytes); parseError != nil {
		snapshot.DamagedRecords = append(snapshot.DamagedRecords, DamagedRecordFile{
			AbsolutePath: absolutePath, RelativePath: relativePath, RecordKind: "UR",
			ContentBytes: append([]byte(nil), fileBytes...), ParseFailure: parseError.Error(),
		})
		snapshot.WarningMessages = append(snapshot.WarningMessages, fmt.Sprintf("cannot parse user request record %s: %v", absolutePath, parseError))
	}
}

func readContainedRegularFile(discoveryRoot *os.Root, relativePath string, absolutePath string) ([]byte, fs.FileInfo, error) {
	rootedPath := filepath.FromSlash(relativePath)
	pathInfo, lstatError := discoveryRoot.Lstat(rootedPath)
	if lstatError != nil {
		return nil, nil, lstatError
	}
	if pathInfo.Mode()&os.ModeSymlink != 0 {
		return nil, nil, fmt.Errorf("%s is a symlink; refusing to read linked content", absolutePath)
	}
	if !pathInfo.Mode().IsRegular() {
		return nil, nil, fmt.Errorf("%s is not a regular file", absolutePath)
	}
	openedFile, openError := discoveryRoot.Open(rootedPath)
	if openError != nil {
		return nil, nil, openError
	}
	defer openedFile.Close()
	openedInfo, openedStatError := openedFile.Stat()
	if openedStatError != nil || !openedInfo.Mode().IsRegular() || !os.SameFile(pathInfo, openedInfo) {
		return nil, nil, fmt.Errorf("%s changed before its contained read", absolutePath)
	}
	fileBytes, readError := io.ReadAll(openedFile)
	if readError != nil {
		return nil, nil, readError
	}
	afterInfo, afterStatError := openedFile.Stat()
	if afterStatError != nil || !os.SameFile(openedInfo, afterInfo) || openedInfo.Size() != afterInfo.Size() || !openedInfo.ModTime().Equal(afterInfo.ModTime()) {
		return nil, nil, fmt.Errorf("%s changed during its contained read", absolutePath)
	}
	return fileBytes, afterInfo, nil
}

func requestNumberFromText(requestText string) (int, bool) {
	match := requestNumberPattern.FindStringSubmatch(requestText)
	if match == nil {
		return 0, false
	}
	requestNumber, parseError := strconv.Atoi(match[1])
	return requestNumber, parseError == nil
}

// RequestIDFromText reads the REQ id that text starts with, in any letter case and with any
// suffix, such as "req-12-slug.md", and returns it as REQ-012. It returns "" when there is none.
// ParseRecordID is the strict counterpart.
func RequestIDFromText(requestText string) string {
	requestNumber, parsed := requestNumberFromText(requestText)
	if !parsed {
		return ""
	}
	return formatRequestID(requestNumber)
}

func formatRequestID(requestNumber int) string {
	return fmt.Sprintf("REQ-%03d", requestNumber)
}

// RequestIDLess orders two request ids by their numeric part, falling back to a
// plain string comparison when either id carries no number. It uses the same
// permissive parser that assigns request identity elsewhere in this package, so
// ordering and naming cannot disagree about which request an id names.
func RequestIDLess(leftID string, rightID string) bool {
	leftNumber, leftParsed := requestNumberFromText(strings.TrimSpace(leftID))
	rightNumber, rightParsed := requestNumberFromText(strings.TrimSpace(rightID))
	if leftParsed && rightParsed && leftNumber != rightNumber {
		return leftNumber < rightNumber
	}
	return leftID < rightID
}
