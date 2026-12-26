package hookcommands

import (
	"strings"
	"testing"
)

func TestHandlersRegisterAllHookCommands(t *testing.T) {
	handlers := Handlers(strings.NewReader(""))
	if len(handlers) != 1 || handlers[CommandSessionStart] == nil {
		t.Fatalf("registered handlers = %v, want only %q", handlers, CommandSessionStart)
	}
}
