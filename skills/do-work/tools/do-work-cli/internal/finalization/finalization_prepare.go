package finalization

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/corehelpers"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/dependencygraph"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

var (
	requestIDPattern = regexp.MustCompile(`^REQ-[0-9]+$`)
	digestPattern    = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
)

type requestBindingError struct {
	reason string
}

func (err requestBindingError) Error() string {
	return err.reason
}

// lifecycleRefusalError keeps a refused request-state plan's paths for the callers
// that project it into a finding; its text is the original pathless message.
type lifecycleRefusalError struct {
	Code, Reason string
	Paths        []string
}

func (err lifecycleRefusalError) Error() string {
	return fmt.Sprintf("lifecycle plan refused: %s: %s", err.Code, err.Reason)
}

const protectedDeclaredPathCode = "FINALIZATION-PROTECTED-DECLARED-PATH"
const protectedDeclaredPathReason = "protected-classified paths the journal declares cannot be committed by this transaction"

type protectedManifestError struct {
	requestID string
	paths     []string
}

func (err protectedManifestError) Error() string { return protectedDeclaredPathReason }

func checkedManifestInventory(repositoryRoot, requestID string, paths []string) ([]corehelpers.ProtectedInventoryRow, error) {
	normalized, err := normalizeRepositoryPaths(paths)
	if err != nil {
		return nil, err
	}
	rows, err := corehelpers.ReadProtectedInventory(repositoryRoot)
	if err != nil {
		return nil, err
	}
	declared := make(map[string]bool, len(normalized))
	for _, path := range normalized {
		declared[path] = true
	}
	if blocked := corehelpers.ProtectedDeclaredPaths(rows, declared); len(blocked) != 0 {
		return nil, protectedManifestError{requestID: requestID, paths: blocked}
	}
	return rows, nil
}

// The state planner uses accepted preimages only to verify dirty tracked files.
// Read those exact Git paths from the checked inventory.
func commitPathPreimageDigests(repositoryRoot string, sortedCommitPaths []string, rows []corehelpers.ProtectedInventoryRow) map[string]string {
	digests := map[string]string{}
	for _, row := range rows {
		if row.Classification != "M" {
			continue
		}
		if _, declared := slices.BinarySearch(sortedCommitPaths, row.Path); !declared {
			continue
		}
		absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(row.Path))
		info, err := os.Lstat(absolutePath)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		contents, err := os.ReadFile(absolutePath)
		if err != nil {
			continue
		}
		digests[row.Path] = digestBytes(contents)
	}
	return digests
}

func prepareJournal(ctx context.Context, repositoryRoot, manifestPath string) (*Journal, bool, error) {
	return prepareBoundJournal(ctx, repositoryRoot, manifestPath, "", "", "")
}

func prepareBoundJournal(ctx context.Context, repositoryRoot, manifestPath, expectedRequestID, expectedRequestPath, requiredTransition string) (*Journal, bool, error) {
	manifest, manifestBytes, err := decodeManifest(repositoryRoot, manifestPath)
	if err != nil {
		return nil, false, err
	}
	if expectedRequestID != "" && (manifest.RequestID != expectedRequestID || manifest.RequestPath != expectedRequestPath) {
		return nil, false, requestBindingError{reason: fmt.Sprintf("finalization manifest identifies %s at %s, expected %s at %s", manifest.RequestID, manifest.RequestPath, expectedRequestID, expectedRequestPath)}
	}
	if requiredTransition != "" && manifest.Transition != requiredTransition {
		return nil, false, fmt.Errorf("this lifecycle phase only permits finalization transition %q", requiredTransition)
	}
	journal, resumed, _, err := prepareManifestJournal(repositoryRoot, manifest, manifestBytes, false)
	return journal, resumed, err
}

