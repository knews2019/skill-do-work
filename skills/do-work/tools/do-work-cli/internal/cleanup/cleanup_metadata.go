package cleanup

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/schemanormalization"
)

// MetadataRepair is transient agent-authored evidence, never a history inference algorithm.
type MetadataRepair struct {
	RecordPath     string            `json:"path"`
	ExpectedSHA256 string            `json:"expected_sha256"`
	ProposedFields map[string]string `json:"fields"`
	SourceEvidence []string          `json:"evidence"`
}

func readMetadataRepairs(inputPath string) ([]MetadataRepair, error) {
	contents, err := os.ReadFile(inputPath)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(contents))
	decoder.DisallowUnknownFields()
	var repairs []MetadataRepair
	if err := decoder.Decode(&repairs); err != nil {
		return nil, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return nil, fmt.Errorf("metadata repairs require one JSON array")
	}
	if len(repairs) == 0 {
		return nil, fmt.Errorf("metadata repairs array is empty")
	}
	return repairs, nil
}

// BuildMetadataPlan projects repaired records for the existing planner, then couples
// replacement bytes to its moves. Original snapshot bytes remain the apply preimage.
func BuildMetadataPlan(snapshot *repositorymodel.RepositorySnapshot, repairs []MetadataRepair) CleanupPlan {
	if snapshot == nil {
		return BuildPlan(nil)
	}
	projected := *snapshot
	projected.RequestFiles = append([]*repositorymodel.RequestFile(nil), snapshot.RequestFiles...)
	projected.UserRequestFiles = append([]*repositorymodel.UserRequestFile(nil), snapshot.UserRequestFiles...)
	holds := map[string]string{}
	counts := map[string]int{}
	for _, repair := range repairs {
		counts[repair.RecordPath]++
	}
	operations := map[string]CleanupOperation{}
	for _, repair := range repairs {
		path := repair.RecordPath
		clean, err := exactTarget(path)
		if err != nil || clean != path || !strings.HasPrefix(path, "do-work/archive/") || strings.HasPrefix(path, "do-work/archive/hold/") {
			holds[path] = "metadata repair needs an exact archived record path outside hold"
			continue
		}
		if counts[path] != 1 {
			holds[path] = "multiple metadata repairs name the same path"
			continue
		}
		var original []byte
		recordKind := ""
		recordIndex := -1
		for index, record := range snapshot.RequestFiles {
			if repoRelative(snapshot.RepositoryRoot, record.AbsolutePath) == path {
				original, recordKind, recordIndex = record.ContentBytes, "REQ", index
				break
			}
		}
		if recordIndex < 0 {
			for index, record := range snapshot.UserRequestFiles {
				if repoRelative(snapshot.RepositoryRoot, record.AbsolutePath) == path {
					original, recordKind, recordIndex = record.ContentBytes, "UR", index
					break
				}
			}
		}
		if recordIndex < 0 {
			holds[path] = "repair target is not a discovered archive record"
			continue
		}
		document, detail, err := repairMetadataDocument(original, recordKind, repair)
		if err != nil {
			holds[path] = err.Error()
			continue
		}
		if recordKind == "REQ" {
			record := *snapshot.RequestFiles[recordIndex]
			record.ContentBytes, record.ParsedDocument, record.TypedRecord, record.ParseFailure = document.DocumentBytes(), document, document.TypedRecord(), ""
			projected.RequestFiles[recordIndex] = &record
		} else {
			record := *snapshot.UserRequestFiles[recordIndex]
			record.ContentBytes, record.ParsedDocument, record.TypedRecord, record.ParseFailure = document.DocumentBytes(), document, document.TypedRecord(), ""
			projected.UserRequestFiles[recordIndex] = &record
		}
		if !bytes.Equal(original, document.DocumentBytes()) {
			operations[path] = CleanupOperation{Kind: OperationReplace, SourcePath: path, Contents: document.DocumentBytes(), ExpectedSHA256: repair.ExpectedSHA256, MetadataEvidence: detail}
		}
	}
	plan := buildCleanupPlan(&projected, holds)
	paths := make([]string, 0, len(operations))
	for path := range operations {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		operation := operations[path]
		blocked := false
		for _, finding := range plan.Findings {
			for _, affectedPath := range finding.AffectedPaths {
				if affectedPath == path {
					blocked = true
				}
			}
		}
		if blocked {
			continue
		}
		coupled := false
		for groupIndex := range plan.Groups {
			for operationIndex := range plan.Groups[groupIndex].Operations {
				planned := &plan.Groups[groupIndex].Operations[operationIndex]
				if planned.SourcePath == path {
					planned.Contents, planned.ExpectedSHA256, planned.MetadataEvidence = operation.Contents, operation.ExpectedSHA256, operation.MetadataEvidence
					coupled = true
				}
			}
		}
		if !coupled {
			plan.Groups = append(plan.Groups, OperationGroup{Code: "METADATA-" + path, PassNumber: 2, Operations: []CleanupOperation{operation}})
		}
	}
	// A member cannot rely on projected parent identity if that parent's repair
	// is refused by apply (for example because its input is dirty).
	repairGroups := map[string]string{}
	for _, group := range plan.Groups {
		for _, operation := range group.Operations {
			if operation.ExpectedSHA256 != "" {
				repairGroups[operation.SourcePath] = group.Code
			}
		}
	}
	parentRepairGroups := map[string]string{}
	for _, parent := range projected.UserRequestFiles {
		if groupCode := repairGroups[repoRelative(snapshot.RepositoryRoot, parent.AbsolutePath)]; groupCode != "" {
			parentRepairGroups[canonicalCleanupID(parent.TypedRecord.RequestID, "UR")] = groupCode
		}
	}
	memberPrerequisites := map[string]string{}
	for _, member := range projected.RequestFiles {
		if groupCode := parentRepairGroups[canonicalCleanupID(member.TypedRecord.UserRequestID, "UR")]; groupCode != "" {
			memberPrerequisites[repoRelative(snapshot.RepositoryRoot, member.AbsolutePath)] = groupCode
		}
	}
	for groupIndex := range plan.Groups {
		group := &plan.Groups[groupIndex]
		for _, operation := range group.Operations {
			if requiredCode := memberPrerequisites[operation.SourcePath]; requiredCode != "" && requiredCode != group.Code {
				group.RequiredGroupCodes = append(group.RequiredGroupCodes, requiredCode)
			}
		}
	}
	sortPlan(&plan)
	return plan
}

