package commandruntime

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

type ExecutionContext struct {
	RepositoryRoot string
	Format         resultmodel.OutputFormat
}

type CommandHandler func(ExecutionContext, []string) resultmodel.CommandResult

type CommandRuntime struct {
	output   io.Writer
	handlers map[string]CommandHandler
}

func NewRuntime(output io.Writer, handlers map[string]CommandHandler) *CommandRuntime {
	if output == nil {
		output = io.Discard
	}
	if handlers == nil {
		handlers = map[string]CommandHandler{}
	}
	return &CommandRuntime{output: output, handlers: handlers}
}

func (runtime *CommandRuntime) Run(arguments []string) int {
	context, command, commandArgs, parseFinding := runtime.parseGlobalOptions(arguments)
	if parseFinding != nil {
		return runtime.writeResult(context.Format, resultmodel.CommandResult{
			Command:        command,
			Outcome:        resultmodel.OutcomeFailure,
			RepositoryRoot: context.RepositoryRoot,
			Findings:       []resultmodel.CommandFinding{*parseFinding},
		})
	}
	if command == "help" {
		return runtime.writeResult(context.Format, runtime.helpResult(context, scanForCommandToken(commandArgs)))
	}
	handler, exists := runtime.handlers[command]
	if !exists || asksForHelp(commandArgs) {
		return runtime.writeResult(context.Format, runtime.helpResult(context, command))
	}
	result := handler(context, commandArgs)
	result.Command = command
	result.RepositoryRoot = context.RepositoryRoot
	showUsageInRefusals(command, result.Findings)
	exitCode := runtime.writeResult(context.Format, result)
	if result.ExitCodeOverride > 0 && result.ExitCodeOverride <= 255 {
		return result.ExitCodeOverride
	}
	return exitCode
}

// helpResult explains one command, or lists them all when no command is named.
func (runtime *CommandRuntime) helpResult(context ExecutionContext, command string) resultmodel.CommandResult {
	result := resultmodel.CommandResult{Command: "help", Outcome: resultmodel.OutcomeSuccess, RepositoryRoot: context.RepositoryRoot}
	if command == "" || command == "help" {
		result.AvailableCommands = runtime.availableCommands()
		result.Usage = "do-work-cli help <command> explains one command"
		return result
	}
	if _, exists := runtime.handlers[command]; !exists {
		result.Command = command
		result.Outcome = resultmodel.OutcomeFailure
		result.Findings = []resultmodel.CommandFinding{runtime.usageFinding(
			command, "UNKNOWN-COMMAND", fmt.Sprintf("command %q is not available: available commands are %s",
				command, strings.Join(runtime.availableCommands(), ", ")),
		)}
		return result
	}
	result.Usage = CommandUsage[command]
	return result
}

func isHelpOption(argument string) bool {
	return argument == "--help" || argument == "-h"
}

// asksForHelp stops at the first "--": what follows belongs to a wrapped command.
func asksForHelp(arguments []string) bool {
	if separator := slices.Index(arguments, "--"); separator >= 0 {
		arguments = arguments[:separator]
	}
	return slices.ContainsFunc(arguments, isHelpOption)
}

// showUsageInRefusals adds the whole syntax to every refused command line, so the
// caller corrects it in one step instead of learning one missing option per try.
func showUsageInRefusals(command string, findings []resultmodel.CommandFinding) {
	usage := CommandUsage[command]
	if usage == "" {
		return
	}
	for index := range findings {
		finding := &findings[index]
		if !strings.HasSuffix(finding.Code, "-USAGE") && finding.Code != "INVALID-COMMAND-OPTIONS" {
			continue
		}
		if !strings.Contains(strings.Join(finding.Evidence, "\n"), usage) {
			finding.Evidence = append(finding.Evidence, usage)
		}
		if !namesUsefulStep(finding.NextArgv) {
			finding.NextArgv = []string{"do-work-cli", "help", command}
			finding.NextJustRecipe = ""
		}
	}
}

// namesUsefulStep reports a do-work-cli command with real arguments of its own. The bare
// refused command, a placeholder and a general `git status` do not help the caller.
func namesUsefulStep(nextArgv []string) bool {
	if len(nextArgv) == 0 || nextArgv[0] != "do-work-cli" {
		return false
	}
	step := nextArgv[1:]
	if len(step) > 1 && step[0] == "--format" {
		step = step[2:]
	}
	return len(step) > 1 && !slices.ContainsFunc(step, func(argument string) bool {
		return argument == "" || argument == "REQ-NNN" || strings.HasPrefix(argument, "<")
	})
}

func (runtime *CommandRuntime) writeResult(outputFormat resultmodel.OutputFormat, result resultmodel.CommandResult) int {
	output, err := resultmodel.RenderResult(result, outputFormat)
	if err != nil {
		fallback := resultmodel.CommandResult{
			Command:        result.Command,
			Outcome:        resultmodel.OutcomeFailure,
			RepositoryRoot: result.RepositoryRoot,
			Findings: []resultmodel.CommandFinding{runtime.usageFinding(
				result.Command, "OUTPUT-RENDER-FAILED", err.Error(),
			)},
		}
		output, _ = resultmodel.RenderResult(fallback, resultmodel.FormatText)
		result = fallback
	}
	_, _ = runtime.output.Write(output)
	if outputFormat == resultmodel.FormatText && result.ExactTextOutput != nil {
		for _, finding := range result.Findings {
			if finding.Severity == resultmodel.SeverityWarning || finding.Severity == resultmodel.SeverityError {
				fmt.Fprintf(os.Stderr, "finding %s [%s]: %s\n", finding.Code, finding.Severity, strings.Join(finding.Evidence, "; "))
				if len(finding.AffectedPaths) > 0 {
					fmt.Fprintf(os.Stderr, "  paths: %s\n", strings.Join(finding.AffectedPaths, ", "))
				}
			}
		}
	}
	return resultmodel.ExitCode(result.Outcome)
}

