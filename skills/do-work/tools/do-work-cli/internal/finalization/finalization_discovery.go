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
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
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
	diff, err := indexGit(cachedDiffArgs(head, paths)...)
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

func cachedDiffArgs(head string, paths []string) []string {
	return append([]string{"diff", "--src-prefix=a/", "--dst-prefix=b/", "--cached", "--binary", head, "--"}, paths...)
}

func splitGitPaths(output []byte) []string {
	if len(output) == 0 {
		return nil
	}
	return strings.Split(strings.TrimSuffix(string(output), "\x00"), "\x00")
}

func stagedPaths(repositoryRoot string) ([]string, error) {
	output, err := exec.Command("git", "-C", repositoryRoot, "diff", "--cached", "--no-renames", "--name-only", "-z").Output()
	return splitGitPaths(output), err
}

func stagedGuidance(reason string, paths []string) string {
	if len(paths) == 0 {
		return reason
	}
	quoted := make([]string, len(paths))
	for i, path := range paths {
		quoted[i] = "'" + strings.ReplaceAll(path, "'", "'\\''") + "'"
	}
	return reason + ". Save any staged-only work separately before running git --literal-pathspecs restore --staged -- " + strings.Join(quoted, " ")
}

func stagedRecoveryRefusal(repositoryRoot string) *resultmodel.CommandResult {
	paths, err := stagedPaths(repositoryRoot)
	if err != nil {
		failure := commandFailure(repositoryRoot, "recover", "FINALIZATION-DISCOVERY-INDEX", err.Error())
		return &failure
	}
	if len(paths) == 0 {
		return nil
	}
	rows, err := corehelpers.ReadProtectedInventory(repositoryRoot)
	if err != nil {
		failure := commandFailure(repositoryRoot, "recover", "FINALIZATION-DISCOVERY-INVENTORY", err.Error())
		return &failure
	}
	staged := make(map[string]bool, len(paths))
	for _, path := range paths {
		staged[path] = true
	}
	code, reason := "FINALIZATION-DISCOVERY-FOREIGN-STAGED", "foreign staged entries prevent exact finalization recovery"
	if protected := corehelpers.ProtectedDeclaredPaths(rows, staged); len(protected) > 0 {
		code, reason = "FINALIZATION-DISCOVERY-PROTECTED-STAGED", "protected paths are already staged"
	}
	reason = stagedGuidance(reason, paths)
	verification := []string{"do-work-cli", "--format", "json", "recover"}
	collection := []string{"do-work-cli", "--format", "json", "uncommitted-inventory"}
	record := resultmodel.FinalizationResult{Phase: "index_refused", BlockedPaths: paths, ReasonCodes: []string{code}, NextArgv: collection, VerificationArgv: verification, CollectionArgv: collection}
	return &resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, RepositoryRoot: repositoryRoot, Findings: []resultmodel.CommandFinding{{
		Code: code, Severity: resultmodel.SeverityError, AffectedPaths: paths, Evidence: []string{reason}, Fixability: resultmodel.FixabilityRefused,
		AutomationStopReason: reason, NextArgv: collection, VerificationArgv: verification,
	}}, Finalization: &record, Finalizations: []resultmodel.FinalizationResult{record}}
}

