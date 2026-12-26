package finalization

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/nextselection"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestRecoverFinalizationAcceptsCoherentClaimOnlyTopology(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "do-work/queue/REQ-699.md", "---\nid: REQ-699\ntitle: Claim-only fixture\nstatus: pending\n---\n")
	writeFinalizationFile(t, repositoryRoot, "do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "claim-only fixture")
	claim := requeststate.Handlers()["claim"](commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{
		"REQ-699", "--request-path", "do-work/queue/REQ-699.md", "--provenance", "explicit-req", "--writer", "host:/repo", "--at", "2026-09-02T01:00:00Z",
	})
	if claim.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("claim fixture = %#v", claim)
	}

	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Finalizations) != 0 {
		t.Fatalf("claim-only topology was mistaken for finalization: %#v", result)
	}
}

func TestValidateManifestRequiresExplicitProvenanceMode(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "seed.txt", "seed\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	manifest := Manifest{
		RequestID: "REQ-701", RequestPath: "do-work/working/REQ-701.md", WriterLabel: "writer", Transition: "complete",
		TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: strings.Repeat("a", 64),
		ExpectedCheckpointSHA256: strings.Repeat("b", 64), CommitPaths: []string{"seed.txt"}, CommitMessage: "fixture",
	}
	if err := validateManifest(repositoryRoot, manifest); err == nil || !strings.Contains(err.Error(), "provenance_mode") {
		t.Fatalf("missing provenance mode error = %v", err)
	}
	manifest.ProvenanceMode = ProvenancePrimaryCommit
	manifest.ImplementationHash = "abcdef0"
	if err := validateManifest(repositoryRoot, manifest); err == nil || !strings.Contains(err.Error(), "forbids") {
		t.Fatalf("primary hash error = %v", err)
	}
	manifest.ProvenanceMode = ProvenanceSuppliedCommit
	manifest.ImplementationHash = strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "--short", "HEAD"))
	if err := validateManifest(repositoryRoot, manifest); err != nil {
		t.Fatalf("valid supplied commit refused: %v", err)
	}
	manifest.ImplementationHash = "ABCDEF0"
	if err := validateManifest(repositoryRoot, manifest); err == nil || !strings.Contains(err.Error(), "lowercase") {
		t.Fatalf("uppercase supplied hash error = %v", err)
	}
}

func TestMatchingHeadCommitUsesPreparedDiffIdentityAcrossLaterCommit(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "owned.txt", "before\n")
	writeFinalizationFile(t, repositoryRoot, "later.txt", "before\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	writeFinalizationFile(t, repositoryRoot, "owned.txt", "after\n")
	preparedHead, preparedDiff, err := preparedCommitIdentity(repositoryRoot, []string{"owned.txt"})
	if err != nil {
		t.Fatal(err)
	}
	runFinalizationGit(t, repositoryRoot, "add", "owned.txt")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "primary")
	primaryCommit := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	writeFinalizationFile(t, repositoryRoot, "later.txt", "after\n")
	runFinalizationGit(t, repositoryRoot, "add", "later.txt")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "later")

	journal := &Journal{PreparedHead: preparedHead, PreparedDiffSHA256: preparedDiff, EffectiveCommitPaths: []string{"owned.txt"}}
	if matched, ok := matchingHeadCommit(repositoryRoot, journal); !ok || matched != primaryCommit {
		t.Fatalf("matched commit = %q, %t; want %q", matched, ok, primaryCommit)
	}
}

