  // ---- Split pane reading -------------------------------------------------
  // A dense list with the details of the selected card always beside it. The
  // groups are the four columns' groups, taken from boardData.columns. The frame
  // is static in web/template.html, so the focus and the scroll place of the list
  // belong to a node that no redraw replaces.
  //
  // The pane is this reading's detail place. While the drawer is open it takes
  // the place of the pane, so one card never stands in both.

  var splitPaneSelectedId = "";
  var splitPaneDrawnId = "";
  var splitPaneQueueGroupById = {};
  var splitPaneWithoutUserRequest = "none";

  var splitPaneView = document.getElementById("split-pane-view");
  var splitPaneList = document.getElementById("split-list");
  var splitPaneDetail = document.getElementById("split-detail");

  // A redraw draws the lines from this again. queueGroupById says which part of
  // the queue a card is in, as Go decided it.
  function splitPaneGroups() {
    var columns = boardData.columns || {};
    var queueIds = [];
    splitPaneQueueGroupById = {};
    [["ready", columns.pendingReady], ["waiting", columns.pendingWaiting], ["earmarked", columns.pendingEarmarked]]
      .forEach(function (queuePart) {
        (queuePart[1] || []).forEach(function (requestId) {
          queueIds.push(requestId);
          splitPaneQueueGroupById[requestId] = queuePart[0];
        });
      });
    return [
      { groupName: "needs", headingText: "Needs input / Blocked", requestIds: columns.needsInputOrBlocked || [] },
      { groupName: "building", headingText: "Building now", requestIds: columns.claimed || [] },
      { groupName: "queued", headingText: "Queued next", requestIds: queueIds },
      { groupName: "done", headingText: "Done in " + recentWindowPhrase(viewState.windowHours), requestIds: recentlyDoneIds(viewState.windowHours) }
    ];
  }

  function splitPaneUserRequestOf(requestId) {
    return requestsById[requestId].userRequestId || splitPaneWithoutUserRequest;
  }

  function matchesSplitPaneUserRequest(requestId) {
    return filterState.splitUserRequest === "" || splitPaneUserRequestOf(requestId) === filterState.splitUserRequest;
  }

  function matchesSplitPaneStatus(groupName) {
    return filterState.splitStatus === "" || filterState.splitStatus === groupName;
  }

  function renderSplitPaneView() {
    var groups = splitPaneGroups();
    var listScrollTop = splitPaneList.scrollTop;
    var visibleIds = [];
    groups.forEach(function (group) {
      group.matchingIds = filterRequestIds(group.requestIds);
      group.shownIds = matchesSplitPaneStatus(group.groupName) ? group.matchingIds.filter(matchesSplitPaneUserRequest) : [];
      visibleIds = visibleIds.concat(group.shownIds);
    });

    fillSplitPaneCounts(groups);
    fillSplitPaneUserRequests(groups);
    fillSplitPaneList(groups, visibleIds.length);

    var hiddenSelectedId = visibleIds.indexOf(splitPaneSelectedId) === -1 ? splitPaneSelectedId : "";
    if (hiddenSelectedId || !splitPaneSelectedId) {
      splitPaneSelectedId = visibleIds[0] || "";
    }
    markSplitPaneSelection();
    splitPaneList.scrollTop = hiddenSelectedId ? 0 : listScrollTop;
    fillSplitPaneDetail();
    // The drawer stands in for the pane, so it follows the list here too. It
    // stays as it is when no card is left to show, or when it shows another record.
    if (hiddenSelectedId && splitPaneSelectedId && currentDetailKind === "req" && currentDetailId === hiddenSelectedId) {
      openRequestDetail(splitPaneSelectedId, true);
    }
  }

  // ---- left: counts, status list, UR list ----
  // The tiles count the whole reading. A number in a list is the number of lines
  // a click on it gives.

  function countSplitPaneIds(groups, keepsGroup, keepsRequest) {
    return groups.filter(keepsGroup).reduce(function (total, group) {
      return total + group.matchingIds.filter(keepsRequest).length;
    }, 0);
  }

  function fillSplitPaneCounts(groups) {
    var everything = function () { return true; };
    groups.forEach(function (group) {
      document.querySelector('[data-split-tile="' + group.groupName + '"]').textContent =
        formatFilteredCount(group.matchingIds.length, group.requestIds.length);
      document.querySelector('[data-split-status="' + group.groupName + '"] .split-nav-count').textContent =
        String(group.matchingIds.filter(matchesSplitPaneUserRequest).length);
    });
    document.querySelector('[data-split-status=""] .split-nav-count').textContent =
      String(countSplitPaneIds(groups, everything, everything));
    document.querySelectorAll("[data-split-window]").forEach(function (node) {
      node.textContent = viewState.windowHours >= 168 ? viewState.windowHours / 24 + "d" : viewState.windowHours + "h";
    });
    // All items is the way back to everything, so a chosen UR switches it off too.
    setActiveButton("#split-status-group", "data-split-status",
      filterState.splitStatus === "" && filterState.splitUserRequest !== "" ? null : filterState.splitStatus);
  }

  // Only URs with a card in one of the four groups now, in the order of the list,
  // so the URs with something to do stand first.
  function fillSplitPaneUserRequests(groups) {
    var host = document.getElementById("split-user-request-group");
    var focusedButton = document.activeElement && document.activeElement.closest("[data-split-user-request]");
    var focusedUserRequest = focusedButton ? focusedButton.dataset.splitUserRequest : null;
    var userRequestIds = [];
    groups.forEach(function (group) {
      group.requestIds.forEach(function (requestId) {
        if (requestsById[requestId] && userRequestIds.indexOf(splitPaneUserRequestOf(requestId)) === -1) {
          userRequestIds.push(splitPaneUserRequestOf(requestId));
        }
      });
    });
    // A chosen UR whose last card left the window stays in the list, or the
    // reader could not see why the list is empty.
    if (filterState.splitUserRequest !== "" && userRequestIds.indexOf(filterState.splitUserRequest) === -1) {
      userRequestIds.push(filterState.splitUserRequest);
    }
    host.textContent = "";
    [""].concat(userRequestIds).forEach(function (userRequestId) {
      var isRecord = userRequestId !== "" && userRequestId !== splitPaneWithoutUserRequest;
      var button = createElement("button", "split-nav-button");
      button.type = "button";
      button.dataset.splitUserRequest = userRequestId;
      button.appendChild(createElement("span", isRecord ? "split-nav-id" : "split-nav-name",
        userRequestId === "" ? "All URs" : isRecord ? userRequestId : "No UR"));
      var userRequestTitle = isRecord ? ticketTitleFor("ur", userRequestId) : "";
      if (userRequestTitle) {
        button.title = userRequestTitle;
        button.appendChild(document.createTextNode(" "));
        button.appendChild(createElement("span", "split-nav-title", userRequestTitle));
      }
      var lineCount = countSplitPaneIds(
        groups,
        function (group) { return matchesSplitPaneStatus(group.groupName); },
        function (requestId) { return userRequestId === "" || splitPaneUserRequestOf(requestId) === userRequestId; }
      );
      button.appendChild(document.createTextNode(" "));
      button.appendChild(createElement("span", "split-nav-count", String(lineCount)));
      host.appendChild(button);
      if (focusedUserRequest === userRequestId) {
        button.focus();
      }
    });
    setActiveButton("#split-user-request-group", "data-split-user-request", filterState.splitUserRequest);
  }

  // ---- middle: the list ----

  function fillSplitPaneList(groups, visibleCount) {
    var totalCount = groups.reduce(function (total, group) { return total + group.requestIds.length; }, 0);
    document.getElementById("split-list-summary").textContent =
      formatFilteredCount(visibleCount, totalCount) + (totalCount === 1 ? " request" : " requests");
    splitPaneList.textContent = "";
    groups.forEach(function (group) {
      if (group.shownIds.length === 0) {
        return;
      }
      var section = createElement("div", "split-group");
      section.dataset.splitGroup = group.groupName;
      section.setAttribute("role", "group");
      section.setAttribute("aria-labelledby", "split-heading-" + group.groupName);
      var heading = createElement("div", "split-group-heading");
      heading.id = "split-heading-" + group.groupName;
      heading.appendChild(createElement("span", "split-group-name", group.headingText));
      heading.appendChild(document.createTextNode(" "));
      heading.appendChild(createElement("span", "split-group-count", formatFilteredCount(group.shownIds.length, group.requestIds.length)));
      section.appendChild(heading);
      group.shownIds.forEach(function (requestId) {
        section.appendChild(makeSplitPaneLine(requestId, group.groupName));
      });
      splitPaneList.appendChild(section);
    });
    if (visibleCount === 0) {
      splitPaneList.appendChild(createElement("p", "split-empty", totalCount > 0
        ? "No matches"
        : "The queue is empty, and nothing was finished in " + recentWindowPhrase(viewState.windowHours) + "."));
    }
  }

  function makeSplitPaneLine(requestId, groupName) {
    var request = requestsById[requestId];
    var line = createElement("div", "split-line");
    line.id = "split-line-" + requestId;
    line.setAttribute("role", "option");
    line.dataset.splitRequest = requestId;
    line.dataset.status = request.status;

    line.appendChild(createElement("span", "split-line-id", requestId));
    var titleCell = createElement("span", "split-line-title");
    var titleText = createElement("span", "split-line-title-text", request.title || "untitled");
    titleText.title = request.title || "";
    titleCell.appendChild(titleText);
    splitPaneTagsFor(requestId, request, groupName).forEach(function (tagText) {
      titleCell.appendChild(createElement("span", "split-line-tag", tagText));
    });
    line.appendChild(titleCell);
    // The cells stay when the record has no value, so the columns keep their place.
    line.appendChild(createElement("span", request.userRequestId ? "split-line-ur has-value" : "split-line-ur", request.userRequestId || ""));
    line.appendChild(makeSplitPaneRouteCell(request));
    line.appendChild(makeSplitPaneTimeCell(request, groupName));
    return line;
  }

  // Words for what the group heading does not say already.
  function splitPaneTagsFor(requestId, request, groupName) {
    var tags = [];
    var isUsualStatus = { building: "claimed", queued: "pending", done: "completed" }[groupName] === request.status;
    if (request.statusUnrecognized) {
      tags.push("invalid status");
    } else if (!isUsualStatus) {
      tags.push(request.status);
    }
    if (splitPaneQueueGroupById[requestId] && splitPaneQueueGroupById[requestId] !== "ready") {
      tags.push(splitPaneQueueGroupById[requestId]);
    }
    if (filterState.searchText && !searchMatchesRequest(request, requestId, filterState.searchText, true)) {
      tags.push("cites " + citationMatchedTicketId(request, filterState.searchText));
    }
    return tags;
  }

  function makeSplitPaneRouteCell(request) {
    var cell = createElement("span", "split-line-route");
    if (!request.route) {
      return cell;
    }
    cell.appendChild(createElement("span", "split-for-reader", "Route "));
    cell.appendChild(makeTriageValue("split-route-letter", request.route, request.routeUnrecognized));
    var filledBars = { A: 1, B: 2, C: 3 }[request.route];
    if (filledBars) {
      [1, 2, 3].forEach(function (barNumber) {
        cell.appendChild(createElement("span", barNumber <= filledBars ? "split-route-bar is-filled" : "split-route-bar"));
      });
    }
    return cell;
  }

  function makeSplitPaneTimeCell(request, groupName) {
    var cell = createElement("span", "split-line-time");
    var timeNode = makeTriageTimeNode(request, groupName === "done");
    if (timeNode) {
      // The verb ("claimed", "queued", "done") is for the tooltip and a screen
      // reader. The group heading says it to the eye.
      timeNode.firstChild.replaceWith(createElement("span", "split-for-reader", timeNode.firstChild.textContent));
      timeNode.title = timeNode.textContent;
      cell.appendChild(timeNode);
    }
    if (groupName === "building" && request.hasEstimateP50ActiveMinutes) {
      cell.appendChild(createElement("span", "split-line-estimate", " / " + timelineFormatSpanMinutes(request.estimateP50ActiveMinutes)));
      cell.title = "Time since the claim / estimated work";
      if (timeNode) {
        timeNode.removeAttribute("title");
      }
    }
    return cell;
  }

  function markSplitPaneSelection() {
    splitPaneList.querySelectorAll('[role="option"]').forEach(function (line) {
      line.setAttribute("aria-selected", line.dataset.splitRequest === splitPaneSelectedId ? "true" : "false");
    });
    if (splitPaneSelectedId) {
      splitPaneList.setAttribute("aria-activedescendant", "split-line-" + splitPaneSelectedId);
    } else {
      splitPaneList.removeAttribute("aria-activedescendant");
    }
  }

  // The reader chose a line, with the mouse or the keyboard.
  function selectSplitPaneRequest(requestId) {
    splitPaneSelectedId = requestId;
    markSplitPaneSelection();
    fillSplitPaneDetail();
    document.getElementById("split-line-" + requestId).scrollIntoView({ block: "nearest" });
    if (currentDetailId !== "") {
      openRequestDetail(requestId, true);
    }
  }

  // ---- right: the details ----

  // The next command for the card, or null when no command fits its state. A
  // card that waits for another request gets none: naming it in `do-work run`
  // would start it before the work it waits for.
  function splitPaneCommandFor(requestId, request, queueGroup) {
    if (request.status === "pending-answers") {
      return { leadText: "To answer:", commandText: "do-work clarify" };
    }
    if (request.status === "claimed") {
      return { leadText: "To see where it stands:", commandText: "do-work catch-up " + requestId };
    }
    if (queueGroup === "ready") {
      return { leadText: "To start it:", commandText: "do-work run " + requestId };
    }
    if (queueGroup === "earmarked") {
      return { leadText: "To take it over here:", commandText: "do-work run " + requestId };
    }
    // The run repeats a recorded check by itself. Without one, a person confirms.
    if (request.status === "blocked" && !queueGroup && !request.blockedCheck) {
      return { leadText: "When this is solved:", commandText: "do-work clarify" };
    }
    return null;
  }

  // The checkboxes of the record, with the ticks as they are. The open questions
  // stand in their own box, and the P-A-U section is the builder's bookkeeping.
  // Content in a <template> is parsed but never run or loaded.
  function splitPaneChecklistFrom(bodyHtml) {
    var checklistItems = [];
    var isLeftOut = false;
    var bodyHolder = document.createElement("template");
    bodyHolder.innerHTML = bodyHtml || "";
    bodyHolder.content.querySelectorAll('h2, li > input[type="checkbox"], li > p > input[type="checkbox"]').forEach(function (node) {
      if (node.tagName === "H2") {
        isLeftOut = /^\s*open questions\b|P-A-U/i.test(node.textContent);
        return;
      }
      if (isLeftOut) {
        return;
      }
      var itemText = node.closest("li").cloneNode(true);
      itemText.querySelectorAll("ul, ol").forEach(function (nestedList) { nestedList.remove(); });
      checklistItems.push({ isDone: node.checked, text: itemText.textContent.replace(/\s+/g, " ").trim() });
    });
    return checklistItems;
  }

  function appendSplitPanePart(host, className, headingText, countText) {
    var part = createElement("section", "split-part " + className);
    var heading = createElement("h3", "split-part-heading", headingText);
    if (countText) {
      heading.appendChild(document.createTextNode(" "));
      heading.appendChild(createElement("span", "split-part-count", countText));
    }
    part.appendChild(heading);
    host.appendChild(part);
    return part;
  }

  // The data of a loaded page does not change, so a card that already stands in
  // the pane is left alone and a redraw moves neither its focus nor its scroll.
  function fillSplitPaneDetail() {
    if (splitPaneDrawnId === splitPaneSelectedId && splitPaneDrawnId !== "") {
      return;
    }
    splitPaneDrawnId = splitPaneSelectedId;
    var requestId = splitPaneSelectedId;
    var request = requestsById[requestId];
    var body = document.getElementById("split-detail-body");
    var statusNode = document.getElementById("split-detail-status");
    var recordButton = document.getElementById("split-full-record");
    document.getElementById("split-detail-id").textContent = requestId;
    statusNode.textContent = "";
    body.textContent = "";
    splitPaneDetail.scrollTop = 0;
    statusNode.hidden = recordButton.hidden = !request;
    if (!request) {
      body.appendChild(createElement("p", "split-empty", "The details of a request stand here when the list has one."));
      return;
    }
    recordButton.dataset.detailId = requestId;
    splitPaneDetail.dataset.splitGroup = document.getElementById("split-line-" + requestId).parentNode.dataset.splitGroup;
    splitPaneDetail.dataset.status = request.status;

    // The drawer's own rows, taken apart: the pane sorts them, and says nothing
    // about these fields that the drawer does not say.
    var factValues = {};
    var factRows = createElement("dl");
    appendRequestFactRows(request, factRows);
    factRows.querySelectorAll("dt").forEach(function (labelNode) {
      factValues[labelNode.textContent] = labelNode.nextSibling;
    });
    function moveFactInto(factLabel, host) {
      if (factValues[factLabel]) {
        host.append.apply(host, Array.from(factValues[factLabel].childNodes));
        return true;
      }
      return false;
    }

    moveFactInto("Status", statusNode);
    body.appendChild(createElement("h2", "split-detail-title", request.title || "untitled"));
    var userRequestLine = createElement("p", "split-detail-ur");
    if (moveFactInto("User request", userRequestLine)) {
      body.appendChild(userRequestLine);
    }
    if (request.summaryText) {
      body.appendChild(createElement("p", "split-detail-summary", request.summaryText));
    }

    if (splitPaneDetail.dataset.splitGroup === "needs") {
      var waitBox = makeWaitReasonBox(request);
      if (waitBox.childNodes.length > 0) {
        body.appendChild(waitBox);
      }
    } else {
      appendTriageHoldReason(body, request);
    }
    var command = splitPaneCommandFor(requestId, request, splitPaneQueueGroupById[requestId]);
    if (command) {
      body.appendChild(makeCommandRow(command.leadText, command.commandText));
    }

    var facts = createElement("dl", "split-facts");
    ["Route", "Domain", "Depends on", "Created", "Claimed", "Blocked since", "Completed"].forEach(function (factLabel) {
      if (factValues[factLabel]) {
        facts.appendChild(createElement("dt", null, factLabel));
        facts.appendChild(factValues[factLabel]);
      }
    });
    if (request.hasEstimateP50ActiveMinutes) {
      appendMetaRow("Estimate", timelineFormatSpanMinutes(request.estimateP50ActiveMinutes) + " of work", facts);
    }
    if (facts.childNodes.length > 0) {
      appendSplitPanePart(body, "split-part-facts", "Facts").appendChild(facts);
    }

    var checklistItems = splitPaneChecklistFrom(request.bodyHtml);
    if (checklistItems.length > 0) {
      var doneCount = checklistItems.filter(function (item) { return item.isDone; }).length;
      var checklist = createElement("ul", "split-checks");
      checklistItems.forEach(function (item) {
        var itemNode = createElement("li", item.isDone ? "split-check is-done" : "split-check");
        itemNode.title = item.text;
        itemNode.appendChild(createElement("span", "split-for-reader", item.isDone ? "done: " : "open: "));
        itemNode.appendChild(createElement("span", "split-check-text", item.text));
        checklist.appendChild(itemNode);
      });
      appendSplitPanePart(body, "split-part-checks", "Checklist", doneCount + " of " + checklistItems.length + " done").appendChild(checklist);
    }

    var filesNode = createElement("div", "split-files");
    if (moveFactInto("Write set", filesNode)) {
      appendSplitPanePart(body, "split-part-files", "Declared files", String(request.writeSet.length)).appendChild(filesNode);
    }
  }

  // Called by board-detail.js each time the drawer opens, changes or closes.
  function syncSplitPaneToDrawer() {
    var isDrawerOpen = currentDetailId !== "";
    splitPaneDetail.hidden = isDrawerOpen;
    splitPaneView.classList.toggle("is-drawer-open", isDrawerOpen);
    // The link that opened the drawer can be gone, because the pane shows another
    // card now. The list is then the place to go on from.
    if (!isDrawerOpen && !splitPaneView.hidden && lastFocusedElement && !lastFocusedElement.isConnected) {
      splitPaneList.focus();
    }
  }

  // ---- mouse and keyboard ----

  function applySplitPaneNarrowing(groupName, userRequestId) {
    filterState.splitStatus = groupName;
    filterState.splitUserRequest = userRequestId;
    document.getElementById("filter-clear").hidden = !hasActiveVisibleFilters();
    redrawActiveReading();
  }

  document.getElementById("split-nav").addEventListener("click", function (clickEvent) {
    var button = clickEvent.target.closest("button");
    if (!button) {
      return;
    }
    if (button.dataset.splitStatus === "") {
      applySplitPaneNarrowing("", "");
    } else if (button.dataset.splitStatus) {
      applySplitPaneNarrowing(button.dataset.splitStatus, filterState.splitUserRequest);
    } else {
      applySplitPaneNarrowing(filterState.splitStatus, button.dataset.splitUserRequest);
    }
  });

  splitPaneList.addEventListener("click", function (clickEvent) {
    var line = clickEvent.target.closest("[data-split-request]");
    if (line) {
      selectSplitPaneRequest(line.dataset.splitRequest);
    }
  });

  // On the list itself, so no other page and no text field loses a key.
  splitPaneList.addEventListener("keydown", function (keyEvent) {
    if (keyEvent.altKey || keyEvent.ctrlKey || keyEvent.metaKey || keyEvent.shiftKey || !splitPaneSelectedId) {
      return;
    }
    if (keyEvent.key === "Enter") {
      keyEvent.preventDefault();
      openRequestDetail(splitPaneSelectedId);
      return;
    }
    var lines = Array.from(splitPaneList.querySelectorAll('[role="option"]'));
    var selectedIndex = lines.findIndex(function (line) { return line.dataset.splitRequest === splitPaneSelectedId; });
    var nextIndex = {
      ArrowUp: Math.max(0, selectedIndex - 1),
      ArrowDown: Math.min(lines.length - 1, selectedIndex + 1),
      Home: 0,
      End: lines.length - 1
    }[keyEvent.key];
    if (nextIndex === undefined) {
      return;
    }
    keyEvent.preventDefault();
    if (nextIndex !== selectedIndex) {
      selectSplitPaneRequest(lines[nextIndex].dataset.splitRequest);
    }
  });

  document.getElementById("split-compact").addEventListener("click", function (clickEvent) {
    var isCompact = splitPaneView.classList.toggle("is-compact");
    clickEvent.currentTarget.setAttribute("aria-pressed", isCompact ? "true" : "false");
  });
