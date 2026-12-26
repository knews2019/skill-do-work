/* ===========================================================================
   queue-kanban — static board behaviour
   Reads the sibling board-data.js payload and renders every view client-side.
   Raw Markdown stays in board-markdown.js until the first Copy click. No
   framework: plain DOM construction, event delegation, and a docked detail
   panel with a drag-to-resize divider.
   =========================================================================== */
(function () {
  "use strict";

  var boardData = window.queueKanbanBoardData;
  if (!boardData || typeof boardData !== "object") {
    document.getElementById("board-main").innerHTML =
      '<p style="color:#d97a59;padding:24px">Board data not loaded. Ensure board-data.js is present beside index.html.</p>';
    return;
  }

  var requestsById = boardData.requests || {};
  var retiredRequestNumbers = boardData.retiredRequestNumbers || [];
  var retiredUserRequestNumbers = boardData.retiredUserRequestNumbers || [];
  var userRequestsById = boardData.userRequests || {};
  var generatedAtMs = Date.parse(boardData.generatedAt);
  if (isNaN(generatedAtMs)) {
    generatedAtMs = Date.now();
  }

  var viewState = {
    view: "board", // "board" | "calendar" | "durations" | "timeline" | "activity" | "testing"
    lens: "flat", // a key of boardReadings below
    windowHours: 24,
    // The Activity view's own window, deliberately separate from windowHours:
    // "recently done" and "recently touched" answer different questions, so one
    // shared control would move both without saying so.
    activityWindowHours: 24
  };

  // Shared filters — applied to whichever view is active. userRequestActivity
  // only affects the by-UR lens; userRequestHasOpenOrRecentWork is the canonical
  // statement of what "active" means there, so don't restate the rule here.
  // doneWindow only affects the testing view (its select is hidden elsewhere):
  // "" | hours-as-string ("24", "168", "720") | "old" (older than 30 days).
  var filterState = {
    searchText: "",
    domain: "",
    status: "",
    doneWindow: "",
    route: "", // Triage only: "" | "A" | "B" | "C"
    splitStatus: "", // Split pane only: "" | "needs" | "building" | "queued" | "done"
    splitUserRequest: "", // Split pane only: "" | a UR id | "none"
    trackScope: "", // UR tracks only: "" | "blockers"
    userRequestActivity: "active" // "active" | "all"
  };

  // The readings of the Board page, one entry each: the name after "#board/" in
  // its link, its host element, and the function that fills the host. To add one:
  // an entry here, a button with data-lens-target, a host element, a script file.
  // Columns has no draw function because renderColumns keeps it drawn even while
  // it is hidden.
  var boardReadings = {
    "flat": { linkName: "", hostId: "kanban-columns", drawReading: null },
    "user-request": { linkName: "by-ur", hostId: "user-request-lens", drawReading: renderUserRequestLens },
    "triage": { linkName: "triage", hostId: "triage-view", drawReading: renderTriageView },
    "split-pane": { linkName: "split-pane", hostId: "split-pane-view", drawReading: renderSplitPaneView },
    "ur-tracks": { linkName: "ur-tracks", hostId: "ur-tracks-view", drawReading: renderUserRequestTracks }
  };
  // Which readings show the current data and filters. After a change to either,
  // redrawActiveReading (board-controls.js) empties it.
  var drawnReadings = {};

  var renderedOnce = {
    calendar: false,
    durations: false,
    timeline: false,
    activity: false,
    testing: false
  };

/* INLINE_BOARD_FRAGMENTS */
  // ---- boot ---------------------------------------------------------------

  var generatedHeaderNode = document.getElementById("board-generated");
  if (generatedHeaderNode) {
    var generatedRelativeNode = makeRelativeTimeNode(boardData.generatedAt);
    if (generatedRelativeNode) {
      generatedHeaderNode.appendChild(document.createTextNode(" "));
      generatedHeaderNode.appendChild(generatedRelativeNode);
    }
  }
  setInterval(refreshTickingSurfaces, 1000);

  wireControls();
  wireTestingControls();
  populateFilterSelects();
  populateTestingProfileSelect();
  renderWarningsBanner();
  renderAnomaliesStrip();
  renderVerifyFindingsStrip();
  renderNotesStrip();
  renderColumns();
  applyView();
})();
