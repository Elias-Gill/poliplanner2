package dashboard

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	utils "github.com/elias-gill/poliplanner2/internal/http"
	"github.com/elias-gill/poliplanner2/internal/http/cookie"
	agendaModel "github.com/elias-gill/poliplanner2/internal/model/agenda"
	excelModel "github.com/elias-gill/poliplanner2/internal/model/excel"
	scheduleModel "github.com/elias-gill/poliplanner2/internal/model/schedule"
	"github.com/elias-gill/poliplanner2/internal/model/user"
	render "github.com/elias-gill/poliplanner2/internal/render/html"
	"github.com/elias-gill/poliplanner2/internal/service/academic"
	agendaSrv "github.com/elias-gill/poliplanner2/internal/service/agenda"
	excelSrv "github.com/elias-gill/poliplanner2/internal/service/excel"
	"github.com/elias-gill/poliplanner2/internal/service/schedule"
	"github.com/go-chi/chi/v5"
)

// Handler handles HTTP requests related to the student dashboard.
type Handler struct {
	tmpl            *render.HTMLRenderer
	scheduleService *schedule.ScheduleService
	agendaService   *agendaSrv.AgendaService
	planService     *academic.CourseService
	excelService    *excelSrv.ExcelService
	secureHTTP      bool
}

// NewHandler constructs a new Handler instance.
func NewHandler(
	scheduleService *schedule.ScheduleService,
	agendaService *agendaSrv.AgendaService,
	planService *academic.CourseService,
	excelService *excelSrv.ExcelService,
	secureHTTP bool,
) *Handler {
	tmpl := render.New()
	tmpl.MustRegister("index", render.Options{
		Files: []string{
			"pages/dashboard/index.html",
			"pages/dashboard/fragments/schedule_content.html",
			"pages/dashboard/fragments/schedule_week.html",
			"pages/dashboard/fragments/schedule_labs.html",
			"pages/dashboard/fragments/schedule_tasks.html",
			"pages/dashboard/fragments/agenda_list.html",
			"pages/dashboard/fragments/schedule_calendar.html",
			"pages/dashboard/fragments/schedule_exams.html",
			"pages/dashboard/fragments/schedule_sections.html",
		},
	})

	return &Handler{
		tmpl:            tmpl,
		scheduleService: scheduleService,
		agendaService:   agendaService,
		planService:     planService,
		excelService:    excelService,
		secureHTTP:      secureHTTP,
	}
}

// Route sets up the HTTP router for the dashboard endpoints.
func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.dashboard)
	r.Get("/{id}", h.dashboardSchedule)

	r.Post("/{id}/agenda", h.saveAgendaEvent)
	r.Post("/{id}/agenda/{eventID}/toggle", h.toggleAgendaEvent)
	r.Post("/{id}/agenda/{eventID}/delete", h.deleteAgendaEvent)

	return r
}

// dashboardPageData carries all the data required to render the main dashboard view.
type dashboardPageData struct {
	Schedules     []scheduleModel.ScheduleSummaryView
	SelectedID    int64
	ActiveContent *dashboardContentData

	// Latest successfully parsed Excel sources, for the transparency notice.
	ScheduleVersion *excelModel.SheetVersion
	LabVersion      *excelModel.SheetVersion
}

// dashboardContentData combines the active schedule with its agenda events.
type dashboardContentData struct {
	*scheduleModel.StudentScheduleView
	Agenda agendaModel.PanelView
}

