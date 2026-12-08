package finalization

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

const credentialRecordName = "REQ-123-rotate-the-api-credential.md"

func TestFinalizationArchivesCredentialNamedRequest(t *testing.T) {
	repositoryRoot := seedModifiedCredentialRecord(t)
	manifestPath := writeFixtureRecordManifest(t, repositoryRoot, "REQ-123", credentialRecordName)

	result := runAutoManifest(repositoryRoot, "--manifest", manifestPath)
	if result.Outcome != resultmodel.OutcomeSuccess || result.Finalization == nil || result.Finalization.Phase != string(PhaseCleanupComplete) {
		t.Fatalf("finalize credential-named record = %s\n%s", result.Outcome, findingText(result))
	}
	archivePath := "do-work/archive/" + credentialRecordName
	archived := runFinalizationGit(t, repositoryRoot, "show", "HEAD:"+archivePath)
	if !strings.Contains(archived, "status: completed") || !strings.Contains(archived, "Reviewed on the working record.") {
		t.Fatalf("committed archive record lost completion or review evidence: %q", archived)
	}
	if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work/working", credentialRecordName)); !os.IsNotExist(err) {
		t.Fatalf("working record remains after archiving: %v", err)
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain=v1"); status != "" {
		t.Fatalf("finalization left dirt: %q", status)
	}
}

func TestRecoveryFinalizesNextRequestAfterCredentialRecordSetAside(t *testing.T) {
	repositoryRoot := seedModifiedCredentialRecord(t)
	const nextRecordName = "REQ-124-update-report-links.md"
	nextRecordPath := "do-work/working/" + nextRecordName
	writeFinalizationFile(t, repositoryRoot, nextRecordPath, "---\nid: REQ-124\ntitle: Update report links\nstatus: claimed\n---\n")
	runFinalizationGit(t, repositoryRoot, "add", "--", nextRecordPath)
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed next request")
	seedHead := runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")
	workingPath := "do-work/working/" + credentialRecordName
	workingContents := readFinalizationFile(t, repositoryRoot, workingPath)

	firstManifest := writeFixtureRecordManifest(t, repositoryRoot, "REQ-123", credentialRecordName)
	nextManifest := writeFixtureRecordManifest(t, repositoryRoot, "REQ-124", nextRecordName)
	for _, manifestPath := range []string{firstManifest, nextManifest} {
		if _, _, err := prepareJournal(context.Background(), repositoryRoot, manifestPath); err != nil {
			t.Fatal(err)
		}
	}
	// Refuse the first record for a request-local reason independent of its name,
	// and let recovery set it aside through its normal path before draining the next journal.
	previousHook := afterFinalizationPhase
	t.Cleanup(func() { afterFinalizationPhase = previousHook })
	afterFinalizationPhase = func(phase Phase) error {
		if phase == PhaseLifecycleApplied {
			if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work/archive", credentialRecordName)); err == nil {
				return context.Canceled
			}
		}
		return nil
	}
	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Finalizations) != 2 {
		t.Fatalf("recover two records = %s\n%s", result.Outcome, findingText(result))
	}
	first, next := result.Finalizations[0], result.Finalizations[1]
	if first.RequestID != "REQ-123" || !containsFinalizationReason(first.ReasonCodes, SetAsideReasonCode) ||
		!containsFinalizationReason(first.ReasonCodes, "FINALIZATION-JOURNAL-WRITE") {
		t.Fatalf("first record must be set aside for the injected refusal: %+v", first)
	}
	if next.RequestID != "REQ-124" || next.Phase != string(PhaseCleanupComplete) || len(next.ReasonCodes) != 0 {
		t.Fatalf("next record did not complete: %s\n%s", next.Phase, findingText(result))
	}
	if archive := runFinalizationGit(t, repositoryRoot, "show", "HEAD:do-work/archive/"+nextRecordName); !strings.Contains(archive, "status: completed") {
		t.Fatalf("next record did not commit as completed: %q", archive)
	}
	if got := readFinalizationFile(t, repositoryRoot, workingPath); got != workingContents {
		t.Fatal("next finalization changed the set-aside record")
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain=v1"); strings.TrimSuffix(status, "\n") != " M "+workingPath {
		t.Fatalf("expected only the unstaged set-aside record, got %q", status)
	}
	if commits := runFinalizationGit(t, repositoryRoot, "log", "--format=%H", strings.TrimSpace(seedHead)+"..HEAD", "--", workingPath); commits != "" {
		t.Fatalf("set-aside record was committed: %q", commits)
	}
}