// prepareManifestJournal is the one planner path behind finalize --manifest,
// FinalizeBound and finalize --auto-manifest. It checks a decoded manifest
// against the live tree and returns the required commit paths (the lifecycle
// targets plus every release postimage) as soon as the planners have computed
// them, even when the manifest's commit_paths then omits some of them: auto mode
// learns the set from a draft manifest that cannot list it yet. A nil set means
// the refusal came before that point.
//
// dryRun runs every check without a side effect: release payloads are adopted
// into a temporary directory removed on return, never the Git-private payload
// directory, and no journal is written.
func prepareManifestJournal(repositoryRoot string, manifest Manifest, manifestBytes []byte, dryRun bool) (*Journal, bool, []string, error) {
	if err := exec.Command("git", "-C", repositoryRoot, "diff", "--cached", "--quiet", "--exit-code").Run(); err != nil {
		return nil, false, nil, fmt.Errorf("finalization requires an empty existing index")
	}
	journalPath, payloadDirectory, err := journalLocations(repositoryRoot, manifest.RequestID)
	if err != nil {
		return nil, false, nil, err
	}
	if dryRun {
		payloadDirectory = "" // the cleanup calls below must never reach the Git-private directory
	}
	manifestDigest := digestBytes(manifestBytes)
	if _, err := os.Lstat(journalPath); err == nil {
		journal, readError := readJournal(repositoryRoot, journalPath)
		if readError != nil {
			return nil, false, nil, readError
		}
		if journal.ManifestSHA256 != manifestDigest {
			return nil, false, nil, fmt.Errorf("an unfinished journal exists for %s with a different manifest", manifest.RequestID)
		}
		return journal, true, nil, nil
	} else if !os.IsNotExist(err) {
		return nil, false, nil, err
	}

	effectiveCommitPaths, err := normalizeRepositoryPaths(manifest.CommitPaths)
	if err != nil {
		return nil, false, nil, err
	}
	readPaths := append([]string{manifest.RequestPath, "do-work/CHECKPOINT.md"}, effectiveCommitPaths...)
	rows, err := checkedManifestInventory(repositoryRoot, manifest.RequestID, readPaths)
	if err != nil {
		return nil, false, nil, err
	}
	requestBytes, err := os.ReadFile(filepath.Join(repositoryRoot, filepath.FromSlash(manifest.RequestPath)))
	if err != nil || digestBytes(requestBytes) != strings.ToLower(manifest.ExpectedRequestSHA256) {
		return nil, false, nil, fmt.Errorf("request preimage does not match expected_request_sha256")
	}
	checkpointBytes, err := os.ReadFile(filepath.Join(repositoryRoot, "do-work", "CHECKPOINT.md"))
	if err != nil || digestBytes(checkpointBytes) != strings.ToLower(manifest.ExpectedCheckpointSHA256) {
		return nil, false, nil, fmt.Errorf("checkpoint preimage does not match expected_checkpoint_sha256")
	}

	snapshot, err := repositorymodel.DiscoverRepository(repositoryRoot)
	if err != nil {
		return nil, false, nil, err
	}
	completedAt, _ := time.Parse(time.RFC3339, manifest.CompletedAt)
	stateOptions := requeststate.StateOptions{
		RequestID: manifest.RequestID, RequestPath: manifest.RequestPath, WriterLabel: manifest.WriterLabel,
		Now: completedAt, ImplementationHash: manifest.ImplementationHash,
		AcceptedPreimageDigests: commitPathPreimageDigests(repositoryRoot, effectiveCommitPaths, rows),
	}
	if manifest.Transition == "complete" {
		stateOptions.Transition = requeststate.TransitionComplete
		stateOptions.TerminalStatus = manifest.TerminalStatus
	} else {
		stateOptions.Transition = requeststate.TransitionFail
		stateOptions.FailureError = manifest.FailureError
		stateOptions.FailureType = manifest.FailureType
	}
	statePlan := requeststate.BuildPlan(snapshot, dependencygraph.BuildGraph(snapshot), stateOptions)
	if !statePlan.Runnable() {
		if statePlan.Refusal != nil {
			return nil, false, nil, lifecycleRefusalError{Code: statePlan.Refusal.Code, Reason: statePlan.Refusal.Reason, Paths: statePlan.Refusal.Paths}
		}
		return nil, false, nil, fmt.Errorf("lifecycle plan is not runnable")
	}
	lifecyclePostimages, err := requeststate.PlannedPostimages(statePlan)
	if err != nil {
		return nil, false, nil, err
	}
	lifecyclePreimages, err := snapshotImages(repositoryRoot, statePlan.TargetPaths)
	if err != nil {
		return nil, false, nil, err
	}
	journalLifecyclePostimages := make([]FileImage, 0, len(lifecyclePostimages))
	for _, image := range lifecyclePostimages {
		journalLifecyclePostimages = append(journalLifecyclePostimages, FileImage{Path: image.Path, Exists: image.Exists, Bytes: image.Bytes, Mode: image.Mode})
	}

	var releaseManifest *publication.Manifest
	var releasePreimages, releasePostimages []FileImage
	if manifest.ReleaseManifestPath != "" {
		if dryRun {
			payloadDirectory, err = os.MkdirTemp("", "do-work-finalization-dry-*")
			if err != nil {
				return nil, false, nil, err
			}
			defer os.RemoveAll(payloadDirectory)
		} else if err := os.MkdirAll(payloadDirectory, 0o700); err != nil {
			return nil, false, nil, err
		}
		preparedRelease, prepareError := adoptReleaseManifest(repositoryRoot, manifest.ReleaseManifestPath, payloadDirectory)
		if prepareError != nil {
			_ = os.RemoveAll(payloadDirectory)
			return nil, false, nil, prepareError
		}
		releaseManifest = &preparedRelease
		if err := releaseShippedChangeError(repositoryRoot, manifest); err != nil {
			_ = os.RemoveAll(payloadDirectory)
			return nil, false, nil, err
		}
		releasePlan := publication.BuildReleasePlan(repositoryRoot, preparedRelease)
		if !releasePlan.Runnable() {
			_ = os.RemoveAll(payloadDirectory)
			if releasePlan.Refusal != nil {
				return nil, false, nil, fmt.Errorf("release plan refused: %s: %s", releasePlan.Refusal.Code, releasePlan.Refusal.Reason)
			}
			return nil, false, nil, fmt.Errorf("release plan is not runnable")
		}
		releasePreimages, err = snapshotImages(repositoryRoot, releasePlan.TargetPaths)
		if err != nil {
			_ = os.RemoveAll(payloadDirectory)
			return nil, false, nil, err
		}
		releasePostimages = publicationPostimages(releasePlan, releasePreimages)
		archiveBefore, archiveAfter, stampError := releaseStampImages(statePlan.DestinationPath, journalLifecyclePostimages, manifest.ReleaseAt)
		if stampError != nil {
			_ = os.RemoveAll(payloadDirectory)
			return nil, false, nil, stampError
		}
		releasePreimages = append(releasePreimages, archiveBefore)
		releasePostimages = append(releasePostimages, archiveAfter)
		releasePreimages = sortedUniqueImages(releasePreimages)
		releasePostimages = sortedUniqueImages(releasePostimages)
	}

	requiredCommitPaths := append([]string(nil), statePlan.TargetPaths...)
	for _, image := range releasePostimages {
		requiredCommitPaths = append(requiredCommitPaths, image.Path)
	}
	missing, missingError := missingCommitPaths(requiredCommitPaths, effectiveCommitPaths)
	if missingError != nil {
		_ = os.RemoveAll(payloadDirectory)
		return nil, false, nil, missingError
	}
	if len(missing) > 0 {
		_ = os.RemoveAll(payloadDirectory)
		return nil, false, requiredCommitPaths, fmt.Errorf("commit_paths omits planned lifecycle or release targets: %s", strings.Join(missing, ", "))
	}
	if dryRun {
		return nil, false, requiredCommitPaths, nil
	}

	now := time.Now().UTC().Truncate(time.Second)
	journal := &Journal{
		Version: journalVersion, CreatedAt: now, UpdatedAt: now, Phase: PhasePrepared,
		Manifest: manifest, ManifestSHA256: manifestDigest, JournalPath: journalPath,
		ArchivedPath: statePlan.DestinationPath, LifecyclePreimages: lifecyclePreimages,
		LifecyclePostimages: journalLifecyclePostimages, ReleaseManifest: releaseManifest,
		ReleasePreimages: releasePreimages, ReleasePostimages: releasePostimages,
		EffectiveCommitPaths: effectiveCommitPaths,
	}
	if releaseManifest != nil {
		journal.PayloadDirectory = payloadDirectory
	}
	if err := writeJournal(journal); err != nil {
		_ = os.RemoveAll(payloadDirectory)
		return nil, false, nil, err
	}
	return journal, false, requiredCommitPaths, nil
}

