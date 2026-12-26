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

// Pins: a value that an older or a newer board stored, or a browser that refuses
// storage, left the views without a set.
func TestJavaScriptBehaviorStoredViewColoursFallBackToTheDefault(t *testing.T) {
	probeOutput := runJavaScriptBehaviorProbe(t, "stored view colours", `
`+rendererBracketDeclaration(t, "web/board-view-colours.js", "viewColourSets")+`
var viewColoursStorageKey = "key";
var defaultViewColours = "the default";
`+sliceBalancedBlockAfter(t, generateLiveSite(t), "function readStoredViewColours(")+`
function readWith(getItem) { globalThis.localStorage = { getItem: getItem }; return readStoredViewColours(); }
process.stdout.write(JSON.stringify({
  "known": viewColourSets.every(function (set) { return readWith(function () { return set.setName; }) === set.setName; }) ? "kept" : "lost",
  "unknown": readWith(function () { return "no-such-set"; }),
  "nothing stored": readWith(function () { return null; }),
  "refused": readWith(function () { throw new Error("denied"); })
}));`)
	var choices map[string]string
	if decodeError := json.Unmarshal(probeOutput, &choices); decodeError != nil {
		t.Fatalf("decode choices: %v (output %q)", decodeError, probeOutput)
	}
	want := map[string]string{"known": "kept", "unknown": "the default", "nothing stored": "the default", "refused": "the default"}
	if !reflect.DeepEqual(choices, want) {
		t.Errorf("stored choices = %v, want %v", choices, want)
	}
}

// viewColoursProbeSite has a card of every status, each with the same left-over
// blocked_by, unmet dependency and assigned_to.
func viewColoursProbeSite(t *testing.T) (string, string) {
	t.Helper()
	moment := time.Now().UTC().Truncate(time.Second)
	stamp := func(age time.Duration) string { return moment.Add(-age).Format(time.RFC3339) }
	files := []verifyFixtureFile{
		{"do-work/user-requests/UR-70/input.md", "---\nid: UR-70\ntitle: One card of each status\n---\n\n## Summary\n\nEvery status has its own card.\n"},
		{"do-work/working/REQ-700-claimed.md", "---\nid: REQ-700\ntitle: The work that the others wait for\nstatus: claimed\nclaimed_at: " + stamp(time.Hour) + "\ndomain: backend\n---\n"},
	}
	for statusIndex, status := range []string{
		"pending", "claimed", "pending-answers", "blocked", "blocked-dependency-cycle", "blocked-archive-collision",
		"failed", "completed", "completed-with-issues", "cancelled", "on-hold"} {
		folder, finishedStamps := "queue", ""
		switch status {
		case "claimed":
			folder, finishedStamps = "working", "claimed_at: "+stamp(50*time.Minute)+"\ndispatch_at: "+stamp(40*time.Minute)+"\n"
		case "completed", "completed-with-issues", "cancelled":
			folder, finishedStamps = "archive", "completed_at: "+stamp(time.Hour)+"\n"
		}
		requestId := fmt.Sprintf("REQ-%d", 701+statusIndex)
		files = append(files, verifyFixtureFile{
			"do-work/" + folder + "/" + requestId + "-" + status + ".md",
			"---\nid: " + requestId + "\ntitle: A card that is " + status + "\nstatus: " + status + "\nuser_request: UR-70\nroute: B\ndomain: frontend\nerror: the import stops\nblocked_by: the key\nblocked_at: " + stamp(3*time.Hour) +
				"\ndepends_on: [REQ-700]\nassigned_to: green-session\ncreated_at: " + stamp(5*time.Hour) + "\n" + finishedStamps +
				"---\n\n## What\n\nThe text of the card.\n\n## Checks\n\n- [x] One\n- [ ] Two\n\n## Open Questions\n\n- [ ] Which key?\n  Recommended: the blue one\n"})
	}
	return probeSiteFromFiles(t, moment, files)
}

