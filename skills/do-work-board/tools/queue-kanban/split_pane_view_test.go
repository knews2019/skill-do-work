package main

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Pins: the pane offered a command that does not fit the card, such as
// `do-work run` on a card that waits for another request.
func TestJavaScriptBehaviorSplitPaneCommandFitsTheCard(t *testing.T) {
	probeOutput := runJavaScriptBehaviorProbe(t, "split pane commands", `
`+sliceBalancedBlockAfter(t, generateLiveSite(t), "function splitPaneCommandFor(")+`
function commandText(status, queueGroup, extraFields) {
  var command = splitPaneCommandFor("REQ-9", Object.assign({ status: status }, extraFields), queueGroup);
  return command ? command.commandText : "";
}
process.stdout.write(JSON.stringify({
  "pending-answers": commandText("pending-answers"),
  "claimed": commandText("claimed"),
  "ready": commandText("pending", "ready"),
  "waiting": commandText("pending", "waiting"),
  "blocked that waits for a request": commandText("blocked", "waiting"),
  "earmarked": commandText("pending", "earmarked"),
  "blocked": commandText("blocked"),
  "blocked with a check the run repeats": commandText("blocked", undefined, { blockedCheck: "true" }),
  "failed": commandText("failed"),
  "completed": commandText("completed")
}));`)
	var commands map[string]string
	if decodeError := json.Unmarshal(probeOutput, &commands); decodeError != nil {
		t.Fatalf("decode commands: %v (output %q)", decodeError, probeOutput)
	}
	want := map[string]string{
		"pending-answers":                      "do-work clarify",
		"claimed":                              "do-work catch-up REQ-9",
		"ready":                                "do-work run REQ-9",
		"waiting":                              "",
		"blocked that waits for a request":     "",
		"earmarked":                            "do-work run REQ-9",
		"blocked":                              "do-work clarify",
		"blocked with a check the run repeats": "",
		"failed":                               "",
		"completed":                            "",
	}
	if !reflect.DeepEqual(commands, want) {
		t.Errorf("commands = %v\nwant %v", commands, want)
	}
}