func TestRecoverFinalizationLeavesUnjournaledProjectAndReleaseEditsByteIdentical(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	archivePath := "do-work/archive/REQ-705-fixture.md"
	writeFinalizationFile(t, repositoryRoot, archivePath, "---\nid: REQ-705\ntitle: Fixture\nstatus: completed\ncompleted_at: 2026-09-02T09:00:00Z\ncommit:\n---\n\n## Implementation Summary\n- `owned.txt` (modified)\n")
	writeFinalizationFile(t, repositoryRoot, "owned.txt", "one\ntwo\nthree\nfour\nfive\n")
	writeFinalizationFile(t, repositoryRoot, "CHANGELOG.md", "# Changelog\n\n## 1.0.0\n")
	writeFinalizationFile(t, repositoryRoot, "package-lock.json", "{\"version\":\"1.0.0\"}\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	writeFinalizationFile(t, repositoryRoot, "owned.txt", "ONE\ntwo\nthree\nfour\nFIVE\n")
	writeFinalizationFile(t, repositoryRoot, "CHANGELOG.md", "# Changelog\n\n## 1.0.1\n\nUnrelated changes.\n")
	writeFinalizationFile(t, repositoryRoot, "package-lock.json", "{\"version\":\"1.0.1\"}\n")
	before := runFinalizationGit(t, repositoryRoot, "diff", "--binary")
	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Finalizations) != 0 {
		t.Fatalf("unexpected recovery: %#v", result)
	}
	if got := runFinalizationGit(t, repositoryRoot, "diff", "--binary"); got != before {
		t.Fatalf("recovery changed project or release edits:\n%s", got)
	}
}

func TestMatchingHeadCommitSearchesPastEarlierIndependentGroup(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "group-a.txt", "before\n")
	writeFinalizationFile(t, repositoryRoot, "group-b.txt", "before\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	preparedHead := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))
	writeFinalizationFile(t, repositoryRoot, "group-b.txt", "after\n")
	_, preparedDiff, err := preparedCommitIdentity(repositoryRoot, []string{"group-b.txt"})
	if err != nil {
		t.Fatal(err)
	}
	writeFinalizationFile(t, repositoryRoot, "group-a.txt", "after\n")
	runFinalizationGit(t, repositoryRoot, "add", "group-a.txt")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "group a")
	runFinalizationGit(t, repositoryRoot, "add", "group-b.txt")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "group b")
	targetCommit := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", "HEAD"))

	journal := &Journal{PreparedHead: preparedHead, PreparedDiffSHA256: preparedDiff, EffectiveCommitPaths: []string{"group-b.txt"}}
	if matched, ok := matchingHeadCommit(repositoryRoot, journal); !ok || matched != targetCommit {
		t.Fatalf("matched commit = %q, %t; want later target %q", matched, ok, targetCommit)
	}
}

func TestRecoverFinalizationResumesEveryDurablePhaseExactlyOnce(t *testing.T) {
	phases := []Phase{PhasePrepared, PhaseLifecycleApplied, PhaseReleaseApplied, PhasePrimaryCommitted, PhaseMetadataCommitted, PhaseVerified, PhaseCleanupComplete}
	for _, interruptedPhase := range phases {
		t.Run(string(interruptedPhase), func(t *testing.T) {
			repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
			if interruptedPhase == PhasePrepared {
				if _, resumed, err := prepareJournal(context.Background(), repositoryRoot, manifestPath); err != nil || resumed {
					t.Fatalf("prepare interruption setup: resumed=%t err=%v", resumed, err)
				}
			} else {
				previousHook := afterFinalizationPhase
				afterFinalizationPhase = func(phase Phase) error {
					if phase == interruptedPhase {
						return context.Canceled
					}
					return nil
				}
				first := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
				afterFinalizationPhase = previousHook
				t.Cleanup(func() { afterFinalizationPhase = previousHook })
				if first.Outcome == resultmodel.OutcomeSuccess {
					t.Fatalf("interruption at %s unexpectedly succeeded", interruptedPhase)
				}
			}
			recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
			if recovered.Outcome != resultmodel.OutcomeSuccess || len(recovered.Finalizations) != 1 || recovered.Finalizations[0].Phase != string(PhaseCleanupComplete) {
				t.Fatalf("recovery from %s = %#v", interruptedPhase, recovered)
			}
			if interruptedPhase == PhasePrimaryCommitted && recovered.Finalizations[0].CreatedPrimaryCommit != "" {
				t.Fatalf("settled pre-existing primary was reported as created this invocation: %#v", recovered.Finalizations[0])
			}
			if got := strings.Count(readFinalizationFile(t, repositoryRoot, "do-work/archive/REQ-720.md"), "commit:"); got != 1 {
				t.Fatalf("phase %s provenance field count = %d", interruptedPhase, got)
			}
			if second := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil); second.Outcome != resultmodel.OutcomeSuccess || len(second.Finalizations) != 0 {
				t.Fatalf("phase %s second recovery = %#v", interruptedPhase, second)
			}
		})
	}
}

