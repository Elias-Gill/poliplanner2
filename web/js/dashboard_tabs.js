(function () {
  "use strict";

  var currentView = "horario";
  var currentSubView = "clases";

  function applyView(view, examId, subview) {
    currentView = view;

    document.querySelectorAll("[data-dash-view]").forEach(function (button) {
      var active = button.dataset.dashView === view;
      button.setAttribute("aria-pressed", String(active));
      button.classList.toggle("dash-tab-active", active);
    });

    document.querySelectorAll("[data-dash-panel]").forEach(function (panel) {
      var views = panel.dataset.dashPanel.split(/\s+/);
      panel.toggleAttribute("hidden", views.indexOf(view) === -1);
    });

    applySubView(subview || currentSubView);

    window.dispatchEvent(
      new CustomEvent("dashboard:view", {
        detail: {
          view: view,
          examId: examId || null,
          subview: subview || null,
        },
      })
    );
  }

  function applySubView(view) {
    currentSubView = view;

    document.querySelectorAll("[data-dash-subview]").forEach(function (button) {
      var active = button.dataset.dashSubview === view;
      button.setAttribute("aria-pressed", String(active));
      button.classList.toggle("dash-subtab-active", active);
    });

    document.querySelectorAll("[data-dash-subpanel]").forEach(function (panel) {
      var views = panel.dataset.dashSubpanel.split(/\s+/);
      panel.toggleAttribute("hidden", views.indexOf(view) === -1);
    });

    document.querySelectorAll("[data-dash-subonly]").forEach(function (element) {
      element.toggleAttribute("hidden", element.dataset.dashSubonly !== view);
    });
  }

  function removeDuplicateContent() {
    var nodes = document.querySelectorAll("#dashboard-content");
    while (nodes.length > 1) {
      nodes[0].remove();
      nodes = document.querySelectorAll("#dashboard-content");
    }
  }

  document.addEventListener("click", function (event) {
    var subButton = event.target.closest("[data-dash-subview]");
    if (subButton) {
      applySubView(subButton.dataset.dashSubview);
      return;
    }

    var button = event.target.closest("[data-dash-view]");
    if (!button) return;
    applyView(button.dataset.dashView);
  });

  document.addEventListener("htmx:beforeSwap", function (event) {
    if (!event.detail || !event.detail.target) return;
    if (event.detail.target.id !== "dashboard-content") return;
    event.detail.swapStyle = "outerHTML";
    event.detail.swapOverride = "outerHTML";
  });

  document.addEventListener("htmx:afterSwap", function (event) {
    if (!event.detail || !event.detail.target) return;
    if (event.detail.target.id !== "dashboard-content") return;
    removeDuplicateContent();
    applyView(currentView);
  });

  window.addEventListener("dashboard:show-view", function (event) {
    var detail = event.detail || {};
    if (!detail.view) return;
    applyView(detail.view, detail.examId, detail.subview);
  });

  applyView(currentView);
})();
