package repositorymodel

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
	"- REQ-050 <a id=\"req-050\"></a> — A title — `do-work/archive/UR-020/REQ-050-example.md` — The first sentence.",
	"- REQ-7 <a id=\"req-7\"></a> — Short spelling — `do-work/archive/UR-020/REQ-7-short.md` — Another sentence.",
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
	highestRequest, highestUserRequest   int
	ignoredRequests, ignoredUserRequests []int
}{
	requestNumbers:      []int{7, 50},
	userRequestNumbers:  []int{5, 20},
	highestRequest:      50,
	highestUserRequest:  20,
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
			records := ParseRetiredRecords(strings.Join(retiredGrammarFixtureLines, lineEnding.separator))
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
			if highest := records.HighestRequestNumber(); highest != retiredGrammarExpected.highestRequest {
				t.Errorf("highest retired REQ number = %d, want %d", highest, retiredGrammarExpected.highestRequest)
			}
			if highest := records.HighestUserRequestNumber(); highest != retiredGrammarExpected.highestUserRequest {
				t.Errorf("highest retired UR number = %d, want %d", highest, retiredGrammarExpected.highestUserRequest)
			}
		})
	}

	t.Run("empty", func(t *testing.T) {
		records := ParseRetiredRecords("")
		if records.HighestRequestNumber() != 0 || records.HighestUserRequestNumber() != 0 || records.HasRequest(0) || records.HasUserRequest(0) {
			t.Errorf("empty input yielded retired records: %+v", records)
		}
	})

	t.Run("tabs and code fences", func(t *testing.T) {
		records := ParseRetiredRecords("```\n- REQ-009\tA title\r")
		if !records.HasRequest(9) {
			t.Error("missing tab-delimited retired REQ number inside a fence")
		}
	})
}

// A prefix or compound-id match could resolve a live dependency (REQ-778 D-01).
// The shared cases pin both modules against paired-predicate drift.
func TestRetiredRecordsHasIDMatchesWholeIDTokensOnly(t *testing.T) {
	records := ParseRetiredRecords(strings.Join(retiredGrammarFixtureLines, "\n"))
	for _, fixture := range retiredIDFixtureCases {
		if got := records.HasID(fixture.id); got != fixture.want {
			t.Errorf("HasID(%q) = %t, want %t", fixture.id, got, fixture.want)
		}
	}
}

// An unreadable list must never resolve an absent dependency, even if a snapshot
// carries records alongside the error.
func TestSnapshotIsRetiredIDFailsClosedWhenRetiredFileUnreadable(t *testing.T) {
	repositoryRoot := t.TempDir()
	if err := os.MkdirAll(filepath.Join(repositoryRoot, "do-work", "archive", "retired.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	snapshot, err := DiscoverRepository(repositoryRoot)
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.RetiredReadError == "" || snapshot.IsRetiredID("REQ-010") {
		t.Fatalf("read error = %q, IsRetiredID(REQ-010) = %t", snapshot.RetiredReadError, snapshot.IsRetiredID("REQ-010"))
	}
	snapshot.Retired = ParseRetiredRecords("- REQ-010")
	if snapshot.IsRetiredID("REQ-010") || (*RepositorySnapshot)(nil).IsRetiredID("REQ-010") {
		t.Fatal("snapshot resolved a retired ID without a successful read")
	}
}
