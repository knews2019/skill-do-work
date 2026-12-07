package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const retiredBoardFixtureRecords = "- REQ-010 <a id=\"req-010\"></a> — Old work — `do-work/archive/UR-005/REQ-010-old.md` — It did a thing.\n" +
	"- UR-005 <a id=\"ur-005\"></a> — Old request — `do-work/archive/UR-005/`\n"

const retiredBoardDependent = "---\nid: REQ-020\ntitle: Dependent\nstatus: pending\ndepends_on: [REQ-010]\n---\nBody.\n"

func loadRetiredBoardFixture(t *testing.T, root string) *Board {
	t.Helper()
	board, err := buildBoard(root, time.Now(), defaultRecentWindow, nil)
	if err != nil {
		t.Fatal(err)
	}
	return board
}

// A retired dependency puts its dependent in Ready without making a card for either retired ID.
func TestBuildBoardTreatsRetiredDependencyAsMetWithoutWarning(t *testing.T) {
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", retiredBoardFixtureRecords},
		{"do-work/queue/REQ-020-x.md", retiredBoardDependent},
	})
	board := loadRetiredBoardFixture(t, root)
	if !requestIdSet(board.Columns.PendingReady)["REQ-020"] || len(board.RequestsById["REQ-020"].UnmetDependencies) != 0 ||
		strings.Contains(strings.Join(board.Warnings, "\n"), "REQ-010") {
		t.Fatalf("REQ-020 should be ready without a missing dependency warning: %v", board.Warnings)
	}
	if board.RequestsById["REQ-010"] != nil || board.UserRequestsById["UR-005"] != nil {
		t.Fatal("board made a ticket for a retired ID")
	}

	// On-disk records take precedence over a stale retired line.
	liveRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", retiredBoardFixtureRecords},
		{"do-work/queue/REQ-020-x.md", strings.Replace(retiredBoardDependent, "depends_on:", "user_request: UR-005\ndepends_on:", 1)},
		{"do-work/queue/REQ-010-live.md", "---\nid: REQ-010\ntitle: Live\nstatus: pending\n---\nBody.\n"},
		{"do-work/user-requests/UR-005/input.md", "---\nid: UR-005\ntitle: Live UR\n---\nInput.\n"},
	})
	liveBoard := loadRetiredBoardFixture(t, liveRoot)
	if !requestIdSet(liveBoard.Columns.PendingWaiting)["REQ-020"] || !liveBoard.UserRequestsById["UR-005"].InputFilePresent ||
		!slices.Equal(liveBoard.RequestsById["REQ-010"].Dependents, []string{"REQ-020"}) {
		t.Fatal("board ignored a live record listed in retired.md")
	}
}

// An unreadable retired file cannot silently turn a dangling dependency into a ready one.
func TestBuildBoardKeepsRetiredDependencyUnmetAndWarnsWhenRetiredFileUnreadable(t *testing.T) {
	root := writeVerifyFixture(t, []verifyFixtureFile{{"do-work/queue/REQ-020-x.md", retiredBoardDependent}})
	if err := os.MkdirAll(filepath.Join(root, "do-work", "archive", "retired.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	board := loadRetiredBoardFixture(t, root)
	if !requestIdSet(board.Columns.PendingWaiting)["REQ-020"] ||
		!slices.Equal(board.RequestsById["REQ-020"].UnmetDependencies, []string{"REQ-010"}) {
		t.Fatal("unreadable list must leave REQ-020 waiting on REQ-010")
	}
	readWarnings := 0
	for _, warning := range board.Warnings {
		if strings.Contains(warning, "do-work/archive/retired.md") && strings.Contains(warning, "missing until") {
			readWarnings++
		}
	}
	if readWarnings != 1 {
		t.Fatalf("want one retired.md read warning explaining that retired IDs count as missing until readable; got %v", board.Warnings)
	}
}

// Verify must suppress the retired checkpoint and calibration rows while still reporting unknown IDs.
func TestVerifyStaysSilentForRetiredCheckpointAndCalibrationIDs(t *testing.T) {
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"actions/version.md", cleanVersionFile},
		{"CHANGELOG.md", cleanChangelog},
		{"do-work/archive/retired.md", retiredBoardFixtureRecords},
		{"do-work/CHECKPOINT.md", "# Session Checkpoint\n\n## In Progress (interrupted)\n- REQ-010: retired\n- REQ-030: unknown\n"},
		{"do-work/calibration-log.tsv", "req_id\troute\testimated_p50_minutes\twall_minutes\tcompleted_at\n" +
			"REQ-010\tB\t25\t30\t2026-08-18T11:30:00Z\nREQ-030\tB\t25\t30\t2026-08-18T11:30:00Z\n"},
	})
	report, err := runVerifyProbes(root, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, findings := range [][]VerifyFinding{
		findingsMentioning(report, verifyCategoryCheckpointGhostRequest),
		findingsMentioning(report, verifyCategoryCalibrationRowUnreconcilable),
	} {
		if len(findings) != 1 || !strings.Contains(findings[0].Detail, "REQ-030") {
			t.Errorf("want only the unknown ID in verify findings; got %+v", findings)
		}
	}
}