func repairMetadataDocument(original []byte, recordKind string, repair MetadataRepair) (*requestmodel.RequestDocument, string, error) {
	digest, err := hex.DecodeString(repair.ExpectedSHA256)
	if err != nil || len(digest) != sha256.Size || fmt.Sprintf("%x", sha256.Sum256(original)) != repair.ExpectedSHA256 {
		return nil, "", fmt.Errorf("original SHA256 does not match; inspect the current record before proposing again")
	}
	if len(repair.ProposedFields) == 0 || len(repair.SourceEvidence) == 0 {
		return nil, "", fmt.Errorf("repair requires proposed fields and supporting evidence")
	}
	for _, evidence := range repair.SourceEvidence {
		if strings.TrimSpace(evidence) == "" {
			return nil, "", fmt.Errorf("repair evidence must not be blank")
		}
	}
	document, err := requestmodel.ParseDocument(original)
	if errors.Is(err, requestmodel.ErrFrontmatterMissing) && legacyBodyPresent(original) {
		document, err = requestmodel.ParseDocument(append([]byte("---\n---\n"), original...))
	}
	if err != nil {
		return nil, "", fmt.Errorf("malformed or blanked record needs inspection/restoration, not metadata inference: %w", err)
	}
	if len(document.ParseWarnings()) > 0 {
		return nil, "", fmt.Errorf("ambiguous frontmatter: %s", strings.Join(document.ParseWarnings(), "; "))
	}
	if len(bytes.TrimSpace(document.BodyBytes())) == 0 {
		return nil, "", fmt.Errorf("record has no original body; inspect for truncation before repair")
	}
	keys := make([]string, 0, len(repair.ProposedFields))
	for field := range repair.ProposedFields {
		keys = append(keys, field)
	}
	sort.Strings(keys)
	details := []string{}
	for _, field := range keys {
		value := repair.ProposedFields[field]
		if err := validateHistoricalField(field, value, recordKind); err != nil {
			return nil, "", err
		}
		if prior, found := document.FieldValue(field); found {
			if prior.ListValues != nil || prior.NestedValues != nil {
				return nil, "", fmt.Errorf("%s is not a scalar; preserve it for inspection", field)
			}
			if prior.ScalarValue != "" {
				if prior.ScalarValue != value {
					return nil, "", fmt.Errorf("%s already has a value; preserve existing information", field)
				}
				details = append(details, field+" preserved="+strconv.Quote(value))
				continue
			}
		}
		if err := document.SetScalar(field, value); err != nil {
			return nil, "", err
		}
		details = append(details, field+"="+strconv.Quote(value))
	}
	record := document.TypedRecord()
	if recordKind == "REQ" && !schemanormalization.IsStopped(record.RequestStatus) {
		return nil, "", fmt.Errorf("historical repair must leave an explicit stopped status on an archived REQ")
	}
	if canonicalCleanupID(record.RequestID, recordKind) == "" {
		return nil, "", fmt.Errorf("repair must leave an explicit usable %s id", recordKind)
	}
	return document, "metadata repair: " + strings.Join(details, ", ") + "; evidence: " + strings.Join(repair.SourceEvidence, "; "), nil
}