// dashboard renders the main dashboard page or partials if requested via HTMX query parameter.
func (h *Handler) dashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	ctx := r.Context()
	userID := utils.MustExtractUserID(r)

	// Handle HTMX partial requests sent via query parameter (?id=123)
	if idQuery := r.URL.Query().Get("id"); idQuery != "" && r.Header.Get("HX-Request") == "true" {
		scheduleID, err := strconv.ParseInt(idQuery, 10, 64)
		if err != nil {
			render.Redirect(w, r, "/404")
			return
		}

		content, err := h.loadContent(ctx, userID, scheduleModel.ScheduleID(scheduleID))
		if err != nil {
			h.handleOverviewError(w, r, err)
			return
		}

		cookie.SetLatestScheduleCookie(w, scheduleModel.ScheduleID(scheduleID), h.secureHTTP)

		err = h.tmpl.Render(w, r, http.StatusOK, "index", "fragments/schedule_content", content)
		if err != nil {
			slog.Error("Failed to render HTMX schedule partial", "scheduleID", scheduleID, "error", err)
		}
		return
	}

	// Full page initial load
	userSchedules, err := h.scheduleService.ListUserSchedules(ctx, userID)
	if err != nil {
		slog.Error("Failed to fetch user schedules", "userID", userID, "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	data := dashboardPageData{
		Schedules: userSchedules,
	}

	// Transparency notice: last successfully parsed Excel source per type.
	if scheduleVersion, err := h.excelService.LatestVersion(ctx, excelModel.SourceTypeSchedule); err != nil {
		slog.Error("Failed to fetch latest schedule excel version", "error", err)
	} else {
		data.ScheduleVersion = scheduleVersion
	}

	if labVersion, err := h.excelService.LatestVersion(ctx, excelModel.SourceTypeLab); err != nil {
		slog.Error("Failed to fetch latest lab excel version", "error", err)
	} else {
		data.LabVersion = labVersion
	}

	if len(userSchedules) > 0 {
		// 1. Try to get default schedule ID from cookie fallback
		selectedID := userSchedules[0].ID
		if cookieID, ok := cookie.GetLatestScheduleCookie(r); ok {
			for _, s := range userSchedules {
				if s.ID == cookieID {
					selectedID = cookieID
					break
				}
			}
		}

		data.SelectedID = int64(selectedID)

		// 2. Load active schedule overview and its agenda
		content, err := h.loadContent(ctx, userID, selectedID)
		if err != nil {
			h.handleOverviewError(w, r, err)
			return
		}

		data.ActiveContent = content
	}

	err = h.tmpl.Render(w, r, http.StatusOK, "index", "", data)
	if err != nil {
		slog.Error("Failed to render dashboard page", "userID", userID, "error", err)
	}
}

// dashboardSchedule fetches and renders a specific schedule view fragment for HTMX requests.
func (h *Handler) dashboardSchedule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	userID := utils.MustExtractUserID(r)

	scheduleID, ok := parseScheduleID(w, r)
	if !ok {
		return
	}

	content, err := h.loadContent(ctx, userID, scheduleID)
	if err != nil {
		h.handleOverviewError(w, r, err)
		return
	}

	cookie.SetLatestScheduleCookie(w, scheduleID, h.secureHTTP)

	err = h.tmpl.Render(w, r, http.StatusOK, "index", "fragments/schedule_content", content)
	if err != nil {
		slog.Error("Failed to render schedule partial fragment", "scheduleID", scheduleID, "error", err)
	}
}

func (h *Handler) loadContent(ctx context.Context, userID user.UserID, scheduleID scheduleModel.ScheduleID) (*dashboardContentData, error) {
	details, err := h.scheduleService.GetScheduleOverview(ctx, userID, scheduleID)
	if err != nil {
		return nil, err
	}

	panel, err := h.agendaService.List(ctx, userID, scheduleID)
	if err != nil {
		return nil, err
	}

	return &dashboardContentData{
		StudentScheduleView: details,
		Agenda:              panel,
	}, nil
}

func (h *Handler) saveAgendaEvent(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	scheduleID, ok := parseScheduleID(w, r)
	if !ok {
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}

	title := r.FormValue("title")
	description := r.FormValue("description")
	date := r.FormValue("event_date")

	eventIDValue := r.FormValue("event_id")
	if eventIDValue != "" && eventIDValue != "0" {
		eventID, err := strconv.ParseInt(eventIDValue, 10, 64)
		if err != nil || eventID <= 0 {
			render.Redirect(w, r, "/404")
			return
		}

		err = h.agendaService.Update(
			r.Context(),
			userID,
			scheduleID,
			agendaModel.EventID(eventID),
			title,
			description,
			date,
		)
		if err != nil {
			h.handleAgendaMutationError(w, r, userID, scheduleID, err)
			return
		}

		h.renderAgendaList(w, r, userID, scheduleID, "")
		return
	}

	err := h.agendaService.Create(r.Context(), userID, scheduleID, title, description, date)
	if err != nil {
		h.handleAgendaMutationError(w, r, userID, scheduleID, err)
		return
	}

	h.renderAgendaList(w, r, userID, scheduleID, "")
}

