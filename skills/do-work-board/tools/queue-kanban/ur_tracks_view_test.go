package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// probeSiteFromFiles builds a static board from a made-up project and returns
// its folder and its page.
func probeSiteFromFiles(t *testing.T, moment time.Time, files []verifyFixtureFile) (string, string) {
	t.Helper()
	board, buildError := buildBoard(writeVerifyFixture(t, files), moment, defaultRecentWindow,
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

// Pins: a dependency was marked in one direction only, or a cancelled card was
// silently left out of the figure that By UR shows beside it.
func TestJavaScriptBehaviorTrackWordsNameTheLinkAndTheCancelledCards(t *testing.T) {
	indexHtml := generateLiveSite(t)
	probeOutput := runJavaScriptBehaviorProbe(t, "track words", `
var requestsById = {
  "REQ-1": { dependsOn: ["REQ-9"] },
  "REQ-2": { dependsOn: ["REQ-1"] },
  "REQ-3": { dependsOn: ["REQ-4"] },
  "REQ-4": { dependsOn: ["REQ-3"] },
  "REQ-5": {}
};
`+sliceBalancedBlockAfter(t, indexHtml, "function trackLinkWords(")+`
`+sliceBalancedBlockAfter(t, indexHtml, "function trackProgressText(")+`
process.stdout.write(JSON.stringify({
  "a dependency": trackLinkWords("REQ-1", "REQ-2").join(" | "),
  "a dependent": trackLinkWords("REQ-2", "REQ-1").join(" | "),
  "both ways": trackLinkWords("REQ-3", "REQ-4").join(" | "),
  "no link": trackLinkWords("REQ-5", "REQ-1").join(" | "),
  "selected card without a record": trackLinkWords("REQ-1", "REQ-9").join(" | "),
  "all successful": trackProgressText({ successfulCount: 1, resolvedCount: 1, totalCount: 3 }),
  "one cancelled": trackProgressText({ successfulCount: 1, resolvedCount: 2, totalCount: 3 })
}));`)
	var words map[string]string
	if decodeError := json.Unmarshal(probeOutput, &words); decodeError != nil {
		t.Fatalf("decode track words: %v (output %q)", decodeError, probeOutput)
	}
	want := map[string]string{
		"a dependency":                   "needed by REQ-2",
		"a dependent":                    "needs REQ-1",
		"both ways":                      "needed by REQ-4 | needs REQ-4",
		"no link":                        "",
		"selected card without a record": "needs REQ-9",
		"all successful":                 "1/3 done",
		"one cancelled":                  "1/3 done, 1 cancelled",
	}
	if !reflect.DeepEqual(words, want) {
		t.Errorf("track words = %v\nwant %v", words, want)
	}
}

// urTracksProbeSite has the red case of REQ-913 (UR-90), a long user request
// with a dependency on another one (UR-91), one that waits on the user (UR-92),
// one that is finished for a long time (UR-93), and a card without any.
func urTracksProbeSite(t *testing.T) (string, string) {
	t.Helper()
	moment := time.Now().UTC().Truncate(time.Second)
	stamp := func(age time.Duration) string { return moment.Add(-age).Format(time.RFC3339) }
	files := []verifyFixtureFile{
		{"do-work/user-requests/UR-90/input.md", "---\nid: UR-90\ntitle: Dock the details\n---\n\n# Dock the details\n\n## Summary\n\nCards and details stay **side by side**.\n"},
		{"do-work/archive/REQ-901-done.md", "---\nid: REQ-901\ntitle: One line for the top bar\nstatus: completed\nuser_request: UR-90\nroute: A\ndomain: frontend\nclaimed_at: " + stamp(4*time.Hour) + "\ncompleted_at: " + stamp(3*time.Hour) + "\n---\n"},
		{"do-work/working/REQ-902-claimed.md", "---\nid: REQ-902\ntitle: Dock the pane\nstatus: claimed\nuser_request: UR-90\nroute: C\ndomain: frontend\nclaimed_at: " + stamp(50*time.Minute) + "\ndispatch_at: " + stamp(40*time.Minute) + "\ndepends_on: [REQ-901]\n---\n\n## What\n\nThe pane stays beside the cards.\n"},
		{"do-work/queue/REQ-903-waiting.md", "---\nid: REQ-903\ntitle: Name the keys\nstatus: pending\nuser_request: UR-90\nroute: B\ndomain: frontend\ndepends_on: [REQ-902]\ncreated_at: " + stamp(2*time.Hour) + "\n---\n\n## What\n\nA small row names the keys.\n"},
		{"do-work/user-requests/UR-91/input.md", "---\nid: UR-91\ntitle: Autumn repairs\n---\n\nNo summary here.\n"},
		{"do-work/archive/REQ-910-cancelled.md", "---\nid: REQ-910\ntitle: Print a poster\nstatus: cancelled\nuser_request: UR-91\ndomain: general\ncreated_at: " + stamp(9*time.Hour) + "\ncompleted_at: " + stamp(5*time.Hour) + "\n---\n"},
		{"do-work/archive/REQ-911-done.md", "---\nid: REQ-911\ntitle: Sort the list\nstatus: completed\nuser_request: UR-91\ndomain: general\nclaimed_at: " + stamp(7*time.Hour) + "\ncompleted_at: " + stamp(6*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-950-cross.md", "---\nid: REQ-950\ntitle: Read the state once\nstatus: pending\nuser_request: UR-91\ndomain: backend\ndepends_on: [REQ-902]\ncreated_at: " + stamp(2*time.Hour) + "\n---\n"},
		{"do-work/user-requests/UR-92/input.md", "---\nid: UR-92\ntitle: Choose the export\n---\n"},
		{"do-work/queue/REQ-960-question.md", "---\nid: REQ-960\ntitle: Choose the export format\nstatus: pending-answers\nuser_request: UR-92\ndomain: backend\ndepends_on: [REQ-902]\nassigned_to: blue-session\ncreated_at: " + stamp(5*time.Hour) + "\n---\n\n## Open Questions\n\n- [ ] Which format do you want?\n  Recommended: CSV\n"},
		{"do-work/user-requests/UR-93/input.md", "---\nid: UR-93\ntitle: Old work\n---\n"},
		{"do-work/archive/REQ-970-old.md", "---\nid: REQ-970\ntitle: Old card\nstatus: completed\nuser_request: UR-93\nclaimed_at: " + stamp(901*time.Hour) + "\ncompleted_at: " + stamp(900*time.Hour) + "\n---\n"},
		{"do-work/queue/REQ-980-no-user-request.md", "---\nid: REQ-980\ntitle: Answers from outside\nstatus: blocked\nblocked_by: an answer by mail\nblocked_at: " + stamp(3*time.Hour) + "\ndomain: backend\n---\n"},
	}
	for requestNumber := 920; requestNumber < 940; requestNumber++ {
		files = append(files, verifyFixtureFile{
			fmt.Sprintf("do-work/queue/REQ-%d-ready.md", requestNumber),
			fmt.Sprintf("---\nid: REQ-%d\ntitle: Repair number %d in the old shop\nstatus: pending\nuser_request: UR-91\ndomain: general\ncreated_at: %s\n---\n", requestNumber, requestNumber, stamp(2*time.Hour)),
		})
	}
	return probeSiteFromFiles(t, moment, files)
}

// Pins REQ-913's red case: #board/ur-tracks opened Columns, and no view showed
// the stages and links of one user request. Also pins what a redraw or a filter
// loses easily: the open card, its place, a finished card that is folded away,
// and progress figures that follow a filter.
func TestBrowserBehaviorUserRequestTracksShowStagesAndLinks(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := urTracksProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(
		t, "ur tracks", siteDirectory, indexHTML, "#board/ur-tracks", "--window-size=1440,900")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the UR tracks button", `document.querySelector('[data-lens-target="ur-tracks"]')`)

	type tracksReading struct {
		Shown, ColumnsShown, ClearShown, DrawerOpen bool
		Tracks                                      []string
		Stages                                      map[string]string
		Counts, Waiting, Goals                      map[string]string
		Links                                       map[string]string
		Selected, DetailTrack, DetailText           string
		Dimmed                                      int
		SelectedInView, DetailInView                bool
		Overflow                                    float64
		LongTrackHeight, ShortTrackHeight           float64
		EmptyText, Note                             string
		TopBarTop                                   float64
	}
	measure := func(label string) tracksReading {
		t.Helper()
		var reading tracksReading
		session.decodeResult(t, label, session.evaluateInPage(t, `(async function () {
  await new Promise(function (resolve) { requestAnimationFrame(function () { requestAnimationFrame(resolve); }); });
  function isShown(node) { return !!node && node.getClientRects().length > 0; }
  function shownText(node) { return isShown(node) ? node.textContent.replace(/\s+/g, " ").trim() : ""; }
  var view = document.getElementById("ur-tracks-view"), boardBox = document.getElementById("board-main").getBoundingClientRect();
  var legend = document.querySelector(".track-legend");
  function isInView(node, top, bottom) { if (!isShown(node)) { return false; } var box = node.getBoundingClientRect(); return box.top >= top - 1 && box.bottom <= bottom + 1; }
  var reading = { tracks: [], stages: {}, counts: {}, waiting: {}, goals: {}, links: {} };
  view.querySelectorAll("[data-track]").forEach(function (track) {
    var trackId = track.dataset.track;
    reading.tracks.push(trackId);
    reading.counts[trackId] = shownText(track.querySelector(".track-count"));
    reading.waiting[trackId] = shownText(track.querySelector(".track-waiting"));
    reading.goals[trackId] = shownText(track.querySelector(".track-goal"));
    reading.stages[trackId] = Array.from(track.querySelectorAll("[data-track-stage]")).map(function (stage) {
      var ids = Array.from(stage.querySelectorAll("[data-track-request]")).filter(isShown).map(function (card) { return card.dataset.trackRequest; });
      return isShown(stage) ? stage.dataset.trackStage + ":" + (ids.length > 3 ? ids.length : ids.join("+") || shownText(stage.querySelector(".track-done-toggle, .track-dash"))) : "";
    }).join(" ").trim();
  });
  view.querySelectorAll("[data-track-request]").forEach(function (card) {
    if (isShown(card.querySelector(".track-link"))) { reading.links[card.dataset.trackRequest] = shownText(card.querySelector(".track-link")); }
  });
  var selected = view.querySelector('[data-track-request] [aria-expanded="true"]'), detail = view.querySelector(".track-detail");
  var selectedCard = selected && selected.closest("[data-track-request]");
  var detailBox = detail && detail.getBoundingClientRect();
  return Object.assign(reading, {
    shown: isShown(view), columnsShown: isShown(document.getElementById("kanban-columns")), clearShown: isShown(document.getElementById("filter-clear")),
    drawerOpen: isShown(document.querySelector(".detail-drawer")),
    selected: isShown(selected) ? selectedCard.dataset.trackRequest : "",
    detailTrack: isShown(detail) ? detail.closest("[data-track]").dataset.track : "", detailText: shownText(detail),
    dimmed: view.querySelectorAll(".track-card.is-dimmed").length,
    selectedInView: isInView(selectedCard, isShown(legend) ? legend.getBoundingClientRect().bottom : boardBox.top, detail && detailBox.top > boardBox.top ? detailBox.top : boardBox.bottom),
    detailInView: isInView(detail, boardBox.top, boardBox.bottom),
    overflow: view.scrollWidth - view.clientWidth,
    longTrackHeight: (view.querySelector('[data-track="UR-91"]') || view).getBoundingClientRect().height,
    shortTrackHeight: (view.querySelector('[data-track="UR-90"]') || view).getBoundingClientRect().height,
    emptyText: shownText(view.querySelector(".track-empty")), note: shownText(document.getElementById("ur-tracks-note")),
    topBarTop: document.querySelector(".board-topbar").getBoundingClientRect().top
  });
})()`), &reading)
		return reading
	}
	run := func(script string) {
		t.Helper()
		session.evaluateInPage(t, `(function () { `+script+`; return true; })()`)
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
  return { x: bounds.left + bounds.width / 2, y: bounds.top + Math.min(12, bounds.height / 2) };
})()`), &target)
		session.pressTrustedMouseAt(t, target.X, target.Y)
		session.releaseTrustedMouseAt(t, target.X, target.Y)
	}
	search := func(text string) {
		t.Helper()
		run(`var box = document.getElementById("filter-search"); box.value = "` + text + `"; box.dispatchEvent(new Event("input"))`)
	}

	opened := measure("opened from its link")
	if !opened.Shown || opened.ColumnsShown {
		t.Fatalf("#board/ur-tracks did not open UR tracks: %+v", opened)
	}
	if want := []string{"UR-90", "UR-91", "UR-92"}; !reflect.DeepEqual(opened.Tracks, want) {
		t.Errorf("tracks = %v, want the active ones %v", opened.Tracks, want)
	}
	if want := map[string]string{
		"UR-90": "queued:REQ-903 building:REQ-902 needs:— done:1 done",
		"UR-91": "queued:21 building:— needs:— done:2 done",
		"UR-92": "queued:— building:— needs:REQ-960 done:—",
	}; !reflect.DeepEqual(opened.Stages, want) {
		t.Errorf("stages = %v\nwant %v", opened.Stages, want)
	}
	if want := map[string]string{"UR-90": "1/3 done", "UR-91": "1/23 done, 1 cancelled", "UR-92": "0/1 done"}; !reflect.DeepEqual(opened.Counts, want) {
		t.Errorf("progress = %v, want %v", opened.Counts, want)
	}
	if want := map[string]string{"UR-90": "", "UR-91": "", "UR-92": "1 waiting on you"}; !reflect.DeepEqual(opened.Waiting, want) {
		t.Errorf("waiting cards = %v, want %v", opened.Waiting, want)
	}
	if want := map[string]string{"UR-90": "Cards and details stay side by side.", "UR-91": "", "UR-92": ""}; !reflect.DeepEqual(opened.Goals, want) {
		t.Errorf("goal lines = %v, want %v", opened.Goals, want)
	}
	if opened.LongTrackHeight > 760 || opened.Overflow > 0 {
		t.Errorf("a track with 21 queued cards is %.0fpx high (overflow %.0fpx), want at most 760", opened.LongTrackHeight, opened.Overflow)
	}
	if !strings.HasPrefix(opened.Note, "1 open request has no user request") {
		t.Errorf("nothing says that REQ-980 has no track: %q", opened.Note)
	}

	// The card itself, not only its title, is the target.
	clickOn(`[data-track-request="REQ-903"]`)
	selected := measure("REQ-903 selected")
	if selected.Selected != "REQ-903" || selected.DetailTrack != "UR-90" || selected.DrawerOpen {
		t.Errorf("a click must open the detail in the card's own track: %+v", selected)
	}
	for _, wantText := range []string{"Name the keys", "A small row names the keys.", "REQ-902", "claimed", "Full record", "Close detail"} {
		if !strings.Contains(selected.DetailText, wantText) {
			t.Errorf("the detail does not show %q: %q", wantText, selected.DetailText)
		}
	}
	if want := map[string]string{"REQ-902": "needed by REQ-903"}; !reflect.DeepEqual(selected.Links, want) || selected.Dimmed != 0 {
		t.Errorf("links = %v with %d dimmed cards, want %v and none", selected.Links, selected.Dimmed, want)
	}
	clickOn(`#ur-tracks-highlight`)
	if dimmed := measure("highlight on"); dimmed.Dimmed < 20 || dimmed.Selected != "REQ-903" {
		t.Errorf("Highlight dependencies must dim the other cards: %+v", dimmed)
	}

	// Links in other user requests, and a finished dependency that is folded.
	clickOn(`[data-track-request="REQ-902"]`)
	linked := measure("REQ-902 selected")
	if want := map[string]string{"REQ-901": "needed by REQ-902", "REQ-903": "needs REQ-902", "REQ-950": "needs REQ-902", "REQ-960": "needs REQ-902"}; !reflect.DeepEqual(linked.Links, want) {
		t.Errorf("links of REQ-902 = %v, want %v", linked.Links, want)
	}
	if !strings.Contains(linked.DetailText, "do-work catch-up REQ-902") {
		t.Errorf("the detail lacks the command that fits: %q", linked.DetailText)
	}
	cardText := func(requestId string) string {
		t.Helper()
		return session.evaluateStringInPage(t, `document.querySelector('[data-track-request="`+requestId+`"]').innerText.replace(/\s+/g, " ")`)
	}
	if text := cardText("REQ-950"); !strings.Contains(text, "waits for REQ-902 (UR-90)") {
		t.Errorf("a dependency in another user request is not named: %q", text)
	}
	if text := cardText("REQ-960"); !strings.Contains(text, "Which format do you want?") || !strings.Contains(text, "waits for REQ-902 (UR-90)") || !strings.Contains(text, "Kept for blue-session") {
		t.Errorf("a card held by three things must name each of them: %q", text)
	}

	// The three controls, folds and the open card survive a redraw.
	clickOn(`[data-track="UR-91"] .track-head`)
	run(`document.querySelector('[data-window-hours="48"]').click()`)
	redrawn := measure("redrawn")
	if redrawn.Selected != "REQ-902" || redrawn.Dimmed == 0 || redrawn.Stages["UR-91"] != "" || redrawn.Stages["UR-90"] == "" {
		t.Errorf("a redraw lost the open card, the highlight or the fold: %+v", redrawn)
	}
	clickOn(`[data-track="UR-91"] .track-head`)
	clickOn(`#ur-tracks-highlight`)
	clickOn(`[data-track-request="REQ-902"]`)
	if closed := measure("second click"); closed.Selected != "" || closed.DetailTrack != "" || len(closed.Links) != 0 || closed.Stages["UR-91"] == "" {
		t.Errorf("a second click must close the detail, and the header must unfold its track: %+v", closed)
	}
	clickOn(`[data-track="UR-91"] .track-done-toggle`)
	if doneOpen := measure("done cards open"); !strings.Contains(doneOpen.Stages["UR-91"], "done:REQ-910+REQ-911") {
		t.Errorf("the finished cards did not open: %v", doneOpen.Stages["UR-91"])
	}
	session.evaluateInPage(t, `(window.trackPageErrors = [], window.addEventListener("error", function (event) { window.trackPageErrors.push(event.message); }), true)`)
	clickOn(`[data-track="UR-91"] .track-done-toggle`)
	if pageErrors := session.evaluateStringInPage(t, `window.trackPageErrors.join("; ")`); pageErrors != "" {
		t.Errorf("closing the finished cards stops the redraw halfway: %s", pageErrors)
	}

	// Blockers only, and Clear.
	clickOn(`[data-track-scope="blockers"]`)
	blockers := measure("with blockers only")
	if want := []string{"UR-92"}; !reflect.DeepEqual(blockers.Tracks, want) || !blockers.ClearShown {
		t.Errorf("with blockers only: tracks %v, Clear shown %v", blockers.Tracks, blockers.ClearShown)
	}
	clickOn(`#filter-clear`)
	if cleared := measure("cleared"); len(cleared.Tracks) != 3 || cleared.ClearShown {
		t.Errorf("Clear left the blockers choice on: %+v", cleared)
	}

	// Filters hide cards and tracks, never the progress. The open card comes back
	// into view when the filter goes.
	clickOn(`[data-track-request="REQ-939"]`)
	search("req-939")
	filtered := measure("only the open card matches")
	if !reflect.DeepEqual(filtered.Tracks, []string{"UR-91"}) || filtered.Counts["UR-91"] != "1/23 done, 1 cancelled" || filtered.Selected != "REQ-939" {
		t.Errorf("filtered to one card: %+v", filtered)
	}
	search("")
	if back := measure("filter cleared"); back.Selected != "REQ-939" || !back.SelectedInView || !back.DetailInView {
		t.Errorf("the open card is out of view after the filter: %+v", back)
	}
	search("choose the export")
	if hidden := measure("the open card is hidden"); hidden.Selected != "" || hidden.DetailTrack != "" {
		t.Errorf("a hidden card must not keep its detail on screen: %+v", hidden)
	}
	search("")
	if back := measure("filter cleared again"); back.Selected != "REQ-939" || !back.SelectedInView {
		t.Errorf("the open card did not come back: %+v", back)
	}
	search("req-911")
	if onlyDone := measure("only a finished card matches"); !strings.Contains(onlyDone.Stages["UR-91"], "done:REQ-911") {
		t.Errorf("the filter found a finished card and did not show it: %+v", onlyDone.Stages)
	}
	search("no card has this text")
	if empty := measure("no match"); len(empty.Tracks) != 0 || empty.EmptyText == "" {
		t.Errorf("an empty view must say why: %+v", empty)
	}
	search("")

	// Beside the open record.
	for _, width := range []int{1024, 1280, 1440} {
		session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
			"width": width, "height": 800, "deviceScaleFactor": 1, "mobile": false}, true)
		run(`document.querySelector('.track-detail [data-detail-kind="req"]').click()`)
		beside := measure("beside the drawer")
		if !beside.DrawerOpen || !beside.SelectedInView || beside.Overflow > 0 || beside.TopBarTop != 0 {
			t.Errorf("%dpx window: the open card must stay in view beside its record: %+v", width, beside)
		}
		if marked := session.evaluateStringInPage(t, `Array.from(document.querySelectorAll('.track-card.is-open [aria-current="true"]')).map(function (node) { return node.closest("[data-track-request]").dataset.trackRequest; }).join(",")`); marked != "REQ-939" {
			t.Errorf("%dpx window: cards marked as open = %q, want REQ-939", width, marked)
		}
		run(`document.getElementById("detail-close").click()`)
		if closed := measure("drawer closed"); closed.DrawerOpen || !closed.SelectedInView || !closed.DetailInView {
			t.Errorf("%dpx window: closing the record lost the place: %+v", width, closed)
		}
	}

	session.callDevToolsMethod(t, "Emulation.setDeviceMetricsOverride", map[string]any{
		"width": 420, "height": 900, "deviceScaleFactor": 1, "mobile": false}, true)
	if narrow := measure("420px"); narrow.Overflow > 0 {
		t.Errorf("at 420px the view is %.0fpx too wide", narrow.Overflow)
	}
}

// Pins: small text on the dark track header or on a dimmed card was too pale.
func TestBrowserBehaviorUserRequestTracksKeepReadableContrast(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := urTracksProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(t, "ur tracks contrast", siteDirectory, indexHTML, "#board/ur-tracks")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the tracks", `document.querySelectorAll('[data-track]').length === 3`)
	assertReadableContrastInEverySet(t, session, "ur-tracks-view")
	session.evaluateInPage(t, `(document.querySelector('[data-track="UR-91"] .track-done-toggle').click(), document.getElementById("ur-tracks-highlight").click(), true)`)
	for _, requestId := range []string{"REQ-902", "REQ-960"} {
		session.evaluateInPage(t, `(document.querySelector('[data-track-request="`+requestId+`"] .track-card-title').click(), true)`)
		assertReadableContrastInEverySet(t, session, "ur-tracks-view")
	}
}
