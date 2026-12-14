/**
 * Context and notifications.
 *
 * Generates notifications for upcoming exams and agenda events.
 * Updates the notification counter and empty state.
 * Supports HTMX swaps.
 */
(function () {
	if (window.__dashContextInit) return;
	window.__dashContextInit = true;

	function dateISO(date) {
		return (
			date.getFullYear() +
			'-' +
			String(date.getMonth() + 1).padStart(2, '0') +
			'-' +
			String(date.getDate()).padStart(2, '0')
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

function addNotifyRow(container, modifier, type, name, date) {
	const row = document.createElement('div');
	row.className = 'flex items-center gap-3 py-2.5 min-w-0';

	// Fecha.
	const dateEl = document.createElement('div');
	dateEl.className = 'flex flex-col items-center justify-center shrink-0 w-9';

	const [day, month] = (date || '').split('/');

	const dayEl = document.createElement('span');
	dayEl.className =
		'text-lg font-semibold leading-none tabular-nums text-[var(--app-text)]';
	dayEl.textContent = day || '--';

	const months = [
		'ENE', 'FEB', 'MAR', 'ABR', 'MAY', 'JUN',
		'JUL', 'AGO', 'SEP', 'OCT', 'NOV', 'DIC',
	];

	const monthEl = document.createElement('span');
	monthEl.className =
		'mt-1 text-[8px] font-semibold tracking-wide text-[var(--app-text-muted)]';
	monthEl.textContent = months[Number(month) - 1] || '';

	dateEl.append(dayEl, monthEl);

	// Contenido.
	const content = document.createElement('div');
	content.className = 'flex-1 min-w-0';

	const typeEl = document.createElement('span');
	typeEl.className = 'block text-[10px] font-semibold leading-none mb-1';

	const typeColors = {
		exam: 'text-amber-700 dark:text-amber-400',
		event: 'text-teal-700 dark:text-teal-400',
		overdue: 'text-[var(--app-text-muted)]',
	};

	typeEl.classList.add(...typeColors[modifier].split(' '));
	typeEl.textContent = type;

	const nameEl = document.createElement('span');
	nameEl.className =
		'block truncate text-xs leading-tight text-[var(--app-text)]';

	if (modifier === 'overdue') {
		nameEl.classList.add('text-[var(--app-text-muted)]');
	}

	nameEl.textContent = name;

	content.append(typeEl, nameEl);
	row.append(dateEl, content);
	container.append(row);
}

	function renderContext() {
		const todayStr = todayISO();
		const examLimitStr = cutoffISO(4);
		const taskLimitStr = cutoffISO(3);
		const taskFromStr = cutoffISO(-3);

		const exams = Array.from(document.querySelectorAll('[data-exam-iso]'))
			.map((el) => ({
				iso: el.dataset.examIso,
				date: el.dataset.examDate,
				course: el.dataset.examCourse || '',
			}))
			.filter((e) => {
				if (!e.iso) return false;

				const day = e.iso.slice(0, 10);
				return day >= todayStr && day <= examLimitStr;
			})
			.sort((a, b) => (a.iso < b.iso ? -1 : 1));

		const tasks = Array.from(document.querySelectorAll('#agenda-list li[data-iso]'))
			.map((el) => ({
				iso: el.dataset.iso,
				date: el.dataset.dateDisplay,
				title: el.dataset.title,
			}))
			.filter((t) => t.iso && t.iso >= taskFromStr && t.iso <= taskLimitStr);

		const items = [];

		exams.forEach((exam) => {
			const fallback = exam.iso.slice(0, 10).split('-').reverse().join('/');

			items.push({
				iso: exam.iso.slice(0, 10),
				modifier: 'exam',
				name: exam.course || 'Examen',
				date: (exam.date || fallback).split(' - ')[0],
			});
		});

		tasks.forEach((task) => {
			items.push({
				iso: task.iso,
				modifier: task.iso < todayStr ? 'overdue' : 'event',
				name: task.title || 'Evento',
				date: task.date || task.iso,
			});
		});

		items.sort((a, b) => {
			const aOverdue = a.iso < todayStr;
			const bOverdue = b.iso < todayStr;

			if (aOverdue !== bOverdue) return aOverdue ? 1 : -1;

			return a.iso < b.iso ? -1 : 1;
		});

		const list = document.querySelector('[data-context-list]');

		if (list) {
			list.replaceChildren();

			items.forEach((item) => {
				addNotifyRow(
					list,
					item.modifier,
					item.modifier === 'exam' ? 'Examen' : item.modifier === 'overdue' ? 'Vencido' : 'Evento',
					item.name,
					item.date,
				);
			});
		}

		const visible = items.length;

		const empty = document.querySelector('[data-context-empty]');
		if (empty) empty.hidden = visible > 0;

		const badge = document.querySelector('[data-notify-count]');

		if (badge) {
			badge.textContent = visible > 0 ? String(visible) : '';
			badge.hidden = visible === 0;
		}
	}

	renderContext();

	document.addEventListener('htmx:afterSettle', renderContext);
})();
