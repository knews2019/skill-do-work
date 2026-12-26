  // ---- filtering ------------------------------------------------------------
  // Pure client-side: the data island already carries status, domain, UR id,
  // titles and resolved citation ids, so every view filters the same records.

  function hasActiveFilters() {
    return (
      filterState.searchText !== "" ||
      filterState.domain !== "" ||
      filterState.status !== ""
    );
  }

  // doneWindow is a Testing-view filter, so it must not change empty-state
  // decisions in Columns, Calendar, or By UR after the user switches views.
  // It still counts for the visible Clear button while Testing is on screen.
  // route is the same kind of filter for the Triage reading, splitStatus and
  // splitUserRequest are for the Split pane reading, trackScope is for UR tracks.
  function hasActiveVisibleFilters() {
    return (
      hasActiveFilters() ||
      (viewState.view === "testing" && filterState.doneWindow !== "") ||
      (viewState.view === "board" && viewState.lens === "triage" && filterState.route !== "") ||
      (viewState.view === "board" && viewState.lens === "split-pane" &&
        (filterState.splitStatus !== "" || filterState.splitUserRequest !== "")) ||
      (viewState.view === "board" && viewState.lens === "ur-tracks" && filterState.trackScope !== "")
    );
  }

  // The producer resolves body/frontmatter mentions once. Here only a whole
  // canonical id or a unique short compound alias matches that eager set.
  var ticketIdBySearchText = Object.create(null);
  Object.keys(requestsById).concat(Object.keys(userRequestsById)).forEach(function (ticketId) {
    ticketIdBySearchText[ticketId.toLowerCase()] = ticketId;
  });

  function citationMatchedTicketId(record, searchNeedle) {
    if (!searchNeedle || !record.citedTicketIds || record.citedTicketIds.length === 0) {
      return "";
    }
    // Preserve exact-record precedence over segment aliases, including suffix
    // letters, while the filter's input is case-insensitive.
    var resolvedMention = resolveTicketMention(ticketIdBySearchText[searchNeedle.toLowerCase()] || searchNeedle);
    var resolvedNeedle = resolvedMention ? resolvedMention.id.toLowerCase() : searchNeedle.toLowerCase();
    return record.citedTicketIds.find(function (ticketId) {
      return ticketId.toLowerCase() === resolvedNeedle;
    }) || "";
  }

  // fieldsOnly is used by match markers: a title/id/parent hit needs no reason.
  function searchMatchesRequest(request, requestId, searchNeedle, fieldsOnly) {
    if (requestId.toLowerCase().indexOf(searchNeedle) !== -1) {
      return true;
    }
    if (request.title && request.title.toLowerCase().indexOf(searchNeedle) !== -1) {
      return true;
    }
    if (request.userRequestId && request.userRequestId.toLowerCase().indexOf(searchNeedle) !== -1) {
      return true;
    }
    return !fieldsOnly && citationMatchedTicketId(request, searchNeedle) !== "";
  }

  function searchMatchesUserRequest(userRequest, userRequestId, searchNeedle, fieldsOnly) {
    if (userRequestId.toLowerCase().indexOf(searchNeedle) !== -1) {
      return true;
    }
    return Boolean(userRequest.title && userRequest.title.toLowerCase().indexOf(searchNeedle) !== -1) ||
      (!fieldsOnly && citationMatchedTicketId(userRequest, searchNeedle) !== "");
  }

  // options.skipSearch: the by-UR lens sets it when the search already matched
  // the UR header — every card in a matched group stays visible (domain/status
  // still apply).
  function requestMatchesFilters(requestId, options) {
    var request = requestsById[requestId];
    if (!request) {
      // Ids outside the current tree carry no fields to filter on — hide them
      // whenever any filter is set, show them otherwise.
      return !hasActiveFilters();
    }
    if (filterState.domain !== "" && request.domain !== filterState.domain) {
      return false;
    }
    if (filterState.status !== "" && request.status !== filterState.status) {
      return false;
    }
    if (filterState.searchText !== "" && !(options && options.skipSearch)) {
      return searchMatchesRequest(request, requestId, filterState.searchText);
    }
    return true;
  }

  // The by-UR lens's Active scope. "Active" is deliberately wider than "holds a
  // non-terminal REQ": on a fully-shipped queue every REQ is terminal, so the
  // narrow rule was unsatisfiable and the lens went blank while the Columns lens
  // showed those same REQs under RECENTLY DONE. A UR therefore also counts as
  // active when one of its REQs completed inside the current window.
  //
  // recentlyDoneIdSet is passed in rather than derived here: the caller builds it
  // once per render from the shared recentlyDoneIds(), which both keeps this off
  // the calendar-rescan path and guarantees the two lenses can never disagree
  // about what "recent" means.
  function userRequestHasOpenOrRecentWork(userRequest, recentlyDoneIdSet) {
    return (userRequest.requestIds || []).some(function (requestId) {
      if (recentlyDoneIdSet[requestId]) {
        return true;
      }
      var request = requestsById[requestId];
      return request && !isTerminalResolvedStatus(request.status);
    });
  }

  // Reads the selected RECENTLY DONE chip back as prose for the lens's empty and
  // hidden-count copy, so those lines track the chip instead of baking in a span.
  // Days only from 7d up, matching how the chips themselves are labelled.
  function recentWindowPhrase(windowHours) {
    if (windowHours >= 168 && windowHours % 24 === 0) {
      var windowDays = windowHours / 24;
      return "the last " + windowDays + " day" + (windowDays === 1 ? "" : "s");
    }
    return "the last " + windowHours + " hour" + (windowHours === 1 ? "" : "s");
  }

  function userRequestLensEmptyText(
    filtersActive,
    hiddenResolvedCount,
    hiddenResolvedFilterMatchCount,
    windowPhrase
  ) {
    if (hiddenResolvedFilterMatchCount > 0) {
      return (
        "No Active user requests match the current filters — switch URs to All to see " +
        hiddenResolvedFilterMatchCount +
        " resolved match" +
        (hiddenResolvedFilterMatchCount === 1 ? "." : "es.")
      );
    }
    if (filtersActive) {
      return "No user requests match the current filters.";
    }
    if (hiddenResolvedCount > 0) {
      return (
        "No user requests with open work or activity in " +
        windowPhrase +
        " — widen the RECENTLY DONE window, or switch URs to All to browse the archive."
      );
    }
    return "No user requests in this tree yet.";
  }

  function populateFilterSelects() {
    var domainSet = {};
    var statusSet = {};
    Object.keys(requestsById).forEach(function (requestId) {
      var request = requestsById[requestId];
      if (request.domain) {
        domainSet[request.domain] = true;
      }
      if (request.status) {
        statusSet[request.status] = true;
      }
    });
    fillSelectOptions(document.getElementById("filter-domain"), Object.keys(domainSet).sort());
    fillSelectOptions(document.getElementById("filter-status"), Object.keys(statusSet).sort());
  }

  function fillSelectOptions(selectNode, values) {
    values.forEach(function (value) {
      var option = document.createElement("option");
      option.value = value;
      option.textContent = value;
      selectNode.appendChild(option);
    });
  }

  // A filter change re-renders whatever is on screen; the other views are
  // marked stale so they re-render with the new filters when switched to.
  function onFiltersChanged() {
    document.getElementById("filter-clear").hidden = !hasActiveVisibleFilters();
    // Columns have no renderedOnce guard (they render at boot), so refresh
    // them unconditionally; the lazily-rendered views refresh if visible and
    // go stale otherwise, re-rendering on their next activation.
    renderColumns();
    redrawActiveReading();
    renderedOnce.calendar = false;
    // Timeline filters, unlike Durations: a Gantt narrowed to one domain is a
    // straightforward question about a queue, where a durations distribution
    // narrowed the same way is a different statistic wearing the same axes.
    renderedOnce.timeline = false;
    renderedOnce.activity = false;
    renderedOnce.testing = false;
    if (viewState.view === "calendar") {
      renderCalendar();
      renderedOnce.calendar = true;
    } else if (viewState.view === "timeline") {
      renderTimelineView();
      renderedOnce.timeline = true;
    } else if (viewState.view === "activity") {
      renderActivity();
      renderedOnce.activity = true;
    } else if (viewState.view === "testing") {
      renderTestingView();
      renderedOnce.testing = true;
    }
  }