func TestFinalizeSupportsSuppliedWorktreeProvenanceWithoutMetadataCommit(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenanceSuppliedCommit)
	result := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
	if result.Outcome != resultmodel.OutcomeSuccess || len(result.Finalizations) != 1 {
		t.Fatalf("supplied provenance result = %#v", result)
	}
	record := result.Finalizations[0]
	if record.Phase != string(PhaseCleanupComplete) || record.PrimaryCommit == "" || record.CreatedPrimaryCommit == "" || record.MetadataCommit != "" || record.CreatedMetadataCommit != "" {
		t.Fatalf("supplied provenance record = %#v", record)
	}
	archived := readFinalizationFile(t, repositoryRoot, "do-work/archive/REQ-720.md")
	seedCommit := strings.TrimSpace(runFinalizationGit(t, repositoryRoot, "rev-parse", record.PrimaryCommit+"^"))
	if !strings.Contains(archived, "commit: "+seedCommit[:12]) {
		t.Fatalf("supplied implementation hash missing:\n%s", archived)
	}
}

func TestFinalizeFailureReportsTerminalCleanupWithoutProvenanceMetadata(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	requestPath := "do-work/working/REQ-725.md"
	checkpointPath := "do-work/CHECKPOINT.md"
	writeFinalizationFile(t, repositoryRoot, requestPath, "---\nid: REQ-725\ntitle: Failure fixture\nstatus: claimed\nclaimed_at: 2026-09-02T08:00:00Z\n---\n")
	writeFinalizationFile(t, repositoryRoot, checkpointPath, "# Session Checkpoint\n\n## In Progress (interrupted)\n\n- REQ-725: Failure fixture — writer: host:/repo\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	manifest := Manifest{RequestID: "REQ-725", RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "fail", FailureError: "fixture failure", FailureType: "code", CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: digestFile(t, repositoryRoot, requestPath), ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath), CommitPaths: []string{requestPath, "do-work/archive/REQ-725.md", checkpointPath}, CommitMessage: "[REQ-725] finalize failure fixture", ProvenanceMode: ProvenancePrimaryCommit}
	manifestPath := filepath.Join(t.TempDir(), "failure.json")
	contents, _ := json.Marshal(manifest)
	if err := os.WriteFile(manifestPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	result := handleFinalize(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, []string{"--manifest", manifestPath})
	if result.Outcome != resultmodel.OutcomeSuccess || result.Finalization == nil || result.Finalization.TerminalStatus != "failed" || result.Finalization.Phase != string(PhaseCleanupComplete) || result.Finalization.MetadataCommit != "" {
		t.Fatalf("failed finalization result = %#v", result)
	}
}

func TestRecoverFinalizationRefusesCorruptJournalImage(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	if _, _, err := prepareJournal(context.Background(), repositoryRoot, manifestPath); err != nil {
		t.Fatal(err)
	}
	writeFinalizationFile(t, repositoryRoot, "do-work/working/REQ-720.md", "corrupt outside journal images\n")
	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if result.Outcome != resultmodel.OutcomeRefused || result.Finalization == nil || len(result.Finalization.ReasonCodes) < 1 || result.Finalization.ReasonCodes[0] != "FINALIZATION-LIFECYCLE-CONFLICT" {
		t.Fatalf("corrupt image result = %#v", result)
	}
}

func TestReadJournalRejectsCorruptStoredImage(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	journal, _, err := prepareJournal(context.Background(), repositoryRoot, manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	journal.LifecyclePostimages[0].Bytes = append(journal.LifecyclePostimages[0].Bytes, []byte("corrupt")...)
	contents, _ := json.Marshal(journal)
	if err := os.WriteFile(journal.JournalPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readJournal(repositoryRoot, journal.JournalPath); err == nil || !strings.Contains(err.Error(), "integrity") {
		t.Fatalf("corrupt stored image error = %v", err)
	}
}

func TestVerifyFinalStateAllowsProvenanceAfterReleaseStamp(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	archivePath := "do-work/archive/REQ-726.md"
	beforeProvenance := "---\nid: REQ-726\nstatus: completed\ncompleted_at: 2026-09-02T09:00:00Z\nrelease_at: 2026-09-02T09:05:00Z\ncommit:\n---\n"
	afterProvenance := strings.Replace(beforeProvenance, "commit:\n", "commit: abcdef0\n", 1)
	writeFinalizationFile(t, repositoryRoot, archivePath, afterProvenance)
	writeFinalizationFile(t, repositoryRoot, "VERSION", "1.0.1\n")
	journal := &Journal{ArchivedPath: archivePath, PrimaryCommit: "abcdef0", Manifest: Manifest{RequestID: "REQ-726", Transition: "complete", TerminalStatus: "completed", ReleaseAt: "2026-09-02T09:05:00Z"}, ReleasePostimages: []FileImage{{Path: archivePath, Exists: true, Bytes: []byte(beforeProvenance), Mode: 0o644}, {Path: "VERSION", Exists: true, Bytes: []byte("1.0.1\n"), Mode: 0o644}}}
	if err := verifyFinalState(repositoryRoot, journal); err != nil {
		t.Fatalf("release verification rejected provenance-only archive delta: %v", err)
	}
}

func seedPlannedFinalization(t *testing.T, provenanceMode string) (string, string) {
	t.Helper()
	initPlannedFinalizationTemplate(t)
	repositoryRoot := t.TempDir()
	if err := os.CopyFS(repositoryRoot, os.DirFS(plannedFinalizationTemplateRoot)); err != nil {
		t.Fatalf("copy planned finalization template: %v", err)
	}
	requestPath := "do-work/working/REQ-720.md"
	checkpointPath := "do-work/CHECKPOINT.md"
	manifest := Manifest{
		RequestID: "REQ-720", RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "complete", TerminalStatus: "completed",
		CompletedAt: "2026-09-02T09:00:00Z", ExpectedRequestSHA256: plannedFinalizationRequestSHA256, ExpectedCheckpointSHA256: plannedFinalizationCheckpointSHA256,
		CommitPaths: []string{requestPath, "do-work/archive/REQ-720.md", checkpointPath, "implementation.txt"}, CommitMessage: "[REQ-720] finalize planned fixture", ProvenanceMode: provenanceMode,
	}
	if provenanceMode == ProvenanceSuppliedCommit {
		manifest.ImplementationHash = plannedFinalizationSeedCommit
	}
	manifestPath := filepath.Join(t.TempDir(), "manifest.json")
	contents, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, contents, 0o600); err != nil {
		t.Fatal(err)
	}
	return repositoryRoot, manifestPath
}

func TestRecoverFinalizationPreservesAndMatchesPrivateFileModeInLifecyclePostimages(t *testing.T) {
	repositoryRoot, manifestPath := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	requestPath := "do-work/working/REQ-720.md"
	reqAbs := filepath.Join(repositoryRoot, filepath.FromSlash(requestPath))
	if err := os.Chmod(reqAbs, 0o600); err != nil {
		t.Fatal(err)
	}

	journal, resumed, err := prepareJournal(context.Background(), repositoryRoot, manifestPath)
	if err != nil || resumed {
		t.Fatalf("prepare: resumed=%t, err=%v", resumed, err)
	}

	plan, err := lifecyclePlan(repositoryRoot, journal.Manifest, journal.LifecyclePreimages)
	if err != nil {
		t.Fatal(err)
	}
	applied := requeststate.ApplyPlan(context.Background(), plan)
	if applied.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("apply failed: %#v", applied)
	}

	archiveAbs := filepath.Join(repositoryRoot, "do-work", "archive", "REQ-720.md")
	info, err := os.Lstat(archiveAbs)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("archived file mode = %o, want 0600", info.Mode().Perm())
	}

	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if recovered.Outcome != resultmodel.OutcomeSuccess || len(recovered.Finalizations) != 1 || recovered.Finalizations[0].Phase != string(PhaseCleanupComplete) {
		t.Fatalf("recovery failed: %#v", recovered)
	}
}

// REQ-515: one refused record is that REQ's exclusion, not the run's stop. The
// fixture is REQ-456's shape — a journal that cannot finish its tail while a
// second, unrelated journal is perfectly finishable. Before this REQ, recovery
// returned at the first refusal and the second REQ never ran.
func TestRecoverFinalizationSetsAsideRefusedRecordAndFinishesTheRest(t *testing.T) {
	repositoryRoot := seedTwoPlannedFinalizations(t)
	previousHook := afterFinalizationPhase
	afterFinalizationPhase = func(phase Phase) error {
		if phase != PhaseLifecycleApplied {
			return nil
		}
		if _, err := os.Stat(filepath.Join(repositoryRoot, "do-work", "archive", "REQ-720.md")); err == nil {
			return context.Canceled
		}
		return nil
	}
	t.Cleanup(func() { afterFinalizationPhase = previousHook })

	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	afterFinalizationPhase = previousHook
	if recovered.Outcome != resultmodel.OutcomeSuccess {
		t.Fatalf("a REQ-scoped refusal stopped the whole recovery: %#v", recovered)
	}
	if len(recovered.Finalizations) != 2 {
		t.Fatalf("mixed recovery must report both records, got %#v", recovered.Finalizations)
	}
	setAside, settled := recovered.Finalizations[0], recovered.Finalizations[1]
	if setAside.RequestID != "REQ-720" || settled.RequestID != "REQ-721" {
		t.Fatalf("record order = %q, %q", setAside.RequestID, settled.RequestID)
	}
	if !containsFinalizationReason(setAside.ReasonCodes, SetAsideReasonCode) {
		t.Fatalf("set-aside record must carry %s: %#v", SetAsideReasonCode, setAside)
	}
	if !containsFinalizationReason(setAside.ReasonCodes, "FINALIZATION-JOURNAL-WRITE") {
		t.Fatalf("set-aside record must keep the refusal's own reason code: %#v", setAside)
	}
	if len(setAside.NextArgv) != 0 {
		t.Fatalf("a set-aside names no next verb of its own (REQ-514): %#v", setAside.NextArgv)
	}
	if settled.Phase != string(PhaseCleanupComplete) || len(settled.ReasonCodes) != 0 || len(settled.BlockedPaths) != 0 {
		t.Fatalf("the clean record did not settle: %#v", settled)
	}

	setAsideFinding := resultmodel.CommandFinding{}
	for _, finding := range recovered.Findings {
		if finding.Code == SetAsideReasonCode {
			setAsideFinding = finding
		}
	}
	if len(setAsideFinding.AffectedIDs) != 1 || setAsideFinding.AffectedIDs[0] != "REQ-720" {
		t.Fatalf("the set-aside finding must name the one REQ it excludes: %#v", setAsideFinding)
	}
	if setAsideFinding.AutomationStopReason == "" || len(setAsideFinding.NextArgv) != 0 {
		t.Fatalf("set-aside finding shape = %#v", setAsideFinding)
	}

	selected := nextselection.Handlers()[nextselection.CommandNext](commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if selected.Outcome != resultmodel.OutcomeSuccess || len(selected.Selected) != 1 || selected.Selected[0].RequestID != "REQ-722" {
		t.Fatalf("selection after a set-aside = %#v", selected)
	}
}

// REQ-515: shared-target dirt is the one stop the loop still takes. The Git
// index belongs to the repository, not to the REQ whose journal happened to
// reach it first, so recovery refuses the whole run instead of excluding that
// REQ and draining the next journal into the same dirt.
func TestRecoverFinalizationStopsOnSharedDirtInsteadOfSettingOneRequestAside(t *testing.T) {
	repositoryRoot := seedTwoPlannedFinalizations(t)
	writeFinalizationFile(t, repositoryRoot, "foreign.txt", "another session staged this\n")
	runFinalizationGit(t, repositoryRoot, "add", "foreign.txt")

	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	if recovered.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("shared dirt no REQ owns must stop the run: %#v", recovered)
	}
	if len(recovered.Finalizations) != 1 {
		t.Fatalf("the run must stop at the shared refusal, not drain the rest: %#v", recovered.Finalizations)
	}
	stopped := recovered.Finalizations[0]
	if containsFinalizationReason(stopped.ReasonCodes, SetAsideReasonCode) {
		t.Fatalf("shared dirt must not become one REQ's exclusion: %#v", stopped)
	}
	if !containsFinalizationReason(stopped.ReasonCodes, "FINALIZATION-DIRTY-INDEX") {
		t.Fatalf("the refusal must keep its own reason code: %#v", stopped)
	}
	sharedFinding := resultmodel.CommandFinding{}
	for _, finding := range recovered.Findings {
		if finding.Code == "FINALIZATION-DIRTY-INDEX" {
			sharedFinding = finding
		}
	}
	if len(sharedFinding.AffectedIDs) != 0 {
		t.Fatalf("a shared cause names no owning REQ: %#v", sharedFinding)
	}
	if len(sharedFinding.NextArgv) == 0 || containsArgument(sharedFinding.NextArgv, CommandRecoverFinalization) {
		t.Fatalf("a global stop names a resolving verb other than the one that refused: %#v", sharedFinding.NextArgv)
	}
}

func TestRollbackLeavesAnArchiveRestagedDuringFinalization(t *testing.T) {
	root, manifest := seedPlannedFinalization(t, ProvenancePrimaryCommit)
	journal, _, err := prepareJournal(context.Background(), root, manifest)
	if err != nil {
		t.Fatal(err)
	}
	previous := afterFinalizationPhase
	t.Cleanup(func() { afterFinalizationPhase = previous })
	afterFinalizationPhase = func(phase Phase) error {
		if phase != PhaseReleaseApplied {
			return nil
		}
		archive := readFinalizationFile(t, root, journal.ArchivedPath)
		writeFinalizationFile(t, root, journal.ArchivedPath, "private draft\n")
		runFinalizationGit(t, root, "add", "--", journal.ArchivedPath)
		writeFinalizationFile(t, root, journal.ArchivedPath, archive)
		return nil
	}

	result := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: root}, nil)
	if result.Outcome == resultmodel.OutcomeSuccess || len(result.Findings) != 1 || result.Findings[0].Code != "FINALIZATION-DIRTY-INDEX" ||
		len(result.Findings[0].AffectedPaths) != 1 || result.Findings[0].AffectedPaths[0] != journal.ArchivedPath {
		t.Fatalf("missed a late staged edit: %+v", result.Findings)
	}
	if got := runFinalizationGit(t, root, "show", ":"+journal.ArchivedPath); got != "private draft\n" {
		t.Fatalf("rollback replaced a private index entry: %q", got)
	}
}

