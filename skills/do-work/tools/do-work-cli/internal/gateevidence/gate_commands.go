package gateevidence

import (
	"fmt"
	"strconv"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

const (
	CommandCheckGreenGate  = "check-green-gate"
	CommandRecordGreenGate = "record-green-gate"
)

func Handlers() map[string]commandruntime.CommandHandler {
	return map[string]commandruntime.CommandHandler{
		CommandCheckGreenGate:  handleCheckGreenGate,
		CommandRecordGreenGate: handleRecordGreenGate,
	}
}

func handleCheckGreenGate(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	targetRevisionSpec, gateCommand, err := parseCheckArguments(arguments)
	if err != nil {
		return gateEvidenceFailure(CommandCheckGreenGate, resultmodel.GateEvidenceResult{}, "GATE-EVIDENCE-USAGE", err)
	}
	return greenGateCheckResult(CheckGreenGateAtRevision(executionContext.RepositoryRoot, gateCommand, targetRevisionSpec))
}

// CheckImplementationGate checks the final gate from the integration checkout.
func CheckImplementationGate(repositoryRoot string, gateCommand []string, implementationHash string) resultmodel.CommandResult {
	return greenGateCheckResult(checkGreenGate(repositoryRoot, gateCommand, "", implementationHash))
}

func greenGateCheckResult(evidence resultmodel.GateEvidenceResult, err error) resultmodel.CommandResult {
	if err != nil {
		return gateEvidenceFailure(CommandCheckGreenGate, evidence, "GATE-EVIDENCE-CHECK-FAILED", err)
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, GateEvidence: &evidence}
}

func handleRecordGreenGate(executionContext commandruntime.ExecutionContext, arguments []string) resultmodel.CommandResult {
	gateExitStatus, gateCommand, err := parseRecordArguments(arguments)
	if err != nil {
		return gateEvidenceFailure(CommandRecordGreenGate, resultmodel.GateEvidenceResult{}, "GATE-EVIDENCE-USAGE", err)
	}
	if gateExitStatus != 0 {
		evidence := resultmodel.GateEvidenceResult{
			GateCommand: append([]string(nil), gateCommand...), GateCommandSHA256: GateCommandSHA256(gateCommand),
			GateExitStatus: gateExitStatus, State: resultmodel.GateEvidenceNotGreen, MatchBasis: "none",
		}
		verificationArgv := append([]string{"do-work-cli", "--format", "json", CommandCheckGreenGate, "--"}, gateCommand...)
		finding := resultmodel.CommandFinding{
			Code: "GATE-EVIDENCE-NOT-GREEN", Severity: resultmodel.SeverityError,
			Evidence:   []string{fmt.Sprintf("direct gate exit status was %d; green evidence was not written", gateExitStatus)},
			Fixability: resultmodel.FixabilityRefused, AutomationStopReason: "only a direct zero gate exit authorizes a green record",
			NextArgv: append([]string(nil), gateCommand...), VerificationArgv: verificationArgv,
		}
		return resultmodel.CommandResult{Outcome: resultmodel.OutcomeRefused, Findings: []resultmodel.CommandFinding{finding}, GateEvidence: &evidence}
	}
	evidence, err := RecordGreenGate(executionContext.RepositoryRoot, gateCommand)
	if err != nil {
		return gateEvidenceFailure(CommandRecordGreenGate, evidence, "GATE-EVIDENCE-RECORD-FAILED", err)
	}
	change := resultmodel.RecordedChange{Path: evidence.RecordPath, Kind: "git-private", Detail: "recorded the current revision for the exact green gate argv"}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeSuccess, Changes: []resultmodel.RecordedChange{change}, GateEvidence: &evidence}
}

// parseCheckArguments accepts an optional --at-revision before the mandatory `--`
// separator. The returned specification is empty when the caller wants HEAD.
func parseCheckArguments(arguments []string) (string, []string, error) {
	options, err := sharedprimitives.ParseOptions(arguments, sharedprimitives.OptionNames{Once: []string{"--at-revision"}, Trailing: true})
	if err != nil {
		return "", nil, err
	}
	if len(options.Trailing) == 0 {
		return "", nil, fmt.Errorf("the gate argv after -- is required")
	}
	return options.Value("--at-revision"), options.Trailing, nil
}

func parseRecordArguments(arguments []string) (int, []string, error) {
	options, err := sharedprimitives.ParseOptions(arguments, sharedprimitives.OptionNames{Once: []string{"--gate-exit-status"}, Trailing: true})
	if err != nil {
		return 0, nil, err
	}
	if !options.Given("--gate-exit-status") || len(options.Trailing) == 0 {
		return 0, nil, fmt.Errorf("--gate-exit-status and the gate argv after -- are required")
	}
	gateExitStatus, err := strconv.Atoi(options.Value("--gate-exit-status"))
	if err != nil {
		return 0, nil, fmt.Errorf("--gate-exit-status requires an integer")
	}
	return gateExitStatus, options.Trailing, nil
}

func gateEvidenceFailure(commandName string, evidence resultmodel.GateEvidenceResult, code string, err error) resultmodel.CommandResult {
	if evidence.State == "" {
		evidence.State = resultmodel.GateEvidenceInvalidRecord
	}
	if evidence.MatchBasis == "" {
		evidence.MatchBasis = "none"
	}
	finding := resultmodel.CommandFinding{
		Code: code, Severity: resultmodel.SeverityError, Evidence: []string{err.Error()},
		Fixability: resultmodel.FixabilityManual, AutomationStopReason: "green-gate evidence is unverifiable",
		NextArgv: []string{"git", "status", "--short"}, VerificationArgv: []string{"git", "rev-parse", "--verify", "HEAD"},
	}
	if code == "GATE-EVIDENCE-USAGE" {
		finding.AutomationStopReason = "the command line is invalid"
		finding.NextArgv = []string{"do-work-cli", commandName, "--", "<gate argv...>"}
		finding.VerificationArgv = []string{"do-work-cli", "--format", "json", commandName, "--", "<gate argv...>"}
	}
	return resultmodel.CommandResult{Outcome: resultmodel.OutcomeFailure, Findings: []resultmodel.CommandFinding{finding}, GateEvidence: &evidence}
}
