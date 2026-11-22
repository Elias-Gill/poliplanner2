(function () {
  var key = "poliplanner_schedule_welcome_v1";
  var overlay = document.getElementById("schedule-welcome");
  if (!overlay) return;

  var dismissed = false;
  try {
    dismissed = localStorage.getItem(key) === "1";
  } catch (e) {
    dismissed = false;
  }

  if (dismissed) return;

  var scroller = document.querySelector(".app-scroll");
  var previousBodyOverflow = document.body.style.overflow;
  var previousScrollerOverflow = scroller ? scroller.style.overflow : "";

  overlay.hidden = false;
  document.body.style.overflow = "hidden";
  if (scroller) scroller.style.overflow = "hidden";

  function close() {
    if (overlay.hidden) return;
    overlay.hidden = true;
    document.body.style.overflow = previousBodyOverflow;
    if (scroller) scroller.style.overflow = previousScrollerOverflow;
    try {
      localStorage.setItem(key, "1");
    } catch (e) {
      /* ignore storage errors */
    }
  }

  overlay
    .querySelectorAll("[data-schedule-welcome-dismiss]")
    .forEach(function (button) {
      button.addEventListener("click", close);
    });

  var backdrop = overlay.querySelector("[data-schedule-welcome-backdrop]");
  if (backdrop) backdrop.addEventListener("click", close);

  document.addEventListener("keydown", function (event) {
    if (event.key === "Escape") close();
  });
})();