// REQ-515: an incomplete rollback is residue on paths the next claim would
// write through, so it stops the run even though the refusal names one REQ.
// This is the one false branch of the ownership gate that was live before this
// REQ and untested until now.
func TestRecoverFinalizationStopsWhenRollbackLeavesResidue(t *testing.T) {
	repositoryRoot := seedTwoPlannedFinalizations(t)
	previousHook := afterFinalizationPhase
	afterFinalizationPhase = func(phase Phase) error {
		if phase != PhaseLifecycleApplied {
			return nil
		}
		archivePath := filepath.Join(repositoryRoot, "do-work", "archive", "REQ-720.md")
		if _, err := os.Stat(archivePath); err != nil {
			return nil
		}
		// Dirty the file the rollback has to restore exactly, so the rollback
		// cannot converge and the record ends with residue on disk.
		if err := os.WriteFile(archivePath, []byte("edited outside the journal\n"), 0o600); err != nil {
			return err
		}
		return context.Canceled
	}
	t.Cleanup(func() { afterFinalizationPhase = previousHook })

	recovered := handleRecoverFinalization(commandruntime.ExecutionContext{RepositoryRoot: repositoryRoot}, nil)
	afterFinalizationPhase = previousHook
	if recovered.Outcome == resultmodel.OutcomeSuccess {
		t.Fatalf("residue on disk must stop the run: %#v", recovered)
	}
	if len(recovered.Finalizations) != 1 {
		t.Fatalf("the run must stop at the incomplete rollback: %#v", recovered.Finalizations)
	}
	stopped := recovered.Finalizations[0]
	if containsFinalizationReason(stopped.ReasonCodes, SetAsideReasonCode) {
		t.Fatalf("an incomplete rollback is not a clean exclusion: %#v", stopped)
	}
	if !containsFinalizationReason(stopped.ReasonCodes, "FINALIZATION-ROLLBACK-INCOMPLETE") {
		t.Fatalf("the record must say the rollback left residue: %#v", stopped)
	}
}

