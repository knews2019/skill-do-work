package cleanup

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
)

func canonicalCleanupID(value, kind string) string {
	parsedKind, number, ok := repositorymodel.ParseRecordID(strings.ToUpper(value))
	// A folder name claims an id exactly as it is on disk, so space around it is not ignored here.
	if !ok || parsedKind != kind || number <= 0 || value != strings.TrimSpace(value) {
		return ""
	}
	return fmt.Sprintf("%s-%03d", kind, number)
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
