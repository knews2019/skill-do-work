package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

var boardReadingDrawFunctionPattern = regexp.MustCompile(`drawReading: (\w+)`)

// boardReadingsProbeSource is the shipped table of Board readings, the shared
// redraw that reads it, and a counting stub for every draw function the table
// names, so a new reading needs no change in the probes that use this.
func boardReadingsProbeSource(t *testing.T, indexHtml string) string {
	t.Helper()
	readingsTable := sliceBalancedBlockAfter(t, indexHtml, "var boardReadings = {") + ";\n"
	probeSource := "var drawnReadings = {};\nvar readingDrawCounts = {};\n"
	for _, drawFunction := range boardReadingDrawFunctionPattern.FindAllStringSubmatch(readingsTable, -1) {
		if drawFunction[1] == "null" {
			continue
		}
		probeSource += fmt.Sprintf("function %[1]s() { readingDrawCounts.%[1]s = (readingDrawCounts.%[1]s || 0) + 1; }\n", drawFunction[1])
	}
	return probeSource + readingsTable +
		sliceBalancedBlockAfter(t, indexHtml, "function drawActiveReading(") + "\n" +
		sliceBalancedBlockAfter(t, indexHtml, "function redrawActiveReading(") + "\n"
}

// Pins: a filter, time window or testing change left one reading showing old
// cards, because each caller named the readings it knew by itself.
func TestJavaScriptBehaviorSharedRedrawReachesEveryBoardReading(t *testing.T) {
	probeOutput := runJavaScriptBehaviorProbe(t, "shared reading redraw", `
var viewState = { view: "board", lens: "" };
`+boardReadingsProbeSource(t, generateLiveSite(t))+`
var results = {};
Object.keys(boardReadings).forEach(function (lensName) {
  if (!boardReadings[lensName].drawReading) { return; }
  readingDrawCounts = {};
  viewState.view = "board";
  viewState.lens = lensName;
  redrawActiveReading();
  drawActiveReading(); // already drawn: a page switch must not draw it again
  viewState.view = "calendar";
  redrawActiveReading(); // hidden: stale, not drawn
  var drawsWhileHidden = Object.keys(readingDrawCounts).map(function (name) { return readingDrawCounts[name]; });
  viewState.view = "board";
  drawActiveReading();
  results[lensName] = { hidden: drawsWhileHidden, after: Object.keys(readingDrawCounts).map(function (name) { return readingDrawCounts[name]; }) };
});
process.stdout.write(JSON.stringify(results));`)
	var results map[string]struct{ Hidden, After []int }
	if decodeError := json.Unmarshal(probeOutput, &results); decodeError != nil {
		t.Fatalf("decode redraw results: %v (output %q)", decodeError, probeOutput)
	}
	for _, lensName := range []string{"user-request", "triage", "split-pane"} {
		got, present := results[lensName]
		if !present || !reflect.DeepEqual(got.Hidden, []int{1}) || !reflect.DeepEqual(got.After, []int{2}) {
			t.Errorf("%s: draws while hidden %v, after return %v; want one, then a second on return", lensName, got.Hidden, got.After)
		}
	}
}