// A nonempty historical body may lack frontmatter. An apparent broken fence or
// header-only fragment is damage, not permission to wrap it in a second header.
func legacyBodyPresent(contents []byte) bool {
	trimmed := strings.TrimSpace(strings.TrimPrefix(string(contents), "\ufeff"))
	firstLine, _, _ := strings.Cut(trimmed, "\n")
	if trimmed == "" || strings.HasPrefix(firstLine, "---") {
		return false
	}
	name, _, hasColon := strings.Cut(firstLine, ":")
	if hasColon && !strings.ContainsAny(name, " \t#") {
		return false
	}
	return true
}

func validateHistoricalField(field, value, recordKind string) error {
	if value == "" || strings.TrimSpace(value) != value || strings.ContainsAny(value, "\r\n\x00") {
		return fmt.Errorf("%s requires a nonblank single-line value", field)
	}
	switch field {
	case "id":
		if canonicalCleanupID(value, recordKind) != value {
			return fmt.Errorf("id must be a canonical %s identity", recordKind)
		}
	case "user_request":
		if recordKind != "REQ" || canonicalCleanupID(value, "UR") != value {
			return fmt.Errorf("user_request must be a canonical UR identity on a REQ")
		}
	case "status":
		if recordKind != "REQ" || !schemanormalization.NormalizeField(field, value).IsCanonicalAuthoringValue {
			return fmt.Errorf("status must use the schema's canonical vocabulary on a REQ")
		}
	case "created_at", "completed_at":
		if _, err := requestmodel.ParseTimestamp(value); err != nil {
			return err
		}
	case "commit":
		if len(value) < 7 || len(value) > 64 || strings.Trim(value, "0123456789abcdef") != "" {
			return fmt.Errorf("commit requires a hexadecimal revision")
		}
	default:
		return fmt.Errorf("%s is outside historical identity, ownership, status, date and commit repair", field)
	}
	return nil
}

func canonicalCleanupID(value, kind string) string {
	prefix := kind + "-"
	if !strings.HasPrefix(strings.ToUpper(value), prefix) {
		return ""
	}
	digits := value[len(prefix):]
	if digits == "" || strings.Trim(digits, "0123456789") != "" {
		return ""
	}
	number, err := strconv.Atoi(digits)
	if err != nil || number <= 0 {
		return ""
	}
	return fmt.Sprintf("%s%03d", prefix, number)
}

