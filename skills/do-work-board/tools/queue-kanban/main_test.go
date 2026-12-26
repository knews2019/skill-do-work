package main

import (
	"strings"
	"testing"
)

// TestRejectLeftoverArgumentsIsTheSharedRule pins the condition rather than
// today's subcommand list: any subcommand finishing its parse with tokens left
// over must fail. Flags-only subcommands are reachable by the same shape — a
// stray token placed first halts Parse and every flag after it is discarded.
func TestRejectLeftoverArgumentsIsTheSharedRule(t *testing.T) {
	if rejectLeftoverArguments("verify", nil) != nil {
		t.Error("no leftover arguments must not be an error")
	}
	if rejectLeftoverArguments("verify", []string{}) != nil {
		t.Error("an empty leftover slice must not be an error")
	}
	leftoverError := rejectLeftoverArguments("verify", []string{"stray"})
	if leftoverError == nil {
		t.Fatal("a leftover argument must be an error")
	}
	if !strings.Contains(leftoverError.Error(), "verify") || !strings.Contains(leftoverError.Error(), "stray") {
		t.Errorf("error must name the subcommand and the offending token, got %q", leftoverError.Error())
	}
}