// Leftover worktree classification needs the settled verdict even after a REQ file is removed.
func TestClassifyRequestPipelineStateTreatsRetiredIDAsSettled(t *testing.T) {
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", retiredBoardFixtureRecords + "- REQ-020\n"},
		{"do-work/working/REQ-020-x.md", "---\nid: REQ-020\ntitle: In flight\nstatus: claimed\n---\nBody.\n"},
	})
	board := loadRetiredBoardFixture(t, root)
	if got := classifyRequestPipelineState(board, "REQ-010"); got != requestPipelineStateSettled {
		t.Errorf("retired REQ-010 pipeline state = %v, want settled", got)
	}
	if got := classifyRequestPipelineState(board, "REQ-020"); got != requestPipelineStateInFlight {
		t.Errorf("live REQ-020 pipeline state = %v, want in flight", got)
	}
	if got := classifyRequestPipelineState(board, "REQ-030"); got != requestPipelineStateAbsentFromBoard {
		t.Errorf("unknown REQ-030 pipeline state = %v, want absent", got)
	}
}

// Board data needs both number sets in stable order, with no synthetic request or user-request card.
func TestGeneratedBoardDataCarriesRetiredNumbers(t *testing.T) {
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", strings.Join(retiredGrammarFixtureLines, "\n")},
	})
	board := loadRetiredBoardFixture(t, root)
	data, err := buildGeneratedBoardData(board)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := encodeBoardDataForJsAssignment(data)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"retiredRequestNumbers":[7,50]`, `"retiredUserRequestNumbers":[5,20]`} {
		if !strings.Contains(encoded, field) {
			t.Errorf("missing sorted field %s in board data", field)
		}
	}
	if len(data.Requests)+len(data.UserRequests) != 0 {
		t.Fatal("retired list fabricated a board record")
	}

	unreadableRoot := writeVerifyFixture(t, []verifyFixtureFile{{"do-work/queue/REQ-020-x.md", retiredBoardDependent}})
	if err := os.MkdirAll(filepath.Join(unreadableRoot, "do-work", "archive", "retired.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	unreadableData, err := buildGeneratedBoardData(loadRetiredBoardFixture(t, unreadableRoot))
	if err != nil {
		t.Fatal(err)
	}
	unreadableEncoded, err := encodeBoardDataForJsAssignment(unreadableData)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(unreadableEncoded, "\"retiredRequestNumbers\"") || strings.Contains(unreadableEncoded, "\"retiredUserRequestNumbers\"") {
		t.Fatal("board data must omit retired number sets for an unreadable list")
	}

	t.Run("live_cache", func(t *testing.T) {
		root := writeVerifyFixture(t, []verifyFixtureFile{{"do-work/queue/REQ-020-x.md", retiredBoardDependent}})
		retiredPath := filepath.Join(root, "do-work", "archive", "retired.md")
		if err := os.MkdirAll(filepath.Dir(retiredPath), 0o755); err != nil {
			t.Fatal(err)
		}
		server := newLiveBoardServer(root, defaultRecentWindow)
		check := func(wantReady bool, wantNumbers []int) {
			t.Helper()
			payload, err := server.refreshBoardData()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(payload.RetiredRequestNumbers, wantNumbers) ||
				slices.Contains(payload.Columns.PendingReady, "REQ-020") != wantReady {
				t.Errorf("live board ready=%v retired=%v, want REQ-020 ready=%t retired=%v",
					payload.Columns.PendingReady, payload.RetiredRequestNumbers, wantReady, wantNumbers)
			}
		}
		check(false, nil)
		if err := os.WriteFile(retiredPath, []byte(retiredBoardFixtureRecords), 0o644); err != nil {
			t.Fatal(err)
		}
		check(true, []int{10})

		if err := os.Remove(retiredPath); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(retiredPath, 0o755); err != nil {
			t.Fatal(err)
		}
		check(false, nil)
		if server.currentBoard().RetiredReadError == "" {
			t.Error("live board missed the retired-file read error")
		}
	})
}

// History views describe which retained records they can show.
func TestTemplateStatesRetentionWindowInHistoryViews(t *testing.T) {
	indexHTML, err := assembleStaticPage(time.Now(), "Fixture")
	if err != nil {
		t.Fatal(err)
	}
	const note = `<p class="view-retention-note">Retired requests are not shown. This view covers only the request files still in do-work/; a retired request's record is in git history, listed in do-work/archive/retired.md.</p>`
	if got := strings.Count(indexHTML, note); got != 3 {
		t.Fatalf("history retention note occurs %d times, want 3", got)
	}
	for _, view := range []string{"calendar", "durations", "timeline"} {
		_, after, found := strings.Cut(indexHTML, `id="`+view+`-summary"></p>`)
		if !found || !strings.HasPrefix(strings.TrimSpace(after), note) {
			t.Errorf("%s summary must immediately precede the retention note", view)
		}
	}
}

