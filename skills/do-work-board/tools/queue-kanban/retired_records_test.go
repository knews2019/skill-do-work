package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// retired-grammar-fixture:begin
var retiredGrammarFixtureLines = []string{
	"# Retired requests",
	"",
	"Prose mentioning REQ-999 and UR-999 is ignored.",
	"",
	"## Batch 2026-12-04 — commit 0123abc",
	"",
	"- REQ-050 <a id=\"req-050\"></a> — A title — `do-work/archive/UR-020/REQ-050-example.md` — status: completed — The first sentence.",
	"- REQ-7 <a id=\"req-7\"></a> — Short spelling — `do-work/archive/UR-020/REQ-7-short.md` — status: cancelled — Another sentence.",
	"- UR-020 <a id=\"ur-020\"></a> — A request title — `do-work/archive/UR-020/`",
	"- UR-5",
	"  - REQ-900 nested bullet is ignored",
	"* REQ-901 star bullet is ignored",
	"- see REQ-902 mentioned later in the line",
	"- req-903 lower case is ignored",
	"- REQ-12abc is not an id token",
	"- UR-77x is not an id token",
	"- REQ-99999999999999999999999 does not fit an int",
	"-REQ-904 no space after the dash",
}

var retiredGrammarExpected = struct {
	requestNumbers, userRequestNumbers   []int
	ignoredRequests, ignoredUserRequests []int
}{
	requestNumbers:      []int{7, 50},
	userRequestNumbers:  []int{5, 20},
	ignoredRequests:     []int{12, 900, 901, 902, 903, 904, 999},
	ignoredUserRequests: []int{77, 999},
}

// retired-grammar-fixture:end

// retired-id-fixture:begin
var retiredIDFixtureCases = []struct {
	id   string
	want bool
}{
	{"REQ-050", true}, {"REQ-50", true}, {"REQ-7", true}, {"REQ-007", true}, {" REQ-050 ", true},
	{"UR-020", true}, {"UR-5", true},
	{"REQ-051", false}, {"REQ-900", false}, {"REQ-20", false}, {"UR-50", false},
	{"req-050", false}, {"REQ-050a", false}, {"UR-020-REQ-050", false}, {"REQ-", false}, {"", false},
	{"REQ-99999999999999999999999", false},
}

// retired-id-fixture:end

// A mention or nested bullet must not let REQ-778 mark a live dependency
// resolved. Missing a record lets an allocator reuse a retired ID. The shared
// fixture keeps the separate CLI and board implementations in step.
func TestParseRetiredRecordsReadsIdsAndIgnoresEverythingElse(t *testing.T) {
	for _, lineEnding := range []struct {
		name      string
		separator string
	}{
		{name: "LF", separator: "\n"},
		{name: "CRLF", separator: "\r\n"},
	} {
		t.Run(lineEnding.name, func(t *testing.T) {
			records := parseRetiredRecords(strings.Join(retiredGrammarFixtureLines, lineEnding.separator))
			for _, number := range retiredGrammarExpected.requestNumbers {
				if !records.HasRequest(number) {
					t.Errorf("missing retired REQ number %d", number)
				}
			}
			for _, number := range retiredGrammarExpected.userRequestNumbers {
				if !records.HasUserRequest(number) {
					t.Errorf("missing retired UR number %d", number)
				}
			}
			for _, number := range retiredGrammarExpected.ignoredRequests {
				if records.HasRequest(number) {
					t.Errorf("counted ignored REQ number %d", number)
				}
			}
			for _, number := range retiredGrammarExpected.ignoredUserRequests {
				if records.HasUserRequest(number) {
					t.Errorf("counted ignored UR number %d", number)
				}
			}
		})
	}

	t.Run("empty", func(t *testing.T) {
		records := parseRetiredRecords("")
		if len(records.requestNumbers) != 0 || len(records.userRequestNumbers) != 0 || records.HasRequest(0) || records.HasUserRequest(0) {
			t.Errorf("empty input yielded retired records: %+v", records)
		}
	})

	t.Run("tabs and code fences", func(t *testing.T) {
		records := parseRetiredRecords("```\n- REQ-009\tA title\r")
		if !records.HasRequest(9) {
			t.Error("missing tab-delimited retired REQ number inside a fence")
		}
	})
}

// A prefix or compound-id match could resolve a live dependency (REQ-778 D-01).
// The shared cases pin both modules against paired-predicate drift.
func TestRetiredRecordsHasIDMatchesWholeIDTokensOnly(t *testing.T) {
	records := parseRetiredRecords(strings.Join(retiredGrammarFixtureLines, "\n"))
	for _, fixture := range retiredIDFixtureCases {
		if got := records.HasID(fixture.id); got != fixture.want {
			t.Errorf("HasID(%q) = %t, want %t", fixture.id, got, fixture.want)
		}
	}
}

// writeRetiredRecordsFixture returns a repo root with an empty do-work/archive/
// and the path its retired records file would have.
func writeRetiredRecordsFixture(t *testing.T) (string, string) {
	t.Helper()
	repoRoot := t.TempDir()
	archivePath := filepath.Join(repoRoot, "do-work", "archive")
	if err := os.MkdirAll(archivePath, 0o755); err != nil {
		t.Fatal(err)
	}
	return repoRoot, filepath.Join(archivePath, "retired.md")
}

func TestReadRetiredRecordsFindsRetiredIDs(t *testing.T) {
	repoRoot, retiredPath := writeRetiredRecordsFixture(t)
	if records, err := readRetiredRecords(repoRoot); err != nil || len(records.requestNumbers) != 0 {
		t.Fatalf("missing retired.md: records = %+v, error = %v, want none", records, err)
	}
	if err := os.WriteFile(retiredPath, []byte("- REQ-050 — A title\n- UR-020 — A request title\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	records, err := readRetiredRecords(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	if !records.HasRequest(50) || !records.HasUserRequest(20) {
		t.Errorf("records = %+v, want REQ-050 and UR-020", records)
	}
}

// An unreadable list must be an error: read as empty, it would hide retired ids.
func TestReadRetiredRecordsRefusesUnreadableFile(t *testing.T) {
	for name, makeUnreadable := range map[string]func(t *testing.T, retiredPath string){
		"directory": func(t *testing.T, retiredPath string) {
			if err := os.MkdirAll(retiredPath, 0o755); err != nil {
				t.Fatal(err)
			}
		},
		// Following the link would read a list the archive does not own.
		"symlink": func(t *testing.T, retiredPath string) {
			targetPath := filepath.Join(filepath.Dir(retiredPath), "retired-target.md")
			if err := os.WriteFile(targetPath, []byte("- REQ-050\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			// A relative target stays inside the root, so only the no-follow check refuses it.
			if err := os.Symlink(filepath.Base(targetPath), retiredPath); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			repoRoot, retiredPath := writeRetiredRecordsFixture(t)
			makeUnreadable(t, retiredPath)
			if _, err := readRetiredRecords(repoRoot); err == nil || !strings.Contains(err.Error(), retiredPath) {
				t.Errorf("read error = %v, want an error naming %s", err, retiredPath)
			}
		})
	}
}
