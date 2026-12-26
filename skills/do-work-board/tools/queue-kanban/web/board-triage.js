  // ---- Triage reading -----------------------------------------------------
  // The Board sorted by who has to act: what waits on the user, what is being
  // built, what comes next, what is done. The groups are the four columns'
  // groups, taken from boardData.columns, so the two readings cannot disagree
  // about a card. The frame is static in web/template.html; this file fills it.

  function matchesTriageFilters(requestId) {
    return (
      requestMatchesFilters(requestId) &&
      (filterState.route === "" || requestsById[requestId].route === filterState.route)
    );
  }

  function applyTriageRouteSelection(routeName) {
    filterState.route = routeName;
    setActiveButton("#triage-route-group", "data-route-filter", routeName);
    document.getElementById("filter-clear").hidden = !hasActiveVisibleFilters();
    redrawActiveReading();
  }

  function renderTriageView() {
    var columns = boardData.columns || {};
    var windowPhrase = recentWindowPhrase(viewState.windowHours);
    document.querySelectorAll("[data-triage-window]").forEach(function (node) {
      node.textContent = windowPhrase;
    });

    fillTriagePart("needs", columns.needsInputOrBlocked, "Nothing waits on you right now.", appendTriageWaitReason);
    fillTriagePart("building", columns.claimed, "No request is being built right now.", appendTriageSteps);
    fillTriageQueue([
      { groupName: "Ready", hintText: "can start now", requestIds: columns.pendingReady || [] },
      { groupName: "Waiting", hintText: "something else must finish first", requestIds: columns.pendingWaiting || [] },
      { groupName: "Earmarked", hintText: "kept for another session", requestIds: columns.pendingEarmarked || [] }
    ]);
    fillTriagePart("done", recentlyDoneIds(viewState.windowHours), "Nothing was finished in " + windowPhrase + ".", null);
  }

  // The same number stands in the summary line and in the part's own heading.
  function showTriageCount(countName, shownCount, totalCount) {
    document.querySelectorAll('[data-triage-count="' + countName + '"]').forEach(function (node) {
      node.textContent = formatFilteredCount(shownCount, totalCount);
      node.classList.toggle("is-zero", totalCount === 0);
    });
  }

  function fillTriagePart(partName, requestIds, emptyText, appendDetails) {
    var allIds = requestIds || [];
    var shownIds = allIds.filter(matchesTriageFilters);
    var host = document.querySelector('[data-triage-list="' + partName + '"]');
    host.textContent = "";
    showTriageCount(partName, shownIds.length, allIds.length);
    if (shownIds.length === 0) {
      host.appendChild(createElement("p", "triage-empty", allIds.length > 0 ? "No matches" : emptyText));
      return;
    }
    host.appendChild(makeTriageCardList(shownIds, appendDetails));
  }

  function fillTriageQueue(queueGroups) {
    var host = document.querySelector('[data-triage-list="queued"]');
    var shownTotal = 0;
    var queueTotal = 0;
    var withoutRouteCount = 0;
    host.textContent = "";
    queueGroups.forEach(function (queueGroup) {
      var shownIds = queueGroup.requestIds.filter(matchesTriageFilters);
      queueTotal += queueGroup.requestIds.length;
      shownTotal += shownIds.length;
      withoutRouteCount += queueGroup.requestIds.filter(function (requestId) {
        return requestMatchesFilters(requestId) && !requestsById[requestId].route;
      }).length;
      if (shownIds.length === 0) {
        return;
      }
      var group = createElement("section", "triage-group");
      var heading = createElement("h4", "triage-group-heading");
      heading.appendChild(createElement("span", "triage-group-name", queueGroup.groupName));
      heading.appendChild(createElement("span", "triage-group-count", formatFilteredCount(shownIds.length, queueGroup.requestIds.length)));
      heading.appendChild(createElement("span", "triage-group-hint", queueGroup.hintText));
      group.appendChild(heading);
      group.appendChild(makeTriageCardList(shownIds, appendTriageHoldReason));
      host.appendChild(group);
    });
    showTriageCount("queued", shownTotal, queueTotal);
    if (shownTotal === 0) {
      host.appendChild(createElement("p", "triage-empty", queueTotal > 0 ? "No matches" : "The queue is empty."));
    }
    if (filterState.route !== "" && withoutRouteCount > 0) {
      host.appendChild(createElement(
        "p",
        "triage-note",
        withoutRouteCount + (withoutRouteCount === 1 ? " queued request has" : " queued requests have") +
          " no route yet. The route is chosen when the work starts, so All routes shows them."
      ));
    }
  }

  function makeTriageCardList(requestIds, appendDetails) {
    var list = createElement("ul", "triage-cards");
    requestIds.forEach(function (requestId) {
      list.appendChild(makeTriageCard(requestId, appendDetails));
    });
    return list;
  }

  // The title is the button and its hit area covers the card (board.css), so the
  // Copy button can stand on the card without being a button inside a button.
  function makeTriageCard(requestId, appendDetails) {
    var request = requestsById[requestId];
    var isDone = isTerminalResolvedStatus(request.status);
    var card = createElement("li", "triage-card");
    card.dataset.status = request.status;

    var top = createElement("div", "triage-card-top");
    top.appendChild(createElement("span", "triage-id", requestId));
    if (request.userRequestId) {
      top.appendChild(createElement("span", "triage-ur", request.userRequestId));
    }
    if (request.route) {
      var routeChip = makeTriageValue("triage-route", request.route, request.routeUnrecognized);
      routeChip.insertBefore(createElement("span", "triage-route-word", "Route "), routeChip.firstChild);
      top.appendChild(routeChip);
    }
    top.appendChild(makeTriageValue("triage-status", request.status || "no status", request.statusUnrecognized));
    card.appendChild(top);

    var titleButton = createElement("button", "triage-title", request.title || "untitled");
    titleButton.type = "button";
    titleButton.dataset.detailKind = "req";
    titleButton.dataset.detailId = requestId;
    titleButton.setAttribute("aria-label", requestId + ": " + (request.title || "untitled"));
    markTriageCard(card, titleButton);
    card.appendChild(titleButton);

    if (request.summaryText && !isDone) {
      card.appendChild(createElement("p", "triage-text", request.summaryText));
    }
    if (appendDetails) {
      appendDetails(card, request);
    }

    var foot = createElement("div", "triage-card-foot");
    foot.appendChild(makeTriageValue("triage-domain", request.domain || "", request.domainUnrecognized));
    if (filterState.searchText && !searchMatchesRequest(request, requestId, filterState.searchText, true)) {
      foot.appendChild(createElement("span", "triage-cites", "cites " + citationMatchedTicketId(request, filterState.searchText)));
    }
    var timeNode = makeTriageTimeNode(request, isDone);
    if (timeNode) {
      foot.appendChild(timeNode);
    }
    card.appendChild(foot);
    return card;
  }

  // The card whose record stands in the drawer now.
  function markTriageCard(card, titleButton) {
    var isOpen = currentDetailKind === "req" && titleButton.dataset.detailId === currentDetailId;
    card.classList.toggle("is-open", isOpen);
    if (isOpen) {
      titleButton.setAttribute("aria-current", "true");
    } else {
      titleButton.removeAttribute("aria-current");
    }
  }

  // Called by board-detail.js each time the drawer opens, changes or closes.
  function syncTriageCardsToDrawer() {
    document.querySelectorAll(".triage-card").forEach(function (card) {
      markTriageCard(card, card.querySelector(".triage-title"));
    });
  }

  function makeTriageValue(className, valueText, isUnrecognized) {
    var node = createElement("span", className, valueText);
    if (isUnrecognized) {
      node.appendChild(createElement("span", "status-invalid-flag", "invalid"));
    }
    return node;
  }

  function makeTriageTimeNode(request, isDone) {
    var timerSpec = isDone
      ? { verbText: request.status === "cancelled" ? "cancelled" : "done", instantIso: request.completionTime }
      : stateTimerSpecFor(request);
    var clockNode = timerSpec && (isDone ? makeRelativeTimeNode : makeElapsedDurationNode)(timerSpec.instantIso);
    if (!clockNode) {
      return null;
    }
    var timeNode = createElement("span", "triage-time", timerSpec.verbText + " ");
    timeNode.appendChild(clockNode);
    return timeNode;
  }

  // ---- what a card waits for ----

  function makeTriageLabelledText(className, labelText, valueText) {
    var line = createElement("p", className);
    line.appendChild(createElement("strong", null, labelText));
    line.appendChild(document.createTextNode(" " + valueText));
    return line;
  }

  function appendTriageWaitReason(card, request) {
    var box = makeWaitReasonBox(request);
    if (request.status === "pending-answers") {
      box.appendChild(makeCommandRow("To answer:", "do-work clarify"));
    }
    card.appendChild(box);
  }

  function makeWaitReasonBox(request, withoutDependencies) {
    var box = createElement("div", "triage-wait");
    var openQuestion = request.openQuestion;
    var holdLines = makeHoldReasonLines(request, withoutDependencies);
    var questionLines = [];
    if (openQuestion) {
      questionLines.push(makeTriageLabelledText(
        "triage-question",
        openQuestion.openCount > 1 ? "Question 1 of " + openQuestion.openCount + ":" : "Question:",
        openQuestion.questionText
      ));
      if (openQuestion.recommendedAnswer) {
        questionLines.push(makeTriageLabelledText("triage-recommended", "Recommended:", openQuestion.recommendedAnswer));
      }
    }
    // The question stands first where the card waits for its answer.
    (request.status === "pending-answers" ? questionLines.concat(holdLines) : holdLines.concat(questionLines))
      .forEach(function (line) { box.appendChild(line); });
    return box;
  }

  // The board writes nothing itself. It hands over the command that does it.
  function makeCommandRow(leadText, commandText) {
    var row = createElement("div", "triage-command");
    row.appendChild(createElement("span", "triage-command-label", leadText));
    row.appendChild(createElement("code", null, commandText));
    var copyButton = createElement("button", "triage-copy", "Copy");
    copyButton.type = "button";
    copyButton.dataset.copyCommand = commandText;
    copyButton.setAttribute("aria-label", "Copy the command " + commandText);
    row.appendChild(copyButton);
    return row;
  }

  function makeTriageHoldLine(request) {
    if (request.statusUnrecognized) {
      return makeTriageLabelledText("triage-hold", "Unknown status:", (request.originalStatus || request.status) + ". Correct it in the request file.");
    }
    if (request.status === "failed") {
      return makeTriageLabelledText("triage-hold", "Failed:", request.error || "the record gives no reason.");
    }
    if (request.status === "blocked-archive-collision") {
      return makeTriageLabelledText("triage-hold", "Blocked:", "a request with this number is already in the archive.");
    }
    if (request.status === "blocked-dependency-cycle") {
      return makeTriageLabelledText("triage-hold", "Blocked:", "its dependencies wait for each other.");
    }
    return makeTriageBlockedByLine(request);
  }

  function makeTriageBlockedByLine(request) {
    return makeTriageLabelledText(
      "triage-hold",
      "Blocked by:",
      request.blockedBy && request.blockedBy.length > 0 ? request.blockedBy.join(", ") : "the record gives no reason."
    );
  }

  // Every status but claimed, completed, completed-with-issues and cancelled. A
  // card with one of those can still have the reasons of an earlier wait.
  function isWaitingStatus(status) {
    return status !== "claimed" && !isTerminalResolvedStatus(status);
  }

  // A pending card is not held by a left-over blocked_by: the run takes it.
  function isHeldByBlockedBy(request) {
    return isWaitingStatus(request.status) && request.status !== "pending" && Boolean(request.blockedBy && request.blockedBy.length > 0);
  }

  // One line for each reason in the record, because each of them must be solved.
  // withoutDependencies: the caller names the requests it waits for by itself.
  function makeHoldReasonLines(request, withoutDependencies) {
    var lines = [];
    if (!isWaitingStatus(request.status)) {
      return lines;
    }
    var waitsForRequests = Boolean(request.unmetDependencies && request.unmetDependencies.length > 0);
    // The statuses that makeTriageHoldLine explains.
    var statusSaysWhy = request.statusUnrecognized || request.status === "failed" || request.status.indexOf("blocked") === 0;
    if (statusSaysWhy && (request.status !== "blocked" || isHeldByBlockedBy(request) || !waitsForRequests)) {
      lines.push(makeTriageHoldLine(request));
    }
    if (isHeldByBlockedBy(request) && request.status !== "blocked") {
      lines.push(makeTriageBlockedByLine(request));
    }
    if (waitsForRequests && !withoutDependencies) {
      lines.push(makeTriageLabelledText("triage-hold", "Waits for", request.unmetDependencies.join(", ")));
    }
    if (request.assignedTo) {
      lines.push(makeTriageLabelledText("triage-hold", "Kept for", request.assignedTo));
    }
    return lines;
  }

  function appendTriageHoldReason(card, request) {
    makeHoldReasonLines(request).forEach(function (line) { card.appendChild(line); });
  }

  // ---- where the work on a claimed card is ----
  // Each step names the stamps that open it (the work is in this step now) and
  // the stamps that belong to it (it took place). They differ because
  // builder_handback_at and integration_at record the END of a piece of work.

  var triageWorkSteps = [
    { stepName: "Prepare", openedBy: ["claimed_at", "planning_at"], recordedBy: ["claimed_at", "planning_at"] },
    { stepName: "Build", openedBy: ["dispatch_at"], recordedBy: ["dispatch_at", "builder_handback_at"] },
    { stepName: "Merge", openedBy: ["builder_handback_at"], recordedBy: ["integration_at"] },
    {
      stepName: "Review",
      openedBy: ["integration_at", "review_at", "remediation_at", "re_review_at"],
      recordedBy: ["review_at", "remediation_at", "re_review_at"]
    }
  ];

  // stepState: "done" | "now" | "next" | "unrecorded" (passed, but no stamp says
  // it took place). Empty when the record has no stamp at all.
  function triageStepsFor(request) {
    var instantByField = {};
    if (request.claimedAt) {
      instantByField.claimed_at = request.claimedAt;
    }
    (request.phaseBreakdown || []).forEach(function (phase) {
      instantByField[phase.fieldName] = phase.instant;
    });
    function observedField(fieldNames) {
      return fieldNames.filter(function (fieldName) { return instantByField[fieldName]; })[0];
    }

    var currentIndex = -1;
    triageWorkSteps.forEach(function (step, stepIndex) {
      if (observedField(step.openedBy)) {
        currentIndex = stepIndex;
      }
    });
    if (currentIndex === -1) {
      return [];
    }
    return triageWorkSteps.map(function (step, stepIndex) {
      if (stepIndex === currentIndex) {
        return { stepName: step.stepName, stepState: "now", sinceInstant: instantByField[observedField(step.openedBy)] };
      }
      if (stepIndex > currentIndex) {
        return { stepName: step.stepName, stepState: "next" };
      }
      return { stepName: step.stepName, stepState: observedField(step.recordedBy) ? "done" : "unrecorded" };
    });
  }

  function appendTriageSteps(card, request) {
    var steps = triageStepsFor(request);
    if (steps.length === 0) {
      return;
    }
    var stateWords = { done: "done", now: "now", next: "not started", unrecorded: "not recorded" };
    var list = createElement("ol", "triage-steps");
    list.setAttribute("aria-label", "Steps of the work");
    steps.forEach(function (step) {
      var item = createElement("li", "triage-step is-" + step.stepState);
      item.appendChild(createElement("span", "triage-step-name", step.stepName));
      item.appendChild(createElement("span", "triage-step-state", stateWords[step.stepState]));
      if (step.stepState === "now") {
        item.setAttribute("aria-current", "step");
        var sinceNode = makeElapsedDurationNode(step.sinceInstant);
        if (sinceNode) {
          item.appendChild(sinceNode);
        }
      }
      list.appendChild(item);
    });
    card.appendChild(list);
  }
