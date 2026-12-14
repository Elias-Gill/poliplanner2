package schedules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	utils "github.com/elias-gill/poliplanner2/internal/http"
	"github.com/elias-gill/poliplanner2/internal/http/cookie"
	"github.com/elias-gill/poliplanner2/internal/http/middleware"
	"github.com/elias-gill/poliplanner2/internal/model/academic"
	"github.com/elias-gill/poliplanner2/internal/model/schedule"
	scheduleModel "github.com/elias-gill/poliplanner2/internal/model/schedule"
	render "github.com/elias-gill/poliplanner2/internal/render/html"
	pdf "github.com/elias-gill/poliplanner2/internal/render/pdf"
	academicSrvs "github.com/elias-gill/poliplanner2/internal/service/academic"
	scheduleSrvs "github.com/elias-gill/poliplanner2/internal/service/schedule"
	"github.com/go-chi/chi/v5"
	"log/slog"
)

type Handler struct {
	tmpl              *render.HTMLRenderer
	scheduleService   *scheduleSrvs.ScheduleService
	careerService     *academicSrvs.CareerService
	courseService     *academicSrvs.CourseService
	curriculumService *academicSrvs.CurriculumService
	secureHTTP        bool
}

func NewHandler(
	scheduleService *scheduleSrvs.ScheduleService,
	careerService *academicSrvs.CareerService,
	courseService *academicSrvs.CourseService,
	curriculumService *academicSrvs.CurriculumService,
	secureHTTP bool,
) *Handler {
	tmpl := render.New()
	tmpl.MustRegister("index", render.Options{
		Files: []string{
			"pages/schedules/index.html",
			"pages/schedules/fragments/subject_lists_fragment.html",
			"pages/schedules/fragments/course_offerings_fragment.html",
		},
	})

	return &Handler{
		tmpl:              tmpl,
		scheduleService:   scheduleService,
		careerService:     careerService,
		courseService:     courseService,
		curriculumService: curriculumService,
		secureHTTP:        secureHTTP,
	}
}

func (h *Handler) Route() chi.Router {
	r := chi.NewRouter()

	r.Get("/", h.index)
	r.Get("/subjects", h.listCurriculum)

	r.Get("/malla/{id}/courses", h.listOffering)

	r.Post("/", h.saveSchedule)

	r.Post("/delete", h.deleteSchedule)

	pdfLimiter := middleware.NewGlobalPDFLimiter(20, 1*time.Minute)
	r.With(pdfLimiter.Limit).Get("/export/pdf", h.downloadPDF)

	return r
}

type scheduleIndexPageData struct {
	Title   string
	Careers []*academic.Career
}

type subjectListData struct {
	CareerCode string
	Plans      []academic.Plan
	Levels     []int
	Subjects   []academic.CurriculumSubjectItem
	Semesters  []int
}

type courseOfferingsData struct {
	Courses     []academic.CourseSummaryView
	CareerCode  string
	SubjectName string
}

// ======================================
// =           HTTP Handlers            =
// ======================================

func (h *Handler) index(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	careers, err := h.careerService.ListCareers(ctx)
	if err != nil {
		slog.Error("cannot list careers for index schedule page", "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	data := scheduleIndexPageData{
		Title:   "Crear Horario",
		Careers: careers,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "", data); err != nil {
		slog.Error("cannot render schedule index page", "error", err)
		render.Redirect(w, r, "/500")
	}
}

func (h *Handler) listCurriculum(w http.ResponseWriter, r *http.Request) {
	careerCode := r.URL.Query().Get("career_id")
	if careerCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	careerID, err := strconv.Atoi(careerCode)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
	defer cancel()

	curriculum, err := h.curriculumService.GetCurriculum(ctx, academic.CareerID(careerID))
	if err != nil {
		slog.Error("cannot retrieve curriculum subjects", "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	data := subjectListData{
		CareerCode: careerCode,
		Plans:      curriculum.Plans,
		Levels:     curriculum.Levels,
		Subjects:   curriculum.Subjects,
		Semesters:  curriculum.Semesters,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "fragments/subject_lists_fragment", data); err != nil {
		slog.Error("cannot render subjects list partial", "error", err)
		render.Redirect(w, r, "/500")
	}
}

// FIX: implementar filtros por enfasis
func (h *Handler) listOffering(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	mallaID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "ID de materia inválido", http.StatusBadRequest)
		return
	}

	// Additional query parameters for shopping cart
	careerCode := r.URL.Query().Get("career_code")
	subjectName := r.URL.Query().Get("subject_name")

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	courses, err := h.courseService.GetOfferings(ctx, academic.CurriculumID(mallaID))
	if err != nil {
		slog.Error("cannot get course offerings", "malla_id", mallaID, "error", err)
		http.Error(w, "Error al obtener secciones", http.StatusInternalServerError)
		return
	}

	data := courseOfferingsData{
		Courses:     courses,
		CareerCode:  careerCode,
		SubjectName: subjectName,
	}

	if err := h.tmpl.Render(w, r, http.StatusOK, "index", "fragments/course_offerings_fragment", data); err != nil {
		slog.Error("cannot render course offerings partial", "error", err)
		http.Error(w, "Error al renderizar la plantilla", http.StatusInternalServerError)
	}
}

