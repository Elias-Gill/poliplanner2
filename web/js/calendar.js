let fullCalendarPromise = null;

// Lazily load the FullCalendar vendor bundle the first time it is needed. It is
// ~280KB, so keeping it out of the initial page load matters on low-end devices.
function loadFullCalendar() {
    if (typeof FullCalendar !== 'undefined') return Promise.resolve();
    if (fullCalendarPromise) return fullCalendarPromise;

    fullCalendarPromise = new Promise((resolve, reject) => {
        const script = document.createElement('script');
        script.src = '/static/vendor/fullcalendar/index.global.min.js';
        script.async = true;
        script.onload = () => resolve();
        script.onerror = () => {
            fullCalendarPromise = null;
            reject(new Error('No se pudo cargar FullCalendar'));
        };
        document.head.appendChild(script);
    });

    return fullCalendarPromise;
}

document.addEventListener('alpine:init', () => {
    Alpine.data('examScheduleApp', () => ({
        selectedExamId: null,
        calendar: null,
        themeObserver: null,
        highlightTimer: null,
        onViewChangeListener: null,
        onAgendaChangeListener: null,

        init() {
            this.onViewChangeListener = (event) => {
                const detail = event.detail || {};
                if (detail.view !== 'calendario') return;
                this.openCalendar(detail.examId || null);
            };
            window.addEventListener('dashboard:view', this.onViewChangeListener);

            this.onAgendaChangeListener = () => {
                this.refreshAgendaEvents();
            };
            window.addEventListener('agenda-changed', this.onAgendaChangeListener);

            // Covers initial loads and HTMX swaps where the calendar tab is already active.
            this.$nextTick(() => {
                const panel = this.$root.querySelector('[data-dash-panel="calendario"]');
                if (panel && !panel.hasAttribute('hidden')) {
                    this.openCalendar();
                }
            });
        },

        async openCalendar(examId = null) {
            await this.$nextTick();

            try {
                await loadFullCalendar();
            } catch (err) {
                console.error(err);
                return;
            }

            if (!this.calendar) {
                this.initCalendar();
            } else {
                this.calendar.updateSize();
            }

            if (examId && this.calendar) {
                this.selectedExamId = examId;

                const target = this.calendar
                    .getEvents()
                    .find((e) => e.id === String(examId));
                if (target && target.start) {
                    this.calendar.gotoDate(target.start);
                }

                this.applyCalendarEventHighlight(examId);
            }
        },

        showExamInCalendar(examId) {
            this.selectedExamId = examId;
            window.dispatchEvent(
                new CustomEvent('dashboard:show-view', {
                    detail: { view: 'calendario', examId: examId }
                })
            );
        },

        initCalendar() {
            const container = this.$refs.calendarContainer;
            if (!container || typeof FullCalendar === 'undefined') return;

            let events = [];
            try {
                const rawData = this.$refs.eventsData.textContent;
                events = JSON.parse(rawData);
            } catch (e) {
                console.error('Error parseando JSON de exámenes:', e);
            }

            events = events.concat(this.readAgendaEvents());

            let initialDate;
            if (events && events.length > 0) {
                const sorted = [...events].sort(
                    (a, b) => new Date(a.start) - new Date(b.start)
                );
                initialDate = sorted[0].start;
            }

            this.calendar = new FullCalendar.Calendar(container, {
                initialView: 'dayGridMonth',
                initialDate: initialDate,
                locale: 'es',
                eventDisplay: 'block',
                displayEventTime: false,
                headerToolbar: {
                    left: 'prev,next today',
                    center: 'title',
                    right: ''
                },
                height: 'auto',
                events: events,

                eventClassNames: (arg) => {
                    if (String(arg.event.id).startsWith('agenda-')) {
                        return ['fc-agenda-event', `fc-agenda-event-${arg.event.id}`];
                    }
                    return [`fc-exam-event-${arg.event.id}`];
                },

                eventClick: (info) => {
                    const eventId = String(info.event.id);

                    if (eventId.startsWith('agenda-')) {
                        const agendaEventId = eventId.replace('agenda-', '');
                        window.dispatchEvent(
                            new CustomEvent('dashboard:show-view', {
                                detail: {
                                    view: 'horario',
                                    subview: 'agenda',
                                    agendaEventId: agendaEventId
                                }
                            })
                        );
                        window.dispatchEvent(
                            new CustomEvent('agenda-focus', {
                                detail: {
                                    id: agendaEventId,
                                    completed: Boolean(info.event.extendedProps.completed)
                                }
                            })
                        );
                        return;
                    }

                    this.selectedExamId = eventId;
                    window.dispatchEvent(
                        new CustomEvent('dashboard:show-view', {
                            detail: { view: 'examenes', examId: eventId }
                        })
                    );
                    this.applyListHighlight(eventId);
                }
            });

            this.calendar.render();

            requestAnimationFrame(() => {
                if (this.calendar) {
                    this.calendar.updateSize();
                }
            });

            this.themeObserver = new MutationObserver(() => {
                if (this.calendar) {
                    this.calendar.updateSize();
                }
            });
            this.themeObserver.observe(document.documentElement, {
                attributes: true,
                attributeFilter: ['class']
            });
        },

        readAgendaEvents() {
            const script = document.getElementById('agenda-events-data');
            if (!script) return [];

            try {
                return JSON.parse(script.textContent || '[]');
            } catch (e) {
                console.error('Error parseando JSON de agenda:', e);
                return [];
            }
        },

        refreshAgendaEvents() {
            if (!this.calendar) return;

            this.calendar.getEvents().forEach((event) => {
                if (String(event.id).startsWith('agenda-')) {
                    event.remove();
                }
            });

            this.readAgendaEvents().forEach((event) => {
                this.calendar.addEvent(event);
            });
        },

        teardownCalendar() {
            if (this.themeObserver) {
                this.themeObserver.disconnect();
                this.themeObserver = null;
            }
            if (this.calendar) {
                this.calendar.destroy();
                this.calendar = null;
            }
        },

        applyCalendarEventHighlight(id) {
            this.$nextTick(() => {
                document.querySelectorAll('.fc-highlighted-event').forEach((el) => {
                    el.classList.remove('fc-highlighted-event');
                });

                const selector = String(id).startsWith('agenda-')
                    ? `.fc-agenda-event-${id}`
                    : `.fc-exam-event-${id}`;
                const eventEls = document.querySelectorAll(selector);
                eventEls.forEach((el) => {
                    el.classList.add('fc-highlighted-event');
                });
            });
        },

        applyListHighlight(id) {
            this.$nextTick(() => {
                const cardEl = document.getElementById(`exam-card-${id}`);
                if (cardEl) {
                    cardEl.scrollIntoView({ behavior: 'smooth', block: 'center' });
                }

                if (this.highlightTimer) clearTimeout(this.highlightTimer);
                this.highlightTimer = setTimeout(() => {
                    this.selectedExamId = null;
                }, 2500);
            });
        },

        destroy() {
            if (this.highlightTimer) clearTimeout(this.highlightTimer);
            if (this.onViewChangeListener) {
                window.removeEventListener('dashboard:view', this.onViewChangeListener);
                this.onViewChangeListener = null;
            }
            if (this.onAgendaChangeListener) {
                window.removeEventListener('agenda-changed', this.onAgendaChangeListener);
                this.onAgendaChangeListener = null;
            }
            this.teardownCalendar();
        }
    }));
});