// parseGlobalOptions scans ahead for the command token before reporting an option error, so
// even a finding raised while parsing the global options names the command the user was
// reaching for rather than an unpasteable placeholder. A help option among the global
// options turns the command line into `help <command>`.
func (runtime *CommandRuntime) parseGlobalOptions(arguments []string) (ExecutionContext, string, []string, *resultmodel.CommandFinding) {
	intendedCommand := scanForCommandToken(arguments)
	workingDirectory, err := os.Getwd()
	if err != nil {
		workingDirectory = "."
	}
	context := ExecutionContext{RepositoryRoot: workingDirectory, Format: resultmodel.FormatText}
	helpRequested := false
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		if !strings.HasPrefix(argument, "-") || argument == "-" {
			context.RepositoryRoot = absolutePath(context.RepositoryRoot)
			if helpRequested {
				return context, "help", arguments[index:], nil
			}
			return context, argument, arguments[index+1:], nil
		}
		switch {
		case isHelpOption(argument):
			helpRequested = true
		case argument == "--repo-root":
			index++
			if index >= len(arguments) {
				context.RepositoryRoot = absolutePath(context.RepositoryRoot)
				finding := runtime.usageFinding(intendedCommand, "MISSING-OPTION-VALUE", "--repo-root requires a path")
				return context, "", nil, &finding
			}
			context.RepositoryRoot = arguments[index]
		case strings.HasPrefix(argument, "--repo-root="):
			context.RepositoryRoot = strings.TrimPrefix(argument, "--repo-root=")
			if context.RepositoryRoot == "" {
				context.RepositoryRoot = absolutePath(workingDirectory)
				finding := runtime.usageFinding(intendedCommand, "MISSING-OPTION-VALUE", "--repo-root requires a path")
				return context, "", nil, &finding
			}
		case argument == "--format":
			index++
			if index >= len(arguments) {
				context.RepositoryRoot = absolutePath(context.RepositoryRoot)
				finding := runtime.usageFinding(intendedCommand, "MISSING-OPTION-VALUE", "--format requires text or json")
				return context, "", nil, &finding
			}
			context.Format = resultmodel.OutputFormat(arguments[index])
		case strings.HasPrefix(argument, "--format="):
			context.Format = resultmodel.OutputFormat(strings.TrimPrefix(argument, "--format="))
		default:
			context.RepositoryRoot = absolutePath(context.RepositoryRoot)
			finding := runtime.usageFinding(intendedCommand, "UNKNOWN-GLOBAL-OPTION", fmt.Sprintf("global option %q is not available", argument))
			return context, "", nil, &finding
		}
		if context.Format != resultmodel.FormatText && context.Format != resultmodel.FormatJSON {
			context.Format = resultmodel.FormatText
			context.RepositoryRoot = absolutePath(context.RepositoryRoot)
			finding := runtime.usageFinding(intendedCommand, "INVALID-OUTPUT-FORMAT", "--format requires text or json")
			return context, "", nil, &finding
		}
	}
	context.RepositoryRoot = absolutePath(context.RepositoryRoot)
	if helpRequested {
		return context, "help", nil, nil
	}
	finding := runtime.usageFinding(intendedCommand, "MISSING-COMMAND",
		"a command is required: available commands are "+strings.Join(runtime.availableCommands(), ", "))
	return context, "", nil, &finding
}

// usageFinding names a runnable argv. A valid intended command remains the remedy for a bad
// global option; missing and unknown commands route to the built-in help surface.
func (runtime *CommandRuntime) usageFinding(commandName, code, evidence string) resultmodel.CommandFinding {
	nextCommand := runtime.nameableCommand(commandName)
	if code == "UNKNOWN-COMMAND" || code == "MISSING-COMMAND" {
		nextCommand = "help"
	}
	return resultmodel.CommandFinding{
		Code:                 code,
		Severity:             resultmodel.SeverityError,
		Evidence:             []string{evidence},
		Fixability:           resultmodel.FixabilityManual,
		AutomationStopReason: "the command line is not valid",
		NextArgv:             []string{"do-work-cli", "--format", "text", nextCommand},
		VerificationArgv:     []string{"do-work-cli", "--format", "json", nextCommand},
	}
}

// nameableCommand resolves the argv token a finding should suggest. A registered command the
// user actually named wins; otherwise the built-in help surface is always runnable.
func (runtime *CommandRuntime) nameableCommand(commandName string) string {
	if commandName == "help" {
		return commandName
	}
	if _, registered := runtime.handlers[commandName]; registered {
		return commandName
	}
	return "help"
}

func (runtime *CommandRuntime) availableCommands() []string {
	names := runtime.registeredCommands()
	for _, name := range names {
		if name == "help" {
			return names
		}
	}
	names = append(names, "help")
	sort.Strings(names)
	return names
}

// registeredCommands lists what this runtime can actually run, sorted so the listing does
// not depend on map iteration order.
func (runtime *CommandRuntime) registeredCommands() []string {
	names := make([]string, 0, len(runtime.handlers))
	for name := range runtime.handlers {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// scanForCommandToken finds the command the argv was reaching for. Global options are known
// here, so their VALUES are skipped rather than mistaken for the command.
func scanForCommandToken(arguments []string) string {
	for index := 0; index < len(arguments); index++ {
		argument := arguments[index]
		if !strings.HasPrefix(argument, "-") || argument == "-" {
			return argument
		}
		if argument == "--repo-root" || argument == "--format" {
			index++
		}
	}
	return ""
}

func absolutePath(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return filepath.Clean(absolute)
}