func (h *Handler) toggleAgendaEvent(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	scheduleID, ok := parseScheduleID(w, r)
	if !ok {
		return
	}

	eventID, ok := parseEventID(w, r)
	if !ok {
		return
	}

	completed := r.FormValue("completed") == "true"
	err := h.agendaService.SetCompleted(r.Context(), userID, scheduleID, eventID, completed)
	if err != nil {
		h.handleAgendaMutationError(w, r, userID, scheduleID, err)
		return
	}

	h.renderAgendaList(w, r, userID, scheduleID, "")
}

func (h *Handler) deleteAgendaEvent(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	scheduleID, ok := parseScheduleID(w, r)
	if !ok {
		return
	}

	eventID, ok := parseEventID(w, r)
	if !ok {
		return
	}

	err := h.agendaService.Delete(r.Context(), userID, scheduleID, eventID)
	if err != nil {
		h.handleAgendaMutationError(w, r, userID, scheduleID, err)
		return
	}

	h.renderAgendaList(w, r, userID, scheduleID, "")
}

func (h *Handler) renderAgendaList(w http.ResponseWriter, r *http.Request, userID user.UserID, scheduleID scheduleModel.ScheduleID, errorMessage string) {
	panel, err := h.agendaService.List(r.Context(), userID, scheduleID)
	if err != nil {
		h.handleOverviewError(w, r, err)
		return
	}

	panel.Error = errorMessage
	if errorMessage == "" {
		w.Header().Set("HX-Trigger-After-Swap", "agenda-changed")
	}

	w.Header().Set("Cache-Control", "no-store")
	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "fragments/agenda_list", panel); err != nil {
		slog.Error("Failed to render agenda list", "scheduleID", scheduleID, "error", err)
	}
}

func (h *Handler) handleAgendaMutationError(w http.ResponseWriter, r *http.Request, userID user.UserID, scheduleID scheduleModel.ScheduleID, err error) {
	switch {
	case errors.Is(err, agendaModel.ErrInvalidTitle):
		h.renderAgendaList(w, r, userID, scheduleID, "El título es obligatorio.")
	case errors.Is(err, agendaModel.ErrInvalidDate):
		h.renderAgendaList(w, r, userID, scheduleID, "La fecha es obligatoria y debe ser válida.")
	case errors.Is(err, agendaSrv.ErrNotFound):
		render.Redirect(w, r, "/404")
	case errors.Is(err, agendaSrv.ErrPermissionDenied):
		render.Redirect(w, r, "/permission_denied")
	default:
		slog.Error("Agenda mutation failed", "scheduleID", scheduleID, "error", err)
		render.Redirect(w, r, "/500")
	}
}

// handleOverviewError logs errors and triggers appropriate HTMX redirects.
func (h *Handler) handleOverviewError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, schedule.ErrNotFound), errors.Is(err, agendaSrv.ErrNotFound):
		render.Redirect(w, r, "/404")

	case errors.Is(err, schedule.ErrPermissionDenied), errors.Is(err, agendaSrv.ErrPermissionDenied):
		render.Redirect(w, r, "/permission_denied")

	default:
		render.Redirect(w, r, "/500")
	}
}

func parseScheduleID(w http.ResponseWriter, r *http.Request) (scheduleModel.ScheduleID, bool) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		render.Redirect(w, r, "/404")
		return 0, false
	}
	return scheduleModel.ScheduleID(id), true
}

func parseEventID(w http.ResponseWriter, r *http.Request) (agendaModel.EventID, bool) {
	idStr := chi.URLParam(r, "eventID")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil || id <= 0 {
		render.Redirect(w, r, "/404")
		return 0, false
	}
	return agendaModel.EventID(id), true
}