// Pins: a step without a stamp was shown as done, or a new phase stamp in Go had
// no step on the card. Every stamp that Go can observe before completion moves
// the card to one step.
func TestJavaScriptBehaviorTriageStepsComeFromTheRecord(t *testing.T) {
	indexHtml := generateLiveSite(t)
	observedFields := []string{}
	for _, milestone := range phaseMilestonesOf(&RequestTicket{}) {
		if milestone.fieldName != "claimed_at" && milestone.fieldName != "completed_at" && milestone.fieldName != "release_at" {
			observedFields = append(observedFields, milestone.fieldName)
		}
	}
	observedFieldsJson, _ := json.Marshal(observedFields)
	probeOutput := runJavaScriptBehaviorProbe(t, "triage steps", `
`+rendererBracketDeclaration(t, "web/board-triage.js", "triageWorkSteps")+`
`+sliceBalancedBlockAfter(t, indexHtml, "function triageStepsFor(")+`
function stepWords(claimedAt, fieldNames) {
  return triageStepsFor({ claimedAt: claimedAt, phaseBreakdown: fieldNames.map(function (fieldName, index) {
    return { fieldName: fieldName, instant: "2026-12-26T10:0" + index + ":00Z" };
  }) }).map(function (step) { return step.stepName + ":" + step.stepState + (step.sinceInstant ? "@" + step.sinceInstant.slice(14, 16) : ""); }).join(" ");
}
var claimedAt = "2026-12-26T09:59:00Z";
var results = {
  claimedOnly: stepWords(claimedAt, []),
  building: stepWords(claimedAt, ["dispatch_at"]),
  merging: stepWords(claimedAt, ["planning_at", "dispatch_at", "builder_handback_at"]),
  noBuildStamp: stepWords(claimedAt, ["integration_at", "review_at"]),
  noStamp: stepWords("", [])
};
`+string(observedFieldsJson)+`.forEach(function (fieldName) {
  results["field:" + fieldName] = stepWords("", [fieldName]);
});
process.stdout.write(JSON.stringify(results));`)
	var results map[string]string
	if decodeError := json.Unmarshal(probeOutput, &results); decodeError != nil {
		t.Fatalf("decode triage steps: %v (output %q)", decodeError, probeOutput)
	}
	for caseName, want := range map[string]string{
		"claimedOnly":  "Prepare:now@59 Build:next Merge:next Review:next",
		"building":     "Prepare:done Build:now@00 Merge:next Review:next",
		"merging":      "Prepare:done Build:done Merge:now@02 Review:next",
		"noBuildStamp": "Prepare:done Build:unrecorded Merge:done Review:now@00",
		"noStamp":      "",
	} {
		if results[caseName] != want {
			t.Errorf("%s: steps = %q, want %q", caseName, results[caseName], want)
		}
	}
	for _, fieldName := range observedFields {
		if !strings.Contains(results["field:"+fieldName], ":now") {
			t.Errorf("stamp %s marks no step as current: %q", fieldName, results["field:"+fieldName])
		}
	}
}