func releaseStampImages(archivedPath string, lifecyclePostimages []FileImage, releaseAt string) (FileImage, FileImage, error) {
	for _, image := range lifecyclePostimages {
		if image.Path != archivedPath || !image.Exists {
			continue
		}
		document, err := requestmodel.ParseDocument(image.Bytes)
		if err != nil {
			return FileImage{}, FileImage{}, err
		}
		if err := document.SetScalar("release_at", releaseAt); err != nil {
			return FileImage{}, FileImage{}, err
		}
		after := image
		after.Bytes = document.DocumentBytes()
		return image, after, nil
	}
	return FileImage{}, FileImage{}, fmt.Errorf("release_at archive postimage is missing")
}

func sortedUniqueImages(images []FileImage) []FileImage {
	byPath := imagesByPath(images)
	paths := make([]string, 0, len(byPath))
	for path := range byPath {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	result := make([]FileImage, 0, len(paths))
	for _, path := range paths {
		result = append(result, byPath[path])
	}
	return result
}

func snapshotImages(repositoryRoot string, paths []string) ([]FileImage, error) {
	normalized, err := normalizeRepositoryPaths(paths)
	if err != nil {
		return nil, err
	}
	images := make([]FileImage, 0, len(normalized))
	for _, path := range normalized {
		absolutePath := filepath.Join(repositoryRoot, filepath.FromSlash(path))
		info, err := os.Lstat(absolutePath)
		if os.IsNotExist(err) {
			images = append(images, FileImage{Path: path})
			continue
		}
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return nil, fmt.Errorf("target preimage is not a regular file: %s", path)
		}
		contents, err := os.ReadFile(absolutePath)
		if err != nil {
			return nil, err
		}
		images = append(images, FileImage{Path: path, Exists: true, Bytes: contents, Mode: uint32(info.Mode())})
	}
	return images, nil
}