// cleanupIdentitySnapshot preserves documents while comparing numeric identity
// aliases and both path/header claims. Holds are exact paths, including UR inputs.
func cleanupIdentitySnapshot(snapshot *repositorymodel.RepositorySnapshot) (*repositorymodel.RepositorySnapshot, map[string]string) {
	projected := *snapshot
	projected.RequestFiles = nil
	projected.UserRequestFiles = nil
	holds := map[string]string{}
	claims := map[string]map[string]bool{}
	addClaim := func(id, path string) {
		if id != "" {
			if claims[id] == nil {
				claims[id] = map[string]bool{}
			}
			claims[id][path] = true
		}
	}
	for _, original := range snapshot.RequestFiles {
		record := *original
		path := repoRelative(snapshot.RepositoryRoot, record.AbsolutePath)
		headerID := canonicalCleanupID(record.TypedRecord.RequestID, "REQ")
		filenameParts := strings.SplitN(strings.TrimSuffix(filepath.Base(record.AbsolutePath), filepath.Ext(record.AbsolutePath)), "-", 3)
		if len(filenameParts) < 2 || canonicalCleanupID(filenameParts[0]+"-"+filenameParts[1], "REQ") != record.FilenameID {
			holds[path] = "request filename does not carry an exact numeric identity"
		}
		addClaim(record.FilenameID, path)
		addClaim(headerID, path)
		if record.TypedRecord.RequestID != "" && (headerID == "" || record.FilenameID != headerID) {
			holds[path] = "request filename and frontmatter identity disagree"
		}
		if record.ParsedDocument != nil && len(record.ParsedDocument.ParseWarnings()) > 0 {
			holds[path] = "ambiguous or malformed request frontmatter"
		}
		record.TypedRecord.RequestID = headerID
		if record.TypedRecord.UserRequestID != "" {
			record.TypedRecord.UserRequestID = canonicalCleanupID(record.TypedRecord.UserRequestID, "UR")
			if record.TypedRecord.UserRequestID == "" {
				holds[path] = "invalid explicit parent identity"
			}
		}
		projected.RequestFiles = append(projected.RequestFiles, &record)
	}
	parentPaths := map[string]string{}
	for _, original := range snapshot.UserRequestFiles {
		record := *original
		path := repoRelative(snapshot.RepositoryRoot, record.AbsolutePath)
		folderID := canonicalCleanupID(filepath.Base(filepath.Dir(record.AbsolutePath)), "UR")
		headerID := canonicalCleanupID(record.TypedRecord.RequestID, "UR")
		addClaim(folderID, path)
		addClaim(headerID, path)
		if folderID != "" {
			parentPaths[folderID] = path
		}
		if headerID != "" {
			parentPaths[headerID] = path
		}
		if record.ParsedDocument == nil || headerID == "" || folderID != headerID || len(record.ParsedDocument.ParseWarnings()) > 0 {
			holds[path] = "parent folder and readable frontmatter identity must agree"
		}
		if strings.HasPrefix(record.RelativePath, "archive/hold/") {
			holds[path] = "parent is in archive/hold"
		}
		record.TypedRecord.RequestID = headerID
		projected.UserRequestFiles = append(projected.UserRequestFiles, &record)
	}
	for _, paths := range claims {
		if len(paths) > 1 {
			for path := range paths {
				holds[path] = "multiple paths claim the same canonical identity"
			}
		}
	}
	for _, record := range projected.RequestFiles {
		parentID := record.TypedRecord.UserRequestID
		if parentID == "" {
			continue
		}
		if parentPath, found := parentPaths[parentID]; found && holds[parentPath] != "" {
			holds[repoRelative(snapshot.RepositoryRoot, record.AbsolutePath)] = "explicit parent is held or ambiguous: " + parentPath
		}
	}
	return &projected, holds
}
