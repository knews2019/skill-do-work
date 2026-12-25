package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/lifecycletiming"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requestmodel"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/resultmodel"
)

var usageOptionPattern = regexp.MustCompile(`--[a-z][a-z0-9-]*`)

// Pins 447 refused calls in 169 real sessions: agents asked how a command works, got a
// refusal, and then guessed options or read the Go source.
func TestEveryCommandExplainsItself(t *testing.T) {
	sources := productionSources(t)
	usages := commandUsages(t)
	for name, usage := range usages {
		if !strings.HasPrefix(usage, "usage: "+name) {
			t.Errorf("%s has no usage text: %q", name, usage)
		}
		for _, line := range strings.Split(usage, "\n") {
			if form, isForm := strings.CutPrefix(line, "       "); isForm && !strings.HasPrefix(form, name+" ") {
				t.Errorf("%s: a form does not start with the command: %q", name, line)
			}
		}
		for _, option := range usageOptionPattern.FindAllString(usage, -1) {
			literal := option
			if name == "estimate-p50" { // its parser removes the dashes first
				literal = strings.TrimPrefix(option, "--")
			}
			if !strings.Contains(sources, `"`+literal+`"`) {
				t.Errorf("%s names %s, which no parser reads", name, option)
			}
		}
	}
	for name := range commandruntime.CommandUsage {
		if _, registered := usages[name]; !registered {
			t.Errorf("usage text for %s, which is not a command", name)
		}
	}
}

// Pins refusals such as category `repository-gate`: the valid words stood in no text an
// agent could reach.
func TestUsageListsTheClosedWords(t *testing.T) {
	usages := commandUsages(t)
	categories := "--category <" + strings.Join(lifecycletiming.TimingCategoryVocabulary, "|") + ">"
	for _, name := range []string{lifecycletiming.CommandRunTimedCommand, lifecycletiming.CommandRecordTimingEvent} {
		if !strings.Contains(usages[name], categories) {
			t.Errorf("%s does not list %s", name, categories)
		}
	}
	if outcomes := "--outcome <" + strings.Join(lifecycletiming.TimingOutcomeVocabulary, "|") + ">"; !strings.Contains(usages[lifecycletiming.CommandRecordTimingEvent], outcomes) {
		t.Errorf("record-timing-event does not list %s", outcomes)
	}
	sectionNames := strings.Join(slices.Concat(requestmodel.CanonicalSectionOrder, requestmodel.FreeTextSections), ", ")
	if flattened := strings.Join(strings.Fields(usages["req"]), " "); !strings.Contains(flattened, "Names: "+sectionNames+".") {
		t.Errorf("req does not list the section names in order: %s", sectionNames)
	}
}

// commandUsages asks the runtime for `help <command>` with the real registrations.
func commandUsages(t *testing.T) map[string]string {
	t.Helper()
	usages := map[string]string{}
	handlers := registeredHandlers()
	for name := range handlers {
		var output bytes.Buffer
		if exitCode := commandruntime.NewRuntime(&output, handlers).Run([]string{"--format", "json", "help", name}); exitCode != 0 {
			t.Fatalf("help %s: exit %d\n%s", name, exitCode, output.String())
		}
		var result resultmodel.CommandResult
		if err := json.Unmarshal(output.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		usages[name] = result.Usage
	}
	return usages
}

// productionSources joins the non-test Go files under internal/, without the usage texts.
func productionSources(t *testing.T) string {
	t.Helper()
	var sources strings.Builder
	err := filepath.WalkDir(filepath.Join("..", "..", "internal"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || entry.Name() == "command_usage.go" {
			return err
		}
		contents, err := os.ReadFile(path)
		sources.Write(contents)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return sources.String()
}
