package toolboxcommands

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

func TestHandlersRegisterCanonicalToolboxCommands(t *testing.T) {
	handlers := Handlers()
	expected := []string{
		CommandNote, CommandPeriodicCheck,
		CommandArchitecture,
		CommandAIReportIndex, CommandAIReportGallery, CommandAIReportNarrate, CommandPublishAudio, CommandNarrate,
		CommandReportImage, CommandReportImageBatch, CommandLast30Days, CommandAuditMetrics,
		CommandAIReportJudge, CommandAIReportSecondOpinion, CommandAIReportOrganize, CommandFolderStructureCheck,
	}
	for _, name := range expected {
		if handlers[name] == nil {
			t.Errorf("canonical command %q is not registered", name)
		}
	}
	if len(handlers) != len(expected) {
		t.Fatalf("registered %d toolbox commands, want %d", len(handlers), len(expected))
	}
}

func TestRemediationMutationOptionsHaveLeadingRegionAndDoubleDash(t *testing.T) {
	rest, dry, commit, err := parseMutationFlags([]string{"--dry-run", "literal", "--commit"})
	if err != nil || !dry || commit || len(rest) != 2 || rest[1] != "--commit" {
		t.Fatalf("leading region parse=%q dry=%v commit=%v err=%v", rest, dry, commit, err)
	}
	rest, dry, commit, err = parseMutationFlags([]string{"--", "--dry-run", "--commit"})
	if err != nil || dry || commit || len(rest) != 2 {
		t.Fatalf("double-dash parse=%q dry=%v commit=%v err=%v", rest, dry, commit, err)
	}
}

func TestToolboxUsageErrorDoesNotSuggestBrokenBareCommand(t *testing.T) {
	var output bytes.Buffer
	runtime := commandruntime.NewRuntime(&output, Handlers())
	status := runtime.Run([]string{"--repo-root", t.TempDir(), "--format", "json", CommandArchitecture})
	if status != 2 {
		t.Fatalf("status = %d, want 2: %s", status, &output)
	}
	var decoded resultmodel.CommandResult
	if err := json.Unmarshal(output.Bytes(), &decoded); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if len(decoded.Findings) != 1 {
		t.Fatalf("findings = %#v", decoded.Findings)
	}
	finding := decoded.Findings[0]
	if strings.Join(finding.NextArgv, " ") != "do-work-cli help "+CommandArchitecture {
		t.Errorf("next_argv = %q, want help", finding.NextArgv)
	}
	if len(finding.VerificationArgv) != 0 {
		t.Errorf("verification_argv = %q, want empty (bare command repeats the usage error)", finding.VerificationArgv)
	}
}