// A killed git commit leaves the real index populated. CommitExactPaths
// requires a clean index, so clear only a complete, proven staging of this
// phase. An empty index still requires checking the worktree before retry.
func resumeCommitIndex(root string, journal *Journal) *resultmodel.CommandResult {
	staged, err := stagedPaths(root)
	if err != nil {
		result := sharedStateRefusal(journal, true, "FINALIZATION-DISCOVERY-INDEX", err.Error(), []string{journal.JournalPath})
		return &result
	}
	refuse := func(reason string, blocked, unstage []string) *resultmodel.CommandResult {
		result := sharedStateRefusal(journal, true, "FINALIZATION-DIRTY-INDEX", stagedGuidance(reason, unstage), blocked)
		return &result
	}
	paths := journal.EffectiveCommitPaths
	head, digest := journal.PreparedHead, journal.PreparedDiffSHA256
	metadata := journal.Phase == PhasePrimaryCommitted
	if metadata {
		paths = []string{journal.ArchivedPath}
		head = journal.PrimaryCommit
	} else if journal.Phase != PhaseReleaseApplied || head == "" {
		if len(staged) == 0 {
			return nil
		}
		return refuse("no prepared commit identifies these staged files", staged, staged)
	}

	foreign := sharedprimitives.SubtractStringValues(staged, paths)
	hasStagedTargets := len(staged) > len(foreign)
	blocked := sharedprimitives.UniqueSortedStrings(append(foreign, paths...))
	if metadata && !matchesMetadataImage(root, journal, hasStagedTargets) {
		return refuse("preserve private edits and restore the archived request to its journaled contents before retrying", blocked, staged)
	}
	if current := currentHead(root); metadata && current != head {
		// Another claim can land after a rejected metadata retry. Only the
		// archive matters, and another interrupted close can own the index.
		if !hasStagedTargets && len(staged) != 0 {
			result := finalizationFailure(journal, true, "FINALIZATION-METADATA-COMMIT", "Retry the archive stamp after the staged work is resolved", paths)
			return &result
		}
		if current == "" ||
			exec.Command("git", "-C", root, "merge-base", "--is-ancestor", head, current).Run() != nil ||
			exec.Command("git", "-C", root, "--literal-pathspecs", "diff", "--quiet", head, current, "--", journal.ArchivedPath).Run() != nil {
			reason := "Check the archive against the primary commit before retrying metadata"
			if hasStagedTargets {
				return refuse(reason, blocked, nil)
			}
			result := finalizationFailure(journal, true, "FINALIZATION-METADATA-COMMIT", reason, paths)
			return &result
		}
		head = current
	}
	if !metadata || hasStagedTargets {
		current, worktreeDigest, err := preparedCommitIdentity(root, paths)
		if err != nil {
			return refuse("could not verify the prepared files: "+err.Error(), blocked, foreign)
		}
		if current != head {
			return refuse("HEAD changed since preparation. Check the history against "+head+" before retrying", blocked, nil)
		}
		if metadata {
			// matchesMetadataImage proved the exact one-field edit.
			digest = worktreeDigest
		}
		worktreeMatches := worktreeDigest == digest
		if hasStagedTargets {
			args := append([]string{"-C", root, "--literal-pathspecs"}, cachedDiffArgs(head, paths)...)
			diff, err := exec.Command("git", args...).Output()
			indexMatches := err == nil && digestBytes(diff) == digest
			if indexMatches != worktreeMatches {
				// One copy is proven, so their differences identify the other copy's edits.
				blocked = conflictingPaths(root, paths, foreign, blocked)
			}
			if !indexMatches {
				return refuse("the staged files differ from the prepared commit", blocked, staged)
			}
		}
		if !worktreeMatches {
			return refuse("the working files no longer match the prepared commit. Save private edits and restore the prepared files before retrying", blocked, foreign)
		}
	}
	if len(foreign) > 0 {
		return refuse("other staged files prevent recovery", foreign, foreign)
	}
	if currentHead(root) != head {
		return refuse("HEAD changed since preparation. Check the history against "+head+" before retrying", blocked, nil)
	}
	if len(staged) > 0 {
		args := append([]string{"-C", root, "--literal-pathspecs", "restore", "--staged", "--"}, staged...)
		if err := exec.Command("git", args...).Run(); err != nil {
			return refuse("could not unstage the interrupted commit: "+err.Error(), staged, staged)
		}
	}
	return nil
}

func conflictingPaths(root string, paths, foreign, fallback []string) []string {
	// A recreated move source is untracked relative to the index.
	args := append([]string{"-C", root, "--literal-pathspecs", "ls-files", "--modified", "--others", "--exclude-standard", "-z", "--"}, paths...)
	diff, err := exec.Command("git", args...).Output()
	if err != nil || len(diff) == 0 {
		return fallback
	}
	return sharedprimitives.UniqueSortedStrings(append(splitGitPaths(diff), foreign...))
}

// The only allowed metadata change is the primary hash in the archived REQ.
// Before recording it, the unstaged archive may still be the original image.
func matchesMetadataImage(root string, journal *Journal, staged bool) bool {
	images := journal.LifecyclePostimages
	if journal.ReleaseManifest != nil {
		images = journal.ReleasePostimages
	}
	expected := imagesByPath(images)[journal.ArchivedPath]
	current, err := currentImage(root, journal.ArchivedPath)
	if err != nil || !expected.Exists {
		return false
	}
	if !staged && equalImage(current, expected) {
		return true
	}
	document, err := requestmodel.ParseDocument(expected.Bytes)
	if err != nil || document.SetScalar("commit", journal.PrimaryCommit) != nil {
		return false
	}
	expected.Bytes = document.DocumentBytes()
	return equalImage(current, expected)
}
