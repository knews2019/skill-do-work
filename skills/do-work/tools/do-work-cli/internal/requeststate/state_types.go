package requeststate

import (
	"time"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/markdownlinks"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repositorymodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type Transition string

const (
	TransitionClaim                Transition = "claim"
	TransitionRecover              Transition = "recover-claim"
	TransitionUnblock              Transition = "unblock"
	TransitionComplete             Transition = "complete"
	TransitionFail                 Transition = "fail"
	TransitionCancel               Transition = "cancel"
	TransitionHoldArchiveCollision Transition = "hold-archive-collision"
	TransitionHoldDependencyCycle  Transition = "hold-dependency-cycle"
)

type SelectionProvenance string

const (
	ProvenanceDefault    SelectionProvenance = "default"
	ProvenanceExplicit   SelectionProvenance = "explicit-req"
	ProvenanceURExpanded SelectionProvenance = "ur-expanded"
)

type UnblockSource string

const (
	UnblockProbe   UnblockSource = "successful-probe"
	UnblockClarify UnblockSource = "user-via-clarify"
)

type StateOptions struct {
	Transition            Transition
	RequestID             string
	RequestPath           string
	Provenance            SelectionProvenance
	OriginalStatus        string
	ProbeStatus           resultmodel.SelectionProbeStatus
	UnblockRequired       bool
	UnblockSource         UnblockSource
	TerminalStatus        string
	ImplementationHash    string
	FailureError          string
	FailureType           string
	CancellationReason    string
	CancellationSummary   string
	CancellationConfirmed bool
	DependentDisposition  string
	WriterLabel           string
	CheckpointWriter      string
	CheckpointUnlabeled   bool
	CheckpointAbsent      bool
	CheckpointAllEntries  bool
	AssumeSoleWriter      bool
	Now                   time.Time
	DryRun                bool
	Commit                bool
	RecordCommitHashOnly  bool
	// RetryCommand is the command a refusal tells the caller to run again; empty means the transition's own command.
	RetryCommand string
	// AcceptedPreimageDigests maps an exact target path to the hex SHA-256 of
	// dirty tracked bytes a journal recorded as its own preimage. A dirty target
	// whose current bytes hash to its entry is transaction input rather than a
	// refusal; every other dirty target keeps the default refusal.
	AcceptedPreimageDigests map[string]string
	// ResolvedTarget binds an exact request from the supplied repository
	// snapshot. Queue advance uses it only when a recursive collision snapshot
	// intentionally contains another record with the same id.
	ResolvedTarget *repositorymodel.RequestFile
}

type StateRefusal struct {
	Code   string
	Reason string
	Paths  []string
}

type FileMove struct {
	SourcePath      string
	DestinationPath string
	ExpectedBytes   []byte
}

// DocumentRewrite is a planned rewrite of a tracked file the transition does not move: a
// document whose links name a moved file, or the lessons-index row of such a document.
// ExpectedBytes are the bytes the plan read; the write refuses if they changed. The
// shared move-link planner owns the type.
type DocumentRewrite = markdownlinks.DocumentRewrite

type StatePlan struct {
	RepositoryRoot               string
	Transition                   Transition
	Options                      StateOptions
	Target                       *repositorymodel.RequestFile
	SourcePath                   string
	DestinationPath              string
	ExpectedTargetBytes          []byte
	TargetPaths                  []string
	ExistingUntrackedTargetPaths []string
	ExistingDirtyTargetPaths     []string
	CreatedDirectoryPaths        []string
	AdditionalMoves              []FileMove
	CheckpointPath               string
	CheckpointBytes              []byte
	CheckpointExisted            bool
	CalibrationPath              string
	CalibrationBytes             []byte
	CalibrationExisted           bool
	DocumentRewrites             []DocumentRewrite
	Changes                      []resultmodel.RecordedChange
	SkippedWork                  []resultmodel.SkippedWork
	Refusal                      *StateRefusal
}

func (plan StatePlan) Runnable() bool { return plan.Refusal == nil && plan.Target != nil }

// PlannedFileImage is an exact filesystem postcondition emitted by the
// lifecycle planner for a higher-level resumable transaction. A missing image
// is represented by Exists=false; Bytes are otherwise the complete file.
type PlannedFileImage struct {
	Path   string
	Exists bool
	Bytes  []byte
	Mode   uint32
}