func containsArgument(argv []string, wanted string) bool {
	for _, argument := range argv {
		if argument == wanted {
			return true
		}
	}
	return false
}

func containsFinalizationReason(reasonCodes []string, wanted string) bool {
	for _, code := range reasonCodes {
		if code == wanted {
			return true
		}
	}
	return false
}

// seedTwoPlannedFinalizations leaves two prepared journals plus one untouched
// pending REQ, so a run that sets the first journal aside can still be seen to
// finish the second and select the third.
func seedTwoPlannedFinalizations(t *testing.T) string {
	t.Helper()
	repositoryRoot := newFinalizationRepository(t)
	checkpointPath := "do-work/CHECKPOINT.md"
	checkpoint := "# Session Checkpoint\n\n## In Progress (interrupted)\n\n" +
		"- REQ-720: First fixture — claimed now — writer: host:/repo\n" +
		"- REQ-721: Second fixture — claimed now — writer: host:/repo\n"
	writeFinalizationFile(t, repositoryRoot, checkpointPath, checkpoint)
	writeFinalizationFile(t, repositoryRoot, "do-work/queue/REQ-722-next.md", "---\nid: REQ-722\ntitle: Next fixture\nstatus: pending\n---\n")
	for _, requestID := range []string{"REQ-720", "REQ-721"} {
		ownedPath := strings.ToLower(requestID) + ".txt"
		writeFinalizationFile(t, repositoryRoot, "do-work/working/"+requestID+".md",
			"---\nid: "+requestID+"\ntitle: Planned fixture\nstatus: claimed\nclaimed_at: 2026-09-02T08:00:00Z\ncommit:\n---\n\n## Implementation Summary\n- `"+ownedPath+"` (modified)\n")
		writeFinalizationFile(t, repositoryRoot, ownedPath, "before\n")
	}
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "seed")
	for _, requestID := range []string{"REQ-720", "REQ-721"} {
		ownedPath := strings.ToLower(requestID) + ".txt"
		writeFinalizationFile(t, repositoryRoot, ownedPath, "after\n")
	}
	for _, requestID := range []string{"REQ-720", "REQ-721"} {
		requestPath := "do-work/working/" + requestID + ".md"
		manifest := Manifest{
			RequestID: requestID, RequestPath: requestPath, WriterLabel: "host:/repo", Transition: "complete",
			TerminalStatus: "completed", CompletedAt: "2026-09-02T09:00:00Z",
			ExpectedRequestSHA256:    digestFile(t, repositoryRoot, requestPath),
			ExpectedCheckpointSHA256: digestFile(t, repositoryRoot, checkpointPath),
			CommitPaths: []string{requestPath, "do-work/archive/" + requestID + ".md", checkpointPath,
				strings.ToLower(requestID) + ".txt"},
			CommitMessage: "[" + requestID + "] finalize planned fixture", ProvenanceMode: ProvenancePrimaryCommit,
		}
		manifestPath := filepath.Join(t.TempDir(), requestID+"-manifest.json")
		contents, err := json.Marshal(manifest)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifestPath, contents, 0o600); err != nil {
			t.Fatal(err)
		}
		if _, _, err := prepareJournal(context.Background(), repositoryRoot, manifestPath); err != nil {
			t.Fatal(err)
		}
	}
	return repositoryRoot
}