// splitPaneProbeSite is a project with a card of each kind and enough queued
// cards that the list has to scroll.
func splitPaneProbeSite(t *testing.T) (string, string) {
	t.Helper()
	moment := time.Now().UTC().Truncate(time.Second)
	stamp := func(age time.Duration) string { return moment.Add(-age).Format(time.RFC3339) }
	files := []verifyFixtureFile{
		{"do-work/queue/REQ-801-question.md", "---\nid: REQ-801\ntitle: Choose the export format\nstatus: pending-answers\nuser_request: UR-80\nroute: B\ndomain: frontend\ncreated_at: " + stamp(5*time.Hour) + "\n---\n\n## What\n\nThe export needs one format.\n\n## Open Questions\n\n- [ ] Which format do you want?\n  Recommended: CSV, because every tool opens it\n"},
		{"do-work/working/REQ-803-claimed.md", "---\nid: REQ-803\ntitle: Dock the details panel\nstatus: claimed\nuser_request: UR-80\nroute: C\ndomain: frontend\nclaimed_at: " + stamp(50*time.Minute) + "\nwrite_set: [web/panel.js, web/panel.css]\nestimate:\n  p50_active_minutes: 90\n---\n\n## What\n\nThe panel stays beside the cards.\n\n## Scope\n\n- [x] The panel **opens**\n- [ ] The panel closes\n\n## AI Execution State (P-A-U Loop)\n\n- [ ] **[PLAN]:** builder bookkeeping\n"},
		{"do-work/archive/REQ-807-done.md", "---\nid: REQ-807\ntitle: Speed up the tests\nstatus: completed\nuser_request: UR-81\nroute: B\ndomain: backend\nclaimed_at: " + stamp(4*time.Hour) + "\ncompleted_at: " + stamp(3*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-840-waiting.md", "---\nid: REQ-840\ntitle: Cache the status\nstatus: pending\nuser_request: UR-81\ndepends_on: [REQ-803]\nassigned_to: blue-session\ndomain: backend\ncreated_at: " + stamp(2*time.Hour) + "\n---\n"},
	}
	for requestNumber := 810; requestNumber < 830; requestNumber++ {
		files = append(files, verifyFixtureFile{
			fmt.Sprintf("do-work/queue/REQ-%d-ready.md", requestNumber),
			fmt.Sprintf("---\nid: REQ-%d\ntitle: Queued work %d\nstatus: pending\nuser_request: UR-81\ndomain: backend\ncreated_at: %s\n---\n", requestNumber, requestNumber, stamp(2*time.Hour)),
		})
	}
	return probeSiteFromFiles(t, moment, files)
}

// Pins REQ-912's red case: #board/split-pane opened Columns. A click must fill
// the pane without opening the drawer, and a filter that hides the selected card
// must select the first visible one. Also pins what a reader loses easily: the
// focus and the scroll place on a redraw, and one card shown in two places.
func TestBrowserBehaviorSplitPaneKeepsListAndDetailsTogether(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := splitPaneProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(
		t, "split pane", siteDirectory, indexHTML, "#board/split-pane", "--window-size=1440,900")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the split pane button", `document.querySelector('[data-lens-target="split-pane"]')`)

	type splitPaneReading struct {
		Shown, ColumnsShown, PaneShown, DrawerOpen, ClearShown bool
		Selected, SelectedCount, PaneId, PaneText, DrawerId    string
		Lines                                                  int
		Groups, Tiles, Pressed, UserRequests                   []string
		Checklist, Files                                       []string
		Focused                                                string
		ListScroll, ListOverflow, LineHeight                   float64
		NavRight, ListLeft, ListRight, PaneLeft                float64
		NavTop, ListTop, PaneTop, Overflow, BoardOverflow      float64
	}
	measure := func(label string) splitPaneReading {
		t.Helper()
		var reading splitPaneReading
		session.decodeResult(t, label, session.evaluateInPage(t, `(function () {
  function texts(selector) { return Array.from(document.querySelectorAll(selector)).map(function (node) { return node.textContent.replace(/\s+/g, " ").trim(); }); }
  function box(id) { return document.getElementById(id).getBoundingClientRect(); }
  var view = document.getElementById("split-pane-view"), list = document.getElementById("split-list"), pane = document.getElementById("split-detail");
  var selected = list.querySelectorAll('[role="option"][aria-selected="true"]');
  var boardMain = document.getElementById("board-main");
  return {
    shown: !view.hidden, columnsShown: !document.getElementById("kanban-columns").hidden, paneShown: pane.getClientRects().length > 0,
    drawerOpen: !document.querySelector(".detail-drawer").hidden, clearShown: !document.getElementById("filter-clear").hidden,
    selected: selected.length ? selected[0].dataset.splitRequest : "", selectedCount: String(selected.length),
    paneId: document.getElementById("split-detail-id").textContent, paneText: pane.textContent, drawerId: document.getElementById("detail-id").textContent,
    lines: list.querySelectorAll('[role="option"]').length,
    groups: texts("#split-list .split-group-heading"), tiles: texts(".split-tile strong"),
    pressed: texts('.split-nav [aria-pressed="true"]'), userRequests: texts("[data-split-user-request]"),
    checklist: texts(".split-check"), files: texts("#split-detail .detail-file"),
    focused: document.activeElement.id, listScroll: list.scrollTop, listOverflow: list.scrollHeight - list.clientHeight,
    lineHeight: (list.querySelector('[role="option"]') || list).getBoundingClientRect().height,
    navRight: box("split-nav").right, listLeft: box("split-list").left, listRight: box("split-list").right, paneLeft: box("split-detail").left,
    navTop: box("split-nav").top, listTop: box("split-list").top, paneTop: box("split-detail").top,
    overflow: view.scrollWidth - view.clientWidth, boardOverflow: boardMain.scrollHeight - boardMain.clientHeight
  };
})()`), &reading)
		return reading
	}
	clickOn := func(selector string) {
		t.Helper()
		// A change of the board's size moves the list one frame later.
		session.evaluateInPage(t, `new Promise(function (settled) { requestAnimationFrame(function () { requestAnimationFrame(function () { settled(true); }); }); })`)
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
	pressKey := func(keyName string, keyCode int) {
		t.Helper()
		for _, eventType := range []string{"keyDown", "keyUp"} {
			session.callDevToolsMethod(t, "Input.dispatchKeyEvent", map[string]any{
				"type": eventType, "key": keyName, "code": keyName, "windowsVirtualKeyCode": keyCode}, true)
		}
	}
	search := func(text string) {
		t.Helper()
		session.evaluateInPage(t, `(function () { var box = document.getElementById("filter-search"); box.value = "`+text+`"; box.dispatchEvent(new Event("input")); return true; })()`)
	}

	opened := measure("opened from its link")
	if !opened.Shown || opened.ColumnsShown || !opened.PaneShown {
		t.Fatalf("#board/split-pane did not open Split pane: %+v", opened)
	}
	if opened.Lines != 24 || opened.Selected != "REQ-801" || opened.SelectedCount != "1" || opened.PaneId != "REQ-801" {
		t.Errorf("opened with %d lines, %q selected, %q in the pane; want 24 lines and the first card", opened.Lines, opened.Selected, opened.PaneId)
	}
	if want := []string{"1", "1", "21", "1"}; !reflect.DeepEqual(opened.Tiles, want) {
		t.Errorf("tiles = %v, want %v", opened.Tiles, want)
	}
	if want := []string{"Needs input / Blocked 1", "Building now 1", "Queued next 21", "Done in the last 24 hours 1"}; !reflect.DeepEqual(opened.Groups, want) {
		t.Errorf("groups = %q, want %q", opened.Groups, want)
	}
	if !(opened.NavRight <= opened.ListLeft && opened.ListRight <= opened.PaneLeft) || opened.Overflow > 0 {
		t.Errorf("the three parts do not stand side by side: %+v", opened)
	}
	if opened.ListOverflow <= 0 || opened.BoardOverflow > 0 {
		t.Errorf("the list must scroll by itself and the page must not: list %+.0f, page %+.0f", opened.ListOverflow, opened.BoardOverflow)
	}

	clickOn(`[data-split-request="REQ-803"]`)
	clicked := measure("claimed card clicked")
	if clicked.PaneId != "REQ-803" || clicked.Selected != "REQ-803" || clicked.DrawerOpen {
		t.Errorf("a click must fill the pane and leave the drawer closed: %+v", clicked)
	}
	for _, wantText := range []string{"UR-80", "claimed", "Dock the details panel", "The panel stays beside the cards.", "do-work catch-up REQ-803", "frontend", "1 of 2 ticked"} {
		if !strings.Contains(clicked.PaneText, wantText) {
			t.Errorf("the pane does not show %q: %q", wantText, clicked.PaneText)
		}
	}
	if strings.Contains(clicked.PaneText, "Blocked by") {
		t.Errorf("a claimed card is not blocked, but the pane says so: %q", clicked.PaneText)
	}
	if want := []string{"ticked: The panel opens", "not ticked: The panel closes"}; !reflect.DeepEqual(clicked.Checklist, want) {
		t.Errorf("checklist = %q, want %q", clicked.Checklist, want)
	}
	if want := []string{"web/panel.js", "web/panel.css"}; !reflect.DeepEqual(clicked.Files, want) {
		t.Errorf("declared files = %q, want %q", clicked.Files, want)
	}
	if lineText := session.evaluateStringInPage(t, `document.querySelector('[data-split-request="REQ-803"]').textContent`); !strings.Contains(lineText, "/ 1h 30m") {
		t.Errorf("the claimed line does not show its estimate: %q", lineText)
	}

	// The keyboard, and a redraw while the list is in use.
	pressKey("End", 35)
	if finished := measure("the finished card"); strings.Contains(finished.PaneText, "Blocked by") {
		t.Errorf("a finished card is not blocked, but the pane says so: %q", finished.PaneText)
	}
	pressKey("ArrowUp", 38)
	moved := measure("End, then up")
	if moved.Selected != "REQ-840" || moved.PaneId != "REQ-840" || moved.ListScroll <= 0 {
		t.Errorf("End and up must select REQ-840 and scroll to it: %+v", moved)
	}
	if !strings.Contains(moved.PaneText, "Waits for REQ-803") || !strings.Contains(moved.PaneText, "Kept for blue-session") || strings.Contains(moved.PaneText, "do-work run") || len(moved.Files)+len(moved.Checklist) > 0 || strings.Contains(moved.PaneText, "Checklist") {
		t.Errorf("a waiting card must say so and leave out what it does not have: %q", moved.PaneText)
	}
	session.evaluateInPage(t, `(document.querySelector('[data-window-hours="48"]').click(), true)`)
	if redrawn := measure("redrawn"); redrawn.Focused != "split-list" || redrawn.Selected != "REQ-840" || redrawn.ListScroll != moved.ListScroll {
		t.Errorf("a redraw moved the reader: focus %q, selected %q, scroll %.0f, want split-list, REQ-840, %.0f",
			redrawn.Focused, redrawn.Selected, redrawn.ListScroll, moved.ListScroll)
	}

	pressKey("Enter", 13)
	docked := measure("full record open")
	if !docked.DrawerOpen || docked.DrawerId != "REQ-840" || docked.PaneShown {
		t.Errorf("Enter must open the full record in the place of the pane: %+v", docked)
	}
	clickOn(`[data-split-request="REQ-803"]`)
	pressKey("ArrowDown", 40)
	followed := measure("list used beside the drawer")
	if followed.DrawerId != "REQ-810" || followed.Selected != "REQ-810" || followed.Focused != "split-list" || followed.PaneShown {
		t.Errorf("the drawer must follow the list and leave the focus there: %+v", followed)
	}
	pressKey("Escape", 27)
	if closed := measure("drawer closed"); closed.DrawerOpen || !closed.PaneShown || closed.PaneId != "REQ-810" {
		t.Errorf("closing the drawer must bring the pane back with the same card: %+v", closed)
	}

	search("export")
	filtered := measure("filter hides the selected card")
	if filtered.Lines != 1 || filtered.Selected != "REQ-801" || filtered.PaneId != "REQ-801" {
		t.Errorf("the first visible card must take over: %+v", filtered)
	}
	if want := []string{"1", "0 / 1", "0 / 21", "0 / 1"}; !reflect.DeepEqual(filtered.Tiles, want) {
		t.Errorf("tiles under a filter = %v, want %v", filtered.Tiles, want)
	}
	search("no card has this text")
	if empty := measure("no match"); empty.Selected != "" || empty.PaneId != "" || strings.Contains(empty.PaneText, "Choose the export format") {
		t.Errorf("an empty list must leave no card in the pane: %+v", empty)
	}
	search("")

	clickOn(`[data-split-status="queued"]`)
	narrowed := measure("Queued next only")
	if narrowed.Lines != 21 || !narrowed.ClearShown || !reflect.DeepEqual(narrowed.UserRequests, []string{"All URs 21", "UR-80 0", "UR-81 21"}) {
		t.Errorf("status choice: %d lines, Clear shown %v, URs %q", narrowed.Lines, narrowed.ClearShown, narrowed.UserRequests)
	}
	clickOn(`[data-split-user-request="UR-80"]`)
	if both := measure("status and UR"); both.Lines != 0 || !reflect.DeepEqual(both.Pressed, []string{"Queued next 0", "UR-80 0"}) {
		t.Errorf("status and UR: %d lines, pressed %q", both.Lines, both.Pressed)
	}
	clickOn(`[data-split-status=""]`)
	if all := measure("All items"); all.Lines != 24 || all.ClearShown || !reflect.DeepEqual(all.Pressed, []string{"All items 24", "All URs 24"}) {
		t.Errorf("All items must bring everything back: %+v", all)
	}
	clickOn(`[data-split-user-request="UR-81"]`)
	clickOn(`#filter-clear`)
	if cleared := measure("Clear"); cleared.Lines != 24 || cleared.ClearShown {
		t.Errorf("Clear left the UR choice on: %+v", cleared)
	}

	clickOn(`#split-compact`)
	if compact := measure("compact"); !(compact.LineHeight < opened.LineHeight) {
		t.Errorf("compact lines are %.0fpx high, normal ones %.0fpx", compact.LineHeight, opened.LineHeight)
	}

	// Another lens button must not give the top bar a fourth row.
	for _, width := range []int{1040, 1160, 1280} {
		session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
			"width": width, "height": 700, "deviceScaleFactor": 1, "mobile": false}, true)
		var rowCount int
		session.decodeResult(t, "top bar rows", session.evaluateInPage(t, `new Set(Array.from(document.querySelectorAll(".board-controls > .control-group:not([hidden])")).map(function (group) { return group.offsetTop; })).size`), &rowCount)
		if rowCount > 3 {
			t.Errorf("at %dpx the top bar has %d rows of controls, want 3", width, rowCount)
		}
	}
	session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 420, "height": 900, "deviceScaleFactor": 1, "mobile": false}, true)
	narrow := measure("420px")
	if !(narrow.NavTop < narrow.ListTop && narrow.ListTop < narrow.PaneTop) || narrow.Overflow > 0 || !narrow.PaneShown {
		t.Errorf("at 420px the parts do not stack: %+v", narrow)
	}
}