// Isolated probes for existing mention and Copy behavior use an empty retired list.
func emptyRetiredTicketProbe(t *testing.T, indexHTML string) string {
	t.Helper()
	return "var retiredRequestNumbers = [], retiredUserRequestNumbers = [];\n" +
		sliceBalancedBlockAfter(t, indexHTML, "function isRetiredTicketId(")
}

// The retired ID stays plain in the drawer and gets its history explanation in Copy.
func TestJavaScriptBehaviorRetiredIDRendersWithoutMissingWarning(t *testing.T) {
	lookupNodeForJavaScriptProbe(t)
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", strings.Join(retiredGrammarFixtureLines, "\n")},
		{"do-work/queue/REQ-007-live.md", "---\nid: REQ-007\ntitle: Live\nstatus: pending\n---\nBody.\n"},
		{"do-work/queue/REQ-020-x.md", "---\nid: REQ-020\ntitle: Reader\nstatus: pending\nrelated: [UR-020]\naddendum_to: REQ-050\n---\nSee REQ-050 and UR-020.\n"},
	})
	board := loadRetiredBoardFixture(t, root)
	data, err := buildGeneratedBoardData(board)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := encodeBoardDataForJsAssignment(data)
	if err != nil {
		t.Fatal(err)
	}
	indexHTML, err := assembleStaticPage(time.Now(), "Fixture")
	if err != nil {
		t.Fatal(err)
	}
	functions := []string{
		"createElement", "describeRequestStatus", "buildRequestIdByReqSegment",
		"resolveTicketMention", "isAmbiguousTicketMention", "makeMissingTicketMention",
		"buildLinkifiedFragment", "describeReferencedTicket", "buildReferencedTicketsGlossary",
		"isRetiredTicketId", "makeRetiredTicketMention", "recordReferencedTicket", "annotateTicketMentions",
	}
	var blocks []string
	for _, name := range functions {
		blocks = append(blocks, sliceBalancedBlockAfter(t, indexHTML, "function "+name+"("))
	}
	for _, name := range []string{"bodyMentionPattern", "requestIdByReqSegment", "referencedTicketsGlossaryHeading",
		"retiredRequestNumbers", "retiredUserRequestNumbers"} {
		blocks = append(blocks, sliceDeclarationAfter(t, indexHTML, "var "+name+" ="))
	}
	var cases [][]any
	for _, fixture := range retiredIDFixtureCases {
		cases = append(cases, []any{fixture.id, fixture.want})
	}
	caseJSON, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	markdown, err := encodeBoardMarkdownForJsAssignment(buildGeneratedBoardMarkdownData(board))
	if err != nil {
		t.Fatal(err)
	}
	runJavaScriptBehaviorProbe(t, "retired IDs", `var window = {};
`+encoded+markdown+fmt.Sprintf(`
var assert = require("node:assert/strict");
var boardData = window.queueKanbanBoardData;
var requestsById = boardData.requests;
var userRequestsById = boardData.userRequests;
var document = {
  createElement: function (tag) { return { tag: tag, className: "" }; },
  createTextNode: function (text) { return { textContent: text }; },
  createDocumentFragment: function () {
    return { childNodes: [], appendChild: function (node) { this.childNodes.push(node); } };
  }
};
%s
assert.equal(describeRequestStatus("REQ-050"), "retired", "retired status");
assert.equal(describeRequestStatus("REQ-007"), "pending", "live status takes precedence");
assert.equal(describeRequestStatus("REQ-051"), "not in tree", "unknown status");
for (var [id, want] of %s) {
  assert.equal(isRetiredTicketId(id), want, JSON.stringify(id));
}
var mentionState = { expandedTicketKeys: {}, glossaryKeys: {}, glossaryEntries: [] };
var fragment = buildLinkifiedFragment("See REQ-050 and UR-020.", false, false, mentionState);
var retiredNodes = fragment.childNodes.filter(function (node) { return node.className === "ticket-retired"; });
assert.deepEqual(retiredNodes.map(function (node) { return node.textContent; }), ["REQ-050", "UR-020"]);
for (var node of retiredNodes) {
  assert.equal(node.tag, "span");
  assert.equal(node.title, "Retired: its record is in git history (see do-work/archive/retired.md)");
}
assert.ok(!fragment.childNodes.some(function (node) { return node.className === "ticket-missing"; }));
var markdown = window.queueKanbanBoardMarkdownData;
var annotated = annotateTicketMentions(markdown.requests["REQ-020"], markdown.requestMentions["REQ-020"]);
assert.equal(annotated.text, markdown.requests["REQ-020"]);
var appendix = buildReferencedTicketsGlossary(annotated.referencedTickets.concat({id: "REQ-051"}), []);
assert.ok(appendix.includes("- REQ-050 — retired: its record is in git history (do-work/archive/retired.md)"));
assert.ok(appendix.includes("- UR-020 — retired: its record is in git history (do-work/archive/retired.md)"));
assert.ok(appendix.includes("- REQ-051 — not found in this queue"));
`, strings.Join(blocks, "\n"), caseJSON))
}