func TestPreparedRecoveryTemplateIsolation(t *testing.T) {
	t.Run("planned finalization template isolation", func(t *testing.T) {
		repo1, manifestPath1 := seedPlannedFinalization(t, ProvenancePrimaryCommit)
		repo2, _ := seedPlannedFinalization(t, ProvenancePrimaryCommit)

		// Mutate repo1: modify implementation, add new file, commit
		writeFinalizationFile(t, repo1, "implementation.txt", "mutated 1\n")
		writeFinalizationFile(t, repo1, "extra-1.txt", "extra\n")
		runFinalizationGit(t, repo1, "add", ".")
		runFinalizationGit(t, repo1, "commit", "-qm", "commit 1")

		// Verify repo2 is completely unaffected
		if got := readFinalizationFile(t, repo2, "implementation.txt"); got != "after\n" {
			t.Fatalf("repo2 implementation.txt leaked mutation: %q", got)
		}
		if _, err := os.Stat(filepath.Join(repo2, "extra-1.txt")); !os.IsNotExist(err) {
			t.Fatalf("repo2 contains repo1's new file: %v", err)
		}
		if head2 := strings.TrimSpace(runFinalizationGit(t, repo2, "log", "-1", "--format=%s")); head2 != "seed" {
			t.Fatalf("repo2 head commit changed: %q", head2)
		}

		// Verify template root is untouched
		if got := readFinalizationFile(t, plannedFinalizationTemplateRoot, "implementation.txt"); got != "after\n" {
			t.Fatalf("template implementation.txt was mutated: %q", got)
		}
		if _, err := os.Stat(filepath.Join(plannedFinalizationTemplateRoot, "extra-1.txt")); !os.IsNotExist(err) {
			t.Fatalf("template root contains repo1's new file: %v", err)
		}

		// Verify manifest1 is valid and points to repo1
		var m1 Manifest
		data, err := os.ReadFile(manifestPath1)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(data, &m1); err != nil {
			t.Fatal(err)
		}
		if m1.RequestID != "REQ-720" || m1.ProvenanceMode != ProvenancePrimaryCommit {
			t.Fatalf("unexpected manifest1: %#v", m1)
		}
	})
}

