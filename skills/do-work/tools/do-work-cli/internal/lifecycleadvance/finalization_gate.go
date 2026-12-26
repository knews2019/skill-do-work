package lifecycleadvance

import (
	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/finalization"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/sharedprimitives"
)

type advanceFinalizationInputs struct {
	requestPath  string
	manifestPath string
}

func executeAdvanceFinalization(executionContext commandruntime.ExecutionContext, projected resultmodel.CommandResult, arguments []string) resultmodel.CommandResult {
	advance := projected.Advance
	inputs, err := parseAdvanceFinalizationInputs(arguments)
	if err != nil {
		return advanceRefusal(advance.RequestID, []string{advance.RequestPath}, "ADVANCE-FINALIZATION-USAGE", err.Error(), advance)
	}
	if inputs.requestPath != "" && inputs.requestPath != advance.RequestPath {
		return advanceRefusal(advance.RequestID, []string{advance.RequestPath, inputs.requestPath}, "ADVANCE-EVIDENCE-MISMATCH", "supplied request path does not match the discovered request", advance)
	}
	if inputs.manifestPath == "" {
		return projected
	}
	advance.NextArgv = []string{}
	advance.MissingEvidence = []resultmodel.AdvanceMissingEvidence{}
	requiredTransition := ""
	if advance.Phase != finalization.CommandFinalize {
		requiredTransition = "fail"
	}
	result := finalization.FinalizeBound(executionContext, inputs.manifestPath, advance.RequestID, advance.RequestPath, requiredTransition)
	if result.Outcome == resultmodel.OutcomeSuccess {
		advance.Phase = finalization.CommandFinalize
		advance.PhaseKind = resultmodel.AdvancePhaseMechanical
	}
	result.Advance = advance
	return result
}

func parseAdvanceFinalizationInputs(arguments []string) (advanceFinalizationInputs, error) {
	options, err := sharedprimitives.ParseOptions(arguments, sharedprimitives.OptionNames{Once: []string{"--request-path", "--finalization-manifest"}})
	return advanceFinalizationInputs{requestPath: options.Value("--request-path"), manifestPath: options.Value("--finalization-manifest")}, err
}
