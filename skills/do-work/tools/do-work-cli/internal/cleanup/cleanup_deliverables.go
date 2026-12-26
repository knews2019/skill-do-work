package cleanup

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

// The age check is shared by cleanup and retire. It never authorizes deletion.
type deliverableEntry struct {
	path       string
	requestIDs []string
	inventory  []staleRunEntry
	bytes      int64
	hold       string
}

// Underscores separate request IDs in filenames such as REQ-010_REQ-011.
func deliverableIDs(text string) []string {
	return manifestRequestIDs([]byte(strings.ReplaceAll(text, "_", " ")))
}

func deliverableEntries(snapshot *repositorymodel.RepositorySnapshot, now time.Time) []deliverableEntry {
	root, err := os.OpenRoot(snapshot.DoWorkRoot)
	if err != nil {
		return nil
	}
	defer root.Close()
	if info, err := root.Lstat("deliverables"); err != nil || !info.IsDir() {
		return nil
	}
	children, err := fs.ReadDir(root.FS(), "deliverables")
	if err != nil || len(children) == 0 {
		return nil
	}

	holds := deliverableOwnerHolds(snapshot)
	var entries []deliverableEntry
	for _, child := range children {
		ids := deliverableIDs(child.Name())
		if len(ids) == 0 {
			continue
		}
		relative := "deliverables/" + child.Name()
		entry := deliverableEntry{path: "do-work/" + relative, requestIDs: ids}
		for _, id := range ids {
			reason, known := holds[id]
			if holds == nil {
				reason = "cannot be checked because request or claim data is unreadable"
			} else if !known {
				reason = "has no archived or retired request"
			}
			if reason != "" {
				entry.hold = id + " " + reason
				break
			}
		}
		// WalkDir follows the starting path if it is a link. Reject it
		// before walking and check that the inventory starts at this entry.
		if entry.hold != "" {
			entries = append(entries, entry)
			continue
		}
		info, err := child.Info()
		if err != nil || (!info.IsDir() && !info.Mode().IsRegular()) {
			entry.hold = "not a readable regular file or directory"
		} else {
			inventory, newest, size, err := inventoryRunTree(root, relative)
			switch {
			case err != nil:
				entry.hold = "cannot read the full entry safely: " + err.Error()
			case !os.SameFile(info, inventory[0].info):
				entry.hold = "entry changed while reading"
			case now.Sub(newest) < staleRunIdleDuration:
				entry.hold = "changed within the last 14 days"
			default:
				entry.inventory, entry.bytes = inventory, size
			}
		}
		entries = append(entries, entry)
	}
	return entries
}

// An empty reason is affirmative evidence of a stopped owner. Unknown IDs
// stay off the list. Scan open requests once, even for a large folder.
func deliverableOwnerHolds(snapshot *repositorymodel.RepositorySnapshot) map[string]string {
	if unreadableClaimReason(snapshot) != "" || len(snapshot.UnreadableRequestDirectories) > 0 || snapshot.RetiredReadError != "" {
		return nil
	}
	holds := map[string]string{}
	for _, id := range snapshot.Retired.IDKeys() {
		record, ok := snapshot.Retired.Lookup(id)
		if ok && strings.HasPrefix(id, "REQ-") {
			holds[repositorymodel.RequestIDFromText(id)] = deliverableStatusHold(record.FinalStatus, true)
		}
	}
	for id, files := range pass4RequestClaims(snapshot) {
		file := files[0]
		switch {
		case len(files) != 1 || snapshot.IsRetiredID(id):
			holds[id] = "has conflicting records"
		case file.TreeSection != "archive" || strings.HasPrefix(file.RelativePath, "archive/hold/"):
			holds[id] = "is open or on hold"
		case file.ParsedDocument == nil || repositorymodel.RequestIDFromText(file.TypedRecord.RequestID) != id || repositorymodel.RequestIDFromText(file.FilenameID) != id:
			holds[id] = "has an uncertain request identity"
		default:
			holds[id] = deliverableStatusHold(file.TypedRecord.RequestStatus, false)
		}
	}
	for id := range snapshot.CheckpointClaimsByID {
		holds[repositorymodel.RequestIDFromText(id)] = "has a checkpoint claim"
	}
	for _, file := range snapshot.RequestFiles {
		if file.TreeSection != "queue" && file.TreeSection != "working" {
			continue
		}
		if file.ContentBytes == nil {
			return nil
		}
		for _, id := range deliverableIDs(strings.ToUpper(string(file.ContentBytes))) {
			holds[id] = "is mentioned in do-work/" + file.RelativePath
		}
	}
	return holds
}

func deliverableStatusHold(status string, retired bool) string {
	// Older retired lists carried no status.
	if retired && status == "" {
		return ""
	}
	switch status {
	case "completed", "cancelled", "failed":
		return ""
	default:
		return "does not have an eligible final status"
	}
}

func oldDeliverableReports(snapshot *repositorymodel.RepositorySnapshot, now time.Time) []resultmodel.CommandFinding {
	var reports []resultmodel.CommandFinding
	for _, entry := range deliverableEntries(snapshot, now) {
		if entry.hold != "" {
			continue
		}
		reports = append(reports, resultmodel.CommandFinding{
			Code: "CLEANUP-OLD-DELIVERABLE", Severity: resultmodel.SeverityInfo,
			AffectedPaths: []string{entry.path}, AffectedIDs: entry.requestIDs,
			Evidence:   []string{fmt.Sprintf("%d bytes", entry.bytes), "unchanged for at least 14 days, all requests stopped with no open mentions or claims"},
			Fixability: resultmodel.FixabilityManual, VerificationArgv: []string{"do-work-cli", "cleanup", "--dry-run"},
		})
	}
	return reports
}