func TestDiscoverySessionMemoizationAndInvalidation(t *testing.T) {
	repositoryRoot := newFinalizationRepository(t)
	writeFinalizationFile(t, repositoryRoot, "version.txt", "1.0.0\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "initial version")

	session1 := newDiscoverySession(repositoryRoot)
	img1, err := session1.headFileImage("version.txt")
	if err != nil || !img1.Exists || string(img1.Bytes) != "1.0.0\n" {
		t.Fatalf("session1 headFileImage version.txt = %#v, err = %v", img1, err)
	}

	// Repeated call must return memoized image
	img1Repeat, err := session1.headFileImage("version.txt")
	if err != nil || !img1Repeat.Exists || string(img1Repeat.Bytes) != "1.0.0\n" {
		t.Fatalf("session1 repeated headFileImage version.txt = %#v", img1Repeat)
	}

	// Non-existent path returns Exists: false and is memoized
	imgMissing, err := session1.headFileImage("missing.txt")
	if err != nil || imgMissing.Exists {
		t.Fatalf("session1 missing.txt = %#v", imgMissing)
	}
	if _, ok := session1.headImages["missing.txt"]; !ok {
		t.Fatalf("session1 did not memoize missing.txt")
	}

	// Now commit an update: HEAD changes
	writeFinalizationFile(t, repositoryRoot, "version.txt", "2.0.0\n")
	runFinalizationGit(t, repositoryRoot, "add", ".")
	runFinalizationGit(t, repositoryRoot, "commit", "-qm", "update version")

	// Session 1 is pinned to its initial commit
	imgOld, err := session1.headFileImage("version.txt")
	if err != nil || string(imgOld.Bytes) != "1.0.0\n" {
		t.Fatalf("session1 was not pinned to its commit: %s", string(imgOld.Bytes))
	}

	// Session 2 created after commit gets new HEAD and sees the new contents
	session2 := newDiscoverySession(repositoryRoot)
	img2, err := session2.headFileImage("version.txt")
	if err != nil || !img2.Exists || string(img2.Bytes) != "2.0.0\n" {
		t.Fatalf("session2 headFileImage version.txt = %#v, err = %v", img2, err)
	}
}
