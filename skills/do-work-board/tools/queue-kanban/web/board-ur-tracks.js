  // ---- UR tracks reading --------------------------------------------------
  // One track for each active user request: its progress, its cards in four
  // stages, and the links between cards that depend on each other. The stages of
  // open cards are the columns' groups, taken from boardData.columns. Done holds
  // every finished card of the user request, because the progress counts them all.

  var trackStages = [
    { stageName: "queued", headingText: "Queued" },
    { stageName: "building", headingText: "Building" },
    { stageName: "needs", headingText: "Needs attention" },
    { stageName: "done", headingText: "Done" }
  ];

  // The open cards in column order, with their stage.
  var trackStageByRequestId = {};
  [
    ["queued", Object.keys(queueGroupByRequestId)],
    ["building", (boardData.columns || {}).claimed],
    ["needs", (boardData.columns || {}).needsInputOrBlocked]
  ].forEach(function (stagePart) {
    (stagePart[1] || []).forEach(function (requestId) {
      trackStageByRequestId[requestId] = stagePart[0];
    });
  });

  // What the reader chose. It outlives a redraw, which builds every track again.
  var trackSelectedId = "";
  var trackHighlightOn = false;
  var foldedTrackIds = {};
  // true: the reader opened the finished cards of this user request. false: the
  // reader closed them while a filter had opened them.
  var trackDoneOpenById = {};
  // The drawer opened, changed or closed while the tracks were not on screen.
  var tracksLostTheirPlace = false;

  var tracksView = document.getElementById("ur-tracks-view");
  var tracksList = document.getElementById("ur-tracks-list");
  var tracksScroller = document.getElementById("board-main");

  function trackStageIdsOf(userRequestId) {
    var stageIds = { queued: [], building: [], needs: [], done: [] };
    Object.keys(trackStageByRequestId).forEach(function (requestId) {
      if (requestsById[requestId] && requestsById[requestId].userRequestId === userRequestId) {
        stageIds[trackStageByRequestId[requestId]].push(requestId);
      }
    });
    stageIds.done = (userRequestsById[userRequestId].requestIds || []).filter(function (requestId) {
      return requestsById[requestId] && isTerminalResolvedStatus(requestsById[requestId].status);
    }).sort(function (leftId, rightId) {
      return (Date.parse(requestsById[rightId].completionTime) || 0) - (Date.parse(requestsById[leftId].completionTime) || 0);
    });
    return stageIds;
  }

  function renderUserRequestTracks() {
    var anchorCard = trackAnchorCard();
    var keepsCardInView = tracksLostTheirPlace || !anchorCard || isTrackCardInView(anchorCard);
    var recentlyDoneIdSet = {};
    var activeCount = 0;
    var waitingCount = 0;
    var tracks = [];
    tracksLostTheirPlace = false;
    recentlyDoneIds(viewState.windowHours).forEach(function (requestId) {
      recentlyDoneIdSet[requestId] = true;
    });

    (boardData.userRequestOrder || []).forEach(function (userRequestId) {
      var userRequest = userRequestsById[userRequestId];
      if (!userRequest || !userRequestHasOpenOrRecentWork(userRequest, recentlyDoneIdSet)) {
        return;
      }
      var stageIds = trackStageIdsOf(userRequestId);
      var filterOptions = {
        skipSearch: filterState.searchText !== "" && searchMatchesUserRequest(userRequest, userRequestId, filterState.searchText)
      };
      var shownIds = {};
      var shownCount = 0;
      trackStages.forEach(function (stage) {
        shownIds[stage.stageName] = stageIds[stage.stageName].filter(function (requestId) {
          return requestMatchesFilters(requestId, filterOptions);
        });
        shownCount += shownIds[stage.stageName].length;
      });
      activeCount += 1;
      waitingCount += stageIds.needs.length;
      if ((filterState.trackScope === "blockers" && stageIds.needs.length === 0) || (hasActiveFilters() && shownCount === 0)) {
        return;
      }
      tracks.push({
        userRequestId: userRequestId,
        userRequest: userRequest,
        stageIds: stageIds,
        shownIds: shownIds,
        shownCount: shownCount
      });
    });

    document.getElementById("ur-tracks-count").textContent = formatFilteredCount(tracks.length, activeCount);
    document.getElementById("ur-tracks-waiting").textContent = String(waitingCount);
    document.getElementById("ur-tracks-waiting").classList.toggle("is-zero", waitingCount === 0);
    setActiveButton("#ur-tracks-scope-group", "data-track-scope", filterState.trackScope);
    document.getElementById("ur-tracks-legend").hidden = tracks.length === 0;
    tracksView.style.setProperty("--track-columns", trackColumnsFor(tracks));
    tracksList.textContent = "";
    tracks.forEach(function (track) {
      tracksList.appendChild(makeTrack(track));
    });
    if (tracks.length === 0) {
      tracksList.appendChild(createElement("p", "track-empty", trackEmptyText(activeCount)));
    }
    fillTracksNote();
    showTrackSelection();
    if (keepsCardInView) {
      revealTrackCard();
    }
  }

  function trackEmptyText(activeCount) {
    if (activeCount === 0) {
      return "No user request has open work, and nothing was finished in " + recentWindowPhrase(viewState.windowHours) + ".";
    }
    if (hasActiveFilters()) {
      return filterState.trackScope === "blockers"
        ? "No user request with a blocker matches the current filters."
        : "No active user request matches the current filters.";
    }
    return "No user request has a card that needs attention.";
  }

  // Such a card has no track, so the reader must not take the tracks for the
  // whole queue.
  function fillTracksNote() {
    var withoutTrack = Object.keys(trackStageByRequestId).filter(function (requestId) {
      return requestsById[requestId] && !requestsById[requestId].userRequestId && requestMatchesFilters(requestId);
    }).length;
    var note = document.getElementById("ur-tracks-note");
    note.hidden = withoutTrack === 0;
    note.textContent = withoutTrack === 0 ? "" : withoutTrack +
      (withoutTrack === 1 ? " open request has no user request, so it has no track." : " open requests have no user request, so they have no track.") +
      " Columns shows " + (withoutTrack === 1 ? "it." : "them.");
  }

  // One set of columns for all tracks, so a stage stands at the same place in each
  // of them. A stage that is empty everywhere is narrow, and a full one gets room
  // for more cards beside each other.
  function trackColumnsFor(tracks) {
    return trackStages.map(function (stage) {
      var mostCards = tracks.reduce(function (most, track) {
        return Math.max(most, track.shownIds[stage.stageName].length);
      }, 0);
      if (mostCards === 0) {
        return "92px";
      }
      return "minmax(190px, " + (stage.stageName === "done" ? 1 : Math.min(3, Math.ceil(mostCards / 4))) + "fr)";
    }).join(" ");
  }

  // ---- one track ----

  // Done is the "Successful" figure of By UR. The words name the cancelled cards,
  // because they count as resolved there and not as successful.
  function trackProgressText(summary) {
    var cancelledCount = summary.resolvedCount - summary.successfulCount;
    return summary.successfulCount + "/" + summary.totalCount + " done" + (cancelledCount > 0 ? ", " + cancelledCount + " cancelled" : "");
  }

  function makeTrack(track) {
    var trackNode = createElement("section", "track");
    trackNode.dataset.track = track.userRequestId;
    trackNode.setAttribute("aria-label", track.userRequestId);
    trackNode.appendChild(makeTrackHead(track));

    var body = createElement("div", "track-body");
    var stagesNode = createElement("div", "track-stages");
    trackStages.forEach(function (stage) {
      stagesNode.appendChild(makeTrackStage(track, stage));
    });
    body.appendChild(stagesNode);
    trackNode.appendChild(body);
    applyTrackFold(trackNode);
    return trackNode;
  }

  // The fold button's hit area covers the whole header (board.css), so Details can
  // stand in the header without being a button inside a button.
  function makeTrackHead(track) {
    var summary = summarizeUserRequestProgress(track.userRequestId, Date.now());
    var head = createElement("div", "track-head");
    var name = createElement("div", "track-name");
    var heading = createElement("h2", "track-heading");
    var foldButton = createElement("button", "track-toggle");
    foldButton.type = "button";
    foldButton.appendChild(createElement("span", "track-fold-marker", "▸"));
    foldButton.lastChild.setAttribute("aria-hidden", "true");
    foldButton.appendChild(createElement("span", "track-id", track.userRequestId));
    foldButton.appendChild(document.createTextNode(" "));
    foldButton.appendChild(createElement("span", "track-title", track.userRequest.title || "(no input.md title)"));
    heading.appendChild(foldButton);
    name.appendChild(heading);
    if (track.userRequest.goalText) {
      name.appendChild(createElement("p", "track-goal", track.userRequest.goalText));
    }
    head.appendChild(name);

    var figures = createElement("div", "track-figures");
    if (track.stageIds.needs.length > 0) {
      figures.appendChild(createElement("span", "track-waiting", track.stageIds.needs.length + " waiting on you"));
    }
    if (track.shownCount < summary.totalCount) {
      figures.appendChild(createElement("span", "track-shown", track.shownCount + " of " + summary.totalCount + " shown"));
    }
    var bar = createElement("span", "track-bar");
    bar.setAttribute("aria-hidden", "true");
    [["track-bar-done", summary.successfulCount], ["track-bar-cancelled", summary.resolvedCount - summary.successfulCount]].forEach(function (barPart) {
      var partNode = createElement("span", barPart[0]);
      partNode.style.width = (barPart[1] / summary.totalCount) * 100 + "%";
      bar.appendChild(partNode);
    });
    figures.appendChild(bar);
    figures.appendChild(createElement("span", "track-count", trackProgressText(summary)));
    head.appendChild(figures);

    var detailButton = createElement("button", "track-details-button", "Details");
    detailButton.type = "button";
    detailButton.dataset.detailKind = "ur";
    detailButton.dataset.detailId = track.userRequestId;
    detailButton.setAttribute("aria-label", "Open details for " + track.userRequestId);
    head.appendChild(detailButton);
    return head;
  }

  function applyTrackFold(trackNode) {
    var isFolded = foldedTrackIds[trackNode.dataset.track] === true;
    trackNode.classList.toggle("is-folded", isFolded);
    trackNode.querySelector(".track-toggle").setAttribute("aria-expanded", isFolded ? "false" : "true");
    trackNode.querySelector(".track-body").hidden = isFolded;
  }

  function makeTrackStage(track, stage) {
    var shownIds = track.shownIds[stage.stageName];
    var allCount = track.stageIds[stage.stageName].length;
    var stageNode = createElement("section", shownIds.length > 0 ? "track-stage" : "track-stage is-empty");
    stageNode.dataset.trackStage = stage.stageName;
    stageNode.dataset.trackGroup = stage.stageName;
    var heading = createElement("h3", "track-stage-heading", stage.headingText);
    stageNode.appendChild(heading);
    if (shownIds.length === 0) {
      stageNode.appendChild(createElement("p", "track-dash", "—"));
      return stageNode;
    }
    var cards = createElement("ul", "track-cards");
    shownIds.forEach(function (requestId) {
      cards.appendChild(makeTrackCard(requestId, stage.stageName));
    });
    if (stage.stageName === "done") {
      var doneButton = createElement("button", "track-done-toggle", formatFilteredCount(shownIds.length, allCount) + " done");
      doneButton.type = "button";
      // The filters left nothing else in this track, so folded cards would hide
      // the only match.
      stageNode.dataset.onlyMatch = String(hasActiveFilters() && shownIds.length === track.shownCount);
      stageNode.appendChild(doneButton);
    } else {
      heading.appendChild(document.createTextNode(" "));
      heading.appendChild(createElement("span", "track-stage-count", formatFilteredCount(shownIds.length, allCount)));
    }
    stageNode.appendChild(cards);
    return stageNode;
  }

  function isTrackDoneOpen(stageNode) {
    var userRequestId = stageNode.closest(".track").dataset.track;
    if (trackDoneOpenById[userRequestId] === false && !hasActiveFilters()) {
      delete trackDoneOpenById[userRequestId];
    }
    return trackDoneOpenById[userRequestId] === undefined
      ? stageNode.dataset.onlyMatch === "true"
      : trackDoneOpenById[userRequestId];
  }

  // ---- one card ----

  function makeTrackCard(requestId, stageName) {
    var request = requestsById[requestId];
    var card = createElement("li", "track-card");
    card.dataset.trackRequest = requestId;
    card.dataset.status = request.status;

    var top = createElement("div", "track-card-top");
    top.appendChild(createElement("span", "track-card-id", requestId));
    if (request.route) {
      var routeNode = makeTriageValue("track-route", request.route, request.routeUnrecognized);
      routeNode.insertBefore(document.createTextNode("Route "), routeNode.firstChild);
      top.appendChild(routeNode);
    }
    card.appendChild(top);
    // Without the tags for the part of the queue: the lines below say for which
    // request a card waits and for whom it is kept.
    var tags = splitPaneTagsFor(requestId, request, stageName).filter(function (tagText) {
      return tagText !== queueGroupByRequestId[requestId];
    });
    if (tags.length > 0) {
      var tagRow = createElement("div", "track-card-tags");
      tags.forEach(function (tagText) { tagRow.appendChild(createElement("span", "track-tag", tagText)); });
      card.appendChild(tagRow);
    }

    var titleButton = createElement("button", "track-card-title", request.title || "untitled");
    titleButton.type = "button";
    titleButton.setAttribute("aria-label", requestId + ": " + (request.title || "untitled"));
    card.appendChild(titleButton);

    if (stageName === "needs") {
      var waitBox = makeWaitReasonBox(request, true);
      if (waitBox.childNodes.length > 0) {
        card.appendChild(waitBox);
      }
    } else if (stageName === "queued") {
      makeHoldReasonLines(request, true).forEach(function (line) { card.appendChild(line); });
    }
    appendTrackDependencies(card, request);
    if (stageName !== "queued") {
      var timeNode = makeTriageTimeNode(request, stageName === "done");
      if (timeNode) {
        card.appendChild(timeNode);
      }
    }
    return card;
  }

  // A request in another user request is named together with it.
  function trackRequestName(requestId, userRequestId) {
    var otherRequest = requestsById[requestId];
    return otherRequest && otherRequest.userRequestId && otherRequest.userRequestId !== userRequestId
      ? requestId + " (" + otherRequest.userRequestId + ")"
      : requestId;
  }

  function appendTrackDependencies(card, request) {
    var unmetIds = isWaitingStatus(request.status) ? request.unmetDependencies || [] : [];
    var metIds = (request.dependsOn || []).filter(function (dependencyId) { return unmetIds.indexOf(dependencyId) === -1; });
    [["waits for", unmetIds, " is-unmet"], ["depends on", metIds, ""]].forEach(function (dependencyPart) {
      if (dependencyPart[1].length === 0) {
        return;
      }
      var line = createElement("p", "track-dependency" + dependencyPart[2], "↳ " + dependencyPart[0] + " ");
      dependencyPart[1].forEach(function (dependencyId, dependencyIndex) {
        if (dependencyIndex > 0) {
          line.appendChild(document.createTextNode(", "));
        }
        line.appendChild(createElement("span", null, trackRequestName(dependencyId, request.userRequestId)));
      });
      card.appendChild(line);
    });
  }

  // ---- the selected card and its links ----

  function trackCardNode(requestId) {
    return requestId ? tracksList.querySelector('[data-track-request="' + CSS.escape(requestId) + '"]') : null;
  }

  // The selected card while it is on screen. A filter or a folded track can hide
  // it. The choice stays, and comes back with the card.
  function shownTrackSelectionId() {
    var card = trackCardNode(trackSelectedId);
    return card && !card.closest(".track").classList.contains("is-folded") ? trackSelectedId : "";
  }

  // How a card is linked to the selected one, in words.
  function trackLinkWords(requestId, selectedId) {
    function dependsOn(dependentId, dependencyId) {
      var dependent = requestsById[dependentId];
      return Boolean(dependent && dependent.dependsOn && dependent.dependsOn.indexOf(dependencyId) !== -1);
    }
    var words = [];
    if (dependsOn(selectedId, requestId)) {
      words.push("needed by " + selectedId);
    }
    if (dependsOn(requestId, selectedId)) {
      words.push("needs " + selectedId);
    }
    return words;
  }

  // Marks the cards that are drawn already, so a click keeps the focus and the
  // scroll place.
  function showTrackSelection() {
    var selectedId = shownTrackSelectionId();
    tracksList.querySelectorAll(".track-card").forEach(function (card) {
      var requestId = card.dataset.trackRequest;
      var titleButton = card.querySelector(".track-card-title");
      var isSelected = requestId === selectedId;
      var isOpen = currentDetailKind === "req" && requestId === currentDetailId;
      var linkWords = selectedId && !isSelected ? trackLinkWords(requestId, selectedId) : [];
      card.querySelectorAll(".track-link").forEach(function (node) { node.remove(); });
      if (linkWords.length > 0) {
        card.appendChild(createElement("p", "track-link", linkWords.join(", ")));
      }
      card.classList.toggle("is-selected", isSelected);
      card.classList.toggle("is-linked", linkWords.length > 0);
      card.classList.toggle("is-dimmed", trackHighlightOn && selectedId !== "" && !isSelected && linkWords.length === 0);
      card.classList.toggle("is-open", isOpen);
      titleButton.setAttribute("aria-expanded", isSelected ? "true" : "false");
      if (isOpen) {
        titleButton.setAttribute("aria-current", "true");
      } else {
        titleButton.removeAttribute("aria-current");
      }
    });
    // Not the row of open finished cards, which has the same stage name and goes
    // away while this runs.
    tracksList.querySelectorAll('.track-stage[data-track-stage="done"]').forEach(showTrackDoneCards);
    document.getElementById("ur-tracks-highlight").setAttribute("aria-pressed", trackHighlightOn ? "true" : "false");
    document.getElementById("ur-tracks-hint").hidden = !trackHighlightOn || selectedId !== "";
    fillTrackDetail(selectedId);
  }

  // Folded, the stage shows only the finished cards that matter now. Open, all of
  // them stand in a row of their own under the stages, where there is room.
  function showTrackDoneCards(stageNode) {
    var doneButton = stageNode.querySelector(".track-done-toggle");
    var body = stageNode.closest(".track-body");
    var cards = body.querySelector('[data-track-stage="done"] .track-cards, .track-done-row .track-cards');
    if (!doneButton || !cards) {
      return;
    }
    var isOpen = isTrackDoneOpen(stageNode);
    doneButton.setAttribute("aria-expanded", isOpen ? "true" : "false");
    cards.querySelectorAll(".track-card").forEach(function (card) {
      card.hidden = !isOpen && !card.matches(".is-selected, .is-linked, .is-open");
    });
    var doneRow = body.querySelector(".track-done-row");
    if (isOpen && !doneRow) {
      doneRow = createElement("div", "track-done-row");
      doneRow.dataset.trackStage = "done";
      doneRow.dataset.trackGroup = "done";
      stageNode.parentNode.insertAdjacentElement("afterend", doneRow);
    }
    (isOpen ? doneRow : stageNode).appendChild(cards);
    if (!isOpen && doneRow) {
      doneRow.remove();
    }
  }

  // ---- the detail line ----

  function fillTrackDetail(selectedId) {
    var oldDetail = tracksList.querySelector(".track-detail");
    if (oldDetail && oldDetail.dataset.trackDetail === selectedId) {
      return;
    }
    if (oldDetail) {
      oldDetail.remove();
    }
    if (selectedId) {
      trackCardNode(selectedId).closest(".track-body").appendChild(makeTrackDetail(selectedId));
    }
  }

  function makeTrackDetail(requestId) {
    var request = requestsById[requestId];
    var detail = createElement("section", "track-detail");
    detail.dataset.trackDetail = requestId;
    detail.setAttribute("aria-label", "Details of " + requestId);

    var head = createElement("div", "track-detail-head");
    var heading = createElement("h3", "track-detail-title");
    heading.appendChild(createElement("span", "track-card-id", requestId));
    heading.appendChild(document.createTextNode(" " + (request.title || "untitled")));
    head.appendChild(heading);
    var buttons = createElement("div", "track-detail-buttons");
    var recordButton = createElement("button", "split-button", "Full record");
    recordButton.type = "button";
    recordButton.dataset.detailKind = "req";
    recordButton.dataset.detailId = requestId;
    buttons.appendChild(recordButton);
    var closeButton = createElement("button", "split-button track-detail-close", "Close detail");
    closeButton.type = "button";
    buttons.appendChild(closeButton);
    head.appendChild(buttons);
    detail.appendChild(head);

    var text = createElement("div", "track-detail-text");
    if (request.summaryText) {
      text.appendChild(createElement("p", "track-detail-summary", request.summaryText));
    }
    if (trackStageByRequestId[requestId] === "needs") {
      var waitBox = makeWaitReasonBox(request, true);
      if (waitBox.childNodes.length > 0) {
        text.appendChild(waitBox);
      }
    } else if (trackStageByRequestId[requestId] === "queued") {
      makeHoldReasonLines(request, true).forEach(function (line) { text.appendChild(line); });
    } else if (request.status === "claimed") {
      appendTriageSteps(text, request);
    }
    var command = splitPaneCommandFor(requestId, request, queueGroupByRequestId[requestId]);
    if (command) {
      text.appendChild(makeCommandRow(command.leadText, command.commandText));
    }
    var links = createElement("div", "track-detail-links");
    appendTrackDetailLinks(links, "Depends on", request.dependsOn || [], request);
    appendTrackDetailLinks(links, "Needed by", request.dependents || [], request);
    [text, links].forEach(function (part) {
      if (part.childNodes.length > 0) {
        detail.appendChild(part);
      }
    });
    return detail;
  }

  function appendTrackDetailLinks(host, headingText, requestIds, request) {
    if (requestIds.length === 0) {
      return;
    }
    var part = createElement("div");
    part.appendChild(createElement("h4", "track-detail-heading", headingText));
    var list = createElement("ul", "track-detail-list");
    requestIds.forEach(function (requestId) {
      var row = createElement("li");
      row.appendChild(requestsById[requestId] ? makeTicketLink("req", requestId, requestId, true) : document.createTextNode(requestId));
      var linkedUserRequestId = (requestsById[requestId] || {}).userRequestId;
      row.appendChild(document.createTextNode(" "));
      row.appendChild(createElement("span", "track-detail-status", describeRequestStatus(requestId) +
        (linkedUserRequestId && linkedUserRequestId !== request.userRequestId ? " in " + linkedUserRequestId : "")));
      list.appendChild(row);
    });
    part.appendChild(list);
    host.appendChild(part);
  }

  // ---- the place of the reader ----

  // The card the reader works with: the selected one, or the one in the drawer.
  function trackAnchorCard() {
    return trackCardNode(shownTrackSelectionId()) || (currentDetailKind === "req" ? trackCardNode(currentDetailId) : null);
  }

  // The part of the board where a card can be seen: under the sticky legend and
  // above the detail line, which sticks to the lower edge. The height of the detail
  // line counts, not its place: it cannot leave its own track, so its place is not
  // final before the scroll.
  function trackCardOverrun(card) {
    var cardBox = card.getBoundingClientRect();
    var boardBox = tracksScroller.getBoundingClientRect();
    var legend = document.getElementById("ur-tracks-legend");
    var detail = card.closest(".track").querySelector(".track-detail");
    var upperEdge = boardBox.top + (legend.getClientRects().length > 0 ? legend.offsetHeight : 0) + 8;
    // clientHeight leaves out a scrollbar at the lower edge.
    var lowerEdge = boardBox.top + tracksScroller.clientHeight - (detail ? detail.offsetHeight : 0) - 8;
    if (cardBox.top < upperEdge) {
      return cardBox.top - upperEdge;
    }
    return cardBox.bottom > lowerEdge ? Math.min(cardBox.bottom - lowerEdge, cardBox.top - upperEdge) : 0;
  }

  function isTrackCardInView(card) {
    return card.getClientRects().length > 0 && Math.abs(trackCardOverrun(card)) < 1;
  }

  function revealTrackCard() {
    var card = trackAnchorCard();
    if (card && card.getClientRects().length > 0) {
      tracksScroller.scrollTop += trackCardOverrun(card);
    }
  }

  // Called by board-detail.js each time the drawer opens, changes or closes.
  function syncTracksToDrawer() {
    if (tracksView.getClientRects().length === 0) {
      drawnReadings["ur-tracks"] = false;
      tracksLostTheirPlace = true;
      return;
    }
    showTrackSelection();
    // The drawer changes the width of the board, so every card moves.
    revealTrackCard();
  }

  // ---- mouse and keyboard ----

  tracksView.addEventListener("click", function (clickEvent) {
    var button = clickEvent.target.closest("button");
    if (!button) {
      return;
    }
    var trackNode = button.closest(".track");
    if (button.dataset.trackScope !== undefined) {
      filterState.trackScope = button.dataset.trackScope;
      document.getElementById("filter-clear").hidden = !hasActiveVisibleFilters();
      redrawActiveReading();
    } else if (button.id === "ur-tracks-highlight") {
      trackHighlightOn = !trackHighlightOn;
      showTrackSelection();
    } else if (button.classList.contains("track-toggle")) {
      foldedTrackIds[trackNode.dataset.track] = !foldedTrackIds[trackNode.dataset.track];
      applyTrackFold(trackNode);
      showTrackSelection();
    } else if (button.classList.contains("track-done-toggle")) {
      trackDoneOpenById[trackNode.dataset.track] = !isTrackDoneOpen(button.closest("[data-track-stage]"));
      showTrackSelection();
    } else if (button.classList.contains("track-card-title")) {
      var clickedId = button.closest(".track-card").dataset.trackRequest;
      trackSelectedId = clickedId === trackSelectedId ? "" : clickedId;
      showTrackSelection();
      revealTrackCard();
    } else if (button.classList.contains("track-detail-close")) {
      var closedCard = trackCardNode(trackSelectedId);
      trackSelectedId = "";
      showTrackSelection();
      (closedCard.hidden ? closedCard.closest(".track").querySelector(".track-done-toggle") : closedCard.querySelector(".track-card-title")).focus();
    }
  });