// Pins: a cancelled, claimed or finished card with a left-over blocked_by said
// "Blocked by" in one view and not in the others.
func TestBrowserBehaviorOnlyWaitingCardsSayWhyTheyWait(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := viewColoursProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(t, "hold reasons", siteDirectory, indexHTML, "#board/triage", "--window-size=1440,900")
	defer session.closeBrowserSession()
	session.waitForPageCondition(t, "the triage cards", `document.querySelectorAll('.triage-card').length === 12`)
	var reasons map[string]map[string]string
	session.decodeResult(t, "hold reasons", session.evaluateInPage(t, `(function () {
  var reasons = {};
  function note(viewName, requestId, host) {
    var status = window.queueKanbanBoardData.requests[requestId].status;
    reasons[status] = reasons[status] || {};
    // UR tracks names the dependencies in a line of its own.
    reasons[status][viewName] = Array.from(host.querySelectorAll(".triage-hold")).map(function (node) { return node.textContent; })
      .filter(function (text) { return text.indexOf("Waits for") !== 0; }).concat(/Blocked since/.test(host.textContent) ? ["since"] : []).join(" | ");
  }
  document.querySelectorAll(".triage-card").forEach(function (card) { note("triage", card.querySelector("[data-detail-id]").dataset.detailId, card); });
  document.querySelector('[data-lens-target="split-pane"]').click();
  Object.keys(window.queueKanbanBoardData.requests).forEach(function (requestId) {
    document.querySelector('[data-split-request="' + requestId + '"]').click();
    note("split", requestId, document.getElementById("split-detail"));
  });
  document.querySelector('[data-lens-target="ur-tracks"]').click();
  document.querySelector(".track-done-toggle").click();
  document.querySelectorAll(".track-card").forEach(function (card) {
    note("tracks", card.dataset.trackRequest, card);
    var dependencyLine = card.querySelector(".track-dependency");
    reasons[window.queueKanbanBoardData.requests[card.dataset.trackRequest].status].dependency = dependencyLine ? dependencyLine.textContent : "";
    card.querySelector(".track-card-title").click();
    note("track detail", card.dataset.trackRequest, document.querySelector(".track-detail"));
  });
  return reasons;
})()`), &reasons)
	const everyReason = "Blocked by: the key | Kept for green-session"
	for status, want := range map[string]string{
		"claimed": "", "completed": "", "completed-with-issues": "", "cancelled": "",
		"pending":                   "Kept for green-session",
		"pending-answers":           everyReason,
		"blocked":                   everyReason,
		"blocked-dependency-cycle":  "Blocked: its dependencies wait for each other. | " + everyReason,
		"blocked-archive-collision": "Blocked: a request with this number is already in the archive. | " + everyReason,
		"failed":                    "Failed: the import stops | " + everyReason,
		"on-hold":                   "Unknown status: on-hold. Correct it in the request file. | " + everyReason,
	} {
		for _, viewName := range []string{"triage", "split", "tracks", "track detail"} {
			got, drawn := reasons[status][viewName]
			wantHere := want
			if viewName == "split" && strings.Contains(want, "Blocked") {
				wantHere += " | since" // the pane has the fact as well
			}
			if !drawn || got != wantHere {
				t.Errorf("%s in %s: held by %q, want %q", status, viewName, got, wantHere)
			}
		}
		wantDependency := "↳ waits for REQ-700"
		if want == "" {
			wantDependency = "↳ depends on REQ-700"
		}
		if got := reasons[status]["dependency"]; got != wantDependency {
			t.Errorf("%s in UR tracks: dependency line %q, want %q", status, got, wantDependency)
		}
	}
	for _, view := range []struct{ lens, id string }{{"triage", "triage-view"}, {"split-pane", "split-pane-view"}, {"ur-tracks", "ur-tracks-view"}} {
		session.evaluateInPage(t, `(document.querySelector('[data-lens-target="`+view.lens+`"]').click(), true)`)
		assertReadableContrastInEverySet(t, session, view.id)
	}
}

// assertReadableContrastInEverySet runs the contrast check once for each choice
// that the view's own control offers.
func assertReadableContrastInEverySet(t *testing.T, session *trustedInputBrowserSession, viewId string) {
	t.Helper()
	var setNames []string
	session.decodeResult(t, "colour choices", session.evaluateInPage(t, `Array.from(document.querySelectorAll("#`+viewId+` [data-view-colours-choice] option")).map(function (option) { return option.value; })`), &setNames)
	if len(setNames) < 4 {
		t.Fatalf("%s offers the colour sets %v, want the board's own and three more", viewId, setNames)
	}
	for _, setName := range setNames {
		chooseViewColours(t, session, viewId, setName)
		t.Run(setName, func(t *testing.T) { assertReadableContrast(t, session, viewId) })
	}
}

