/**
 * Dashboard global behaviors.
 *
 * Loaded once. Keeps a single MutationObserver and a single htmx listener so the
 * schedule colors and context strip survive HTMX swaps without stacking
 * observers on every swap.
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

    function dateISO(date) {
        return (
            date.getFullYear() +
            "-" +
            String(date.getMonth() + 1).padStart(2, "0") +
            "-" +
            String(date.getDate()).padStart(2, "0")
        );
    }

    function todayISO() {
        return dateISO(new Date());
    }

    function cutoffISO(days) {
        const date = new Date();
        date.setDate(date.getDate() + days);
        return dateISO(date);
    }

    function markToday() {
        const today = new Date();
        const todayIndex = (today.getDay() + 6) % 7;

        document.querySelectorAll("[data-week-day]").forEach((el) => {
            el.classList.toggle(
                "week-day-today",
                Number(el.dataset.weekDay) === todayIndex
            );
        });
    }

    function addNotifyRow(container, modifier, type, name, date) {
        const row = document.createElement("div");
        row.className = "notify-row notify-row--" + modifier;

        const typeEl = document.createElement("span");
        typeEl.className = "notify-row-type";
        typeEl.textContent = type;

        const nameEl = document.createElement("span");
        nameEl.className = "notify-row-name";
        nameEl.textContent = name;

        const dateEl = document.createElement("span");
        dateEl.className = "notify-row-date";
        dateEl.textContent = date || "";

        const metaEl = document.createElement("span");
        metaEl.className = "notify-row-meta";
        metaEl.append(typeEl, dateEl);

        row.append(nameEl, metaEl);
        container.append(row);
    }

    function renderContext() {
        const todayStr = todayISO();
        const examLimitStr = cutoffISO(4);
        const taskLimitStr = cutoffISO(3);
        const taskFromStr = cutoffISO(-3);
        const exams = Array.from(
            document.querySelectorAll("[data-exam-iso]")
        )
            .map((el) => ({
                iso: el.dataset.examIso,
                date: el.dataset.examDate,
                course: el.dataset.examCourse || "",
            }))
            .filter((e) => {
                if (!e.iso) return false;
                const day = e.iso.slice(0, 10);
                return day >= todayStr && day <= examLimitStr;
            })
            .sort((a, b) => (a.iso < b.iso ? -1 : 1));

        const tasks = Array.from(
            document.querySelectorAll("#agenda-list li[data-iso]")
        )
            .map((el) => ({
                iso: el.dataset.iso,
                date: el.dataset.dateDisplay,
                title: el.dataset.title,
            }))
            .filter(
                (t) =>
                    t.iso && t.iso >= taskFromStr && t.iso <= taskLimitStr
            );

        const items = [];
        exams.forEach((exam) => {
            const fallback = exam.iso
                .slice(0, 10)
                .split("-")
                .reverse()
                .join("/");
            items.push({
                iso: exam.iso.slice(0, 10),
                modifier: "exam",
                name: exam.course || "Examen",
                date: (exam.date || fallback).split(" - ")[0],
            });
        });
        tasks.forEach((task) => {
            items.push({
                iso: task.iso,
                modifier: task.iso < todayStr ? "overdue" : "event",
                name: task.title || "Evento",
                date: task.date || task.iso,
            });
        });
        items.sort((a, b) => {
            const aOverdue = a.iso < todayStr;
            const bOverdue = b.iso < todayStr;
            if (aOverdue !== bOverdue) return aOverdue ? 1 : -1;
            return a.iso < b.iso ? -1 : 1;
        });

        const list = document.querySelector("[data-context-list]");
        if (list) {
            list.replaceChildren();
            items.forEach((item) => {
                addNotifyRow(
                    list,
                    item.modifier,
                    item.modifier === "exam"
                        ? "Examen"
                        : item.modifier === "overdue"
                          ? "Vencido"
                          : "Evento",
                    item.name,
                    item.date
                );
            });
        }

        const visible = items.length;

        const empty = document.querySelector("[data-context-empty]");
        if (empty) empty.hidden = visible > 0;

        const badge = document.querySelector("[data-notify-count]");
        if (badge) {
            badge.textContent = visible > 0 ? String(visible) : "";
            badge.hidden = visible === 0;
        }
    }

    function refresh() {
        applyColors();
        markToday();
        renderContext();
    }

    refresh();

    new MutationObserver(applyColors).observe(document.documentElement, {
        attributes: true,
        attributeFilter: ["class"],
    });

    document.addEventListener("htmx:afterSettle", refresh);
})();
