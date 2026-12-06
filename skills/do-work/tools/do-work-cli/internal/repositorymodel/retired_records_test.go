package repositorymodel

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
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

// The retire command writes these lines and every allocator and reader parses them with
// ParseRetiredRecords. A writer that drifts from the grammar loses an id, and an allocator
// then hands out a retired number again (REQ-777); a lost path makes show unable to print it.
func TestRetiredRecordLinesRoundTripThroughTheSharedParser(t *testing.T) {
	commit := strings.Repeat("ab", 20)
	heading := FormatRetiredBatchHeading(commit, time.Date(2026, 12, 4, 23, 30, 0, 0, time.FixedZone("east", 5*3600)))
	if heading != "## Retired 2026-12-04 from commit "+commit {
		t.Fatalf("heading = %q", heading)
	}
	lines := []string{
		FormatRetiredUserRequestLine("UR-045", "A request\nover two lines", "do-work/archive/UR-045"),
		FormatRetiredRequestLine("REQ-123", "Uses `code` — and a dash", "do-work/archive/UR-045/REQ-123-x.md", "completed-with-issues", "Adds a thing — with a dash in the sentence."),
		FormatRetiredRequestLine("REQ-7", "", "do-work/archive/REQ-7-loose.md", "completed", ""),
	}
	wantLines := []string{
		"- UR-045 <a id=\"ur-045\"></a> — A request over two lines — `do-work/archive/UR-045/`",
		"- REQ-123 <a id=\"req-123\"></a> — Uses 'code' - and a dash — `do-work/archive/UR-045/REQ-123-x.md` — status: completed-with-issues — Adds a thing — with a dash in the sentence.",
		"- REQ-7 <a id=\"req-7\"></a> — REQ-7-loose.md — `do-work/archive/REQ-7-loose.md` — status: completed",
	}
	if !slices.Equal(lines, wantLines) {
		t.Fatalf("lines =\n%s\nwant\n%s", strings.Join(lines, "\n"), strings.Join(wantLines, "\n"))
	}
	records := ParseRetiredRecords("# Retired requests\n\n" + heading + "\n\n" + strings.Join(lines, "\n") + "\n")
	if got := records.IDKeys(); !slices.Equal(got, []string{"REQ-7", "REQ-123", "UR-45"}) {
		t.Fatalf("IDKeys = %v", got)
	}
	for id, wantPath := range map[string]string{"UR-045": "do-work/archive/UR-045/", "REQ-123": "do-work/archive/UR-045/REQ-123-x.md", "REQ-007": "do-work/archive/REQ-7-loose.md"} {
		if !records.HasID(id) {
			t.Errorf("HasID(%q) = false", id)
		}
		lookup, found := records.Lookup(id)
		if !found || lookup.Path != wantPath || lookup.Commit != commit {
			t.Errorf("Lookup(%q) = %+v, %t; want path %q commit %q", id, lookup, found, wantPath, commit)
		}
	}
}

// show prints a retired file from the batch commit named by the nearest heading. Taking the
// wrong heading prints another batch's bytes or nothing; a hand-written line without a path
// must still count as retired (allocators) while show refuses it.
func TestRetiredRecordsLookupReadsPathAndBatchCommit(t *testing.T) {
	firstCommit := strings.Repeat("1", 40)
	secondCommit := strings.Repeat("2f", 32)
	text := strings.Join([]string{
		"# Retired requests",
		"- REQ-001 <a id=\"req-001\"></a> — Above any heading — `do-work/archive/UR-001/REQ-001-a.md`",
		"## Retired 2026-01-01 from commit " + firstCommit,
		"- REQ-002 <a id=\"req-002\"></a> — First batch — `do-work/archive/UR-002/REQ-002-b.md` — A sentence.",
		"- REQ-003",
		"## Retired 2026-02-01 from commit " + secondCommit + "\r",
		"- UR-004 <a id=\"ur-004\"></a> — Second batch — `do-work/archive/UR-004/`\r",
		"## Notes without a commit",
		"- REQ-005 <a id=\"req-005\"></a> — After a plain heading — `do-work/archive/REQ-005-c.md`",
	}, "\n")
	records := ParseRetiredRecords(text)
	lookupCases := []struct {
		id, wantPath, wantCommit string
	}{
		{"REQ-001", "do-work/archive/UR-001/REQ-001-a.md", ""},
		{"REQ-2", "do-work/archive/UR-002/REQ-002-b.md", firstCommit},
		{"REQ-003", "", firstCommit},
		{"UR-004", "do-work/archive/UR-004/", secondCommit},
		{"REQ-005", "do-work/archive/REQ-005-c.md", ""},
	}
	for _, lookupCase := range lookupCases {
		lookup, found := records.Lookup(lookupCase.id)
		if !found || lookup.Path != lookupCase.wantPath || lookup.Commit != lookupCase.wantCommit {
			t.Errorf("Lookup(%q) = %+v, %t; want path %q commit %q", lookupCase.id, lookup, found, lookupCase.wantPath, lookupCase.wantCommit)
		}
	}
	for _, missingID := range []string{"REQ-006", "req-001", "REQ-001a", "UR-001"} {
		if _, found := records.Lookup(missingID); found {
			t.Errorf("Lookup(%q) found a record", missingID)
		}
	}
}
