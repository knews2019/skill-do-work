package main

import (
	"os"

	"github.com/knews2019/skill-do-work/do-work-cli/internal/cleanup"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/commandruntime"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/corehelpers"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/doctor"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/finalization"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/gateevidence"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/heavyverification"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/hookcommands"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/knowledgecommands"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/lifecycleadvance"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/lifecycletiming"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/nextselection"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/publication"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/repairvalidation"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/requeststate"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/runstatus"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/suiteinstall"
	"github.com/knews2019/skill-do-work/do-work-cli/internal/toolboxcommands"
)

func main() {
	runtime := commandruntime.NewRuntime(os.Stdout, registeredHandlers())
	os.Exit(runtime.Run(os.Args[1:]))
}

func registeredHandlers() map[string]commandruntime.CommandHandler {
	// stdout carries only the rendered CommandResult; narration and the single install
	// confirmation use stderr and stdin. Registering a command is one import and one map
	// entry, plus its syntax in commandruntime/command_usage.go.
	handlers := map[string]commandruntime.CommandHandler{}
	for name, handler := range suiteinstall.Handlers(os.Stderr, os.Stdin) {
		handlers[name] = handler
	}
	for name, handler := range cleanup.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range doctor.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range runstatus.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range nextselection.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range lifecycleadvance.Handlers() {
		handlers[name] = handler
	}
	// A wrapped command's own output goes to stderr so stdout keeps carrying only
	// the rendered CommandResult.
	for name, handler := range lifecycletiming.Handlers(os.Stderr) {
		handlers[name] = handler
	}
	for name, handler := range requeststate.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range publication.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range finalization.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range gateevidence.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range heavyverification.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range repairvalidation.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range corehelpers.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range hookcommands.Handlers(os.Stdin) {
		handlers[name] = handler
	}
	for name, handler := range knowledgecommands.Handlers() {
		handlers[name] = handler
	}
	for name, handler := range toolboxcommands.Handlers() {
		handlers[name] = handler
	}
	return handlers
}