func publicationPostimages(plan publication.PublicationPlan, preimageSets ...[]FileImage) []FileImage {
	images := map[string]FileImage{}
	preimages := map[string]FileImage{}
	if len(preimageSets) > 0 {
		preimages = imagesByPath(preimageSets[0])
	}
	for _, mutation := range plan.Mutations {
		switch mutation.Kind {
		case publication.MutationCreate, publication.MutationReplace:
			mode := uint32(mutation.Mode)
			if mutation.Kind == publication.MutationReplace && mode == 0 {
				mode = preimages[mutation.Path].Mode
			}
			images[mutation.Path] = FileImage{Path: mutation.Path, Exists: true, Bytes: append([]byte(nil), mutation.Contents...), Mode: mode}
		case publication.MutationMove:
			images[mutation.Path] = FileImage{Path: mutation.Path}
			contents := mutation.ExpectedBytes
			if len(mutation.Contents) > 0 {
				contents = mutation.Contents
			}
			images[mutation.DestinationPath] = FileImage{Path: mutation.DestinationPath, Exists: true, Bytes: append([]byte(nil), contents...), Mode: uint32(mutation.Mode)}
		}
	}
	paths := make([]string, 0, len(images))
	for path := range images {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	result := make([]FileImage, 0, len(paths))
	for _, path := range paths {
		result = append(result, images[path])
	}
	return result
}

func adoptReleaseManifest(repositoryRoot, manifestPath, payloadDirectory string) (publication.Manifest, error) {
	absolutePath, err := containedOrAbsolute(repositoryRoot, manifestPath)
	if err != nil {
		return publication.Manifest{}, err
	}
	file, err := os.Open(absolutePath)
	if err != nil {
		return publication.Manifest{}, err
	}
	manifest, err := publication.DecodeManifest(file, publication.OperationRelease)
	_ = file.Close()
	if err != nil {
		return publication.Manifest{}, err
	}
	manifest.CommitMessage = ""
	counter := 0
	copyPayload := func(payload *publication.PayloadFile) error {
		if payload == nil || payload.SourcePath == "" {
			return nil
		}
		sourcePath, err := containedOrAbsolute(repositoryRoot, payload.SourcePath)
		if err != nil {
			return err
		}
		info, err := os.Lstat(sourcePath)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("release payload is not a regular non-symlink file: %s", payload.SourcePath)
		}
		contents, err := os.ReadFile(sourcePath)
		if err != nil {
			return err
		}
		if payload.SHA256 != "" && !strings.EqualFold(payload.SHA256, digestBytes(contents)) {
			return fmt.Errorf("release payload digest is stale: %s", payload.SourcePath)
		}
		counter++
		destination := filepath.Join(payloadDirectory, fmt.Sprintf("payload-%03d", counter))
		if err := os.WriteFile(destination, contents, 0o600); err != nil {
			return err
		}
		payload.SourcePath = destination
		payload.SHA256 = digestBytes(contents)
		return nil
	}
	for index := range manifest.Release.Targets {
		if err := copyPayload(&manifest.Release.Targets[index].ExpectedPayload); err != nil {
			return publication.Manifest{}, err
		}
		if err := copyPayload(&manifest.Release.Targets[index].NewPayload); err != nil {
			return publication.Manifest{}, err
		}
	}
	for index := range manifest.Release.Changelogs {
		if !manifest.Release.Changelogs[index].Create {
			if err := copyPayload(&manifest.Release.Changelogs[index].ExpectedPayload); err != nil {
				return publication.Manifest{}, err
			}
		}
		if err := copyPayload(&manifest.Release.Changelogs[index].NewPayload); err != nil {
			return publication.Manifest{}, err
		}
	}
	return manifest, nil
}