func TestFinalizationPreservesExcludedSecretBesideArchiveAddition(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	const secretPath = "do-work/archive/UR-123/secret.env"
	writeFinalizationFile(t, repositoryRoot, secretPath, "synthetic fixture only\n")
	beforeObjects := repositoryObjectIDs(t, repositoryRoot)
	beforeHead := runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")

	result := runAutoManifest(repositoryRoot, "--manifest", manifestPath)
	if result.Outcome != resultmodel.OutcomeRolledBack || result.Finalization == nil ||
		!containsFinalizationReason(result.Finalization.ReasonCodes, "FINALIZATION-PROTECTED-DECLARED-PATH") {
		t.Fatalf("finalization beside excluded file = %s\n%s", result.Outcome, findingText(result))
	}
	if paths := result.Finalization.BlockedPaths; len(paths) != 1 || paths[0] != "do-work/archive/REQ-720.md" {
		t.Fatalf("expected the archive addition to be protected, got %v", paths)
	}
	if repositoryObjectIDs(t, repositoryRoot) != beforeObjects {
		t.Error("preparing the ambiguity-promoted archive addition wrote Git objects")
	}
	if head := runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"); head != beforeHead {
		t.Fatalf("refusal moved HEAD from %s to %s", beforeHead, head)
	}
	if staged := runFinalizationGit(t, repositoryRoot, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("refusal left staged paths: %q", staged)
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain=v1", "--untracked-files=all", "--", secretPath); strings.TrimSpace(status) != "?? "+secretPath {
		t.Fatalf("protected path must remain untracked, got %q", status)
	}
}

func TestFinalizationIgnoresCredentialNamedEditorSwapFile(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	const swapPath = "do-work/working/.REQ-123-rotate-the-api-credential.md.swp"
	writeFinalizationFile(t, repositoryRoot, swapPath, "editor swap\n")

	result := runAutoManifest(repositoryRoot, "--manifest", manifestPath)
	if result.Outcome != resultmodel.OutcomeSuccess || result.Finalization == nil || result.Finalization.Phase != string(PhaseCleanupComplete) {
		t.Fatalf("finalization beside credential-named swap file = %s\n%s", result.Outcome, findingText(result))
	}
	if status := runFinalizationGit(t, repositoryRoot, "status", "--porcelain=v1", "--untracked-files=all", "--", swapPath); strings.TrimSpace(status) != "?? "+swapPath {
		t.Fatalf("editor swap file must remain untracked and uncommitted, got %q", status)
	}
}

// Pins the 0.342.1 regression: dropping every hidden file under do-work/ also
// dropped a hidden .env, so a plain-named copy of it was committed.
func TestFinalizationRefusesCopyBesideHiddenSecretUnderDoWork(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	manifest, _, err := decodeManifest(repositoryRoot, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	const contents = "synthetic hidden secret fixture\n"
	writeFinalizationFile(t, repositoryRoot, "do-work/archive/UR-123/.env", contents)
	writeFinalizationFile(t, repositoryRoot, "plain-copy.txt", contents)
	manifest.CommitPaths = append(manifest.CommitPaths, "plain-copy.txt")
	beforeHead := runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD")

	result := runAutoManifest(repositoryRoot, "--manifest", writeClosureManifest(t, manifest))
	if result.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("finalization committed a new file beside a hidden secret under do-work/")
	}
	if head := runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"); head != beforeHead {
		t.Fatalf("refusal moved HEAD from %s to %s", beforeHead, head)
	}
}

func seedModifiedCredentialRecord(t *testing.T) string {
	t.Helper()
	repositoryRoot := newFinalizationRepository(t)
	workingPath := "do-work/working/" + credentialRecordName
	writeFinalizationFile(t, repositoryRoot, workingPath, "---\nid: REQ-123\ntitle: Rotate the API credential\nstatus: claimed\n---\n")
	writeFinalizationFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-123: Fixture — writer: host:/repo\n")
	runFinalizationGit(t, repositoryRoot, "add", "--", "do-work")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed credential-named record")
	writeFinalizationFile(t, repositoryRoot, workingPath, readFinalizationFile(t, repositoryRoot, workingPath)+"\n## Review\n\nReviewed on the working record.\n")
	return repositoryRoot
}

func writeFixtureRecordManifest(t *testing.T, repositoryRoot, requestID, recordName string) string {
	t.Helper()
	requestPath := "do-work/working/" + recordName
	const checkpointPath = "do-work/CHECKPOINT.md"
	return writeClosureManifest(t, Manifest{
		RequestID: requestID, RequestPath: requestPath, WriterLabel: "host:/repo",
		Transition: "complete", TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z",
		ExpectedRequestSHA256:    digestFile(t, repositoryRoot, requestPath),
		ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath),
		CommitPaths:              []string{requestPath, "do-work/archive/" + recordName, checkpointPath},
		CommitMessage:            "[" + requestID + "] finalize fixture",
		ProvenanceMode:           ProvenancePrimaryCommit,
	})
}
