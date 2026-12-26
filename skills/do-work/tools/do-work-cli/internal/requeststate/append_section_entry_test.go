package requeststate

import (
	"strings"
	"testing"
)

func TestAppendSectionEntryReusesTheExistingHeading(t *testing.T) {
	entry := "- [2026-10-01] blocked on \"x\" — cleared by y"
	for _, testCase := range []struct {
		name, newline, headingSuffix string
	}{
		{"CRLF file", "\r\n", ""},
		{"heading with trailing spaces", "\n", "  "},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			document := strings.Join([]string{
				"---", "id: REQ-1", "---", "# Title", "",
				"## Blocked" + testCase.headingSuffix, "",
				"- earlier entry", "",
				"## Plan", "", "text", "",
			}, testCase.newline)
			updated := string(appendSectionEntry([]byte(document), "Blocked", entry))
			if got := strings.Count(updated, "## Blocked"); got != 1 {
				t.Fatalf("want exactly one Blocked heading, got %d in:\n%q", got, updated)
			}
			if entryAt, planAt := strings.Index(updated, entry), strings.Index(updated, "## Plan"); entryAt < strings.Index(updated, "## Blocked") || entryAt > planAt {
				t.Fatalf("entry must land inside the existing Blocked section, got:\n%q", updated)
			}
		})
	}
}

func TestAppendSectionEntryIgnoresAHeadingInsideACodeFence(t *testing.T) {
	document := "---\nid: REQ-1\n---\n# Title\n\n```\n## Blocked\n```\n"
	updated := string(appendSectionEntry([]byte(document), "Blocked", "- new entry"))
	if got := strings.Count(updated, "\n## Blocked"); got != 2 {
		t.Fatalf("a fenced example heading is not a section, so a real one must be added after it; got:\n%q", updated)
	}
}

// Answer notes and these entries share the section lookup but not the blank lines around the
// text. Existing records hold both forms, so the bytes written here must not move.
func TestAppendSectionEntryKeepsItsBlankLines(t *testing.T) {
	for _, testCase := range []struct{ name, document, want string }{
		{"last section with trailing blank lines", "# T\n\n## Blocked\n\n- old\n\n\n", "# T\n\n## Blocked\n\n- old\n\n- new\n"},
		{"section before another", "# T\n\n## Blocked\n\n- old\n\n## Plan\n\nx\n", "# T\n\n## Blocked\n\n- old\n\n- new\n\n## Plan\n\nx\n"},
		{"missing section", "# T\n\ntext\n\n", "# T\n\ntext\n\n## Blocked\n\n- new\n"},
		{"indented heading is the user's text", "# T\n\n ## Blocked\n\nx\n", "# T\n\n ## Blocked\n\nx\n\n## Blocked\n\n- new\n"},
	} {
		if got := string(appendSectionEntry([]byte(testCase.document), "Blocked", "- new")); got != testCase.want {
			t.Errorf("%s:\ngot  %q\nwant %q", testCase.name, got, testCase.want)
		}
	}
}

// A cancel reason is quoted as it is. An answer drops its last empty line instead.
func TestCancellationReasonKeepsATrailingBlankLine(t *testing.T) {
	want := "- **Why:** short\n> ````\n> one ```\n> \n> ````"
	if got := cancellationReasonBlock("one ```\n", "short"); got != want {
		t.Fatalf("got  %q\nwant %q", got, want)
	}
}