// triageProbeSite is a small project with one card of each kind.
func triageProbeSite(t *testing.T) (string, string) {
	t.Helper()
	moment := time.Now().UTC().Truncate(time.Second)
	stamp := func(age time.Duration) string { return moment.Add(-age).Format(time.RFC3339) }
	repoRoot := writeVerifyFixture(t, []verifyFixtureFile{
		{"do-work/queue/REQ-801-question.md", "---\nid: REQ-801\ntitle: Choose the export format\nstatus: pending-answers\nuser_request: UR-80\nroute: B\ndomain: frontend\ncreated_at: " + stamp(5*time.Hour) + "\n---\n\n## What\n\nThe export needs one format.\n\n## Open Questions\n\n- [ ] Which format do you want?\n  Recommended: CSV, because every tool opens it\n"},
		{"do-work/queue/REQ-802-blocked.md", "---\nid: REQ-802\ntitle: Publish the release\nstatus: blocked\nblocked_by: the mail server is up\nblocked_at: " + stamp(3*time.Hour) + "\nroute: A\ndomain: backend\n---\n"},
		{"do-work/working/REQ-803-claimed.md", "---\nid: REQ-803\ntitle: Dock the details panel\nstatus: claimed\nuser_request: UR-80\nroute: C\ndomain: frontend\nclaimed_at: " + stamp(50*time.Minute) + "\ndispatch_at: " + stamp(40*time.Minute) + "\n---\n\n## What\n\nThe panel stays beside the cards.\n"},
		{"do-work/queue/REQ-804-ready.md", "---\nid: REQ-804\ntitle: Add a keyboard hint\nstatus: pending\nuser_request: UR-80\nroute: A\ndomain: frontend\ncreated_at: " + stamp(2*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-805-waiting.md", "---\nid: REQ-805\ntitle: Cache the status\nstatus: pending\ndepends_on: [REQ-803]\nassigned_to: red-session\ndomain: backend\ncreated_at: " + stamp(2*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-806-earmarked.md", "---\nid: REQ-806\ntitle: Rename the tabs\nstatus: pending\nassigned_to: blue-session\ndomain: backend\ncreated_at: " + stamp(2*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-808-blocked-and-waiting.md", "---\nid: REQ-808\ntitle: Move the old mails\nstatus: blocked\nblocked_by: the disk is mounted\nblocked_at: " + stamp(3*time.Hour) + "\ndepends_on: [REQ-803]\ndomain: backend\ncreated_at: " + stamp(5*time.Hour) + "\n---\n"},
		{"do-work/archive/REQ-807-done.md", "---\nid: REQ-807\ntitle: Speed up the tests\nstatus: completed\nuser_request: UR-80\nroute: B\ndomain: backend\nclaimed_at: " + stamp(4*time.Hour) + "\ncompleted_at: " + stamp(3*time.Hour) + "\n---\n\n## What\n\nHidden on finished cards.\n"},
	})
	board, buildError := buildBoard(repoRoot, moment, defaultRecentWindow,
		func(string, string) (time.Time, bool) { return time.Time{}, false })
	if buildError != nil {
		t.Fatal(buildError)
	}
	siteDirectory := t.TempDir()
	if generateError := generateStaticSite(siteDirectory, board); generateError != nil {
		t.Fatal(generateError)
	}
	indexBytes, readError := os.ReadFile(filepath.Join(siteDirectory, "index.html"))
	if readError != nil {
		t.Fatal(readError)
	}
	return siteDirectory, string(indexBytes)
}

// Pins REQ-911's red case: #board/triage opened Columns, and no reading put the
// waiting question first. Also pins the two traps of the card itself: Copy must
// not open the drawer, and the open drawer must leave the finished cards on
// screen.
func TestBrowserBehaviorTriageViewPutsWaitingWorkFirst(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := triageProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(
		t, "triage view", siteDirectory, indexHTML, "#board/triage", "--window-size=1440,900")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the triage button", `document.querySelector('[data-lens-target="triage"]')`)

	const readTriage = `(function () {
  function idsIn(listName) {
    return Array.from(document.querySelectorAll('[data-triage-list="' + listName + '"] [data-detail-id]')).map(function (node) { return node.dataset.detailId; });
  }
  function box(name) { return document.querySelector('[data-triage-section="' + name + '"]').getBoundingClientRect(); }
  var counts = {};
  document.querySelectorAll('.triage-summary [data-triage-count]').forEach(function (node) { counts[node.dataset.triageCount] = node.textContent; });
  return {
    shown: !document.getElementById("triage-view").hidden, columnsShown: !document.getElementById("kanban-columns").hidden,
    needs: idsIn("needs"), building: idsIn("building"), queued: idsIn("queued"), done: idsIn("done"), counts: counts,
    groups: Array.from(document.querySelectorAll('[data-triage-list="queued"] .triage-group-name')).map(function (node) { return node.textContent; }),
    needsText: document.querySelector('[data-triage-list="needs"]').textContent,
    doneText: document.querySelector('[data-triage-list="done"]').textContent,
    queuedNote: (document.querySelector('[data-triage-list="queued"] .triage-note') || { textContent: "" }).textContent,
    doneHeading: document.querySelector('[data-triage-section="done"] h2').textContent.trim(),
    needsLeft: box("needs").left, activeLeft: box("active").left, doneLeft: box("done").left, doneRight: box("done").right,
    needsTop: box("needs").top, activeTop: box("active").top, doneTop: box("done").top,
    drawerOpen: !document.querySelector(".detail-drawer").hidden, boardRight: document.getElementById("board-main").getBoundingClientRect().right,
    overflow: document.getElementById("triage-view").scrollWidth - document.getElementById("triage-view").clientWidth
  };
})()`
	type triageReading struct {
		Shown, ColumnsShown           bool
		Needs, Building, Queued, Done []string
		Groups                        []string
		Counts                        map[string]string
		NeedsText, DoneText           string
		QueuedNote                    string
		DoneHeading                   string
		NeedsLeft, ActiveLeft         float64
		DoneLeft, DoneRight           float64
		NeedsTop, ActiveTop, DoneTop  float64
		DrawerOpen                    bool
		BoardRight, Overflow          float64
	}
	measure := func(label string) triageReading {
		t.Helper()
		var reading triageReading
		session.decodeResult(t, label, session.evaluateInPage(t, readTriage), &reading)
		return reading
	}

	opened := measure("opened from its link")
	if !opened.Shown || opened.ColumnsShown {
		t.Fatalf("#board/triage did not open Triage: %+v", opened)
	}
	if !reflect.DeepEqual(opened.Needs, []string{"REQ-801", "REQ-802"}) || !reflect.DeepEqual(opened.Building, []string{"REQ-803"}) ||
		!reflect.DeepEqual(opened.Queued, []string{"REQ-804", "REQ-805", "REQ-808", "REQ-806"}) || !reflect.DeepEqual(opened.Done, []string{"REQ-807"}) {
		t.Errorf("cards are in the wrong part: %+v", opened)
	}
	if want := []string{"Ready", "Waiting", "Earmarked"}; !reflect.DeepEqual(opened.Groups, want) {
		t.Errorf("queued groups = %v, want %v", opened.Groups, want)
	}
	if want := map[string]string{"needs": "2", "building": "1", "queued": "4", "done": "1"}; !reflect.DeepEqual(opened.Counts, want) {
		t.Errorf("counts = %v, want %v", opened.Counts, want)
	}
	for _, wantText := range []string{"Which format do you want?", "CSV, because every tool opens it", "do-work clarify", "the mail server is up"} {
		if !strings.Contains(opened.NeedsText, wantText) {
			t.Errorf("Needs you does not show %q: %q", wantText, opened.NeedsText)
		}
	}
	// A card can be held by more than one thing, and each of them must be solved.
	for requestId, want := range map[string]string{
		"REQ-805": "Waits for REQ-803 | Kept for red-session",
		"REQ-808": "Blocked by: the disk is mounted | Waits for REQ-803",
	} {
		holdLines := session.evaluateStringInPage(t, `Array.from(document.querySelector('.triage-card [data-detail-id="`+requestId+`"]').closest(".triage-card").querySelectorAll(".triage-hold")).map(function (node) { return node.textContent; }).join(" | ")`)
		if holdLines != want {
			t.Errorf("%s is held by %q, want %q", requestId, holdLines, want)
		}
	}
	if strings.Count(opened.NeedsText, "do-work clarify") != 1 {
		t.Errorf("the answer command belongs only on the card that waits for an answer: %q", opened.NeedsText)
	}
	if strings.Contains(opened.DoneText, "Hidden on finished cards") || !strings.Contains(opened.DoneHeading, "the last 24 hours") {
		t.Errorf("finished part = heading %q, text %q", opened.DoneHeading, opened.DoneText)
	}
	if !(opened.NeedsLeft < opened.ActiveLeft && opened.ActiveLeft < opened.DoneLeft) || opened.Overflow > 0 {
		t.Errorf("the three parts do not stand side by side: %+v", opened)
	}

	session.evaluateInPage(t, `(document.querySelector('[data-route-filter="A"]').click(), true)`)
	filtered := measure("route A")
	if want := map[string]string{"needs": "1 / 2", "building": "0 / 1", "queued": "1 / 4", "done": "0 / 1"}; !reflect.DeepEqual(filtered.Counts, want) {
		t.Errorf("route A counts = %v, want %v", filtered.Counts, want)
	}
	if opened.QueuedNote != "" || !strings.HasPrefix(filtered.QueuedNote, "3 queued requests have no route yet.") {
		t.Errorf("note about queued cards without a route: %q before the filter, %q under route A", opened.QueuedNote, filtered.QueuedNote)
	}
	session.evaluateInPage(t, `(document.getElementById("filter-clear").click(), true)`)
	if cleared := measure("cleared"); !reflect.DeepEqual(cleared.Counts, opened.Counts) {
		t.Errorf("Clear left the route filter on: %v", cleared.Counts)
	}

	clickMiddleOf := func(selector string) {
		t.Helper()
		var target struct{ X, Y float64 }
		session.decodeResult(t, "click target "+selector, session.evaluateInPage(t, `(function () {
  var node = document.querySelector('`+selector+`');
  node.scrollIntoView({ block: "center" });
  var bounds = node.getBoundingClientRect();
  return { x: bounds.left + bounds.width / 2, y: bounds.top + bounds.height / 2 };
})()`), &target)
		session.pressTrustedMouseAt(t, target.X, target.Y)
		session.releaseTrustedMouseAt(t, target.X, target.Y)
	}
	clickMiddleOf(`[data-triage-list="needs"] [data-copy-command]`)
	session.waitForPageCondition(t, "copy feedback", `/Cop/.test(document.querySelector('[data-copy-command]').textContent) && document.querySelector('[data-copy-command]').className.indexOf('is-cop') !== -1`)
	if measure("after Copy").DrawerOpen {
		t.Error("Copy opened the drawer")
	}
	// The question text, not the title: the whole card is the target.
	clickMiddleOf(`[data-triage-list="needs"] .triage-question`)
	session.waitForPageCondition(t, "the drawer", `!document.querySelector(".detail-drawer").hidden`)
	const openCards = `Array.from(document.querySelectorAll('.triage-card.is-open [aria-current="true"]')).map(function (node) { return node.dataset.detailId; }).join(",")`
	if marked := session.evaluateStringInPage(t, openCards); marked != "REQ-801" {
		t.Errorf("cards marked as open = %q, want REQ-801", marked)
	}
	session.evaluateInPage(t, `(document.querySelector('[data-window-hours="48"]').click(), true)`)
	if marked := session.evaluateStringInPage(t, openCards); marked != "REQ-801" {
		t.Errorf("after a redraw the cards marked as open = %q, want REQ-801", marked)
	}
	docked := measure("drawer open")
	if docked.DoneRight > docked.BoardRight || docked.DoneRight <= docked.DoneLeft || docked.Overflow > 0 {
		t.Errorf("the open drawer covers the finished cards: %+v", docked)
	}
	session.evaluateInPage(t, `(document.getElementById("detail-close").click(), true)`)
	if marked := session.evaluateStringInPage(t, openCards); marked != "" {
		t.Errorf("the closed drawer left %q marked as open", marked)
	}

	// The top bar has three rows at this width, so a height that guesses the bar
	// lets the sticky part run past the bottom of the window.
	session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 1160, "height": 600, "deviceScaleFactor": 1, "mobile": false}, true)
	var sticky struct{ Limit, Room float64 }
	session.decodeResult(t, "sticky height", session.evaluateInPage(t, `({
  limit: parseFloat(getComputedStyle(document.querySelector(".triage-needs")).maxHeight),
  room: document.getElementById("board-main").clientHeight
})`), &sticky)
	if !(sticky.Limit > 0 && sticky.Limit <= sticky.Room) {
		t.Errorf("Needs you may be %.0fpx high, but the board shows %.0fpx", sticky.Limit, sticky.Room)
	}

	session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 420, "height": 900, "deviceScaleFactor": 1, "mobile": false}, true)
	narrow := measure("420px")
	if !(narrow.NeedsTop < narrow.ActiveTop && narrow.ActiveTop < narrow.DoneTop) || narrow.NeedsLeft != narrow.DoneLeft || narrow.Overflow > 0 {
		t.Errorf("at 420px the parts do not stack in reading order: %+v", narrow)
	}
}

