package toolboxcommands

import "testing"

func TestHandlersRegisterCanonicalToolboxCommands(t *testing.T) {
	handlers := Handlers()
	expected := []string{
		CommandNote, CommandPeriodicCheck,
		CommandArchitecture,
		CommandAIReportIndex, CommandAIReportGallery, CommandAIReportNarrate, CommandPublishAudio, CommandNarrate,
		CommandReportImage, CommandReportImageBatch, CommandPortfolio, CommandLast30Days, CommandAuditMetrics,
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
