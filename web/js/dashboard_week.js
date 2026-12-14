/**
 * Dashboard weekly schedule.
 *
 * Highlights the current weekday in the weekly schedule.
 * Supports HTMX swaps.
 */
(function () {
    if (window.__dashWeekInit) return;
    window.__dashWeekInit = true;

    function markToday() {
        const today = new Date();
        const todayIndex = (today.getDay() + 6) % 7;

        document.querySelectorAll("[data-week-day]").forEach((el) => {
            el.toggleAttribute(
                "data-today",
                Number(el.dataset.weekDay) === todayIndex
            );
        });
    }

    markToday();

    document.addEventListener("htmx:afterSettle", markToday);
})();