func normalizeRepositoryPaths(paths []string) ([]string, error) {
	set := map[string]bool{}
	for _, path := range paths {
		if path == "" || filepath.IsAbs(path) {
			return nil, fmt.Errorf("path must be non-empty and repository-relative: %s", path)
		}
		cleaned := filepath.Clean(path)
		if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("path escapes repository: %s", path)
		}
		set[filepath.ToSlash(cleaned)] = true
	}
	result := make([]string, 0, len(set))
	for path := range set {
		result = append(result, path)
	}
	sort.Strings(result)
	return result, nil
}

// missingCommitPaths reports the planned lifecycle and release targets that the
// manifest's commit_paths does not cover.
//
// It normalizes the required paths itself and PROPAGATES the refusal. The
// helper it replaces threw that error away and returned nil for the whole
// slice, so a single unusable required path emptied the required set, the
// subtraction found nothing, and the caller's "commit_paths omits planned
// lifecycle or release targets" guard could never fire. An unusable required
// path must refuse, not read as "nothing is missing".
func missingCommitPaths(requiredCommitPaths, effectiveCommitPaths []string) ([]string, error) {
	normalizedRequired, normalizeError := normalizeRepositoryPaths(requiredCommitPaths)
	if normalizeError != nil {
		return nil, normalizeError
	}
	return sharedprimitives.SubtractStringValues(normalizedRequired, effectiveCommitPaths), nil
}
