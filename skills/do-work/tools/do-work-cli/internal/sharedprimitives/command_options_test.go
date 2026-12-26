package sharedprimitives

import (
	"slices"
	"testing"
)

var testOptionNames = OptionNames{
	Once: []string{"--diff-range"}, Repeatable: []string{"--gate-arg"}, Flags: []string{"--dry-run"}, Trailing: true,
}

func TestParseOptionsReadsBothFormsAndKeepsTheTrailingArguments(t *testing.T) {
	parsed, err := ParseOptions([]string{"--gate-arg", "--", "--diff-range=a..b", "--gate-arg=x=y", "--dry-run", "--", "--gate-arg", ""}, testOptionNames)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Value("--diff-range") != "a..b" || !slices.Equal(parsed.Values("--gate-arg"), []string{"--", "x=y"}) || parsed.Value("--gate-arg") != "x=y" || !parsed.Given("--dry-run") {
		t.Fatalf("options = %#v", parsed)
	}
	if !parsed.TrailingSeen || !slices.Equal(parsed.Trailing, []string{"--gate-arg", ""}) {
		t.Fatalf("trailing = %#v", parsed)
	}
}

// A blank value once passed for an absent option. Then qualify read the working tree in place
// of the range, and the gate check read HEAD in place of the named revision.
func TestParseOptionsRefusesBlankRepeatedUnknownAndLeftoverArguments(t *testing.T) {
	for _, arguments := range [][]string{
		{"--diff-range"}, {"--diff-range="}, {"--diff-range", ""}, {"--gate-arg", " "},
		{"--diff-range", "a", "--diff-range", "b"}, {"--dry-run", "--dry-run"}, {"--dry-run=yes"},
		{"--unknown", "x"}, {"leftover"}, {""},
	} {
		if parsed, err := ParseOptions(arguments, testOptionNames); err == nil {
			t.Errorf("ParseOptions(%q) = %#v, want a refusal", arguments, parsed)
		}
	}
	if _, err := ParseOptions([]string{"--"}, OptionNames{}); err == nil {
		t.Error("a command without trailing arguments accepted --")
	}
}
