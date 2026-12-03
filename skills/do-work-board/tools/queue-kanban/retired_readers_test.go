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

const retiredBoardDependent = "---\nid: REQ-020\ntitle: Dependent\nstatus: pending\nuser_request: UR-005\ndepends_on: [REQ-010]\n---\nBody.\n"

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
		{"do-work/queue/REQ-020-x.md", retiredBoardDependent},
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
	}
	for _, name := range []string{"isRetiredTicketId", "makeRetiredTicketMention"} {
		if strings.Contains(indexHTML, "function "+name+"(") {
			functions = append(functions, name)
		}
	}
	var blocks []string
	for _, name := range functions {
		blocks = append(blocks, sliceBalancedBlockAfter(t, indexHTML, "function "+name+"("))
	}
	for _, name := range []string{"bodyMentionPattern", "requestIdByReqSegment", "referencedTicketsGlossaryHeading",
		"retiredRequestNumbers", "retiredUserRequestNumbers"} {
		anchor := "var " + name + " ="
		if strings.Contains(indexHTML, anchor) {
			blocks = append(blocks, sliceDeclarationAfter(t, indexHTML, anchor))
		}
	}
	var cases [][]any
	for _, fixture := range retiredIDFixtureCases {
		cases = append(cases, []any{fixture.id, fixture.want})
	}
	caseJSON, err := json.Marshal(cases)
	if err != nil {
		t.Fatal(err)
	}
	runJavaScriptBehaviorProbe(t, "retired IDs", `var window = {};
`+encoded+fmt.Sprintf(`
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
var appendix = buildReferencedTicketsGlossary([{id: "REQ-050"}, {id: "UR-020"}, {id: "REQ-051"}], []);
assert.ok(appendix.includes("- REQ-050 — retired: its record is in git history (do-work/archive/retired.md)"));
assert.ok(appendix.includes("- UR-020 — retired: its record is in git history (do-work/archive/retired.md)"));
assert.ok(appendix.includes("- REQ-051 — not found in this queue"));
`, strings.Join(blocks, "\n"), caseJSON))
}