// Pins: small text on a tinted box was too pale to read in one of the themes.
func TestBrowserBehaviorTriageTextKeepsReadableContrast(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := triageProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(t, "triage contrast", siteDirectory, indexHTML, "#board/triage")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the triage cards", `document.querySelectorAll('.triage-card').length === 8`)
	assertReadableContrast(t, session, "triage-view")
}

// assertReadableContrast measures every text of one view in light and in dark.
func assertReadableContrast(t *testing.T, session *trustedInputBrowserSession, viewId string) {
	t.Helper()
	for _, scheme := range []string{"light", "dark"} {
		session.callDevToolsMethod(t, "Emulation.setEmulatedMedia", map[string]any{
			"features": []map[string]string{{"name": "prefers-color-scheme", "value": scheme}}}, true)
		var measured struct {
			Scheme string
			Count  int
			Weak   []string
		}
		session.decodeResult(t, "contrast "+scheme, session.evaluateInPage(t, `(async function () {
  await Promise.all(document.getAnimations().map(function (animation) { return animation.finished; }));
  var canvas = document.createElement("canvas").getContext("2d", { willReadFrequently: true });
  function paint(colours) { // back to front, so every translucent layer is composited
    canvas.clearRect(0, 0, 1, 1);
    colours.forEach(function (colour) { canvas.fillStyle = colour; canvas.fillRect(0, 0, 1, 1); });
    return Array.from(canvas.getImageData(0, 0, 1, 1).data).slice(0, 3);
  }
  function luminance(rgb) {
    var linear = rgb.map(function (channel) { channel /= 255; return channel <= 0.04045 ? channel / 12.92 : Math.pow((channel + 0.055) / 1.055, 2.4); });
    return 0.2126 * linear[0] + 0.7152 * linear[1] + 0.0722 * linear[2];
  }
  var walker = document.createTreeWalker(document.getElementById("`+viewId+`"), NodeFilter.SHOW_TEXT);
  var weak = [], count = 0;
  while (walker.nextNode()) {
    var node = walker.currentNode.parentElement;
    if (!walker.currentNode.textContent.trim() || !node.getClientRects().length) { continue; }
    count += 1;
    var layers = [];
    for (var ancestor = node; ancestor; ancestor = ancestor.parentElement) { layers.unshift(getComputedStyle(ancestor).backgroundColor); }
    var back = luminance(paint(layers));
    var front = luminance(paint(layers.concat([getComputedStyle(node).color])));
    var ratio = (Math.max(front, back) + 0.05) / (Math.min(front, back) + 0.05);
    if (ratio < 4.5) { weak.push(walker.currentNode.textContent.trim().slice(0, 30) + " " + ratio.toFixed(2)); }
  }
  return { scheme: matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light", count: count, weak: weak };
})()`), &measured)
		if measured.Scheme != scheme || measured.Count < 30 {
			t.Fatalf("measured %d texts in scheme %q, want the whole view in %q", measured.Count, measured.Scheme, scheme)
		}
		if len(measured.Weak) > 0 {
			t.Errorf("%s: text below 4.5:1: %v", scheme, measured.Weak)
		}
	}
}
