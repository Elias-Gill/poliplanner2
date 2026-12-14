/**
 * Dashboard course colors.
 *
 * Assigns deterministic colors to courses in the schedule and class entries.
 * Supports light/dark themes and HTMX swaps.
 */
(function () {
    if (window.__dashColorsInit) return;
    window.__dashColorsInit = true;

    const colors = [
        { headerBg: "#fecdd3", text: "#9f1239", border: "#fb7185" },
        { headerBg: "#fed7aa", text: "#9a3412", border: "#fb923c" },
        { headerBg: "#fde68a", text: "#854d0e", border: "#fbbf24" },
        { headerBg: "#d9f99d", text: "#3f6212", border: "#a3e635" },
        { headerBg: "#a7f3d0", text: "#065f46", border: "#34d399" },
        { headerBg: "#99f6e4", text: "#115e59", border: "#2dd4bf" },
        { headerBg: "#a5f3fc", text: "#155e75", border: "#22d3ee" },
        { headerBg: "#bae6fd", text: "#075985", border: "#38bdf8" },
        { headerBg: "#bfdbfe", text: "#1e40af", border: "#60a5fa" },
        { headerBg: "#c7d2fe", text: "#3730a3", border: "#818cf8" },
        { headerBg: "#ddd6fe", text: "#5b21b6", border: "#a78bfa" },
        { headerBg: "#f5d0fe", text: "#86198f", border: "#e879f9" },
    ];

    const colorsDark = [
        { headerBg: "#4c0519", text: "#fecdd3", border: "#be123c" },
        { headerBg: "#431407", text: "#fed7aa", border: "#c2410c" },
        { headerBg: "#451a03", text: "#fde68a", border: "#b45309" },
        { headerBg: "#1a2e05", text: "#d9f99d", border: "#4d7c0f" },
        { headerBg: "#022c22", text: "#a7f3d0", border: "#059669" },
        { headerBg: "#042f2e", text: "#99f6e4", border: "#0d9488" },
        { headerBg: "#083344", text: "#a5f3fc", border: "#0891b2" },
        { headerBg: "#082f49", text: "#bae6fd", border: "#0284c7" },
        { headerBg: "#172554", text: "#bfdbfe", border: "#2563eb" },
        { headerBg: "#1e1b4b", text: "#c7d2fe", border: "#4f46e5" },
        { headerBg: "#2e1065", text: "#ddd6fe", border: "#7c3aed" },
        { headerBg: "#4a044e", text: "#f5d0fe", border: "#c026d3" },
    ];

    function pickColor(course, isDark) {
        let hash = 0;

        for (let i = 0; i < course.length; i++) {
            hash = course.charCodeAt(i) + ((hash << 5) - hash);
        }

        const idx = Math.abs(hash) % colors.length;
        return isDark ? colorsDark[idx] : colors[idx];
    }

    function applyColors() {
        const isDark = document.documentElement.classList.contains("dark");

        document.querySelectorAll("[data-course]").forEach((el) => {
            const course = el.dataset.course;
            if (!course) return;

            const c = pickColor(course, isDark);

            el.style.setProperty("--course-bg", c.headerBg);
            el.style.setProperty("--course-text", c.text);
            el.style.setProperty("--course-border", c.border);
        });

        document.querySelectorAll(".class-entry").forEach((el) => {
            const course = el.dataset.course;
            if (!course) return;

            const c = pickColor(course, isDark);
            const headerEl = el.querySelector(".class-header");

            el.style.borderColor = c.border;

            if (headerEl) {
                headerEl.style.backgroundColor = c.headerBg;
                headerEl.style.color = c.text;
            }
        });
    }

    applyColors();

    new MutationObserver(applyColors).observe(document.documentElement, {
        attributes: true,
        attributeFilter: ["class"],
    });

    document.addEventListener("htmx:afterSettle", applyColors);
})();