type calendarSummaryPartProbe struct {
	Group     string `json:"group"`
	Text      string `json:"text"`
	ClassName string `json:"className"`
}

type calendarDayRowProbe struct {
	DayKey     string                     `json:"dayKey"`
	CountParts []calendarSummaryPartProbe `json:"countParts"`
	ChipIds    []string                   `json:"chipIds"`
}

type calendarRenderProbeResult struct {
	SummaryText  string                     `json:"summaryText"`
	SummaryParts []calendarSummaryPartProbe `json:"summaryParts"`
	DayRows      []calendarDayRowProbe      `json:"dayRows"`
}

func runCalendarRenderProbe(t *testing.T, probeName string, encodedBoardData string, filterMatchId string) calendarRenderProbeResult {
	t.Helper()
	lookupNodeForJavaScriptProbe(t)
	indexHTML, err := assembleStaticPage(time.Now(), "Fixture")
	if err != nil {
		t.Fatal(err)
	}
	calendarFragment, err := embeddedWebAssets.ReadFile("web/board-calendar.js")
	if err != nil {
		t.Fatal(err)
	}
	coreBlocks := []string{
		sliceBalancedBlockAfter(t, indexHTML, "function createElement("),
		sliceDeclarationAfter(t, indexHTML, "var columnDayFormatter ="),
		sliceDeclarationAfter(t, indexHTML, "var calendarWeekdayFormatter ="),
		sliceDeclarationAfter(t, indexHTML, "var calendarDateFormatter ="),
		sliceBalancedBlockAfter(t, indexHTML, "function formatShortInstant("),
	}
	filterJSON, err := json.Marshal(filterMatchId)
	if err != nil {
		t.Fatal(err)
	}
	probeScript := `var window = {};
` + encodedBoardData + `
var boardData = window.queueKanbanBoardData;
var requestsById = boardData.requests || {};
var retiredRequestNumbers = boardData.retiredRequestNumbers || [];
var retiredUserRequestNumbers = boardData.retiredUserRequestNumbers || [];
var filterMatchId = ` + string(filterJSON) + `;
function hasActiveFilters() { return filterMatchId !== ""; }
function requestMatchesFilters(requestId) { return !hasActiveFilters() || requestId === filterMatchId; }
function makeStubElement(tagName) {
  var node = {
    tagName: tagName,
    className: "",
    dataset: {},
    attributes: {},
    childNodes: [],
    _text: "",
    classList: {
      add: function (name) {
        if (!node.className) {
          node.className = name;
        } else if ((" " + node.className + " ").indexOf(" " + name + " ") === -1) {
          node.className += " " + name;
        }
      }
    },
    setAttribute: function (name, value) { this.attributes[name] = value; },
    appendChild: function (child) { this.childNodes.push(child); return child; }
  };
  Object.defineProperty(node, "textContent", {
    get: function () {
      if (this.childNodes.length > 0) {
        return this.childNodes.map(function (child) { return child.textContent; }).join(" ");
      }
      return this._text;
    },
    set: function (value) {
      this._text = value == null ? "" : String(value);
      this.childNodes = [];
    }
  });
  return node;
}
var summaryNode = makeStubElement("p");
var scrollNode = makeStubElement("div");
var document = {
  createElement: function (tagName) { return makeStubElement(tagName); },
  getElementById: function (id) {
    if (id === "calendar-summary") return summaryNode;
    if (id === "calendar-scroll") return scrollNode;
    return null;
  }
};
` + strings.Join(coreBlocks, "\n") + "\n" + string(calendarFragment) + `
renderCalendar();
function extractParts(container) {
  return container.childNodes
    .filter(function (child) { return child.className === "calendar-count-part"; })
    .map(function (child) {
      return {
        group: child.dataset.statusGroup || "",
        text: child.textContent,
        className: child.className
      };
    });
}
var dayRows = scrollNode.childNodes.map(function (section) {
  var labelNode = section.childNodes[0];
  var listNode = section.childNodes[1];
  var countNode = labelNode.childNodes.filter(function (child) { return child.className === "calendar-day-count"; })[0];
  return {
    dayKey: section.dataset.dayKey || "",
    countParts: countNode ? extractParts(countNode) : [],
    chipIds: listNode.childNodes.map(function (chip) { return chip.dataset.detailId || ""; })
  };
});
process.stdout.write(JSON.stringify({
  summaryText: summaryNode.textContent,
  summaryParts: extractParts(summaryNode),
  dayRows: dayRows
}));`
	rawOutput := runJavaScriptBehaviorProbe(t, probeName, probeScript)
	var result calendarRenderProbeResult
	if err := json.Unmarshal(rawOutput, &result); err != nil {
		t.Fatalf("decode %s output: %v (output %q)", probeName, err, rawOutput)
	}
	return result
}

