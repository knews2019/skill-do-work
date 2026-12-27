package finalization

import (
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

var handbackPath = regexp.MustCompile(`^do-work/runs/work-[0-9]{4}-[0-9]{2}-[0-9]{2}-[0-9]{6}(-[0-9]+)?/(REQ-[0-9]+)-handback(-[0-9]+|-partial)?\.md$`)

func handbackForRequest(path, requestID string) bool {
	match := handbackPath.FindStringSubmatch(path)
	return match != nil && match[2] == requestID
}

// Check the literal Git path both at manifest emission and after the commit.
// A tracked, ignored or linked file is never disposable run scratch.
func readHandback(root, requestID, path string) ([]byte, error) {
	if !handbackForRequest(path, requestID) {
		return nil, fmt.Errorf("expected a work run hand-back for %s", requestID)
	}
	status, err := exec.Command("git", "--no-optional-locks", "-C", root, "status", "--porcelain=v1", "-z", "--untracked-files=all", "--", path).Output()
	if err != nil || string(status) != "?? "+path+"\x00" {
		return nil, fmt.Errorf("could not confirm an untracked hand-back")
	}
	image, err := currentImage(root, path)
	if err != nil || !image.Exists {
		return nil, fmt.Errorf("could not read a regular hand-back")
	}
	return image.Bytes, nil
}

// A repair can add a discovery absent from the first attempt (REQ-902).
// The action judges the contents. A missing destination section is a definite gap.
func removeHandback(root, requestID, path, expected string, archive []byte) error {
	body, err := readHandback(root, requestID, path)
	if err != nil {
		return err
	}
	if digestBytes(body) != expected {
		return fmt.Errorf("hand-back changed after it was consumed")
	}
	for _, name := range []string{"Decisions", "Discovered Tasks"} {
		if _, found := requestmodel.FindSection(body, name); found {
			if _, saved := requestmodel.FindSection(archive, name); !saved {
				return fmt.Errorf("archive lacks the hand-back's %s section", name)
			}
		}
	}
	return os.Remove(filepath.Join(root, filepath.FromSlash(path)))
}

// Cleanup is best effort after verified journal removal. Never retry a landed
// commit just because a builder wrote more evidence while it was closing.
func removeConsumedHandbacks(root string, journal *Journal, result *resultmodel.CommandResult) {
	manifest := journal.Manifest
	if len(manifest.ConsumedHandbacks) == 0 {
		return
	}
	archive := imagesByPath(journal.LifecyclePostimages)[journal.ArchivedPath].Bytes
	for _, path := range slices.Sorted(maps.Keys(manifest.ConsumedHandbacks)) {
		err := removeHandback(root, manifest.RequestID, path, manifest.ConsumedHandbacks[path], archive)
		if err != nil {
			result.Findings = append(result.Findings, resultmodel.CommandFinding{
				Code: "FINALIZATION-HANDBACK-RETAINED", Severity: resultmodel.SeverityWarning, AffectedIDs: []string{manifest.RequestID},
				AffectedPaths: []string{path}, Evidence: []string{err.Error()}, Fixability: resultmodel.FixabilityManual,
			})
			continue
		}
		result.Changes = append(result.Changes, resultmodel.RecordedChange{Path: path, Kind: "delete", Detail: "removed consumed hand-back"})
	}
}
