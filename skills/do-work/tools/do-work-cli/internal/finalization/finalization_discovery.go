package finalization

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/corehelpers"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/releaseownership"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

var enumerateTrackedReleasePaths = func(repositoryRoot string) ([]string, error) {
	return gitLines(repositoryRoot, "ls-files")
}

type discoverySession struct {
	repositoryRoot string
	headCommit     string
	headImages     map[string]FileImage
}

func newDiscoverySession(repositoryRoot string) *discoverySession {
	return &discoverySession{
		repositoryRoot: repositoryRoot,
		headCommit:     currentHead(repositoryRoot),
		headImages:     make(map[string]FileImage),
	}
}

func (s *discoverySession) headFileImage(path string) (FileImage, error) {
	clean := filepath.ToSlash(filepath.Clean(path))
	clean = strings.TrimPrefix(clean, "./")
	clean = strings.TrimPrefix(clean, "/")
	if img, ok := s.headImages[clean]; ok {
		return img, nil
	}
	ref := "HEAD:" + clean
	if s.headCommit != "" {
		ref = s.headCommit + ":" + clean
	}
	contents, err := exec.Command("git", "-C", s.repositoryRoot, "show", ref).Output()
	if err != nil {
		img := FileImage{Path: path, Exists: false}
		s.headImages[clean] = img
		return img, nil
	}
	img := FileImage{Path: path, Exists: true, Bytes: contents, Mode: uint32(0o644)}
	s.headImages[clean] = img
	return img, nil
}

func (s *discoverySession) headReleaseImage() releaseownership.ReadImage {
	return func(path string) ([]byte, bool) {
		image, err := s.headFileImage(path)
		if err != nil || !image.Exists {
			return nil, false
		}
		return image.Bytes, true
	}
}

func sharedFinalizationPath(path string) bool {
	if path == "do-work" {
		return true
	}
	relative, underDoWork := strings.CutPrefix(path, "do-work/")
	if !underDoWork {
		return false
	}
	location, _, _ := strings.Cut(relative, "/")
	switch location {
	case "queue", "working", "archive", "user-requests", ".req-reservations", "CHECKPOINT.md", "calibration-log.tsv":
		return true
	}
	return false
}

func headReleaseImage(repositoryRoot string) releaseownership.ReadImage {
	return newDiscoverySession(repositoryRoot).headReleaseImage()
}

func preparedCommitIdentity(repositoryRoot string, paths []string) (string, string, error) {
	if _, err := checkedManifestInventory(repositoryRoot, "", paths); err != nil {
		return "", "", err
	}
	head := currentHead(repositoryRoot)
	indexDirectory, err := os.MkdirTemp("", "do-work-prepared-index-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(indexDirectory)
	// A temporary index alone still writes prospective blobs to the real object
	// store. Stage into private objects, with the worktree's object store (and
	// its alternates) available for reading HEAD.
	objectPath, err := exec.Command("git", "-C", repositoryRoot, "rev-parse", "--path-format=absolute", "--git-path", "objects").Output()
	if err != nil {
		return "", "", err
	}
	privateObjects := filepath.Join(indexDirectory, "objects")
	if err := os.Mkdir(privateObjects, 0o700); err != nil {
		return "", "", err
	}
	alternates := strconv.Quote(strings.TrimSuffix(string(objectPath), "\n"))
	if inherited := os.Getenv("GIT_ALTERNATE_OBJECT_DIRECTORIES"); inherited != "" {
		alternates += string(os.PathListSeparator) + inherited
	}
	indexGit := func(arguments ...string) ([]byte, error) {
		command := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...)
		command.Env = append(os.Environ(), "GIT_INDEX_FILE="+filepath.Join(indexDirectory, "index"), "GIT_LITERAL_PATHSPECS=1",
			"GIT_OBJECT_DIRECTORY="+privateObjects, "GIT_ALTERNATE_OBJECT_DIRECTORIES="+alternates)
		return command.Output()
	}
	if _, err := indexGit("read-tree", head); err != nil {
		return "", "", err
	}
	// Optional lifecycle targets may be absent from both HEAD and the worktree.
	// Keep tracked deletions and new files, but do not pass nonexistent pathspecs
	// to git add (the exact commit authority also skips targets with no change).
	entries, err := indexGit(append([]string{"ls-files", "--cached", "--others", "--exclude-standard", "-z", "--"}, paths...)...)
	if err != nil {
		return "", "", err
	}
	stagePaths := strings.Split(strings.TrimSuffix(string(entries), "\x00"), "\x00")
	if len(entries) == 0 {
		return "", "", fmt.Errorf("prepared finalization has no exact diff")
	}
	if _, err := indexGit(append([]string{"add", "-A", "--"}, stagePaths...)...); err != nil {
		return "", "", err
	}
	diff, err := indexGit(append([]string{"diff", "--src-prefix=a/", "--dst-prefix=b/", "--cached", "--binary", head, "--"}, paths...)...)
	if err != nil {
		return "", "", err
	}
	if len(diff) == 0 {
		return "", "", fmt.Errorf("prepared finalization has no exact diff")
	}
	return head, digestBytes(diff), nil
}

func gitLines(repositoryRoot string, arguments ...string) ([]string, error) {
	output, err := exec.Command("git", append([]string{"-C", repositoryRoot}, arguments...)...).Output()
	if err != nil {
		return nil, err
	}
	lines := []string{}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}

func stagedRecoveryRefusal(repositoryRoot string) *resultmodel.CommandResult {
	output, err := exec.Command("git", "-C", repositoryRoot, "diff", "--cached", "--name-only", "-z").Output()
	if err != nil {
		failure := commandFailure(repositoryRoot, "recover", "FINALIZATION-DISCOVERY-INDEX", err.Error())
		return &failure
	}
	if len(output) == 0 {
		return nil
	}
	rows, err := corehelpers.ReadProtectedInventory(repositoryRoot)
	if err != nil {
		failure := commandFailure(repositoryRoot, "recover", "FINALIZATION-DISCOVERY-INVENTORY", err.Error())
		return &failure
	}
	paths := strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
	staged := make(map[string]bool, len(paths))
	for _, path := range paths {
		staged[path] = true
	}
	code, reason := "FINALIZATION-DISCOVERY-FOREIGN-STAGED", "foreign staged entries prevent exact finalization recovery"
	if protected := corehelpers.ProtectedDeclaredPaths(rows, staged); len(protected) > 0 {
		code, reason, paths = "FINALIZATION-DISCOVERY-PROTECTED-STAGED", "protected paths are already staged", protected
	}
	verification := []string{"do-work-cli", "--format", "json", "recover"}
	collection := []string{"do-work-cli", "--format", "json", "uncommitted-inventory"}
	record := resultmodel.FinalizationResult{Phase: "index_refused", BlockedPaths: paths, ReasonCodes: []string{code}, NextArgv: collection, VerificationArgv: verification, CollectionArgv: collection}
	return &resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, RepositoryRoot: repositoryRoot, Findings: []resultmodel.CommandFinding{{
		Code: code, Severity: resultmodel.SeverityError, AffectedPaths: paths, Evidence: []string{reason}, Fixability: resultmodel.FixabilityRefused,
		AutomationStopReason: reason, NextArgv: collection, VerificationArgv: verification,
	}}, Finalization: &record, Finalizations: []resultmodel.FinalizationResult{record}}
}