func assertCalendarSummaryParts(t *testing.T, label string, got []calendarSummaryPartProbe, want []calendarSummaryPartProbe) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("%s summary parts = %+v, want %+v", label, got, want)
	}
}

// Calendar summary shows the distinct retired REQ total without counting URs,
// adding retired daily cards, breaking active filters, or inventing a count
// when retired.md is empty or unreadable.
func TestJavaScriptBehaviorCalendarSummaryShowsRetiredRequestCount(t *testing.T) {
	lookupNodeForJavaScriptProbe(t)
	const livePending = "---\nid: REQ-020\ntitle: Live pending\nstatus: pending\n---\nBody.\n"
	const liveDone = "---\nid: REQ-021\ntitle: Live done\nstatus: completed\ncompleted_at: 2026-12-06T12:00:00Z\n---\nBody.\n"
	const twoRetiredReqsAndOneUr = "- REQ-010 <a id=\"req-010\"></a> — First retired — `do-work/archive/UR-005/REQ-010-first.md` — Done.\n" +
		"- REQ-011 <a id=\"req-011\"></a> — Second retired — `do-work/archive/UR-005/REQ-011-second.md` — Done.\n" +
		"- REQ-010 <a id=\"req-010-dup\"></a> — Duplicate retired entry — `do-work/archive/UR-005/REQ-010-first.md` — Done.\n" +
		"- UR-005 <a id=\"ur-005\"></a> — Retired parent group — `do-work/archive/UR-005/`\n"

	retiredRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/archive/retired.md", twoRetiredReqsAndOneUr},
		{"do-work/queue/REQ-020-pending.md", livePending},
		{"do-work/archive/REQ-021-done.md", liveDone},
	})
	retiredData, err := buildGeneratedBoardData(loadRetiredBoardFixture(t, retiredRoot))
	if err != nil {
		t.Fatal(err)
	}
	retiredEncoded, err := encodeBoardDataForJsAssignment(retiredData)
	if err != nil {
		t.Fatal(err)
	}
	unfiltered := runCalendarRenderProbe(t, "calendar retired summary unfiltered", retiredEncoded, "")
	assertCalendarSummaryParts(t, "unfiltered retired", unfiltered.SummaryParts, []calendarSummaryPartProbe{
		{Group: "done", Text: "1 done", ClassName: "calendar-count-part"},
		{Group: "pending", Text: "1 pending", ClassName: "calendar-count-part"},
		{Group: "retired", Text: "2 retired", ClassName: "calendar-count-part"},
	})
	var renderedChips []string
	for _, row := range unfiltered.DayRows {
		for _, part := range row.CountParts {
			if part.Group == "retired" {
				t.Errorf("day row %s must not include retired count part: %+v", row.DayKey, row.CountParts)
			}
		}
		renderedChips = append(renderedChips, row.ChipIds...)
	}
	if !slices.Equal(renderedChips, []string{"REQ-020", "REQ-021"}) {
		t.Errorf("calendar chips = %v, want only live REQs [REQ-020 REQ-021] without retired cards", renderedChips)
	}

	filtered := runCalendarRenderProbe(t, "calendar retired summary filtered", retiredEncoded, "REQ-020")
	if filtered.SummaryText != "1 of 2 REQs match the current filters" || len(filtered.SummaryParts) != 0 {
		t.Errorf("filtered calendar summary = %q (parts %+v), want exact active-filter summary",
			filtered.SummaryText, filtered.SummaryParts)
	}

	// Empty retirement list and UR-only retirement list produce no phantom retired total.
	wantLiveOnly := []calendarSummaryPartProbe{
		{Group: "done", Text: "1 done", ClassName: "calendar-count-part"},
		{Group: "pending", Text: "1 pending", ClassName: "calendar-count-part"},
	}
	for _, tc := range []struct {
		name  string
		files []verifyFixtureFile
	}{
		{
			name: "empty retirement list",
			files: []verifyFixtureFile{
				{"do-work/queue/REQ-020-pending.md", livePending},
				{"do-work/archive/REQ-021-done.md", liveDone},
			},
		},
		{
			name: "UR-only retirement list",
			files: []verifyFixtureFile{
				{"do-work/archive/retired.md", "- UR-005 <a id=\"ur-005\"></a> — Retired parent group — `do-work/archive/UR-005/`\n"},
				{"do-work/queue/REQ-020-pending.md", livePending},
				{"do-work/archive/REQ-021-done.md", liveDone},
			},
		},
	} {
		root := writeVerifyFixture(t, tc.files)
		data, err := buildGeneratedBoardData(loadRetiredBoardFixture(t, root))
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := encodeBoardDataForJsAssignment(data)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(encoded, "\"retiredRequestNumbers\"") {
			t.Errorf("%s: expected omitted retiredRequestNumbers in board data", tc.name)
		}
		got := runCalendarRenderProbe(t, tc.name, encoded, "")
		assertCalendarSummaryParts(t, tc.name, got.SummaryParts, wantLiveOnly)
	}

	// Unreadable retired.md omits retiredRequestNumbers, emits the read warning, and shows no retired total.
	unreadableRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/queue/REQ-020-pending.md", livePending},
		{"do-work/archive/REQ-021-done.md", liveDone},
	})
	if err := os.MkdirAll(filepath.Join(unreadableRoot, "do-work", "archive", "retired.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	unreadableData, err := buildGeneratedBoardData(loadRetiredBoardFixture(t, unreadableRoot))
	if err != nil {
		t.Fatal(err)
	}
	unreadableEncoded, err := encodeBoardDataForJsAssignment(unreadableData)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(unreadableEncoded, "\"retiredRequestNumbers\"") {
		t.Fatal("unreadable retired.md must keep retiredRequestNumbers omitted")
	}
	if !strings.Contains(strings.Join(unreadableData.Warnings, "\n"), "do-work/archive/retired.md") {
		t.Fatalf("unreadable retired.md must preserve its data warning, got %v", unreadableData.Warnings)
	}
	unreadableRender := runCalendarRenderProbe(t, "unreadable retired.md", unreadableEncoded, "")
	assertCalendarSummaryParts(t, "unreadable retired.md", unreadableRender.SummaryParts, wantLiveOnly)
}

// Refreshing the live board after retirement updates the Calendar summary count
// and drops the retired count again if retired.md becomes unreadable.
func TestJavaScriptBehaviorCalendarRetiredCountUpdatesAfterLiveBoardRefresh(t *testing.T) {
	lookupNodeForJavaScriptProbe(t)
	root := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/queue/REQ-020-pending.md", "---\nid: REQ-020\ntitle: Live pending\nstatus: pending\n---\nBody.\n"},
		{"do-work/archive/REQ-010-done.md", "---\nid: REQ-010\ntitle: About to retire\nstatus: completed\ncompleted_at: 2026-12-06T12:00:00Z\n---\nBody.\n"},
	})
	server := newLiveBoardServer(root, defaultRecentWindow)

	renderCurrent := func(label string) (*generatedBoardData, calendarRenderProbeResult) {
		t.Helper()
		payload, err := server.refreshBoardData()
		if err != nil {
			t.Fatal(err)
		}
		encoded, err := encodeBoardDataForJsAssignment(*payload)
		if err != nil {
			t.Fatal(err)
		}
		return payload, runCalendarRenderProbe(t, label, encoded, "")
	}

	_, before := renderCurrent("calendar before retirement")
	assertCalendarSummaryParts(t, "before retirement", before.SummaryParts, []calendarSummaryPartProbe{
		{Group: "done", Text: "1 done", ClassName: "calendar-count-part"},
		{Group: "pending", Text: "1 pending", ClassName: "calendar-count-part"},
	})

	if err := os.Remove(filepath.Join(root, "do-work", "archive", "REQ-010-done.md")); err != nil {
		t.Fatal(err)
	}
	retiredPath := filepath.Join(root, "do-work", "archive", "retired.md")
	if err := os.WriteFile(retiredPath, []byte(
		"- REQ-010 <a id=\"req-010\"></a> — Retired one — `do-work/archive/REQ-010-done.md` — Done.\n"+
			"- REQ-011 <a id=\"req-011\"></a> — Retired two — `do-work/archive/REQ-011-old.md` — Done.\n"+
			"- UR-005 <a id=\"ur-005\"></a> — Retired UR — `do-work/archive/UR-005/`\n",
	), 0o644); err != nil {
		t.Fatal(err)
	}
	_, after := renderCurrent("calendar after retirement")
	assertCalendarSummaryParts(t, "after retirement", after.SummaryParts, []calendarSummaryPartProbe{
		{Group: "pending", Text: "1 pending", ClassName: "calendar-count-part"},
		{Group: "retired", Text: "2 retired", ClassName: "calendar-count-part"},
	})
	if len(after.DayRows) != 1 || !slices.Equal(after.DayRows[0].ChipIds, []string{"REQ-020"}) {
		t.Fatalf("after retirement calendar rows = %+v, want only live REQ-020 without retired cards", after.DayRows)
	}

	if err := os.Remove(retiredPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(retiredPath, 0o755); err != nil {
		t.Fatal(err)
	}
	unreadablePayload, unreadable := renderCurrent("calendar after unreadable retired.md")
	if len(unreadablePayload.RetiredRequestNumbers) != 0 {
		t.Fatalf("unreadable refresh retiredRequestNumbers = %v, want empty", unreadablePayload.RetiredRequestNumbers)
	}
	if !strings.Contains(strings.Join(unreadablePayload.Warnings, "\n"), "do-work/archive/retired.md") {
		t.Fatalf("unreadable refresh warnings = %v, want retired.md warning", unreadablePayload.Warnings)
	}
	assertCalendarSummaryParts(t, "after unreadable retired.md", unreadable.SummaryParts, []calendarSummaryPartProbe{
		{Group: "pending", Text: "1 pending", ClassName: "calendar-count-part"},
	})
}