// Pins two ways to lose the place beside the open drawer. The drawer takes 620px,
// so a common laptop window got the phone layout, with the list below the fold.
// And the highlighted line could be another card than the one in the drawer.
func TestBrowserBehaviorSplitPaneListStaysInStepWithTheDrawer(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := splitPaneProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(
		t, "split pane beside the drawer", siteDirectory, indexHTML, "#board/split-pane", "--window-size=1440,900")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the lines", `document.querySelectorAll('#split-list [role="option"]').length === 24`)

	type placeReading struct {
		Selected, DrawerId, Narrowing     string
		SelectedInView, NavShown          bool
		LinesInView, LinesBelow           int
		ListWidth, ListOverflow, Overflow float64
		TopBarTop                         float64
	}
	measure := func(label string) placeReading {
		t.Helper()
		var reading placeReading
		session.decodeResult(t, label, session.evaluateInPage(t, `(async function () {
  // Two frames: the list follows a change of its size in the first one.
  await new Promise(function (resolve) { requestAnimationFrame(function () { requestAnimationFrame(resolve); }); });
  var list = document.getElementById("split-list"), listBox = list.getBoundingClientRect();
  var boardBox = document.getElementById("board-main").getBoundingClientRect();
  function isInView(line) {
    var box = line.getBoundingClientRect();
    var heading = line.parentNode.querySelector(".split-group-heading").getBoundingClientRect();
    return box.height > 0 && box.top >= Math.max(listBox.top, boardBox.top, heading.bottom) - 1 && box.bottom <= Math.min(listBox.bottom, boardBox.bottom, innerHeight) + 1;
  }
  var selected = list.querySelector('[aria-selected="true"]');
  var narrowing = document.getElementById("split-list-narrowing");
  return {
    selected: selected ? selected.dataset.splitRequest : "", selectedInView: !!selected && isInView(selected),
    drawerId: document.querySelector(".detail-drawer").hidden ? "" : document.getElementById("detail-id").textContent,
    narrowing: narrowing && narrowing.getClientRects().length ? narrowing.textContent : "",
    navShown: document.getElementById("split-nav").getClientRects().length > 0,
    linesBelow: selected ? Array.from(list.querySelectorAll('[role="option"]')).filter(function (line) { return isInView(line) && line.getBoundingClientRect().top > selected.getBoundingClientRect().top; }).length : 0,
    linesInView: Array.from(list.querySelectorAll('[role="option"]')).filter(isInView).length,
    topBarTop: document.querySelector(".board-topbar").getBoundingClientRect().top,
    listWidth: listBox.width, listOverflow: list.scrollWidth - list.clientWidth,
    overflow: document.getElementById("split-pane-view").scrollWidth - document.getElementById("split-pane-view").clientWidth
  };
})()`), &reading)
		return reading
	}
	run := func(script string) {
		t.Helper()
		session.evaluateInPage(t, `(function () { `+script+`; return true; })()`)
	}
	search := func(text string) {
		t.Helper()
		run(`var box = document.getElementById("filter-search"); box.value = "` + text + `"; box.dispatchEvent(new Event("input"))`)
	}

	for _, width := range []int{1024, 1100, 1280, 1366} {
		session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
			"width": width, "height": 800, "deviceScaleFactor": 1, "mobile": false}, true)
		// From the top of the list, so the line stands at the lower edge when the
		// drawer opens and the lines get higher.
		run(`document.getElementById("split-list").scrollTop = 0; document.querySelector('[data-split-request="REQ-820"]').click(); document.getElementById("split-full-record").click()`)
		for _, drawerWidth := range []string{"620px", "2000px"} {
			run(`document.documentElement.style.setProperty("--detail-panel-width", "` + drawerWidth + `")`)
			beside := measure("beside the drawer")
			if beside.Selected != "REQ-820" || beside.DrawerId != "REQ-820" || !beside.SelectedInView || beside.LinesInView < 4 || beside.LinesBelow < 1 || beside.ListOverflow > 0 || beside.Overflow > 0 || beside.TopBarTop != 0 {
				t.Errorf("%dpx window, drawer %s: the list must show the selected line and lines around it, and the top bar must stay: %+v", width, drawerWidth, beside)
			}
		}
		run(`document.documentElement.style.removeProperty("--detail-panel-width"); document.getElementById("detail-close").click()`)
		if closed := measure("drawer closed"); !closed.SelectedInView || !closed.NavShown {
			t.Errorf("%dpx window: closing the drawer lost the place: %+v", width, closed)
		}
	}

	// Where the lists on the left have no room, the reader still sees what they chose.
	session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 1280, "height": 800, "deviceScaleFactor": 1, "mobile": false}, true)
	run(`document.querySelector('[data-split-status="queued"]').click(); document.querySelector('[data-split-user-request="UR-81"]').click(); document.getElementById("split-full-record").click()`)
	if narrowed := measure("narrowed list"); !narrowed.NavShown && narrowed.Narrowing != "Only Queued next, UR-81" {
		t.Errorf("nothing says that the list is narrowed: %+v", narrowed)
	}
	run(`document.getElementById("filter-clear").click()`)
	if cleared := measure("cleared list"); cleared.Narrowing != "" {
		t.Errorf("the list still says it is narrowed: %+v", cleared)
	}

	// A filter without a match, then other ways to the open record.
	inStep := func(label, wantId string) {
		t.Helper()
		if reading := measure(label); reading.Selected != wantId || reading.DrawerId != wantId || !reading.SelectedInView {
			t.Errorf("%s: line %q, drawer %q, in view %v; want %s in both", label, reading.Selected, reading.DrawerId, reading.SelectedInView, wantId)
		}
	}
	run(`document.querySelector('[data-split-request="REQ-825"]').click()`)
	search("no card has this text")
	search("")
	inStep("no match, then cleared", "REQ-825")
	search("no card has this text")
	search("export")
	inStep("no match, then a filter that hides the open card", "REQ-801")
	search("")
	run(`document.getElementById("detail-close").click(); document.querySelector('[data-lens-target="flat"]').click(); document.querySelector('#kanban-columns [data-detail-id="REQ-826"]').click(); document.querySelector('[data-lens-target="split-pane"]').click()`)
	inStep("opened in Columns", "REQ-826")
	run(`document.querySelector('[data-view-target="activity"]').click(); document.querySelector('#view-activity [data-detail-id="REQ-803"]').click(); document.querySelector('[data-view-target="board"]').click()`)
	inStep("opened on another page", "REQ-803")
	// A search that keeps only the open card, then its end.
	run(`document.querySelector('[data-split-request="REQ-828"]').click()`)
	search("req-828")
	search("")
	inStep("only the open card, then cleared", "REQ-828")
	run(`document.getElementById("split-list").scrollTop = 0; document.querySelector('[data-window-hours="48"]').click()`)
	inStep("redrawn beside the drawer", "REQ-828")
	run(`document.getElementById("detail-close").click()`)
	search("req-828")
	search("")
	if reading := measure("the same without the drawer"); reading.Selected != "REQ-828" || !reading.SelectedInView {
		t.Errorf("a filter that ended left the selected line out of view: %+v", reading)
	}
	// The lines are higher beside the drawer, so the same scroll place is another
	// part of the list when the record is closed on another page.
	run(`document.documentElement.style.setProperty("--detail-panel-width", "2000px"); document.querySelector('[data-split-request="REQ-816"]').click(); document.getElementById("split-full-record").click()`)
	inStep("a record in the middle of the list", "REQ-816")
	run(`document.querySelector('[data-view-target="activity"]').click(); document.getElementById("detail-close").click(); document.querySelector('[data-view-target="board"]').click()`)
	if reading := measure("the record closed on another page"); reading.Selected != "REQ-816" || !reading.SelectedInView {
		t.Errorf("a record closed on another page left the selected line out of view: %+v", reading)
	}
	run(`document.documentElement.style.removeProperty("--detail-panel-width"); document.querySelector('[data-split-request="REQ-840"]').click(); document.getElementById("split-full-record").click(); document.querySelector('.detail-drawer [data-detail-id="REQ-803"]').click()`)
	inStep("a link inside the drawer", "REQ-803")
}

func TestBrowserBehaviorSplitPaneTextKeepsReadableContrast(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := triageProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(t, "split pane contrast", siteDirectory, indexHTML, "#board/split-pane")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the lines", `document.querySelectorAll('#split-list [role="option"]').length === 8`)
	for _, requestId := range []string{"REQ-801", "REQ-802", "REQ-803", "REQ-805", "REQ-806", "REQ-807", "REQ-808"} {
		session.evaluateInPage(t, `(document.querySelector('[data-split-request="`+requestId+`"]').click(), true)`)
		assertReadableContrastInEverySet(t, session, "split-pane-view")
	}
}
