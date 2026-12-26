  // ---- colours of the newer readings --------------------------------------
  // One choice for Triage, Split pane and UR tracks. The values of a set are a
  // block of --view-* variables in board.css, chosen by data-view-colours on the
  // Board panel. Every other view keeps the board's own colours.

  var viewColourSets = [
    { setName: "board", labelText: "Like the board" },
    { setName: "warm-paper", labelText: "Warm paper" },
    { setName: "cool-light", labelText: "Cool light" },
    { setName: "dark-blue", labelText: "Dark blue" }
  ];
  var defaultViewColours = "board";
  var viewColoursStorageKey = "queueKanbanViewColours";

  function readStoredViewColours() {
    var storedName = null;
    try {
      storedName = localStorage.getItem(viewColoursStorageKey);
    } catch (storageError) {
      // Fall through to the default.
    }
    return viewColourSets.some(function (set) { return set.setName === storedName; }) ? storedName : defaultViewColours;
  }

  function applyViewColours(setName) {
    document.getElementById("view-board").dataset.viewColours = setName;
    document.querySelectorAll("[data-view-colours-choice]").forEach(function (choice) {
      choice.value = setName;
    });
  }

  // Each of the three views holds the same control, so it shows only there. It has
  // autocomplete="off", because Back would put an old value into it after this ran.
  document.querySelectorAll("[data-view-colours-choice]").forEach(function (choice) {
    viewColourSets.forEach(function (set) {
      var option = createElement("option", null, set.labelText);
      option.value = set.setName;
      choice.appendChild(option);
    });
    choice.addEventListener("change", function () {
      applyViewColours(choice.value);
      try {
        localStorage.setItem(viewColoursStorageKey, choice.value);
      } catch (storageError) {
        // Only the memory is lost. The colours already changed.
      }
    });
  });
  // Before the first applyView, so a view never shows in other colours first.
  applyViewColours(readStoredViewColours());