// REFACTOR: simplificar, demasiado json medio para nada a mi parecer
type selectedItem struct {
	ID int64 `json:"id"`
}

func (h *Handler) saveSchedule(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	if userID == 0 {
		render.Redirect(w, r, "/login")
		return
	}

	if err := r.ParseForm(); err != nil {
		render.Redirect(w, r, "/bad_form")
		return
	}

	// 1. Read form fields
	title, err := utils.RequiredString(r.Form.Get("title"))
	if err != nil {
		render.Redirect(w, r, "/bad_form")
		return
	}

	jsonItems := r.Form.Get("selected_items_json")
	if jsonItems == "" {
		render.Redirect(w, r, "/bad_form")
		return
	}

	// 2. Unmarshal payload sent by Alpine.js
	var items []selectedItem
	if err := json.Unmarshal([]byte(jsonItems), &items); err != nil || len(items) == 0 {
		slog.Error("error al deserializar selected_items_json", "error", err)
		render.Redirect(w, r, "/bad_form")
		return
	}

	// 3. Map to []academic.CourseID
	courses := make([]academic.CourseID, len(items))
	for i, item := range items {
		courses[i] = academic.CourseID(item.ID)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 300*time.Millisecond)
	defer cancel()

	// 4. Delegate schedule creation to service
	scheduleID, err := h.scheduleService.CreateSchedule(ctx, userID, title, courses)
	if err != nil {
		// FIX: deberia de dar un mensaje de que titulo no esta disponible
		if errors.Is(err, scheduleSrvs.ErrTitleNotAvailable) {
			render.Redirect(w, r, "/bad_form")
			return
		}

		slog.Error("failed to create schedule via service", "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	// 5. Set latest schedule session cookie
	cookie.SetLatestScheduleCookie(w, scheduleID, h.secureHTTP)

	// 6. Redirect to dashboard (supports HTMX and native HTTP)
	render.Redirect(w, r, "/dashboard")
}

func (h *Handler) deleteSchedule(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	if userID == 0 {
		render.Redirect(w, r, "/login")
		return
	}

	if err := r.ParseForm(); err != nil {
		slog.Error("error al parsear formulario de eliminación", "error", err)
		render.Redirect(w, r, "/bad_form")
		return
	}

	// Validate schedule ID from form
	idStr := r.Form.Get("id")
	if idStr == "" {
		slog.Error("id de horario no provisto para eliminación")
		render.Redirect(w, r, "/bad_form")
		return
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		slog.Error("id de horario inválido", "id", idStr, "error", err)
		render.Redirect(w, r, "/bad_form")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 500*time.Millisecond)
	defer cancel()

	// Delete schedule via service
	err = h.scheduleService.Delete(ctx, userID, schedule.ScheduleID(id))
	if err != nil {
		if errors.Is(err, scheduleSrvs.ErrPermissionDenied) {
			slog.Error("permiso denegado para eliminar horario", "user_id", userID, "schedule_id", id)
			render.Redirect(w, r, "/403")
			return
		}

		slog.Error("falló la eliminación del horario", "schedule_id", id, "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	// Redirect to dashboard (supports HTMX and native HTTP)
	render.Redirect(w, r, "/dashboard")
}

func (h *Handler) downloadPDF(w http.ResponseWriter, r *http.Request) {
	userID := utils.MustExtractUserID(r)
	if userID == 0 {
		render.Redirect(w, r, "/login")
		return
	}

	// Extract schedule ID from query params
	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		slog.Error("id de horario no provisto para exportación a PDF")
		render.Redirect(w, r, "/bad_form")
		return
	}

	scheduleID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		slog.Error("id de horario inválido para PDF", "id", idStr, "error", err)
		render.Redirect(w, r, "/bad_form")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()

	// Get schedule overview details
	studentView, err := h.scheduleService.GetScheduleOverview(ctx, userID, scheduleModel.ScheduleID(scheduleID))
	if err != nil {
		if errors.Is(err, scheduleSrvs.ErrPermissionDenied) {
			slog.Error("permiso denegado para exportar PDF", "user_id", userID, "schedule_id", scheduleID)
			render.Redirect(w, r, "/403")
			return
		}

		slog.Error("falló la obtención del horario para PDF", "schedule_id", scheduleID, "error", err)
		render.Redirect(w, r, "/500")
		return
	}

	// Respond with PDF file
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"horario_%d.pdf\"", scheduleID))

	exporter := pdf.NewSchedulePDFExporter()
	if err := exporter.Export(studentView, w); err != nil {
		slog.Error("error al generar o escribir el PDF", "schedule_id", scheduleID, "error", err)
	}
}