func chooseViewColours(t *testing.T, session *trustedInputBrowserSession, viewId, setName string) {
	t.Helper()
	session.evaluateInPage(t, `(function () { var choice = document.querySelector("#`+viewId+` [data-view-colours-choice]"); choice.value = "`+setName+`"; choice.dispatchEvent(new Event("change", { bubbles: true })); return true; })()`)
}

// Pins REQ-914's red case: no way to change the colours of a new view, and none
// that is still there after a reload. Also pins what a colour set breaks easily:
// the older views, the first frame, and a computer with the other theme.
func TestBrowserBehaviorViewColoursChangeOnlyTheNewViewsAndStay(t *testing.T) {
	lookupBrowserForBehaviorProbe(t)
	siteDirectory, indexHTML := viewColoursProbeSite(t)
	session := startTrustedInputBrowserSessionAtFragment(t, "view colours", siteDirectory, indexHTML, "#board/triage", "--window-size=1440,900")
	defer session.closeBrowserSession()
	const viewIsDrawn = `document.readyState === "complete" && document.querySelectorAll('.triage-card').length === 12`
	session.waitForPageCondition(t, "the triage cards", viewIsDrawn)
	setTheme := func(scheme string) {
		t.Helper()
		session.callDevToolsMethod(t, "Emulation.setEmulatedMedia", map[string]any{
			"features": []map[string]string{{"name": "prefers-color-scheme", "value": scheme}}}, true)
	}
	// Every colour that is painted in a part of the page, as one text.
	paintedColours := func(selector string) string {
		t.Helper()
		return session.evaluateStringInPage(t, `(async function () {
  await Promise.all(document.getAnimations().map(function (animation) { return animation.finished; }));
  return Array.from(document.querySelectorAll('`+selector+`')).filter(function (node) { return node.getClientRects().length; }).map(function (node) {
    var style = getComputedStyle(node);
    return [style.color, style.backgroundColor, style.borderTopColor, style.borderLeftColor, style.boxShadow, style.colorScheme, style.textDecorationColor].join();
  }).join(" ");
})()`)
	}
	openLens := func(lensName string) {
		t.Helper()
		session.evaluateInPage(t, `(document.querySelector('[data-lens-target="`+lensName+`"]').click(), true)`)
	}
	shownChoices := `Array.from(document.querySelectorAll("[data-view-colours-choice]")).filter(function (node) { return node.getClientRects().length; }).map(function (node) { return node.value; }).join()`

	const aroundTheView, olderView = ".board-topbar, .board-topbar *", "#view-board, #kanban-columns, #kanban-columns *"
	setTheme("dark")
	defaultChoice := session.evaluateStringInPage(t, shownChoices)
	topBarBefore, triageBefore := paintedColours(aroundTheView), paintedColours("#view-board, #triage-view *")
	openLens("flat")
	columnsBefore := paintedColours(olderView)
	if choices := session.evaluateStringInPage(t, shownChoices); choices != "" {
		t.Errorf("Columns shows the colour choice %q", choices)
	}
	openLens("triage")

	otherChoice := "warm-paper"
	if defaultChoice == otherChoice {
		otherChoice = "cool-light"
	}
	chooseViewColours(t, session, "triage-view", otherChoice)
	if paintedColours("#view-board, #triage-view *") == triageBefore {
		t.Errorf("the choice %s changed no colour", otherChoice)
	}
	if paintedColours(aroundTheView) != topBarBefore {
		t.Error("the choice changed the top bar")
	}
	openLens("flat")
	if paintedColours(olderView) != columnsBefore {
		t.Error("the choice changed Columns")
	}

	// A set with its own ground does not depend on the theme of the computer.
	for lensName, viewId := range map[string]string{"triage": "triage-view", "split-pane": "split-pane-view", "ur-tracks": "ur-tracks-view"} {
		openLens(lensName)
		if choices := session.evaluateStringInPage(t, shownChoices); choices != otherChoice {
			t.Errorf("%s shows the choice %q, want the one made in Triage, %q", lensName, choices, otherChoice)
		}
		for _, setName := range []string{"warm-paper", "dark-blue", "cool-light"} {
			chooseViewColours(t, session, viewId, setName)
			const ground = `getComputedStyle(document.getElementById("view-board")).backgroundColor`
			setTheme("light")
			onLight := session.evaluateStringInPage(t, ground) + paintedColours("#"+viewId+", #"+viewId+" *")
			setTheme("dark")
			if onLight != session.evaluateStringInPage(t, ground)+paintedColours("#"+viewId+", #"+viewId+" *") {
				t.Errorf("%s looks different in %s on a light and on a dark computer", setName, lensName)
			}
		}
		chooseViewColours(t, session, viewId, otherChoice)
	}

	// Each frame in which the view shows has the stored colours.
	session.callDevToolsMethod(t, "Page.enable", map[string]any{}, true)
	reloadWith := func(earlyScript string) {
		t.Helper()
		session.callDevToolsMethod(t, "Page.addScriptToEvaluateOnNewDocument", map[string]any{"source": earlyScript}, true)
		session.evaluateInPage(t, `(document.querySelector('[data-lens-target="triage"]').click(), window.isOldPage = true)`)
		session.callDevToolsMethod(t, "Page.reload", map[string]any{}, true)
		session.waitForPageCondition(t, "the page after the reload", `!window.isOldPage && `+viewIsDrawn+` && window.seenChoices.length > 0`)
	}
	reloadWith(`window.seenChoices = []; window.pageErrors = [];
window.addEventListener("error", function (event) { window.pageErrors.push(event.message); });
(function watchFrame() {
  var view = document.getElementById("triage-view");
  var choice = view && view.getClientRects().length && view.parentNode.dataset.viewColours || "none";
  if (view && view.getClientRects().length && window.seenChoices.indexOf(choice) === -1) { window.seenChoices.push(choice); }
  requestAnimationFrame(watchFrame);
})();`)
	if seen := session.evaluateStringInPage(t, `window.seenChoices.join()`); seen != otherChoice || session.evaluateStringInPage(t, shownChoices) != otherChoice {
		t.Errorf("after the reload the frames had the colours %q, want only %q", seen, otherChoice)
	}

	// A browser that refuses storage loses the memory, nothing else.
	reloadWith(`Object.defineProperty(window, "localStorage", { get: function () { throw new Error("denied"); } });`)
	if choice := session.evaluateStringInPage(t, shownChoices); choice != defaultChoice {
		t.Errorf("without storage the board opens with %q, want the default %q", choice, defaultChoice)
	}
	chooseViewColours(t, session, "triage-view", otherChoice)
	if choice := session.evaluateStringInPage(t, `document.getElementById("view-board").dataset.viewColours`); choice != otherChoice {
		t.Errorf("without storage the choice is %q, want %q", choice, otherChoice)
	}
	// Back restores the old value of a form field after the script has run, so the
	// list named a set that the view did not have.
	otherPage := filepath.Join(t.TempDir(), browserProbePageFileName)
	if writeError := os.WriteFile(otherPage, []byte("<!doctype html><title>Another page</title>"), 0o644); writeError != nil {
		t.Fatal(writeError)
	}
	var history struct {
		CurrentIndex int
		Entries      []struct{ Id int }
	}
	session.decodeResult(t, "browser history", session.callDevToolsMethod(t, "Page.getNavigationHistory", map[string]any{}, true), &history)
	session.callDevToolsMethod(t, "Page.navigate", map[string]any{"url": "file://" + otherPage}, true)
	session.waitForPageCondition(t, "the other page", `document.title === "Another page" && document.readyState === "complete"`)
	session.callDevToolsMethod(t, "Page.navigateToHistoryEntry", map[string]any{"entryId": history.Entries[history.CurrentIndex].Id}, true)
	session.waitForPageCondition(t, "the board after Back", `document.getElementById("view-board") && `+viewIsDrawn)
	const shownColours = `document.getElementById("view-board").dataset.viewColours`
	if named, shown := session.evaluateStringInPage(t, shownChoices), session.evaluateStringInPage(t, shownColours); named != shown {
		t.Errorf("after Back the list names %q, but the view has %q", named, shown)
	}
	if pageErrors := session.evaluateStringInPage(t, `window.pageErrors.join("; ")`); pageErrors != "" {
		t.Errorf("page errors: %s", pageErrors)
	}
}
